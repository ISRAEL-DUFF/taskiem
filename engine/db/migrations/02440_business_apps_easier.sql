-- Business apps, easier to make (docs/spec/business-apps.md, phase A4).
--
-- * A version may be given to some people first: state some, one at a time,
--   beside the live one. business_apps.some_share is of a hundred: 0 is the
--   business's own people only (who always have it), 10 and 50 as many
--   again, the same people for as long as that version is out.
-- * An app may close on a day (closes_on, the last day it answers): people
--   are told when it is set and a week before (app_customers.closing_told
--   is the last thing each was told), and told again if it is not to close.
-- * in_chats: the business's chats with people offer the app.
-- * A workflow that answers a command asks the business's own system on the
--   way (app_requests of kind call), and asks the person to pay
--   (app_payments.run_id): money that comes after it stopped waiting goes
--   back (reason late).
-- * The app may be written in Git: git_path is the file.
-- * Describe it drafts an app as it does a page: an ai_builds row of kind
--   app, saved once the app was made from it.

-- +goose Up
ALTER TABLE ai_builds DROP CONSTRAINT ai_builds_kind_check;
ALTER TABLE ai_builds ADD CONSTRAINT ai_builds_kind_check CHECK (kind IN ('workflow', 'page', 'app'));
ALTER TABLE business_app_versions DROP CONSTRAINT business_app_versions_state_check;
ALTER TABLE business_app_versions
  ADD CONSTRAINT business_app_versions_state_check CHECK (state IN ('waiting', 'live', 'some', 'refused', 'past', 'withdrawn')),
  -- What it was published to: of a hundred people, NULL for everyone.
  ADD COLUMN share int CHECK (share IN (0, 10, 50)),
  -- When it was given to everyone, the last time, and when it was not any more.
  ADD COLUMN live_at timestamptz,
  ADD COLUMN over_at timestamptz;
CREATE UNIQUE INDEX business_app_versions_some ON business_app_versions (tenant_id) WHERE state = 'some';

ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked', 'tell', 'choices', 'call'));
ALTER TABLE app_payments ADD COLUMN run_id uuid;
ALTER TABLE app_payment_refunds DROP CONSTRAINT app_payment_refunds_reason_check,
  ADD CONSTRAINT app_payment_refunds_reason_check CHECK (reason IN ('company', 'twice', 'wrong_amount', 'late'));

ALTER TABLE business_apps
  ADD COLUMN git_path text,
  ADD COLUMN some_version int,
  ADD COLUMN some_share int NOT NULL DEFAULT 0 CHECK (some_share IN (0, 10, 50)),
  ADD COLUMN some_at timestamptz,
  ADD COLUMN closes_on date,
  ADD COLUMN in_chats boolean NOT NULL DEFAULT true;
ALTER TABLE app_customers ADD COLUMN closing_told text;
CREATE INDEX app_customers_closing ON app_customers (tenant_id) WHERE closing_told IS NOT NULL AND removed_at IS NULL;

GRANT INSERT (git_path, some_version, some_share, some_at, closes_on, in_chats), UPDATE (git_path, some_version, some_share, some_at, closes_on, in_chats) ON business_apps TO taskiem_app;
GRANT SELECT (some_version, some_share, closes_on, in_chats) ON business_apps TO taskiem_dispatch;
GRANT SELECT (tenant_id, customer_id, closing_told) ON app_customers TO taskiem_dispatch;

-- Which version a person has. Their place among a hundred is the same for
-- as long as that version is out, and another for the next, so that the
-- same few do not always go first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_version_of(p_tenant uuid, p_live int, p_some int, p_share int, p_person uuid) RETURNS int
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT CASE WHEN p_some IS NULL OR p_person IS NULL THEN p_live
    WHEN (hashtextextended(p_tenant::text || '/' || p_some::text || '/' || p_person::text, 0) & 2147483647) % 100 < p_share THEN p_some
    WHEN EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = p_tenant AND m.user_id = p_person) THEN p_some
    ELSE p_live END
$$;
-- +goose StatementEnd

DROP FUNCTION taskiem_app_find(text);
DROP FUNCTION taskiem_person_app_list(uuid);
-- One app by its whole word, for the person signed in (or nobody: the
-- link's page, signed out), in the version they have.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_find(p_handle text)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on
    FROM app_handles h
    JOIN business_apps a ON a.tenant_id = h.tenant_id
    JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, taskiem_person_scope())
   WHERE (h.handle = p_handle OR h.once @> ARRAY[p_handle]) AND h.live_at IS NOT NULL AND (h.free_at IS NULL OR h.free_at > now()) AND a.checked_at IS NOT NULL AND a.status <> 'draft'
