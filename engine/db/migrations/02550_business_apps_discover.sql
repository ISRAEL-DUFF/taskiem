-- Business apps in Discover (docs/spec/business-apps.md, phase A5).
--
-- * app_listings: how a business's app is put in Discover: whether it wants
--   to be there, what it says (the business's own words), and what people
--   see (live), which only Taskiem's people set, once they looked at what
--   was sent.
-- * An app is listed while its business wants it, a listing of it is live,
--   and the app answers: not paused, closed, closing or stopped.
-- * No place in it can be paid for: the person's own first, then of
--   businesses they know, then what the most people use.

-- +goose Up
CREATE TABLE app_listings (
  tenant_id     uuid PRIMARY KEY REFERENCES tenants(id),
  wanted        boolean NOT NULL DEFAULT false,
  -- What the business is writing: {kind, line, words, shown}.
  draft         jsonb NOT NULL DEFAULT '{}' CHECK (pg_column_size(draft) <= 8192),
  -- What its system answered a customer who is nobody, to choose from.
  examples      jsonb NOT NULL DEFAULT '[]' CHECK (pg_column_size(examples) <= 131072),
  -- What was sent to be looked at, and which sending it was.
  sent          jsonb CHECK (pg_column_size(sent) <= 131072),
  sent_rev      int NOT NULL DEFAULT 0,
  sent_at       timestamptz,
  sent_by       text,
  -- What people see.
  live          jsonb CHECK (pg_column_size(live) <= 131072),
  live_at       timestamptz,
  -- What Taskiem's people last said: why not, or why it was taken out.
  decided_by    text,
  decided_at    timestamptz,
  decided_note  text CHECK (char_length(decided_note) <= 500),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  updated_by    text NOT NULL DEFAULT ''
);
CREATE INDEX app_listings_sent ON app_listings (sent_at) WHERE sent IS NOT NULL;

ALTER TABLE app_listings ENABLE ROW LEVEL SECURITY;
ALTER TABLE app_listings FORCE ROW LEVEL SECURITY;
REVOKE ALL ON app_listings FROM PUBLIC;
CREATE POLICY dispatch ON app_listings TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY tenant_isolation ON app_listings TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY closing ON app_listings TO taskiem_closing USING (true);
GRANT SELECT, DELETE ON app_listings TO taskiem_closing;
-- The business's role writes everything but what people see.
GRANT SELECT, DELETE ON app_listings TO taskiem_app;
GRANT INSERT (tenant_id, wanted, draft, examples, sent, sent_rev, sent_at, sent_by, updated_at, updated_by),
      UPDATE (wanted, draft, examples, sent, sent_rev, sent_at, sent_by, updated_at, updated_by) ON app_listings TO taskiem_app;
GRANT SELECT (tenant_id, wanted, sent, sent_rev, sent_at, sent_by, live, live_at),
      UPDATE (sent, live, live_at, decided_by, decided_at, decided_note) ON app_listings TO taskiem_dispatch;

-- +goose StatementBegin
-- How many apps are in Discover: it shows them from a number on.
CREATE FUNCTION taskiem_apps_listed() RETURNS bigint
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FROM app_listings l
    JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.closes_on IS NULL
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' AND t.kind = 'business'
   WHERE l.wanted AND l.live IS NOT NULL
$$;

-- The apps in Discover for the person in scope: with words, those that have
-- every one of them; of a kind; never one they reported (p_reporter).
CREATE FUNCTION taskiem_apps_discover(p_person uuid, p_words text, p_kind text, p_reporter bytea, p_limit int, p_offset int)
RETURNS TABLE (handle text, name text, line text, colour text, company text, kind text, added boolean, known boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_terms text[];
  v_q tsquery;
  -- Words that say nothing about an app.
  v_less CONSTANT text[] := ARRAY['in', 'at', 'the', 'for', 'of', 'and', 'near', 'me', 'who', 'find', 'an', 'to', 'my', 'app', 'apps'];
  v_all boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'apps are found by the person signed in' USING ERRCODE = '42501';
  END IF;
  SELECT array_agg(DISTINCT '(' || quote_literal(w) || ':*' || CASE WHEN length(w) > 3 AND w ~ '[^s]s$' THEN ' | ' || quote_literal(left(w, -1)) || ':*' ELSE '' END || ')') INTO v_terms
    FROM regexp_split_to_table(lower(left(COALESCE(p_words, ''), 100)), '[^[:alnum:]]+') w
   WHERE length(w) >= 2 AND w <> ALL (v_less);
  -- "find my app" names none, so it is shown what there is, as no words are.
  v_all := btrim(COALESCE(p_words, '')) = '' OR v_terms IS NULL AND EXISTS (
    SELECT 1 FROM regexp_split_to_table(lower(left(p_words, 100)), '[^[:alnum:]]+') w WHERE w = ANY (v_less));
  IF v_terms IS NOT NULL THEN
    v_q := to_tsquery('simple', array_to_string(v_terms[1:8], ' & '));
  END IF;
  RETURN QUERY
  SELECT x.handle, x.name, x.line, x.colour, x.company, x.kind, x.added, x.known FROM (
    SELECT v.document ->> 'handle' AS handle, v.document ->> 'name' AS name, l.live ->> 'line' AS line, COALESCE(v.document ->> 'colour', '') AS colour,
           COALESCE(a.checked_as, t.name) AS company, l.live ->> 'kind' AS kind, a.tenant_id,
           EXISTS (SELECT 1 FROM person_apps p WHERE p.person_id = p_person AND p.tenant_id = a.tenant_id) AS added,
           EXISTS (SELECT 1 FROM customer_conversations c WHERE c.tenant_id = a.tenant_id AND c.person_id = p_person AND c.line = 'app')
             OR EXISTS (SELECT 1 FROM storefront_orders o WHERE o.person_id = p_person AND o.tenant_id = a.tenant_id) AS known,
           (SELECT count(*) FROM app_customers k WHERE k.tenant_id = a.tenant_id AND k.removed_at IS NULL) AS people,
           setweight(to_tsvector('simple', concat_ws(' ', v.document ->> 'handle', v.document ->> 'name')), 'A')
             || setweight(to_tsvector('simple', concat_ws(' ', l.live ->> 'line', l.live ->> 'kind', (SELECT string_agg(w, ' ') FROM jsonb_array_elements_text(l.live -> 'words') w))), 'B')
             || setweight(to_tsvector('simple', concat_ws(' ', a.checked_as, t.name,
                  (SELECT string_agg(concat_ws(' ', c ->> 'title', c ->> 'about'), ' ') FROM jsonb_array_elements(v.document -> 'commands') c))), 'C') AS words
      FROM app_listings l
      JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.closes_on IS NULL
      JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' AND t.kind = 'business'
      JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = a.live_version
     WHERE l.wanted AND l.live IS NOT NULL AND (COALESCE(p_kind, '') = '' OR l.live ->> 'kind' = p_kind)
       AND NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'app' AND r.tenant_id = l.tenant_id AND r.ip_hash = p_reporter)) x
   WHERE v_q IS NULL AND v_all OR x.words @@ v_q
   ORDER BY CASE WHEN v_q IS NOT NULL THEN ts_rank(x.words, v_q) END DESC NULLS LAST, x.added DESC, x.known DESC, x.people DESC, lower(x.name), x.handle
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 20), 1), 51) OFFSET LEAST(GREATEST(COALESCE(p_offset, 0), 0), 500);
END
$$;

