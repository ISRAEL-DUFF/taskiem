-- The market's item page and a service's free times without a chat, and
-- services that come to you (docs/spec/taskiem-for-everyone.md §10.1,
-- "As built: the market's server").
--
-- * The customer door (taskiem_customer_enter) takes customer.look: a
--   person signed in looks at a business's item or a service's free
--   times from Discover, with or without a conversation, while its
--   listing may be shown (taskiem_discover_open) and never when the
--   person reported it (the market's keyed digest, p_detail.reporter).
--   Its area is the storefront's; a business that blocked the person
--   still shows what its listing shows. A look is read only (the caller
--   undoes its transaction) and is not written to the business's chain:
--   who looked is kept nowhere.
-- * market_items.comes_to_you: a service done at the customer's place
--   (the services table's "Comes to you" column, engine/storefront
--   Columns.ComesToYou), answered by the market's definers; and
--   market_items.travels_to, the areas such a service travels to
--   (Columns.TravelsTo), lower-cased: "Delivers to <area>" (p_delivers_to)
--   finds a product delivered there or a service that comes to you
--   there.
-- * A booking made, moved or cancelled (storefront_claims on the
--   booking calendar) marks the business for the sweep, so its services'
--   next free times are written again
--   (taskiem_discover_touch_bookings), when it has services in the
--   market.

-- +goose Up
ALTER TABLE market_items ADD COLUMN comes_to_you boolean NOT NULL DEFAULT false;
ALTER TABLE market_items ADD COLUMN travels_to text[] NOT NULL DEFAULT '{}';
GRANT SELECT (comes_to_you, travels_to) ON market_items TO taskiem_dispatch;

DROP FUNCTION taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int);
DROP FUNCTION taskiem_market_home(text, double precision, double precision, timestamptz, bytea);
-- As 01492's, with whether a service comes to you.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_items(p_kind text, p_query text, p_category text, p_area text, p_lat double precision, p_lng double precision,
  p_open_now boolean, p_delivers_to text, p_min_kobo bigint, p_max_kobo bigint, p_sort text, p_at timestamptz, p_reporter bytea,
  p_limit int, p_offset int)
