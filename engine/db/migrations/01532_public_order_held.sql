-- +goose Up
-- What an order holds, on its status page (shopping plan P6d): its first
-- and last times (a hire's days, a space's hours, an event's or a class's
-- start), and a paid ticket order's codes, a seat each, with its line's
-- item and whether it has been let in. Read by the reference and its key
-- only, as the receipt is; nothing of the customer. A ticket order that
-- ended (cancelled, refunded, declined, expired) shows no codes.
DROP FUNCTION taskiem_public_order_receipt(text, bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_order_receipt(p_reference text, p_status_hash bytea)
RETURNS TABLE (basket jsonb, fulfilment text, zone text, delivery_kobo bigint, place_name text, place_address text, front_slug text,
  starts_at timestamptz, ends_at timestamptz, tickets jsonb)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.basket, o.fulfilment, o.zone, o.delivery_kobo,
         CASE WHEN o.fulfilment = 'pickup' THEN p.name END,
         CASE WHEN o.fulfilment = 'pickup' THEN p.address END,
         f.slug, o.starts_at, o.ends_at,
         CASE WHEN o.kind = 'tickets' AND o.status NOT IN ('cancelled', 'refunded', 'refund_due', 'expired', 'declined') THEN
           (SELECT jsonb_agg(jsonb_build_object('code', t.code, 'seat', t.seat, 'item_id', t.item_id, 'in', t.checked_in_at IS NOT NULL) ORDER BY t.seat)
              FROM storefront_tickets t WHERE t.tenant_id = o.tenant_id AND t.reference = o.reference)
         END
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
