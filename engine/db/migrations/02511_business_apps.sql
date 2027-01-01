-- Business apps, the socket (docs/spec/business-apps.md, phase A1;
-- decision 0101; docs/contracts/app-v1.md): a company's /name in people's
-- own Taskiem chat, answered by the company's own system or its workflows.
--
-- What is not here, on purpose: a balance, an account, a loan, a group, a
-- booking. Those are the company's, in its system; Taskiem keeps the name,
-- the line to that system, who added the app, and that something was asked.
--
-- * business_apps: a business's app: the draft it edits, how it stands, and
--   Taskiem's check of who the company is (checked_*, stopped_*), which
--   the business's own role may not write: only taskiem_app_moderate, in an
--   operators' transaction, does.
-- * business_app_versions: every document published, the web hosts the
--   company had proved then, and why one waits for Taskiem's people.
-- * app_connections: the sealed keys requests are signed with (two while one
--   is being changed) and how the company's system is doing.
-- * app_handles: the word an app answers to, one owner on all of Taskiem,
--   compared after folding; kept 12 months after it is let go. Reached only
--   through its definers: a business learns that a word is taken, not whose.
-- * person_apps: the apps a person added, what each may see, and the words
--   they agreed to: the person's own rows.
-- * app_customers: the person as the company knows them (cus_…, another at
--   every company), and the last home card, sealed, for 7 days.
-- * app_requests: each thing asked: that it was, for good; what was sent and
--   answered, sealed under the customer's own key, for 7 days.
-- * chat_history gains the kind app: a card of an app's in the Taskiem chat.
-- * The app door, taskiem_app_enter: as the customer door, a person's way
--   into one business, for its app alone: only while the app may be used
--   and, but for adding it, only when the person added it.

-- +goose Up
CREATE TABLE business_apps (
  tenant_id     uuid PRIMARY KEY REFERENCES tenants(id),
  draft         jsonb NOT NULL CHECK (pg_column_size(draft) <= 131072),
  draft_rev     int NOT NULL DEFAULT 1,
  -- draft: never live. live: its live version answers. paused: by the
  -- business. closed: by the business, for good (its word is kept).
  status        text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'live', 'paused', 'closed')),
  live_version  int,
  live_at       timestamptz,
  -- Taskiem's check of who the company is, and Taskiem's stop.
  checked_at    timestamptz,
  checked_by    text,
  checked_as    text CHECK (char_length(checked_as) BETWEEN 1 AND 200),
  stopped_at    timestamptz,
  stopped_by    text,
  stopped_note  text CHECK (char_length(stopped_note) BETWEEN 1 AND 500),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  updated_by    text NOT NULL DEFAULT ''
);

CREATE TABLE business_app_versions (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  version       int NOT NULL CHECK (version > 0),
  document      jsonb NOT NULL,
  -- The web hosts proved when it was published: where a button may lead.
  links         text[] NOT NULL DEFAULT '{}',
  -- waiting: for Taskiem's people, for the reasons in why.
  state         text NOT NULL CHECK (state IN ('waiting', 'live', 'refused', 'past', 'withdrawn')),
  why           text[] NOT NULL DEFAULT '{}',
  tried         jsonb NOT NULL DEFAULT '[]',
  published_by  text NOT NULL,
  published_at  timestamptz NOT NULL DEFAULT now(),
  decided_by    text,
  decided_at    timestamptz,
  decided_note  text CHECK (char_length(decided_note) <= 500),
  PRIMARY KEY (tenant_id, version)
);
CREATE UNIQUE INDEX business_app_versions_waiting ON business_app_versions (tenant_id) WHERE state = 'waiting';
CREATE UNIQUE INDEX business_app_versions_live ON business_app_versions (tenant_id) WHERE state = 'live';

CREATE TABLE app_connections (
  tenant_id     uuid PRIMARY KEY REFERENCES tenants(id),
  key_sealed    text NOT NULL,
  key_kms       text NOT NULL,
  key_hint      text NOT NULL CHECK (char_length(key_hint) <= 12),
  key_at        timestamptz NOT NULL DEFAULT now(),
  -- The key it is being changed to: both sign until the old one is let go.
  next_sealed   text,
  next_kms      text,
  next_hint     text CHECK (char_length(next_hint) <= 12),
  next_at       timestamptz,
  -- How the live address is doing: failures in a row, and when it is asked
  -- again (once a minute past five).
  fails         int NOT NULL DEFAULT 0,
  failing_since timestamptz,
  ask_after     timestamptz,
  last_ok_at    timestamptz,
  last_trouble  text CHECK (char_length(last_trouble) <= 300),
  told_at       timestamptz,
  CHECK ((next_sealed IS NULL) = (next_kms IS NULL))
);

