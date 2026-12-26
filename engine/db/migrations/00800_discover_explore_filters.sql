-- Discover's and Explore's filters (docs/spec/taskiem-for-everyone.md §10,
-- docs/spec/mobile-app-explore-and-offline.md §2.1).
--
-- * A listing keeps all its categories (discover_index.categories): the
--   one chosen in its Discover settings, else the one or two its profile
--   picked. Before, only the first of the profile's two was kept, so a
--   business that picked "Fashion" and "Beauty" was never found under
--   Beauty.
-- * The search takes several categories at once (p_categories, any of
--   them: the app's and the web's Filters sheet), in place of one. A
--   search with none is every category, as before.
-- * Every listing in the index is marked for the sweep, so its categories
--   and its words (now with each category's everyday words: "restaurant"
--   finds Food and drinks, "salon" Beauty) are written again within
--   minutes; until then a listing's one category stands in.
-- * Explore's category section takes several categories too (any of
--   them), as 00430's otherwise.

-- +goose Up
ALTER TABLE discover_index ADD COLUMN categories text[] NOT NULL DEFAULT '{}';
UPDATE discover_index SET categories = ARRAY[category] WHERE category <> '';
CREATE INDEX discover_index_shown_categories ON discover_index USING gin (categories) WHERE hidden IS NULL;
GRANT INSERT (categories), UPDATE (categories) ON discover_index TO taskiem_app;
GRANT SELECT (categories) ON discover_index TO taskiem_dispatch;
INSERT INTO discover_dirty (tenant_id) SELECT tenant_id FROM discover_index ON CONFLICT (tenant_id) DO NOTHING;

DROP FUNCTION taskiem_discover_search(text, text, text, double precision, double precision, int, int);

-- The search (§10), as 00466's, with any of several categories.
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
ALTER FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int) TO taskiem_app;

DROP FUNCTION taskiem_link_explore_more(text, text, int, int);
-- Explore's sections (00430), with any of several categories.
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_explore_more(p_section text, p_categories text[], p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos int, state text, ver text,
               delivers boolean, vehicle text, delivery_areas text[], categories text[], links int)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_lim int := LEAST(GREATEST(p_limit, 1), 20);
  v_off int := GREATEST(p_offset, 0);
