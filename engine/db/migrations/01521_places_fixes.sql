-- A busy day of orders, phases 6 and 7: fixes from the review
-- (docs/spec/busy-day.md).
--
-- * The stage history (storefront_order_stages) is written for every
--   change of stage: the trigger was on UPDATE OF stage, which does not
--   fire when the stage follows a change of status (accepted, done, a
--   rider's on its way), set by the BEFORE trigger.
-- * taskiem_route_place: a pickup with no place chosen goes to the first
--   place customers collect from (the only one, where there is one), not
--   the main place when that one does not hand orders over.
-- * people_baskets.pickup_place_id: a shared basket for pickup says
--   where it is collected, when the business has two or more places to
--   collect from.
-- * Down restores the stock-left functions of 01517 before 01519 is
--   undone, which takes back what they read of business_places.
-- +goose Up
DROP TRIGGER storefront_orders_stage_step ON storefront_orders;
CREATE TRIGGER storefront_orders_stage_step AFTER INSERT OR UPDATE ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_stage_step();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_route_place(p_tenant uuid, p_fulfilment text, p_zone text, p_pickup uuid) RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE(
    (SELECT b.id FROM business_places b WHERE p_pickup IS NOT NULL AND COALESCE(p_fulfilment, '') <> 'delivery'
        AND b.tenant_id = p_tenant AND b.id = p_pickup AND b.pickup AND b.retired_at IS NULL),
    -- A pickup with no place chosen: the first place customers collect
    -- from (the main one when it does), so the only pickup point gets it.
    (SELECT b.id FROM business_places b WHERE p_fulfilment = 'pickup'
        AND b.tenant_id = p_tenant AND b.pickup AND b.retired_at IS NULL
      ORDER BY b.main DESC, b.position, b.created_at LIMIT 1),
    (SELECT b.id FROM business_places b WHERE p_fulfilment = 'delivery' AND COALESCE(p_zone, '') <> ''
        AND b.tenant_id = p_tenant AND b.retired_at IS NULL AND p_zone = ANY (b.zones)
      ORDER BY b.main DESC, b.position, b.created_at LIMIT 1),
    (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.main))
$$;
-- +goose StatementEnd

ALTER TABLE people_baskets ADD COLUMN pickup_place_id uuid;

-- +goose Down
ALTER TABLE people_baskets DROP COLUMN pickup_place_id;
DROP TRIGGER storefront_orders_stage_step ON storefront_orders;
CREATE TRIGGER storefront_orders_stage_step AFTER INSERT OR UPDATE OF stage ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_stage_step();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_route_place(p_tenant uuid, p_fulfilment text, p_zone text, p_pickup uuid) RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE(
    (SELECT b.id FROM business_places b WHERE p_pickup IS NOT NULL AND COALESCE(p_fulfilment, '') <> 'delivery'
        AND b.tenant_id = p_tenant AND b.id = p_pickup AND b.pickup AND b.retired_at IS NULL),
    (SELECT b.id FROM business_places b WHERE p_fulfilment = 'delivery' AND COALESCE(p_zone, '') <> ''
        AND b.tenant_id = p_tenant AND b.retired_at IS NULL AND p_zone = ANY (b.zones)
      ORDER BY b.main DESC, b.position, b.created_at LIMIT 1) ,
    (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.main))
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH asked AS (SELECT DISTINCT a AS id FROM unnest(p_products[1:2000]) a WHERE a IS NOT NULL),
  on_sale AS (SELECT c.row_id AS id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)),
  shown AS (SELECT id FROM on_sale UNION SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z),
  -- A size's or colour's limits are its product's.
  keyed AS (SELECT a.id, COALESCE((SELECT c.row_id FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id
                                    WHERE s.tenant_id = p_tenant AND jsonb_typeof(c.item->'sizes') = 'array'
                                      AND c.item->'sizes' @> jsonb_build_array(jsonb_build_object('id', a.id)) ORDER BY c.row_id LIMIT 1), a.id) AS key
              FROM asked a),
  today AS (SELECT taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = p_tenant), '22:00')) AS day,
                   (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.main) AS place),
  counted AS (SELECT p.product_id AS id, GREATEST(i.count, 0) / p.uses AS n
     FROM product_stock p JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    WHERE p.tenant_id = p_tenant AND p.product_id IN (SELECT id FROM asked)),
  daily AS (SELECT a.id, (CASE WHEN d.out_at IS NOT NULL THEN 0
                               WHEN k.kind = 'daily' AND l.daily_limit IS NOT NULL THEN GREATEST(l.daily_limit - COALESCE(d.sold, 0), 0)
                               WHEN k.kind = 'to_order' AND k.day_cap IS NOT NULL THEN GREATEST(k.day_cap - COALESCE(d.sold, 0), 0) END)::bigint AS n
     FROM keyed a CROSS JOIN today t
     LEFT JOIN product_kinds k ON k.tenant_id = p_tenant AND k.product_id = a.key
     LEFT JOIN product_place_limits l ON l.tenant_id = p_tenant AND l.product_id = a.key AND l.place_id = t.place
     LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.key AND d.place_id = t.place AND d.day = t.day)
  SELECT a.id, CASE WHEN c.n IS NULL THEN dl.n WHEN dl.n IS NULL THEN c.n ELSE LEAST(c.n, dl.n) END
    FROM asked a LEFT JOIN counted c ON c.id = a.id LEFT JOIN daily dl ON dl.id = a.id
   WHERE (c.n IS NOT NULL OR dl.n IS NOT NULL)
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.status = 'active')
     AND (p_tenant = ANY (taskiem_tenant_scope()) OR a.id IN (SELECT id FROM shown)
          OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND ((l.a_tenant = p_tenant AND l.b_tenant = ANY (taskiem_tenant_scope()))
                                                                               OR (l.b_tenant = p_tenant AND l.a_tenant = ANY (taskiem_tenant_scope())))))
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_out_today(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH asked AS (SELECT DISTINCT a AS id FROM unnest(p_products[1:2000]) a WHERE a IS NOT NULL),
  on_sale AS (SELECT c.row_id AS id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)),
  shown AS (SELECT id FROM on_sale UNION SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z),
  keyed AS (SELECT a.id, COALESCE((SELECT c.row_id FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id
                                    WHERE s.tenant_id = p_tenant AND jsonb_typeof(c.item->'sizes') = 'array'
                                      AND c.item->'sizes' @> jsonb_build_array(jsonb_build_object('id', a.id)) ORDER BY c.row_id LIMIT 1), a.id) AS key
              FROM asked a),
  today AS (SELECT taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = p_tenant), '22:00')) AS day,
                   (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.main) AS place)
  SELECT a.id FROM keyed a CROSS JOIN today t
    LEFT JOIN product_kinds k ON k.tenant_id = p_tenant AND k.product_id = a.key
    LEFT JOIN product_place_limits l ON l.tenant_id = p_tenant AND l.product_id = a.key AND l.place_id = t.place
    LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.key AND d.place_id = t.place AND d.day = t.day
   WHERE (d.out_at IS NOT NULL
          OR (k.kind = 'daily' AND l.daily_limit IS NOT NULL AND COALESCE(d.sold, 0) >= l.daily_limit)
          OR (k.kind = 'to_order' AND k.day_cap IS NOT NULL AND COALESCE(d.sold, 0) >= k.day_cap))
     AND EXISTS (SELECT 1 FROM tenants x WHERE x.id = p_tenant AND x.status = 'active')
     AND (p_tenant = ANY (taskiem_tenant_scope()) OR a.id IN (SELECT id FROM shown)
          OR EXISTS (SELECT 1 FROM business_links bl WHERE bl.status = 'active' AND ((bl.a_tenant = p_tenant AND bl.b_tenant = ANY (taskiem_tenant_scope()))
                                                                                 OR (bl.b_tenant = p_tenant AND bl.a_tenant = ANY (taskiem_tenant_scope())))))
$$;
-- +goose StatementEnd
