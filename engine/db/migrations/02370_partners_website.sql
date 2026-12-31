-- Partners and their embedded apps run by staff, how fast the review queues
-- are worked, and what people sent from Taskiem's own website
-- (docs/operator-console.md#partners, #moderation-figures,
-- #waiting-list-and-messages).
-- +goose Up

-- A partner switched off: what it had, to put back. While it stands the
-- business is not in partners, so nothing of a partner's works.
CREATE TABLE partner_stops (
  tenant_id                uuid PRIMARY KEY REFERENCES tenants(id),
  max_subtenants           int NOT NULL,
  subtenant_runs_per_day   bigint NOT NULL,
  subtenant_runs_per_month bigint NOT NULL,
  capabilities             text[] NOT NULL,
  reason                   text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  stopped_by               text NOT NULL,
  stopped_at               timestamptz NOT NULL DEFAULT now()
);
-- What was sent from the website stays in Taskiem's own data tables; here is
-- only which of it was followed up. Rows are numbered by the data table.
CREATE TABLE website_followups (
  table_id uuid NOT NULL REFERENCES data_tables(id) ON DELETE CASCADE,
  row_id   bigint NOT NULL,
  note     text NOT NULL CHECK (length(note) BETWEEN 1 AND 500),
  done_by  text NOT NULL,
  done_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (table_id, row_id)
);
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['partner_stops', 'website_followups'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY no_direct_access ON %I TO taskiem_app USING (false) WITH CHECK (false)', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
  END LOOP;
END $$;
-- +goose StatementEnd
GRANT SELECT, INSERT, DELETE ON partner_stops, website_followups TO taskiem_dispatch;
CREATE POLICY closing ON partner_stops TO taskiem_closing USING (true);
GRANT SELECT, DELETE ON partner_stops TO taskiem_closing;

-- Staff's own switch on an app, over the partner's: status stays disabled
-- while it stands, and stopped_was is what the partner had it as.
ALTER TABLE embed_apps
  ADD COLUMN stopped_at timestamptz,
  ADD COLUMN stopped_by text,
  ADD COLUMN stopped_reason text CHECK (length(stopped_reason) BETWEEN 1 AND 500),
  ADD COLUMN stopped_was text CHECK (stopped_was IN ('active', 'disabled')),
  ADD CONSTRAINT embed_apps_stopped CHECK (num_nonnulls(stopped_at, stopped_by, stopped_reason, stopped_was) IN (0, 4) AND (stopped_at IS NULL OR status = 'disabled'));
GRANT SELECT (name, created_at, stopped_at, stopped_by, stopped_reason, stopped_was),
  UPDATE (status, stopped_at, stopped_by, stopped_reason, stopped_was) ON embed_apps TO taskiem_dispatch;
CREATE POLICY dispatch_stop ON embed_apps FOR UPDATE TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT (last_token_at) ON end_users TO taskiem_dispatch;

-- The caps over a stopped partner's businesses stay: they work on without it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_parent_limits(p_tenant uuid)
RETURNS TABLE (parent_id uuid, overrides jsonb, runs_per_day bigint, runs_per_month bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.parent_id,
         COALESCE((SELECT jsonb_strip_nulls(to_jsonb(l) - 'tenant_id' - 'updated_by' - 'updated_at') FROM tenant_limits l WHERE l.tenant_id = t.parent_id), '{}'),
         COALESCE(p.subtenant_runs_per_day, x.subtenant_runs_per_day, 0), COALESCE(p.subtenant_runs_per_month, x.subtenant_runs_per_month, 0)
    FROM tenants t LEFT JOIN partners p ON p.tenant_id = t.parent_id LEFT JOIN partner_stops x ON x.tenant_id = t.parent_id
   WHERE t.id = p_tenant AND t.parent_id IS NOT NULL AND p_tenant = ANY (taskiem_tenant_scope())
$$;
-- +goose StatementEnd

-- Partners, on and off: their limits, and how much is under each. p_tenant
-- is one, or null for all.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_partners(p_tenant uuid)
RETURNS TABLE (tenant_id uuid, name text, status text, max_subtenants int, runs_per_day bigint, runs_per_month bigint, capabilities text[],
  changed_by text, changed_at timestamptz, stopped_at timestamptz, stopped_by text, stopped_reason text,
  children bigint, apps bigint, runs_today bigint, runs_month bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH p AS (
    SELECT q.tenant_id AS id, q.max_subtenants AS most, q.subtenant_runs_per_day AS d, q.subtenant_runs_per_month AS m, q.capabilities AS caps,
           q.updated_by AS by, q.updated_at AS at, NULL::timestamptz AS off_at, NULL::text AS off_by, NULL::text AS off_for FROM partners q
     UNION ALL
    SELECT x.tenant_id, x.max_subtenants, x.subtenant_runs_per_day, x.subtenant_runs_per_month, x.capabilities,
           x.stopped_by, x.stopped_at, x.stopped_at, x.stopped_by, x.reason FROM partner_stops x
     WHERE NOT EXISTS (SELECT 1 FROM partners q WHERE q.tenant_id = x.tenant_id))
  SELECT p.id, t.name, t.status, p.most, p.d, p.m, p.caps, p.by, p.at, p.off_at, p.off_by, p.off_for,
         (SELECT count(*) FROM tenants c WHERE c.parent_id = p.id AND c.status <> 'deleted'),
         (SELECT count(*) FROM embed_apps a WHERE a.tenant_id = p.id AND a.status = 'active'),
         COALESCE(u.today, 0)::bigint, COALESCE(u.month, 0)::bigint
    FROM p JOIN tenants t ON t.id = p.id
    LEFT JOIN LATERAL (
      SELECT sum(w.runs_started) FILTER (WHERE w.day = (now() AT TIME ZONE 'UTC')::date) AS today, sum(w.runs_started) AS month
        FROM tenants c JOIN tenant_usage w ON w.tenant_id = c.id AND w.day >= date_trunc('month', now() AT TIME ZONE 'UTC')::date
       WHERE c.parent_id = p.id) u ON true
   WHERE (p_tenant IS NULL OR p.id = p_tenant) AND t.status <> 'deleted'
   ORDER BY lower(t.name), p.id LIMIT 1000;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_partner_children(p_partner uuid, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, status text, created_at timestamptz, runs_today bigint, runs_month bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT t.id, t.name, t.status, t.created_at,
         COALESCE(sum(u.runs_started) FILTER (WHERE u.day = (now() AT TIME ZONE 'UTC')::date), 0)::bigint, COALESCE(sum(u.runs_started), 0)::bigint AS n
    FROM tenants t LEFT JOIN tenant_usage u ON u.tenant_id = t.id AND u.day >= date_trunc('month', now() AT TIME ZONE 'UTC')::date
   WHERE t.parent_id = p_partner AND t.status <> 'deleted'
   GROUP BY t.id ORDER BY n DESC, lower(t.name), t.id LIMIT p_limit OFFSET p_offset;
END $$;
-- +goose StatementEnd

-- A partner's apps (p_app: one of anyone's): where they show, how many
-- people use them, never who.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_embed_apps(p_partner uuid, p_app uuid)
RETURNS TABLE (id uuid, tenant_id uuid, name text, status text, origins text[], domains text[], headless boolean, white_label boolean, created_at timestamptz,
  people bigint, last_used timestamptz, stopped_at timestamptz, stopped_by text, stopped_reason text, stopped_was text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT a.id, a.tenant_id, a.name, a.status, a.allowed_origins,
         ARRAY(SELECT d.domain FROM embed_app_domains d WHERE d.app_id = a.id AND d.verified_at IS NOT NULL ORDER BY d.domain),
         a.headless, a.white_label, a.created_at, u.n, u.last, a.stopped_at, a.stopped_by, a.stopped_reason, a.stopped_was
    FROM embed_apps a LEFT JOIN LATERAL (SELECT count(*) AS n, max(e.last_token_at) AS last FROM end_users e WHERE e.app_id = a.id) u ON true
   WHERE (p_partner IS NULL OR a.tenant_id = p_partner) AND (p_app IS NULL OR a.id = p_app) AND (p_partner IS NOT NULL OR p_app IS NOT NULL)
   ORDER BY lower(a.name), a.id LIMIT 500;
END $$;
-- +goose StatementEnd

-- Makes a business a partner, changes what it may, or puts one back that was
-- switched off.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_partner_set(p_tenant uuid, p_max int, p_day bigint, p_month bigint, p_caps text[], p_by text)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.parent_id IS NULL AND t.kind <> 'personal' AND t.status = 'active') THEN
    RAISE EXCEPTION 'only an active business that is under no other can be a partner' USING ERRCODE = '55000';
  END IF;
  INSERT INTO partners AS p (tenant_id, max_subtenants, subtenant_runs_per_day, subtenant_runs_per_month, capabilities, updated_by)
  VALUES (p_tenant, p_max, p_day, p_month, COALESCE(p_caps, '{}'), p_by)
  ON CONFLICT (tenant_id) DO UPDATE SET max_subtenants = EXCLUDED.max_subtenants, subtenant_runs_per_day = EXCLUDED.subtenant_runs_per_day,
    subtenant_runs_per_month = EXCLUDED.subtenant_runs_per_month, capabilities = EXCLUDED.capabilities, updated_by = p_by, updated_at = now();
END $$;
-- +goose StatementEnd

-- However a business is made a partner again (the server's command too), what
-- an earlier stop kept is over.
-- +goose StatementBegin
CREATE FUNCTION taskiem_partner_is_back() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM partner_stops x WHERE x.tenant_id = NEW.tenant_id;
  RETURN NULL;
END $$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_partner_is_back() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_partner_is_back() FROM PUBLIC;
CREATE TRIGGER partner_is_back AFTER INSERT ON partners FOR EACH ROW EXECUTE FUNCTION taskiem_partner_is_back();

-- Whether it was a partner until now.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_partner_stop(p_tenant uuid, p_reason text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO partner_stops (tenant_id, max_subtenants, subtenant_runs_per_day, subtenant_runs_per_month, capabilities, reason, stopped_by)
  SELECT p.tenant_id, p.max_subtenants, p.subtenant_runs_per_day, p.subtenant_runs_per_month, p.capabilities, p_reason, p_by FROM partners p WHERE p.tenant_id = p_tenant;
  DELETE FROM partners p WHERE p.tenant_id = p_tenant;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- Switches an app off (p_reason), whoever has it on, or lets it be as its
-- partner had it (null); whether that changed anything.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_embed_app_set(p_app uuid, p_reason text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_reason IS NULL THEN
    UPDATE embed_apps a SET status = a.stopped_was, stopped_at = NULL, stopped_by = NULL, stopped_reason = NULL, stopped_was = NULL
     WHERE a.id = p_app AND a.stopped_at IS NOT NULL;
  ELSE
    UPDATE embed_apps a SET stopped_was = a.status, status = 'disabled', stopped_at = now(), stopped_by = p_by, stopped_reason = p_reason
     WHERE a.id = p_app AND a.stopped_at IS NULL;
  END IF;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- When each thing in the review queues came and was decided, since p_from or
-- waiting still: times and who decided, never what it was.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_times(p_from timestamptz, p_limit int)
RETURNS TABLE (queue text, came timestamptz, done timestamptz, outcome text, decided_by text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT q.* FROM (
    SELECT CASE WHEN s.kind = 'business' THEN 'badge' WHEN s.kind = 'appeal' THEN 'page_appeal' ELSE 'storefront' END,
           s.created_at, s.decided_at, s.status, COALESCE(s.decided_by, '') FROM storefront_reviews s
     WHERE s.decided_at IS NULL OR s.decided_at >= p_from OR s.created_at >= p_from
     UNION ALL
    SELECT 'page', r.created_at, r.handled_at, r.status, COALESCE(r.handled_by, '') FROM page_reports r
     WHERE r.handled_at IS NULL OR r.handled_at >= p_from OR r.created_at >= p_from) q (queue, came, done, outcome, decided_by)
   ORDER BY q.done DESC NULLS FIRST LIMIT p_limit;
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_review_times_people(p_from timestamptz, p_limit int)
RETURNS TABLE (queue text, came timestamptz, done timestamptz, outcome text, decided_by text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT q.* FROM (
    SELECT 'person', r.created_at, r.reviewed_at, r.status, COALESCE(r.reviewed_by, '') FROM people_reports r
     WHERE r.reviewed_at IS NULL OR r.reviewed_at >= p_from OR r.created_at >= p_from
     UNION ALL
    SELECT 'customer', r.created_at, r.reviewed_at, r.status, COALESCE(r.reviewed_by, '') FROM customer_reports r
     WHERE r.reviewed_at IS NULL OR r.reviewed_at >= p_from OR r.created_at >= p_from
     UNION ALL
    SELECT 'held', h.created_at, h.decided_at, h.state, COALESCE(h.decided_by, '') FROM people_held h
     WHERE h.decided_at IS NULL OR h.decided_at >= p_from OR h.created_at >= p_from
     UNION ALL
    SELECT 'appeal', a.created_at, a.decided_at, a.state, COALESCE(a.decided_by, '') FROM people_appeals a
     WHERE a.decided_at IS NULL OR a.decided_at >= p_from OR a.created_at >= p_from) q (queue, came, done, outcome, decided_by)
   ORDER BY q.done DESC NULLS FIRST LIMIT p_limit;
END $$;
-- +goose StatementEnd

-- What the checks that run by themselves said since p_from: of shops' words
-- (words, price, model), photos nobody looked at, and what was done to people.
GRANT SELECT (verdict, created_at) ON moderation_checks TO taskiem_dispatch;
CREATE POLICY dispatch ON moderation_checks FOR SELECT TO taskiem_dispatch USING (true);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_check_counts(p_from timestamptz)
RETURNS TABLE (what text, verdict text, n bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT 'words'::text, c.verdict, count(*) FROM moderation_checks c WHERE c.created_at >= p_from GROUP BY c.verdict
   UNION ALL
  SELECT 'chats', v.verdict, count(*) FROM people_screen_verdicts v WHERE v.at >= p_from GROUP BY v.verdict
   UNION ALL
  SELECT 'photos', CASE WHEN m.moderation = 'unreviewed' THEN 'waiting' ELSE m.moderation END, count(*) FROM storefront_media m
   WHERE m.created_at >= p_from OR m.moderation = 'unreviewed' GROUP BY m.moderation;
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_action_counts(p_from timestamptz)
RETURNS TABLE (action text, n bigint, lifted bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY SELECT m.action, count(*), count(m.lifted_at) FROM people_moderation m WHERE m.created_at >= p_from GROUP BY m.action ORDER BY m.action;
END $$;
-- +goose StatementEnd

-- Taskiem's own business: the one that proved Taskiem's website (p_origins,
-- from the server's settings) to be its own.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_own_business(p_origins text[])
RETURNS TABLE (id uuid, name text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT t.id, t.name FROM embed_sites e JOIN tenants t ON t.id = e.tenant_id AND t.status = 'active'
   WHERE e.origin = ANY (p_origins) AND e.verified_at IS NOT NULL ORDER BY e.verified_at LIMIT 1;
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_followups(p_table uuid, p_rows bigint[])
RETURNS TABLE (row_id bigint, note text, done_by text, done_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT f.row_id, f.note, f.done_by, f.done_at FROM website_followups f WHERE f.table_id = p_table AND f.row_id = ANY (p_rows);
END $$;
-- +goose StatementEnd
-- Marks one followed up (p_note), or not (null); whether that changed anything.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_followup_set(p_table uuid, p_row bigint, p_note text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_note IS NULL THEN
    DELETE FROM website_followups f WHERE f.table_id = p_table AND f.row_id = p_row;
  ELSE
    INSERT INTO website_followups (table_id, row_id, note, done_by) VALUES (p_table, p_row, p_note, p_by) ON CONFLICT DO NOTHING;
  END IF;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_partners(uuid)', 'taskiem_ops_partner_children(uuid, int, int)', 'taskiem_ops_embed_apps(uuid, uuid)',
    'taskiem_ops_partner_set(uuid, int, bigint, bigint, text[], text)', 'taskiem_ops_partner_stop(uuid, text, text)', 'taskiem_ops_embed_app_set(uuid, text, text)',
    'taskiem_ops_review_times(timestamptz, int)', 'taskiem_ops_review_times_people(timestamptz, int)', 'taskiem_ops_check_counts(timestamptz)',
    'taskiem_ops_people_action_counts(timestamptz)', 'taskiem_ops_own_business(text[])', 'taskiem_ops_followups(uuid, bigint[])',
    'taskiem_ops_followup_set(uuid, bigint, text, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO %s', f, CASE WHEN f LIKE '%\_people%' THEN 'taskiem_safety' ELSE 'taskiem_dispatch' END);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_followup_set(uuid, bigint, text, text);
DROP FUNCTION taskiem_ops_followups(uuid, bigint[]);
DROP FUNCTION taskiem_ops_own_business(text[]);
DROP FUNCTION taskiem_ops_people_action_counts(timestamptz);
DROP FUNCTION taskiem_ops_check_counts(timestamptz);
DROP POLICY dispatch ON moderation_checks;
REVOKE SELECT (verdict, created_at) ON moderation_checks FROM taskiem_dispatch;
DROP FUNCTION taskiem_ops_review_times_people(timestamptz, int);
DROP FUNCTION taskiem_ops_review_times(timestamptz, int);
DROP FUNCTION taskiem_ops_embed_app_set(uuid, text, text);
DROP TRIGGER partner_is_back ON partners;
DROP FUNCTION taskiem_partner_is_back();
DROP FUNCTION taskiem_ops_partner_stop(uuid, text, text);
DROP FUNCTION taskiem_ops_partner_set(uuid, int, bigint, bigint, text[], text);
DROP FUNCTION taskiem_ops_embed_apps(uuid, uuid);
DROP FUNCTION taskiem_ops_partner_children(uuid, int, int);
DROP FUNCTION taskiem_ops_partners(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_parent_limits(p_tenant uuid)
RETURNS TABLE (parent_id uuid, overrides jsonb, runs_per_day bigint, runs_per_month bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.parent_id,
         COALESCE((SELECT jsonb_strip_nulls(to_jsonb(l) - 'tenant_id' - 'updated_by' - 'updated_at') FROM tenant_limits l WHERE l.tenant_id = t.parent_id), '{}'),
         COALESCE(p.subtenant_runs_per_day, 0), COALESCE(p.subtenant_runs_per_month, 0)
    FROM tenants t LEFT JOIN partners p ON p.tenant_id = t.parent_id
   WHERE t.id = p_tenant AND t.parent_id IS NOT NULL AND p_tenant = ANY (taskiem_tenant_scope())
$$;
-- +goose StatementEnd
REVOKE SELECT (last_token_at) ON end_users FROM taskiem_dispatch;
DROP POLICY dispatch_stop ON embed_apps;
REVOKE SELECT (name, created_at), UPDATE (status) ON embed_apps FROM taskiem_dispatch;
ALTER TABLE embed_apps DROP COLUMN stopped_at, DROP COLUMN stopped_by, DROP COLUMN stopped_reason, DROP COLUMN stopped_was;
DROP TABLE website_followups;
DROP TABLE partner_stops;