BEGIN
  IF p_section NOT IN ('trusted', 'popular', 'featured', 'category', 'across') THEN
    RETURN;
  END IF;
  IF p_section = 'featured' THEN
    v_lim := LEAST(v_lim, 6);
    v_off := 0;
  END IF;
  RETURN QUERY
  WITH cand AS (
    SELECT t.id AS biz, t.created_at AS made,
           COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name) AS shown_name,
           s.published_slug AS shown_slug,
           COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area') AS shown_area,
           COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline') AS shown_tagline,
           bp.about AS shown_about,
           COALESCE(bp.delivers, false) AS shown_delivers, bp.vehicle AS shown_vehicle, COALESCE(bp.delivery_areas, '{}') AS shown_areas,
           COALESCE(bp.categories, '{}') AS shown_cats,
           COALESCE(es.trusted, false) AS is_trusted, COALESCE(es.links, 0) AS link_count
      FROM tenants t
      LEFT JOIN explore_scores es ON es.business = t.id
      LEFT JOIN business_profile bp ON bp.tenant_id = t.id
      LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
      LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
     WHERE t.status = 'active' AND taskiem_link_explore_open(v_me, t.id)
       AND (p_section <> 'category' OR COALESCE(bp.categories, '{}') && COALESCE(p_categories, '{}'))
  ), scored AS (
    SELECT c.*,
           c.link_count AS n_links,
           EXISTS (SELECT 1 FROM business_profile b3 JOIN storefront_media m3 ON m3.id = b3.logo_media AND m3.tenant_id = b3.tenant_id AND m3.moderation <> 'rejected'
                    WHERE b3.tenant_id = c.biz) AS logo_ok,
           -- Featured: picked (0, oldest pick first) or filled in (1).
           (SELECT min(f.created_at) FROM explore_featured f
             WHERE f.business = c.biz AND f.ended_at IS NULL AND f.starts_at <= now() AND f.until > now()) AS picked
      FROM cand c
  ), kept AS (
    SELECT sc.* FROM scored sc
     WHERE (p_section IN ('category', 'across'))
        OR (p_section = 'popular' AND sc.n_links >= 3)
        OR (p_section = 'trusted' AND sc.is_trusted)
        OR (p_section = 'featured' AND (sc.picked IS NOT NULL OR sc.is_trusted))
  )
  SELECT k.biz, k.shown_name, k.shown_slug, k.shown_area, k.shown_tagline, k.shown_about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = k.biz),
         (SELECT count(*)::int FROM taskiem_link_photo_list(k.biz)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, k.biz) AND l.b_tenant = GREATEST(v_me, k.biz)), 'none'),
         taskiem_link_explore_ver(k.biz),
         k.shown_delivers, k.shown_vehicle, k.shown_areas, k.shown_cats,
         taskiem_link_explore_bucket(k.n_links)
    FROM kept k
   ORDER BY CASE WHEN p_section = 'featured' THEN (k.picked IS NULL)::int END,
            CASE WHEN p_section = 'featured' THEN k.picked END,
            CASE WHEN p_section = 'featured' THEN md5(k.biz::text || current_date::text) END,
            CASE WHEN p_section = 'popular' THEN taskiem_link_explore_bucket(k.n_links) END DESC,
            CASE WHEN p_section = 'trusted' THEN md5(k.biz::text || current_date::text) END,
            -- Across Nigeria: the fullest cards first (a logo, then photos).
            CASE WHEN p_section = 'across' THEN k.logo_ok::int END DESC,
            CASE WHEN p_section = 'across' THEN (SELECT count(*) FROM taskiem_link_photo_list(k.biz)) END DESC,
            k.shown_name, k.made DESC, k.biz
   LIMIT v_lim OFFSET v_off;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_explore_more(text, text[], int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_explore_more(text, text[], int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_explore_more(text, text[], int, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_link_explore_more(text, text[], int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_explore_more(p_section text, p_category text, p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos int, state text, ver text,
               delivers boolean, vehicle text, delivery_areas text[], categories text[], links int)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_lim int := LEAST(GREATEST(p_limit, 1), 20);
  v_off int := GREATEST(p_offset, 0);
BEGIN
  IF p_section NOT IN ('trusted', 'popular', 'featured', 'category', 'across') THEN
    RETURN;
  END IF;
  IF p_section = 'featured' THEN
    v_lim := LEAST(v_lim, 6);
    v_off := 0;
  END IF;
  RETURN QUERY
  WITH cand AS (
    SELECT t.id AS biz, t.created_at AS made,
           COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name) AS shown_name,
           s.published_slug AS shown_slug,
           COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area') AS shown_area,
           COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline') AS shown_tagline,
           bp.about AS shown_about,
           COALESCE(bp.delivers, false) AS shown_delivers, bp.vehicle AS shown_vehicle, COALESCE(bp.delivery_areas, '{}') AS shown_areas,
           COALESCE(bp.categories, '{}') AS shown_cats,
           COALESCE(es.trusted, false) AS is_trusted, COALESCE(es.links, 0) AS link_count
      FROM tenants t
      LEFT JOIN explore_scores es ON es.business = t.id
      LEFT JOIN business_profile bp ON bp.tenant_id = t.id
      LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
      LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
     WHERE t.status = 'active' AND taskiem_link_explore_open(v_me, t.id)
       AND (p_section <> 'category' OR COALESCE(bp.categories, '{}') @> ARRAY[p_category])
  ), scored AS (
    SELECT c.*,
           c.link_count AS n_links,
           EXISTS (SELECT 1 FROM business_profile b3 JOIN storefront_media m3 ON m3.id = b3.logo_media AND m3.tenant_id = b3.tenant_id AND m3.moderation <> 'rejected'
                    WHERE b3.tenant_id = c.biz) AS logo_ok,
           -- Featured: picked (0, oldest pick first) or filled in (1).
           (SELECT min(f.created_at) FROM explore_featured f
             WHERE f.business = c.biz AND f.ended_at IS NULL AND f.starts_at <= now() AND f.until > now()) AS picked
      FROM cand c
  ), kept AS (
    SELECT sc.* FROM scored sc
     WHERE (p_section IN ('category', 'across'))
        OR (p_section = 'popular' AND sc.n_links >= 3)
        OR (p_section = 'trusted' AND sc.is_trusted)
        OR (p_section = 'featured' AND (sc.picked IS NOT NULL OR sc.is_trusted))
  )
  SELECT k.biz, k.shown_name, k.shown_slug, k.shown_area, k.shown_tagline, k.shown_about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = k.biz),
         (SELECT count(*)::int FROM taskiem_link_photo_list(k.biz)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, k.biz) AND l.b_tenant = GREATEST(v_me, k.biz)), 'none'),
         taskiem_link_explore_ver(k.biz),
         k.shown_delivers, k.shown_vehicle, k.shown_areas, k.shown_cats,
         taskiem_link_explore_bucket(k.n_links)
    FROM kept k
   ORDER BY CASE WHEN p_section = 'featured' THEN (k.picked IS NULL)::int END,
            CASE WHEN p_section = 'featured' THEN k.picked END,
            CASE WHEN p_section = 'featured' THEN md5(k.biz::text || current_date::text) END,
            CASE WHEN p_section = 'popular' THEN taskiem_link_explore_bucket(k.n_links) END DESC,
            CASE WHEN p_section = 'trusted' THEN md5(k.biz::text || current_date::text) END,
            -- Across Nigeria: the fullest cards first (a logo, then photos).
            CASE WHEN p_section = 'across' THEN k.logo_ok::int END DESC,
            CASE WHEN p_section = 'across' THEN (SELECT count(*) FROM taskiem_link_photo_list(k.biz)) END DESC,
            k.shown_name, k.made DESC, k.biz
   LIMIT v_lim OFFSET v_off;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_explore_more(text, text, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_explore_more(text, text, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_explore_more(text, text, int, int) TO taskiem_app;
DROP FUNCTION taskiem_discover_search(text, text, text[], double precision, double precision, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_search(p_query text, p_area text, p_category text, p_lat double precision, p_lng double precision,
  p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, category text, area text, photo jsonb, hours jsonb, can_chat boolean, km double precision)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_given boolean;
  v_terms text[];
  v_q tsquery;
  v_area tsquery;
  v_cat text := NULLIF(btrim(COALESCE(p_category, '')), '');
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
    v_where := v_where || ' AND d.category = $3';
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
ALTER FUNCTION taskiem_discover_search(text, text, text, double precision, double precision, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_discover_search(text, text, text, double precision, double precision, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_discover_search(text, text, text, double precision, double precision, int, int) TO taskiem_app;
REVOKE SELECT (categories) ON discover_index FROM taskiem_dispatch;
REVOKE INSERT (categories), UPDATE (categories) ON discover_index FROM taskiem_app;
DROP INDEX discover_index_shown_categories;
ALTER TABLE discover_index DROP COLUMN categories;
