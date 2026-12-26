-- The market (docs/spec/taskiem-for-everyone.md §10.1): the products and
-- services of every business shown in Discover, read across businesses,
-- so the app draws rows and grids of a products-first market.
--
-- * discover_index.checked: the business proved who it is beyond a phone
--   (tenant_verifications at the level business or agent_onboarded),
--   kept with the listing so the search, a profile and the market show
--   the shield. A verified phone, which Explore's Trusted also counts, is
--   left out: every published page has one (publishing asks for it), so
--   the shield would be on every shop.
-- * market_items: one row per available product or service of a business
--   shown in Discover, written with its listing (engine/discover
--   RefreshTx) in the business's own transaction and taken out with it
--   (ON DELETE CASCADE from discover_index). Products only while the
--   listing offers Their shop (has_shop), services only while it offers
--   Book (has_book); at most 500 of each. A row holds what a tile shows:
--   the name, the first line of the description, the price, the photo's
--   URLs at 320 and 800, few left (5 or fewer), a service's minutes and
--   its next free start (worked out at the refresh; NULL when none or
--   bookings are closed), the product's own category, and the business's
--   categories, area, place (as the listing rounds it) and the delivery
--   areas of its shop (lower case). rating_avg and rating_count wait for
--   ratings. added_at is when the item first came into the market (kept
--   across refreshes): the newest first.
-- * New sources of a listing mark the sweep: a business's verification,
--   its services' copy and its page's actions (delivery areas, Book on or
--   off). The sweep also writes again, a few at a time, the businesses
--   whose market went stale: a next free time that has passed, or a
--   refresh more than a day old (how few are left, free times taken).
-- * taskiem_hours_open: whether opening hours (a listing's) have it open
--   at a time, as engine/storefront Hours.OpenNow does.
-- * The definers: the market's items (taskiem_market_items), its first
--   screen (taskiem_market_home), businesses open now
--   (taskiem_market_open_near) and the sweep's list
--   (taskiem_market_stale). The public ones show only listings that may be
--   shown (discover_index.hidden IS NULL: not off, removed, suspended or
--   hidden for reports) and never a business the person asking reported
--   (their reports' keyed digest, p_reporter). The search and a profile
--   in Discover answer checked too.
--
-- Nothing of a request is kept: a person's place is an argument only.

-- +goose Up
ALTER TABLE discover_index ADD COLUMN checked boolean NOT NULL DEFAULT false;
GRANT INSERT (checked), UPDATE (checked) ON discover_index TO taskiem_app;
GRANT SELECT (checked) ON discover_index TO taskiem_dispatch;
UPDATE discover_index d SET checked = EXISTS (SELECT 1 FROM tenant_verifications v
  WHERE v.tenant_id = d.tenant_id AND v.level IN ('business', 'agent_onboarded'));

CREATE TABLE market_items (
  tenant_id      uuid NOT NULL REFERENCES discover_index(tenant_id) ON DELETE CASCADE,
  kind           text NOT NULL CHECK (kind IN ('product', 'service')),
  item_id        text NOT NULL CHECK (char_length(item_id) BETWEEN 1 AND 200),
  position       int NOT NULL,
  name           text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
  line           text NOT NULL DEFAULT '' CHECK (char_length(line) <= 120),
  price_kobo     bigint,
  photo_320      text,
  photo_800      text,
  few_left       boolean NOT NULL DEFAULT false,
  minutes        int,
  next_free      timestamptz,
  item_category  text NOT NULL DEFAULT '' CHECK (char_length(item_category) <= 200),
  categories     text[] NOT NULL DEFAULT '{}',
  area           text NOT NULL DEFAULT '',
  lat            double precision,
  lng            double precision,
  delivers_to    text[] NOT NULL DEFAULT '{}',
  words          text NOT NULL CHECK (char_length(words) <= 4000),
  search         tsvector GENERATED ALWAYS AS (to_tsvector('simple', words)) STORED,
  area_search    tsvector GENERATED ALWAYS AS (to_tsvector('simple', area)) STORED,
  place          point GENERATED ALWAYS AS (CASE WHEN lat IS NOT NULL AND lng IS NOT NULL THEN point(lng, lat) END) STORED,
  rating_avg     numeric(2, 1),
  rating_count   int,
  added_at       timestamptz NOT NULL DEFAULT now(),
  refreshed_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, kind, item_id),
  CHECK ((lat IS NULL) = (lng IS NULL))
);
CREATE INDEX market_items_search ON market_items USING gin (search);
CREATE INDEX market_items_area ON market_items USING gin (area_search);
CREATE INDEX market_items_categories ON market_items USING gin (categories);
CREATE INDEX market_items_place ON market_items USING gist (place) WHERE place IS NOT NULL;
CREATE INDEX market_items_newest ON market_items (kind, added_at DESC);
CREATE INDEX market_items_price ON market_items (kind, price_kobo);
CREATE INDEX market_items_next_free ON market_items (next_free) WHERE kind = 'service';
CREATE INDEX market_items_refreshed ON market_items (refreshed_at);
ALTER TABLE market_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE market_items FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON market_items TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON market_items TO taskiem_app;
CREATE POLICY dispatch ON market_items FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, kind, item_id, position, name, line, price_kobo, photo_320, photo_800, few_left, minutes, next_free, item_category,
              categories, area, lat, lng, delivers_to, search, area_search, place, rating_avg, rating_count, added_at, refreshed_at)
  ON market_items TO taskiem_dispatch;