CREATE TABLE app_handles (
  fold          text PRIMARY KEY CHECK (char_length(fold) BETWEEN 1 AND 20),
  handle        text NOT NULL UNIQUE CHECK (handle ~ '^[a-z][a-z0-9]{2,19}$'),
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  claimed_at    timestamptz NOT NULL DEFAULT now(),
  -- Went live with it once: then letting it go keeps it 12 months.
  live_at       timestamptz,
  -- Let go: still the business's until then, and answers for its app.
  free_at       timestamptz,
  -- Other spellings of it that were live: they still find the app.
  once          text[] NOT NULL DEFAULT '{}'
);
CREATE UNIQUE INDEX app_handles_one ON app_handles (tenant_id) WHERE free_at IS NULL;

CREATE TABLE person_apps (
  person_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  -- What the person agreed it sees, and the words they were shown.
  sees          text[] NOT NULL DEFAULT '{}' CHECK (sees <@ ARRAY['name', 'phone', 'email', 'wallet_account']),
  words         text NOT NULL CHECK (char_length(words) <= 2000),
  reminders     boolean NOT NULL DEFAULT true,
  added_at      timestamptz NOT NULL DEFAULT now(),
  last_used_at  timestamptz,
  PRIMARY KEY (person_id, tenant_id)
);
CREATE INDEX person_apps_tenant ON person_apps (tenant_id);

CREATE TABLE app_customers (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  person_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  customer_id   text NOT NULL CHECK (customer_id ~ '^cus_[a-z0-9]{20}$'),
  added_at      timestamptz NOT NULL DEFAULT now(),
  removed_at    timestamptz,
  last_used_at  timestamptz,
  -- The last home card it answered, sealed, with its time.
  home          jsonb,
  home_at       timestamptz,
  PRIMARY KEY (tenant_id, person_id),
  UNIQUE (tenant_id, customer_id)
);
CREATE INDEX app_customers_person ON app_customers (person_id);
CREATE INDEX app_customers_home ON app_customers (home_at) WHERE home IS NOT NULL;

CREATE TABLE app_requests (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  -- NULL for a try by the business.
  person_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  customer_id   text,
  version       int NOT NULL,
  kind          text NOT NULL CHECK (kind IN ('command', 'added', 'removed', 'try')),
  command       text NOT NULL DEFAULT '' CHECK (char_length(command) <= 24),
  -- asking: shown to the person, waiting for their yes. working: sent.
  -- done, sorry (a no with a reason), trouble (no answer that could be
  -- shown), unknown (it may have happened), cancelled.
  state         text NOT NULL CHECK (state IN ('asking', 'working', 'done', 'sorry', 'trouble', 'unknown', 'cancelled')),
  reads         boolean NOT NULL DEFAULT false,
  -- Why there was trouble: its kind, and words for the business.
  trouble       text CHECK (trouble IN ('down', 'slow', 'refused', 'nonsense', 'unfinished')),
  why           text CHECK (char_length(why) <= 500),
  run_id        uuid,
  took_ms       int,
  -- What was sent and what is shown, sealed, for 7 days.
  input         jsonb,
  answer        jsonb,
  tries         int NOT NULL DEFAULT 0,
  created_at    timestamptz NOT NULL DEFAULT now(),
  ended_at      timestamptz
);
CREATE INDEX app_requests_list ON app_requests (tenant_id, created_at DESC);
CREATE INDEX app_requests_person ON app_requests (person_id, tenant_id, created_at DESC) WHERE person_id IS NOT NULL;
CREATE INDEX app_requests_sealed ON app_requests (created_at) WHERE input IS NOT NULL OR answer IS NOT NULL;

ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt', 'order_day', 'debtors', 'debt_paid', 'smarto', 'app'));

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['business_apps', 'business_app_versions', 'app_connections', 'app_handles', 'person_apps', 'app_customers', 'app_requests'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
  END LOOP;
  -- Closing a business for good takes its app; its word is kept (closing_kept.tsv).
  FOREACH t IN ARRAY ARRAY['business_apps', 'business_app_versions', 'app_connections', 'person_apps', 'app_customers', 'app_requests'] LOOP
    EXECUTE format('GRANT SELECT, DELETE ON %I TO taskiem_closing', t);
    EXECUTE format('CREATE POLICY closing ON %I TO taskiem_closing USING (true)', t);
  END LOOP;
  FOREACH t IN ARRAY ARRAY['business_apps', 'business_app_versions', 'app_connections', 'app_customers', 'app_requests'] LOOP
    EXECUTE format('CREATE POLICY tenant_isolation ON %I TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()))', t);
  END LOOP;
END
$$;
-- +goose StatementEnd
CREATE POLICY no_direct_access ON app_handles TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY person_own ON person_apps TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()))
  WITH CHECK (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
CREATE POLICY person_reads ON app_requests FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));

