-- Staff change a business's plan, trial and limits from its page
-- (docs/operator-console.md#plans-trials-and-limits). A limit they raise is
-- raised until a date, and then goes back to what it was.
-- +goose Up
CREATE TABLE limit_raises (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants (id),
  limit_key   text NOT NULL,
  value       double precision NOT NULL CHECK (value >= 0),
  -- The business's own value before (tenant_limits), null when it had none:
  -- what the limit goes back to.
  before      double precision,
  until       timestamptz NOT NULL,
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  raised_by   text NOT NULL,
  raised_at   timestamptz NOT NULL DEFAULT now(),
  ended_at    timestamptz,
  -- over: its date came; replaced: another value was set; outgrown: the
  -- plan allows as much; stopped: staff ended it.
  ended_how   text CHECK (ended_how IN ('over', 'replaced', 'outgrown', 'stopped')),
  CHECK ((ended_at IS NULL) = (ended_how IS NULL))
);
CREATE UNIQUE INDEX limit_raises_open ON limit_raises (tenant_id, limit_key) WHERE ended_at IS NULL;
CREATE INDEX limit_raises_tenant ON limit_raises (tenant_id, raised_at DESC);
ALTER TABLE limit_raises ENABLE ROW LEVEL SECURITY;
ALTER TABLE limit_raises FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON limit_raises FOR SELECT TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON limit_raises TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT ON limit_raises TO taskiem_app;
GRANT SELECT (id, tenant_id, limit_key, value, before, until, ended_at), INSERT, UPDATE ON limit_raises TO taskiem_dispatch;

-- How many days staff have added to a business's trial, of the 14 they may.
ALTER TABLE subscriptions ADD COLUMN trial_extended_days int NOT NULL DEFAULT 0 CHECK (trial_extended_days BETWEEN 0 AND 14);
-- A plan given free until a day: what the business had paid for (or its
-- trial) runs to paid_until, whatever is given meanwhile; and when it was
-- on a plan free with no end, it goes back to that one.
ALTER TABLE subscriptions ADD COLUMN paid_until timestamptz, ADD COLUMN comp_then_free boolean NOT NULL DEFAULT false;

-- Raises a limit until a date. One already raised keeps what it goes back
-- to, unless the limit was set to something else since.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_raise_limit(p_id uuid, p_tenant uuid, p_key text, p_value double precision, p_until timestamptz, p_reason text, p_by text)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_now double precision;
  v_open record;
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  IF p_until <= now() THEN
    RAISE EXCEPTION 'the end date has passed' USING ERRCODE = '22023';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('taskiem_limits:' || p_tenant, 0));
  SELECT (to_jsonb(l) ->> p_key)::double precision INTO v_now FROM tenant_limits l WHERE l.tenant_id = p_tenant;
  UPDATE limit_raises SET ended_at = now(), ended_how = 'replaced' WHERE tenant_id = p_tenant AND limit_key = p_key AND ended_at IS NULL RETURNING id, value, before INTO v_open;
  IF v_open.id IS NOT NULL AND v_open.value IS NOT DISTINCT FROM v_now THEN
    v_now := v_open.before;
  END IF;
  PERFORM taskiem_limits_apply(p_tenant, jsonb_build_object(p_key, p_value), p_by);
  INSERT INTO limit_raises (id, tenant_id, limit_key, value, before, until, reason, raised_by)
    VALUES (p_id, p_tenant, p_key, p_value, v_now, p_until, p_reason, p_by);
END
$$;
-- +goose StatementEnd

-- Ends a raise: the limit goes back to what it was, unless it was set to
-- something else since. False when it had ended already.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_end_raise(p_tenant uuid, p_id uuid, p_how text, p_by text)
RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v record;
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('taskiem_limits:' || p_tenant, 0));
  UPDATE limit_raises SET ended_at = now(), ended_how = p_how WHERE id = p_id AND tenant_id = p_tenant AND ended_at IS NULL RETURNING id, limit_key, value, before INTO v;
  IF v.id IS NULL THEN
    RETURN false;
  END IF;
  IF (SELECT (to_jsonb(l) ->> v.limit_key)::double precision FROM tenant_limits l WHERE l.tenant_id = p_tenant) IS NOT DISTINCT FROM v.value THEN
    PERFORM taskiem_limits_apply(p_tenant, jsonb_build_object(v.limit_key, v.before), p_by);
  END IF;
  RETURN true;
END
$$;
-- +goose StatementEnd

-- Every raise still open, for the job that ends them.
CREATE FUNCTION taskiem_open_raises() RETURNS TABLE (tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.tenant_id, r.id FROM limit_raises r WHERE r.ended_at IS NULL ORDER BY r.until LIMIT 10000
$$;

-- A limit set for good ends its raise: nothing goes back later.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_set_tenant_limits(p_tenant uuid, p_values jsonb, p_by text)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('taskiem_limits:' || p_tenant, 0));
  PERFORM taskiem_limits_apply(p_tenant, p_values, p_by);
  UPDATE limit_raises SET ended_at = now(), ended_how = 'replaced' WHERE tenant_id = p_tenant AND ended_at IS NULL AND p_values ? limit_key;
