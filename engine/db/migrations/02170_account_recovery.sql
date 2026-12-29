-- Recovering an account (decision 0089, docs/operator-console.md#recover-an-account).
-- Someone who lost their phone, and every other way in, is let back in with
-- the number they have now. The account is locked first (02160); two of the
-- staff agree on how they proved it is them; every contact the account had
-- is told, and any of them can stop it for 72 hours; the new number says
-- yes from a link sent to it. Then what signed in before is gone, the
-- account is unlocked with the new number, and payments out stay on hold
-- for 72 hours more.
-- +goose Up
CREATE TABLE account_recoveries (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  lock_id      uuid NOT NULL REFERENCES account_locks(id) ON DELETE CASCADE,
  -- How they proved who they are: kinds (api/ops_recovery.go), and what
  -- staff say of it. Never a document.
  proofs       text[] NOT NULL CHECK (cardinality(proofs) >= 2),
  note         text NOT NULL CHECK (char_length(note) BETWEEN 1 AND 500),
  number       text NOT NULL CHECK (number ~ '^\+[1-9][0-9]{6,14}$'),
  -- Whether the email on the account stays: one they lost goes with the rest.
  keep_email   boolean NOT NULL,
  -- After one that was stopped: whoever holds the stolen phone cannot stop
  -- this one from it.
  email_only   boolean NOT NULL DEFAULT false,
  asked_by     text NOT NULL,
  started_by   text NOT NULL,
  started_at   timestamptz NOT NULL DEFAULT now(),
  ends_at      timestamptz NOT NULL,
  -- The links: to the contacts it had, which stop it, and to the new
  -- number, which says yes (or stops it).
  stop_hashes  bytea[] NOT NULL,
  yes_hash     bytea NOT NULL UNIQUE,
  confirmed_at timestamptz,
  reminded_at  timestamptz,
  stopped_at   timestamptz,
  stopped_by   text, -- a contact, lapsed, or the staff member
  stopped_why  text,
  done_at      timestamptz,
  -- Payments out are on hold until then, and what ended that.
  pays_from    timestamptz,
  paid_at      timestamptz,
  -- Why it is past its day and not done.
  problem      text,
  CHECK (stopped_at IS NULL OR done_at IS NULL)
);
CREATE UNIQUE INDEX account_recoveries_standing ON account_recoveries (user_id) WHERE stopped_at IS NULL AND done_at IS NULL;
CREATE INDEX account_recoveries_user ON account_recoveries (user_id, started_at DESC);
CREATE INDEX account_recoveries_lock ON account_recoveries (lock_id);
CREATE INDEX account_recoveries_paying ON account_recoveries (pays_from) WHERE done_at IS NOT NULL AND paid_at IS NULL;
ALTER TABLE account_recoveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_recoveries FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON account_recoveries TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON account_recoveries TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON account_recoveries FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON account_recoveries TO taskiem_dispatch;

GRANT UPDATE (password_hash, password_chosen_at, email, email_verified_at, chat_signin, passkey_only, sign_in_way_due) ON users TO taskiem_dispatch;
GRANT SELECT (created_at), UPDATE (revoked_at) ON api_keys TO taskiem_dispatch;
GRANT DELETE ON member_mfa, slack_bindings, push_subscriptions, webauthn_credentials, email_verifications TO taskiem_dispatch;
-- Someone's own row only as their recovery is done, in the same transaction.
CREATE POLICY dispatch_recovery ON users FOR UPDATE TO taskiem_dispatch
  USING (EXISTS (SELECT 1 FROM account_recoveries r WHERE r.user_id = users.id AND r.done_at = now()))
  WITH CHECK (EXISTS (SELECT 1 FROM account_recoveries r WHERE r.user_id = users.id AND r.done_at = now()));
CREATE POLICY dispatch_recovery ON member_mfa FOR DELETE TO taskiem_dispatch USING (true);
CREATE POLICY dispatch_recovery ON push_subscriptions FOR DELETE TO taskiem_dispatch USING (true);
CREATE POLICY dispatch_recovery ON email_verifications FOR DELETE TO taskiem_dispatch USING (true);
CREATE POLICY dispatch_recovery ON api_keys FOR UPDATE TO taskiem_dispatch USING (true) WITH CHECK (true);

-- An account is not unlocked as it was while it is being recovered.
-- +goose StatementBegin
CREATE FUNCTION taskiem_account_recovering_guard()
RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.ended_at IS NOT NULL AND OLD.ended_at IS NULL
     AND EXISTS (SELECT 1 FROM account_recoveries r WHERE r.lock_id = NEW.id AND r.stopped_at IS NULL AND r.done_at IS NULL) THEN
    RAISE EXCEPTION 'the account is being recovered: stop that first' USING ERRCODE = '55000';
  END IF;
  RETURN NEW;
END $$;

-- Whether someone else's account has a number, so that a code to it would
-- open theirs.
CREATE FUNCTION taskiem_number_elsewhere(p_user uuid, p_number text)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM user_phones p WHERE p.number = p_number AND p.user_id <> p_user)
      OR EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.number = p_number AND b.user_id <> p_user)
      OR EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.number = p_number AND b.user_id <> p_user)
