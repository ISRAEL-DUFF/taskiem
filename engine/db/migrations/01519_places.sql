-- A busy day of orders, phase 7: places, for businesses with several
-- (docs/spec/busy-day.md).
--
-- * business_places.hours: a place's opening hours (as the shop card's:
--   seven days of spans, Monday first, and a note); none: the shop's.
-- * member_places: the places a member works; none, every place.
-- * taskiem_route_place: where an order goes: a pickup to the pickup place
--   its customer chose, a delivery to the first place (in the business's
--   order) serving its area, anything else to the main place. The new
--   order trigger routes every order whose place is not given.
-- * taskiem_product_left and taskiem_product_out_today read a made-daily
--   item's day at every place: left while any place has some (the shop
--   cannot know yet where an order goes; the order is checked again at its
--   own place as it is recorded), out for today only where every place is
--   out; a made-to-order cap is the business's, across its places.
-- * taskiem_public_pickup_places: a published shop's pickup places, for
--   its customers to choose where they collect.
-- +goose Up
ALTER TABLE business_places ADD COLUMN hours jsonb;

CREATE TABLE member_places (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  place_id   uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, place_id),
  FOREIGN KEY (tenant_id, place_id) REFERENCES business_places (tenant_id, id)
);
ALTER TABLE member_places ENABLE ROW LEVEL SECURITY;
ALTER TABLE member_places FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON member_places TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON member_places TO taskiem_app;

-- What routing reads, as its owner.
GRANT SELECT (zones, pickup, position, retired_at, created_at, name, address, hours) ON business_places TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_route_place(p_tenant uuid, p_fulfilment text, p_zone text, p_pickup uuid) RETURNS uuid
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
ALTER FUNCTION taskiem_route_place(uuid, text, text, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_route_place(uuid, text, text, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_route_place(uuid, text, text, uuid) TO taskiem_app, taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_new() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  ends time;
BEGIN
  IF NEW.place_id IS NULL THEN
    IF NOT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = NEW.tenant_id AND main) THEN
      INSERT INTO business_places (tenant_id, name, main) VALUES (NEW.tenant_id, 'Main', true)
        ON CONFLICT (tenant_id) WHERE main DO NOTHING;
    END IF;
    NEW.place_id := taskiem_route_place(NEW.tenant_id, NEW.fulfilment, NEW.zone, NULL);
  END IF;
  SELECT s.day_end INTO ends FROM order_settings s WHERE s.tenant_id = NEW.tenant_id;
  NEW.business_day := taskiem_business_day(COALESCE(NEW.created_at, now()), COALESCE(ends, '22:00'));
  NEW.stage := taskiem_order_stage(NEW.status, NULL);
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH asked AS (SELECT DISTINCT a AS id FROM unnest(p_products[1:2000]) a WHERE a IS NOT NULL),
  on_sale AS (SELECT c.row_id AS id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)),
  shown AS (SELECT id FROM on_sale UNION SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z),
  keyed AS (SELECT a.id, COALESCE((SELECT c.row_id FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id
                                    WHERE s.tenant_id = p_tenant AND jsonb_typeof(c.item->'sizes') = 'array'
                                      AND c.item->'sizes' @> jsonb_build_array(jsonb_build_object('id', a.id)) ORDER BY c.row_id LIMIT 1), a.id) AS key
              FROM asked a),
  today AS (SELECT taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = p_tenant), '22:00')) AS day),
  places AS (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.retired_at IS NULL),
  counted AS (SELECT p.product_id AS id, GREATEST(i.count, 0) / p.uses AS n
     FROM product_stock p JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    WHERE p.tenant_id = p_tenant AND p.product_id IN (SELECT id FROM asked)),
  -- Made daily, each place: 0 out for today, its limit less what it sold,
  -- or NULL (not limited there).
  at_place AS (SELECT a.id, pl.id AS place,
                      CASE WHEN d.out_at IS NOT NULL THEN 0
                           WHEN l.daily_limit IS NOT NULL THEN GREATEST(l.daily_limit - COALESCE(d.sold, 0), 0) END AS n
     FROM keyed a CROSS JOIN places pl CROSS JOIN today t
     JOIN product_kinds k ON k.tenant_id = p_tenant AND k.product_id = a.key AND k.kind = 'daily'
     LEFT JOIN product_place_limits l ON l.tenant_id = p_tenant AND l.product_id = a.key AND l.place_id = pl.id
     LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.key AND d.place_id = pl.id AND d.day = t.day),
  -- Left while any place has some; not limited where any place is not.
  daily AS (SELECT id, (CASE WHEN bool_or(n IS NULL) THEN NULL ELSE max(n) END)::bigint AS n
     FROM at_place GROUP BY id),
  -- Out for today with no kind set: out where every place is out.
  outs AS (SELECT a.id, CASE WHEN (SELECT count(*) FROM places) > 0
                               AND count(DISTINCT d.place_id) FILTER (WHERE d.out_at IS NOT NULL) = (SELECT count(*) FROM places) THEN 0 END::bigint AS n
     FROM keyed a CROSS JOIN today t
     LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.key AND d.day = t.day AND d.place_id IN (SELECT id FROM places)
     WHERE NOT EXISTS (SELECT 1 FROM product_kinds k WHERE k.tenant_id = p_tenant AND k.product_id = a.key AND k.kind IN ('daily', 'to_order'))
     GROUP BY a.id),
  -- Made to order: the business's cap a day, across its places.
  capped AS (SELECT a.id, (CASE WHEN (SELECT count(*) FROM places) > 0
                                     AND count(DISTINCT d.place_id) FILTER (WHERE d.out_at IS NOT NULL) = (SELECT count(*) FROM places) THEN 0
                                ELSE GREATEST(max(k.day_cap) - COALESCE(sum(d.sold), 0), 0) END)::bigint AS n
     FROM keyed a CROSS JOIN today t
     JOIN product_kinds k ON k.tenant_id = p_tenant AND k.product_id = a.key AND k.kind = 'to_order' AND k.day_cap IS NOT NULL
     LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.key AND d.day = t.day AND d.place_id IN (SELECT id FROM places)
     GROUP BY a.id),
  limited AS (SELECT id, n FROM daily WHERE n IS NOT NULL
              UNION ALL SELECT id, n FROM outs WHERE n IS NOT NULL
              UNION ALL SELECT id, n FROM capped)
  SELECT a.id, CASE WHEN c.n IS NULL THEN dl.n WHEN dl.n IS NULL THEN c.n ELSE LEAST(c.n, dl.n) END
    FROM asked a LEFT JOIN counted c ON c.id = a.id LEFT JOIN (SELECT id, min(n) AS n FROM limited GROUP BY id) dl ON dl.id = a.id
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
  SELECT l.product_id FROM taskiem_product_left(p_tenant, p_products) l
   WHERE l.sales_left = 0
     AND NOT EXISTS (SELECT 1 FROM product_stock p JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
                      WHERE p.tenant_id = p_tenant AND p.product_id = l.product_id AND GREATEST(i.count, 0) / p.uses = 0)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_public_pickup_places(p_storefront uuid)
