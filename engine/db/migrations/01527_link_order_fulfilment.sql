-- A business ordering from a linked business chooses how it gets the
-- order, from what the seller offers (docs/spec/business-links.md, "Pickup
-- or delivery"): pickup, at one of the seller's pickup places when it has
-- two or more (busy-day phase 7), or delivery, to an address in one of the
-- seller's delivery areas, its fee added to the order and its invoice.
--
-- * purchase_orders keeps the buyer's choice: fulfilment, the area (zone)
--   with its fee as the seller asked it (delivery_kobo, part of
--   total_kobo), and the seller's pickup place chosen (its id, and its name
--   and address as the buyer saw them).
-- * taskiem_link_seller_checkout: what the seller offers, read by a
--   business on an active link with it, for its own scope only: the
--   switches and areas of the seller's built-in order form (as its shop
--   page shows them) and its live pickup places with their addresses,
--   hours and the areas each serves.
-- +goose Up
ALTER TABLE purchase_orders
  ADD COLUMN fulfilment      text CHECK (fulfilment IN ('pickup', 'delivery')),
  ADD COLUMN zone            text CHECK (length(zone) BETWEEN 1 AND 60),
  ADD COLUMN delivery_kobo   bigint NOT NULL DEFAULT 0 CHECK (delivery_kobo >= 0),
  ADD COLUMN pickup_place_id uuid,
  ADD COLUMN pickup_place    text CHECK (length(pickup_place) <= 200);

-- +goose StatementBegin
CREATE FUNCTION taskiem_link_seller_checkout(p_buyer uuid, p_link uuid) RETURNS jsonb
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH l AS (SELECT CASE WHEN k.a_tenant = p_buyer THEN k.b_tenant ELSE k.a_tenant END AS seller
               FROM business_links k
              WHERE k.id = p_link AND k.status = 'active' AND p_buyer IN (k.a_tenant, k.b_tenant)
                AND p_buyer = ANY (taskiem_tenant_scope())),
  o AS (SELECT a.options FROM storefront_actions a JOIN storefronts s ON s.id = a.storefront_id JOIN l ON s.tenant_id = l.seller
         WHERE a.kind = 'order' AND a.builtin ORDER BY a.id LIMIT 1)
  SELECT jsonb_build_object(
    'pickup', COALESCE((SELECT (o.options->>'pickup')::boolean FROM o), false),
    'delivery', COALESCE((SELECT (o.options->>'delivery')::boolean FROM o), false),
    'zones', COALESCE((SELECT o.options->'zones' FROM o
                        WHERE COALESCE((o.options->>'delivery')::boolean, false) AND jsonb_typeof(o.options->'zones') = 'array'), '[]'::jsonb),
    'places', COALESCE((SELECT jsonb_agg(jsonb_build_object('id', b.id, 'name', b.name, 'address', COALESCE(b.address, ''),
                                                            'hours', b.hours, 'pickup', b.pickup, 'zones', to_jsonb(b.zones))
                                         ORDER BY b.main DESC, b.position, b.created_at)
                          FROM business_places b JOIN l ON b.tenant_id = l.seller WHERE b.retired_at IS NULL), '[]'::jsonb))
   WHERE EXISTS (SELECT 1 FROM l)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_seller_checkout(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_seller_checkout(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_seller_checkout(uuid, uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_link_seller_checkout(uuid, uuid);
ALTER TABLE purchase_orders DROP COLUMN pickup_place, DROP COLUMN pickup_place_id, DROP COLUMN delivery_kobo, DROP COLUMN zone, DROP COLUMN fulfilment;