-- The new sources of a listing.
CREATE TRIGGER discover_touch AFTER INSERT OR UPDATE OR DELETE ON tenant_verifications
  FOR EACH ROW EXECUTE FUNCTION taskiem_discover_touch();
CREATE TRIGGER discover_touch AFTER INSERT OR UPDATE OR DELETE ON storefront_actions
  FOR EACH ROW EXECUTE FUNCTION taskiem_discover_touch();
GRANT SELECT (tenant_id) ON storefront_services TO taskiem_dispatch;
CREATE TRIGGER discover_touch_insert AFTER INSERT ON storefront_services
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();
CREATE TRIGGER discover_touch_update AFTER UPDATE ON storefront_services
  REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();
CREATE TRIGGER discover_touch_delete AFTER DELETE ON storefront_services
  REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION taskiem_discover_touch_rows();
-- Every listing is written again within minutes, with its market.
INSERT INTO discover_dirty (tenant_id) SELECT tenant_id FROM discover_index ON CONFLICT (tenant_id) DO NOTHING;

-- Whether hours have the business open at p_at (in Lagos), as
-- engine/storefront Hours.OpenNow: an opening of the day holds the time
-- ("23:59" closing holds the day's last minute), or yesterday's ran past
-- midnight. Hours that name no opening are never open.
-- +goose StatementBegin
CREATE FUNCTION taskiem_hours_open(p_hours jsonb, p_at timestamptz) RETURNS boolean
LANGUAGE plpgsql STABLE SET search_path = public, pg_temp AS $$
DECLARE
  v_t timestamp := p_at AT TIME ZONE 'Africa/Lagos';
  v_day int := extract(isodow FROM v_t)::int - 1;
  v_min int := extract(hour FROM v_t)::int * 60 + extract(minute FROM v_t)::int;
  v_sp jsonb;
  v_o int;
  v_c int;
BEGIN
  IF p_hours IS NULL OR jsonb_typeof(p_hours->'days') IS DISTINCT FROM 'array' THEN
    RETURN false;
  END IF;
  IF jsonb_typeof(p_hours->'days'->v_day) = 'array' THEN
    FOR v_sp IN SELECT x FROM jsonb_array_elements(p_hours->'days'->v_day) x LOOP
      v_o := CASE WHEN char_length(v_sp->>'open') = 5 THEN substr(v_sp->>'open', 1, 2)::int * 60 + substr(v_sp->>'open', 4, 2)::int ELSE 0 END;
      v_c := CASE WHEN char_length(v_sp->>'close') = 5 THEN substr(v_sp->>'close', 1, 2)::int * 60 + substr(v_sp->>'close', 4, 2)::int ELSE 0 END;
      IF v_c = 23 * 60 + 59 AND v_o < v_c THEN
        v_c := 24 * 60;
      END IF;
      IF (v_c > v_o AND v_min >= v_o AND v_min < v_c) OR (v_c <= v_o AND v_min >= v_o) THEN
        RETURN true;
      END IF;
    END LOOP;
  END IF;
  IF jsonb_typeof(p_hours->'days'->((v_day + 6) % 7)) = 'array' THEN
    FOR v_sp IN SELECT x FROM jsonb_array_elements(p_hours->'days'->((v_day + 6) % 7)) x LOOP
      v_o := CASE WHEN char_length(v_sp->>'open') = 5 THEN substr(v_sp->>'open', 1, 2)::int * 60 + substr(v_sp->>'open', 4, 2)::int ELSE 0 END;
      v_c := CASE WHEN char_length(v_sp->>'close') = 5 THEN substr(v_sp->>'close', 1, 2)::int * 60 + substr(v_sp->>'close', 4, 2)::int ELSE 0 END;
      IF v_c < v_o AND v_min < v_c THEN
        RETURN true;
      END IF;
    END LOOP;
  END IF;
  RETURN false;
EXCEPTION WHEN invalid_text_representation THEN
  RETURN false;
END
$$;
-- +goose StatementEnd

-- A search's words as a prefix query, as Discover's search reads them
-- (00800): each word of two letters or more but the little ones, its
-- singular too ("cakes" finds "cake"); at most 8. NULL for no words; an
-- empty query when words were typed and none is kept, which finds
-- nothing. A number that could be a phone is never searched.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_query(p_query text) RETURNS tsquery
LANGUAGE plpgsql STABLE SET search_path = public, pg_temp AS $$
DECLARE
  v_given boolean;
  v_terms text[];
BEGIN
  IF COALESCE(p_query, '') ~ '(\d[\s().-]*){7,}' THEN
    RETURN ''::tsquery;
  END IF;
  SELECT bool_or(w <> ''), array_agg(DISTINCT x.term) FILTER (WHERE x.term IS NOT NULL) INTO v_given, v_terms FROM (
    SELECT w, CASE WHEN length(w) >= 2 AND w NOT IN ('in', 'at', 'the', 'for', 'of', 'and', 'near', 'me', 'who', 'sells', 'sell', 'find', 'a', 'an', 'to', 'my')
      THEN '(' || quote_literal(w) || ':*'
           || CASE WHEN length(w) > 4 AND w ~ '(s|x|z|ch|sh)es$' THEN ' | ' || quote_literal(left(w, -2)) || ':*'
                   WHEN length(w) > 3 AND w ~ '[^s]s$' THEN ' | ' || quote_literal(left(w, -1)) || ':*'
                   ELSE '' END || ')'
      END AS term
      FROM regexp_split_to_table(lower(left(COALESCE(p_query, ''), 100)), '[^[:alnum:]]+') w
  ) x;
  IF v_terms IS NULL THEN
    RETURN CASE WHEN COALESCE(v_given, false) THEN ''::tsquery END;
  END IF;
  RETURN to_tsquery('simple', array_to_string(ARRAY(SELECT t FROM unnest(v_terms) t ORDER BY t LIMIT 8), ' & '));
END
$$;
-- +goose StatementEnd

-- An area's words as a prefix query, as Discover's area filter (00466):
-- NULL for none.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_area(p_area text) RETURNS tsquery
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT CASE WHEN btrim(COALESCE(p_area, '')) = '' THEN NULL
    ELSE COALESCE((SELECT to_tsquery('simple', string_agg(quote_literal(w) || ':*', ' & '))
                     FROM regexp_split_to_table(lower(left(p_area, 80)), '[^[:alnum:]]+') w WHERE w <> ''), ''::tsquery) END
$$;
-- +goose StatementEnd

-- The market's items (§10.1): products and services of listings that may
-- be shown, never of a business the person asking reported (p_reporter,
-- their reports' keyed digest), by kind, words (the item's name,
-- description and category, and the business's name), one of the
-- business's categories, area, open now (p_at), a delivery area of the
-- shop, and price. Sorted nearest first (with the person's place, given
-- for this request and kept nowhere: those with no place after), by
-- price up or down, or else the best matches for words, then those with
-- a photo, then the newest. Pages of p_limit (at most 21) to offset 200.
-- Tile columns only.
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

-- The market's first screen (§10.1) in an area (none: anywhere): a row
-- for each of the businesses' categories, up to 10 products each (at most
-- 3 from one business; a category with fewer than 3 is left out), the
-- nearest first with the person's place, else those with a photo, then
-- the newest; and the Book row, up to 10 services with a free time, the
-- soonest first. Listings that may be shown only, never a business the
-- person asking reported. Tile columns only.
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

-- Businesses open now (p_at) in an area (none: anywhere), the nearest
-- first with the person's place, else by name: listings that may be
-- shown, never one the person asking reported. Listing columns only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_open_near(p_area text, p_lat double precision, p_lng double precision, p_at timestamptz, p_reporter bytea, p_limit int)
RETURNS TABLE (business uuid, name text, category text, area text, photo jsonb, hours jsonb, can_chat boolean, checked boolean, km double precision)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.name, d.category, d.area, d.photo, d.hours, d.can_chat, d.checked, k.km
    FROM discover_index d
    CROSS JOIN LATERAL (SELECT CASE WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180
        AND d.lat IS NOT NULL THEN
        round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(d.lat - p_lat) / 2), 2)
          + cos(radians(p_lat)) * cos(radians(d.lat)) * power(sin(radians(d.lng - p_lng) / 2), 2)))))::numeric, 1)::double precision END AS km) k
   WHERE d.hidden IS NULL
     AND (taskiem_market_area(p_area) IS NULL OR d.area_search @@ taskiem_market_area(p_area))
     AND taskiem_hours_open(d.hours, COALESCE(p_at, now()))
     AND (p_reporter IS NULL OR NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.ip_hash = p_reporter AND r.site_id = d.tenant_id))
   ORDER BY k.km ASC NULLS LAST, lower(d.name), d.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 10), 1), 20)
