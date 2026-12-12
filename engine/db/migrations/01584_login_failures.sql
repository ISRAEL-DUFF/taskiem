-- +goose Up
-- Security review AUTH-11: password sign-in had no lock of the account.
-- The limits were token buckets held in each server's memory, so one
-- email could be tried about 600 times an hour on every server, for ever.
-- Wrong passwords for an email are now counted here, for every server:
-- four are free; from the fifth each one makes the next try wait, 30
-- seconds doubling to 15 minutes. A right password, or a day without a
-- wrong one, clears the count. It is kept by a digest of the email, the
-- same for an email with no account, so the wait tells nobody who has one.
CREATE TABLE login_failures (
  email_hash    bytea PRIMARY KEY CHECK (length(email_hash) = 32),
  failures      int NOT NULL DEFAULT 0,
  last_at       timestamptz NOT NULL DEFAULT now(),
  locked_until  timestamptz
);
CREATE INDEX ON login_failures (last_at);
ALTER TABLE login_failures ENABLE ROW LEVEL SECURITY;
ALTER TABLE login_failures FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON login_failures TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON login_failures TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON login_failures FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON login_failures TO taskiem_dispatch;

-- How many seconds a password sign-in for this email must still wait: 0
-- when it may be tried now.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_login_wait(p_email_hash bytea)
RETURNS int LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT coalesce((SELECT ceil(extract(epoch FROM f.locked_until - now()))::int FROM login_failures f
                    WHERE f.email_hash = p_email_hash AND f.locked_until > now()), 0)
$$;
-- +goose StatementEnd

-- A wrong password for this email: counted, and from the fifth in a row
-- the next try waits (30 seconds, doubling, at most 15 minutes). Answers
-- the wait in seconds.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_login_failed(p_email_hash bytea)
RETURNS int LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_n int;
  v_wait int := 0;
BEGIN
  IF random() < 0.02 THEN
    DELETE FROM login_failures f WHERE f.last_at < now() - interval '1 day';
  END IF;
  INSERT INTO login_failures AS f (email_hash, failures) VALUES (p_email_hash, 1)
  ON CONFLICT (email_hash) DO UPDATE SET
    failures = CASE WHEN f.last_at < now() - interval '1 day' THEN 1 ELSE f.failures + 1 END,
    last_at = now()
  RETURNING f.failures INTO v_n;
  IF v_n >= 5 THEN
    v_wait := least(900, 30 * (2 ^ least(v_n - 5, 10))::int);
    UPDATE login_failures f SET locked_until = now() + make_interval(secs => v_wait) WHERE f.email_hash = p_email_hash;
  END IF;
  RETURN v_wait;
END
$$;
-- +goose StatementEnd

-- A right password: the count is cleared.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_login_ok(p_email_hash bytea)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM login_failures f WHERE f.email_hash = p_email_hash
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_auth_login_wait(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_auth_login_failed(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_auth_login_ok(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_login_wait(bytea), taskiem_auth_login_failed(bytea), taskiem_auth_login_ok(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_login_wait(bytea), taskiem_auth_login_failed(bytea), taskiem_auth_login_ok(bytea) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_login_ok(bytea);
DROP FUNCTION taskiem_auth_login_failed(bytea);
DROP FUNCTION taskiem_auth_login_wait(bytea);
DROP TABLE login_failures;
