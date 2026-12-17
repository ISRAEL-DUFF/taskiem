-- A busy day of orders, fixes to phases 4 and 5 (docs/spec/busy-day.md).
--
-- Phase 5, what is made daily:
-- * taskiem_product_day_count counts each order's change as one pass in
--   product order (no two orders take the same counts in two orders, so
--   none waits on the other for ever); a size's or colour's lines count on
--   their product, where its limit is set; an order waiting for its
--   customer to agree new prices counts what it would now be.
-- * taskiem_product_left reads a size's or colour's limit from its product.
-- * What is sold is the counts' alone: the app role may insert a day's row
--   (to lock it, mark it out, count what was made), never set what is sold.
-- * storefront_orders (tenant_id, run_id): the orders' approvals are read
--   by their run.
--
-- Phase 4, notifications:
-- * order_held: each request to accept or to finish a shop order not sent
--   to a person one by one (busy, or they hear only what needs them), until
--   a summary tells them of it (told_at): a summary tells exactly what was
--   held, once, however the busy spell ends.
-- * taskiem_order_summaries_due: the businesses with something held and
--   not yet told.
-- * taskiem_order_days_due: only the days whose card is still to post or
--   whose record is due (the day has ended), not every open day.
-- * order_day_cards: who has a day's card, so one who starts working the
--   orders later in the day gets it too.
-- * The day 01515 ran on was marked carded and closed with the days before
--   it: it is open again.
-- +goose Up
CREATE INDEX storefront_orders_run ON storefront_orders (tenant_id, run_id) WHERE run_id IS NOT NULL;

REVOKE INSERT ON product_days FROM taskiem_app;
GRANT INSERT (tenant_id, product_id, place_id, day, made, out_at, out_by) ON product_days TO taskiem_app;

-- The product each of an order's lines counts on, with how many.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_product_lines(p_tenant uuid, p_basket jsonb) RETURNS TABLE (product_id text, n bigint)
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  WITH l AS (SELECT x->>'id' AS id, COALESCE((x->>'quantity')::int, 0) AS q
               FROM jsonb_array_elements(CASE WHEN jsonb_typeof(p_basket) = 'array' THEN p_basket ELSE '[]'::jsonb END) x
              WHERE COALESCE(x->>'id', '') <> ''),
  sizes AS (SELECT DISTINCT ON (z->>'id') z->>'id' AS size_id, c.row_id AS parent
              FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id,
                   jsonb_array_elements(CASE WHEN jsonb_typeof(c.item->'sizes') = 'array' THEN c.item->'sizes' ELSE '[]'::jsonb END) z
             WHERE s.tenant_id = p_tenant AND z->>'id' IN (SELECT id FROM l) ORDER BY z->>'id', c.row_id)
  SELECT COALESCE(s.parent, l.id), sum(l.q)::bigint FROM l LEFT JOIN sizes s ON s.size_id = l.id GROUP BY 1
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_product_lines(uuid, jsonb) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_product_lines(uuid, jsonb) FROM PUBLIC;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_day_count() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  r record;
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage AND NEW.place_id IS NOT DISTINCT FROM OLD.place_id
     AND NEW.business_day IS NOT DISTINCT FROM OLD.business_day AND NEW.basket IS NOT DISTINCT FROM OLD.basket
     AND NEW.kind IS NOT DISTINCT FROM OLD.kind AND NEW.status IS NOT DISTINCT FROM OLD.status
     AND NEW.price_change IS NOT DISTINCT FROM OLD.price_change THEN
    RETURN NULL;
  END IF;
  -- What the order counted (OLD) and counts now (NEW), each a day and
  -- place's change, applied in one pass in product order.
  FOR r IN
    WITH was AS (
      SELECT OLD.place_id AS place_id, OLD.business_day AS day, p.product_id, -p.n AS n
        FROM taskiem_order_product_lines(OLD.tenant_id,
               CASE WHEN OLD.status = 'price_changed' AND OLD.price_change ? 'basket' THEN OLD.price_change->'basket' ELSE OLD.basket END) p
       WHERE TG_OP IN ('UPDATE', 'DELETE') AND OLD.kind IN ('order', 'app', 'chat', 'trade') AND OLD.stage <> 'cancelled'),
    now_ AS (
      SELECT NEW.place_id AS place_id, NEW.business_day AS day, p.product_id, p.n
        FROM taskiem_order_product_lines(NEW.tenant_id,
               CASE WHEN NEW.status = 'price_changed' AND NEW.price_change ? 'basket' THEN NEW.price_change->'basket' ELSE NEW.basket END) p
       WHERE TG_OP IN ('INSERT', 'UPDATE') AND NEW.kind IN ('order', 'app', 'chat', 'trade') AND NEW.stage <> 'cancelled')
    SELECT place_id, day, product_id, sum(n)::int AS n FROM (SELECT * FROM was UNION ALL SELECT * FROM now_) c
     GROUP BY place_id, day, product_id HAVING sum(n) <> 0
     ORDER BY product_id, place_id, day
  LOOP
    INSERT INTO product_days AS d (tenant_id, product_id, place_id, day, sold)
    VALUES (COALESCE(NEW.tenant_id, OLD.tenant_id), r.product_id, r.place_id, r.day, GREATEST(r.n, 0))
    ON CONFLICT (tenant_id, product_id, place_id, day) DO UPDATE SET sold = GREATEST(d.sold + r.n, 0);
  END LOOP;
  RETURN NULL;