$$;
-- +goose StatementEnd

-- The sweep marks, a few at a time, the businesses whose market went
-- stale: a service's next free time has passed, or the market was written
-- more than a day ago. Answers how many it marked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_market_stale(p_limit int) RETURNS int
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_n int;
BEGIN
  INSERT INTO discover_dirty (tenant_id)
    SELECT s.tenant_id FROM (
      SELECT DISTINCT m.tenant_id FROM market_items m
       WHERE (m.kind = 'service' AND m.next_free <= now()) OR m.refreshed_at < now() - interval '1 day'
       LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500)) s
     WHERE NOT EXISTS (SELECT 1 FROM discover_dirty x WHERE x.tenant_id = s.tenant_id)
    ON CONFLICT (tenant_id) DO NOTHING;
  GET DIAGNOSTICS v_n = ROW_COUNT;
  RETURN v_n;
END
$$;
-- +goose StatementEnd

-- Discover's search and a profile answer whether the business is checked.
DROP FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int);
-- The search (§10), as 00800's, with whether each business is checked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_search(p_query text, p_area text, p_categories text[], p_lat double precision, p_lng double precision,
  p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, category text, area text, photo jsonb, hours jsonb, can_chat boolean, checked boolean, km double precision)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_given boolean;
  v_terms text[];
  v_q tsquery;
  v_area tsquery;
  v_cat text[] := (SELECT array_agg(DISTINCT btrim(c)) FROM unnest(COALESCE(p_categories, '{}'::text[])) c WHERE btrim(c) <> '');
  v_near boolean := p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180;
  v_lim int := LEAST(GREATEST(COALESCE(p_limit, 20), 1), 21);
  v_off int := LEAST(GREATEST(COALESCE(p_offset, 0), 0), 200);
  v_where text := 'd.hidden IS NULL';
  v_order text;
  v_km text := 'NULL::double precision';
  v_cols text;
