-- Reports a full page did not take are counted (docs/moderation.md).
--
-- A page holds at most 30 open reports (01625), so one page cannot fill
-- the operators' queue. But thirty addresses could fill a page's thirty
-- places, and every report after that was left out with no trace: the
-- real reports that came next were lost and nobody could tell. Each
-- report a full page does not take is now counted for the page in
-- page_report_drops, and taskiem_ops_report_pages tells the operators
-- which pages are full or have left reports out, and how many. The count
-- starts again when the page has room and takes a report.
--
-- Nothing of the report or of who sent it is kept: only how many, and
-- when the last one was. A business cannot read the count.

-- +goose Up
CREATE TABLE page_report_drops (
  site_id   uuid PRIMARY KEY,           -- the storefront, or the form endpoint
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  kind      text NOT NULL CHECK (kind IN ('storefront', 'form')),
  dropped   int NOT NULL DEFAULT 1 CHECK (dropped >= 0),
  since     timestamptz NOT NULL DEFAULT now(),
  last_at   timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE page_report_drops ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_report_drops FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON page_report_drops TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON page_report_drops TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON page_report_drops TO taskiem_dispatch;

-- +goose StatementBegin
-- A report from a page's footer. False when it is not taken: an unknown
-- page, the address has reported this page already, the address has left
-- its 10 for the day, or the page holds its 30 open reports (and then
-- the report is counted as left out).
CREATE OR REPLACE FUNCTION taskiem_public_report(p_kind text, p_site text, p_reason text, p_message text, p_contact bytea, p_ip_hash bytea)
RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  t uuid;
  sid uuid;
  n int;
BEGIN
  IF p_kind = 'storefront' THEN
    sid := p_site::uuid;
    SELECT s.tenant_id INTO t FROM storefronts s WHERE s.id = sid AND s.status IN ('published', 'closed', 'suspended');
  ELSIF p_kind = 'form' THEN
    SELECT e.id, e.tenant_id INTO sid, t FROM form_endpoints e WHERE e.public_id = p_site;
  END IF;
  IF t IS NULL OR p_reason NOT IN ('scam', 'impersonation', 'prohibited', 'offensive', 'other') THEN
    RETURN false;
  END IF;
  -- One at a time for a page, so its count of open reports holds.
  PERFORM pg_advisory_xact_lock(hashtextextended('page-report:' || sid::text, 0));
  IF EXISTS (SELECT 1 FROM page_reports r WHERE r.site_id = sid AND r.ip_hash = p_ip_hash AND r.kind IN ('storefront', 'form')
                AND (r.status = 'open' OR r.created_at > now() - interval '30 days')) THEN
    RETURN false;
  END IF;
  IF (SELECT count(*) FROM page_reports r WHERE r.ip_hash = p_ip_hash AND r.kind IN ('storefront', 'form')
         AND r.created_at > now() - interval '1 day') >= 10 THEN
    RETURN false;
  END IF;
  -- 30: taskiem_ops_report_pages calls a page full at the same number.
  IF (SELECT count(*) FROM page_reports r WHERE r.site_id = sid AND r.status = 'open' AND r.kind IN ('storefront', 'form')) >= 30 THEN
    INSERT INTO page_report_drops AS d (site_id, tenant_id, kind) VALUES (sid, t, p_kind)
      ON CONFLICT (site_id) DO UPDATE SET dropped = d.dropped + 1, last_at = now();
    RETURN false;
  END IF;
  INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, message, contact, ip_hash)
    VALUES (gen_random_uuid(), t, p_kind, sid, p_reason, left(COALESCE(p_message, ''), 500), p_contact, p_ip_hash)
    ON CONFLICT DO NOTHING;
  GET DIAGNOSTICS n = ROW_COUNT;
  IF n > 0 THEN
    -- The page had room again: what it left out before has been seen.
    DELETE FROM page_report_drops d WHERE d.site_id = sid;
  END IF;
  RETURN n > 0;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
-- The pages whose reports the operators should know about as pages: those
-- holding all the open reports a page may (at_cap), and those that have
-- left reports out since they last took one. The fullest first.
CREATE FUNCTION taskiem_ops_report_pages()
RETURNS TABLE (site_id uuid, tenant_id uuid, tenant_name text, kind text, slug text, open_reports bigint, at_cap boolean, dropped int,
  last_dropped_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT x.site_id, x.tenant_id, t.name, x.kind, (SELECT s.slug FROM storefronts s WHERE s.id = x.site_id), x.n, x.n >= 30,
         COALESCE(d.dropped, 0), d.last_at
    FROM (SELECT y.site_id, y.tenant_id, y.kind,
                 (SELECT count(*) FROM page_reports p WHERE p.site_id = y.site_id AND p.status = 'open' AND p.kind IN ('storefront', 'form')) AS n
            FROM (SELECT d.site_id, d.tenant_id, d.kind FROM page_report_drops d
                  UNION
                  SELECT p.site_id, p.tenant_id, p.kind FROM page_reports p
                   WHERE p.status = 'open' AND p.kind IN ('storefront', 'form')
                   GROUP BY p.site_id, p.tenant_id, p.kind HAVING count(*) >= 30) y) x
    JOIN tenants t ON t.id = x.tenant_id
    LEFT JOIN page_report_drops d ON d.site_id = x.site_id
   ORDER BY COALESCE(d.dropped, 0) DESC, x.n DESC, x.site_id LIMIT 200
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_report_pages() OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_ops_report_pages() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_report_pages() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_report_pages();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_report(p_kind text, p_site text, p_reason text, p_message text, p_contact bytea, p_ip_hash bytea)
RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  t uuid;
  sid uuid;
  n int;
BEGIN
  IF p_kind = 'storefront' THEN
    sid := p_site::uuid;
    SELECT s.tenant_id INTO t FROM storefronts s WHERE s.id = sid AND s.status IN ('published', 'closed', 'suspended');
  ELSIF p_kind = 'form' THEN
    SELECT e.id, e.tenant_id INTO sid, t FROM form_endpoints e WHERE e.public_id = p_site;
  END IF;
  IF t IS NULL OR p_reason NOT IN ('scam', 'impersonation', 'prohibited', 'offensive', 'other') THEN
    RETURN false;
  END IF;
  -- One at a time for a page, so its count of open reports holds.
  PERFORM pg_advisory_xact_lock(hashtextextended('page-report:' || sid::text, 0));
  IF EXISTS (SELECT 1 FROM page_reports r WHERE r.site_id = sid AND r.ip_hash = p_ip_hash AND r.kind IN ('storefront', 'form')
                AND (r.status = 'open' OR r.created_at > now() - interval '30 days')) THEN
    RETURN false;
  END IF;
  IF (SELECT count(*) FROM page_reports r WHERE r.ip_hash = p_ip_hash AND r.kind IN ('storefront', 'form')
         AND r.created_at > now() - interval '1 day') >= 10 THEN
    RETURN false;
  END IF;
  IF (SELECT count(*) FROM page_reports r WHERE r.site_id = sid AND r.status = 'open' AND r.kind IN ('storefront', 'form')) >= 30 THEN
    RETURN false;
  END IF;
  INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, message, contact, ip_hash)
    VALUES (gen_random_uuid(), t, p_kind, sid, p_reason, left(COALESCE(p_message, ''), 500), p_contact, p_ip_hash)
    ON CONFLICT DO NOTHING;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n > 0;
END
$$;
-- +goose StatementEnd
DROP TABLE page_report_drops;