END
$$;
-- +goose StatementEnd

-- Today's and yesterday's counts, made again as the trigger now counts.
UPDATE product_days SET sold = 0 WHERE day >= current_date - 1;
INSERT INTO product_days AS d (tenant_id, product_id, place_id, day, sold)
SELECT o.tenant_id, p.product_id, o.place_id, o.business_day, sum(p.n)
  FROM storefront_orders o,
       taskiem_order_product_lines(o.tenant_id, CASE WHEN o.status = 'price_changed' AND o.price_change ? 'basket' THEN o.price_change->'basket' ELSE o.basket END) p
 WHERE o.business_day >= current_date - 1 AND o.kind IN ('order', 'app', 'chat', 'trade') AND o.stage <> 'cancelled'
 GROUP BY 1, 2, 3, 4
ON CONFLICT (tenant_id, product_id, place_id, day) DO UPDATE SET sold = EXCLUDED.sold;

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

-- The products asked for that are sold out for today alone (made daily or
-- to order over today's limit, or out for today), so a page can say
-- "Sold out today" (back tomorrow) rather than "Sold out". Readable as
-- taskiem_product_left is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_product_out_today(p_tenant uuid, p_products text[])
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
ALTER FUNCTION taskiem_product_out_today(uuid, text[]) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_product_out_today(uuid, text[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_product_out_today(uuid, text[]) TO taskiem_public, taskiem_app;

CREATE TABLE order_held (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  run_id     uuid NOT NULL,
  step_id    text NOT NULL,
  order_id   uuid NOT NULL REFERENCES storefront_orders(id),
  held_at    timestamptz NOT NULL DEFAULT now(),
  told_at    timestamptz,
  PRIMARY KEY (tenant_id, user_id, run_id, step_id)
);
CREATE INDEX order_held_untold ON order_held (tenant_id, user_id) WHERE told_at IS NULL;
CREATE INDEX order_held_untold_any ON order_held (tenant_id) WHERE told_at IS NULL;
ALTER TABLE order_held ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_held FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_held TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch_due ON order_held FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT, INSERT, UPDATE (told_at) ON order_held TO taskiem_app;
GRANT SELECT (tenant_id, told_at) ON order_held TO taskiem_dispatch;

DROP FUNCTION taskiem_order_summaries_due();
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_summaries_due()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT h.tenant_id FROM order_held h WHERE h.told_at IS NULL
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_summaries_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_summaries_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_summaries_due() TO taskiem_app;

DROP FUNCTION taskiem_order_days_due(int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_days_due(p_limit int, p_now timestamptz)
RETURNS TABLE (tenant_id uuid, day date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.day FROM order_days d
   WHERE d.day > (p_now AT TIME ZONE 'Africa/Lagos')::date - 7
     AND (d.carded_at IS NULL
          OR (d.closed_at IS NULL AND d.day < taskiem_business_day(p_now, COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = d.tenant_id), '22:00'))))
   ORDER BY d.day, d.first_at
   LIMIT GREATEST(LEAST(p_limit, 1000), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_days_due(int, timestamptz) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_days_due(int, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_days_due(int, timestamptz) TO taskiem_app;

CREATE TABLE order_day_cards (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  day        date NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, day)
);
ALTER TABLE order_day_cards ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_day_cards FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_day_cards TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON order_day_cards TO taskiem_app;

-- The day 01515 ran on: open again, its card still to post.
UPDATE order_days d SET carded_at = NULL, closed_at = NULL
 WHERE d.closed_at IS NOT NULL
   AND d.day >= taskiem_business_day(now(), COALESCE((SELECT s.day_end FROM order_settings s WHERE s.tenant_id = d.tenant_id), '22:00'));

-- +goose Down
DROP TABLE order_day_cards;
DROP FUNCTION taskiem_product_out_today(uuid, text[]);
DROP FUNCTION taskiem_order_days_due(int, timestamptz);
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_days_due(p_limit int)
RETURNS TABLE (tenant_id uuid, day date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.day FROM order_days d
   WHERE (d.carded_at IS NULL OR d.closed_at IS NULL) AND d.day > current_date - 7
   ORDER BY d.day, d.first_at
   LIMIT GREATEST(LEAST(p_limit, 1000), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_days_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_days_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_days_due(int) TO taskiem_app;
DROP FUNCTION taskiem_order_summaries_due();
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_summaries_due()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.tenant_id FROM storefront_orders o
   WHERE o.created_at > now() - interval '5 minutes' AND o.kind NOT IN ('enquiry', 'callback')
   GROUP BY o.tenant_id HAVING count(*) > 5
  UNION
  SELECT DISTINCT s.tenant_id FROM order_summaries s
   WHERE s.sent_at > now() - interval '30 minutes'
     AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = s.tenant_id AND o.created_at > s.told_to
                   AND o.kind NOT IN ('enquiry', 'callback'))
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_summaries_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_summaries_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_summaries_due() TO taskiem_app;
DROP TABLE order_held;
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
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_day_count() RETURNS trigger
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
DROP FUNCTION taskiem_order_product_lines(uuid, jsonb);
REVOKE INSERT (tenant_id, product_id, place_id, day, made, out_at, out_by) ON product_days FROM taskiem_app;
GRANT INSERT ON product_days TO taskiem_app;
DROP INDEX storefront_orders_run;
