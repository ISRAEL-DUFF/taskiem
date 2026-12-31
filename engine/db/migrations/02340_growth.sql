-- Growth in the operator console (docs/operator-console.md#growth): how many
-- trials went on to pay, and which businesses go quiet. The totals job
-- (engine/totals) reads each business in its own scope and keeps one row for
-- it: days, never what it did, sold or was paid.
-- +goose Up
CREATE TABLE tenant_activity (
  tenant_id     uuid PRIMARY KEY REFERENCES tenants(id),
  -- Of the last 62 days, today included: how many it did anything on, and the
  -- last. None is null.
  active_days   int NOT NULL CHECK (active_days >= 0),
  last_day      date,
  used          text[] NOT NULL DEFAULT '{}', -- parts of Taskiem it used in those days
  trial_started date,                         -- null: not one that is billed
  first_paid    date,                         -- the first time it paid Taskiem anything
  counted_at    timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE tenant_activity ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_activity FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON tenant_activity TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON tenant_activity TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON tenant_activity FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON tenant_activity TO taskiem_dispatch;
CREATE INDEX tenant_activity_last ON tenant_activity (last_day);

-- +goose StatementBegin
CREATE FUNCTION taskiem_totals_activity_put(p_rows jsonb)
RETURNS void LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO tenant_activity AS a (tenant_id, active_days, last_day, used, trial_started, first_paid)
  SELECT x.tenant_id, x.active_days, x.last_day, COALESCE(x.used, '{}'), x.trial_started, x.first_paid
    FROM jsonb_to_recordset(p_rows) AS x(tenant_id uuid, active_days int, last_day date, used text[], trial_started date, first_paid date)
  ON CONFLICT (tenant_id) DO UPDATE SET active_days = EXCLUDED.active_days, last_day = EXCLUDED.last_day, used = EXCLUDED.used,
    trial_started = EXCLUDED.trial_started, first_paid = EXCLUDED.first_paid, counted_at = now()
$$;
-- +goose StatementEnd

-- Trials by the month they began in Lagos, the last twelve, newest first. One
-- that paid is paid, whatever came after; of the rest, one still on its trial
-- or given its plan free is said apart. A business that closed is counted as
-- it was.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_trials()
RETURNS TABLE (month text, started bigint, paid bigint, on_trial bigint, free bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT to_char(a.trial_started, 'YYYY-MM'), count(*), count(a.first_paid),
         count(*) FILTER (WHERE a.first_paid IS NULL AND s.status = 'trial' AND s.trial_end > now() AND t.status <> 'deleted'),
         count(*) FILTER (WHERE a.first_paid IS NULL AND s.status = 'comped')
    FROM tenant_activity a JOIN tenants t ON t.id = a.tenant_id LEFT JOIN subscriptions s ON s.tenant_id = a.tenant_id
   WHERE a.trial_started >= (date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') - interval '11 months')::date
   GROUP BY 1 ORDER BY 1 DESC;
END $$;
-- +goose StatementEnd

-- Businesses going quiet: used on 3 days or more of the last 62, and on none
-- of the last 14. One with nothing in all 62 is gone, not going. A white-label
-- partner's are the partner's to ask.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_quiet(p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, plan_id text, subscription_status text, last_day date, active_days int, used text[], case_open boolean, total bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT t.id, t.name, s.plan_id, s.status, a.last_day, a.active_days, a.used,
         EXISTS (SELECT 1 FROM support_cases c WHERE c.tenant_id = t.id AND c.state <> 'closed'), count(*) OVER ()
    FROM tenant_activity a JOIN tenants t ON t.id = a.tenant_id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE t.status = 'active' AND t.kind <> 'personal' AND a.active_days >= 3
     AND a.last_day <= (now() AT TIME ZONE 'Africa/Lagos')::date - 14 AND a.last_day > (now() AT TIME ZONE 'Africa/Lagos')::date - 62
     AND NOT EXISTS (SELECT 1 FROM partners p JOIN embed_apps e ON e.tenant_id = p.tenant_id AND e.status = 'active' AND e.white_label
                      WHERE p.tenant_id = t.parent_id AND 'white_label' = ANY (p.capabilities))
   ORDER BY a.active_days DESC, a.last_day DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 200) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_totals_activity_put(jsonb)', 'taskiem_ops_trials()', 'taskiem_ops_quiet(int, int)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_quiet(int, int);
DROP FUNCTION taskiem_ops_trials();
DROP FUNCTION taskiem_totals_activity_put(jsonb);
DROP TABLE tenant_activity;