-- The business's role writes everything of its app but Taskiem's check.
GRANT SELECT, DELETE ON business_apps TO taskiem_app;
GRANT INSERT (tenant_id, draft, draft_rev, status, live_version, live_at, updated_at, updated_by),
      UPDATE (draft, draft_rev, status, live_version, live_at, updated_at, updated_by) ON business_apps TO taskiem_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON business_app_versions, app_connections, person_apps, app_customers, app_requests TO taskiem_app;

GRANT SELECT (tenant_id, status, live_version, checked_at, checked_as, stopped_at, stopped_note),
      UPDATE (checked_at, checked_by, checked_as, stopped_at, stopped_by, stopped_note) ON business_apps TO taskiem_dispatch;
GRANT SELECT (tenant_id, version, document, links, state, why, tried, published_by, published_at) ON business_app_versions TO taskiem_dispatch;
GRANT SELECT, INSERT, UPDATE, DELETE ON app_handles TO taskiem_dispatch;
GRANT SELECT (person_id, tenant_id, sees, reminders, added_at, last_used_at), DELETE ON person_apps TO taskiem_dispatch;
GRANT SELECT (person_id, home_at, home, removed_at), UPDATE (home, removed_at) ON app_customers TO taskiem_dispatch;
GRANT SELECT (person_id, state, created_at, input, answer), UPDATE (person_id, state, input, answer) ON app_requests TO taskiem_dispatch;

-- A business takes the word for its app: 'ok', 'taken', or 'soon' when it
-- changed its word less than a year ago. Its old word, once live, is kept
-- for 12 months and answers for the app; one never live is free at once.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_handle_claim(p_tenant uuid, p_handle text, p_fold text) RETURNS text
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_now app_handles;
  v_other uuid;
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business takes a word for itself only' USING ERRCODE = '42501';
  END IF;
  -- Two asking for one word in the same second: one after the other.
  PERFORM pg_advisory_xact_lock(hashtextextended('app_handle/' || p_fold, 0));
  SELECT * INTO v_now FROM app_handles h WHERE h.tenant_id = p_tenant AND h.free_at IS NULL FOR UPDATE;
  IF v_now.handle = p_handle THEN
    RETURN 'ok';
  END IF;
  IF v_now.fold = p_fold THEN
    -- The same word spelled another way (g0rro, gorro): one that is live
    -- answers as it is until the version that spells it so goes live.
    UPDATE app_handles h SET handle = p_handle WHERE h.fold = p_fold AND h.live_at IS NULL;
    RETURN 'ok';
  END IF;
  -- That of a business removed for good is let go when its data was.
  DELETE FROM app_handles h WHERE h.fold = p_fold AND (h.free_at <= now() OR EXISTS (
    SELECT 1 FROM tenant_closings c WHERE c.tenant_id = h.tenant_id AND (c.removed_at <= now() - interval '12 months' OR c.removed_at IS NOT NULL AND h.live_at IS NULL)));
  SELECT h.tenant_id INTO v_other FROM app_handles h WHERE h.fold = p_fold OR h.handle = p_handle LIMIT 1;
  IF v_other IS NOT NULL AND v_other <> p_tenant THEN
    RETURN 'taken';
  END IF;
  -- A year from the last change, not from when this word first went live: a
  -- word gone back to has been live before. Words let go are kept a year,
  -- so one still kept says that there was a change.
  IF v_now.live_at IS NOT NULL AND v_other IS NULL AND (v_now.live_at > now() - interval '1 year'
      OR EXISTS (SELECT 1 FROM app_handles h WHERE h.tenant_id = p_tenant AND h.free_at > now())) THEN
    RETURN 'soon';
  END IF;
  IF v_now.fold IS NOT NULL THEN
    IF v_now.live_at IS NULL THEN
      DELETE FROM app_handles h WHERE h.fold = v_now.fold;
    ELSE
      UPDATE app_handles h SET free_at = now() + interval '12 months' WHERE h.fold = v_now.fold;
    END IF;
  END IF;
  INSERT INTO app_handles (fold, handle, tenant_id) VALUES (p_fold, p_handle, p_tenant)
    ON CONFLICT (fold) DO UPDATE SET handle = p_handle, free_at = NULL, claimed_at = now();
  RETURN 'ok';
