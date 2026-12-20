-- The market for a business (docs/spec/taskiem-for-everyone.md §10.1,
-- "As built: the market's server", Find a business): the products and
-- services of the businesses in the market, read by a business looking
-- for suppliers, with Explore's rules in place of Discover's reporter.
--
-- * taskiem_explore_market_items: as taskiem_market_items (01493), the
--   same filters, sorts, pages and tile columns, for the business acting
--   (taskiem_link_self()): never ourselves, only an active business that
--   is findable or actively linked with us (as Recently viewed, 00431),
--   never a suspended page or one reported and not yet looked at. The
--   market's own rule holds too: only listings that may be shown
--   (discover_index.hidden IS NULL). No reporter's digest: a business
--   has none.
-- * taskiem_explore_market_home: Find a business's first rows in an area
--   (none: anywhere): Supplies, up to 10 products of the wholesale and
--   farm categories (at most 3 from one business), the nearest first
--   with a place, else those with a photo, then the newest; and Services
--   for your business, up to 10 services, the soonest free first (those
--   with no free time after). The same rules and columns.
--
-- Nothing of a request is kept: a place is an argument only.

-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_explore_market_items(p_kind text, p_query text, p_category text, p_area text, p_lat double precision, p_lng double precision,
  p_open_now boolean, p_delivers_to text, p_min_kobo bigint, p_max_kobo bigint, p_sort text, p_at timestamptz, p_limit int, p_offset int)
RETURNS TABLE (business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision,
               item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean,
               minutes int, next_free timestamptz, comes_to_you boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_q tsquery := taskiem_market_query(p_query);
  v_area tsquery := taskiem_market_area(p_area);
  v_kind text := NULLIF(btrim(COALESCE(p_kind, '')), '');
  v_cat text := NULLIF(btrim(COALESCE(p_category, '')), '');
  v_to text := NULLIF(lower(btrim(COALESCE(p_delivers_to, ''))), '');
  v_near boolean := p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180;
  v_at timestamptz := COALESCE(p_at, now());
  v_lim int := LEAST(GREATEST(COALESCE(p_limit, 20), 1), 21);
  v_off int := LEAST(GREATEST(COALESCE(p_offset, 0), 0), 200);
  -- Explore's rules (00431's Recently viewed): never ourselves; an
  -- active business, findable or actively linked with us; never a
  -- suspended page or one reported and not yet looked at.
  v_where text := 'd.hidden IS NULL AND m.tenant_id <> $11'
    || ' AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = m.tenant_id AND t.status = ''active'')'
    || ' AND (taskiem_link_findable(m.tenant_id) OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = ''active'''
    || ' AND l.a_tenant = LEAST($11, m.tenant_id) AND l.b_tenant = GREATEST($11, m.tenant_id)))'
    || ' AND NOT EXISTS (SELECT 1 FROM storefronts s2 WHERE s2.tenant_id = m.tenant_id AND s2.status = ''suspended'')'
    || ' AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = m.tenant_id AND pr.status = ''open'')';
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
      USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, v_me, v_lim, v_off;
    RETURN;
  END IF;
  RETURN QUERY EXECUTE format('SELECT %1$s FROM market_items m JOIN discover_index d ON d.tenant_id = m.tenant_id WHERE %2$s ORDER BY %3$s OFFSET $13 LIMIT $12',
      v_cols, v_where, v_order)
    USING v_kind, v_q, v_cat, v_area, p_lat, p_lng, v_at, v_to, p_min_kobo, p_max_kobo, v_me, v_lim, v_off;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_explore_market_home(p_area text, p_lat double precision, p_lng double precision, p_at timestamptz)
RETURNS TABLE (row_key text, business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean,
               km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text,
               few_left boolean, minutes int, next_free timestamptz, comes_to_you boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH arg AS (
    SELECT taskiem_link_self() AS me, taskiem_market_area(p_area) AS area, COALESCE(p_at, now()) AS at,
           p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_lat BETWEEN -90 AND 90 AND p_lng BETWEEN -180 AND 180 AS near
  ), base AS (
    SELECT m.tenant_id, m.kind, m.item_id, m.position, m.name, m.line, m.price_kobo, m.photo_320, m.photo_800, m.few_left, m.minutes,
           CASE WHEN m.next_free > a.at THEN m.next_free END AS next_free, m.comes_to_you, m.categories, m.added_at,
           d.name AS bname, d.area AS barea, d.photo AS bphoto, d.hours AS bhours, d.checked AS bchecked,
           CASE WHEN a.near AND m.lat IS NOT NULL THEN
             round((6371 * 2 * asin(LEAST(1, sqrt(power(sin(radians(m.lat - p_lat) / 2), 2)
               + cos(radians(p_lat)) * cos(radians(m.lat)) * power(sin(radians(m.lng - p_lng) / 2), 2)))))::numeric, 1)::double precision END AS km
      FROM arg a
      JOIN market_items m ON (a.area IS NULL OR m.area_search @@ a.area) AND m.tenant_id <> a.me
      JOIN discover_index d ON d.tenant_id = m.tenant_id AND d.hidden IS NULL
      JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
     WHERE (taskiem_link_findable(m.tenant_id)
            OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                        AND l.a_tenant = LEAST(a.me, m.tenant_id) AND l.b_tenant = GREATEST(a.me, m.tenant_id)))
       AND NOT EXISTS (SELECT 1 FROM storefronts s2 WHERE s2.tenant_id = m.tenant_id AND s2.status = 'suspended')
       AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = m.tenant_id AND pr.status = 'open')
  ), supplies AS (
    SELECT b.*, row_number() OVER (PARTITION BY b.tenant_id ORDER BY b.km ASC NULLS LAST,
             (b.photo_320 IS NULL AND b.photo_800 IS NULL), b.added_at DESC, b.position, b.item_id) AS per_business
      FROM base b WHERE b.kind = 'product' AND b.categories && ARRAY['wholesale', 'farm']
  ), services AS (
    SELECT b.* FROM base b WHERE b.kind = 'service'
     ORDER BY b.next_free ASC NULLS LAST, b.km ASC NULLS LAST, (b.photo_320 IS NULL AND b.photo_800 IS NULL), b.added_at DESC, b.tenant_id, b.item_id
     LIMIT 10
  )
  SELECT * FROM (
    SELECT 'supplies', s.tenant_id, s.bname, s.barea, s.bphoto, s.bhours, s.bchecked, s.km, s.item_id, s.kind, s.name, s.line,
           s.price_kobo, s.photo_320, s.photo_800, s.few_left, s.minutes, s.next_free, s.comes_to_you
      FROM supplies s WHERE s.per_business <= 3
     ORDER BY s.km ASC NULLS LAST, (s.photo_320 IS NULL AND s.photo_800 IS NULL), s.added_at DESC, s.tenant_id, s.position, s.item_id
     LIMIT 10) r1
  UNION ALL
  SELECT * FROM (
    SELECT 'services', v.tenant_id, v.bname, v.barea, v.bphoto, v.bhours, v.bchecked, v.km, v.item_id, v.kind, v.name, v.line,
           v.price_kobo, v.photo_320, v.photo_800, v.few_left, v.minutes, v.next_free, v.comes_to_you
      FROM services v) r2
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_explore_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, int, int)',
    'taskiem_explore_market_home(text, double precision, double precision, timestamptz)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_explore_market_home(text, double precision, double precision, timestamptz);
DROP FUNCTION taskiem_explore_market_items(text, text, text, text, double precision, double precision, boolean, text, bigint, bigint, text, timestamptz, int, int);
