-- What Taskiem's staff set for everyone (docs/operator-console.md#translations,
-- #ready-workflows, #terms-and-privacy): texts native speakers checked,
-- ready workflows taken down, and the terms and privacy notice by the day each
-- starts. Every process reads it every half minute (engine/content).
-- +goose Up
CREATE TABLE translation_loads (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  language   text NOT NULL CHECK (language IN ('pcm', 'yo', 'ha', 'ig')),
  reviewer   text NOT NULL CHECK (length(reviewer) BETWEEN 2 AND 100), -- the native speaker who checked it
  file_name  text NOT NULL CHECK (length(file_name) <= 200),
  loaded_by  text NOT NULL,
  loaded_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
  undone_at  timestamptz,
  undone_by  text,
  undone_why text CHECK (length(undone_why) BETWEEN 1 AND 500),
  CHECK (num_nonnulls(undone_at, undone_by, undone_why) IN (0, 3))
);
CREATE INDEX translation_loads_at ON translation_loads (loaded_at DESC);
CREATE TABLE translation_entries (
  load_id uuid NOT NULL REFERENCES translation_loads(id),
  id      text NOT NULL CHECK (length(id) BETWEEN 1 AND 120),
  text    text NOT NULL CHECK (length(text) BETWEEN 1 AND 5000),
  english text NOT NULL CHECK (length(english) <= 5000), -- what it was checked against
  better  boolean NOT NULL,                              -- the reviewer wrote it; else said the draft is right
  PRIMARY KEY (load_id, id)
);
CREATE TABLE hidden_templates (
  template_id text PRIMARY KEY CHECK (template_id ~ '^[a-z0-9][a-z0-9._-]{0,63}$'),
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  hidden_by   text NOT NULL,
  hidden_at   timestamptz NOT NULL DEFAULT now()
);
-- A text and the day it starts are one row: neither changes without the other.
CREATE TABLE legal_texts (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  document      text NOT NULL CHECK (document IN ('terms', 'privacy')),
  starts_on     date NOT NULL, -- in Lagos; also its version
  words         text NOT NULL CHECK (length(words) BETWEEN 1 AND 200000),
  asked_by      text NOT NULL,
  approved_by   text NOT NULL,
  published_at  timestamptz NOT NULL DEFAULT now(),
  withdrawn_at  timestamptz,
  withdrawn_by  text,
  withdrawn_why text CHECK (length(withdrawn_why) BETWEEN 1 AND 500),
  CHECK (num_nonnulls(withdrawn_at, withdrawn_by, withdrawn_why) IN (0, 3))
);
CREATE UNIQUE INDEX legal_texts_day ON legal_texts (document, starts_on) WHERE withdrawn_at IS NULL;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['translation_loads', 'translation_entries', 'hidden_templates', 'legal_texts'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY no_direct_access ON %I TO taskiem_app USING (false) WITH CHECK (false)', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
  END LOOP;
END $$;
-- +goose StatementEnd
GRANT SELECT, INSERT, UPDATE ON translation_loads, legal_texts TO taskiem_dispatch;
GRANT SELECT, INSERT ON translation_entries TO taskiem_dispatch;
GRANT SELECT, INSERT, DELETE ON hidden_templates TO taskiem_dispatch;

-- How often a ready workflow is used: which one a workflow was made from,
-- whether it is live, and how its runs end.
CREATE POLICY dispatch ON workflow_versions FOR SELECT TO taskiem_dispatch USING (true);
CREATE POLICY dispatch ON deployments FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, workflow_id, template_id, created_at) ON workflow_versions TO taskiem_dispatch;
GRANT SELECT (tenant_id, workflow_id, environment) ON deployments TO taskiem_dispatch;
CREATE INDEX workflow_versions_template ON workflow_versions (template_id, workflow_id) WHERE template_id IS NOT NULL;

-- What is set now. translations changes when the texts do.
-- +goose StatementBegin
CREATE FUNCTION taskiem_content()
RETURNS TABLE (translations text, hidden text[], terms text, privacy text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (SELECT count(*) || '/' || count(l.undone_at) || '/' || COALESCE(extract(epoch FROM max(greatest(l.loaded_at, l.undone_at)))::text, '') FROM translation_loads l),
         COALESCE((SELECT array_agg(h.template_id ORDER BY h.template_id) FROM hidden_templates h), '{}'),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'terms' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date),
         (SELECT max(x.starts_on)::text FROM legal_texts x WHERE x.document = 'privacy' AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date)
