-- Locking someone's account at once (decision 0088,
-- docs/operator-console.md#lock-an-account). While a lock stands nobody
-- signs in as them, by any way there is: no session starts or is read, the
-- API keys they own do not work, their password and email do not change,
-- and nothing is written to their WhatsApp or Telegram, which someone else
-- may hold. Payments out of their own wallet are on hold, and those of the
-- businesses of theirs whoever locked it named. One of the staff locks;
-- unlocking takes two.
-- +goose Up
CREATE TABLE account_locks (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users (id),
  reason     text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  locked_by  text NOT NULL,
  locked_at  timestamptz NOT NULL DEFAULT now(),
  ended_by   text,
  ended_why  text CHECK (length(ended_why) BETWEEN 1 AND 500),
  ended_at   timestamptz,
  CHECK (num_nonnulls(ended_by, ended_why, ended_at) IN (0, 3))
);
CREATE UNIQUE INDEX account_locks_one ON account_locks (user_id) WHERE ended_at IS NULL;
CREATE INDEX account_locks_person ON account_locks (user_id, locked_at DESC);
ALTER TABLE account_locks ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_locks FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON account_locks TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON account_locks TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON account_locks FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON account_locks TO taskiem_dispatch;

-- A hold on payments that came with a lock ends with it.
ALTER TABLE payout_holds ADD COLUMN lock_id uuid REFERENCES account_locks (id);

-- +goose StatementBegin
CREATE FUNCTION taskiem_account_locked(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = p_user AND l.ended_at IS NULL)
$$;

-- Whatever way someone signs in or resets a password, it ends in one of
-- these rows. TL001 is what the API answers as "this account is locked".
CREATE FUNCTION taskiem_account_lock_guard()
RETURNS trigger LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF taskiem_account_locked(CASE WHEN TG_TABLE_NAME = 'users' THEN (to_jsonb(NEW)->>'id')::uuid ELSE (to_jsonb(NEW)->>'user_id')::uuid END) THEN
    RAISE EXCEPTION 'this account is locked' USING ERRCODE = 'TL001';
  END IF;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER account_lock_guard BEFORE INSERT ON sessions FOR EACH ROW EXECUTE FUNCTION taskiem_account_lock_guard();
CREATE TRIGGER account_lock_guard BEFORE INSERT ON invitee_sessions FOR EACH ROW EXECUTE FUNCTION taskiem_account_lock_guard();
CREATE TRIGGER account_lock_guard BEFORE UPDATE OF password_hash, email ON users FOR EACH ROW
  WHEN (OLD.password_hash IS DISTINCT FROM NEW.password_hash OR OLD.email IS DISTINCT FROM NEW.email) EXECUTE FUNCTION taskiem_account_lock_guard();

