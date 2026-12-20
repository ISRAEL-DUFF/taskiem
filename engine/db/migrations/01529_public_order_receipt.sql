-- +goose Up
-- An order's receipt on its status page (shopping plan P5): what was
-- ordered (the basket, its lines priced as the order holds them), how it
-- is had (pickup from a place, or delivery to an area, with the fee) and
-- the front it was ordered from, for the way back. Nothing of the
-- customer: the status link may be passed on, so no name, phone or
-- address; the area is the business's own list.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_order_receipt(p_reference text, p_status_hash bytea)
RETURNS TABLE (basket jsonb, fulfilment text, zone text, delivery_kobo bigint, place_name text, place_address text, front_slug text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.basket, o.fulfilment, o.zone, o.delivery_kobo,
         CASE WHEN o.fulfilment = 'pickup' THEN p.name END,
         CASE WHEN o.fulfilment = 'pickup' THEN p.address END,
         f.slug
    FROM storefront_orders o
    LEFT JOIN business_places p ON p.id = o.place_id AND p.tenant_id = o.tenant_id
    LEFT JOIN storefront_fronts f ON f.id = o.front_id AND f.tenant_id = o.tenant_id
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION taskiem_public_order_receipt(text, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_order_receipt(text, bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_order_receipt(text, bytea);
