-- Where to look in Find a business (docs/spec/mobile-app-look.md, "Find a
-- business"): the page searched an area other than our own, or anywhere.
--
-- * taskiem_link_explore takes the area to look in (p_area, a name matched
--   as our own is: the same words, in any case) or p_anywhere (no area:
--   Near you is every findable business, by name, as Across Nigeria, and
--   Delivery puts no area first). With neither, our own area, as before.
-- * taskiem_link_explore_areas: the areas the businesses Explore may show
--   us are listed in, with how many in each, the busiest first (at most
--   50): the picker's Busy areas. Explore's rules hold: findable, never
--   ourselves, never one we are linked with, never a suspended page or one
--   reported and not yet looked at.

-- +goose Up
DROP FUNCTION taskiem_link_explore(text, text, int, int);

-- +goose StatementBegin
CREATE FUNCTION taskiem_link_explore(p_section text, p_query text, p_limit int, p_offset int, p_area text, p_anywhere boolean)
RETURNS TABLE (business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos int, state text, ver text,
               delivers boolean, vehicle text, delivery_areas text[])
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_area text;
  v_chosen boolean := btrim(COALESCE(p_area, '')) <> '';
  v_anywhere boolean := COALESCE(p_anywhere, false);
  v_lim int := LEAST(GREATEST(p_limit, 1), 20);
  v_off int := GREATEST(p_offset, 0);
  v_delivery_words boolean := lower(COALESCE(p_query, '')) ~ '(deliver|dispatch|rider|courier|logistic|okada|bike)';
BEGIN
  IF p_section = 'search' THEN
    -- What the search finds, in its own order (linked first, then our
    -- area, then name); then, for delivery words, the businesses that
    -- deliver which it did not find, by name.
    RETURN QUERY
    WITH hit AS (
      SELECT s.business, s.name, s.slug, s.area, s.tagline, s.state, s.n FROM taskiem_link_search(p_query, v_lim) WITH ORDINALITY AS s(business, name, slug, area, tagline, items, state, n)
    ), found AS (
      SELECT h.business, h.name, h.slug, h.area, h.tagline, h.state, 0 AS rank, h.n FROM hit h
      UNION ALL
      SELECT t.id, COALESCE(NULLIF(bp.name, ''), t.name),
             (SELECT s.published_slug FROM storefronts s WHERE s.tenant_id = t.id AND s.status = 'published'),
             bp.area, bp.tagline,
             COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)), 'none'), 1, 0::bigint
        FROM business_profile bp JOIN tenants t ON t.id = bp.tenant_id AND t.status = 'active'
       WHERE v_delivery_words AND bp.delivers AND t.id <> v_me AND taskiem_link_findable(t.id)
         AND NOT EXISTS (SELECT 1 FROM hit h WHERE h.business = t.id)
    )
    SELECT f.business, f.name, f.slug, f.area, f.tagline, bp.about,
           EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = f.business),
           (SELECT count(*)::int FROM taskiem_link_photo_list(f.business)),
           f.state,
           taskiem_link_explore_ver(f.business),
           COALESCE(bp.delivers, false), bp.vehicle, COALESCE(bp.delivery_areas, '{}')
      FROM found f
      LEFT JOIN business_profile bp ON bp.tenant_id = f.business
     ORDER BY f.rank, f.n, f.name
     LIMIT v_lim;
    RETURN;
  END IF;
  IF p_section NOT IN ('near', 'new', 'delivery') THEN
    RETURN;
  END IF;
  IF v_anywhere THEN
    v_area := NULL;
  ELSIF v_chosen THEN
    v_area := lower(btrim(left(p_area, 80)));
  ELSE
    SELECT lower(COALESCE(NULLIF(bp.area, ''), (SELECT snap.model->'card'->>'area'
                                                  FROM storefronts s JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
                                                 WHERE s.tenant_id = v_me AND s.status = 'published')))
      INTO v_area
      FROM (SELECT 1) one LEFT JOIN business_profile bp ON bp.tenant_id = v_me;
  END IF;
  RETURN QUERY
  WITH cand AS (
    SELECT t.id AS biz, t.created_at AS made,
           COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name) AS shown_name,
           s.published_slug AS shown_slug,
           COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area') AS shown_area,
           COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline') AS shown_tagline,
           bp.about AS shown_about,
           COALESCE(bp.delivers, false) AS shown_delivers, bp.vehicle AS shown_vehicle, COALESCE(bp.delivery_areas, '{}') AS shown_areas
      FROM tenants t
      LEFT JOIN business_profile bp ON bp.tenant_id = t.id
      LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
      LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
     WHERE t.status = 'active' AND t.id <> v_me AND taskiem_link_findable(t.id)
       AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                        AND l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id))
  )
  SELECT c.biz, c.shown_name, c.shown_slug, c.shown_area, c.shown_tagline, c.shown_about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = c.biz),
         (SELECT count(*)::int FROM taskiem_link_photo_list(c.biz)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, c.biz) AND l.b_tenant = GREATEST(v_me, c.biz)), 'none'),
         taskiem_link_explore_ver(c.biz),
         c.shown_delivers, c.shown_vehicle, c.shown_areas
    FROM cand c
   WHERE (p_section = 'new')
      OR (p_section = 'near' AND v_anywhere)
      OR (p_section = 'near' AND v_area IS NOT NULL
          AND lower(CASE WHEN v_chosen THEN btrim(c.shown_area) ELSE c.shown_area END) = v_area)
      OR (p_section = 'delivery' AND c.shown_delivers)
   ORDER BY CASE WHEN p_section = 'delivery' AND v_area IS NOT NULL
                  AND (lower(CASE WHEN v_chosen THEN btrim(c.shown_area) ELSE c.shown_area END) = v_area
                       OR EXISTS (SELECT 1 FROM unnest(c.shown_areas) a WHERE lower(CASE WHEN v_chosen THEN btrim(a) ELSE a END) = v_area)) THEN 0 ELSE 1 END,
            CASE WHEN p_section IN ('near', 'delivery') THEN c.shown_name END, c.made DESC, c.biz
   LIMIT v_lim OFFSET v_off;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_explore(text, text, int, int, text, boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_explore(text, text, int, int, text, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_explore(text, text, int, int, text, boolean) TO taskiem_app;

-- The areas to look in: each as most of its businesses write it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_explore_areas(p_limit int) RETURNS TABLE (area text, n int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH shown AS (
    SELECT btrim(COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area')) AS a
      FROM tenants t
      LEFT JOIN business_profile bp ON bp.tenant_id = t.id
      LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
      LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
     WHERE t.status = 'active' AND taskiem_link_explore_open(taskiem_link_self(), t.id)
  )
  -- A tie between spellings goes to the capitalised one ("Ikorodu" over
  -- "ikorodu"), whatever the database's collation.
  SELECT mode() WITHIN GROUP (ORDER BY x.a COLLATE "C"), count(*)::int
    FROM shown x
   WHERE COALESCE(x.a, '') <> ''
   GROUP BY lower(x.a)
   ORDER BY count(*) DESC, lower(x.a)
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 50)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_explore_areas(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_explore_areas(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_explore_areas(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_link_explore_areas(int);
DROP FUNCTION taskiem_link_explore(text, text, int, int, text, boolean);
-- The function as 00414 made it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_explore(p_section text, p_query text, p_limit int, p_offset int)
RETURNS TABLE (business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos int, state text, ver text,
               delivers boolean, vehicle text, delivery_areas text[])
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_area text;
  v_lim int := LEAST(GREATEST(p_limit, 1), 20);
  v_off int := GREATEST(p_offset, 0);
  v_delivery_words boolean := lower(COALESCE(p_query, '')) ~ '(deliver|dispatch|rider|courier|logistic|okada|bike)';
BEGIN
  IF p_section = 'search' THEN
    -- What the search finds, in its own order (linked first, then our
    -- area, then name); then, for delivery words, the businesses that
    -- deliver which it did not find, by name.
    RETURN QUERY
    WITH hit AS (
      SELECT s.business, s.name, s.slug, s.area, s.tagline, s.state, s.n FROM taskiem_link_search(p_query, v_lim) WITH ORDINALITY AS s(business, name, slug, area, tagline, items, state, n)
    ), found AS (
      SELECT h.business, h.name, h.slug, h.area, h.tagline, h.state, 0 AS rank, h.n FROM hit h
      UNION ALL
      SELECT t.id, COALESCE(NULLIF(bp.name, ''), t.name),
             (SELECT s.published_slug FROM storefronts s WHERE s.tenant_id = t.id AND s.status = 'published'),
             bp.area, bp.tagline,
             COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)), 'none'), 1, 0::bigint
        FROM business_profile bp JOIN tenants t ON t.id = bp.tenant_id AND t.status = 'active'
       WHERE v_delivery_words AND bp.delivers AND t.id <> v_me AND taskiem_link_findable(t.id)
         AND NOT EXISTS (SELECT 1 FROM hit h WHERE h.business = t.id)
    )
    SELECT f.business, f.name, f.slug, f.area, f.tagline, bp.about,
           EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = f.business),
           (SELECT count(*)::int FROM taskiem_link_photo_list(f.business)),
           f.state,
           taskiem_link_explore_ver(f.business),
           COALESCE(bp.delivers, false), bp.vehicle, COALESCE(bp.delivery_areas, '{}')
      FROM found f
      LEFT JOIN business_profile bp ON bp.tenant_id = f.business
     ORDER BY f.rank, f.n, f.name
     LIMIT v_lim;
    RETURN;
  END IF;
  IF p_section NOT IN ('near', 'new', 'delivery') THEN
    RETURN;
  END IF;
  SELECT lower(COALESCE(NULLIF(bp.area, ''), (SELECT snap.model->'card'->>'area'
                                                FROM storefronts s JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
                                               WHERE s.tenant_id = v_me AND s.status = 'published')))
    INTO v_area
    FROM (SELECT 1) one LEFT JOIN business_profile bp ON bp.tenant_id = v_me;
  RETURN QUERY
  WITH cand AS (
    SELECT t.id AS biz, t.created_at AS made,
           COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name) AS shown_name,
           s.published_slug AS shown_slug,
           COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area') AS shown_area,
           COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline') AS shown_tagline,
           bp.about AS shown_about,
           COALESCE(bp.delivers, false) AS shown_delivers, bp.vehicle AS shown_vehicle, COALESCE(bp.delivery_areas, '{}') AS shown_areas
      FROM tenants t
      LEFT JOIN business_profile bp ON bp.tenant_id = t.id
      LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
      LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
     WHERE t.status = 'active' AND t.id <> v_me AND taskiem_link_findable(t.id)
       AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                        AND l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id))
  )
  SELECT c.biz, c.shown_name, c.shown_slug, c.shown_area, c.shown_tagline, c.shown_about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = c.biz),
         (SELECT count(*)::int FROM taskiem_link_photo_list(c.biz)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, c.biz) AND l.b_tenant = GREATEST(v_me, c.biz)), 'none'),
         taskiem_link_explore_ver(c.biz),
         c.shown_delivers, c.shown_vehicle, c.shown_areas
    FROM cand c
   WHERE (p_section = 'new')
      OR (p_section = 'near' AND v_area IS NOT NULL AND lower(c.shown_area) = v_area)
      OR (p_section = 'delivery' AND c.shown_delivers)
   ORDER BY CASE WHEN p_section = 'delivery' AND v_area IS NOT NULL
                  AND (lower(c.shown_area) = v_area OR EXISTS (SELECT 1 FROM unnest(c.shown_areas) a WHERE lower(a) = v_area)) THEN 0 ELSE 1 END,
            CASE WHEN p_section IN ('near', 'delivery') THEN c.shown_name END, c.made DESC, c.biz
   LIMIT v_lim OFFSET v_off;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_explore(text, text, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_explore(text, text, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_explore(text, text, int, int) TO taskiem_app;