-- +goose StatementBegin
-- As before, and nothing for someone whose account is locked.
CREATE OR REPLACE FUNCTION public.taskiem_auth_session(p_hash bytea)
 RETURNS TABLE(user_id uuid, tenant_id uuid, auth_method text, signed_in_at timestamp with time zone, device boolean, last_used_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.user_id, s.tenant_id, s.auth_method, s.created_at, s.device_id IS NOT NULL, s.last_used_at FROM sessions s
    LEFT JOIN tenants t ON t.id = s.tenant_id
    JOIN users u ON u.id = s.user_id AND u.status = 'active'
   WHERE s.token_hash = p_hash AND s.revoked_at IS NULL AND s.expires_at > now()
     AND (s.tenant_id IS NULL OR t.status = 'active') AND NOT taskiem_account_locked(s.user_id)
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_auth_invitee_session(p_hash bytea)
 RETURNS TABLE(user_id uuid, email text, name text, auth_method text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.user_id, u.email, ''::text, s.auth_method FROM invitee_sessions s
    JOIN users u ON u.id = s.user_id AND u.status = 'active'
   WHERE s.token_hash = p_hash AND s.revoked_at IS NULL AND s.expires_at > now() AND NOT taskiem_account_locked(s.user_id)
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_auth_api_key(p_hash bytea)
 RETURNS TABLE(key_id uuid, tenant_id uuid, permissions text[], environment text, owner_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT k.id, k.tenant_id, k.permissions, k.environment, k.owner_id FROM api_keys k
    JOIN tenants t ON t.id = k.tenant_id AND t.status = 'active'
   WHERE k.key_hash = p_hash AND k.revoked_at IS NULL AND k.expires_at > now() AND NOT taskiem_account_locked(k.owner_id)
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_wa_numbers(p_users uuid[])
 RETURNS TABLE(user_id uuid, number text, last_inbound_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.user_id, b.number, c.last_inbound_at FROM whatsapp_bindings b
    JOIN users u ON u.id = b.user_id AND u.status = 'active'
    LEFT JOIN whatsapp_contacts c ON c.number = b.number
   WHERE b.user_id = ANY (p_users) AND b.dormant_at IS NULL AND NOT taskiem_account_locked(b.user_id)
     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = b.user_id AND m.tenant_id = ANY (taskiem_tenant_scope()))
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_tg_accounts(p_users uuid[])
 RETURNS TABLE(user_id uuid, telegram_id bigint)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.user_id, b.telegram_id FROM telegram_bindings b
    JOIN users u ON u.id = b.user_id AND u.status = 'active'
   WHERE b.user_id = ANY (p_users) AND b.dormant_at IS NULL AND NOT taskiem_account_locked(b.user_id)
     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = b.user_id AND m.tenant_id = ANY (taskiem_tenant_scope()))
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_wa_binding(p_user uuid)
 RETURNS TABLE(number text, verified_at timestamp with time zone, pending_number text, pending_expires_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.number, b.verified_at, o.number, o.expires_at
    FROM (SELECT p_user AS user_id) me
    LEFT JOIN whatsapp_bindings b ON b.user_id = me.user_id AND NOT taskiem_account_locked(me.user_id)
    LEFT JOIN whatsapp_otps o ON o.user_id = me.user_id AND o.expires_at > now() AND o.failures < 5
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_tg_binding(p_user uuid)
 RETURNS TABLE(telegram_id bigint, username text, verified_at timestamp with time zone, pending_expires_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.telegram_id, b.username, b.verified_at, c.expires_at
    FROM (SELECT p_user AS user_id) me
    LEFT JOIN telegram_bindings b ON b.user_id = me.user_id AND NOT taskiem_account_locked(me.user_id)
    LEFT JOIN telegram_link_codes c ON c.user_id = me.user_id AND c.expires_at > now()
$function$;

-- The link that gives an account set aside back is kept while the account
-- is locked: it works once the lock is taken off.
CREATE OR REPLACE FUNCTION public.taskiem_auth_set_aside_claim(p_claim bytea, p_keep interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v_user uuid;
BEGIN
  IF EXISTS (SELECT 1 FROM accounts_set_aside a WHERE a.claim_hash = p_claim AND a.set_aside_at > now() - p_keep AND taskiem_account_locked(a.user_id)) THEN
    RAISE EXCEPTION 'this account is locked' USING ERRCODE = 'TL001';
  END IF;
  DELETE FROM accounts_set_aside a USING users u
   WHERE a.claim_hash = p_claim AND a.set_aside_at > now() - p_keep AND u.id = a.user_id AND u.status = 'active'
  RETURNING a.user_id INTO v_user;
  RETURN v_user;
END
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_accounts_set_aside_due(p_keep interval, p_limit integer)
 RETURNS SETOF uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  DELETE FROM accounts_set_aside a
   WHERE taskiem_person_last_used(a.user_id) > a.set_aside_at
      OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = a.user_id AND u.status = 'active');
  RETURN QUERY
  UPDATE accounts_set_aside a SET looked_at = now()
   WHERE a.user_id IN (SELECT d.user_id FROM accounts_set_aside d
                        WHERE d.set_aside_at < now() - p_keep AND NOT taskiem_account_locked(d.user_id) AND NOT taskiem_person_lawful(d.user_id) AND (d.looked_at IS NULL OR d.looked_at < now() - interval '1 day')
                        ORDER BY d.set_aside_at LIMIT least(greatest(p_limit, 1), 1000) FOR UPDATE SKIP LOCKED)
  RETURNING a.user_id;
END
$function$;

-- Locks an account: every session ends, codes and links on their way stop
-- working, and payments out of their own wallet, and of p_businesses, which
-- they must own, go on hold.
CREATE FUNCTION taskiem_ops_account_lock(p_user uuid, p_businesses uuid[], p_reason text, p_by text)
RETURNS TABLE (id uuid, sessions integer, held uuid[]) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  v_id uuid;
  v_ended integer;
  v_held uuid[];
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the account is not in use' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind <> 'personal' AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_locks (user_id, reason, locked_by) VALUES (p_user, p_reason, p_by) RETURNING account_locks.id INTO v_id;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now();
  GET DIAGNOSTICS v_ended = ROW_COUNT;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL;
  DELETE FROM password_resets r WHERE r.user_id = p_user AND r.used_at IS NULL;
  DELETE FROM chat_signin_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM second_proof_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM whatsapp_otps c WHERE c.user_id = p_user;
  -- One on hold already stays as it is, whoever put it on.
  WITH h AS (INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
    SELECT x.tenant_id, 'all', 'The account of its owner is locked', p_by, v_id
      FROM (SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user UNION SELECT unnest(p_businesses)) x
    ON CONFLICT DO NOTHING RETURNING payout_holds.tenant_id)
  SELECT COALESCE(array_agg(h.tenant_id), '{}') INTO v_held FROM h;
  RETURN QUERY SELECT v_id, v_ended, v_held;
END $$;

-- Ends a lock, and the holds that came with it and still stand; whose they
-- were, or null when it was not locked.
CREATE FUNCTION taskiem_ops_account_unlock(p_user uuid, p_reason text, p_by text)
RETURNS uuid[] LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_id uuid;
  v_lifted uuid[];
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE account_locks l SET ended_by = p_by, ended_why = p_reason, ended_at = now() WHERE l.user_id = p_user AND l.ended_at IS NULL RETURNING l.id INTO v_id;
  IF v_id IS NULL THEN
    RETURN NULL;
  END IF;
  -- One that was starting as the lock went on.
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL;
  WITH h AS (UPDATE payout_holds p SET lifted_by = p_by, lifted_why = p_reason, lifted_at = now() WHERE p.lock_id = v_id AND p.lifted_at IS NULL RETURNING p.tenant_id)
  SELECT COALESCE(array_agg(h.tenant_id), '{}') INTO v_lifted FROM h;
  RETURN v_lifted;
END $$;

-- The accounts locked now, the longest first; or one person's, with the
-- last that ended.
CREATE FUNCTION taskiem_ops_account_locks(p_user uuid)
RETURNS TABLE (id uuid, user_id uuid, number text, email text, reason text, locked_by text, locked_at timestamptz, ended_by text, ended_why text, ended_at timestamptz, businesses jsonb)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT l.id, l.user_id, (SELECT p.number FROM user_phones p WHERE p.user_id = l.user_id), u.email, l.reason, l.locked_by, l.locked_at, l.ended_by, l.ended_why, l.ended_at,
         (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name) ORDER BY t.name), '[]') FROM payout_holds h JOIN tenants t ON t.id = h.tenant_id AND t.kind <> 'personal' WHERE h.lock_id = l.id AND h.lifted_at IS NULL)
    FROM account_locks l JOIN users u ON u.id = l.user_id
   WHERE CASE WHEN p_user IS NULL THEN l.ended_at IS NULL ELSE l.user_id = p_user END
   ORDER BY CASE WHEN p_user IS NULL THEN l.locked_at END, l.ended_at IS NOT NULL, l.locked_at DESC LIMIT CASE WHEN p_user IS NULL THEN 500 ELSE 5 END;
END $$;

-- Removes someone's payment PIN and the phones they pay with by
-- fingerprint: staff never set one.
CREATE FUNCTION taskiem_ops_pay_ways_remove(p_user uuid)
RETURNS TABLE (pin boolean, fingerprints integer) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_pin boolean;
  v_keys integer;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT taskiem_wa_pin_remove(p_user) INTO v_pin;
  DELETE FROM pay_keys k WHERE k.user_id = p_user;
  GET DIAGNOSTICS v_keys = ROW_COUNT;
  RETURN QUERY SELECT v_pin, v_keys;
END $$;

DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_account_locked(uuid)', 'taskiem_ops_account_lock(uuid, uuid[], text, text)', 'taskiem_ops_account_unlock(uuid, text, text)',
    'taskiem_ops_account_locks(uuid)', 'taskiem_ops_pay_ways_remove(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER account_lock_guard ON users;
DROP TRIGGER account_lock_guard ON invitee_sessions;
DROP TRIGGER account_lock_guard ON sessions;
DROP FUNCTION taskiem_account_lock_guard();
DROP FUNCTION taskiem_ops_pay_ways_remove(uuid);
DROP FUNCTION taskiem_ops_account_locks(uuid);
DROP FUNCTION taskiem_ops_account_unlock(uuid, text, text);
DROP FUNCTION taskiem_ops_account_lock(uuid, uuid[], text, text);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_auth_session(p_hash bytea)
 RETURNS TABLE(user_id uuid, tenant_id uuid, auth_method text, signed_in_at timestamp with time zone, device boolean, last_used_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.user_id, s.tenant_id, s.auth_method, s.created_at, s.device_id IS NOT NULL, s.last_used_at FROM sessions s
    LEFT JOIN tenants t ON t.id = s.tenant_id
    JOIN users u ON u.id = s.user_id AND u.status = 'active'
   WHERE s.token_hash = p_hash AND s.revoked_at IS NULL AND s.expires_at > now()
     AND (s.tenant_id IS NULL OR t.status = 'active')
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_auth_invitee_session(p_hash bytea)
 RETURNS TABLE(user_id uuid, email text, name text, auth_method text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.user_id, u.email, ''::text, s.auth_method FROM invitee_sessions s
    JOIN users u ON u.id = s.user_id AND u.status = 'active'
   WHERE s.token_hash = p_hash AND s.revoked_at IS NULL AND s.expires_at > now()
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_auth_api_key(p_hash bytea)
 RETURNS TABLE(key_id uuid, tenant_id uuid, permissions text[], environment text, owner_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT k.id, k.tenant_id, k.permissions, k.environment, k.owner_id FROM api_keys k
    JOIN tenants t ON t.id = k.tenant_id AND t.status = 'active'
   WHERE k.key_hash = p_hash AND k.revoked_at IS NULL AND k.expires_at > now()
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_wa_numbers(p_users uuid[])
 RETURNS TABLE(user_id uuid, number text, last_inbound_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.user_id, b.number, c.last_inbound_at FROM whatsapp_bindings b
    JOIN users u ON u.id = b.user_id AND u.status = 'active'
    LEFT JOIN whatsapp_contacts c ON c.number = b.number
   WHERE b.user_id = ANY (p_users) AND b.dormant_at IS NULL
     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = b.user_id AND m.tenant_id = ANY (taskiem_tenant_scope()))
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_tg_accounts(p_users uuid[])
 RETURNS TABLE(user_id uuid, telegram_id bigint)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.user_id, b.telegram_id FROM telegram_bindings b
    JOIN users u ON u.id = b.user_id AND u.status = 'active'
   WHERE b.user_id = ANY (p_users) AND b.dormant_at IS NULL
     AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = b.user_id AND m.tenant_id = ANY (taskiem_tenant_scope()))
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_wa_binding(p_user uuid)
 RETURNS TABLE(number text, verified_at timestamp with time zone, pending_number text, pending_expires_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.number, b.verified_at, o.number, o.expires_at
    FROM (SELECT p_user AS user_id) me
    LEFT JOIN whatsapp_bindings b ON b.user_id = me.user_id
    LEFT JOIN whatsapp_otps o ON o.user_id = me.user_id AND o.expires_at > now() AND o.failures < 5
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_tg_binding(p_user uuid)
 RETURNS TABLE(telegram_id bigint, username text, verified_at timestamp with time zone, pending_expires_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT b.telegram_id, b.username, b.verified_at, c.expires_at
    FROM (SELECT p_user AS user_id) me
    LEFT JOIN telegram_bindings b ON b.user_id = me.user_id
    LEFT JOIN telegram_link_codes c ON c.user_id = me.user_id AND c.expires_at > now()
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_auth_set_aside_claim(p_claim bytea, p_keep interval)
 RETURNS uuid
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  DELETE FROM accounts_set_aside a USING users u
   WHERE a.claim_hash = p_claim AND a.set_aside_at > now() - p_keep AND u.id = a.user_id AND u.status = 'active'
  RETURNING a.user_id
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_accounts_set_aside_due(p_keep interval, p_limit integer)
 RETURNS SETOF uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
$function$;
-- +goose StatementEnd
DROP FUNCTION taskiem_account_locked(uuid);
ALTER TABLE payout_holds DROP COLUMN lock_id;
DROP TABLE account_locks;