END
$$;
-- +goose StatementEnd

-- The same for a limit a partner sets for its sub-tenant.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_set_tenant_limits(p_tenant uuid, p_values jsonb, p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = public, pg_temp
AS $$
DECLARE
  v_parent uuid;
  v_over text;
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  SELECT parent_id INTO v_parent FROM tenants WHERE id = p_tenant;
  IF v_parent IS NULL THEN
    RAISE EXCEPTION 'the limits of an organisation that is not a sub-tenant are set by an operator' USING ERRCODE = '42501';
  END IF;
  IF jsonb_typeof(p_values) <> 'object' THEN
    RAISE EXCEPTION 'limits are an object' USING ERRCODE = '22023';
  END IF;
  SELECT string_agg(r.key, ', ' ORDER BY r.key) INTO v_over
    FROM jsonb_each(p_values) r
    JOIN jsonb_each(jsonb_strip_nulls((SELECT to_jsonb(pl) - 'tenant_id' - 'updated_by' - 'updated_at' FROM tenant_limits pl WHERE pl.tenant_id = v_parent))) c
      ON c.key = r.key
   WHERE jsonb_typeof(r.value) <> 'null'
     AND CASE WHEN r.key = 'container_minutes_monthly' THEN (r.value::text)::numeric > (c.value::text)::numeric
              ELSE (c.value::text)::numeric > 0 AND ((r.value::text)::numeric <= 0 OR (r.value::text)::numeric > (c.value::text)::numeric)
         END;
  IF v_over IS NOT NULL THEN
    RAISE EXCEPTION 'a sub-tenant''s limits cannot exceed its partner''s (%)', v_over USING ERRCODE = '42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('taskiem_limits:' || p_tenant, 0));
  PERFORM taskiem_limits_apply(p_tenant, p_values, p_by);
  UPDATE limit_raises SET ended_at = now(), ended_how = 'replaced' WHERE tenant_id = p_tenant AND ended_at IS NULL AND p_values ? limit_key;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_raise_limit(uuid, uuid, text, double precision, timestamptz, text, text)', 'taskiem_ops_end_raise(uuid, uuid, text, text)', 'taskiem_open_raises()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Limits still raised go back first: nothing would end them any more.
-- +goose StatementBegin
DO $$
DECLARE r limit_raises;
BEGIN
  FOR r IN SELECT * FROM limit_raises WHERE ended_at IS NULL LOOP
    EXECUTE format('UPDATE tenant_limits SET %I = $1 WHERE tenant_id = $2 AND %I = $3', r.limit_key, r.limit_key) USING r.before, r.tenant_id, r.value;
  END LOOP;
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_set_tenant_limits(p_tenant uuid, p_values jsonb, p_by text)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  PERFORM taskiem_limits_apply(p_tenant, p_values, p_by);
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_set_tenant_limits(p_tenant uuid, p_values jsonb, p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = public, pg_temp
AS $$
DECLARE
  v_parent uuid;
  v_over text;
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % is not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  SELECT parent_id INTO v_parent FROM tenants WHERE id = p_tenant;
  IF v_parent IS NULL THEN
    RAISE EXCEPTION 'the limits of an organisation that is not a sub-tenant are set by an operator' USING ERRCODE = '42501';
  END IF;
  IF jsonb_typeof(p_values) <> 'object' THEN
    RAISE EXCEPTION 'limits are an object' USING ERRCODE = '22023';
  END IF;
  SELECT string_agg(r.key, ', ' ORDER BY r.key) INTO v_over
    FROM jsonb_each(p_values) r
    JOIN jsonb_each(jsonb_strip_nulls((SELECT to_jsonb(pl) - 'tenant_id' - 'updated_by' - 'updated_at' FROM tenant_limits pl WHERE pl.tenant_id = v_parent))) c
      ON c.key = r.key
   WHERE jsonb_typeof(r.value) <> 'null'
     AND CASE WHEN r.key = 'container_minutes_monthly' THEN (r.value::text)::numeric > (c.value::text)::numeric
              ELSE (c.value::text)::numeric > 0 AND ((r.value::text)::numeric <= 0 OR (r.value::text)::numeric > (c.value::text)::numeric)
         END;
  IF v_over IS NOT NULL THEN
    RAISE EXCEPTION 'a sub-tenant''s limits cannot exceed its partner''s (%)', v_over USING ERRCODE = '42501';
  END IF;
  PERFORM taskiem_limits_apply(p_tenant, p_values, p_by);
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_open_raises();
DROP FUNCTION taskiem_ops_end_raise(uuid, uuid, text, text);
DROP FUNCTION taskiem_ops_raise_limit(uuid, uuid, text, double precision, timestamptz, text, text);
ALTER TABLE subscriptions DROP COLUMN comp_then_free, DROP COLUMN paid_until, DROP COLUMN trial_extended_days;
DROP TABLE limit_raises;
