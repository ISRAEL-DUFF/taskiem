-- The recycled-number check (docs/spec/taskiem-for-everyone.md §5.4,
-- security review AUTH-3). Phone companies give a number unused for months
-- to someone else, and the new holder receives its codes. So a code to a
-- number whose account has not been used for 180 days proves less: the
-- account is held, and a session made by a code opens nothing of it until
-- its device gives a second proof, or, for an account with no second proof
-- to give, until a waiting period after the person says the number is
-- still theirs. The API enforces the hold (api/number_check.go); this
-- keeps it.
--
-- A hold is the account's, not the session's: signing in by code again
-- does not lift it. Not reachable by the app role, only through the
-- definers below, as user_devices is (00448).

-- +goose Up
CREATE TABLE number_holds (
  user_id   uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  held_at   timestamptz NOT NULL DEFAULT now(),
  mine_at   timestamptz  -- when the person said "it's still mine"
);
ALTER TABLE number_holds ENABLE ROW LEVEL SECURITY;
ALTER TABLE number_holds FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON number_holds TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON number_holds TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON number_holds FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON number_holds TO taskiem_dispatch;
GRANT SELECT (user_id, created_at, last_used_at) ON sessions TO taskiem_dispatch;

-- When the account was last used: its phone verified or signed in, or any
-- of its sessions made or used. NULL when none of these is known.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_account_seen(p_user uuid)
RETURNS timestamptz LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT greatest(
    (SELECT greatest(p.verified_at, p.last_signin_at) FROM user_phones p WHERE p.user_id = p_user),
    (SELECT max(greatest(s.created_at, s.last_used_at)) FROM sessions s WHERE s.user_id = p_user))
$$;
-- +goose StatementEnd

-- A sign-in by code on a device (00448, 00451), now holding the account
-- first when it has not been used for 180 days.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_device_signin(p_user uuid, p_device bytea, p_phone boolean)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF taskiem_auth_account_seen(p_user) < now() - interval '180 days' THEN
    INSERT INTO number_holds (user_id) VALUES (p_user) ON CONFLICT (user_id) DO NOTHING;
  END IF;
  IF p_phone THEN
    UPDATE user_phones p SET last_signin_at = now() WHERE p.user_id = p_user;
  END IF;
  IF p_device IS NULL THEN
    RETURN false;
  END IF;
  INSERT INTO user_devices AS d (user_id, device_hash) VALUES (p_user, p_device)
  ON CONFLICT (user_id, device_hash) DO UPDATE
    SET proved_at = NULL, proved_by = NULL, last_signin_at = now();
  RETURN false;
END
$$;
-- +goose StatementEnd

-- The account's hold, if it has one.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_number_hold(p_user uuid)
RETURNS TABLE (held_at timestamptz, mine_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT h.held_at, h.mine_at FROM number_holds h WHERE h.user_id = p_user
$$;
-- +goose StatementEnd

-- The person says the number is still theirs: when they first said so
-- (the waiting period runs from then), NULL when the account is not held.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_number_mine(p_user uuid)
RETURNS timestamptz LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE number_holds h SET mine_at = coalesce(h.mine_at, now()) WHERE h.user_id = p_user RETURNING h.mine_at
$$;
-- +goose StatementEnd

-- Lifts the hold: the device gave a second proof, or the wait is over.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_number_release(p_user uuid)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM number_holds h WHERE h.user_id = p_user
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_auth_account_seen(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_account_seen(uuid) FROM PUBLIC;
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_auth_number_hold(uuid)', 'taskiem_auth_number_mine(uuid)', 'taskiem_auth_number_release(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_device_signin(p_user uuid, p_device bytea, p_phone boolean)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_phone THEN
    UPDATE user_phones p SET last_signin_at = now() WHERE p.user_id = p_user;
  END IF;
  IF p_device IS NULL THEN
    RETURN false;
  END IF;
  INSERT INTO user_devices AS d (user_id, device_hash) VALUES (p_user, p_device)
  ON CONFLICT (user_id, device_hash) DO UPDATE
    SET proved_at = NULL, proved_by = NULL, last_signin_at = now();
  RETURN false;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_auth_number_release(uuid);
DROP FUNCTION taskiem_auth_number_mine(uuid);
DROP FUNCTION taskiem_auth_number_hold(uuid);
DROP FUNCTION taskiem_auth_account_seen(uuid);
DROP TABLE number_holds;