END
$$;
-- +goose StatementEnd

-- The business's word went live, or its app closed (p_live false): a word
-- never live is free at once, one that was is kept 12 months.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_handle_mark(p_tenant uuid, p_live boolean) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business marks its own word only' USING ERRCODE = '42501';
  END IF;
  IF p_live THEN
    UPDATE app_handles h SET live_at = COALESCE(h.live_at, now()), handle = v.word,
        once = CASE WHEN h.handle <> v.word AND h.live_at IS NOT NULL THEN array_append(array_remove(h.once, v.word), h.handle) ELSE h.once END
      FROM (SELECT x.document ->> 'handle' AS word FROM business_app_versions x WHERE x.tenant_id = p_tenant AND x.state = 'live') v
     WHERE h.tenant_id = p_tenant AND h.free_at IS NULL;
  ELSE
    DELETE FROM app_handles h WHERE h.tenant_id = p_tenant AND h.free_at IS NULL AND h.live_at IS NULL;
    UPDATE app_handles h SET free_at = now() + interval '12 months' WHERE h.tenant_id = p_tenant AND h.free_at IS NULL;
  END IF;
END
$$;
-- +goose StatementEnd

-- One app by its whole word, for whoever is signed in: what it is and how
-- it stands. Only a word that went live is found (an old one, until it is free, finds the app under its new one), and one that is paused,
-- stopped or closed says so. The document is for the server: the API
-- answers a person with its public parts.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_find(p_handle text)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links
    FROM app_handles h
    JOIN business_apps a ON a.tenant_id = h.tenant_id
    JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = a.live_version
   WHERE (h.handle = p_handle OR h.once @> ARRAY[p_handle]) AND h.live_at IS NOT NULL AND (h.free_at IS NULL OR h.free_at > now()) AND a.checked_at IS NOT NULL AND a.status <> 'draft'
$$;
-- +goose StatementEnd

-- The apps the person in scope added, with what each is now, the most
-- lately used first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_app_list(p_person uuid)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[],
  sees text[], reminders boolean, added_at timestamptz, last_used_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person lists their own apps only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL OR t.status <> 'active' THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links,
         p.sees, p.reminders, p.added_at, p.last_used_at
    FROM person_apps p
    JOIN business_apps a ON a.tenant_id = p.tenant_id
    JOIN tenants t ON t.id = a.tenant_id
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = a.live_version
   WHERE p.person_id = p_person
   ORDER BY COALESCE(p.last_used_at, p.added_at) DESC
   LIMIT 60;
END
$$;
-- +goose StatementEnd

