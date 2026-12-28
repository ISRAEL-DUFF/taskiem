-- +goose Up
-- Better review queues (docs/operator-console.md#review-queues): who is on
-- each review, report, held message and appeal, what staff noted about it,
-- lists by page and by who has them, and the photos nobody looked at yet.

CREATE TABLE review_work (
  kind     text NOT NULL CHECK (kind IN ('storefront', 'page', 'person', 'customer', 'held', 'appeal')),
  item     uuid NOT NULL,
  taken_by text NOT NULL,
  taken_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (kind, item)
);
ALTER TABLE review_work ENABLE ROW LEVEL SECURITY;
ALTER TABLE review_work FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON review_work TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON review_work TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY safety ON review_work FOR SELECT TO taskiem_safety USING (true);
REVOKE ALL ON review_work FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON review_work TO taskiem_dispatch;
GRANT SELECT ON review_work TO taskiem_safety;

ALTER TABLE staff_notes ADD COLUMN review_kind text CHECK (review_kind IN ('storefront', 'page', 'person', 'customer', 'held', 'appeal')), ADD COLUMN review_id uuid,
  DROP CONSTRAINT staff_notes_check,
  ADD CONSTRAINT staff_notes_check CHECK (num_nonnulls(tenant_id, person_id, review_id) = 1 AND (review_id IS NULL) = (review_kind IS NULL));
CREATE INDEX staff_notes_review ON staff_notes (review_kind, review_id, at) WHERE review_id IS NOT NULL;

CREATE INDEX storefront_media_unreviewed ON storefront_media (created_at) WHERE moderation = 'unreviewed';
GRANT SELECT (moderation_reason, created_at) ON storefront_media TO taskiem_dispatch;

-- What is kept about a thing in a queue goes with it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_review_gone() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM review_work w WHERE w.kind = TG_ARGV[0] AND w.item = OLD.id;
  DELETE FROM staff_notes n WHERE n.review_kind = TG_ARGV[0] AND n.review_id = OLD.id;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_review_gone() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_review_gone() FROM PUBLIC;
CREATE TRIGGER review_gone AFTER DELETE ON storefront_reviews FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('storefront');
CREATE TRIGGER review_gone AFTER DELETE ON page_reports FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('page');
CREATE TRIGGER review_gone AFTER DELETE ON people_reports FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('person');
CREATE TRIGGER review_gone AFTER DELETE ON customer_reports FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('customer');
CREATE TRIGGER review_gone AFTER DELETE ON people_held FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('held');
CREATE TRIGGER review_gone AFTER DELETE ON people_appeals FOR EACH ROW EXECUTE FUNCTION taskiem_review_gone('appeal');

-- What was written about one thing in a queue, the newest first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_notes(p_kind text, p_item uuid)
RETURNS TABLE (id uuid, at timestamptz, written_by text, box_id uuid, sealed bytea)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT n.id, n.at, n.written_by, n.box_id, n.sealed FROM staff_notes n WHERE n.review_kind = p_kind AND n.review_id = p_item ORDER BY n.at DESC, n.id LIMIT 100;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_review_notes(text, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_review_notes(text, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_review_notes(text, uuid) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_note_add(p_id uuid, p_kind text, p_item uuid, p_box uuid, p_body bytea, p_by text)
RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO staff_notes (id, review_kind, review_id, box_id, sealed, written_by) VALUES (p_id, p_kind, p_item, p_box, p_body, p_by);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_review_note_add(uuid, text, uuid, uuid, bytea, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_review_note_add(uuid, text, uuid, uuid, bytea, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_review_note_add(uuid, text, uuid, uuid, bytea, text) TO taskiem_app;

-- Takes one away: one's own, or anyone's for an Owner.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_note_remove(p_id uuid, p_by text, p_any boolean)
RETURNS TABLE (kind text, item uuid)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY DELETE FROM staff_notes n WHERE n.id = p_id AND n.review_kind IS NOT NULL AND (p_any OR n.written_by = p_by) RETURNING n.review_kind, n.review_id;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_review_note_remove(uuid, text, boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_review_note_remove(uuid, text, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_review_note_remove(uuid, text, boolean) TO taskiem_app;

-- Who handles one, and since when.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_work(p_kind text, p_item uuid)
RETURNS TABLE (taken_by text, taken_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT w.taken_by, w.taken_at FROM review_work w WHERE w.kind = p_kind AND w.item = p_item;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_review_work(text, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_review_work(text, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_review_work(text, uuid) TO taskiem_app;

-- Gives it to p_by, whoever had it, or (null) to nobody. It answers who had it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_take(p_kind text, p_item uuid, p_by text)
RETURNS text
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_was text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT w.taken_by INTO v_was FROM review_work w WHERE w.kind = p_kind AND w.item = p_item FOR UPDATE;
  IF p_by IS NULL THEN
    DELETE FROM review_work w WHERE w.kind = p_kind AND w.item = p_item;
  ELSE
    INSERT INTO review_work AS w (kind, item, taken_by) VALUES (p_kind, p_item, p_by)
      ON CONFLICT (kind, item) DO UPDATE SET taken_by = EXCLUDED.taken_by, taken_at = now() WHERE w.taken_by <> EXCLUDED.taken_by;
  END IF;
  RETURN v_was;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_review_take(text, uuid, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_review_take(text, uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_review_take(text, uuid, text) TO taskiem_app;

-- How many open reports each of these businesses has from its pages, forms
-- and listing; and from chats with it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_page_reports_open(p_tenants uuid[])
RETURNS TABLE (tenant_id uuid, open bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT r.tenant_id, count(*) FROM page_reports r WHERE r.tenant_id = ANY (p_tenants) AND r.status = 'open' GROUP BY r.tenant_id;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_page_reports_open(uuid[]) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_page_reports_open(uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_page_reports_open(uuid[]) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_customer_reports_open(p_tenants uuid[])
RETURNS TABLE (tenant_id uuid, open bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY SELECT r.tenant_id, count(*) FROM customer_reports r WHERE r.tenant_id = ANY (p_tenants) AND r.status = 'open' GROUP BY r.tenant_id;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_customer_reports_open(uuid[]) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_customer_reports_open(uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_customer_reports_open(uuid[]) TO taskiem_app;

-- Businesses' photos by what was decided, those not looked at yet the oldest
-- first; or one of them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_photos(p_state text, p_id uuid, p_limit int, p_offset int)
RETURNS TABLE (id uuid, tenant_id uuid, business text, urls jsonb, moderation text, reason text, created_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT m.id, m.tenant_id, t.name, m.urls, m.moderation, m.moderation_reason, m.created_at
    FROM storefront_media m JOIN tenants t ON t.id = m.tenant_id
   WHERE (m.id = p_id OR p_id IS NULL AND m.moderation = p_state AND t.status = 'active' AND t.kind <> 'personal')
   ORDER BY CASE WHEN p_state = 'unreviewed' THEN m.created_at END, m.created_at DESC, m.id LIMIT p_limit OFFSET p_offset;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_photos(text, uuid, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_photos(text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_photos(text, uuid, int, int) TO taskiem_app;

-- The lists: by page, by who has them ('' is nobody), and one alone. What
-- waits comes the oldest first.
DROP FUNCTION taskiem_ops_storefront_reviews(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_storefront_reviews(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, tenant_id uuid, tenant_name text, storefront_id uuid, slug text, page_status text, kind text, version integer, status text, findings jsonb, detail jsonb, created_by text, created_at timestamp with time zone, decided_by text, decision_note text, decided_at timestamp with time zone, verified boolean, agent_code text, open_reports bigint, taken_by text, taken_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT r.id, r.tenant_id, t.name, r.storefront_id, s.slug, s.status, r.kind, r.version, r.status, r.findings, r.detail, r.created_by, r.created_at,
         r.decided_by, r.decision_note, r.decided_at,
         EXISTS (SELECT 1 FROM tenant_verifications v WHERE v.tenant_id = r.tenant_id AND v.level IN ('business', 'agent_onboarded')),
         (SELECT a.code FROM agents a WHERE a.id = t.agent_id),
         (SELECT count(*) FROM page_reports p WHERE p.site_id = r.storefront_id AND p.status = 'open'), w.taken_by, w.taken_at
    FROM storefront_reviews r JOIN tenants t ON t.id = r.tenant_id JOIN storefronts s ON s.id = r.storefront_id
    LEFT JOIN review_work w ON w.kind = 'storefront' AND w.item = r.id
   WHERE (r.status = p_status OR p_status = 'all') AND (p_id IS NULL OR r.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_status = 'pending' THEN r.created_at END, r.created_at DESC, r.id LIMIT p_limit OFFSET p_offset
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_storefront_reviews(text, text, uuid, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_storefront_reviews(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_storefront_reviews(text, text, uuid, int, int) TO taskiem_app;

DROP FUNCTION taskiem_ops_page_reports(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_page_reports(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, tenant_id uuid, tenant_name text, kind text, site_id uuid, slug text, reason text, message text, has_contact boolean, status text, created_at timestamp with time zone, handled_by text, handled_at timestamp with time zone, reports_on_site bigint, agent_code text, form_title text, form_public_id text, site_status text, taken_by text, taken_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p.id, p.tenant_id, t.name, p.kind, p.site_id, s.slug, p.reason, p.message,
         p.contact IS NOT NULL, p.status, p.created_at, p.handled_by, p.handled_at,
         (SELECT count(DISTINCT q.ip_hash) FROM page_reports q WHERE q.site_id = p.site_id AND q.status = 'open'),
         (SELECT a.code FROM agents a WHERE a.id = t.agent_id),
         e.form->'trigger'->'config'->>'title', e.public_id, COALESCE(s.status, e.status), w.taken_by, w.taken_at
    FROM page_reports p JOIN tenants t ON t.id = p.tenant_id
    LEFT JOIN storefronts s ON p.kind = 'storefront' AND s.id = p.site_id
    LEFT JOIN form_endpoints e ON p.kind = 'form' AND e.id = p.site_id
    LEFT JOIN review_work w ON w.kind = 'page' AND w.item = p.id
   WHERE (p.status = p_status OR p_status = 'all') AND (p_id IS NULL OR p.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY (p.kind = 'discover' AND p.status = 'open'
             AND EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p.site_id AND d.reporters >= 3)) DESC,
            CASE WHEN p_status = 'open' THEN p.created_at END, p.created_at DESC, p.id LIMIT p_limit OFFSET p_offset
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_page_reports(text, text, uuid, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_page_reports(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_page_reports(text, text, uuid, int, int) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_reports(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_reports(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, reported_id uuid, reported_name text, reported_gone boolean, reported_suspended boolean, reason text, note text, from_request boolean, files integer, sealed boolean, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone, reports_against bigint, group_id uuid, group_member boolean, taken_by text, taken_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.reported_id, COALESCE(p.name, ''), COALESCE(p.deleted, false), COALESCE(p.suspended, false),
         r.reason, r.note, r.from_request, r.files, r.sealed IS NOT NULL, r.status, r.created_at, r.reviewed_by, r.reviewed_at,
         CASE WHEN r.group_id IS NOT NULL AND NOT r.group_member
                THEN (SELECT count(DISTINCT taskiem_people_reporter(q.reporter_mark, q.person_id, q.id)) FROM people_reports q
                       WHERE q.group_id = r.group_id AND NOT q.group_member)
              WHEN r.reported_id IS NULL THEN 0
              ELSE (SELECT count(DISTINCT taskiem_people_reporter(q.reporter_mark, q.person_id, q.id)) FROM people_reports q WHERE q.reported_id = r.reported_id) END,
         r.group_id, r.group_member, w.taken_by, w.taken_at
    FROM people_reports r LEFT JOIN person_profiles p ON p.person_id = r.reported_id
    LEFT JOIN review_work w ON w.kind = 'person' AND w.item = r.id
   WHERE (r.status = p_status OR p_status = 'all') AND (p_id IS NULL OR r.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_status = 'open' THEN r.created_at END, r.created_at DESC, r.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_reports(text, text, uuid, int, int) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_reports(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_reports(text, text, uuid, int, int) TO taskiem_app;

DROP FUNCTION taskiem_ops_customer_reports(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_customer_reports(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, tenant_id uuid, business text, reason text, note text, messages integer, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone, taken_by text, taken_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.tenant_id, t.name, r.reason, r.note, COALESCE(r.message_count, jsonb_array_length(r.messages)),
         r.status, r.created_at, r.reviewed_by, r.reviewed_at, w.taken_by, w.taken_at
    FROM customer_reports r JOIN tenants t ON t.id = r.tenant_id
    LEFT JOIN review_work w ON w.kind = 'customer' AND w.item = r.id
   WHERE (r.status = p_status OR p_status = 'all') AND (p_id IS NULL OR r.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_status = 'open' THEN r.created_at END, r.created_at DESC, r.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_customer_reports(text, text, uuid, int, int) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_customer_reports(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_customer_reports(text, text, uuid, int, int) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_held(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_held(p_state text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, sender_id uuid, sender_name text, recipient_id uuid, recipient_name text, kind text, reasons text[], has_file boolean, state text, created_at timestamp with time zone, decided_by text, decided_at timestamp with time zone, group_id uuid, taken_by text, taken_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT h.id, h.sender_id, COALESCE(s.name, ''), h.recipient_id, COALESCE(r.name, ''), h.kind, h.reasons, h.file_sealed IS NOT NULL, h.state,
         h.created_at, h.decided_by, h.decided_at, h.group_id, w.taken_by, w.taken_at
    FROM people_held h LEFT JOIN person_profiles s ON s.person_id = h.sender_id LEFT JOIN person_profiles r ON r.person_id = h.recipient_id
    LEFT JOIN review_work w ON w.kind = 'held' AND w.item = h.id
   WHERE (h.state = p_state OR p_state = 'all') AND (p_id IS NULL OR h.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_state = 'held' THEN h.created_at END, h.created_at DESC, h.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_held(text, text, uuid, int, int) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_held(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_held(text, text, uuid, int, int) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_appeals(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_appeals(p_state text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, action_id uuid, person_id uuid, name text, action text, action_reason text, operator text, until timestamp with time zone, text text, state text, created_at timestamp with time zone, decided_by text, decided_at timestamp with time zone, decision_note text, group_id uuid, taken_by text, taken_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT a.id, a.action_id, a.person_id, COALESCE(p.name, ''), m.action, m.reason, m.operator, m.until, a.text, a.state, a.created_at, a.decided_by,
         a.decided_at, a.decision_note, m.group_id, w.taken_by, w.taken_at
    FROM people_appeals a JOIN people_moderation m ON m.id = a.action_id LEFT JOIN person_profiles p ON p.person_id = a.person_id
    LEFT JOIN review_work w ON w.kind = 'appeal' AND w.item = a.id
   WHERE (a.state = p_state OR p_state = 'all') AND (p_id IS NULL OR a.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_state = 'open' THEN a.created_at END, a.created_at DESC, a.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_appeals(text, text, uuid, int, int) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_appeals(text, text, uuid, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_appeals(text, text, uuid, int, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_storefront_reviews(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_storefront_reviews(p_status text)
 RETURNS TABLE(id uuid, tenant_id uuid, tenant_name text, storefront_id uuid, slug text, page_status text, kind text, version integer, status text, findings jsonb, detail jsonb, created_by text, created_at timestamp with time zone, decided_by text, decision_note text, decided_at timestamp with time zone, verified boolean, agent_code text, open_reports bigint)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT r.id, r.tenant_id, t.name, r.storefront_id, s.slug, s.status, r.kind, r.version, r.status, r.findings, r.detail, r.created_by, r.created_at,
         r.decided_by, r.decision_note, r.decided_at,
         EXISTS (SELECT 1 FROM tenant_verifications v WHERE v.tenant_id = r.tenant_id AND v.level IN ('business', 'agent_onboarded')),
         (SELECT a.code FROM agents a WHERE a.id = t.agent_id),
         (SELECT count(*) FROM page_reports p WHERE p.site_id = r.storefront_id AND p.status = 'open')
    FROM storefront_reviews r JOIN tenants t ON t.id = r.tenant_id JOIN storefronts s ON s.id = r.storefront_id
   WHERE r.status = p_status OR p_status = 'all'
   ORDER BY CASE WHEN r.status = 'pending' THEN r.created_at END ASC, r.created_at DESC
   LIMIT 200
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_storefront_reviews(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_storefront_reviews(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_storefront_reviews(text) TO taskiem_app;

DROP FUNCTION taskiem_ops_page_reports(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_page_reports(p_status text)
 RETURNS TABLE(id uuid, tenant_id uuid, tenant_name text, kind text, site_id uuid, slug text, reason text, message text, has_contact boolean, status text, created_at timestamp with time zone, handled_by text, handled_at timestamp with time zone, reports_on_site bigint, agent_code text, form_title text, form_public_id text, site_status text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_page_reports(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_page_reports(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_page_reports(text) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_reports(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_reports(p_status text)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, reported_id uuid, reported_name text, reported_gone boolean, reported_suspended boolean, reason text, note text, from_request boolean, files integer, sealed boolean, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone, reports_against bigint, group_id uuid, group_member boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.reported_id, COALESCE(p.name, ''), COALESCE(p.deleted, false), COALESCE(p.suspended, false),
         r.reason, r.note, r.from_request, r.files, r.sealed IS NOT NULL, r.status, r.created_at, r.reviewed_by, r.reviewed_at,
         CASE WHEN r.group_id IS NOT NULL AND NOT r.group_member
                THEN (SELECT count(DISTINCT taskiem_people_reporter(q.reporter_mark, q.person_id, q.id)) FROM people_reports q
                       WHERE q.group_id = r.group_id AND NOT q.group_member)
              WHEN r.reported_id IS NULL THEN 0
              ELSE (SELECT count(DISTINCT taskiem_people_reporter(q.reporter_mark, q.person_id, q.id)) FROM people_reports q WHERE q.reported_id = r.reported_id) END,
         r.group_id, r.group_member
    FROM people_reports r LEFT JOIN person_profiles p ON p.person_id = r.reported_id
   WHERE r.status = p_status OR p_status = 'all'
   ORDER BY r.created_at DESC LIMIT 200;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_reports(text) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_reports(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_reports(text) TO taskiem_app;

DROP FUNCTION taskiem_ops_customer_reports(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_customer_reports(p_status text)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, tenant_id uuid, business text, reason text, note text, messages integer, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.tenant_id, t.name, r.reason, r.note, COALESCE(r.message_count, jsonb_array_length(r.messages)),
         r.status, r.created_at, r.reviewed_by, r.reviewed_at
    FROM customer_reports r JOIN tenants t ON t.id = r.tenant_id
   WHERE r.status = p_status OR p_status = 'all'
   ORDER BY r.created_at DESC LIMIT 200;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_customer_reports(text) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_customer_reports(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_customer_reports(text) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_held(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_held(p_state text)
 RETURNS TABLE(id uuid, sender_id uuid, sender_name text, recipient_id uuid, recipient_name text, kind text, reasons text[], has_file boolean, state text, created_at timestamp with time zone, decided_by text, decided_at timestamp with time zone, group_id uuid)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT h.id, h.sender_id, COALESCE(s.name, ''), h.recipient_id, COALESCE(r.name, ''), h.kind, h.reasons, h.file_sealed IS NOT NULL, h.state,
         h.created_at, h.decided_by, h.decided_at, h.group_id
    FROM people_held h LEFT JOIN person_profiles s ON s.person_id = h.sender_id LEFT JOIN person_profiles r ON r.person_id = h.recipient_id
   WHERE h.state = p_state OR p_state = 'all'
   ORDER BY h.created_at DESC LIMIT 200;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_held(text) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_held(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_held(text) TO taskiem_app;

DROP FUNCTION taskiem_ops_people_appeals(text, text, uuid, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_appeals(p_state text)
 RETURNS TABLE(id uuid, action_id uuid, person_id uuid, name text, action text, action_reason text, operator text, until timestamp with time zone, text text, state text, created_at timestamp with time zone, decided_by text, decided_at timestamp with time zone, decision_note text, group_id uuid)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT a.id, a.action_id, a.person_id, COALESCE(p.name, ''), m.action, m.reason, m.operator, m.until, a.text, a.state, a.created_at, a.decided_by,
         a.decided_at, a.decision_note, m.group_id
    FROM people_appeals a JOIN people_moderation m ON m.id = a.action_id LEFT JOIN person_profiles p ON p.person_id = a.person_id
   WHERE a.state = p_state OR p_state = 'all'
   ORDER BY a.created_at LIMIT 200;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_people_appeals(text) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_people_appeals(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_people_appeals(text) TO taskiem_app;
DROP FUNCTION taskiem_ops_photos(text, uuid, int, int);
DROP FUNCTION taskiem_ops_customer_reports_open(uuid[]);
DROP FUNCTION taskiem_ops_page_reports_open(uuid[]);
DROP FUNCTION taskiem_ops_review_take(text, uuid, text);
DROP FUNCTION taskiem_ops_review_work(text, uuid);
DROP FUNCTION taskiem_ops_review_note_remove(uuid, text, boolean);
DROP FUNCTION taskiem_ops_review_note_add(uuid, text, uuid, uuid, bytea, text);
DROP FUNCTION taskiem_ops_review_notes(text, uuid);
DROP TRIGGER review_gone ON storefront_reviews;
DROP TRIGGER review_gone ON page_reports;
DROP TRIGGER review_gone ON people_reports;
DROP TRIGGER review_gone ON customer_reports;
DROP TRIGGER review_gone ON people_held;
DROP TRIGGER review_gone ON people_appeals;
DROP FUNCTION taskiem_review_gone();
REVOKE SELECT (moderation_reason, created_at) ON storefront_media FROM taskiem_dispatch;
DROP INDEX storefront_media_unreviewed;
DELETE FROM staff_notes WHERE review_id IS NOT NULL;
ALTER TABLE staff_notes DROP CONSTRAINT staff_notes_check, DROP COLUMN review_kind, DROP COLUMN review_id,
  ADD CONSTRAINT staff_notes_check CHECK (num_nonnulls(tenant_id, person_id) = 1);
DROP TABLE review_work;