RETURNS TABLE (business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision,
               item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean,
               minutes int, next_free timestamptz, comes_to_you boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_q tsquery := taskiem_market_query(p_query);
  v_area tsquery := taskiem_market_area(p_area);
  v_kind text := NULLIF(btrim(COALESCE(p_kind, '')), '');
  v_cat text := NULLIF(btrim(COALESCE(p_category, '')), '');
  v_to text := NULLIF(lower(btrim(COALESCE(p_delivers_to, ''))), '');
  v_near boolean := p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180;
  v_at timestamptz := COALESCE(p_at, now());
  v_lim int := LEAST(GREATEST(COALESCE(p_limit, 20), 1), 21);
  v_off int := LEAST(GREATEST(COALESCE(p_offset, 0), 0), 200);
  v_where text := 'd.hidden IS NULL';
  v_km text := 'NULL::double precision';
  v_order text;
  v_cols text;
BEGIN
  IF v_q IS NOT NULL AND v_q = ''::tsquery OR v_area IS NOT NULL AND v_area = ''::tsquery THEN
    RETURN;
  END IF;
  IF v_kind IS NOT NULL THEN
    v_where := v_where || ' AND m.kind = $1';
  END IF;
  IF v_q IS NOT NULL THEN
    v_where := v_where || ' AND m.search @@ $2';
  END IF;
  IF v_cat IS NOT NULL THEN
    v_where := v_where || ' AND m.categories && ARRAY[$3]';
  END IF;
  IF v_area IS NOT NULL THEN
    v_where := v_where || ' AND m.area_search @@ $4';
  END IF;
  IF COALESCE(p_open_now, false) THEN
    v_where := v_where || ' AND taskiem_hours_open(d.hours, $7)';
  END IF;
  IF v_to IS NOT NULL THEN
    -- Delivered to the area, or a service that comes to you there.
    v_where := v_where || ' AND (EXISTS (SELECT 1 FROM unnest(m.delivers_to) z WHERE z = $8 OR position($8 IN z) > 0)'
      || ' OR (m.kind = ''service'' AND m.comes_to_you AND EXISTS (SELECT 1 FROM unnest(m.travels_to) z WHERE z = $8 OR position($8 IN z) > 0)))';
  END IF;
  IF p_min_kobo IS NOT NULL THEN
    v_where := v_where || ' AND m.price_kobo >= $9';
  END IF;
  IF p_max_kobo IS NOT NULL THEN
    v_where := v_where || ' AND m.price_kobo <= $10';
  END IF;
  IF p_reporter IS NOT NULL THEN
    v_where := v_where || ' AND NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = ''discover'' AND r.ip_hash = $11 AND r.site_id = m.tenant_id)';
  END IF;
  IF v_near THEN
    v_km := 'round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(m.lat - $5) / 2), 2)'
         || ' + cos(radians($5)) * cos(radians(m.lat)) * power(sin(radians(m.lng - $6) / 2), 2)))))::numeric, 1)::double precision';
  END IF;
  v_cols := 'm.tenant_id, d.name, d.area, d.photo, d.hours, d.checked, ' || v_km || ' AS km, m.item_id, m.kind, m.name, m.line, m.price_kobo,'
         || ' m.photo_320, m.photo_800, m.few_left, m.minutes, CASE WHEN m.next_free > $7 THEN m.next_free END AS next_free, m.comes_to_you';
  v_order := CASE WHEN v_q IS NOT NULL THEN 'to_tsvector(''simple'', m.name) @@ $2 DESC, ts_rank(m.search, $2) DESC, ' ELSE '' END
          || '(m.photo_320 IS NULL AND m.photo_800 IS NULL), m.added_at DESC, m.tenant_id, m.position, m.item_id';
  IF p_sort = 'price_up' THEN
    v_order := 'm.price_kobo ASC NULLS LAST, ' || v_order;
  ELSIF p_sort = 'price_down' THEN
    v_order := 'm.price_kobo DESC NULLS LAST, ' || v_order;
  ELSIF p_sort = 'nearest' AND v_near THEN
    -- Those with a place, the nearest first through the place's index;
    -- then the rest in the default order.
    RETURN QUERY EXECUTE format(
      'SELECT x.tenant_id, x.name, x.area, x.photo, x.hours, x.checked, x.km, x.item_id, x.kind, x.mname, x.line, x.price_kobo, x.photo_320,'
      || ' x.photo_800, x.few_left, x.minutes, x.next_free, x.comes_to_you FROM ('
      || '(SELECT %1$s, m.name AS mname, 0 AS part, 0::bigint AS n FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id'
      || ' WHERE %2$s AND m.place IS NOT NULL ORDER BY m.place <-> point($6, $5) LIMIT $12 + $13)'
      || ' UNION ALL '
      || '(SELECT %1$s, m.name, 1, row_number() OVER (ORDER BY %3$s) FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id'
      || ' WHERE %2$s AND m.place IS NULL ORDER BY %3$s LIMIT $12 + $13)) x'
      || ' ORDER BY x.part, x.km, x.n, x.tenant_id, x.item_id OFFSET $13 LIMIT $12',
      replace(v_cols, 'm.name,', ''), v_where, v_order)
      USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, p_reporter, v_lim, v_off;
    RETURN;
  END IF;
  RETURN QUERY EXECUTE format('SELECT %1$s FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id WHERE %2$s ORDER BY %3$s OFFSET $13 LIMIT $12',
      v_cols, v_where, v_order)
    USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, p_reporter, v_lim, v_off;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_home(p_area text, p_lat double precision, p_lng double precision, p_at timestamptz, p_reporter bytea)
RETURNS TABLE (row_key text, business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean,
               km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text,
               few_left boolean, minutes int, next_free timestamptz, comes_to_you boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH arg AS (
    SELECT taskiem_market_area(p_area) AS area, COALESCE(p_at, now()) AS at,
           p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180 AS near
  ), base AS (
    SELECT m.tenant_id, m.kind, m.item_id, m.position, m.name, m.line, m.price_kobo, m.photo_320, m.photo_800, m.few_left, m.minutes,
           CASE WHEN m.next_free > a.at THEN m.next_free END AS next_free, m.comes_to_you, m.categories, m.added_at,
           d.name AS bname, d.area AS barea, d.photo AS bphoto, d.hours AS bhours, d.checked AS bchecked,
           CASE WHEN a.near AND m.lat IS NOT NULL THEN
             round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(m.lat - p_lat) / 2), 2)
               + cos(radians(p_lat)) * cos(radians(m.lat)) * power(sin(radians(m.lng - p_lng) / 2), 2)))))::numeric, 1)::double precision END AS km
      FROM arg a
      JOIN market_items m ON a.area IS NULL OR m.area_search @@ a.area
      JOIN discover_index d ON d.tenant_id = m.tenant_id AND d.hidden IS NULL
     WHERE (p_reporter IS NULL OR NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.ip_hash = p_reporter AND r.site_id = m.tenant_id))
  ), each_cat AS (
    SELECT c.key, b.*, row_number() OVER (PARTITION BY c.key, b.tenant_id ORDER BY b.km ASC NULLS LAST,
             (b.photo_320 IS NULL AND b.photo_800 IS NULL), b.added_at DESC, b.position, b.item_id) AS per_business
      FROM base b CROSS JOIN LATERAL unnest(b.categories) AS c(key)
     WHERE b.kind = 'product'
  ), cats AS (
    SELECT e.*, row_number() OVER (PARTITION BY e.key ORDER BY e.km ASC NULLS LAST, (e.photo_320 IS NULL AND e.photo_800 IS NULL),
             e.added_at DESC, e.tenant_id, e.position, e.item_id) AS n,
           count(*) OVER (PARTITION BY e.key) AS total
      FROM each_cat e WHERE e.per_business <= 3
  ), book AS (
    SELECT b.* FROM base b WHERE b.kind = 'service' AND b.next_free IS NOT NULL
     ORDER BY b.next_free, b.km ASC NULLS LAST, b.tenant_id, b.item_id LIMIT 10
  )
  SELECT * FROM (
    SELECT 'category:' || c.key, c.tenant_id, c.bname, c.barea, c.bphoto, c.bhours, c.bchecked, c.km, c.item_id, c.kind, c.name, c.line,
           c.price_kobo, c.photo_320, c.photo_800, c.few_left, c.minutes, c.next_free, c.comes_to_you
      FROM cats c WHERE c.n <= 10 AND c.total >= 3
     ORDER BY c.key, c.n) r1
  UNION ALL
  SELECT * FROM (
    SELECT 'book', b.tenant_id, b.bname, b.barea, b.bphoto, b.bhours, b.bchecked, b.km, b.item_id, b.kind, b.name, b.line,
           b.price_kobo, b.photo_320, b.photo_800, b.few_left, b.minutes, b.next_free, b.comes_to_you
      FROM book b) r2
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int)',
    'taskiem_market_home(text, double precision, double precision, timestamptz, bytea)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- A booking made, moved or cancelled marks its business for the sweep,
