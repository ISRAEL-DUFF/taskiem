-- "Is this a new number for you?" (docs/spec/taskiem-for-everyone.md
-- §5.4; docs/runbooks/reissued-numbers.md). Networks give an unused number
-- to someone new, and a code to it then opened the old owner's account. A
-- personal account (its person in no business) unused for 180 days is now
-- asked about first, on a device its person never signed in on:
--
-- * "No, it's still mine": a held session (sessions.auth_method
--   phone_held) that reaches nothing but the second proofs and signing
--   out, and is let go once its device is proved.
-- * "Yes, it's new to me": the old account is set aside
--   (accounts_set_aside) in the same transaction as the new one is made:
--   its number is freed, and it waits 90 days for its owner, who signs in
--   another way (a passkey) or with the link sent to its confirmed email.
--   Then it is deleted.
--
-- What counts as use is read from the sign-ins and sessions kept; a
-- session's last use is carried to user_phones.last_used_at when the
-- session is purged, so a phone used daily and signed in once long ago
-- does not look unused.
-- +goose Up
ALTER TABLE sessions DROP CONSTRAINT sessions_auth_method_check;
ALTER TABLE sessions ADD CONSTRAINT sessions_auth_method_check
  CHECK (auth_method IN ('password', 'passkey', 'sso', 'chat', 'phone', 'phone_held'));
-- A held session is in no business.
ALTER TABLE sessions ADD CONSTRAINT sessions_held_personal CHECK (auth_method <> 'phone_held' OR tenant_id IS NULL);

GRANT UPDATE (auth_method) ON sessions TO taskiem_dispatch;

ALTER TABLE user_phones ADD COLUMN last_used_at timestamptz;

CREATE TABLE accounts_set_aside (
  user_id       uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  set_aside_at  timestamptz NOT NULL DEFAULT now(),
  -- The link sent to the account's confirmed email, if it has one.
  claim_hash    bytea UNIQUE CHECK (claim_hash IS NULL OR length(claim_hash) = 32),
  -- When the sweep last tried to delete it (an account whose wallet holds
  -- money is kept, and looked at again a day later).
  looked_at     timestamptz
);
ALTER TABLE accounts_set_aside ENABLE ROW LEVEL SECURITY;
ALTER TABLE accounts_set_aside FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON accounts_set_aside TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON accounts_set_aside TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON accounts_set_aside FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON accounts_set_aside TO taskiem_dispatch;

-- When a person last used their account, as far as is known: signing in,
-- a session's use, or writing to Taskiem from their chat app. A held
-- session is not use. Not for the application: the functions below read it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_last_used(p_user uuid)
RETURNS timestamptz LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT GREATEST(
    (SELECT u.created_at FROM users u WHERE u.id = p_user),
    (SELECT GREATEST(p.verified_at, p.last_signin_at, p.last_used_at) FROM user_phones p WHERE p.user_id = p_user),
    (SELECT max(GREATEST(s.created_at, s.last_used_at)) FROM sessions s WHERE s.user_id = p_user AND s.auth_method <> 'phone_held'),
    (SELECT max(i.created_at) FROM invitee_sessions i WHERE i.user_id = p_user),
    (SELECT max(d.last_signin_at) FROM user_devices d WHERE d.user_id = p_user),
    (SELECT max(b.last_active_at) FROM whatsapp_bindings b WHERE b.user_id = p_user),
    (SELECT max(b.last_active_at) FROM telegram_bindings b WHERE b.user_id = p_user))
$$;
-- +goose StatementEnd

-- Whether a person signing in with a code to their phone is asked first:
-- in no business, unused for p_unused, on a device they never signed in on
-- (a client that is no device counts as one).
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_phone_unused(p_user uuid, p_device bytea, p_unused interval)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active')
     AND EXISTS (SELECT 1 FROM user_phones p WHERE p.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' WHERE m.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.device_hash = p_device)
     AND taskiem_person_last_used(p_user) < now() - p_unused
$$;
-- +goose StatementEnd

-- The number a sign-in ticket proved, without using the ticket.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_phone_ticket_peek(p_ticket bytea)
RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.number FROM phone_codes c WHERE c.ticket_hash = p_ticket AND c.purpose = 'sign_in' AND c.ticket_expires_at > now()
$$;
-- +goose StatementEnd

-- Lets go a held session whose device has been proved since it began.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_session_unhold(p_hash bytea, p_user uuid, p_device bytea)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  UPDATE sessions s SET auth_method = 'phone'
   WHERE s.token_hash = p_hash AND s.user_id = p_user AND s.auth_method = 'phone_held' AND s.revoked_at IS NULL
     AND EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.device_hash = p_device AND d.proved_at >= s.created_at);
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  UPDATE user_phones p SET last_signin_at = now() WHERE p.user_id = p_user;
  RETURN true;
END
$$;
-- +goose StatementEnd

-- Sets aside the account a number belongs to, where its person would be
-- asked (looked at again here, under a lock): the number is freed and its
-- chat bindings go. The person, and their email when it is confirmed (the
-- link p_claim opens is sent there); no row when nothing was set aside.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_phone_set_aside(p_number text, p_device bytea, p_unused interval, p_claim bytea)
RETURNS TABLE (user_id uuid, email text) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  v_user uuid;
  v_email text;