-- The app door: the person in scope enters one business for its app alone.
-- app.add needs an app that may be used; app.use needs that, and that the
-- person added it; app.remove and app.look (reading their own answers)
-- need only that they added it. Every entry but a look, and one
-- that only asks a question (reads: app_requests has it), is in the business's chain, naming the person by
-- the id the business knows them by, never by who they are.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_enter(p_person uuid, p_tenant uuid, p_action text, p_detail jsonb) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_open boolean;
  v_added boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'the app door is for the person signed in' USING ERRCODE = '42501';
  END IF;
  IF p_action NOT IN ('app.add', 'app.use', 'app.look', 'app.remove') THEN
    RAISE EXCEPTION 'the app door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT a.status = 'live' AND a.stopped_at IS NULL AND a.checked_at IS NOT NULL AND t.status = 'active' INTO v_open
    FROM business_apps a JOIN tenants t ON t.id = a.tenant_id AND t.kind = 'business' WHERE a.tenant_id = p_tenant;
  IF v_open IS NULL THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002';
  END IF;
  v_added := EXISTS (SELECT 1 FROM person_apps p WHERE p.person_id = p_person AND p.tenant_id = p_tenant);
  IF p_action <> 'app.add' AND NOT v_added THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002', HINT = 'not_added';
  END IF;
  IF p_action IN ('app.add', 'app.use') AND NOT v_open THEN
    RAISE EXCEPTION 'the app is not answering now' USING ERRCODE = '55000', HINT = 'app_off';
  END IF;
  PERFORM set_config('app.tenant_scope', '{' || p_tenant::text || '}', true);
  IF p_action <> 'app.look' AND COALESCE(p_detail ->> 'reads', '') <> 'true' THEN
    PERFORM taskiem_audit_append(p_tenant, 'system', 'app', p_action, COALESCE(p_detail ->> 'customer', 'app'), COALESCE(p_detail, '{}') || jsonb_build_object('door', 'app'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd

-- When the person in scope proved the phone number they have, for the
-- companies they agreed may see it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_phone_since(p_person uuid) RETURNS timestamptz
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.verified_at FROM user_phones p WHERE p.user_id = p_person AND p_person = taskiem_person_scope()
$$;
-- +goose StatementEnd

-- A person who deletes their account: the apps they added go, no company is
-- asked anything for them again, and what was kept of theirs goes now, not
-- in 7 days. The company still sees that it was asked, by cus_ id, and that
-- they left. How many apps they had.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_apps_forget(p_person uuid) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person forgets their own apps only' USING ERRCODE = '42501';
  END IF;
  UPDATE app_requests r SET input = NULL, answer = NULL, person_id = NULL, state = CASE WHEN r.state = 'asking' THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_customers c SET home = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
-- +goose StatementEnd

-- A person reports an app (or one they were about to add) to Taskiem's
-- people, beside the reports on pages and on listings: twelve in two hours,
-- three a day for one app.
ALTER TABLE page_reports DROP CONSTRAINT page_reports_kind_check,
  ADD CONSTRAINT page_reports_kind_check CHECK (kind IN ('storefront', 'form', 'discover', 'app'));
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_report(p_person uuid, p_tenant uuid, p_reason text, p_note text, p_reporter bytea) RETURNS text
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a report is the signed-in person''s own' USING ERRCODE = '42501';
  END IF;
  IF p_reporter IS NULL OR length(p_reporter) <> 32 OR p_reason NOT IN ('scam', 'impersonation', 'prohibited', 'offensive', 'other') THEN
    RAISE EXCEPTION 'a report has a reason of the list' USING ERRCODE = '22023';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM business_apps a WHERE a.tenant_id = p_tenant AND a.live_version IS NOT NULL) THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002';
  END IF;
  -- One person, one at a time: the counts below hold.
  PERFORM pg_advisory_xact_lock(hashtextextended('app-reporter:' || encode(p_reporter, 'hex'), 0));
  IF (SELECT count(*) FROM page_reports r WHERE r.kind = 'app' AND r.ip_hash = p_reporter AND r.created_at > now() - interval '2 hours') >= 12 THEN
    RETURN 'many';
  END IF;
  IF (SELECT count(*) FROM page_reports r WHERE r.kind = 'app' AND r.site_id = p_tenant AND r.ip_hash = p_reporter
       AND r.created_at > now() - interval '1 day') >= 3 THEN
    RETURN 'app';
  END IF;
  INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, message, ip_hash)
    VALUES (gen_random_uuid(), p_tenant, 'app', p_tenant, p_reason, left(COALESCE(p_note, ''), 500), p_reporter);
  RETURN 'taken';
END
$$;
-- +goose StatementEnd

