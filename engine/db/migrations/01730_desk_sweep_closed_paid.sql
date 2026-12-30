-- E-commerce (docs/spec/ecommerce.md §6.1, metrics decision 9): an order
-- paid in full when ordered and then closed on the desk after its delivery
-- failed is declined, to refund due. When that decision fails, the desk's
-- sweep makes it again, so the sweep visits a business with such an order
-- (status 'paid') as well.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.state = 'new' OR d.delivery IN ('retry', 'failed') OR d.signalled_at IS NULL
      OR (d.delivery = 'closed' AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.id = d.order_id
        AND o.status IN ('received', 'accepted', 'awaiting_payment', 'paid', 'dispatched', 'on_the_way', 'arrived', 'proposed', 'changed')))
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.state = 'new' OR d.delivery IN ('retry', 'failed') OR d.signalled_at IS NULL
      OR (d.delivery = 'closed' AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.id = d.order_id
        AND o.status IN ('received', 'accepted', 'awaiting_payment', 'dispatched', 'on_the_way', 'arrived', 'proposed', 'changed')))
$$;
-- +goose StatementEnd