$$;

CREATE FUNCTION taskiem_ops_recovery_start(p_user uuid, p_number text, p_keep_email boolean, p_email_only boolean, p_proofs text[], p_note text,
  p_businesses uuid[], p_asked_by text, p_by text, p_stop bytea, p_yes bytea, p_wait interval)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_lock uuid;
  v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT l.id INTO v_lock FROM account_locks l JOIN users u ON u.id = l.user_id AND u.status = 'active' WHERE l.user_id = p_user AND l.ended_at IS NULL FOR UPDATE OF l;
  IF v_lock IS NULL THEN
    RAISE EXCEPTION 'lock the account first' USING ERRCODE = '55000';
  END IF;
  IF taskiem_number_elsewhere(p_user, p_number) THEN
    RAISE EXCEPTION 'that number is on another account: release it there first' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM account_recoveries r WHERE r.user_id = p_user AND r.stopped_by = 'a contact') THEN
    RAISE EXCEPTION 'every contact can stop it, unless one stopped it before' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid') THEN
    RAISE EXCEPTION 'they have no confirmed email, so nobody could stop it' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind <> 'personal' AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_recoveries (user_id, lock_id, proofs, note, number, keep_email, email_only, asked_by, started_by, ends_at, stop_hashes, yes_hash)
  VALUES (p_user, v_lock, p_proofs, p_note, p_number, p_keep_email, p_email_only, p_asked_by, p_by, now() + p_wait, ARRAY[p_stop], p_yes)
  RETURNING account_recoveries.id INTO v_id;
  -- One recovered days ago, and locked again: its hold ends with this one,
  -- and not before.
  UPDATE account_recoveries r SET paid_at = now() WHERE r.user_id = p_user AND r.done_at IS NOT NULL AND r.paid_at IS NULL;
  UPDATE payout_holds h SET lock_id = v_lock WHERE h.lifted_at IS NULL AND h.lock_id IN (SELECT l.id FROM account_locks l WHERE l.user_id = p_user);
  INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
  SELECT x.t, 'all', 'The account of its owner is being recovered', p_by, v_lock
    FROM (SELECT unnest(p_businesses) AS t UNION SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user) x ON CONFLICT DO NOTHING;
  RETURN v_id;
END $$;

