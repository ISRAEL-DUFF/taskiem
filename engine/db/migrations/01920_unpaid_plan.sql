-- An unpaid plan keeps the essentials running (the admin platform plan's
-- step 0.9; docs/billing.md#an-unpaid-plan): orders, bookings and
-- customers' payments for 30 days, the business's withdrawals always.
--
-- taskiem_tenant_plan also says since when the plan is unpaid: past due
-- since then, or, cancelled in good standing, the end of what was paid
-- for. Null while it is neither degraded nor cancelled. What the 30 days
-- are is runtime.OrdersAfterUnpaid's to say.

-- +goose Up
DROP FUNCTION taskiem_tenant_plan(uuid);
-- +goose StatementBegin
CREATE FUNCTION taskiem_tenant_plan(p_tenant uuid)
RETURNS TABLE (plan_id text, status text, limits jsonb, features jsonb, partner jsonb, overage jsonb, inherited boolean, unpaid_since timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.id, s.status, p.limits, p.features, p.partner, p.overage, t.parent_id IS NOT NULL,
         CASE WHEN s.status IN ('degraded', 'cancelled') THEN COALESCE(s.past_due_since, s.period_end) END
    FROM tenants t
    JOIN subscriptions s ON s.tenant_id = COALESCE(t.parent_id, t.id)
    JOIN plans p ON p.id = s.plan_id
   WHERE t.id = p_tenant AND p_tenant = ANY (taskiem_tenant_scope())
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION taskiem_tenant_plan(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_tenant_plan(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_tenant_plan(uuid);
-- +goose StatementBegin
CREATE FUNCTION taskiem_tenant_plan(p_tenant uuid)
RETURNS TABLE (plan_id text, status text, limits jsonb, features jsonb, partner jsonb, overage jsonb, inherited boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.id, s.status, p.limits, p.features, p.partner, p.overage, t.parent_id IS NOT NULL
    FROM tenants t
    JOIN subscriptions s ON s.tenant_id = COALESCE(t.parent_id, t.id)
    JOIN plans p ON p.id = s.plan_id
   WHERE t.id = p_tenant AND p_tenant = ANY (taskiem_tenant_scope())
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION taskiem_tenant_plan(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_tenant_plan(uuid) TO taskiem_app;