BEGIN
  IF COALESCE(p_query, '') ~ '(\d[\s().-]*){7,}' THEN
    RETURN;
  END IF;
  SELECT bool_or(w <> ''), array_agg(DISTINCT x.term) FILTER (WHERE x.term IS NOT NULL) INTO v_given, v_terms FROM (
    SELECT w, CASE WHEN length(w) >= 2 AND w NOT IN ('in', 'at', 'the', 'for', 'of', 'and', 'near', 'me', 'who', 'sells', 'sell', 'find', 'a', 'an', 'to', 'my')
      THEN '(' || quote_literal(w) || ':*'
           || CASE WHEN length(w) > 4 AND w ~ '(s|x|z|ch|sh)es$' THEN ' | ' || quote_literal(left(w, -2)) || ':*'
                   WHEN length(w) > 3 AND w ~ '[^s]s$' THEN ' | ' || quote_literal(left(w, -1)) || ':*'
                   ELSE '' END || ')'
      END AS term
      FROM regexp_split_to_table(lower(left(COALESCE(p_query, ''), 100)), '[^[:alnum:]]+') w
  ) x;
  IF COALESCE(v_given, false) AND v_terms IS NULL THEN
    RETURN;
  END IF;
  IF v_terms IS NOT NULL THEN
    v_q := to_tsquery('simple', array_to_string(ARRAY(SELECT t FROM unnest(v_terms) t ORDER BY t LIMIT 8), ' & '));
    v_where := v_where || ' AND d.search @@ $1';
  END IF;
  IF btrim(COALESCE(p_area, '')) <> '' THEN
    SELECT to_tsquery('simple', string_agg(quote_literal(w) || ':*', ' & ')) INTO v_area
      FROM regexp_split_to_table(lower(left(p_area, 80)), '[^[:alnum:]]+') w WHERE w <> '';
    IF v_area IS NULL THEN
      RETURN;
    END IF;
    v_where := v_where || ' AND d.area_search @@ $2';
  END IF;
  IF v_cat IS NOT NULL THEN
    v_where := v_where || ' AND d.categories && $3';
  END IF;
  v_order := CASE WHEN v_q IS NOT NULL THEN 'to_tsvector(''simple'', d.name) @@ $1 DESC, ts_rank(d.search, $1) DESC, ' ELSE '' END
          || 'lower(d.name), d.tenant_id';
  IF v_near THEN
    v_km := 'round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(d.lat - $4) / 2), 2)'
         || ' + cos(radians($4)) * cos(radians(d.lat)) * power(sin(radians(d.lng - $5) / 2), 2)))))::numeric, 1)::double precision';
  END IF;
  v_cols := 'd.tenant_id, d.name, d.category, d.area, d.photo, d.hours, d.can_chat, d.checked';
  IF v_near THEN
    RETURN QUERY EXECUTE format(
      'SELECT x.tenant_id, x.name, x.category, x.area, x.photo, x.hours, x.can_chat, x.checked, x.km FROM ('
      || '(SELECT %1$s, %2$s AS km, 0 AS part, 0 AS n FROM discover_index d WHERE %3$s AND d.place IS NOT NULL'
      || ' ORDER BY d.place <-> point($5, $4) LIMIT $6 + $7)'
      || ' UNION ALL '
      || '(SELECT %1$s, NULL::double precision, 1, row_number() OVER (ORDER BY %4$s) FROM discover_index d WHERE %3$s AND d.place IS NULL'
      || ' ORDER BY %4$s LIMIT $6 + $7)) x'
      || ' ORDER BY x.part, x.km, x.n, x.tenant_id OFFSET $7 LIMIT $6', v_cols, v_km, v_where, v_order)
      USING v_q, v_area, v_cat, p_lat, p_lng, v_lim, v_off;
  ELSE
    RETURN QUERY EXECUTE format('SELECT %1$s, %2$s FROM discover_index d WHERE %3$s ORDER BY %4$s OFFSET $7 LIMIT $6', v_cols, v_km, v_where, v_order)
      USING v_q, v_area, v_cat, p_lat, p_lng, v_lim, v_off;
  END IF;
