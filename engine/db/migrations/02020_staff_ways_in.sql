-- What staff look after themselves (docs/operator-console.md#your-account):
-- a session that locks after half an hour without use, a spare passkey, an
-- Owner's recovery codes, and a lost passkey an Owner replaces.

-- +goose Up
ALTER TABLE operator_sessions ADD COLUMN last_used_at timestamptz NOT NULL DEFAULT now();

-- One-time codes an Owner keeps for the day they have lost every passkey.
-- Kept hashed; each is 80 random bits.
CREATE TABLE operator_recovery_codes (
  code_hash   bytea PRIMARY KEY CHECK (length(code_hash) = 32),
  operator_id uuid NOT NULL REFERENCES operators(id),
  created_at  timestamptz NOT NULL DEFAULT now(),
  used_at     timestamptz
);
CREATE INDEX operator_recovery_codes_operator ON operator_recovery_codes (operator_id);
ALTER TABLE operator_recovery_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE operator_recovery_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON operator_recovery_codes TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON operator_recovery_codes TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON operator_recovery_codes FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON operator_recovery_codes TO taskiem_dispatch;

-- They are an Owner's: they end with the role, and with the account.
-- +goose StatementBegin
CREATE FUNCTION taskiem_operators_codes_end() RETURNS trigger
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM operator_recovery_codes c WHERE c.operator_id = NEW.id;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_operators_codes_end() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_operators_codes_end() FROM PUBLIC;
CREATE TRIGGER operators_codes_end AFTER UPDATE OF status, roles ON operators
  FOR EACH ROW WHEN (NEW.status <> 'active' OR NOT 'owner' = ANY (NEW.roles)) EXECUTE FUNCTION taskiem_operators_codes_end();

-- The session a request comes with. Each use is noted, to the half minute;
-- one not used for p_idle is locked, and stays so until its person proves
-- their passkey.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_session_use(p_token_hash bytea, p_idle interval)
RETURNS TABLE (operator_id uuid, email text, name text, auth_method text, expires_at timestamptz, roles text[], locked boolean) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  s operator_sessions%ROWTYPE;
  v_locked boolean;
BEGIN
  SELECT * INTO s FROM operator_sessions x WHERE x.token_hash = p_token_hash AND x.revoked_at IS NULL AND x.expires_at > now();
  IF NOT FOUND THEN
    RETURN;
  END IF;
  v_locked := s.last_used_at <= now() - p_idle;
  IF NOT v_locked AND s.last_used_at < now() - interval '30 seconds' THEN
    UPDATE operator_sessions x SET last_used_at = now() WHERE x.token_hash = p_token_hash;
  END IF;
  RETURN QUERY SELECT o.id, o.email, o.name, s.auth_method, s.expires_at, o.roles, v_locked FROM operators o WHERE o.id = s.operator_id AND o.status = 'active';
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_session_unlock(p_token_hash bytea)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE operator_sessions SET last_used_at = now() WHERE token_hash = p_token_hash AND revoked_at IS NULL
$$;
-- +goose StatementEnd

-- The page locks its own session once nobody has touched it for that long.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_session_lock(p_token_hash bytea)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE operator_sessions SET last_used_at = created_at - interval '1 day' WHERE token_hash = p_token_hash AND revoked_at IS NULL
$$;
-- +goose StatementEnd

-- Ends every session of one operator but the one they do it from, and any
-- link to a new passkey not used yet.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_sessions_end(p_operator uuid, p_but bytea)
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
BEGIN
  UPDATE operator_sessions SET revoked_at = now() WHERE operator_id = p_operator AND token_hash <> p_but AND revoked_at IS NULL AND expires_at > now();
  GET DIAGNOSTICS n = ROW_COUNT;
  UPDATE operator_enrolments SET used_at = now() WHERE operator_id = p_operator AND used_at IS NULL;
  RETURN n;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_passkeys(p_operator uuid)
RETURNS TABLE (id bytea, name text, created_at timestamptz, last_used_at timestamptz, synced boolean) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.id, c.name, c.created_at, c.last_used_at, c.backup_eligible FROM operator_credentials c WHERE c.operator_id = p_operator AND c.alg <> 0 ORDER BY c.created_at
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_passkey_add(p_operator uuid, p_id bytea, p_public_key bytea, p_alg int, p_sign_count bigint, p_aaguid bytea, p_backup boolean, p_name text)
RETURNS void LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM 1 FROM operators o WHERE o.id = p_operator AND o.status = 'active' FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'this account is turned off' USING ERRCODE = '42501';
  END IF;
  IF (SELECT count(*) FROM operator_credentials c WHERE c.operator_id = p_operator AND c.alg <> 0) >= 10 THEN
    RAISE EXCEPTION 'ten passkeys are the most: remove one first' USING ERRCODE = '55000';
  END IF;
  INSERT INTO operator_credentials (id, operator_id, public_key, alg, sign_count, aaguid, backup_eligible, name)
  VALUES (p_id, p_operator, p_public_key, p_alg, p_sign_count, p_aaguid, p_backup, p_name);
END
$$;
-- +goose StatementEnd

-- One's own passkey, never the last: it stays for the record, and no longer
-- signs in.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_passkey_remove(p_operator uuid, p_id bytea)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_name text;
BEGIN
  -- Two at once do not remove the last two.
  PERFORM 1 FROM operators o WHERE o.id = p_operator FOR UPDATE;
  SELECT c.name INTO v_name FROM operator_credentials c WHERE c.id = p_id AND c.operator_id = p_operator AND c.alg <> 0;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such passkey' USING ERRCODE = 'P0002';
  END IF;
  IF (SELECT count(*) FROM operator_credentials c WHERE c.operator_id = p_operator AND c.alg <> 0) < 2 THEN
    RAISE EXCEPTION 'this is your only passkey: add another first' USING ERRCODE = '55000';
  END IF;
  UPDATE operator_credentials SET public_key = '\x', alg = 0 WHERE id = p_id;
  RETURN v_name;
END
$$;
-- +goose StatementEnd

-- New codes end the ones before them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_recovery_make(p_operator uuid, p_hashes bytea[])
RETURNS void LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM 1 FROM operators o WHERE o.id = p_operator AND o.status = 'active' AND 'owner' = ANY (o.roles) FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'recovery codes are for Owners: an Owner brings back anyone else' USING ERRCODE = '42501';
  END IF;
  DELETE FROM operator_recovery_codes WHERE operator_id = p_operator;
  INSERT INTO operator_recovery_codes (code_hash, operator_id) SELECT unnest(p_hashes), p_operator;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_recovery_left(p_operator uuid)
RETURNS TABLE (left_over bigint, made_at timestamptz) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FILTER (WHERE used_at IS NULL), max(created_at) FROM operator_recovery_codes WHERE operator_id = p_operator
$$;
-- +goose StatementEnd

-- Spends a code, and answers whose it was; nobody's when it is wrong, used,
-- or not an active Owner's.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_recovery_use(p_email text, p_hash bytea)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE operator_recovery_codes c SET used_at = now() FROM operators o
   WHERE c.code_hash = p_hash AND c.used_at IS NULL AND o.id = c.operator_id AND o.email = lower(trim(p_email)) AND o.status = 'active' AND 'owner' = ANY (o.roles)
  RETURNING o.id
$$;
-- +goose StatementEnd

-- An Owner ends another's passkeys and sessions, when they are lost.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_staff_reset(p_id uuid, p_by uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
  v_by operators%ROWTYPE;
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v_by FROM operators o WHERE o.id = p_by;
  IF v_by.status IS DISTINCT FROM 'active' OR NOT 'owner' = ANY (v_by.roles) THEN
    RAISE EXCEPTION 'only an Owner replaces a lost passkey' USING ERRCODE = '42501';
  END IF;
  IF p_id = p_by THEN
    RAISE EXCEPTION 'your own are on Your account' USING ERRCODE = '42501';
  END IF;
  SELECT * INTO v FROM operators o WHERE o.id = p_id AND o.status = 'active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such person' USING ERRCODE = 'P0002';
  END IF;
  IF 'owner' = ANY (v.roles) AND v_by.approves_from > now() THEN
    RAISE EXCEPTION 'a new Owner cannot do this to another in their first 24 hours' USING ERRCODE = '42501';
  END IF;
  PERFORM taskiem_ops_operator_reset(v.email);
  UPDATE operator_enrolments SET used_at = now() WHERE operator_id = p_id AND used_at IS NULL;
  RETURN v.email;
END
$$;
-- +goose StatementEnd

-- A reset, from here or the command line, ends their recovery codes too.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_operator_reset(p_email text)
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_id uuid;
  v_n bigint;
BEGIN
  SELECT id INTO v_id FROM operators WHERE email = lower(trim(p_email));
  IF v_id IS NULL THEN
    RAISE EXCEPTION 'no operator %', p_email USING ERRCODE = 'P0002';
  END IF;
  -- Credentials are kept for the record but can no longer sign in.
  UPDATE operator_credentials SET public_key = '\x', alg = 0 WHERE operator_id = v_id AND alg <> 0;
  GET DIAGNOSTICS v_n = ROW_COUNT;
  UPDATE operator_sessions SET revoked_at = now() WHERE operator_id = v_id AND revoked_at IS NULL;
  DELETE FROM operator_recovery_codes WHERE operator_id = v_id;
  RETURN v_n;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_ops_session_use(bytea, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_session_unlock(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_session_lock(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_sessions_end(uuid, bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_passkeys(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_passkey_add(uuid, bytea, bytea, integer, bigint, bytea, boolean, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_passkey_remove(uuid, bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_recovery_make(uuid, bytea[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_recovery_left(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_recovery_use(text, bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_staff_reset(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_session_use(bytea, interval),
  taskiem_ops_session_unlock(bytea),
  taskiem_ops_session_lock(bytea),
  taskiem_ops_sessions_end(uuid, bytea),
  taskiem_ops_passkeys(uuid),
  taskiem_ops_passkey_add(uuid, bytea, bytea, integer, bigint, bytea, boolean, text),
  taskiem_ops_passkey_remove(uuid, bytea),
  taskiem_ops_recovery_make(uuid, bytea[]),
  taskiem_ops_recovery_left(uuid),
  taskiem_ops_recovery_use(text, bytea),
  taskiem_ops_staff_reset(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_session_use(bytea, interval),
  taskiem_ops_session_unlock(bytea),
  taskiem_ops_session_lock(bytea),
  taskiem_ops_sessions_end(uuid, bytea),
  taskiem_ops_passkeys(uuid),
  taskiem_ops_passkey_add(uuid, bytea, bytea, integer, bigint, bytea, boolean, text),
  taskiem_ops_passkey_remove(uuid, bytea),
  taskiem_ops_recovery_make(uuid, bytea[]),
  taskiem_ops_recovery_left(uuid),
  taskiem_ops_recovery_use(text, bytea),
  taskiem_ops_staff_reset(uuid, uuid) TO taskiem_app;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_operator_reset(p_email text)
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_id uuid;
  v_n bigint;
BEGIN
  SELECT id INTO v_id FROM operators WHERE email = lower(trim(p_email));
  IF v_id IS NULL THEN
    RAISE EXCEPTION 'no operator %', p_email USING ERRCODE = 'P0002';
  END IF;
  -- Credentials are kept for the record but can no longer sign in.
  UPDATE operator_credentials SET public_key = '\x', alg = 0 WHERE operator_id = v_id AND alg <> 0;
  GET DIAGNOSTICS v_n = ROW_COUNT;
  UPDATE operator_sessions SET revoked_at = now() WHERE operator_id = v_id AND revoked_at IS NULL;
  RETURN v_n;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_ops_staff_reset(uuid, uuid);
DROP FUNCTION taskiem_ops_recovery_use(text, bytea);
DROP FUNCTION taskiem_ops_recovery_left(uuid);
DROP FUNCTION taskiem_ops_recovery_make(uuid, bytea[]);
DROP FUNCTION taskiem_ops_passkey_remove(uuid, bytea);
DROP FUNCTION taskiem_ops_passkey_add(uuid, bytea, bytea, integer, bigint, bytea, boolean, text);
DROP FUNCTION taskiem_ops_passkeys(uuid);
DROP FUNCTION taskiem_ops_sessions_end(uuid, bytea);
DROP FUNCTION taskiem_ops_session_lock(bytea);
DROP FUNCTION taskiem_ops_session_unlock(bytea);
DROP FUNCTION taskiem_ops_session_use(bytea, interval);
DROP TRIGGER operators_codes_end ON operators;
DROP FUNCTION taskiem_operators_codes_end();
DROP TABLE operator_recovery_codes;
ALTER TABLE operator_sessions DROP COLUMN last_used_at;
