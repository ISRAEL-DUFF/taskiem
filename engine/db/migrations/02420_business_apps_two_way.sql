-- Business apps, a two-way line (docs/spec/business-apps.md, phase A2;
-- docs/contracts/app-v1.md, "More than one turn"): a company's system may
-- ask one more thing, ask for its own PIN, answer later, or have the person
-- bring the account they already have there.
--
-- Never here: a PIN, or a code a company sent. A PIN is locked on the
-- phone with the company's key and passed on; neither is written down.
--
-- * app_requests gains the kinds link (bringing an account), stopped and
--   unlinked (the company told so); the states needs (the person is asked
--   something, sealed in needs) and waiting (the company answers later,
--   until wait_until); how many turns it took; and what the person added on
--   the way (asked, sealed), which goes after 7 days as the rest.
-- * app_customers gains the company's own number for the person, sealed
--   with the phone number they had when it was brought: with another
--   number, it is not theirs until they bring it again.

-- +goose Up
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check, DROP CONSTRAINT app_requests_state_check;
ALTER TABLE app_requests
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked')),
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'needs', 'working', 'waiting', 'done', 'sorry', 'trouble', 'unknown', 'cancelled')),
  ADD COLUMN turn int NOT NULL DEFAULT 1 CHECK (turn BETWEEN 1 AND 100),
  ADD COLUMN needs jsonb,
  ADD COLUMN asked jsonb,
  -- When the person was last asked something: they have 30 minutes.
  ADD COLUMN needs_at timestamptz,
  ADD COLUMN wait_until timestamptz;
ALTER TABLE app_customers
  ADD COLUMN account jsonb,
  ADD COLUMN linked_at timestamptz;

GRANT SELECT (id, tenant_id, needs, asked), UPDATE (needs, asked) ON app_requests TO taskiem_dispatch;
GRANT SELECT (account), UPDATE (account) ON app_customers TO taskiem_dispatch;

-- The space a person's own Taskiem chat is in, for the business one of
-- whose requests was theirs: an answer that comes later is put there.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_request_space(p_tenant uuid, p_request uuid) RETURNS uuid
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
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_request_space(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_request_space(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_request_space(uuid, uuid) TO taskiem_app;

-- What is new goes with the rest: when an account is deleted, and after 7
-- days.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_person_apps_forget(p_person uuid) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person forgets their own apps only' USING ERRCODE = '42501';
  END IF;
  UPDATE app_requests r SET input = NULL, answer = NULL, needs = NULL, asked = NULL, person_id = NULL,
    state = CASE WHEN r.state IN ('asking', 'needs', 'waiting') THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
CREATE OR REPLACE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH r AS (UPDATE app_requests SET input = NULL, answer = NULL, needs = NULL, asked = NULL
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR answer IS NOT NULL OR needs IS NOT NULL OR asked IS NOT NULL) RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM c)
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH r AS (UPDATE app_requests SET input = NULL, answer = NULL
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR answer IS NOT NULL) RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM c)
$$;
CREATE OR REPLACE FUNCTION taskiem_person_apps_forget(p_person uuid) RETURNS bigint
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
DROP FUNCTION taskiem_app_request_space(uuid, uuid);
DELETE FROM app_requests WHERE kind IN ('link', 'stopped', 'unlinked');
UPDATE app_requests SET state = 'cancelled' WHERE state IN ('needs', 'waiting');
ALTER TABLE app_customers DROP COLUMN linked_at, DROP COLUMN account;
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check, DROP CONSTRAINT app_requests_state_check;
ALTER TABLE app_requests DROP COLUMN wait_until, DROP COLUMN needs_at, DROP COLUMN asked, DROP COLUMN needs, DROP COLUMN turn,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try')),
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'working', 'done', 'sorry', 'trouble', 'unknown', 'cancelled'));
