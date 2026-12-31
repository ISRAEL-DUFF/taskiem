-- Why someone could not sign up, and how many do by each way in
-- (docs/operator-console.md#sign-ups), and the terms a person agreed to.
-- +goose Up
-- A sign-up as it began or ended, one row for a day, a way in, what came
-- of it and who: the digest of their number or email, which staff can only
-- match by typing it whole, or empty when it was not known. Kept 30 days.
CREATE TABLE signup_tries (
  day     date NOT NULL,
  way     text NOT NULL CHECK (way ~ '^[a-z]{1,20}$'),
  outcome text NOT NULL CHECK (outcome ~ '^[a-z_]{1,32}$'),
  who     bytea NOT NULL CHECK (length(who) IN (0, 32)),
  tries   int NOT NULL DEFAULT 1 CHECK (tries > 0),
  last_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (day, way, outcome, who)
);
CREATE INDEX signup_tries_who ON signup_tries (who, last_at DESC) WHERE who <> '';
ALTER TABLE signup_tries ENABLE ROW LEVEL SECURITY;
ALTER TABLE signup_tries FORCE ROW LEVEL SECURITY;
REVOKE ALL ON signup_tries FROM PUBLIC;
CREATE POLICY no_direct_access ON signup_tries FOR ALL TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON signup_tries FOR ALL TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON signup_tries TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_signup_tried(p_way text, p_outcome text, p_who bytea) RETURNS void
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO signup_tries AS s (day, way, outcome, who) VALUES ((now() AT TIME ZONE 'Africa/Lagos')::date, p_way, p_outcome, COALESCE(p_who, ''))
  ON CONFLICT (day, way, outcome, who) DO UPDATE SET tries = LEAST(s.tries, 1000000000) + 1, last_at = now()
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_signup_tries_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH d AS (DELETE FROM signup_tries WHERE day < (now() AT TIME ZONE 'Africa/Lagos')::date - 30 RETURNING 1) SELECT count(*) FROM d
$$;
-- +goose StatementEnd

-- How many by each way in, and what came of them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signups() RETURNS TABLE (way text, outcome text, week bigint, month bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  today date := (now() AT TIME ZONE 'Africa/Lagos')::date;
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.way, s.outcome, COALESCE(sum(s.tries) FILTER (WHERE s.day > today - 7), 0)::bigint, sum(s.tries)::bigint
    FROM signup_tries s WHERE s.day > today - 30 GROUP BY 1, 2 ORDER BY 1, 2;
END
$$;
-- +goose StatementEnd

-- One number's or email's tries at signing up, newest first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signup_tries(p_who bytea) RETURNS TABLE (way text, outcome text, tries int, last_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF length(p_who) IS DISTINCT FROM 32 THEN
    RAISE EXCEPTION 'whose sign-up' USING ERRCODE = '22023';
  END IF;
  RETURN QUERY SELECT s.way, s.outcome, s.tries, s.last_at FROM signup_tries s WHERE s.who = p_who ORDER BY s.last_at DESC LIMIT 50;
END
$$;
-- +goose StatementEnd

-- The sign-in code last sent to a number with no account behind it: how it
-- went, never the code.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signup_code(p_number text)
RETURNS TABLE (via text, at timestamptz, expires_at timestamptz, sends int, failures int, locked_until timestamptz, proven boolean, went boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT c.sent_via, c.created_at, c.expires_at, c.sends, c.failures, c.locked_until, c.proven_at IS NOT NULL,
      CASE WHEN c.send_failed_at IS NOT NULL THEN false WHEN c.sent_at IS NOT NULL THEN true END
    FROM phone_codes c WHERE c.number = p_number AND c.purpose = 'sign_in' AND c.user_id IS NULL;
END
$$;
-- +goose StatementEnd

-- The terms and privacy notices one person was asked to agree to.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_terms(p_person uuid) RETURNS TABLE (document text, version text, channel text, asked_at timestamptz, accepted_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT a.document, a.version, a.channel, a.asked_at, a.accepted_at FROM terms_acceptances a WHERE a.user_id = p_person
    ORDER BY COALESCE(a.accepted_at, a.asked_at) DESC, a.document DESC LIMIT 40;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_signup_tried(text, text, bytea)', 'taskiem_signup_tries_purge()', 'taskiem_ops_signups()',
    'taskiem_ops_signup_tries(bytea)', 'taskiem_ops_signup_code(text)', 'taskiem_ops_terms(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE ALL ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_terms(uuid);
DROP FUNCTION taskiem_ops_signup_code(text);
DROP FUNCTION taskiem_ops_signup_tries(bytea);
DROP FUNCTION taskiem_ops_signups();
DROP FUNCTION taskiem_signup_tries_purge();
DROP FUNCTION taskiem_signup_tried(text, text, bytea);
DROP TABLE signup_tries;
