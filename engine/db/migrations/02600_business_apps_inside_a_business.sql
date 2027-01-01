-- Business apps, inside a business (docs/spec/business-apps.md §14.6;
-- docs/contracts/app-v1.md, "Businesses can use it too"): a business adds
-- another company's app to its own Taskiem chat, and its owner chooses which
-- of its people use it.
--
-- * person_id, of an app added and of what was asked and paid in it, is who
--   the company's customer is: a person's id or, when for_business, the
--   business's own. One account with the company, the business's, whoever of
--   its people asks; so nobody's own account is ever touched, and there is no
--   made-up person who could sign in. It no longer points at users for that,
--   and a person who deletes their account is taken out of these by
--   taskiem_person_apps_forget, as before.
-- * app_requests.asked_by: who of the business asked. Their name is all the
--   company is told of them.
-- * business_app_people: who of a business may use an app, and who of them may
--   use what needs the company's own PIN. Its owners always may. Someone who
--   leaves the business is out at once: only a member is ever looked up here.

-- +goose Up
ALTER TABLE person_apps DROP CONSTRAINT person_apps_person_id_fkey;
ALTER TABLE app_customers DROP CONSTRAINT app_customers_person_id_fkey;
ALTER TABLE app_requests DROP CONSTRAINT app_requests_person_id_fkey;
ALTER TABLE app_payments DROP CONSTRAINT app_payments_person_id_fkey;
ALTER TABLE app_agreements DROP CONSTRAINT app_agreements_person_id_fkey;
ALTER TABLE app_agreement_payments DROP CONSTRAINT app_agreement_payments_person_id_fkey;
ALTER TABLE person_apps ADD COLUMN for_business boolean NOT NULL DEFAULT false;
ALTER TABLE app_customers ADD COLUMN for_business boolean NOT NULL DEFAULT false;
ALTER TABLE app_requests ADD COLUMN asked_by uuid REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX app_requests_asked_by ON app_requests (asked_by) WHERE asked_by IS NOT NULL;
GRANT SELECT (for_business) ON person_apps TO taskiem_dispatch;

CREATE TABLE business_app_people (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  app_id     uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  -- They may use what needs the company's own PIN too.
  pin        boolean NOT NULL DEFAULT false,
  added_by   text NOT NULL,
  added_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, app_id, user_id)
);
CREATE INDEX business_app_people_app ON business_app_people (app_id);
CREATE INDEX business_app_people_user ON business_app_people (user_id);
ALTER TABLE business_app_people ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_app_people FORCE ROW LEVEL SECURITY;
REVOKE ALL ON business_app_people FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON business_app_people TO taskiem_app;
GRANT SELECT, DELETE ON business_app_people TO taskiem_closing;
CREATE POLICY tenant_isolation ON business_app_people TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY closing ON business_app_people TO taskiem_closing USING (true);

-- Who of a business agreed to a repeated payment: payments of it are made as them.
ALTER TABLE app_agreements ADD COLUMN agreed_by uuid REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX app_agreements_agreed_by ON app_agreements (agreed_by) WHERE agreed_by IS NOT NULL;

-- Someone who leaves the business uses its apps no more, and not again by
-- coming back: an owner chooses them anew.
-- +goose StatementBegin
CREATE FUNCTION business_app_people_left() RETURNS trigger LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = OLD.tenant_id AND m.user_id = OLD.user_id) THEN
    DELETE FROM business_app_people b WHERE b.tenant_id = OLD.tenant_id AND b.user_id = OLD.user_id;
  END IF;
  RETURN NULL;
END
$$;
CREATE OR REPLACE FUNCTION taskiem_app_request_space(p_tenant uuid, p_request uuid) RETURNS uuid
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business answers its own requests only' USING ERRCODE = '42501';
  END IF;
  RETURN (SELECT CASE WHEN p.for_business THEN p.person_id ELSE m.tenant_id END FROM app_requests r
            JOIN person_apps p ON p.person_id = r.person_id AND p.tenant_id = r.tenant_id
            LEFT JOIN money_spaces m ON m.user_id = r.person_id
           WHERE (p.for_business OR m.tenant_id IS NOT NULL) AND r.id = p_request AND r.tenant_id = p_tenant LIMIT 1);