END
$$;
-- +goose StatementEnd

DROP FUNCTION taskiem_discover_profile(uuid);
-- One business's listing (00461), with whether it is checked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_profile(p_business uuid)
RETURNS TABLE (business uuid, name text, tagline text, category text, area text, address text, map_link text, photo jsonb, photos jsonb,
               hours jsonb, shop text, can_chat boolean, has_shop boolean, has_book boolean, checked boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.name, d.tagline, d.category, d.area, d.address, d.map_link, d.photo, d.photos, d.hours, d.shop, d.can_chat, d.has_shop, d.has_book,
         d.checked
    FROM discover_index d WHERE d.tenant_id = p_business AND taskiem_discover_open(p_business)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int)',
    'taskiem_market_home(text, double precision, double precision, timestamptz, bytea)',
    'taskiem_market_open_near(text, double precision, double precision, timestamptz, bytea, int)',
    'taskiem_market_stale(int)',
    'taskiem_discover_search(text, text, text[], double precision, double precision, int, int)',
    'taskiem_discover_profile(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_discover_profile(uuid);
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_profile(p_business uuid)
RETURNS TABLE (business uuid, name text, tagline text, category text, area text, address text, map_link text, photo jsonb, photos jsonb,
               hours jsonb, shop text, can_chat boolean, has_shop boolean, has_book boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.name, d.tagline, d.category, d.area, d.address, d.map_link, d.photo, d.photos, d.hours, d.shop, d.can_chat, d.has_shop, d.has_book
    FROM discover_index d WHERE d.tenant_id = p_business AND taskiem_discover_open(p_business)
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int);
-- The search as 00800 left it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_search(p_query text, p_area text, p_categories text[], p_lat double precision, p_lng double precision,
  p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, category text, area text, photo jsonb, hours jsonb, can_chat boolean, km double precision)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_given boolean;
  v_terms text[];
  v_q tsquery;
  v_area tsquery;
  v_cat text[] := (SELECT array_agg(DISTINCT btrim(c)) FROM unnest(COALESCE(p_categories, '{}'::text[])) c WHERE btrim(c) <> '');
  v_near boolean := p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180;
  v_lim int := LEAST(GREATEST(COALESCE(p_limit, 20), 1), 21);
  v_off int := LEAST(GREATEST(COALESCE(p_offset, 0), 0), 200);
  v_where text := 'd.hidden IS NULL';
  v_order text;
  v_km text := 'NULL::double precision';
  v_cols text;
