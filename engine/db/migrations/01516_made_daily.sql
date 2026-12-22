-- A busy day of orders, phase 5: what is made daily (docs/spec/busy-day.md).
--
-- * product_days: each item's day at each place: how many were sold
--   (the open orders of the day that have it, kept by a trigger as
--   orders come, change and are cancelled), how many were made (the
--   kitchen's "+10 made"), and whether it is out for today ("We're out
--   for today": sold out until the business's next day).
-- * taskiem_product_left also answers for what is made daily (its daily
--   limit at the place less what is sold today), made to order (its cap
--   a day less what is taken today), and anything out for today (0): so
--   every door that refuses what is sold out (the shop page, a person's
--   chat, an order read from a chat, a linked business) refuses these
--   too, and they come back the next day by themselves.
-- * order_part_refunds: money given back for an item taken off a paid
--   order (Remove it from all), each its own record: through Paystack
--   for a card payment, else by hand (the owner sends it and marks it).
--   storefront_orders.part_refunded_kobo is what was given back so.
-- +goose Up
CREATE TABLE product_days (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  product_id  text NOT NULL,
  place_id    uuid NOT NULL,
  day         date NOT NULL,
  sold        int NOT NULL DEFAULT 0,
  made        int NOT NULL DEFAULT 0 CHECK (made >= 0),
  out_at      timestamptz,
  out_by      text,
  PRIMARY KEY (tenant_id, product_id, place_id, day),
  FOREIGN KEY (tenant_id, place_id) REFERENCES business_places (tenant_id, id)
);
CREATE INDEX product_days_day ON product_days (tenant_id, day, place_id);
ALTER TABLE product_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_days FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product_days TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON product_days TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE (made, out_at, out_by) ON product_days TO taskiem_app;
GRANT SELECT, INSERT, UPDATE (sold) ON product_days TO taskiem_dispatch;

-- What the left count reads of the business's settings, as its owner.
CREATE POLICY dispatch_left ON product_kinds FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, product_id, kind, day_cap) ON product_kinds TO taskiem_dispatch;
CREATE POLICY dispatch_left ON product_place_limits FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, product_id, place_id, daily_limit) ON product_place_limits TO taskiem_dispatch;
CREATE POLICY dispatch_left ON order_settings FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, day_end) ON order_settings TO taskiem_dispatch;
GRANT SELECT (main) ON business_places TO taskiem_dispatch;

-- Each order's lines counted on its item's day at its place while the
-- order is not cancelled.
-- +goose StatementBegin
CREATE FUNCTION taskiem_product_day_count() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage AND NEW.place_id IS NOT DISTINCT FROM OLD.place_id
     AND NEW.business_day IS NOT DISTINCT FROM OLD.business_day AND NEW.basket IS NOT DISTINCT FROM OLD.basket
     AND NEW.kind IS NOT DISTINCT FROM OLD.kind THEN
    RETURN NULL;
  END IF;
  IF TG_OP IN ('UPDATE', 'DELETE') AND OLD.kind IN ('order', 'app', 'chat', 'trade') AND OLD.stage <> 'cancelled'
     AND jsonb_typeof(OLD.basket) = 'array' THEN
    UPDATE product_days d SET sold = d.sold - l.n
      FROM (SELECT x->>'id' AS id, sum(COALESCE((x->>'quantity')::int, 0)) AS n FROM jsonb_array_elements(OLD.basket) x
             WHERE COALESCE(x->>'id', '') <> '' GROUP BY 1) l
     WHERE d.tenant_id = OLD.tenant_id AND d.product_id = l.id AND d.place_id = OLD.place_id AND d.day = OLD.business_day;
  END IF;
  IF TG_OP IN ('INSERT', 'UPDATE') AND NEW.kind IN ('order', 'app', 'chat', 'trade') AND NEW.stage <> 'cancelled'
     AND jsonb_typeof(NEW.basket) = 'array' THEN
    INSERT INTO product_days AS d (tenant_id, product_id, place_id, day, sold)
    SELECT NEW.tenant_id, x->>'id', NEW.place_id, NEW.business_day, sum(COALESCE((x->>'quantity')::int, 0))
      FROM jsonb_array_elements(NEW.basket) x WHERE COALESCE(x->>'id', '') <> '' GROUP BY 2
    ON CONFLICT (tenant_id, product_id, place_id, day) DO UPDATE SET sold = d.sold + EXCLUDED.sold;
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_product_day_count() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_product_day_count() FROM PUBLIC;
CREATE TRIGGER storefront_orders_product_days AFTER INSERT OR UPDATE OR DELETE ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_product_day_count();

-- Today's and yesterday's orders, counted now.
INSERT INTO product_days (tenant_id, product_id, place_id, day, sold)
SELECT o.tenant_id, x->>'id', o.place_id, o.business_day, sum(COALESCE((x->>'quantity')::int, 0))
  FROM storefront_orders o, jsonb_array_elements(CASE WHEN jsonb_typeof(o.basket) = 'array' THEN o.basket ELSE '[]'::jsonb END) x
 WHERE o.business_day >= current_date - 1 AND o.kind IN ('order', 'app', 'chat', 'trade') AND o.stage <> 'cancelled'
   AND COALESCE(x->>'id', '') <> ''
 GROUP BY 1, 2, 3, 4;