$$;
-- +goose StatementEnd

-- Each text as it was last checked, leaving out what was taken back.
-- +goose StatementBegin
CREATE FUNCTION taskiem_translations()
RETURNS TABLE (language text, id text, words text, english text, reviewer text, checked_on date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT ON (l.language, e.id) l.language, e.id, e.text, e.english, l.reviewer, (l.loaded_at AT TIME ZONE 'Africa/Lagos')::date
    FROM translation_entries e JOIN translation_loads l ON l.id = e.load_id
   WHERE l.undone_at IS NULL
   ORDER BY l.language, e.id, l.loaded_at DESC
$$;
-- +goose StatementEnd

-- The terms or the privacy notice in force on a day it started, or the one in
-- force now; and the days of every one that has been.
-- +goose StatementBegin
CREATE FUNCTION taskiem_legal_text(p_document text, p_version date)
RETURNS TABLE (version date, words text, versions date[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH known AS (
    SELECT x.starts_on, x.words FROM legal_texts x
     WHERE x.document = p_document AND x.withdrawn_at IS NULL AND x.starts_on <= (now() AT TIME ZONE 'Africa/Lagos')::date
  )
  SELECT k.starts_on, k.words, (SELECT array_agg(o.starts_on ORDER BY o.starts_on DESC) FROM known o)
    FROM known k WHERE k.starts_on = COALESCE(p_version, (SELECT max(o.starts_on) FROM known o))
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_translation_loads()
RETURNS TABLE (id uuid, language text, reviewer text, file_name text, loaded_by text, loaded_at timestamptz, agreed bigint, better bigint,
               undone_at timestamptz, undone_by text, undone_why text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT l.id, l.language, l.reviewer, l.file_name, l.loaded_by, l.loaded_at, count(*) FILTER (WHERE NOT e.better), count(*) FILTER (WHERE e.better),
         l.undone_at, l.undone_by, l.undone_why
    FROM translation_loads l JOIN translation_entries e ON e.load_id = l.id
   GROUP BY l.id ORDER BY l.loaded_at DESC LIMIT 200;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_translation_load(p_language text, p_reviewer text, p_file text, p_by text, p_rows jsonb)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO translation_loads (language, reviewer, file_name, loaded_by) VALUES (p_language, p_reviewer, left(p_file, 200), p_by) RETURNING translation_loads.id INTO v_id;
  INSERT INTO translation_entries (load_id, id, text, english, better)
  SELECT v_id, x.id, x.text, x.english, x.better FROM jsonb_to_recordset(p_rows) AS x(id text, text text, english text, better boolean);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'the sheet has nothing to load' USING ERRCODE = '55000';
  END IF;
  RETURN v_id;
END $$;
-- +goose StatementEnd

-- The language it was of; null when there is none to take back.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_translation_undo(p_id uuid, p_why text, p_by text)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_language text;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE translation_loads l SET undone_at = clock_timestamp(), undone_by = p_by, undone_why = p_why
   WHERE l.id = p_id AND l.undone_at IS NULL RETURNING l.language INTO v_language;
  RETURN v_language;
END $$;
-- +goose StatementEnd

-- Workflows made from each ready one: how many are live, how many businesses
-- have one, how many were made in 30 days, and how a week's runs of the live ones
-- ended.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_template_use()
RETURNS TABLE (template_id text, workflows bigint, live bigint, businesses bigint, lately bigint, runs bigint, failed bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH made AS (
    SELECT v.template_id AS tpl, v.tenant_id, v.workflow_id, min(v.created_at) AS at
      FROM workflow_versions v WHERE v.template_id IS NOT NULL GROUP BY 1, 2, 3
  ), each AS (
    SELECT m.*, EXISTS (SELECT 1 FROM deployments d WHERE d.tenant_id = m.tenant_id AND d.workflow_id = m.workflow_id AND d.environment = 'prod') AS is_live,
           r.n, r.bad
      FROM made m CROSS JOIN LATERAL (
        SELECT count(*) AS n, count(*) FILTER (WHERE x.status = 'failed') AS bad FROM runs x
         WHERE x.tenant_id = m.tenant_id AND x.workflow_id = m.workflow_id AND x.started_at > now() - interval '7 days') r
  )
  SELECT e.tpl, count(*), count(*) FILTER (WHERE e.is_live), count(DISTINCT e.tenant_id), count(*) FILTER (WHERE e.at > now() - interval '30 days'),
         COALESCE(sum(e.n) FILTER (WHERE e.is_live), 0)::bigint, COALESCE(sum(e.bad) FILTER (WHERE e.is_live), 0)::bigint
    FROM each e GROUP BY 1;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_templates_hidden()
RETURNS TABLE (template_id text, reason text, hidden_by text, hidden_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT h.template_id, h.reason, h.hidden_by, h.hidden_at FROM hidden_templates h;
END $$;
-- +goose StatementEnd

-- Whether it changed anything.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_template_set(p_template text, p_hidden boolean, p_reason text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_hidden THEN
    INSERT INTO hidden_templates (template_id, reason, hidden_by) VALUES (p_template, p_reason, p_by) ON CONFLICT DO NOTHING;
  ELSE
    DELETE FROM hidden_templates h WHERE h.template_id = p_template;
  END IF;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_legal_texts()
RETURNS TABLE (id uuid, document text, starts_on date, words text, asked_by text, approved_by text, published_at timestamptz,
               withdrawn_at timestamptz, withdrawn_by text, withdrawn_why text, people bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT x.id, x.document, x.starts_on, x.words, x.asked_by, x.approved_by, x.published_at, x.withdrawn_at, x.withdrawn_by, x.withdrawn_why,
         (SELECT count(DISTINCT a.user_id) FROM terms_acceptances a WHERE a.document = x.document AND a.version = x.starts_on::text)
    FROM legal_texts x ORDER BY x.starts_on DESC, x.published_at DESC;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_legal_publish(p_document text, p_starts date, p_words text, p_asked text, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO legal_texts (document, starts_on, words, asked_by, approved_by) VALUES (p_document, p_starts, p_words, p_asked, p_by) RETURNING legal_texts.id INTO v_id;
  RETURN v_id;
END $$;
-- +goose StatementEnd

-- Only before its day: people may have agreed to one that started.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_legal_withdraw(p_id uuid, p_why text, p_by text)
RETURNS TABLE (document text, starts_on date) LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  UPDATE legal_texts x SET withdrawn_at = now(), withdrawn_by = p_by, withdrawn_why = p_why
   WHERE x.id = p_id AND x.withdrawn_at IS NULL AND x.starts_on > (now() AT TIME ZONE 'Africa/Lagos')::date
  RETURNING x.document, x.starts_on;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_content()', 'taskiem_translations()', 'taskiem_legal_text(text, date)', 'taskiem_ops_translation_loads()',
    'taskiem_ops_translation_load(text, text, text, text, jsonb)', 'taskiem_ops_translation_undo(uuid, text, text)', 'taskiem_ops_template_use()',
    'taskiem_ops_templates_hidden()', 'taskiem_ops_template_set(text, boolean, text, text)', 'taskiem_ops_legal_texts()',
    'taskiem_ops_legal_publish(text, date, text, text, text)', 'taskiem_ops_legal_withdraw(uuid, text, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
-- The public pages say a few of these texts to customers.
GRANT EXECUTE ON FUNCTION taskiem_content(), taskiem_translations() TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_ops_legal_withdraw(uuid, text, text);
DROP FUNCTION taskiem_ops_legal_publish(text, date, text, text, text);
DROP FUNCTION taskiem_ops_legal_texts();
DROP FUNCTION taskiem_ops_template_set(text, boolean, text, text);
DROP FUNCTION taskiem_ops_templates_hidden();
DROP FUNCTION taskiem_ops_template_use();
DROP FUNCTION taskiem_ops_translation_undo(uuid, text, text);
DROP FUNCTION taskiem_ops_translation_load(text, text, text, text, jsonb);
DROP FUNCTION taskiem_ops_translation_loads();
DROP FUNCTION taskiem_legal_text(text, date);
DROP FUNCTION taskiem_translations();
DROP FUNCTION taskiem_content();
DROP INDEX workflow_versions_template;
REVOKE SELECT (tenant_id, workflow_id, environment) ON deployments FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, workflow_id, template_id, created_at) ON workflow_versions FROM taskiem_dispatch;
DROP POLICY dispatch ON deployments;
DROP POLICY dispatch ON workflow_versions;
DROP TABLE legal_texts;
DROP TABLE hidden_templates;
DROP TABLE translation_entries;
DROP TABLE translation_loads;
