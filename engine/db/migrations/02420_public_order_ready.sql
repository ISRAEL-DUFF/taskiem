-- +goose Up
-- The customer's order page says an order to collect is ready once they
-- were told so (storefront_orders.ready_told_at, 02415). Read by the
-- order's reference and its status key's hash, as the rest of the page is.
GRANT SELECT (ready_told_at, fulfilment) ON storefront_orders TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_order_ready(p_reference text, p_status_hash bytea)
RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.fulfilment = 'pickup' AND o.ready_told_at IS NOT NULL
    FROM storefront_orders o
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_order_ready(text, bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_order_ready(text, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_order_ready(text, bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_order_ready(text, bytea);
REVOKE SELECT (ready_told_at, fulfilment) ON storefront_orders FROM taskiem_dispatch;
