-- "Pick up from" (docs/spec/busy-day.md, phase 7): a customer who chooses
-- pickup always knows where to go, whether the business has one place,
-- several, or set none up.
--
-- * taskiem_places_shown: a business's places as its customers read them.
--   The main place, while it is the only one or still has the name it was
--   made with, is called by the business's name; with no address of its
--   own it is where the published shop page says the business is; with no
--   hours of its own, the shop page's. Called by the functions below only.
-- * taskiem_pickup_from: where a business's orders are collected: its live
--   pickup places, or, with none, its main place.
-- * taskiem_my_places_shown: a business's places, for its own scope.
-- * taskiem_public_pickup_places, taskiem_link_seller_checkout and
--   taskiem_public_order_receipt read these.
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_places_shown(p_tenant uuid)
RETURNS TABLE (id uuid, main boolean, pickup boolean, retired boolean, name text, address text, hours jsonb, n bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH shop AS (SELECT COALESCE(NULLIF(m.model->'card'->>'name', ''), t.name) AS name,
                       COALESCE(m.model->'card'->>'address', '') AS address, CASE WHEN jsonb_path_exists(m.model, '$.card.hours.days[*][*].open') THEN m.model->'card'->'hours' END AS hours
                  FROM tenants t
                  LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status IN ('published', 'closed')
                  LEFT JOIN storefront_snapshots m ON m.storefront_id = s.id AND m.version = s.published_version
                 WHERE t.id = p_tenant LIMIT 1),
  own AS (SELECT b.id, b.main, b.pickup, b.retired_at IS NOT NULL AS retired, b.name, COALESCE(b.address, '') AS address, b.hours, b.position, b.created_at
            FROM business_places b WHERE b.tenant_id = p_tenant
          UNION ALL
          -- Before its first order a business has no main place yet.
          SELECT '00000000-0000-0000-0000-000000000000', true, false, false, 'Main', '', NULL, 0, now()
           WHERE NOT EXISTS (SELECT 1 FROM business_places b WHERE b.tenant_id = p_tenant AND b.main)),
  live AS (SELECT count(*) AS n FROM own WHERE NOT retired)
  SELECT o.id, o.main, o.pickup, o.retired,
         CASE WHEN o.main AND (live.n = 1 OR o.name = 'Main') THEN shop.name ELSE o.name END,
         CASE WHEN o.main AND o.address = '' THEN shop.address ELSE o.address END,
         COALESCE(o.hours, shop.hours),
         row_number() OVER (ORDER BY o.main DESC, o.position, o.created_at)
    FROM own o CROSS JOIN live CROSS JOIN shop
$$;

CREATE FUNCTION taskiem_pickup_from(p_tenant uuid)
RETURNS TABLE (id uuid, name text, address text, hours jsonb, n bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH p AS (SELECT * FROM taskiem_places_shown(p_tenant) WHERE NOT retired)
  SELECT p.id, p.name, p.address, p.hours, p.n FROM p
   WHERE p.pickup OR (p.main AND NOT EXISTS (SELECT 1 FROM p x WHERE x.pickup))
   ORDER BY p.n
$$;

CREATE FUNCTION taskiem_my_places_shown(p_tenant uuid)
RETURNS TABLE (id uuid, name text, address text, hours jsonb, collect boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.id, p.name, p.address, p.hours, EXISTS (SELECT 1 FROM taskiem_pickup_from(p_tenant) f WHERE f.id = p.id)
    FROM taskiem_places_shown(p_tenant) p WHERE p_tenant = ANY (taskiem_tenant_scope()) ORDER BY p.n
$$;

CREATE OR REPLACE FUNCTION taskiem_public_pickup_places(p_storefront uuid)
RETURNS TABLE (id uuid, name text, address text, hours jsonb) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT f.id, f.name, f.address, f.hours FROM storefronts s
    JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active'
    CROSS JOIN LATERAL taskiem_pickup_from(s.tenant_id) f
   WHERE s.id = p_storefront AND s.status IN ('published', 'closed')
   ORDER BY f.n
$$;

CREATE OR REPLACE FUNCTION taskiem_link_seller_checkout(p_buyer uuid, p_link uuid) RETURNS jsonb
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
                          FROM business_places b JOIN l ON b.tenant_id = l.seller WHERE b.retired_at IS NULL), '[]'::jsonb),
    'pickup_from', COALESCE((SELECT jsonb_agg(jsonb_build_object('id', f.id, 'name', f.name, 'address', f.address, 'hours', f.hours, 'pickup', true)
                                              ORDER BY f.n)
                               FROM l CROSS JOIN LATERAL taskiem_pickup_from(l.seller) f), '[]'::jsonb))
   WHERE EXISTS (SELECT 1 FROM l)
$$;

CREATE OR REPLACE FUNCTION taskiem_public_order_receipt(p_reference text, p_status_hash bytea)
RETURNS TABLE (basket jsonb, fulfilment text, zone text, delivery_kobo bigint, place_name text, place_address text, front_slug text,
  starts_at timestamptz, ends_at timestamptz, tickets jsonb)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.basket, o.fulfilment, o.zone, o.delivery_kobo, p.name, p.address,
         f.slug, o.starts_at, o.ends_at,
         CASE WHEN o.kind = 'tickets' AND o.status NOT IN ('cancelled', 'refunded', 'refund_due', 'expired', 'declined') THEN
           (SELECT jsonb_agg(jsonb_build_object('code', t.code, 'seat', t.seat, 'item_id', t.item_id, 'in', t.checked_in_at IS NOT NULL) ORDER BY t.seat)
              FROM storefront_tickets t WHERE t.tenant_id = o.tenant_id AND t.reference = o.reference)
         END
    FROM storefront_orders o
    LEFT JOIN LATERAL (SELECT x.name, x.address FROM taskiem_places_shown(o.tenant_id) x WHERE x.id = o.place_id) p ON o.fulfilment = 'pickup'
    LEFT JOIN storefront_fronts f ON f.id = o.front_id AND f.tenant_id = o.tenant_id
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_places_shown(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pickup_from(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_my_places_shown(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_places_shown(uuid), taskiem_pickup_from(uuid), taskiem_my_places_shown(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_my_places_shown(uuid) TO taskiem_app;
-- The migrating role owns taskiem_public_order_receipt, which reads it.
GRANT EXECUTE ON FUNCTION taskiem_places_shown(uuid) TO CURRENT_USER;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_pickup_places(p_storefront uuid)
RETURNS TABLE (id uuid, name text, address text, hours jsonb) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT b.id, b.name, COALESCE(b.address, ''), b.hours FROM business_places b
    JOIN storefronts s ON s.tenant_id = b.tenant_id AND s.id = p_storefront AND s.status IN ('published', 'closed')
    JOIN tenants t ON t.id = b.tenant_id AND t.status = 'active'
   WHERE b.pickup AND b.retired_at IS NULL
   ORDER BY b.main DESC, b.position, b.created_at
$$;
CREATE OR REPLACE FUNCTION taskiem_link_seller_checkout(p_buyer uuid, p_link uuid) RETURNS jsonb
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
CREATE OR REPLACE FUNCTION taskiem_public_order_receipt(p_reference text, p_status_hash bytea)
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
DROP FUNCTION taskiem_my_places_shown(uuid);
DROP FUNCTION taskiem_pickup_from(uuid);
DROP FUNCTION taskiem_places_shown(uuid);