END
$$;

CREATE OR REPLACE FUNCTION taskiem_app_tell_to(p_tenant uuid, p_customer text) RETURNS TABLE (person_id uuid, space_id uuid, messages boolean, offers boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business writes to its own app''s people only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY SELECT p.person_id, CASE WHEN p.for_business THEN p.person_id ELSE m.tenant_id END, p.reminders, p.offers FROM app_customers c
     JOIN person_apps p ON p.person_id = c.person_id AND p.tenant_id = c.tenant_id
     LEFT JOIN money_spaces m ON m.user_id = c.person_id
    WHERE (p.for_business OR m.tenant_id IS NOT NULL) AND c.tenant_id = p_tenant AND c.customer_id = p_customer AND c.removed_at IS NULL LIMIT 1;
END
$$;

CREATE OR REPLACE FUNCTION taskiem_app_closings(p_today date, p_limit int) RETURNS TABLE (tenant_id uuid, customer_id text, person_id uuid, space_id uuid, closes_on date, told text, was text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH due AS (
    SELECT c.tenant_id, c.customer_id, c.person_id, a.closes_on, a.closes_on::text || CASE WHEN a.closes_on <= p_today + 7 THEN '/2' ELSE '/1' END AS told, c.closing_told AS was
      FROM business_apps a JOIN app_customers c ON c.tenant_id = a.tenant_id AND c.removed_at IS NULL
     WHERE a.closes_on >= p_today AND a.status IN ('live', 'paused') AND a.stopped_at IS NULL
    UNION ALL
    SELECT c.tenant_id, c.customer_id, c.person_id, NULL, NULL, c.closing_told
      FROM app_customers c JOIN business_apps a ON a.tenant_id = c.tenant_id AND a.closes_on IS NULL AND a.status IN ('live', 'paused') AND a.stopped_at IS NULL
     WHERE c.closing_told IS NOT NULL AND c.removed_at IS NULL
    UNION ALL
    SELECT c.tenant_id, c.customer_id, c.person_id, a.closes_on, 'closed', c.closing_told
      FROM business_apps a JOIN app_customers c ON c.tenant_id = a.tenant_id AND c.removed_at IS NULL
     WHERE a.closed_now_at > now() - interval '30 days' AND a.status = 'closed' AND a.stopped_at IS NULL)
  SELECT d.tenant_id, d.customer_id, d.person_id, CASE WHEN p.for_business THEN p.person_id ELSE m.tenant_id END, d.closes_on, d.told, d.was
    FROM due d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
    JOIN person_apps p ON p.person_id = d.person_id AND p.tenant_id = d.tenant_id
    LEFT JOIN money_spaces m ON m.user_id = d.person_id
   WHERE (p.for_business OR m.tenant_id IS NOT NULL) AND d.was IS DISTINCT FROM d.told
   ORDER BY random()
   LIMIT least(greatest(p_limit, 1), 500)
$$;

-- What a business paid in an app is settled as what a person did.
CREATE OR REPLACE FUNCTION taskiem_you_pays_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id, m.user_id FROM you_pays y LEFT JOIN money_spaces m ON m.tenant_id = y.tenant_id
   WHERE (m.tenant_id IS NOT NULL OR y.target LIKE 'app:%') AND y.next_at <= now()
     AND (y.state = 'paid' AND y.settled_at IS NULL OR y.state = 'ended' AND y.outcome = 'marked' AND y.undone_at IS NULL)
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;

-- An app for businesses only is not one a person finds.
CREATE OR REPLACE FUNCTION taskiem_apps_listed() RETURNS bigint
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FROM app_listings l
    JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.closes_on IS NULL
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = a.live_version AND COALESCE(v.document -> 'for' ? 'people', true)
   WHERE l.wanted AND l.live IS NOT NULL
$$;

CREATE OR REPLACE FUNCTION taskiem_apps_discover(p_person uuid, p_words text, p_kind text, p_reporter bytea, p_limit int, p_offset int)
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
     WHERE l.wanted AND l.live IS NOT NULL AND COALESCE(v.document -> 'for' ? 'people', true) AND (COALESCE(p_kind, '') = '' OR l.live ->> 'kind' = p_kind)
       AND NOT EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'app' AND r.tenant_id = l.tenant_id AND r.ip_hash = p_reporter)) x
   WHERE v_q IS NULL AND v_all OR x.words @@ v_q
   ORDER BY CASE WHEN v_q IS NOT NULL THEN ts_rank(x.words, v_q) END DESC NULLS LAST, x.added DESC, x.known DESC, x.people DESC, lower(x.name), x.handle
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 20), 1), 51) OFFSET LEAST(GREATEST(COALESCE(p_offset, 0), 0), 500);
END
$$;