RETURNS TABLE (id uuid, name text, address text, hours jsonb) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT b.id, b.name, COALESCE(b.address, ''), b.hours FROM business_places b
    JOIN storefronts s ON s.tenant_id = b.tenant_id AND s.id = p_storefront AND s.status IN ('published', 'closed')
    JOIN tenants t ON t.id = b.tenant_id AND t.status = 'active'
   WHERE b.pickup AND b.retired_at IS NULL
   ORDER BY b.main DESC, b.position, b.created_at
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_pickup_places(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_pickup_places(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_pickup_places(uuid) TO taskiem_public, taskiem_app;

-- +goose Down
-- (taskiem_product_left and taskiem_product_out_today keep this version: it
-- reads the same with one place.)
DROP FUNCTION taskiem_public_pickup_places(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_new() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  ends time;
BEGIN
  IF NEW.place_id IS NULL THEN
    SELECT id INTO NEW.place_id FROM business_places WHERE tenant_id = NEW.tenant_id AND main;
    IF NEW.place_id IS NULL THEN
      INSERT INTO business_places (tenant_id, name, main) VALUES (NEW.tenant_id, 'Main', true)
        ON CONFLICT (tenant_id) WHERE main DO NOTHING;
      SELECT id INTO NEW.place_id FROM business_places WHERE tenant_id = NEW.tenant_id AND main;
    END IF;
  END IF;
  SELECT s.day_end INTO ends FROM order_settings s WHERE s.tenant_id = NEW.tenant_id;
  NEW.business_day := taskiem_business_day(COALESCE(NEW.created_at, now()), COALESCE(ends, '22:00'));
  NEW.stage := taskiem_order_stage(NEW.status, NULL);
  RETURN NEW;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_route_place(uuid, text, text, uuid);
REVOKE SELECT (zones, pickup, position, retired_at, created_at, name, address, hours) ON business_places FROM taskiem_dispatch;
DROP TABLE member_places;
ALTER TABLE business_places DROP COLUMN hours;