BEGIN
  SELECT p.user_id INTO v_user FROM user_phones p WHERE p.number = p_number FOR UPDATE;
  IF v_user IS NULL OR NOT taskiem_auth_phone_unused(v_user, p_device, p_unused) THEN
    RETURN;
  END IF;
  SELECT u.email INTO v_email FROM users u
   WHERE u.id = v_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid';
  INSERT INTO accounts_set_aside AS a (user_id, claim_hash) VALUES (v_user, CASE WHEN v_email IS NOT NULL THEN p_claim END)
  ON CONFLICT (user_id) DO UPDATE SET set_aside_at = now(), claim_hash = EXCLUDED.claim_hash, looked_at = NULL;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = v_user AND s.auth_method = 'phone_held' AND s.revoked_at IS NULL;
  DELETE FROM user_phones p WHERE p.user_id = v_user;
  DELETE FROM whatsapp_bindings b WHERE b.user_id = v_user AND b.number = p_number;
  DELETE FROM telegram_bindings b WHERE b.user_id = v_user AND b.number = p_number;
  RETURN QUERY SELECT v_user, v_email;
END
$$;
-- +goose StatementEnd

-- An account set aside taken back with the link sent to its email, once,
-- within p_keep: whose it is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_set_aside_claim(p_claim bytea, p_keep interval)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM accounts_set_aside a USING users u
   WHERE a.claim_hash = p_claim AND a.set_aside_at > now() - p_keep AND u.id = a.user_id AND u.status = 'active'
  RETURNING a.user_id
$$;
-- +goose StatementEnd

-- The sweep: accounts used since they were set aside are their owners'
-- again; those unclaimed past p_keep are answered, to be deleted, each at
-- most once a day.
-- +goose StatementBegin
CREATE FUNCTION taskiem_accounts_set_aside_due(p_keep interval, p_limit int)
RETURNS SETOF uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM accounts_set_aside a
   WHERE taskiem_person_last_used(a.user_id) > a.set_aside_at
      OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = a.user_id AND u.status = 'active');
  RETURN QUERY
  UPDATE accounts_set_aside a SET looked_at = now()
   WHERE a.user_id IN (SELECT d.user_id FROM accounts_set_aside d
                        WHERE d.set_aside_at < now() - p_keep AND (d.looked_at IS NULL OR d.looked_at < now() - interval '1 day')
                        ORDER BY d.set_aside_at LIMIT least(greatest(p_limit, 1), 1000) FOR UPDATE SKIP LOCKED)
  RETURNING a.user_id;
END
$$;
-- +goose StatementEnd

-- An engineer's word that a number is still its owner's (taskiem people
-- keep-number): not asked about for p_unused more. Whose it is; null for a
-- number that is no one's.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_phone_confirm(p_number text)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE user_phones p SET last_used_at = now() WHERE p.number = p_number RETURNING p.user_id
$$;
-- +goose StatementEnd

-- As 00356's, and each session's last use is kept on the person's phone.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_purge_sessions(p_limit int)
RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH old AS MATERIALIZED (
    SELECT token_hash FROM sessions
     WHERE expires_at < now() - interval '30 days'
     LIMIT least(greatest(p_limit, 1), 10000)
     FOR UPDATE SKIP LOCKED),
  d AS (DELETE FROM sessions s USING old WHERE s.token_hash = old.token_hash
        RETURNING s.user_id, CASE WHEN s.auth_method <> 'phone_held' THEN GREATEST(s.created_at, s.last_used_at) END AS used),
  kept AS (UPDATE user_phones p SET last_used_at = x.used
             FROM (SELECT d.user_id, max(d.used) AS used FROM d GROUP BY d.user_id) x
            WHERE p.user_id = x.user_id AND x.used IS NOT NULL AND (p.last_used_at IS NULL OR p.last_used_at < x.used) RETURNING 1)
  SELECT count(*) FROM d
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_auth_phone_unused(uuid, bytea, interval)', 'taskiem_auth_phone_ticket_peek(bytea)',
    'taskiem_auth_session_unhold(bytea, uuid, bytea)', 'taskiem_auth_phone_set_aside(text, bytea, interval, bytea)',
    'taskiem_auth_set_aside_claim(bytea, interval)', 'taskiem_accounts_set_aside_due(interval, integer)',
    'taskiem_ops_phone_confirm(text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
  ALTER FUNCTION taskiem_person_last_used(uuid) OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_person_last_used(uuid) FROM PUBLIC;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_purge_sessions(p_limit int)
RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH old AS MATERIALIZED (
    SELECT token_hash FROM sessions
     WHERE expires_at < now() - interval '30 days'
     LIMIT least(greatest(p_limit, 1), 10000)
     FOR UPDATE SKIP LOCKED),
  d AS (DELETE FROM sessions s USING old WHERE s.token_hash = old.token_hash RETURNING 1)
  SELECT count(*) FROM d
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_ops_phone_confirm(text);
DROP FUNCTION taskiem_accounts_set_aside_due(interval, integer);
DROP FUNCTION taskiem_auth_set_aside_claim(bytea, interval);
DROP FUNCTION taskiem_auth_phone_set_aside(text, bytea, interval, bytea);
DROP FUNCTION taskiem_auth_session_unhold(bytea, uuid, bytea);
DROP FUNCTION taskiem_auth_phone_ticket_peek(bytea);
DROP FUNCTION taskiem_auth_phone_unused(uuid, bytea, interval);
DROP FUNCTION taskiem_person_last_used(uuid);
DROP TABLE accounts_set_aside;
ALTER TABLE user_phones DROP COLUMN last_used_at;
REVOKE UPDATE (auth_method) ON sessions FROM taskiem_dispatch;
DELETE FROM sessions WHERE auth_method = 'phone_held';
ALTER TABLE sessions DROP CONSTRAINT sessions_held_personal;
ALTER TABLE sessions DROP CONSTRAINT sessions_auth_method_check;
ALTER TABLE sessions ADD CONSTRAINT sessions_auth_method_check CHECK (auth_method IN ('password', 'passkey', 'sso', 'chat', 'phone'));
