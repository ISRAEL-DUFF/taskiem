-- What Taskiem tells everyone in the app
-- (docs/operator-console.md#announcements): written by one of the staff,
-- agreed to by another, shown until its last day or until one of them takes
-- it down. Who saw it is kept to say how many businesses it reached.
-- +goose Up
CREATE TABLE announcements (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title       text NOT NULL CHECK (length(title) BETWEEN 1 AND 60),
  words       text NOT NULL CHECK (length(words) BETWEEN 1 AND 400),
  link        text CHECK (length(link) <= 500 AND link LIKE 'https://%'),
  audience    text NOT NULL CHECK (audience IN ('owners', 'team', 'everyone')),
  starts_at   timestamptz NOT NULL,
  ends_at     timestamptz NOT NULL,
  asked_by    text NOT NULL,
  approved_by text NOT NULL,
  posted_at   timestamptz NOT NULL DEFAULT now(),
  stopped_at  timestamptz,
  stopped_by  text,
  stopped_why text CHECK (length(stopped_why) BETWEEN 1 AND 500),
  CHECK (ends_at > starts_at),
  CHECK (num_nonnulls(stopped_at, stopped_by, stopped_why) IN (0, 3)),
  -- One at a time: two banners are read by nobody.
  CONSTRAINT announcements_one EXCLUDE USING gist (tstzrange(starts_at, ends_at) WITH &&) WHERE (stopped_at IS NULL)
);
CREATE INDEX announcements_posted ON announcements (posted_at DESC);

CREATE TABLE announcement_views (
  announcement_id uuid NOT NULL REFERENCES announcements(id) ON DELETE CASCADE,
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  seen_at         timestamptz NOT NULL DEFAULT now(),
  closed_at       timestamptz,
  PRIMARY KEY (announcement_id, user_id)
);
CREATE INDEX announcement_views_user ON announcement_views (user_id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['announcements', 'announcement_views'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY no_direct_access ON %I TO taskiem_app USING (false) WITH CHECK (false)', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO taskiem_dispatch', t);
  END LOOP;
END $$;
-- +goose StatementEnd

-- The one showing now, for a person who has not closed it. p_audiences is
-- which they are in, where they are now.
-- +goose StatementBegin
CREATE FUNCTION taskiem_announcement(p_user uuid, p_audiences text[])
RETURNS TABLE (id uuid, title text, words text, link text, ends_at timestamptz, seen boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.id, a.title, a.words, a.link, a.ends_at, v.user_id IS NOT NULL
    FROM announcements a LEFT JOIN announcement_views v ON v.announcement_id = a.id AND v.user_id = p_user
   WHERE a.stopped_at IS NULL AND now() >= a.starts_at AND now() < a.ends_at
     AND a.audience = ANY (p_audiences) AND v.closed_at IS NULL
$$;
-- +goose StatementEnd

-- That a person saw it, or closed it. False when it is not showing to them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_announcement_seen(p_id uuid, p_user uuid, p_audiences text[], p_closed boolean) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM announcements a WHERE a.id = p_id AND a.stopped_at IS NULL AND now() >= a.starts_at AND now() < a.ends_at
                    AND a.audience = ANY (p_audiences)) THEN
    RETURN false;
  END IF;
  INSERT INTO announcement_views AS v (announcement_id, user_id, closed_at) VALUES (p_id, p_user, CASE WHEN p_closed THEN now() END)
    ON CONFLICT (announcement_id, user_id) DO UPDATE SET closed_at = COALESCE(v.closed_at, EXCLUDED.closed_at)
    WHERE v.closed_at IS NULL AND EXCLUDED.closed_at IS NOT NULL;
  RETURN true;
END $$;
-- +goose StatementEnd

-- Every one, the newest first, with how many saw it. A business is reached
-- once someone it is for saw it, wherever they did. Not counted: a person's
-- own money space, a field agent's workspace, and a white-label partner's
-- businesses, which are not shown it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_announcements()
RETURNS TABLE (id uuid, title text, words text, link text, audience text, starts_at timestamptz, ends_at timestamptz, asked_by text, approved_by text,
               posted_at timestamptz, stopped_at timestamptz, stopped_by text, stopped_why text, people bigint, closed bigint, reached bigint, businesses bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH biz AS MATERIALIZED (
    SELECT t.id FROM tenants t
     WHERE t.status = 'active' AND NOT EXISTS (SELECT 1 FROM money_spaces m WHERE m.tenant_id = t.id)
       AND NOT EXISTS (SELECT 1 FROM agents g WHERE g.workspace_id = t.id)
       AND NOT EXISTS (SELECT 1 FROM partners p JOIN embed_apps e ON e.tenant_id = p.tenant_id AND e.status = 'active' AND e.white_label
                        WHERE p.tenant_id = t.parent_id AND 'white_label' = ANY (p.capabilities)))
  SELECT a.id, a.title, a.words, a.link, a.audience, a.starts_at, a.ends_at, a.asked_by, a.approved_by, a.posted_at, a.stopped_at, a.stopped_by, a.stopped_why,
         (SELECT count(*) FROM announcement_views v WHERE v.announcement_id = a.id),
         (SELECT count(*) FROM announcement_views v WHERE v.announcement_id = a.id AND v.closed_at IS NOT NULL),
         (SELECT count(DISTINCT b.id) FROM announcement_views v JOIN memberships m ON m.user_id = v.user_id JOIN biz b ON b.id = m.tenant_id
           WHERE v.announcement_id = a.id AND (a.audience <> 'owners' OR m.role IN ('owner', 'admin'))),
         (SELECT count(*) FROM biz)
    FROM announcements a ORDER BY a.posted_at DESC LIMIT 100;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_announcement_post(p_title text, p_words text, p_link text, p_audience text, p_from timestamptz, p_until timestamptz, p_asked text, p_by text)
RETURNS uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO announcements (title, words, link, audience, starts_at, ends_at, asked_by, approved_by)
    VALUES (p_title, p_words, NULLIF(p_link, ''), p_audience, GREATEST(p_from, now()), p_until, p_asked, p_by) RETURNING announcements.id INTO v;
  RETURN v;
END $$;
-- +goose StatementEnd

-- The title of the one taken down; null when it was over or down already.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_announcement_stop(p_id uuid, p_why text, p_by text) RETURNS text
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v text;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE announcements a SET stopped_at = now(), stopped_by = p_by, stopped_why = left(btrim(p_why), 500)
    WHERE a.id = p_id AND a.stopped_at IS NULL AND a.ends_at > now() RETURNING a.title INTO v;
  RETURN v;
END $$;
-- +goose StatementEnd

-- A deleted account leaves nothing of what it saw.
-- +goose StatementBegin
CREATE FUNCTION taskiem_announcement_views_forget() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM announcement_views v WHERE v.user_id = NEW.id;
  RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_announcement(uuid, text[])', 'taskiem_announcement_seen(uuid, uuid, text[], boolean)', 'taskiem_ops_announcements()',
    'taskiem_ops_announcement_post(text, text, text, text, timestamptz, timestamptz, text, text)', 'taskiem_ops_announcement_stop(uuid, text, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
  ALTER FUNCTION taskiem_announcement_views_forget() OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_announcement_views_forget() FROM PUBLIC;
END $$;
-- +goose StatementEnd
CREATE TRIGGER announcement_views_forget AFTER UPDATE OF deleted_at ON users FOR EACH ROW WHEN (NEW.deleted_at IS NOT NULL) EXECUTE FUNCTION taskiem_announcement_views_forget();

-- +goose Down
DROP TRIGGER announcement_views_forget ON users;
DROP FUNCTION taskiem_announcement_views_forget();
DROP FUNCTION taskiem_ops_announcement_stop(uuid, text, text);
DROP FUNCTION taskiem_ops_announcement_post(text, text, text, text, timestamptz, timestamptz, text, text);
DROP FUNCTION taskiem_ops_announcements();
DROP FUNCTION taskiem_announcement_seen(uuid, uuid, text[], boolean);
DROP FUNCTION taskiem_announcement(uuid, text[]);
DROP TABLE announcement_views;
DROP TABLE announcements;