-- when it has services in the market: their next free times change.
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_touch_bookings() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  INSERT INTO discover_dirty (tenant_id)
    SELECT DISTINCT c.tenant_id FROM changed c
     WHERE c.block_id IS NULL
       AND EXISTS (SELECT 1 FROM market_items m WHERE m.tenant_id = c.tenant_id AND m.kind = 'service')
    ON CONFLICT (tenant_id) DO UPDATE SET at = clock_timestamp();
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_discover_touch_bookings() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_discover_touch_bookings() FROM PUBLIC;
CREATE TRIGGER discover_touch_insert AFTER INSERT ON storefront_claims
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_bookings();
CREATE TRIGGER discover_touch_update AFTER UPDATE ON storefront_claims
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_bookings();
CREATE TRIGGER discover_touch_delete AFTER DELETE ON storefront_claims
  REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_bookings();

-- The customer door, as 00569's, with customer.look.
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

-- +goose Down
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
  END;
  IF v_area IS NULL THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, blocked_at IS NOT NULL INTO v_thread, v_blocked FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF COALESCE(v_blocked, false) AND p_action <> 'customer.block' THEN
    RAISE EXCEPTION 'the business does not take messages from this customer' USING ERRCODE = '42501', HINT = 'blocked';
  END IF;
  IF NOT COALESCE(v_thread, false) THEN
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
  IF p_action <> 'customer.answer' THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd
DROP TRIGGER discover_touch_delete ON storefront_claims;
DROP TRIGGER discover_touch_update ON storefront_claims;
DROP TRIGGER discover_touch_insert ON storefront_claims;
DROP FUNCTION taskiem_discover_touch_bookings();
DROP FUNCTION taskiem_market_home(text, double precision, double precision, timestamptz, bytea);
DROP FUNCTION taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_items(p_kind text, p_query text, p_category text, p_area text, p_lat double precision, p_lng double precision,
  p_open_now boolean, p_delivers_to text, p_min_kobo bigint, p_max_kobo bigint, p_sort text, p_at timestamptz, p_reporter bytea,
  p_limit int, p_offset int)