-- Taskiem's people: the apps that wait for them, or all.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_apps(p_waiting boolean)
RETURNS TABLE (tenant_id uuid, business text, status text, checked_as text, checked_at timestamptz, stopped_at timestamptz, stopped_note text, live_version int,
  version int, state text, why text[], tried jsonb, document jsonb, links text[], published_by text, published_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people see every app' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT a.tenant_id, t.name, a.status, a.checked_as, a.checked_at, a.stopped_at, a.stopped_note, a.live_version,
         v.version, v.state, v.why, v.tried, v.document, v.links, v.published_by, v.published_at
    FROM business_apps a JOIN tenants t ON t.id = a.tenant_id
    JOIN LATERAL (SELECT * FROM (SELECT w.version, w.state, w.why, w.tried, w.document, w.links, w.published_by, w.published_at FROM business_app_versions w WHERE w.tenant_id = a.tenant_id) x
                   ORDER BY (x.state = 'waiting') DESC, (x.state = 'live') DESC, x.version DESC LIMIT 1) v ON true
   WHERE NOT p_waiting OR v.state = 'waiting'
   ORDER BY (v.state = 'waiting') DESC, v.published_at
   LIMIT 200;
END
$$;
-- +goose StatementEnd

-- Taskiem's people check who a company is (check, with the name they
-- checked), stop its app with a reason, or let it go on (resume): only in
-- an operators' transaction widened to the business.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_moderate(p_tenant uuid, p_action text, p_words text, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people check an app' USING ERRCODE = '42501';
  END IF;
  IF COALESCE(p_by, '') = '' OR p_action IN ('check', 'stop') AND COALESCE(btrim(p_words), '') = '' THEN
    RAISE EXCEPTION 'who, and in what words' USING ERRCODE = '22023';
  END IF;
  CASE p_action
    WHEN 'check' THEN UPDATE business_apps SET checked_at = now(), checked_by = p_by, checked_as = left(btrim(p_words), 200) WHERE tenant_id = p_tenant;
    WHEN 'stop' THEN UPDATE business_apps SET stopped_at = now(), stopped_by = p_by, stopped_note = left(btrim(p_words), 500) WHERE tenant_id = p_tenant;
    WHEN 'resume' THEN UPDATE business_apps SET stopped_at = NULL, stopped_by = NULL, stopped_note = NULL WHERE tenant_id = p_tenant;
    ELSE RAISE EXCEPTION 'no such action %', p_action USING ERRCODE = '22023';
  END CASE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002';
  END IF;
END
$$;
-- +goose StatementEnd

-- The sweep: what was sent and answered, and the last home cards, go after
-- 7 days. That something was asked stays. How many went.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH r AS (UPDATE app_requests SET input = NULL, answer = NULL
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR answer IS NOT NULL) RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM c)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_app_handle_claim(uuid, text, text)', 'taskiem_app_handle_mark(uuid, boolean)', 'taskiem_app_find(text)',
    'taskiem_person_app_list(uuid)', 'taskiem_app_enter(uuid, uuid, text, jsonb)', 'taskiem_person_phone_since(uuid)', 'taskiem_person_apps_forget(uuid)', 'taskiem_ops_apps(boolean)', 'taskiem_app_report(uuid, uuid, text, text, bytea)',
    'taskiem_app_moderate(uuid, text, text, text)', 'taskiem_app_sealed_purge()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_app_sealed_purge();
DROP FUNCTION taskiem_app_moderate(uuid, text, text, text);
DROP FUNCTION taskiem_ops_apps(boolean);
DROP FUNCTION taskiem_app_report(uuid, uuid, text, text, bytea);
DELETE FROM page_reports WHERE kind = 'app';
ALTER TABLE page_reports DROP CONSTRAINT page_reports_kind_check,
  ADD CONSTRAINT page_reports_kind_check CHECK (kind IN ('storefront', 'form', 'discover'));
DROP FUNCTION taskiem_person_apps_forget(uuid);
DROP FUNCTION taskiem_person_phone_since(uuid);
DROP FUNCTION taskiem_app_enter(uuid, uuid, text, jsonb);
DROP FUNCTION taskiem_person_app_list(uuid);
DROP FUNCTION taskiem_app_find(text);
DROP FUNCTION taskiem_app_handle_mark(uuid, boolean);
DROP FUNCTION taskiem_app_handle_claim(uuid, text, text);
DELETE FROM chat_history WHERE kind = 'app';
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt', 'order_day', 'debtors', 'debt_paid', 'smarto'));
DROP TABLE app_requests;
DROP TABLE app_customers;
DROP TABLE person_apps;
DROP TABLE app_handles;
DROP TABLE app_connections;
DROP TABLE business_app_versions;
DROP TABLE business_apps;