CREATE OR REPLACE FUNCTION taskiem_app_offered(p_person uuid, p_tenant uuid) RETURNS TABLE (handle text, name text, about text, added boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'an app is offered to the person signed in' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT v.document ->> 'handle', v.document ->> 'name', v.document ->> 'about', EXISTS (SELECT 1 FROM person_apps p WHERE p.person_id = p_person AND p.tenant_id = a.tenant_id)
    FROM business_apps a JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, p_person)
   WHERE a.tenant_id = p_tenant AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.in_chats AND a.closes_on IS NULL
     AND COALESCE(v.document -> 'for' ? 'people', true);
END
$$;
-- +goose StatementEnd
CREATE TRIGGER business_app_people_left AFTER DELETE ON memberships FOR EACH ROW EXECUTE FUNCTION business_app_people_left();

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_offered(p_person uuid, p_tenant uuid) RETURNS TABLE (handle text, name text, about text, added boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'an app is offered to the person signed in' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT v.document ->> 'handle', v.document ->> 'name', v.document ->> 'about', EXISTS (SELECT 1 FROM person_apps p WHERE p.person_id = p_person AND p.tenant_id = a.tenant_id)
    FROM business_apps a JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, p_person)
   WHERE a.tenant_id = p_tenant AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.in_chats AND a.closes_on IS NULL;
END
$$;

CREATE OR REPLACE FUNCTION taskiem_apps_listed() RETURNS bigint
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FROM app_listings l
    JOIN business_apps a ON a.tenant_id = l.tenant_id AND a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND a.closes_on IS NULL
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' AND t.kind = 'business'
   WHERE l.wanted AND l.live IS NOT NULL
$$;

CREATE OR REPLACE FUNCTION taskiem_apps_discover(p_person uuid, p_words text, p_kind text, p_reporter bytea, p_limit int, p_offset int)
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

CREATE OR REPLACE FUNCTION taskiem_app_request_space(p_tenant uuid, p_request uuid) RETURNS uuid
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business answers its own requests only' USING ERRCODE = '42501';
  END IF;
  RETURN (SELECT m.tenant_id FROM app_requests r
            JOIN person_apps p ON p.person_id = r.person_id AND p.tenant_id = r.tenant_id
            JOIN money_spaces m ON m.user_id = r.person_id
           WHERE r.id = p_request AND r.tenant_id = p_tenant LIMIT 1);
END
$$;

