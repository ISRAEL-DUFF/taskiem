-- A busy day of orders, phase 3: auto-accept (docs/spec/busy-day.md).
--
-- * business_places.auto_accept: on, every order of the place is accepted
--   the moment it comes in, any time, any day, through its own workflow
--   (its approval to accept answered for it, as a person's Accept would:
--   the customer told, a payment link sent, stock taken). Off (as it
--   starts), every order waits to be accepted.
-- * storefront_orders.accepted_by_itself: an order accepted so, marked
--   for the business ("Accepted by itself").
-- * taskiem_auto_accept_due: the orders waiting on their approval to
--   accept (not a linked business's: its link's own auto-accept takes it,
--   with its credit checked) at places that accept by themselves, every
--   business's, for the API's sweep (api/order_auto_accept.go), which answers each in its own
--   business. The dispatch role reads only what it needs for that.
-- +goose Up
ALTER TABLE business_places ADD COLUMN auto_accept boolean NOT NULL DEFAULT false;
ALTER TABLE storefront_orders ADD COLUMN accepted_by_itself boolean NOT NULL DEFAULT false;

CREATE POLICY dispatch_auto_accept ON business_places FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (id, tenant_id, auto_accept) ON business_places TO taskiem_dispatch;
GRANT SELECT (run_id, place_id) ON storefront_orders TO taskiem_dispatch;
GRANT SELECT (step_id) ON approvals TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_auto_accept_due(p_limit int)
RETURNS TABLE (tenant_id uuid, run_id uuid, order_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.tenant_id, o.run_id, o.id FROM storefront_orders o
    JOIN business_places p ON p.id = o.place_id AND p.tenant_id = o.tenant_id AND p.auto_accept
    JOIN approvals a ON a.run_id = o.run_id AND a.step_id = 'decide' AND a.status = 'open'
   WHERE o.status = 'received' AND o.run_id IS NOT NULL AND o.kind <> 'trade'
   ORDER BY a.requested_at
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auto_accept_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auto_accept_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auto_accept_due(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auto_accept_due(int);
REVOKE SELECT (step_id) ON approvals FROM taskiem_dispatch;
REVOKE SELECT (run_id, place_id) ON storefront_orders FROM taskiem_dispatch;
REVOKE SELECT (id, tenant_id, auto_accept) ON business_places FROM taskiem_dispatch;
DROP POLICY dispatch_auto_accept ON business_places;
ALTER TABLE storefront_orders DROP COLUMN accepted_by_itself;
ALTER TABLE business_places DROP COLUMN auto_accept;