-- What Discover shows of one app, by its business; nothing when it is not in it.
CREATE FUNCTION taskiem_app_listing(p_tenant uuid) RETURNS jsonb
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT l.live FROM app_listings l
    JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.closes_on IS NULL
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' AND t.kind = 'business'
   WHERE l.tenant_id = p_tenant AND l.wanted AND l.live IS NOT NULL
$$;

-- Taskiem's people: the listings that wait to be looked at, or all sent or live.
CREATE FUNCTION taskiem_ops_app_listings(p_waiting boolean)
RETURNS TABLE (tenant_id uuid, business text, checked_as text, handle text, name text, colour text, wanted boolean, sent jsonb, sent_rev int, sent_at timestamptz, sent_by text, live jsonb, live_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people see every listing' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT l.tenant_id, t.name, a.checked_as, v.document ->> 'handle', v.document ->> 'name', COALESCE(v.document ->> 'colour', ''), l.wanted, l.sent, l.sent_rev, l.sent_at, l.sent_by, l.live, l.live_at
    FROM app_listings l
    JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status <> 'closed'
    JOIN tenants t ON t.id = l.tenant_id
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = a.live_version
   WHERE CASE WHEN p_waiting THEN l.wanted AND l.sent IS NOT NULL ELSE l.sent IS NOT NULL OR l.live IS NOT NULL END
   ORDER BY (l.wanted AND l.sent IS NOT NULL) DESC, l.sent_at NULLS LAST, l.live_at DESC
   LIMIT 200;
END
$$;

-- Taskiem's people put what was sent in Discover (approve), say what it
-- needs (refuse), or take it out (remove): only in an operators'
-- transaction widened to the business. false: it is not what waits now.
CREATE FUNCTION taskiem_app_listing_decide(p_tenant uuid, p_action text, p_rev int, p_words text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people decide a listing' USING ERRCODE = '42501';
  END IF;
  IF COALESCE(p_by, '') = '' OR p_action IN ('refuse', 'remove') AND COALESCE(btrim(p_words), '') = '' THEN
    RAISE EXCEPTION 'who, and in what words' USING ERRCODE = '22023';
  END IF;
  CASE p_action
    WHEN 'approve' THEN UPDATE app_listings SET live = sent, live_at = now(), sent = NULL, decided_by = p_by, decided_at = now(), decided_note = NULL
      WHERE tenant_id = p_tenant AND wanted AND sent IS NOT NULL AND sent_rev = p_rev;
    WHEN 'refuse' THEN UPDATE app_listings SET sent = NULL, decided_by = p_by, decided_at = now(), decided_note = left(btrim(p_words), 500)
      WHERE tenant_id = p_tenant AND sent IS NOT NULL AND sent_rev = p_rev;
    WHEN 'remove' THEN UPDATE app_listings SET live = NULL, live_at = NULL, sent = NULL, decided_by = p_by, decided_at = now(), decided_note = left(btrim(p_words), 500)
      WHERE tenant_id = p_tenant AND live IS NOT NULL;
    ELSE RAISE EXCEPTION 'no such action %', p_action USING ERRCODE = '22023';
  END CASE;
  RETURN FOUND;
END
$$;

DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_apps_listed()', 'taskiem_apps_discover(uuid, text, text, bytea, int, int)', 'taskiem_app_listing(uuid)', 'taskiem_ops_app_listings(boolean)',
    'taskiem_app_listing_decide(uuid, text, int, text, text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_app_listing_decide(uuid, text, int, text, text);
DROP FUNCTION taskiem_ops_app_listings(boolean);
DROP FUNCTION taskiem_app_listing(uuid);
DROP FUNCTION taskiem_apps_discover(uuid, text, text, bytea, int, int);
DROP FUNCTION taskiem_apps_listed();
DROP TABLE app_listings;
