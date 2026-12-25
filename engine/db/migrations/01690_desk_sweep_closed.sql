-- E-commerce (docs/spec/ecommerce.md §6.1): an order closed after its
-- delivery failed is cancelled once the close is kept. When that cancel
-- fails, the desk's sweep cancels it again, so the sweep visits a business
-- with an order closed on the desk whose order is still open (in a status
-- a cancel moves) as well.
--
-- The sweep's definer reads desk_orders.order_id now, to find the order.

-- +goose Up
GRANT SELECT (order_id) ON desk_orders TO taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.state = 'new' OR d.delivery IN ('retry', 'failed') OR d.signalled_at IS NULL
      OR (d.delivery = 'closed' AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.id = d.order_id
        AND o.status IN ('received', 'accepted', 'awaiting_payment', 'dispatched', 'on_the_way', 'arrived', 'proposed', 'changed')))
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.state = 'new' OR d.delivery IN ('retry', 'failed') OR d.signalled_at IS NULL
$$;
-- +goose StatementEnd
REVOKE SELECT (order_id) ON desk_orders FROM taskiem_dispatch;
