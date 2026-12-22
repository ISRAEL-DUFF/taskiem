-- A visitor's report on a page is for a person to read. Until now three
-- different addresses reporting a page suspended it with nobody looking
-- (00186), so three reports could take any shop offline.
--
-- Reports now only wait in the operators' Reports queue. Nothing counts
-- them to change a page: a page is suspended by an operator, with a
-- reason the owner is told, and by nothing else.
--
-- * Pages the count suspended, which no person has since confirmed, go
--   back to what they were. A page whose reports review or appeal a
--   person turned down stays suspended: a person decided that.
-- * Reviews of the kind 'reports' still waiting are closed. Their reports
--   stay open under Reports, where a person dismisses them or suspends.
-- * taskiem_reported_pages, which did the counting, is removed.
-- * One address reporting one page counts once: while its report is open
--   it cannot leave another, nor within 30 days of its last one.
-- * One address leaves at most 10 reports a day across all pages, and a
--   page holds at most 30 open reports, so the queue cannot be filled
--   from one place or with one page.
--
-- Reports on a listing in Discover (kind 'discover') have their own
-- rules (00466) and are not changed here.

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT s.id, s.tenant_id FROM storefronts s
     WHERE s.status = 'suspended' AND s.suspended_by = 'system:reports'
       AND NOT EXISTS (SELECT 1 FROM storefront_reviews v
                        WHERE v.storefront_id = s.id AND v.kind IN ('reports', 'appeal') AND v.status = 'rejected'
                          AND v.decided_at >= s.suspended_at)
  LOOP
    UPDATE storefronts SET status = status_before_suspension, status_before_suspension = NULL, suspended_reason = NULL,
           suspended_at = NULL, suspended_by = NULL, updated_at = now()
     WHERE id = r.id;
    -- The audit log is written within the business's scope.
    PERFORM set_config('app.tenant_scope', '{' || r.tenant_id::text || '}', true);
    PERFORM taskiem_audit_append(r.tenant_id, 'system', 'system:reports', 'storefront.restore', r.id::text,
      '{"reason": "reports wait for a person and no longer suspend a page by themselves"}'::jsonb);
  END LOOP;
  PERFORM set_config('app.tenant_scope', '', true);
END
$$;
-- +goose StatementEnd

UPDATE storefront_reviews
   SET status = 'approved', decided_by = 'system:reports', decided_at = now(),
       decision_note = 'Reports no longer suspend a page by themselves. They wait under Reports for a person.'
 WHERE kind = 'reports' AND status = 'pending';

DROP FUNCTION taskiem_reported_pages(int);

-- One open report from one address for one page. Earlier ones beyond the
-- first are closed as duplicates.
UPDATE page_reports p
   SET status = 'dismissed', handled_by = 'system:duplicate', handled_at = now()
 WHERE p.kind IN ('storefront', 'form') AND p.status = 'open'
   AND EXISTS (SELECT 1 FROM page_reports q
                WHERE q.site_id = p.site_id AND q.ip_hash = p.ip_hash AND q.kind IN ('storefront', 'form') AND q.status = 'open'
                  AND (q.created_at, q.id) < (p.created_at, p.id));
CREATE UNIQUE INDEX page_reports_one_open ON page_reports (site_id, ip_hash) WHERE status = 'open' AND kind IN ('storefront', 'form');
CREATE INDEX page_reports_reporter ON page_reports (ip_hash, created_at) WHERE kind IN ('storefront', 'form');

-- +goose StatementBegin
-- A report from a page's footer. False when it is not taken: an unknown
-- page, the address has reported this page already, the address has left
-- its 10 for the day, or the page holds its 30 open reports.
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

-- +goose Down
-- Pages restored above stay live: nothing suspends a page for its count
-- of reports again.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_report(p_kind text, p_site text, p_reason text, p_message text, p_contact bytea, p_ip_hash bytea)
RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  t uuid;
  sid uuid;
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
  IF (SELECT count(*) FROM page_reports r WHERE r.site_id = sid AND r.ip_hash = p_ip_hash AND r.created_at > now() - interval '1 day') >= 3 THEN
    RETURN false;
  END IF;
  INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, message, contact, ip_hash)
    VALUES (gen_random_uuid(), t, p_kind, sid, p_reason, left(COALESCE(p_message, ''), 500), p_contact, p_ip_hash);
  RETURN true;
END
$$;
-- +goose StatementEnd
DROP INDEX page_reports_reporter;
DROP INDEX page_reports_one_open;

-- +goose StatementBegin
CREATE FUNCTION taskiem_reported_pages(p_min int)
RETURNS TABLE (tenant_id uuid, storefront_id uuid, reporters bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.tenant_id, s.id, count(DISTINCT p.ip_hash)
    FROM page_reports p JOIN storefronts s ON s.id = p.site_id
   WHERE p.kind = 'storefront' AND p.status = 'open' AND p.created_at > now() - interval '30 days' AND s.status IN ('published', 'closed')
   GROUP BY s.tenant_id, s.id HAVING count(DISTINCT p.ip_hash) >= p_min
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_reported_pages(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_reported_pages(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_reported_pages(int) TO taskiem_app;