BEGIN
  IF COALESCE(p_query, '') ~ '(\d[\s().-]*){7,}' THEN
    RETURN;
  END IF;
  SELECT bool_or(w <> ''), array_agg(DISTINCT x.term) FILTER (WHERE x.term IS NOT NULL) INTO v_given, v_terms FROM (
    SELECT w, CASE WHEN length(w) >= 2 AND w NOT IN ('in', 'at', 'the', 'for', 'of', 'and', 'near', 'me', 'who', 'sells', 'sell', 'find', 'a', 'an', 'to', 'my')
      THEN '(' || quote_literal(w) || ':*'
           || CASE WHEN length(w) > 4 AND w ~ '(s|x|z|ch|sh)es$' THEN ' | ' || quote_literal(left(w, -2)) || ':*'
                   WHEN length(w) > 3 AND w ~ '[^s]s$' THEN ' | ' || quote_literal(left(w, -1)) || ':*'
                   ELSE '' END || ')'
      END AS term
      FROM regexp_split_to_table(lower(left(COALESCE(p_query, ''), 100)), '[^[:alnum:]]+') w
  ) x;
  IF COALESCE(v_given, false) AND v_terms IS NULL THEN
    RETURN;
  END IF;
  IF v_terms IS NOT NULL THEN
    v_q := to_tsquery('simple', array_to_string(ARRAY(SELECT t FROM unnest(v_terms) t ORDER BY t LIMIT 8), ' & '));
    v_where := v_where || ' AND d.search @@ $1';
  END IF;
  IF btrim(COALESCE(p_area, '')) <> '' THEN
    SELECT to_tsquery('simple', string_agg(quote_literal(w) || ':*', ' & ')) INTO v_area
      FROM regexp_split_to_table(lower(left(p_area, 80)), '[^[:alnum:]]+') w WHERE w <> '';
    IF v_area IS NULL THEN
      RETURN;
    END IF;
    v_where := v_where || ' AND d.area_search @@ $2';
  END IF;
  IF v_cat IS NOT NULL THEN
    v_where := v_where || ' AND d.categories && $3';
  END IF;
  v_order := CASE WHEN v_q IS NOT NULL THEN 'to_tsvector(''simple'', d.name) @@ $1 DESC, ts_rank(d.search, $1) DESC, ' ELSE '' END
          || 'lower(d.name), d.tenant_id';
  IF v_near THEN
    v_km := 'round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(d.lat - $4) / 2), 2)'
         || ' + cos(radians($4)) * cos(radians(d.lat)) * power(sin(radians(d.lng - $5) / 2), 2)))))::numeric, 1)::double precision';
  END IF;
  v_cols := 'd.tenant_id, d.name, d.category, d.area, d.photo, d.hours, d.can_chat';
  IF v_near THEN
    RETURN QUERY EXECUTE format(
      'SELECT x.tenant_id, x.name, x.category, x.area, x.photo, x.hours, x.can_chat, x.km FROM ('
      || '(SELECT %1$s, %2$s AS km, 0 AS part, 0 AS n FROM discover_index d WHERE %3$s AND d.place IS NOT NULL'
      || ' ORDER BY d.place <-> point($5, $4) LIMIT $6 + $7)'
      || ' UNION ALL '
      || '(SELECT %1$s, NULL::double precision, 1, row_number() OVER (ORDER BY %4$s) FROM discover_index d WHERE %3$s AND d.place IS NULL'
      || ' ORDER BY %4$s LIMIT $6 + $7)) x'
      || ' ORDER BY x.part, x.km, x.n, x.tenant_id OFFSET $7 LIMIT $6', v_cols, v_km, v_where, v_order)
      USING v_q, v_area, v_cat, p_lat, p_lng, v_lim, v_off;
  ELSE
    RETURN QUERY EXECUTE format('SELECT %1$s, %2$s FROM discover_index d WHERE %3$s ORDER BY %4$s OFFSET $7 LIMIT $6', v_cols, v_km, v_where, v_order)
      USING v_q, v_area, v_cat, p_lat, p_lng, v_lim, v_off;
  END IF;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_discover_search(text, text, text[], double precision, double precision, int, int)', 'taskiem_discover_profile(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_market_stale(int);
DROP FUNCTION taskiem_market_open_near(text, double precision, double precision, timestamptz, bytea, int);
DROP FUNCTION taskiem_market_home(text, double precision, double precision, timestamptz, bytea);
DROP FUNCTION taskiem_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, bytea, int, int);
DROP FUNCTION taskiem_market_area(text);
DROP FUNCTION taskiem_market_query(text);
DROP FUNCTION taskiem_hours_open(jsonb, timestamptz);
DROP TRIGGER discover_touch_delete ON storefront_services;
DROP TRIGGER discover_touch_update ON storefront_services;
DROP TRIGGER discover_touch_insert ON storefront_services;
REVOKE SELECT (tenant_id) ON storefront_services FROM taskiem_dispatch;
DROP TRIGGER discover_touch ON storefront_actions;
DROP TRIGGER discover_touch ON tenant_verifications;
DROP TABLE market_items;
REVOKE SELECT (checked) ON discover_index FROM taskiem_dispatch;
REVOKE INSERT (checked), UPDATE (checked) ON discover_index FROM taskiem_app;
ALTER TABLE discover_index DROP COLUMN checked;
