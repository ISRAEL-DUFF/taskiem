-- Ratings (docs/spec/taskiem-for-everyone.md §10.1, "As built: the
-- market's server", step 5): a person rates what they ordered or booked
-- through Taskiem, and the business that served them, once it was
-- delivered or the booking took place.
--
-- * order_ratings: one per order (UNIQUE order_id), the person's, with the
--   business's stars ("Their service, packing and delivery"), the words
--   (optional, at most 500) and, only with words, the name they are shown
--   with ("Chidi O."): stars without words name no one, the business
--   included. Changed for 30 days after it was first given (the API
--   checks the days). A business reports one with a reason (review
--   pending): hidden from averages and pages while Taskiem's review queue
--   (storefront_reviews, kind ratings) looks; kept (shown again) or
--   removed. A business never changes or deletes a rating.
-- * order_rating_items: one per item of the order (product or service,
--   by the market's item id: a size counts for its product), 1 to 5.
-- * Row security: the business reads its own (tenant_isolation; its
--   routes never answer who gave a rating without words, nor the order);
--   the person reads their own (person_reads), and writes only through
--   the customer door's customer.rate, which puts the business in scope.
-- * Each change marks the business for the sweep (discover_dirty), which
--   writes the market's averages again (engine/discover RefreshTx): an
--   item's (market_items.rating_avg, rating_count) and the business's
--   (discover_index.rating_avg, rating_count), each only from 3 shown
--   ratings, else none.
-- * storefront_orders.completed_at: when an order became completed
--   (delivered), set by a trigger; rating_asked_at: when its person was
--   asked to rate it, once (the sweep claims it before it asks).
-- * The definers: the market's averages for tiles and listings
--   (taskiem_market_ratings, shown listings only, averages from 3
--   ratings), and the sweep's list of orders to ask about
--   (taskiem_rating_asks_due: an order (order, app, chat) of a person's
--   delivered a day ago, or a booking a day after its start, never one
--   cancelled, declined or a no-show, and never asked before; within a
--   week; no enquiry, callback, quote, trade, hire, space, tickets or
--   class).

-- +goose Up
ALTER TABLE storefront_orders ADD COLUMN completed_at timestamptz;
ALTER TABLE storefront_orders ADD COLUMN rating_asked_at timestamptz;
GRANT SELECT (completed_at, rating_asked_at, person_id, starts_at) ON storefront_orders TO taskiem_dispatch;
CREATE INDEX storefront_orders_rate_due ON storefront_orders (completed_at)
  WHERE person_id IS NOT NULL AND rating_asked_at IS NULL AND status = 'completed' AND kind IN ('order', 'app', 'chat');
CREATE INDEX storefront_orders_rate_due_bookings ON storefront_orders (starts_at)
  WHERE person_id IS NOT NULL AND rating_asked_at IS NULL AND kind = 'booking';

-- +goose StatementBegin
CREATE FUNCTION taskiem_order_completed_at() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.status = 'completed' AND (TG_OP = 'INSERT' OR OLD.status IS DISTINCT FROM 'completed') THEN
    NEW.completed_at := now();
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER order_completed_at BEFORE INSERT OR UPDATE OF status ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_completed_at();

CREATE TABLE order_ratings (
  id             uuid PRIMARY KEY,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  order_id       uuid NOT NULL REFERENCES storefront_orders(id) ON DELETE CASCADE,
  person_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  -- The order's reference, for the person's card ("You rated it").
  reference      text NOT NULL CHECK (char_length(reference) BETWEEN 1 AND 40),
  business_stars smallint CHECK (business_stars BETWEEN 1 AND 5),
  words          text NOT NULL DEFAULT '' CHECK (char_length(words) <= 500),
  name           text NOT NULL DEFAULT '' CHECK (char_length(name) <= 60),
  review         text CHECK (review IN ('pending', 'kept', 'removed')),
  report_reason  text CHECK (char_length(report_reason) BETWEEN 1 AND 80),
  reported_by    text,
  reported_at    timestamptz,
  reviewed_at    timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (order_id),
  -- A name only with words.
  CHECK (words <> '' OR name = ''),
  CHECK ((review IS NULL) = (reported_at IS NULL))
);
CREATE INDEX order_ratings_list ON order_ratings (tenant_id, updated_at DESC);
CREATE INDEX order_ratings_person ON order_ratings (person_id, tenant_id, reference);
ALTER TABLE order_ratings ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_ratings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_ratings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY person_reads ON order_ratings FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
GRANT SELECT, INSERT, UPDATE, DELETE ON order_ratings TO taskiem_app;
GRANT SELECT (tenant_id) ON order_ratings TO taskiem_dispatch;

CREATE TABLE order_rating_items (
  rating_id  uuid NOT NULL REFERENCES order_ratings(id) ON DELETE CASCADE,
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  person_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind       text NOT NULL CHECK (kind IN ('product', 'service')),
  item_id    text NOT NULL CHECK (char_length(item_id) BETWEEN 1 AND 200),
  name       text NOT NULL DEFAULT '' CHECK (char_length(name) <= 200),
  stars      smallint NOT NULL CHECK (stars BETWEEN 1 AND 5),
  PRIMARY KEY (rating_id, kind, item_id)
);
CREATE INDEX order_rating_items_item ON order_rating_items (tenant_id, kind, item_id);
ALTER TABLE order_rating_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_rating_items FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_rating_items TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY person_reads ON order_rating_items FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
GRANT SELECT, INSERT, UPDATE, DELETE ON order_rating_items TO taskiem_app;

-- A rating given, changed, reported or reviewed marks its business for
-- the sweep, which writes the averages again.
CREATE TRIGGER discover_touch_insert AFTER INSERT ON order_ratings
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();
CREATE TRIGGER discover_touch_update AFTER UPDATE ON order_ratings
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();
CREATE TRIGGER discover_touch_delete AFTER DELETE ON order_ratings
  REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();

-- The business's average and count (from 3 shown ratings), with its
-- listing.
ALTER TABLE discover_index ADD COLUMN rating_avg numeric(2, 1);
ALTER TABLE discover_index ADD COLUMN rating_count int;
GRANT INSERT (rating_avg, rating_count), UPDATE (rating_avg, rating_count) ON discover_index TO taskiem_app;
GRANT SELECT (rating_avg, rating_count) ON discover_index TO taskiem_dispatch;

-- The review queue takes a business's reports of ratings.
ALTER TABLE storefront_reviews DROP CONSTRAINT storefront_reviews_kind_check;
ALTER TABLE storefront_reviews ADD CONSTRAINT storefront_reviews_kind_check
  CHECK (kind IN ('first_publish', 'edit', 'catalogue', 'reports', 'appeal', 'business', 'ratings'));

-- The market's averages for tiles, listings and pages: an item's of the
-- businesses and item ids given (at most 200 of each), and each
-- business's (kind business, item_id ''), of listings that may be shown,
-- only where 3 or more ratings make them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_ratings(p_tenants uuid[], p_items text[])
RETURNS TABLE (business uuid, kind text, item_id text, rating_avg numeric, rating_count int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH t AS (SELECT DISTINCT x FROM unnest(p_tenants[1:200]) x),
       i AS (SELECT DISTINCT x FROM unnest(p_items[1:200]) x)
  SELECT m.tenant_id, m.kind, m.item_id, m.rating_avg, m.rating_count
    FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id AND d.hidden IS NULL
   WHERE m.tenant_id IN (SELECT x FROM t) AND m.item_id IN (SELECT x FROM i) AND m.rating_count >= 3 AND m.rating_avg IS NOT NULL
  UNION ALL
  SELECT d.tenant_id, 'business', '', d.rating_avg, d.rating_count
    FROM discover_index d
   WHERE d.tenant_id IN (SELECT x FROM t) AND d.hidden IS NULL AND d.rating_count >= 3 AND d.rating_avg IS NOT NULL
$$;
-- +goose StatementEnd

-- The orders to ask a person to rate (the sweep, at most p_limit): an
-- order of a person's for products (kind order from the page, app made
-- in the app, chat confirmed from their messages) delivered (completed)
-- a day to a week ago, or a booking whose start was a day to a week ago
-- and that went ahead (accepted, paid or completed: never cancelled,
-- declined, a no-show or refunded); never asked before. No other kind:
-- an enquiry, a callback, a quote or a trade is no purchase, and a hire,
-- a space, tickets or a class is a front's form whose lines are not the
-- market's items (api/ratings.go refuses them too). The oldest first.
-- Ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_rating_asks_due(p_limit int)
RETURNS TABLE (tenant_id uuid, order_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT x.tenant_id, x.id FROM (
    SELECT o.tenant_id, o.id, o.completed_at AS at FROM storefront_orders o
     WHERE o.person_id IS NOT NULL AND o.rating_asked_at IS NULL AND o.status = 'completed' AND o.kind IN ('order', 'app', 'chat')
       AND o.completed_at <= now() - interval '1 day' AND o.completed_at > now() - interval '7 days'
    UNION ALL
    SELECT o.tenant_id, o.id, o.starts_at FROM storefront_orders o
     WHERE o.person_id IS NOT NULL AND o.rating_asked_at IS NULL AND o.kind = 'booking'
       AND o.status IN ('accepted', 'paid', 'completed')
       AND o.starts_at <= now() - interval '1 day' AND o.starts_at > now() - interval '7 days') x
   ORDER BY x.at, x.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_market_ratings(uuid[], text[])', 'taskiem_rating_asks_due(int)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- The customer door, as 01493's, with customer.rate: a person rates an
-- order or a booking of theirs that was delivered or took place. Of no
-- area, and taken even from a person the business blocked: a business
-- cannot keep its customers from rating it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_enter(p_person uuid, p_tenant uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_area text[];
  v_thread boolean;
  v_blocked boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'the customer door is for the person signed in' USING ERRCODE = '42501';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant AND status = 'active' AND kind = 'business') THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  v_area := CASE p_action
    WHEN 'customer.start' THEN ARRAY['orders']
    WHEN 'customer.chat' THEN ARRAY['orders']
    WHEN 'customer.block' THEN ARRAY[]::text[]
    WHEN 'customer.shop' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.book' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.order' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.booking' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.pay' THEN ARRAY['orders']
    WHEN 'customer.orders' THEN ARRAY['orders']
    -- Customers' tools (made tools T5): workflows, of no area.
    WHEN 'customer.tools' THEN ARRAY[]::text[]
    WHEN 'customer.tool' THEN ARRAY[]::text[]
    WHEN 'customer.answer' THEN ARRAY[]::text[]
    -- A look from Discover (01493): an item's page, a service's free times.
    WHEN 'customer.look' THEN ARRAY['storefront']
    -- Rating an order or a booking (01495).
    WHEN 'customer.rate' THEN ARRAY[]::text[]
  END;
  IF v_area IS NULL THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, blocked_at IS NOT NULL INTO v_thread, v_blocked FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF COALESCE(v_blocked, false) AND p_action NOT IN ('customer.block', 'customer.look', 'customer.rate') THEN
    RAISE EXCEPTION 'the business does not take messages from this customer' USING ERRCODE = '42501', HINT = 'blocked';
  END IF;
  IF p_action = 'customer.look' THEN
    -- A look from Discover (01493), with or without a conversation: while
    -- the business's listing may be shown, and never by a person who
    -- reported it (their reports' keyed digest, given by the caller as
    -- the market's definers take it). Read only, and not written to the
    -- chain: who looked is kept nowhere.
    IF NOT (p_detail ? 'reporter') THEN
      RAISE EXCEPTION 'a look names its reporter digest' USING ERRCODE = '22023';
    END IF;
    IF NOT (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant) AND taskiem_discover_open(p_tenant))
       OR EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.site_id = p_tenant
                   AND r.ip_hash = decode(p_detail ->> 'reporter', 'hex')) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF NOT COALESCE(v_thread, false) THEN
    IF p_action <> 'customer.start' THEN
      RAISE EXCEPTION 'no conversation with the business' USING ERRCODE = 'P0002';
    END IF;
    -- Opening one: from its published shop, its live chat link (the
    -- code's keyed hash, checked here, never a word from the caller), an
    -- order the person placed with it (in the app, or a confirmed one
    -- found by their phone), or its listing in Discover.
    IF NOT (EXISTS (SELECT 1 FROM storefronts WHERE tenant_id = p_tenant AND status = 'published')
        OR EXISTS (SELECT 1 FROM customer_chat_codes c WHERE c.tenant_id = p_tenant AND c.replaced_at IS NULL
                    AND p_detail ? 'code_hash' AND c.code_hash = decode(p_detail ->> 'code_hash', 'hex'))
        OR EXISTS (SELECT 1 FROM storefront_orders WHERE tenant_id = p_tenant AND person_id = p_person)
        -- Listed in Discover with its Chat button (00461): the public may
        -- start a chat from its listing, while the listing may be shown.
        OR (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant AND d.can_chat) AND taskiem_discover_open(p_tenant))
        -- A confirmed storefront order of theirs with it, found through the
        -- phone index by their own verified phone (stage 2's "theirs":
        -- made after the phone was verified, or confirmed with "These are
        -- mine"). The caller gives only the narrowed index key; the hash is
        -- made here from the person's phone, so a wrong key finds nothing.
        OR (p_detail ? 'index_key' AND EXISTS (SELECT 1 FROM taskiem_customer_phone_orders(p_person, decode(p_detail ->> 'index_key', 'hex'), p_tenant, 1)))) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(v_area) a(area)
      JOIN business_areas b ON b.tenant_id = p_tenant AND b.area = a.area AND NOT b.enabled) THEN
    RAISE EXCEPTION 'the business has turned this off' USING ERRCODE = '55000', HINT = 'area_off';
  END IF;
  -- The person's first chat with the business: a sign-up code it owes for
  -- (an account made through its link) is charged now, once. Rolled back
  -- with the start if the start fails.
  IF p_action = 'customer.start' AND NOT COALESCE(v_thread, false) THEN
    PERFORM taskiem_customer_signup_charge(p_person, p_tenant);
  END IF;
  PERFORM set_config('app.tenant_scope', '{' || p_tenant::text || '}', true);
  -- Reading an answer of one's own run is asked again and again: checked,
  -- not written to the chain (its start was).
  -- Nor is reading a rating to show or change it (customer.rate with
  -- read): only giving or changing one is.
  IF p_action NOT IN ('customer.answer', 'customer.look')
     AND NOT (p_action = 'customer.rate' AND COALESCE(p_detail ->> 'read', '') = 'true') THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- The customer door as 01493 left it.
CREATE OR REPLACE FUNCTION taskiem_customer_enter(p_person uuid, p_tenant uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_area text[];
  v_thread boolean;
  v_blocked boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'the customer door is for the person signed in' USING ERRCODE = '42501';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant AND status = 'active' AND kind = 'business') THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  v_area := CASE p_action
    WHEN 'customer.start' THEN ARRAY['orders']
    WHEN 'customer.chat' THEN ARRAY['orders']
    WHEN 'customer.block' THEN ARRAY[]::text[]
    WHEN 'customer.shop' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.book' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.order' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.booking' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.pay' THEN ARRAY['orders']
    WHEN 'customer.orders' THEN ARRAY['orders']
    -- Customers' tools (made tools T5): workflows, of no area.
    WHEN 'customer.tools' THEN ARRAY[]::text[]
    WHEN 'customer.tool' THEN ARRAY[]::text[]
    WHEN 'customer.answer' THEN ARRAY[]::text[]
    -- A look from Discover (01493): an item's page, a service's free times.
    WHEN 'customer.look' THEN ARRAY['storefront']
  END;
  IF v_area IS NULL THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, blocked_at IS NOT NULL INTO v_thread, v_blocked FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF COALESCE(v_blocked, false) AND p_action NOT IN ('customer.block', 'customer.look') THEN
    RAISE EXCEPTION 'the business does not take messages from this customer' USING ERRCODE = '42501', HINT = 'blocked';
  END IF;
  IF p_action = 'customer.look' THEN
    -- A look from Discover (01493), with or without a conversation: while
    -- the business's listing may be shown, and never by a person who
    -- reported it (their reports' keyed digest, given by the caller as
    -- the market's definers take it). Read only, and not written to the
    -- chain: who looked is kept nowhere.
    IF NOT (p_detail ? 'reporter') THEN
      RAISE EXCEPTION 'a look names its reporter digest' USING ERRCODE = '22023';
    END IF;
    IF NOT (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant) AND taskiem_discover_open(p_tenant))
       OR EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.site_id = p_tenant
                   AND r.ip_hash = decode(p_detail ->> 'reporter', 'hex')) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF NOT COALESCE(v_thread, false) THEN
    IF p_action <> 'customer.start' THEN
      RAISE EXCEPTION 'no conversation with the business' USING ERRCODE = 'P0002';
    END IF;
    -- Opening one: from its published shop, its live chat link (the
    -- code's keyed hash, checked here, never a word from the caller), an
    -- order the person placed with it (in the app, or a confirmed one
    -- found by their phone), or its listing in Discover.
    IF NOT (EXISTS (SELECT 1 FROM storefronts WHERE tenant_id = p_tenant AND status = 'published')
        OR EXISTS (SELECT 1 FROM customer_chat_codes c WHERE c.tenant_id = p_tenant AND c.replaced_at IS NULL
                    AND p_detail ? 'code_hash' AND c.code_hash = decode(p_detail ->> 'code_hash', 'hex'))
        OR EXISTS (SELECT 1 FROM storefront_orders WHERE tenant_id = p_tenant AND person_id = p_person)
        -- Listed in Discover with its Chat button (00461): the public may
        -- start a chat from its listing, while the listing may be shown.
        OR (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant AND d.can_chat) AND taskiem_discover_open(p_tenant))
        -- A confirmed storefront order of theirs with it, found through the
        -- phone index by their own verified phone (stage 2's "theirs":
        -- made after the phone was verified, or confirmed with "These are
        -- mine"). The caller gives only the narrowed index key; the hash is
        -- made here from the person's phone, so a wrong key finds nothing.
        OR (p_detail ? 'index_key' AND EXISTS (SELECT 1 FROM taskiem_customer_phone_orders(p_person, decode(p_detail ->> 'index_key', 'hex'), p_tenant, 1)))) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(v_area) a(area)
      JOIN business_areas b ON b.tenant_id = p_tenant AND b.area = a.area AND NOT b.enabled) THEN
    RAISE EXCEPTION 'the business has turned this off' USING ERRCODE = '55000', HINT = 'area_off';
  END IF;
  -- The person's first chat with the business: a sign-up code it owes for
  -- (an account made through its link) is charged now, once. Rolled back
  -- with the start if the start fails.
  IF p_action = 'customer.start' AND NOT COALESCE(v_thread, false) THEN
    PERFORM taskiem_customer_signup_charge(p_person, p_tenant);
  END IF;
  PERFORM set_config('app.tenant_scope', '{' || p_tenant::text || '}', true);
  -- Reading an answer of one's own run is asked again and again: checked,
  -- not written to the chain (its start was).
  IF p_action NOT IN ('customer.answer', 'customer.look') THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_rating_asks_due(int);
DROP FUNCTION taskiem_market_ratings(uuid[], text[]);
DELETE FROM storefront_reviews WHERE kind = 'ratings';
ALTER TABLE storefront_reviews DROP CONSTRAINT storefront_reviews_kind_check;
ALTER TABLE storefront_reviews ADD CONSTRAINT storefront_reviews_kind_check
  CHECK (kind IN ('first_publish', 'edit', 'catalogue', 'reports', 'appeal', 'business'));
ALTER TABLE discover_index DROP COLUMN rating_count;
ALTER TABLE discover_index DROP COLUMN rating_avg;
DROP TABLE order_rating_items;
DROP TABLE order_ratings;
DROP TRIGGER order_completed_at ON storefront_orders;
DROP FUNCTION taskiem_order_completed_at();
DROP INDEX storefront_orders_rate_due_bookings;
DROP INDEX storefront_orders_rate_due;
ALTER TABLE storefront_orders DROP COLUMN rating_asked_at;
ALTER TABLE storefront_orders DROP COLUMN completed_at;