-- Where someone is told their account is being recovered: everything the
-- account has, though it is locked.
CREATE FUNCTION taskiem_recovery_contacts(p_id uuid)
RETURNS TABLE (user_id uuid, number text, whatsapp text, telegram bigint, email text, new_number text, ends_at timestamptz, email_only boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.user_id, (SELECT p.number FROM user_phones p WHERE p.user_id = r.user_id), (SELECT b.number FROM whatsapp_bindings b WHERE b.user_id = r.user_id),
         (SELECT b.telegram_id FROM telegram_bindings b WHERE b.user_id = r.user_id),
         CASE WHEN u.email NOT LIKE '%.taskiem.invalid' THEN u.email END, r.number, r.ends_at, r.email_only
    FROM account_recoveries r JOIN users u ON u.id = r.user_id WHERE r.id = p_id
$$;

-- What a link is for, without using it.
CREATE FUNCTION taskiem_auth_recovery_look(p_hash bytea)
RETURNS TABLE (confirms boolean, confirmed boolean, state text, ends_at timestamptz) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.yes_hash = p_hash, r.confirmed_at IS NOT NULL, CASE WHEN r.done_at IS NOT NULL THEN 'done' WHEN r.stopped_at IS NOT NULL THEN 'stopped' ELSE 'waiting' END, r.ends_at
    FROM account_recoveries r WHERE r.yes_hash = p_hash OR r.stop_hashes @> ARRAY[p_hash]
$$;

CREATE FUNCTION taskiem_auth_recovery_stop(p_hash bytea)
RETURNS TABLE (id uuid, user_id uuid) LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE account_recoveries r SET stopped_at = now(), stopped_by = CASE WHEN r.yes_hash = p_hash THEN 'the new number' ELSE 'a contact' END
   WHERE (r.yes_hash = p_hash OR r.stop_hashes @> ARRAY[p_hash]) AND r.stopped_at IS NULL AND r.done_at IS NULL
  RETURNING r.id, r.user_id
$$;

CREATE FUNCTION taskiem_auth_recovery_confirm(p_hash bytea)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE account_recoveries r SET confirmed_at = COALESCE(r.confirmed_at, now())
   WHERE r.yes_hash = p_hash AND r.stopped_at IS NULL AND r.done_at IS NULL
  RETURNING r.user_id
$$;

CREATE FUNCTION taskiem_ops_recovery_stop(p_user uuid, p_why text, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE account_recoveries r SET stopped_at = now(), stopped_by = p_by, stopped_why = p_why
   WHERE r.user_id = p_user AND r.stopped_at IS NULL AND r.done_at IS NULL RETURNING r.id INTO v_id;
  RETURN v_id;
END $$;

-- A new link for the new number, when the first did not arrive.
CREATE FUNCTION taskiem_ops_recovery_resend(p_user uuid, p_yes bytea)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE account_recoveries r SET yes_hash = p_yes
   WHERE r.user_id = p_user AND r.stopped_at IS NULL AND r.done_at IS NULL AND r.confirmed_at IS NULL RETURNING r.id INTO v_id;
  RETURN v_id;
END $$;

-- One person's recoveries, the newest first; or everyone's that go on.
CREATE FUNCTION taskiem_ops_recoveries(p_user uuid)
RETURNS TABLE (id uuid, user_id uuid, number text, keep_email boolean, email_only boolean, proofs text[], note text, asked_by text, started_by text, started_at timestamptz,
  ends_at timestamptz, confirmed_at timestamptz, stopped_at timestamptz, stopped_by text, stopped_why text, done_at timestamptz, pays_from timestamptz, paid_at timestamptz, problem text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT r.id, r.user_id, r.number, r.keep_email, r.email_only, r.proofs, r.note, r.asked_by, r.started_by, r.started_at, r.ends_at, r.confirmed_at, r.stopped_at, r.stopped_by,
         r.stopped_why, r.done_at, r.pays_from, r.paid_at, r.problem
    FROM account_recoveries r
   WHERE CASE WHEN p_user IS NULL THEN r.stopped_at IS NULL AND r.done_at IS NULL ELSE r.user_id = p_user END
   ORDER BY r.started_at DESC LIMIT CASE WHEN p_user IS NULL THEN 500 ELSE 5 END;
END $$;

-- What the job does next: tell their contacts again a day before it ends,
-- finish what waited its time, let go what the new number never answered,
-- and end the hold on payments out.
CREATE FUNCTION taskiem_recoveries_due(p_lapse interval)
RETURNS TABLE (id uuid, what text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.id, CASE WHEN r.done_at IS NOT NULL THEN 'pay' WHEN r.confirmed_at IS NULL AND r.ends_at + p_lapse < now() THEN 'lapse'
                    WHEN r.ends_at <= now() THEN 'finish' ELSE 'remind' END
    FROM account_recoveries r
   WHERE (r.done_at IS NOT NULL AND r.paid_at IS NULL AND r.pays_from <= now() AND NOT taskiem_account_locked(r.user_id))
      OR (r.done_at IS NULL AND r.stopped_at IS NULL
          AND (r.ends_at <= now() AND (r.confirmed_at IS NOT NULL OR r.ends_at + p_lapse < now())
               OR r.ends_at > now() AND r.ends_at <= now() + interval '1 day' AND r.reminded_at IS NULL))
   ORDER BY r.ends_at LIMIT 200
$$;

CREATE FUNCTION taskiem_recovery_remind(p_id uuid, p_stop bytea)
RETURNS boolean LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE account_recoveries r SET reminded_at = now(), stop_hashes = r.stop_hashes || p_stop
   WHERE r.id = p_id AND r.reminded_at IS NULL AND r.stopped_at IS NULL AND r.done_at IS NULL RETURNING true
$$;

CREATE FUNCTION taskiem_recovery_lapse(p_id uuid)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE account_recoveries r SET stopped_at = now(), stopped_by = 'lapsed', stopped_why = 'The new number never answered'
   WHERE r.id = p_id AND r.confirmed_at IS NULL AND r.stopped_at IS NULL AND r.done_at IS NULL RETURNING r.user_id
$$;

-- Gives the account back: with the new number, and nothing else that could
-- sign in to it or pay from it. done, taken (the number is on another
-- account now: said to staff), or null when there is nothing to do.
CREATE FUNCTION taskiem_recovery_finish(p_id uuid, p_pay_after interval)
RETURNS TABLE (outcome text, user_id uuid, businesses uuid[], keys integer) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  r account_recoveries;
  l account_locks;
  v_keys integer;
BEGIN
  SELECT x.* INTO r FROM account_recoveries x WHERE x.id = p_id AND x.stopped_at IS NULL AND x.done_at IS NULL AND x.confirmed_at IS NOT NULL AND x.ends_at <= now() FOR UPDATE;
  IF r.id IS NULL OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = r.user_id AND u.status = 'active') THEN
    RETURN;
  END IF;
  IF taskiem_number_elsewhere(r.user_id, r.number) THEN
    IF r.problem IS NULL THEN
      UPDATE account_recoveries x SET problem = 'The new number is on another account now: release it there' WHERE x.id = p_id;
      RETURN QUERY SELECT 'taken', r.user_id, '{}'::uuid[], 0;
    END IF;
    RETURN;
  END IF;
  UPDATE account_recoveries x SET done_at = now(), pays_from = now() + p_pay_after, problem = NULL WHERE x.id = p_id;
  -- The triggers of a locked account let nothing change until it is not.
  UPDATE account_locks x SET ended_by = r.started_by, ended_why = 'Recovered: ' || r.note, ended_at = now() WHERE x.id = r.lock_id RETURNING x.* INTO l;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  DELETE FROM webauthn_credentials x WHERE x.user_id = r.user_id;
  DELETE FROM member_mfa x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_pins x WHERE x.user_id = r.user_id;
  DELETE FROM pay_keys x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM telegram_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM slack_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM user_devices x WHERE x.user_id = r.user_id;
  DELETE FROM push_subscriptions x WHERE x.user_id = r.user_id;
  DELETE FROM password_resets x WHERE x.user_id = r.user_id;
  DELETE FROM invitation_links x WHERE x.user_id = r.user_id; -- they sign in, for 7 days
  DELETE FROM second_proof_links x WHERE x.user_id = r.user_id;
  DELETE FROM accounts_set_aside x WHERE x.user_id = r.user_id;
  -- API keys someone else may have made while they had the account: older
  -- ones go on, since a business's programs use them.
  UPDATE api_keys k SET revoked_at = now() WHERE k.owner_id = r.user_id AND k.revoked_at IS NULL AND k.created_at > l.locked_at - interval '30 days';
  GET DIAGNOSTICS v_keys = ROW_COUNT;
  UPDATE users u SET password_hash = NULL, password_chosen_at = NULL, chat_signin = true, passkey_only = false, sign_in_way_due = true,
         email = CASE WHEN r.keep_email THEN u.email ELSE 'person+' || encode(substring(sha256(convert_to('taskiem-person:' || u.id, 'UTF8')) FOR 8), 'hex') || '@phone.taskiem.invalid' END,
         email_verified_at = CASE WHEN r.keep_email THEN u.email_verified_at END
   WHERE u.id = r.user_id;
  INSERT INTO user_phones AS p (user_id, number) VALUES (r.user_id, r.number)
  ON CONFLICT (user_id) DO UPDATE SET number = EXCLUDED.number, verified_at = now(), last_signin_at = NULL, last_used_at = now();
  RETURN QUERY SELECT 'done', r.user_id, COALESCE((SELECT array_agg(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind <> 'personal'
     WHERE m.user_id = r.user_id), '{}'), v_keys;
END $$;

-- The hold on payments out is over: whose they were.
CREATE FUNCTION taskiem_recovery_pay(p_id uuid)
RETURNS TABLE (user_id uuid, lifted uuid[]) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  r account_recoveries;
  v_lifted uuid[];
BEGIN
  UPDATE account_recoveries x SET paid_at = now()
   WHERE x.id = p_id AND x.done_at IS NOT NULL AND x.paid_at IS NULL AND x.pays_from <= now() AND NOT taskiem_account_locked(x.user_id) RETURNING x.* INTO r;
  IF r.id IS NULL THEN
    RETURN;
  END IF;
  WITH h AS (UPDATE payout_holds p SET lifted_by = 'recovery', lifted_why = 'The account was recovered 72 hours ago', lifted_at = now()
              WHERE p.lock_id = r.lock_id AND p.lifted_at IS NULL RETURNING p.tenant_id)
  SELECT COALESCE(array_agg(h.tenant_id), '{}') INTO v_lifted FROM h;
  RETURN QUERY SELECT r.user_id, v_lifted;
END $$;

-- Takes a number off an account whose person no longer has it, so that
-- whoever has it now can use Taskiem. A code to the number, or a link in a
-- chat on it, proved only that someone held it: every session made by one,
-- on a device that gave no second proof, ends, with what its device could do.
-- Those made by a passkey, a password or single sign-on stay. In no business
-- and signed in nowhere after that, the account waits 90 days for its owner,
-- as in 01902.
CREATE FUNCTION taskiem_ops_number_release(p_user uuid, p_claim bytea)
RETURNS TABLE (number text, email text, aside boolean, ended integer) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  v_number text;
  v_email text;
  v_in boolean;
  v_used boolean;
  v_ended integer;
  v_web timestamptz;
BEGIN
  PERFORM taskiem_platform_check();
  IF taskiem_account_locked(p_user) THEN
    RAISE EXCEPTION 'the account is locked: unlock or recover it first' USING ERRCODE = '55000';
  END IF;
  DELETE FROM user_phones p WHERE p.user_id = p_user RETURNING p.number INTO v_number;
  IF v_number IS NULL THEN
    RAISE EXCEPTION 'the account has no number' USING ERRCODE = '55000';
  END IF;
  -- The device of a phone app's session is known. A browser's is not kept
  -- with its session: it is the one signed in on at that moment, since a
  -- sign-in by code notes the device just before it makes the session.
  WITH gone AS (
    UPDATE sessions s SET revoked_at = now()
     WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.auth_method IN ('phone', 'phone_held', 'chat')
       AND NOT EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NOT NULL
             AND CASE WHEN s.device_id IS NOT NULL THEN d.device_hash = sha256(convert_to('app:' || s.device_id, 'UTF8'))
                      ELSE d.last_signin_at BETWEEN s.created_at - interval '1 minute' AND s.created_at + interval '1 minute' END)
    RETURNING s.device_id, s.created_at, s.expires_at)
  SELECT count(*) FILTER (WHERE g.expires_at > now()), min(g.created_at) FILTER (WHERE g.device_id IS NULL) INTO v_ended, v_web FROM gone g;
  DELETE FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NULL;
  DELETE FROM pay_keys k WHERE k.user_id = p_user AND NOT taskiem_push_device_live(p_user, k.device_id);
  DELETE FROM push_subscriptions n WHERE n.user_id = p_user
     AND CASE WHEN n.device_id IS NOT NULL THEN NOT taskiem_push_device_live(p_user, n.device_id) ELSE n.created_at >= v_web END;
  -- What was sent and not used yet, and what a signed-in stranger began.
  DELETE FROM phone_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_links l WHERE l.user_id = p_user;
  DELETE FROM second_proof_links l WHERE l.user_id = p_user;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM chat_link_requests l WHERE l.user_id = p_user AND l.used_at IS NULL;
  DELETE FROM email_verifications e WHERE e.user_id = p_user AND e.used_at IS NULL;
  SELECT u.email INTO v_email FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid';
  v_in := EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' AND t.kind <> 'personal' WHERE m.user_id = p_user);
  -- Whoever is still signed in adds the number they have themselves.
  v_used := EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now());
  IF v_in AND NOT v_used AND v_email IS NULL AND NOT EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user) THEN
    RAISE EXCEPTION 'they are in a business and have no other way in: recover the account with the number they have now' USING ERRCODE = '55000';
  END IF;
  DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  DELETE FROM telegram_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  IF NOT v_in AND NOT v_used THEN
    INSERT INTO accounts_set_aside AS a (user_id, claim_hash) VALUES (p_user, CASE WHEN v_email IS NOT NULL THEN p_claim END)
    ON CONFLICT (user_id) DO UPDATE SET set_aside_at = now(), claim_hash = EXCLUDED.claim_hash, looked_at = NULL;
  END IF;
  RETURN QUERY SELECT v_number, v_email, NOT v_in AND NOT v_used, v_ended;
END $$;

-- Parts an account from a chat app its person lost.
CREATE FUNCTION taskiem_ops_chat_unlink(p_user uuid, p_app text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_app = 'whatsapp' THEN
    DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user;
  ELSIF p_app = 'telegram' THEN
    DELETE FROM telegram_bindings b WHERE b.user_id = p_user;
  ELSE
    RAISE EXCEPTION 'no such chat app' USING ERRCODE = '22023';
  END IF;
  RETURN FOUND;
END $$;

-- A deleted account leaves nothing of its recoveries: they hold a number.
CREATE FUNCTION taskiem_account_recoveries_forget()
RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM account_recoveries r WHERE r.user_id = NEW.id;
  UPDATE operator_requests q SET detail = q.detail - 'number' WHERE q.kind = 'person.recover' AND q.target = NEW.id::text;
  RETURN NULL;
END $$;

DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_recovery_start(uuid, text, boolean, boolean, text[], text, uuid[], text, text, bytea, bytea, interval)',
    'taskiem_recovery_contacts(uuid)', 'taskiem_auth_recovery_look(bytea)', 'taskiem_auth_recovery_stop(bytea)', 'taskiem_auth_recovery_confirm(bytea)',
    'taskiem_ops_recovery_stop(uuid, text, text)', 'taskiem_ops_recovery_resend(uuid, bytea)', 'taskiem_ops_recoveries(uuid)', 'taskiem_recoveries_due(interval)',
    'taskiem_recovery_remind(uuid, bytea)', 'taskiem_recovery_lapse(uuid)', 'taskiem_recovery_finish(uuid, interval)', 'taskiem_recovery_pay(uuid)',
    'taskiem_ops_number_release(uuid, bytea)', 'taskiem_ops_chat_unlink(uuid, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
  ALTER FUNCTION taskiem_number_elsewhere(uuid, text) OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_number_elsewhere(uuid, text) FROM PUBLIC;
  ALTER FUNCTION taskiem_account_recovering_guard() OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_account_recovering_guard() FROM PUBLIC;
  ALTER FUNCTION taskiem_account_recoveries_forget() OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_account_recoveries_forget() FROM PUBLIC;
END $$;
-- +goose StatementEnd
CREATE TRIGGER account_recovering_guard BEFORE UPDATE OF ended_at ON account_locks FOR EACH ROW EXECUTE FUNCTION taskiem_account_recovering_guard();
CREATE TRIGGER account_recoveries_forget AFTER UPDATE OF deleted_at ON users FOR EACH ROW WHEN (NEW.deleted_at IS NOT NULL) EXECUTE FUNCTION taskiem_account_recoveries_forget();

-- +goose Down
DROP TRIGGER account_recoveries_forget ON users;
DROP FUNCTION taskiem_account_recoveries_forget();
DROP TRIGGER account_recovering_guard ON account_locks;
DROP FUNCTION taskiem_ops_chat_unlink(uuid, text);
DROP FUNCTION taskiem_ops_number_release(uuid, bytea);
DROP FUNCTION taskiem_recovery_pay(uuid);
DROP FUNCTION taskiem_recovery_finish(uuid, interval);
DROP FUNCTION taskiem_recovery_lapse(uuid);
DROP FUNCTION taskiem_recovery_remind(uuid, bytea);
DROP FUNCTION taskiem_recoveries_due(interval);
DROP FUNCTION taskiem_ops_recoveries(uuid);
DROP FUNCTION taskiem_ops_recovery_resend(uuid, bytea);
DROP FUNCTION taskiem_ops_recovery_stop(uuid, text, text);
DROP FUNCTION taskiem_auth_recovery_confirm(bytea);
DROP FUNCTION taskiem_auth_recovery_stop(bytea);
DROP FUNCTION taskiem_auth_recovery_look(bytea);
DROP FUNCTION taskiem_recovery_contacts(uuid);
DROP FUNCTION taskiem_ops_recovery_start(uuid, text, boolean, boolean, text[], text, uuid[], text, text, bytea, bytea, interval);
DROP FUNCTION taskiem_number_elsewhere(uuid, text);
DROP FUNCTION taskiem_account_recovering_guard();
DROP POLICY dispatch_recovery ON users;
DROP POLICY dispatch_recovery ON api_keys;
DROP POLICY dispatch_recovery ON push_subscriptions;
DROP POLICY dispatch_recovery ON email_verifications;
DROP POLICY dispatch_recovery ON member_mfa;
REVOKE DELETE ON member_mfa, slack_bindings, push_subscriptions, email_verifications FROM taskiem_dispatch;
REVOKE SELECT (created_at), UPDATE (revoked_at) ON api_keys FROM taskiem_dispatch;
REVOKE UPDATE (password_hash, password_chosen_at, email_verified_at, chat_signin, passkey_only, sign_in_way_due) ON users FROM taskiem_dispatch;
DROP TABLE account_recoveries;
