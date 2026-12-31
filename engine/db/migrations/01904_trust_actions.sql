-- +goose Up
-- Staff can stop a form and take away a Verified badge, and one report no
-- longer hides a business (docs/moderation.md; admin platform plan, step
-- 0.6).
--
-- * form_endpoints keeps who stopped a form, when, why, and what it was
--   before, so restoring it puts it back as it was.
-- * tenant_verifications_removed keeps each verification staff took away.
--   The record is moved, not marked: every reader of the badge asks
--   whether a tenant_verifications row exists, and stays right as it is.
-- * taskiem_page_reported: whether three different people have open
--   reports on a business's page or forms in the last 30 days, the rule
--   that suspends a page (taskiem_reported_pages, reportsToSuspend in
--   api/trust.go). Explore's sections, Recently viewed, Featured and the
--   market asked whether any report was open: one stranger could take a
--   business out of them. A listing's own reports are Discover's
--   (discover_index.hidden), which the market asks too.

ALTER TABLE form_endpoints
  ADD COLUMN suspended_from   text CHECK (suspended_from IN ('live', 'paused', 'closed')),
  ADD COLUMN suspended_reason text CHECK (length(suspended_reason) <= 500),
  ADD COLUMN suspended_at     timestamptz,
  ADD COLUMN suspended_by     text;

CREATE TABLE tenant_verifications_removed (
  id          uuid PRIMARY KEY,           -- the verification's own
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  level       text NOT NULL,
  method      text NOT NULL,
  actor       text NOT NULL,
  detail      jsonb NOT NULL DEFAULT '{}',
  created_at  timestamptz NOT NULL,       -- when it was given
  removed_at  timestamptz NOT NULL DEFAULT now(),
  removed_by  text NOT NULL,
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500)
);
CREATE INDEX tenant_verifications_removed_tenant ON tenant_verifications_removed (tenant_id, removed_at DESC);
ALTER TABLE tenant_verifications_removed ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_verifications_removed FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_verifications_removed TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT ON tenant_verifications_removed TO taskiem_app;
CREATE POLICY dispatch ON tenant_verifications_removed FOR INSERT TO taskiem_dispatch WITH CHECK (true);
GRANT INSERT ON tenant_verifications_removed TO taskiem_dispatch;
CREATE POLICY dispatch_delete ON tenant_verifications FOR DELETE TO taskiem_dispatch USING (true);
GRANT DELETE ON tenant_verifications TO taskiem_dispatch;

-- Takes away a business's Verified badge (the business and agent_onboarded
-- levels; a proved phone stays proved), in an operators' transaction
-- widened to it. How many verifications were removed: 0 when it had none.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_unverify(p_tenant uuid, p_reason text, p_by text) RETURNS int
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_n int;
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s operators take a verification away' USING ERRCODE = '42501';
  END IF;
  IF COALESCE(p_by, '') = '' OR COALESCE(btrim(p_reason), '') = '' THEN
    RAISE EXCEPTION 'taking a verification away needs an operator and a reason' USING ERRCODE = '22023';
  END IF;
  WITH gone AS (
    DELETE FROM tenant_verifications v WHERE v.tenant_id = p_tenant AND v.level IN ('business', 'agent_onboarded')
    RETURNING v.id, v.tenant_id, v.level, v.method, v.actor, v.detail, v.created_at)
  INSERT INTO tenant_verifications_removed (id, tenant_id, level, method, actor, detail, created_at, removed_by, reason)
    SELECT g.id, g.tenant_id, g.level, g.method, g.actor, g.detail, g.created_at, p_by, left(btrim(p_reason), 500) FROM gone g;
  GET DIAGNOSTICS v_n = ROW_COUNT;
  RETURN v_n;
END
$$;
-- +goose StatementEnd

