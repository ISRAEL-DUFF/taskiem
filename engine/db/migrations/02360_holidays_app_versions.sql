-- Public holidays staff give, the phone app's versions in use and the lowest
-- one served, and how reading payouts and terminals goes
-- (docs/operator-console.md#public-holidays, #payout-reads, #app-versions).
-- +goose Up
CREATE TABLE public_holidays (
  day      date PRIMARY KEY, -- in Lagos
  name     text NOT NULL CHECK (length(name) BETWEEN 2 AND 60),
  added_by text NOT NULL,
  added_at timestamptz NOT NULL DEFAULT now()
);
-- The last is the one in force.
CREATE TABLE app_minimums (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  version     text NOT NULL CHECK (version ~ '^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}$'),
  was         text NOT NULL,
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  asked_by    text NOT NULL,
  approved_by text NOT NULL,
  set_at      timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['public_holidays', 'app_minimums'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY no_direct_access ON %I TO taskiem_app USING (false) WITH CHECK (false)', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
  END LOOP;
END $$;
-- +goose StatementEnd
GRANT SELECT, INSERT, DELETE ON public_holidays TO taskiem_dispatch;
GRANT SELECT, INSERT ON app_minimums TO taskiem_dispatch;

-- The version the app on this phone said it is, with its use.
ALTER TABLE sessions ADD COLUMN app_version text CHECK (app_version ~ '^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}$');
GRANT SELECT (app_version), UPDATE (app_version) ON sessions TO taskiem_dispatch;

DROP FUNCTION taskiem_auth_session_touch(bytea);
-- As in 00424, with the version; and a browser's use is written down too,
-- though only a phone's session is renewed by it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_session_touch(p_hash bytea, p_app text DEFAULT NULL)
RETURNS void
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE sessions
     SET expires_at = CASE WHEN device_id IS NULL THEN expires_at ELSE least(now() + interval '30 days', created_at + interval '180 days') END,
         last_used_at = now(),
         app_version = CASE WHEN device_id IS NOT NULL THEN COALESCE(p_app, app_version) END
   WHERE token_hash = p_hash
     AND revoked_at IS NULL AND expires_at > now()
     AND (last_used_at IS NULL OR last_used_at < now() - interval '1 hour')
$$;
-- +goose StatementEnd

-- Going to another business keeps it: as in 00448, with app_version.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_session_move(p_old bytea, p_new bytea, p_tenant uuid, p_ip text)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n int;
BEGIN
  WITH old AS (
    UPDATE sessions s SET revoked_at = now()
     WHERE s.token_hash = p_old AND s.revoked_at IS NULL AND s.expires_at > now()
       AND (p_tenant IS NULL OR EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
                                         WHERE m.user_id = s.user_id AND m.tenant_id = p_tenant))
    RETURNING s.user_id, s.created_at, s.expires_at, s.auth_method, s.device_id, s.device_name, s.device_platform, s.last_used_at, s.app_version)
  INSERT INTO sessions (token_hash, user_id, tenant_id, created_at, expires_at, ip, auth_method, device_id, device_name, device_platform, last_used_at, app_version)
  SELECT p_new, o.user_id, p_tenant, o.created_at, o.expires_at, p_ip, o.auth_method, o.device_id, o.device_name, o.device_platform, o.last_used_at, o.app_version FROM old o;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n = 1;
END
$$;
-- +goose StatementEnd

-- The version said while signing in to the person's own side.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_session_app(p_hash bytea, p_app text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE sessions SET app_version = p_app WHERE token_hash = p_hash AND device_id IS NOT NULL
$$;
-- +goose StatementEnd

-- Reading payouts: who each is for, and how it goes; never an amount.
GRANT SELECT (name, last_ok_at, failures, last_error) ON money_settlement_reads TO taskiem_dispatch;
CREATE POLICY dispatch ON money_terminal_reads FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, channel, terminal, failures, last_error) ON money_terminal_reads TO taskiem_dispatch;

DROP FUNCTION taskiem_content();
-- +goose StatementBegin
CREATE FUNCTION taskiem_content()
RETURNS TABLE (translations text, hidden text[], terms text, privacy text, holidays jsonb, app_minimum text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (SELECT count(*) || '/' || count(l.undone_at) || '/' || COALESCE(extract(epoch FROM max(greatest(l.loaded_at, l.undone_at)))::text, '') FROM translation_loads l),
         COALESCE((SELECT array_agg(h.template_id ORDER BY h.template_id) FROM hidden_templates h), '{}'),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'terms' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'privacy' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date),
         COALESCE((SELECT jsonb_object_agg(p.day::text, p.name) FROM public_holidays p), '{}'),
         (SELECT m.version FROM app_minimums m ORDER BY m.id DESC LIMIT 1)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_holidays()
RETURNS TABLE (day date, name text, added_by text, added_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT p.day, p.name, p.added_by, p.added_at FROM public_holidays p ORDER BY p.day DESC LIMIT 400;
END $$;
-- +goose StatementEnd

-- Adds a day (p_name), or takes one off (null); whether it changed anything.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_holiday_set(p_day date, p_name text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_name IS NULL THEN
    DELETE FROM public_holidays p WHERE p.day = p_day;
  ELSE
    INSERT INTO public_holidays (day, name, added_by) VALUES (p_day, p_name, p_by) ON CONFLICT DO NOTHING;
  END IF;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- Phones used in the last 30 days, each once, by what its app last said it is;
-- null is an app from before it said.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_app_versions()
RETURNS TABLE (version text, android bigint, ios bigint, latest timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT p.v, count(*) FILTER (WHERE p.os = 'android'), count(*) FILTER (WHERE p.os = 'ios'), max(p.used)
    FROM (SELECT DISTINCT ON (s.device_id) s.app_version AS v, s.device_platform AS os, s.last_used_at AS used FROM sessions s
           WHERE s.device_id IS NOT NULL AND s.last_used_at > now() - interval '30 days' ORDER BY s.device_id, s.last_used_at DESC) p
   GROUP BY p.v;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_app_minimums()
RETURNS TABLE (version text, was text, reason text, asked_by text, approved_by text, set_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT m.version, m.was, m.reason, m.asked_by, m.approved_by, m.set_at FROM app_minimums m ORDER BY m.id DESC LIMIT 50;
END $$;
-- +goose StatementEnd

-- False when another was set since the one it was asked against (p_last; null
-- is none was ever set here).
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_app_minimum_set(p_version text, p_was text, p_last text, p_reason text, p_asked text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  PERFORM pg_advisory_xact_lock(hashtextextended('app_minimums', 0));
  IF (SELECT m.version FROM app_minimums m ORDER BY m.id DESC LIMIT 1) IS DISTINCT FROM p_last THEN
    RETURN false;
  END IF;
  INSERT INTO app_minimums (version, was, reason, asked_by, approved_by) VALUES (p_version, p_was, p_reason, p_asked, p_by);
  RETURN true;
END $$;
-- +goose StatementEnd

-- Each connected payment company whose payouts or terminals are read, and how
-- the last reads went. Three failures running is what its business is told of.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_payout_reads()
RETURNS TABLE (tenant_id uuid, business text, connector text, account text, failures int, said text, last_ok_at timestamptz, last_run_at timestamptz,
               terminals bigint, terminals_failing bigint, terminal_said text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT r.tenant_id, t.name, split_part(r.channel, '/', 1), substr(r.channel, strpos(r.channel, '/') + 1), r.failures, r.last_error, r.last_ok_at, r.last_run_at,
         x.n, x.bad, x.said
    FROM money_settlement_reads r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'
    CROSS JOIN LATERAL (SELECT count(*) AS n, count(*) FILTER (WHERE m.failures >= 3) AS bad, max(m.last_error) FILTER (WHERE m.failures >= 3) AS said
      FROM money_terminal_reads m WHERE m.tenant_id = r.tenant_id AND m.channel = r.channel) x
   WHERE EXISTS (SELECT 1 FROM connections k WHERE k.tenant_id = r.tenant_id AND k.environment = 'prod' AND k.status = 'active' AND k.connector || '/' || k.name = r.channel)
   ORDER BY t.name, r.channel;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_content()', 'taskiem_auth_session_touch(bytea, text)', 'taskiem_auth_session_app(bytea, text)', 'taskiem_ops_holidays()', 'taskiem_ops_holiday_set(date, text, text)',
    'taskiem_ops_app_versions()', 'taskiem_ops_app_minimums()', 'taskiem_ops_app_minimum_set(text, text, text, text, text, text)', 'taskiem_ops_payout_reads()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION taskiem_content() TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_auth_session_app(bytea, text);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_session_move(p_old bytea, p_new bytea, p_tenant uuid, p_ip text)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n int;
BEGIN
  WITH old AS (
    UPDATE sessions s SET revoked_at = now()
     WHERE s.token_hash = p_old AND s.revoked_at IS NULL AND s.expires_at > now()
       AND (p_tenant IS NULL OR EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
                                         WHERE m.user_id = s.user_id AND m.tenant_id = p_tenant))
    RETURNING s.user_id, s.created_at, s.expires_at, s.auth_method, s.device_id, s.device_name, s.device_platform, s.last_used_at)
  INSERT INTO sessions (token_hash, user_id, tenant_id, created_at, expires_at, ip, auth_method, device_id, device_name, device_platform, last_used_at)
  SELECT p_new, o.user_id, p_tenant, o.created_at, o.expires_at, p_ip, o.auth_method, o.device_id, o.device_name, o.device_platform, o.last_used_at FROM old o;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n = 1;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_ops_payout_reads();
DROP FUNCTION taskiem_ops_app_minimum_set(text, text, text, text, text, text);
DROP FUNCTION taskiem_ops_app_minimums();
DROP FUNCTION taskiem_ops_app_versions();
DROP FUNCTION taskiem_ops_holiday_set(date, text, text);
DROP FUNCTION taskiem_ops_holidays();
DROP FUNCTION taskiem_content();
-- +goose StatementBegin
CREATE FUNCTION taskiem_content()
RETURNS TABLE (translations text, hidden text[], terms text, privacy text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (SELECT count(*) || '/' || count(l.undone_at) || '/' || COALESCE(extract(epoch FROM max(greatest(l.loaded_at, l.undone_at)))::text, '') FROM translation_loads l),
         COALESCE((SELECT array_agg(h.template_id ORDER BY h.template_id) FROM hidden_templates h), '{}'),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'terms' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'privacy' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date)
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_auth_session_touch(bytea, text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_session_touch(p_hash bytea)
RETURNS void
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE sessions
     SET expires_at = least(now() + interval '30 days', created_at + interval '180 days'),
         last_used_at = now()
   WHERE token_hash = p_hash AND device_id IS NOT NULL
     AND revoked_at IS NULL AND expires_at > now()
     AND (last_used_at IS NULL OR last_used_at < now() - interval '1 hour')
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_content()', 'taskiem_auth_session_touch(bytea)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION taskiem_content() TO taskiem_public;
REVOKE SELECT (tenant_id, channel, terminal, failures, last_error) ON money_terminal_reads FROM taskiem_dispatch;
DROP POLICY dispatch ON money_terminal_reads;
REVOKE SELECT (name, last_ok_at, failures, last_error) ON money_settlement_reads FROM taskiem_dispatch;
ALTER TABLE sessions DROP COLUMN app_version;
DROP TABLE app_minimums;
DROP TABLE public_holidays;
