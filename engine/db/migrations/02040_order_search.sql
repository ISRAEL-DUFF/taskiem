-- Staff find an order by its whole number, and see which businesses owe a
-- customer a refund (docs/operator-console.md#find-an-order). What is on the
-- order's page is read in the business's own scope (api/ops_orders.go);
-- here is only whose it is, and counts.
-- +goose Up
GRANT SELECT (part_refunded_kobo) ON storefront_orders TO taskiem_dispatch;
GRANT SELECT (order_id, status, at) ON storefront_order_steps TO taskiem_dispatch;
GRANT SELECT (tenant_id, order_id, amount_kobo, status, created_at) ON order_part_refunds TO taskiem_dispatch;
CREATE POLICY dispatch_read ON storefront_order_steps FOR SELECT TO taskiem_dispatch USING (true);
CREATE POLICY dispatch_read ON order_part_refunds FOR SELECT TO taskiem_dispatch USING (true);
CREATE INDEX storefront_orders_refund_due ON storefront_orders (updated_at) WHERE status = 'refund_due';
CREATE INDEX order_part_refunds_open ON order_part_refunds (created_at) WHERE status <> 'refunded';

-- What staff asked a business to look at, and when: never twice in a day.
CREATE TABLE staff_nudges (
  tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
  what      text NOT NULL CHECK (length(what) BETWEEN 1 AND 200),
  at        timestamptz NOT NULL DEFAULT now(),
  by        text NOT NULL,
  PRIMARY KEY (tenant_id, what)
);
ALTER TABLE staff_nudges ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff_nudges FORCE ROW LEVEL SECURITY;
GRANT SELECT, INSERT, UPDATE ON staff_nudges TO taskiem_dispatch;
CREATE POLICY no_direct_access ON staff_nudges FOR ALL TO taskiem_app USING (false);
CREATE POLICY dispatch ON staff_nudges TO taskiem_dispatch USING (true) WITH CHECK (true);

-- Whose order a number is: numbers are never given twice.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_order_of(p_reference text) RETURNS TABLE (tenant_id uuid, order_id uuid)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT o.tenant_id, o.id FROM storefront_orders o WHERE o.reference = upper(btrim(p_reference));
END
$$;
-- +goose StatementEnd

-- The businesses that owe a customer money back, the longest first. A
-- refund waits from when its order came to owe it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_refunds_owed(p_limit int, p_offset int)
RETURNS TABLE (tenant_id uuid, tenant_name text, tenant_status text, owed bigint, kobo bigint, oldest timestamptz, orders text[], asked_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH owed AS (
    SELECT o.tenant_id AS t, o.reference AS ref, GREATEST(COALESCE(NULLIF(o.paid_kobo, 0), o.deposit_kobo, o.total_kobo) - o.part_refunded_kobo, 0) AS k,
           COALESCE((SELECT max(s.at) FROM storefront_order_steps s WHERE s.order_id = o.id AND s.status = 'refund_due'), o.updated_at) AS since
      FROM storefront_orders o WHERE o.status = 'refund_due'
    UNION ALL
    SELECT r.tenant_id, o.reference, r.amount_kobo, r.created_at FROM order_part_refunds r JOIN storefront_orders o ON o.id = r.order_id WHERE r.status <> 'refunded')
  SELECT x.t, t.name, t.status, count(*), sum(x.k)::bigint, min(x.since), (array_agg(DISTINCT x.ref))[1:20],
         (SELECT n.at FROM staff_nudges n WHERE n.tenant_id = x.t AND n.what = 'refunds')
    FROM owed x JOIN tenants t ON t.id = x.t WHERE t.status <> 'deleted' GROUP BY x.t, t.name, t.status
   ORDER BY min(x.since), x.t LIMIT LEAST(GREATEST(p_limit, 1), 200) OFFSET GREATEST(p_offset, 0);
END
$$;
-- +goose StatementEnd

-- Refunds that wait longer than p_after: how many, and since when.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_refunds_waiting(p_after interval) RETURNS TABLE (owed bigint, oldest timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT count(*), min(x.since) FROM (
    SELECT o.tenant_id AS t, COALESCE((SELECT max(s.at) FROM storefront_order_steps s WHERE s.order_id = o.id AND s.status = 'refund_due'), o.updated_at) AS since
      FROM storefront_orders o WHERE o.status = 'refund_due'
    UNION ALL SELECT r.tenant_id, r.created_at FROM order_part_refunds r WHERE r.status <> 'refunded') x
    JOIN tenants t ON t.id = x.t AND t.status <> 'deleted' WHERE x.since < now() - p_after;
END
$$;
-- +goose StatementEnd

-- Notes that a business was asked now; false when it was within p_every.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_nudge(p_tenant uuid, p_what text, p_by text, p_every interval) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO staff_nudges (tenant_id, what, by) VALUES (p_tenant, p_what, p_by)
    ON CONFLICT ON CONSTRAINT staff_nudges_pkey DO UPDATE SET at = now(), by = EXCLUDED.by WHERE staff_nudges.at < now() - p_every;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_nudged(p_tenant uuid, p_what text) RETURNS timestamptz
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN (SELECT n.at FROM staff_nudges n WHERE n.tenant_id = p_tenant AND n.what = p_what);
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_order_of(text)', 'taskiem_ops_refunds_owed(int, int)', 'taskiem_ops_refunds_waiting(interval)',
    'taskiem_ops_nudge(uuid, text, text, interval)', 'taskiem_ops_nudged(uuid, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_nudged(uuid, text), taskiem_ops_nudge(uuid, text, text, interval), taskiem_ops_refunds_waiting(interval), taskiem_ops_refunds_owed(int, int), taskiem_ops_order_of(text);
DROP TABLE staff_nudges;
DROP INDEX order_part_refunds_open, storefront_orders_refund_due;
DROP POLICY dispatch_read ON order_part_refunds;
DROP POLICY dispatch_read ON storefront_order_steps;
REVOKE SELECT (order_id, status, at) ON storefront_order_steps FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, order_id, amount_kobo, status, created_at) ON order_part_refunds FROM taskiem_dispatch;
REVOKE SELECT (part_refunded_kobo) ON storefront_orders FROM taskiem_dispatch;