-- Operators: the public forms of a business (p_q its id), or the one form
-- p_q names (its id, or the public id in its address), with what the
-- public sees of it and how many people have open reports on it. A form
-- only members open is the business's own and is not answered.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_forms(p_q text)
RETURNS TABLE (id uuid, tenant_id uuid, tenant_name text, public_id text, title text, environment text, status text, suspended_reason text,
  suspended_at timestamptz, reporters bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT e.id, e.tenant_id, t.name, e.public_id, COALESCE(e.form->'trigger'->'config'->>'title', ''), e.environment, e.status, e.suspended_reason,
         e.suspended_at, (SELECT count(DISTINCT p.ip_hash) FROM page_reports p WHERE p.site_id = e.id AND p.kind = 'form' AND p.status = 'open')
    FROM form_endpoints e JOIN tenants t ON t.id = e.tenant_id
   WHERE (e.public_id = p_q OR e.id::text = p_q OR e.tenant_id::text = p_q)
     AND COALESCE(e.form->'trigger'->'config'->>'access', 'public') <> 'members'
   ORDER BY e.status = 'suspended' DESC, 10 DESC, e.created_at DESC, e.id
   LIMIT 200
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_page_reported(p_business uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(DISTINCT r.ip_hash) >= 3 FROM page_reports r
   WHERE r.tenant_id = p_business AND r.kind IN ('storefront', 'form') AND r.status = 'open' AND r.created_at > now() - interval '30 days'
$$;
-- +goose StatementEnd

-- Operators: the reports, now with the form a report is about.
DROP FUNCTION taskiem_ops_page_reports(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_page_reports(p_status text)
RETURNS TABLE (id uuid, tenant_id uuid, tenant_name text, kind text, site_id uuid, slug text, reason text, message text, has_contact boolean,
  status text, created_at timestamptz, handled_by text, handled_at timestamptz, reports_on_site bigint, agent_code text,
  form_title text, form_public_id text, site_status text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.id, p.tenant_id, t.name, p.kind, p.site_id, s.slug, p.reason, p.message,
         p.contact IS NOT NULL, p.status, p.created_at, p.handled_by, p.handled_at,
         (SELECT count(DISTINCT q.ip_hash) FROM page_reports q WHERE q.site_id = p.site_id AND q.status = 'open'),
         (SELECT a.code FROM agents a WHERE a.id = t.agent_id),
         e.form->'trigger'->'config'->>'title', e.public_id, COALESCE(s.status, e.status)
    FROM page_reports p JOIN tenants t ON t.id = p.tenant_id
    LEFT JOIN storefronts s ON p.kind = 'storefront' AND s.id = p.site_id
    LEFT JOIN form_endpoints e ON p.kind = 'form' AND e.id = p.site_id
   WHERE p.status = p_status OR p_status = 'all'
   ORDER BY (p.kind = 'discover' AND p.status = 'open'
             AND EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p.site_id AND d.reporters >= 3)) DESC,
            p.created_at DESC LIMIT 200
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_unverify(uuid, text, text)', 'taskiem_ops_forms(text)', 'taskiem_page_reported(uuid)', 'taskiem_ops_page_reports(text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
  END LOOP;
  FOREACH f IN ARRAY ARRAY['taskiem_ops_unverify(uuid, text, text)', 'taskiem_ops_forms(text)', 'taskiem_ops_page_reports(text)'] LOOP
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- Each as it was but for the reports: three people's, not any one's. (The
-- quick look for an open report comes first, so a business with none
-- costs one index probe.)
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_link_explore_open(p_me uuid, p_business uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p_business <> p_me AND taskiem_link_findable(p_business)
     AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = p_business AND s.status = 'suspended')
     -- Reported by three different people: out until an operator has looked (§2.2).
     AND NOT (EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = p_business AND pr.status = 'open') AND taskiem_page_reported(p_business))
     AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND l.connected
                      AND l.a_tenant = LEAST(p_me, p_business) AND l.b_tenant = GREATEST(p_me, p_business))
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_link_explore_known(p_ids uuid[])
 RETURNS TABLE(business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos integer, state text, ver text, delivers boolean, vehicle text, delivery_areas text[], categories text[])
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
BEGIN
  RETURN QUERY
  SELECT t.id,
         COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name),
         s.published_slug,
         COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area'),
         COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline'),
         bp.about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = t.id),
         (SELECT count(*)::int FROM taskiem_link_photo_list(t.id)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)), 'none'),
         taskiem_link_explore_ver(t.id),
         COALESCE(bp.delivers, false), bp.vehicle, COALESCE(bp.delivery_areas, '{}'), COALESCE(bp.categories, '{}')
    FROM unnest(p_ids[1:10]) WITH ORDINALITY AS ask(id, n)
    JOIN tenants t ON t.id = ask.id AND t.status = 'active'
    LEFT JOIN business_profile bp ON bp.tenant_id = t.id
    LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
    LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
   WHERE t.id <> v_me
     AND (taskiem_link_findable(t.id)
          OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                      AND l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)))
     AND NOT EXISTS (SELECT 1 FROM storefronts s2 WHERE s2.tenant_id = t.id AND s2.status = 'suspended')
     AND NOT (EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = t.id AND pr.status = 'open') AND taskiem_page_reported(t.id))
   ORDER BY ask.n;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_ops_featured()
 RETURNS TABLE(id uuid, business uuid, name text, starts_at timestamp with time zone, until timestamp with time zone, note text, created_by text, created_at timestamp with time zone, ended_at timestamp with time zone, ended_by text, shown boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT f.id, f.business, COALESCE(NULLIF(bp.name, ''), t.name), f.starts_at, f.until, f.note, f.created_by, f.created_at, f.ended_at, f.ended_by,
         f.ended_at IS NULL AND f.starts_at <= now() AND f.until > now() AND taskiem_link_findable(f.business)
           AND NOT (EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = f.business AND pr.status = 'open') AND taskiem_page_reported(f.business))
           AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = f.business AND s.status = 'suspended')
    FROM explore_featured f JOIN tenants t ON t.id = f.business LEFT JOIN business_profile bp ON bp.tenant_id = f.business
   ORDER BY (f.ended_at IS NULL AND f.until > now()) DESC, f.created_at DESC
   LIMIT 200
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_explore_market_items(p_kind text, p_query text, p_category text, p_area text, p_lat double precision, p_lng double precision, p_open_now boolean, p_delivers_to text, p_min_kobo bigint, p_max_kobo bigint, p_sort text, p_at timestamp with time zone, p_limit integer, p_offset integer)
 RETURNS TABLE(business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean, minutes integer, next_free timestamp with time zone, comes_to_you boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
    || ' AND NOT (EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = m.tenant_id AND pr.status = ''open'') AND taskiem_page_reported(m.tenant_id))';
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
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_explore_market_home(p_area text, p_lat double precision, p_lng double precision, p_at timestamp with time zone)
 RETURNS TABLE(row_key text, business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean, minutes integer, next_free timestamp with time zone, comes_to_you boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
       AND NOT (EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = m.tenant_id AND pr.status = 'open') AND taskiem_page_reported(m.tenant_id))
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
$function$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_link_explore_open(p_me uuid, p_business uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p_business <> p_me AND taskiem_link_findable(p_business)
     AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = p_business AND s.status = 'suspended')
     -- Reported and not yet looked at: out until an operator has (§2.2).
     AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = p_business AND pr.status = 'open' AND pr.kind <> 'discover')
     AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND l.connected
                      AND l.a_tenant = LEAST(p_me, p_business) AND l.b_tenant = GREATEST(p_me, p_business))
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_link_explore_known(p_ids uuid[])
 RETURNS TABLE(business uuid, name text, slug text, area text, tagline text, about text, has_logo boolean, photos integer, state text, ver text, delivers boolean, vehicle text, delivery_areas text[], categories text[])
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
BEGIN
  RETURN QUERY
  SELECT t.id,
         COALESCE(NULLIF(bp.name, ''), NULLIF(snap.model->'card'->>'name', ''), t.name),
         s.published_slug,
         COALESCE(NULLIF(bp.area, ''), snap.model->'card'->>'area'),
         COALESCE(NULLIF(bp.tagline, ''), snap.model->'card'->>'tagline'),
         bp.about,
         EXISTS (SELECT 1 FROM business_profile b2 JOIN storefront_media m ON m.id = b2.logo_media AND m.tenant_id = b2.tenant_id AND m.moderation <> 'rejected' WHERE b2.tenant_id = t.id),
         (SELECT count(*)::int FROM taskiem_link_photo_list(t.id)),
         COALESCE((SELECT taskiem_link_view(l, v_me) FROM business_links l WHERE l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)), 'none'),
         taskiem_link_explore_ver(t.id),
         COALESCE(bp.delivers, false), bp.vehicle, COALESCE(bp.delivery_areas, '{}'), COALESCE(bp.categories, '{}')
    FROM unnest(p_ids[1:10]) WITH ORDINALITY AS ask(id, n)
    JOIN tenants t ON t.id = ask.id AND t.status = 'active'
    LEFT JOIN business_profile bp ON bp.tenant_id = t.id
    LEFT JOIN storefronts s ON s.tenant_id = t.id AND s.status = 'published'
    LEFT JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
   WHERE t.id <> v_me
     AND (taskiem_link_findable(t.id)
          OR EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                      AND l.a_tenant = LEAST(v_me, t.id) AND l.b_tenant = GREATEST(v_me, t.id)))
     AND NOT EXISTS (SELECT 1 FROM storefronts s2 WHERE s2.tenant_id = t.id AND s2.status = 'suspended')
     AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = t.id AND pr.status = 'open' AND pr.kind <> 'discover')
   ORDER BY ask.n;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_ops_featured()
 RETURNS TABLE(id uuid, business uuid, name text, starts_at timestamp with time zone, until timestamp with time zone, note text, created_by text, created_at timestamp with time zone, ended_at timestamp with time zone, ended_by text, shown boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT f.id, f.business, COALESCE(NULLIF(bp.name, ''), t.name), f.starts_at, f.until, f.note, f.created_by, f.created_at, f.ended_at, f.ended_by,
         f.ended_at IS NULL AND f.starts_at <= now() AND f.until > now() AND taskiem_link_findable(f.business)
           AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = f.business AND pr.status = 'open' AND pr.kind <> 'discover')
           AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = f.business AND s.status = 'suspended')
    FROM explore_featured f JOIN tenants t ON t.id = f.business LEFT JOIN business_profile bp ON bp.tenant_id = f.business
   ORDER BY (f.ended_at IS NULL AND f.until > now()) DESC, f.created_at DESC
   LIMIT 200
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_explore_market_items(p_kind text, p_query text, p_category text, p_area text, p_lat double precision, p_lng double precision, p_open_now boolean, p_delivers_to text, p_min_kobo bigint, p_max_kobo bigint, p_sort text, p_at timestamp with time zone, p_limit integer, p_offset integer)
 RETURNS TABLE(business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean, minutes integer, next_free timestamp with time zone, comes_to_you boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_explore_market_home(p_area text, p_lat double precision, p_lng double precision, p_at timestamp with time zone)
 RETURNS TABLE(row_key text, business uuid, business_name text, business_area text, business_photo jsonb, hours jsonb, checked boolean, km double precision, item_id text, kind text, name text, line text, price_kobo bigint, photo_320 text, photo_800 text, few_left boolean, minutes integer, next_free timestamp with time zone, comes_to_you boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
$function$;
-- +goose StatementEnd

DROP FUNCTION taskiem_ops_page_reports(text);
-- +goose StatementBegin
CREATE FUNCTION public.taskiem_ops_page_reports(p_status text)
 RETURNS TABLE(id uuid, tenant_id uuid, tenant_name text, kind text, site_id uuid, slug text, reason text, message text, has_contact boolean, status text, created_at timestamp with time zone, handled_by text, handled_at timestamp with time zone, reports_on_site bigint, agent_code text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p.id, p.tenant_id, t.name, p.kind, p.site_id, (SELECT s.slug FROM storefronts s WHERE s.id = p.site_id), p.reason, p.message,
         p.contact IS NOT NULL, p.status, p.created_at, p.handled_by, p.handled_at,
         (SELECT count(DISTINCT q.ip_hash) FROM page_reports q WHERE q.site_id = p.site_id AND q.status = 'open'),
         (SELECT a.code FROM agents a WHERE a.id = t.agent_id)
    FROM page_reports p JOIN tenants t ON t.id = p.tenant_id
   WHERE p.status = p_status OR p_status = 'all'
   ORDER BY (p.kind = 'discover' AND p.status = 'open'
             AND EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p.site_id AND d.reporters >= 3)) DESC,
            p.created_at DESC LIMIT 200
$function$
;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
  ALTER FUNCTION taskiem_ops_page_reports(text) OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_ops_page_reports(text) FROM PUBLIC;
  GRANT EXECUTE ON FUNCTION taskiem_ops_page_reports(text) TO taskiem_app;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_page_reported(uuid);
DROP FUNCTION taskiem_ops_forms(text);
DROP FUNCTION taskiem_ops_unverify(uuid, text, text);
REVOKE DELETE ON tenant_verifications FROM taskiem_dispatch;
DROP POLICY dispatch_delete ON tenant_verifications;
DROP TABLE tenant_verifications_removed;
ALTER TABLE form_endpoints DROP COLUMN suspended_from, DROP COLUMN suspended_reason, DROP COLUMN suspended_at, DROP COLUMN suspended_by;
