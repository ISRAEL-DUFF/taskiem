-- Taskiem's own totals, a row for each day (engine/totals): how many
-- businesses and people there are, and what they sold, ran and moved. The
-- scheduler counts each business in its own scope and writes only the
-- sums; the operator console reads only this.
-- +goose Up
CREATE TABLE platform_totals (
  day        date PRIMARY KEY,
  flows      jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(flows) = 'object'), -- what happened that day
  levels     jsonb CHECK (jsonb_typeof(levels) = 'object'),                      -- what there was; null for a day before the first count
  counted    int NOT NULL,
  missed     int NOT NULL,             -- businesses that could not be read: not in the figures
  counted_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE platform_totals ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform_totals FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON platform_totals TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON platform_totals TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON platform_totals FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON platform_totals TO taskiem_dispatch;

-- Every business and money space, the closed ones too: what they did is
-- still in the days they did it. A field agent's workspace is not a business.
-- +goose StatementBegin
CREATE FUNCTION taskiem_totals_tenants()
RETURNS TABLE (id uuid, kind text, status text, created_at timestamptz, plan_id text, subscription_status text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.kind, t.status, t.created_at, s.plan_id, s.status
    FROM tenants t LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE NOT EXISTS (SELECT 1 FROM agents a WHERE a.workspace_id = t.id) ORDER BY t.id
$$;
-- +goose StatementEnd

-- Accounts made on each Lagos day since p_from, and with no day how many
-- there are. Numbers only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_totals_people(p_from date)
RETURNS TABLE (day date, n bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (u.created_at AT TIME ZONE 'Africa/Lagos')::date, count(*) FROM users u
   WHERE u.created_at >= p_from::timestamp AT TIME ZONE 'Africa/Lagos' GROUP BY 1
  UNION ALL
  SELECT NULL, count(*) FROM users u WHERE u.status = 'active' AND u.deleted_at IS NULL
$$;
-- +goose StatementEnd

-- A figure not counted this time (flows) stays as it was; what there is
-- (levels) is replaced, or left when p_levels is null. A round that missed
-- more businesses than the last does not replace its day, until that is a
-- day old: an hour's trouble does not lower the figures, and a business
-- that can never be read does not stop them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_totals_put(p_day date, p_flows jsonb, p_levels jsonb, p_counted int, p_missed int)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO platform_totals AS p (day, flows, levels, counted, missed) VALUES (p_day, p_flows, p_levels, p_counted, p_missed)
  ON CONFLICT (day) DO UPDATE SET flows = p.flows || EXCLUDED.flows, levels = COALESCE(EXCLUDED.levels, p.levels),
    counted = EXCLUDED.counted, missed = EXCLUDED.missed, counted_at = now()
    WHERE p.missed >= EXCLUDED.missed OR p.counted_at < now() - interval '1 day'
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_totals(p_from date, p_to date)
RETURNS TABLE (day date, flows jsonb, levels jsonb, counted int, missed int, counted_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.day, p.flows, p.levels, p.counted, p.missed, p.counted_at FROM platform_totals p
   WHERE p.day BETWEEN p_from AND p_to ORDER BY p.day LIMIT 400
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_totals_tenants()', 'taskiem_totals_people(date)', 'taskiem_totals_put(date, jsonb, jsonb, int, int)', 'taskiem_ops_totals(date, date)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_totals(date, date);
DROP FUNCTION taskiem_totals_put(date, jsonb, jsonb, int, int);
DROP FUNCTION taskiem_totals_people(date);
DROP FUNCTION taskiem_totals_tenants();
DROP TABLE platform_totals;