CREATE OR REPLACE FUNCTION taskiem_app_tell_to(p_tenant uuid, p_customer text) RETURNS TABLE (person_id uuid, space_id uuid, messages boolean, offers boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business writes to its own app''s people only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY SELECT p.person_id, m.tenant_id, p.reminders, p.offers FROM app_customers c
     JOIN person_apps p ON p.person_id = c.person_id AND p.tenant_id = c.tenant_id
     JOIN money_spaces m ON m.user_id = c.person_id
    WHERE c.tenant_id = p_tenant AND c.customer_id = p_customer AND c.removed_at IS NULL LIMIT 1;
END
$$;

CREATE OR REPLACE FUNCTION taskiem_app_closings(p_today date, p_limit int) RETURNS TABLE (tenant_id uuid, customer_id text, person_id uuid, space_id uuid, closes_on date, told text, was text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH due AS (
    SELECT c.tenant_id, c.customer_id, c.person_id, a.closes_on, a.closes_on::text || CASE WHEN a.closes_on <= p_today + 7 THEN '/2' ELSE '/1' END AS told, c.closing_told AS was
      FROM business_apps a JOIN app_customers c ON c.tenant_id = a.tenant_id AND c.removed_at IS NULL
     WHERE a.closes_on >= p_today AND a.status IN ('live', 'paused') AND a.stopped_at IS NULL
    UNION ALL
    SELECT c.tenant_id, c.customer_id, c.person_id, NULL, NULL, c.closing_told
      FROM app_customers c JOIN business_apps a ON a.tenant_id = c.tenant_id AND a.closes_on IS NULL AND a.status IN ('live', 'paused') AND a.stopped_at IS NULL
     WHERE c.closing_told IS NOT NULL AND c.removed_at IS NULL
    UNION ALL
    SELECT c.tenant_id, c.customer_id, c.person_id, a.closes_on, 'closed', c.closing_told
      FROM business_apps a JOIN app_customers c ON c.tenant_id = a.tenant_id AND c.removed_at IS NULL
     WHERE a.closed_now_at > now() - interval '30 days' AND a.status = 'closed' AND a.stopped_at IS NULL)
  SELECT d.tenant_id, d.customer_id, d.person_id, m.tenant_id, d.closes_on, d.told, d.was
    FROM due d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
    JOIN person_apps p ON p.person_id = d.person_id AND p.tenant_id = d.tenant_id
    JOIN money_spaces m ON m.user_id = d.person_id
   WHERE d.was IS DISTINCT FROM d.told
   ORDER BY random()
   LIMIT least(greatest(p_limit, 1), 500)
$$;

CREATE OR REPLACE FUNCTION taskiem_you_pays_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id, m.user_id FROM you_pays y JOIN money_spaces m ON m.tenant_id = y.tenant_id
   WHERE y.next_at <= now()
     AND (y.state = 'paid' AND y.settled_at IS NULL OR y.state = 'ended' AND y.outcome = 'marked' AND y.undone_at IS NULL)
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
DROP TRIGGER business_app_people_left ON memberships;
DROP FUNCTION business_app_people_left();
DROP TABLE business_app_people;
-- A business's apps go: nothing before this knows whose they are.
UPDATE app_agreement_payments x SET person_id = NULL WHERE x.person_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
UPDATE app_agreements x SET person_id = NULL WHERE x.person_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
UPDATE app_payments x SET person_id = NULL WHERE x.person_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
UPDATE app_requests x SET person_id = NULL WHERE x.person_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
DELETE FROM app_customers x WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
DELETE FROM person_apps x WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = x.person_id);
ALTER TABLE app_requests DROP COLUMN asked_by;
ALTER TABLE app_agreements DROP COLUMN agreed_by;
ALTER TABLE person_apps DROP COLUMN for_business;
ALTER TABLE app_customers DROP COLUMN for_business;
ALTER TABLE person_apps ADD CONSTRAINT person_apps_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE app_customers ADD CONSTRAINT app_customers_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE app_requests ADD CONSTRAINT app_requests_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE app_payments ADD CONSTRAINT app_payments_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE app_agreements ADD CONSTRAINT app_agreements_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE app_agreement_payments ADD CONSTRAINT app_agreement_payments_person_id_fkey FOREIGN KEY (person_id) REFERENCES users(id) ON DELETE SET NULL;