-- How many sales are left of each of a business's products: a counted
-- product's stock (as before), what is made daily or to order today, and
-- 0 for what is out for today; the least where more than one holds.
-- Readable as before: the business's own, a product on its published
-- shop, or a linked business's.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH asked AS (SELECT DISTINCT a AS id FROM unnest(p_products[1:2000]) a WHERE a IS NOT NULL),
  on_sale AS (SELECT c.row_id AS id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)),
  shown AS (SELECT id FROM on_sale UNION SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z),
  today AS (SELECT taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = p_tenant), '22:00')) AS day,
                   (SELECT b.id FROM business_places b WHERE b.tenant_id = p_tenant AND b.main) AS place),
  counted AS (SELECT p.product_id AS id, GREATEST(i.count, 0) / p.uses AS n
     FROM product_stock p JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    WHERE p.tenant_id = p_tenant AND p.product_id IN (SELECT id FROM asked)),
  daily AS (SELECT a.id, (CASE WHEN d.out_at IS NOT NULL THEN 0
                               WHEN k.kind = 'daily' AND l.daily_limit IS NOT NULL THEN GREATEST(l.daily_limit - COALESCE(d.sold, 0), 0)
                               WHEN k.kind = 'to_order' AND k.day_cap IS NOT NULL THEN GREATEST(k.day_cap - COALESCE(d.sold, 0), 0) END)::bigint AS n
     FROM asked a CROSS JOIN today t
     LEFT JOIN product_kinds k ON k.tenant_id = p_tenant AND k.product_id = a.id
     LEFT JOIN product_place_limits l ON l.tenant_id = p_tenant AND l.product_id = a.id AND l.place_id = t.place
     LEFT JOIN product_days d ON d.tenant_id = p_tenant AND d.product_id = a.id AND d.place_id = t.place AND d.day = t.day)
  SELECT a.id, CASE WHEN c.n IS NULL THEN dl.n WHEN dl.n IS NULL THEN c.n ELSE LEAST(c.n, dl.n) END
    FROM asked a LEFT JOIN counted c ON c.id = a.id LEFT JOIN daily dl ON dl.id = a.id
   WHERE (c.n IS NOT NULL OR dl.n IS NOT NULL)
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.status = 'active')
     AND (p_tenant = ANY (taskiem_tenant_scope()) OR a.id IN (SELECT id FROM shown)
          OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND ((l.a_tenant = p_tenant AND l.b_tenant = ANY (taskiem_tenant_scope()))
                                                                               OR (l.b_tenant = p_tenant AND l.a_tenant = ANY (taskiem_tenant_scope())))))
$$;
-- +goose StatementEnd

ALTER TABLE storefront_orders ADD COLUMN part_refunded_kobo bigint NOT NULL DEFAULT 0 CHECK (part_refunded_kobo >= 0);

CREATE TABLE order_part_refunds (
  id           uuid PRIMARY KEY,
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  order_id     uuid NOT NULL REFERENCES storefront_orders(id),
  product_id   text NOT NULL,
  name         text NOT NULL,
  amount_kobo  bigint NOT NULL CHECK (amount_kobo > 0),
  -- card: through the order's Paystack payment; hand: the owner sends it.
  how          text NOT NULL CHECK (how IN ('card', 'hand')),
  status       text NOT NULL CHECK (status IN ('due', 'refunded', 'failed')),
  note         text,
  created_by   text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  done_at      timestamptz,
  done_by      text,
  UNIQUE (order_id, product_id)
);
CREATE INDEX order_part_refunds_due ON order_part_refunds (tenant_id, created_at) WHERE status <> 'refunded';
ALTER TABLE order_part_refunds ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_part_refunds FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_part_refunds TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (status, note, done_at, done_by) ON order_part_refunds TO taskiem_app;

-- +goose Down
DROP TABLE order_part_refunds;
ALTER TABLE storefront_orders DROP COLUMN part_refunded_kobo;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH on_sale AS (SELECT c.row_id AS id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)),
  shown AS (SELECT id FROM on_sale UNION SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z)
  SELECT p.product_id, GREATEST(i.count, 0) / p.uses
    FROM product_stock p JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    JOIN tenants t ON t.id = p.tenant_id AND t.status = 'active'
   WHERE p.tenant_id = p_tenant AND p.product_id = ANY (p_products[1:2000])
     AND (p_tenant = ANY (taskiem_tenant_scope()) OR p.product_id IN (SELECT id FROM shown)
          OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND ((l.a_tenant = p_tenant AND l.b_tenant = ANY (taskiem_tenant_scope()))
                                                                               OR (l.b_tenant = p_tenant AND l.a_tenant = ANY (taskiem_tenant_scope())))))
$$;
-- +goose StatementEnd
DROP TRIGGER storefront_orders_product_days ON storefront_orders;
DROP FUNCTION taskiem_product_day_count();
REVOKE SELECT (main) ON business_places FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, day_end) ON order_settings FROM taskiem_dispatch;
DROP POLICY dispatch_left ON order_settings;
REVOKE SELECT (tenant_id, product_id, place_id, daily_limit) ON product_place_limits FROM taskiem_dispatch;
DROP POLICY dispatch_left ON product_place_limits;
REVOKE SELECT (tenant_id, product_id, kind, day_cap) ON product_kinds FROM taskiem_dispatch;
DROP POLICY dispatch_left ON product_kinds;
DROP TABLE product_days;