RETURNS TABLE (business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision,
               item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean,
               minutes int, next_free timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_q tsquery := taskiem_market_query(p_query);
  v_area tsquery := taskiem_market_area(p_area);
  v_kind text := NULLIF(btrim(COALESCE(p_kind, '')), '');
  v_cat text := NULLIF(btrim(COALESCE(p_category, '')), '');
  v_to text := NULLIF(lower(btrim(COALESCE(p_delivers_to, ''))), '');
  v_near boolean := p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180;
  v_at timestamptz := COALESCE(p_at, now());
  v_lim int := LEAST(GREATEST(COALESCE(p_limit, 20), 1), 21);
  v_off int := LEAST(GREATEST(COALESCE(p_offset, 0), 0), 200);
  v_where text := 'd.hidden IS NULL';
  v_km text := 'NULL::double precision';
  v_order text;
  v_cols text;
BEGIN
  IF v_q IS NOT NULL AND v_q = ''::tsquery OR v_area IS NOT NULL AND v_area = ''::tsquery THEN
    RETURN;
  END IF;
  IF v_kind IS NOT NULL THEN
    v_where := v_where || ' AND m.kind = $1';
  END IF;
  IF v_q IS NOT NULL THEN
    v_where := v_where || ' AND m.search @@ $2';
  END IF;
  IF v_cat IS NOT NULL THEN
    v_where := v_where || ' AND m.categories && ARRAY[$3]';
  END IF;
  IF v_area IS NOT NULL THEN
    v_where := v_where || ' AND m.area_search @@ $4';
  END IF;
  IF COALESCE(p_open_now, false) THEN
    v_where := v_where || ' AND taskiem_hours_open(d.hours, $7)';
  END IF;
  IF v_to IS NOT NULL THEN
    v_where := v_where || ' AND EXISTS (SELECT 1 FROM unnest(m.delivers_to) z WHERE z = $8 OR position($8 IN z) > 0)';
  END IF;
  IF p_min_kobo IS NOT NULL THEN
    v_where := v_where || ' AND m.price_kobo >= $9';
  END IF;
  IF p_max_kobo IS NOT NULL THEN
    v_where := v_where || ' AND m.price_kobo <= $10';
  END IF;
  IF p_reporter IS NOT NULL THEN
    v_where := v_where || ' AND NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = ''discover'' AND r.ip_hash = $11 AND r.site_id = m.tenant_id)';
  END IF;
  IF v_near THEN
    v_km := 'round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(m.lat - $5) / 2), 2)'
         || ' + cos(radians($5)) * cos(radians(m.lat)) * power(sin(radians(m.lng - $6) / 2), 2)))))::numeric, 1)::double precision';
  END IF;
  v_cols := 'm.tenant_id, d.name, d.area, d.photo, d.hours, d.checked, ' || v_km || ' AS km, m.item_id, m.kind, m.name, m.line, m.price_kobo,'
         || ' m.photo_320, m.photo_800, m.few_left, m.minutes, CASE WHEN m.next_free > $7 THEN m.next_free END AS next_free';
  v_order := CASE WHEN v_q IS NOT NULL THEN 'to_tsvector(''simple'', m.name) @@ $2 DESC, ts_rank(m.search, $2) DESC, ' ELSE '' END
          || '(m.photo_320 IS NULL AND m.photo_800 IS NULL), m.added_at DESC, m.tenant_id, m.position, m.item_id';
  IF p_sort = 'price_up' THEN
    v_order := 'm.price_kobo ASC NULLS LAST, ' || v_order;
  ELSIF p_sort = 'price_down' THEN
    v_order := 'm.price_kobo DESC NULLS LAST, ' || v_order;
  ELSIF p_sort = 'nearest' AND v_near THEN
    -- Those with a place, the nearest first through the place's index;
    -- then the rest in the default order.
    RETURN QUERY EXECUTE format(
      'SELECT x.tenant_id, x.name, x.area, x.photo, x.hours, x.checked, x.km, x.item_id, x.kind, x.mname, x.line, x.price_kobo, x.photo_320,'
      || ' x.photo_800, x.few_left, x.minutes, x.next_free FROM ('
      || '(SELECT %1$s, m.name AS mname, 0 AS part, 0::bigint AS n FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id'
      || ' WHERE %2$s AND m.place IS NOT NULL ORDER BY m.place <-> point($6, $5) LIMIT $12 + $13)'
      || ' UNION ALL '
      || '(SELECT %1$s, m.name, 1, row_number() OVER (ORDER BY %3$s) FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id'
      || ' WHERE %2$s AND m.place IS NULL ORDER BY %3$s LIMIT $12 + $13)) x'
      || ' ORDER BY x.part, x.km, x.n, x.tenant_id, x.item_id OFFSET $13 LIMIT $12',
      replace(v_cols, 'm.name,', ''), v_where, v_order)
      USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, p_reporter, v_lim, v_off;
    RETURN;
  END IF;
  RETURN QUERY EXECUTE format('SELECT %1$s FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id WHERE %2$s ORDER BY %3$s OFFSET $13 LIMIT $12',
      v_cols, v_where, v_order)
    USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, p_reporter, v_lim, v_off;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_home(p_area text, p_lat double precision, p_lng double precision, p_at timestamptz, p_reporter bytea)
RETURNS TABLE (row_key text, business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean,
               km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text,
               few_left boolean, minutes int, next_free timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH arg AS (
    SELECT taskiem_market_area(p_area) AS area, COALESCE(p_at, now()) AS at,
           p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180 AS near
  ), base AS (
    SELECT m.tenant_id, m.kind, m.item_id, m.position, m.name, m.line, m.price_kobo, m.photo_320, m.photo_800, m.few_left, m.minutes,
           CASE WHEN m.next_free > a.at THEN m.next_free END AS next_free, m.categories, m.added_at,
           d.name AS bname, d.area AS barea, d.photo AS bphoto, d.hours AS bhours, d.checked AS bchecked,
           CASE WHEN a.near AND m.lat IS NOT NULL THEN
             round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(m.lat - p_lat) / 2), 2)
               + cos(radians(p_lat)) * cos(radians(m.lat)) * power(sin(radians(m.lng - p_lng) / 2), 2)))))::numeric, 1)::double precision END AS km
      FROM arg a
      JOIN market_items m ON a.area IS NULL OR m.area_search @@ a.area
      JOIN discover_index d ON d.tenant_id = m.tenant_id AND d.hidden IS NULL
     WHERE (p_reporter IS NULL OR NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.ip_hash = p_reporter AND r.site_id = m.tenant_id))
  ), each_cat AS (
    SELECT c.key, b.*, row_number() OVER (PARTITION BY c.key, b.tenant_id ORDER BY b.km ASC NULLS LAST,
             (b.photo_320 IS NULL AND b.photo_800 IS NULL), b.added_at DESC, b.position, b.item_id) AS per_business
      FROM base b CROSS JOIN LATERAL unnest(b.categories) AS c(key)
     WHERE b.kind = 'product'
  ), cats AS (
    SELECT e.*, row_number() OVER (PARTITION BY e.key ORDER BY e.km ASC NULLS LAST, (e.photo_320 IS NULL AND e.photo_800 IS NULL),
             e.added_at DESC, e.tenant_id, e.position, e.item_id) AS n,
           count(*) OVER (PARTITION BY e.key) AS total
      FROM each_cat e WHERE e.per_business <= 3
  ), book AS (
    SELECT b.* FROM base b WHERE b.kind = 'service' AND b.next_free IS NOT NULL
     ORDER BY b.next_free, b.km ASC NULLS LAST, b.tenant_id, b.item_id LIMIT 10
  )
  SELECT * FROM (
    SELECT 'category:' || c.key, c.tenant_id, c.bname, c.barea, c.bphoto, c.bhours, c.bchecked, c.km, c.item_id, c.kind, c.name, c.line,
           c.price_kobo, c.photo_320, c.photo_800, c.few_left, c.minutes, c.next_free
      FROM cats c WHERE c.n <= 10 AND c.total >= 3
     ORDER BY c.key, c.n) r1
  UNION ALL
  SELECT * FROM (
    SELECT 'book', b.tenant_id, b.bname, b.barea, b.bphoto, b.bhours, b.bchecked, b.km, b.item_id, b.kind, b.name, b.line,
           b.price_kobo, b.photo_320, b.photo_800, b.few_left, b.minutes, b.next_free
      FROM book b) r2
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int)',
    'taskiem_market_home(text, double precision, double precision, timestamptz, bytea)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd
REVOKE SELECT (comes_to_you, travels_to) ON market_items FROM taskiem_dispatch;
ALTER TABLE market_items DROP COLUMN travels_to;
ALTER TABLE market_items DROP COLUMN comes_to_you;
