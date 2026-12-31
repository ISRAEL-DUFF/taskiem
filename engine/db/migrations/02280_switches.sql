-- What staff switched off for everyone in an emergency
-- (docs/operator-console.md#emergency-switches): new accounts, publishing,
-- AI, or one connected service. Payments out have holds of their own (02120).
-- +goose Up
CREATE TABLE platform_switches (
  id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  what    text NOT NULL CHECK (what IN ('signup', 'publishing', 'ai', 'connector')),
  name    text NOT NULL DEFAULT '' CHECK (length(name) <= 100),       -- the connector
  reason  text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  off_by  text NOT NULL,
  off_at  timestamptz NOT NULL DEFAULT now(),
  on_by   text,
  on_why  text CHECK (length(on_why) BETWEEN 1 AND 500),
  on_at   timestamptz,
  CHECK ((what = 'connector') = (name <> '')),
  CHECK (num_nonnulls(on_by, on_why, on_at) IN (0, 3))
);
CREATE UNIQUE INDEX platform_switches_one ON platform_switches (what, name) WHERE on_at IS NULL;
CREATE INDEX platform_switches_off ON platform_switches (off_at DESC);
ALTER TABLE platform_switches ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform_switches FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON platform_switches TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON platform_switches TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON platform_switches FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON platform_switches TO taskiem_dispatch;

-- What is off now: only what, never why or by whom.
-- +goose StatementBegin
CREATE FUNCTION taskiem_switched_off() RETURNS TABLE (what text, name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.what, s.name FROM platform_switches s WHERE s.on_at IS NULL
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_switches(p_past boolean)
RETURNS TABLE (id uuid, what text, name text, reason text, off_by text, off_at timestamptz, on_by text, on_why text, on_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.id, s.what, s.name, s.reason, s.off_by, s.off_at, s.on_by, s.on_why, s.on_at
                 FROM platform_switches s WHERE (s.on_at IS NOT NULL) = p_past ORDER BY s.off_at DESC LIMIT 100;
END $$;
-- +goose StatementEnd

-- Null when it is off already.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_switch_off(p_what text, p_name text, p_reason text, p_by text) RETURNS uuid
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO platform_switches (what, name, reason, off_by) VALUES (p_what, p_name, left(btrim(p_reason), 500), p_by)
    ON CONFLICT DO NOTHING RETURNING platform_switches.id INTO v;
  RETURN v;
END $$;
-- +goose StatementEnd

-- False when it was on already.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_switch_on(p_id uuid, p_why text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE platform_switches SET on_by = p_by, on_why = left(btrim(p_why), 500), on_at = now() WHERE id = p_id AND on_at IS NULL;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- A way to sign up is paused by itself, or with all of them.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_signup_paused(p_way text) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  RETURN EXISTS (SELECT 1 FROM signup_pauses p WHERE p.way = p_way)
      OR EXISTS (SELECT 1 FROM platform_switches s WHERE s.what = 'signup' AND s.on_at IS NULL);
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_switched_off()', 'taskiem_ops_switches(boolean)', 'taskiem_ops_switch_off(text, text, text, text)', 'taskiem_ops_switch_on(uuid, text, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
-- A family page's question by voice is put into words on the public host.
GRANT EXECUTE ON FUNCTION taskiem_switched_off() TO taskiem_public;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_signup_paused(p_way text) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  RETURN EXISTS (SELECT 1 FROM signup_pauses p WHERE p.way = p_way);
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_ops_switch_on(uuid, text, text);
DROP FUNCTION taskiem_ops_switch_off(text, text, text, text);
DROP FUNCTION taskiem_ops_switches(boolean);
DROP FUNCTION taskiem_switched_off();
DROP TABLE platform_switches;