$$;
CREATE FUNCTION taskiem_person_app_list(p_person uuid)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date,
  sees text[], reminders boolean, added_at timestamptz, last_used_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person lists their own apps only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL OR t.status <> 'active' THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on,
         p.sees, p.reminders, p.added_at, p.last_used_at
    FROM person_apps p
    JOIN business_apps a ON a.tenant_id = p.tenant_id
    JOIN tenants t ON t.id = a.tenant_id
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, p_person)
   WHERE p.person_id = p_person
   ORDER BY COALESCE(p.last_used_at, p.added_at) DESC
   LIMIT 60;
END
$$;

-- The word of a business's app, for a chat with it: only an app that
-- answers, whose business offers it there. added: the person has it.
CREATE FUNCTION taskiem_app_offered(p_person uuid, p_tenant uuid) RETURNS TABLE (handle text, name text, about text, added boolean)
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

-- Who is to be told that an app closes, or does not after all, for the
-- server's own round, in no one's scope. told is what to write down once
-- they are: the day, and /2 from a week before it.
CREATE FUNCTION taskiem_app_closings(p_today date, p_limit int) RETURNS TABLE (tenant_id uuid, customer_id text, person_id uuid, space_id uuid, closes_on date, told text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT x.tenant_id, x.customer_id, x.person_id, x.space_id, x.closes_on, x.told FROM (
    SELECT c.tenant_id, c.customer_id, c.person_id, m.tenant_id AS space_id, a.closes_on, c.closing_told,
           a.closes_on::text || CASE WHEN a.closes_on <= p_today + 7 THEN '/2' ELSE '/1' END AS told
      FROM business_apps a JOIN app_customers c ON c.tenant_id = a.tenant_id AND c.removed_at IS NULL
      JOIN person_apps p ON p.person_id = c.person_id AND p.tenant_id = c.tenant_id
      JOIN money_spaces m ON m.user_id = c.person_id
     WHERE a.status IN ('live', 'paused') AND a.stopped_at IS NULL AND (a.closes_on >= p_today OR a.closes_on IS NULL AND c.closing_told IS NOT NULL)) x
   WHERE x.closing_told IS DISTINCT FROM x.told
   LIMIT least(greatest(p_limit, 1), 500)
$$;
-- The apps whose last day is over.
CREATE FUNCTION taskiem_app_closings_over(p_today date) RETURNS SETOF uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id FROM business_apps a WHERE a.closes_on < p_today AND a.status IN ('live', 'paused') LIMIT 100
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_app_find(text)', 'taskiem_person_app_list(uuid)', 'taskiem_app_offered(uuid, uuid)', 'taskiem_app_closings(date, int)', 'taskiem_app_closings_over(date)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DELETE FROM ai_interactions WHERE build_id IN (SELECT id FROM ai_builds WHERE kind = 'app');
DELETE FROM ai_builds WHERE kind = 'app';
ALTER TABLE ai_builds DROP CONSTRAINT ai_builds_kind_check;
ALTER TABLE ai_builds ADD CONSTRAINT ai_builds_kind_check CHECK (kind IN ('workflow', 'page'));
DROP FUNCTION taskiem_app_closings_over(date);
DROP FUNCTION taskiem_app_closings(date, int);
DROP FUNCTION taskiem_app_offered(uuid, uuid);
DROP FUNCTION taskiem_person_app_list(uuid);
DROP FUNCTION taskiem_app_find(text);
DROP FUNCTION taskiem_app_version_of(uuid, int, int, int, uuid);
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
ALTER FUNCTION taskiem_app_find(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_find(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_find(text) TO taskiem_app;
ALTER FUNCTION taskiem_person_app_list(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_person_app_list(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_app_list(uuid) TO taskiem_app;
DELETE FROM app_requests WHERE kind = 'call';
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked', 'tell', 'choices'));
ALTER TABLE app_payments DROP COLUMN run_id;
UPDATE app_payment_refunds SET reason = 'wrong_amount' WHERE reason = 'late';
ALTER TABLE app_payment_refunds DROP CONSTRAINT app_payment_refunds_reason_check,
  ADD CONSTRAINT app_payment_refunds_reason_check CHECK (reason IN ('company', 'twice', 'wrong_amount'));
DROP INDEX app_customers_closing;
ALTER TABLE app_customers DROP COLUMN closing_told;
ALTER TABLE business_apps DROP COLUMN git_path, DROP COLUMN some_version, DROP COLUMN some_share, DROP COLUMN some_at, DROP COLUMN closes_on, DROP COLUMN in_chats;
DROP INDEX business_app_versions_some;
UPDATE business_app_versions SET state = 'past' WHERE state = 'some';
ALTER TABLE business_app_versions DROP COLUMN share, DROP COLUMN live_at, DROP COLUMN over_at;
ALTER TABLE business_app_versions DROP CONSTRAINT business_app_versions_state_check;
ALTER TABLE business_app_versions ADD CONSTRAINT business_app_versions_state_check CHECK (state IN ('waiting', 'live', 'refused', 'past', 'withdrawn'));
