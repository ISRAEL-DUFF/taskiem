-- What each of Taskiem's own staff may do in the console (decision 0078,
-- docs/operator-console.md#roles). An operator has any of seven roles;
-- which pages and changes a role opens is the API's table
-- (engine/ops/roles.go), checked on every request with the roles as they
-- are then. Everyone who could sign in before could do everything, so they
-- become owners: nobody is locked out, and each is then given less.
-- +goose Up
ALTER TABLE operators ADD COLUMN roles text[] NOT NULL DEFAULT '{}'
  CHECK (roles <@ ARRAY['owner', 'support', 'finance', 'moderator', 'engineer', 'content', 'read_only']);
ALTER TABLE operators NO FORCE ROW LEVEL SECURITY;
UPDATE operators SET roles = '{owner}' WHERE status = 'active';
ALTER TABLE operators FORCE ROW LEVEL SECURITY;

DROP FUNCTION taskiem_ops_operator_add(text, text, text);
-- p_roles null is "as before": the first account is an owner's, one active
-- already keeps its roles, and any other must be told what it may do.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_operator_add(p_email text, p_name text, p_by text, p_roles text[])
RETURNS TABLE (id uuid, roles text[]) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_roles text[] := p_roles;
  v operators%ROWTYPE;
BEGIN
  -- One at a time: two first accounts made at once are not both the first.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  IF v_roles IS NULL THEN
    SELECT o.roles INTO v_roles FROM operators o WHERE o.email = lower(trim(p_email)) AND o.status = 'active';
    IF v_roles IS NULL THEN
      IF EXISTS (SELECT 1 FROM operators o WHERE o.status = 'active' AND 'owner' = ANY (o.roles)) THEN
        RAISE EXCEPTION 'say what they may do: a role is needed' USING ERRCODE = '22023';
      END IF;
      v_roles := '{owner}';
    END IF;
  END IF;
  SELECT * INTO v FROM operators o WHERE o.email = lower(trim(p_email));
  IF v.status <> 'active' THEN
    -- Someone back after being turned off: what signed them in then does not
    -- now. Passkeys stay for the record, as a reset leaves them.
    PERFORM taskiem_ops_operator_reset(v.email);
    UPDATE operators o SET oidc_issuer = NULL, oidc_subject = NULL WHERE o.id = v.id;
  END IF;
  RETURN QUERY
  INSERT INTO operators AS o (id, email, name, created_by, roles) VALUES (gen_random_uuid(), lower(trim(p_email)), COALESCE(p_name, ''), p_by, v_roles)
  ON CONFLICT (email) DO UPDATE SET status = 'active', disabled_by = NULL, disabled_at = NULL, roles = EXCLUDED.roles,
     name = CASE WHEN EXCLUDED.name = '' THEN o.name ELSE EXCLUDED.name END
  RETURNING o.id, o.roles;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_operator_roles(p_email text, p_roles text[])
RETURNS TABLE (id uuid, was text[]) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
BEGIN
  -- After what an Owner who loses the role here is doing now, or before it.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v FROM operators o WHERE o.email = lower(trim(p_email)) AND o.status = 'active' FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no active operator %', p_email USING ERRCODE = 'P0002';
  END IF;
  UPDATE operators o SET roles = p_roles WHERE o.id = v.id;
  RETURN QUERY SELECT v.id, v.roles;
END
$$;
-- +goose StatementEnd

DROP FUNCTION taskiem_ops_operators();
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_operators()
RETURNS TABLE (id uuid, email text, name text, status text, passkeys bigint, sso boolean, created_by text, created_at timestamptz, last_sign_in timestamptz, roles text[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.email, o.name, o.status,
         (SELECT count(*) FROM operator_credentials c WHERE c.operator_id = o.id AND c.alg <> 0),
         o.oidc_subject IS NOT NULL, o.created_by, o.created_at,
         (SELECT max(s.created_at) FROM operator_sessions s WHERE s.operator_id = o.id), o.roles
    FROM operators o ORDER BY o.email
$$;
-- +goose StatementEnd

-- The roles come with the session on every request, so a change to them
-- holds from the next one.
DROP FUNCTION taskiem_ops_session(bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_session(p_token_hash bytea)
RETURNS TABLE (operator_id uuid, email text, name text, auth_method text, expires_at timestamptz, roles text[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.email, o.name, s.auth_method, s.expires_at, o.roles FROM operator_sessions s JOIN operators o ON o.id = s.operator_id
   WHERE s.token_hash = p_token_hash AND s.revoked_at IS NULL AND s.expires_at > now() AND o.status = 'active'
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_ops_operator_add(text, text, text, text[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_operator_roles(text, text[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_operators() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_session(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_operator_add(text, text, text, text[]), taskiem_ops_operator_roles(text, text[]), taskiem_ops_operators(),
  taskiem_ops_session(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_operator_add(text, text, text, text[]), taskiem_ops_operator_roles(text, text[]), taskiem_ops_operators(),
  taskiem_ops_session(bytea) TO taskiem_app;

-- +goose Down
-- Everyone active may do everything again, and going up once more makes each
-- an Owner: give them their roles again (taskiem operators role).
DROP FUNCTION taskiem_ops_session(bytea);
DROP FUNCTION taskiem_ops_operators();
DROP FUNCTION taskiem_ops_operator_roles(text, text[]);
DROP FUNCTION taskiem_ops_operator_add(text, text, text, text[]);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_operator_add(p_email text, p_name text, p_by text)
RETURNS uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_id uuid;
BEGIN
  INSERT INTO operators (id, email, name, created_by) VALUES (gen_random_uuid(), lower(trim(p_email)), COALESCE(p_name, ''), p_by)
  ON CONFLICT (email) DO UPDATE SET status = 'active', disabled_by = NULL, disabled_at = NULL,
     name = CASE WHEN EXCLUDED.name = '' THEN operators.name ELSE EXCLUDED.name END
  RETURNING id INTO v_id;
  RETURN v_id;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_operators()
RETURNS TABLE (id uuid, email text, name text, status text, passkeys bigint, sso boolean, created_by text, created_at timestamptz, last_sign_in timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.email, o.name, o.status,
         (SELECT count(*) FROM operator_credentials c WHERE c.operator_id = o.id AND c.alg <> 0),
         o.oidc_subject IS NOT NULL, o.created_by, o.created_at,
         (SELECT max(s.created_at) FROM operator_sessions s WHERE s.operator_id = o.id)
    FROM operators o ORDER BY o.email
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_session(p_token_hash bytea)
RETURNS TABLE (operator_id uuid, email text, name text, auth_method text, expires_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.email, o.name, s.auth_method, s.expires_at FROM operator_sessions s JOIN operators o ON o.id = s.operator_id
   WHERE s.token_hash = p_token_hash AND s.revoked_at IS NULL AND s.expires_at > now() AND o.status = 'active'
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_operator_add(text, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_operators() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_session(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_operator_add(text, text, text), taskiem_ops_operators(), taskiem_ops_session(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_operator_add(text, text, text), taskiem_ops_operators(), taskiem_ops_session(bytea) TO taskiem_app;
ALTER TABLE operators DROP COLUMN roles;
