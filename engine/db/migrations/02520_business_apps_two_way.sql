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
-- * A message a company starts is an app_request of kind tell: command is
--   its kind (due, done, ...), ref the company's own name for it, digest
--   what it said, and said the yes or no of one that asks. person_apps
--   gains offers, off unless the person turns them on.

-- +goose Up
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check, DROP CONSTRAINT app_requests_state_check;
ALTER TABLE app_requests
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked', 'tell', 'choices')),
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'needs', 'working', 'waiting', 'done', 'sorry', 'trouble', 'unknown', 'cancelled')),
  ADD COLUMN turn int NOT NULL DEFAULT 1 CHECK (turn BETWEEN 1 AND 100),
  ADD COLUMN needs jsonb,
  ADD COLUMN asked jsonb,
  -- When the person was last asked something: they have 30 minutes.
  ADD COLUMN needs_at timestamptz,
  ADD COLUMN wait_until timestamptz,
  ADD COLUMN ref text CHECK (char_length(ref) BETWEEN 1 AND 64),
  ADD COLUMN digest text,
  ADD COLUMN said boolean,
  -- When a message, or an answer that came later, was put in the person's
  -- chat: one that was kept and is not there is put there when it is sent
  -- again.
  ADD COLUMN shown_at timestamptz,
  -- The language of one who left, for telling the company again.
  ADD COLUMN language text;
CREATE UNIQUE INDEX app_requests_ref ON app_requests (tenant_id, customer_id, ref) WHERE ref IS NOT NULL;
CREATE INDEX app_requests_runs ON app_requests (created_at) WHERE state = 'working' AND run_id IS NOT NULL;
ALTER TABLE person_apps ADD COLUMN offers boolean NOT NULL DEFAULT false;
ALTER TABLE app_customers
  ADD COLUMN account jsonb,
  ADD COLUMN linked_at timestamptz;

GRANT SELECT (id, tenant_id, needs, asked), UPDATE (needs, asked) ON app_requests TO taskiem_dispatch;
GRANT SELECT (account), UPDATE (account) ON app_customers TO taskiem_dispatch;
GRANT SELECT (tenant_id, person_id, customer_id, removed_at) ON app_customers TO taskiem_dispatch;
GRANT SELECT (offers) ON person_apps TO taskiem_dispatch;
GRANT SELECT (run_id, reads, kind, customer_id, tries, ended_at, language, why), UPDATE (why) ON app_requests TO taskiem_dispatch;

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

-- Whom a business writes to, by the id its system knows them by: only while
-- they have its app, with what they let it send.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_tell_to(p_tenant uuid, p_customer text) RETURNS TABLE (person_id uuid, space_id uuid, messages boolean, offers boolean)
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
-- Requests a workflow answers whose run is over, and which nobody has
-- looked at since: the person is told. For the server's own round, in no
-- one's scope: ids only.
CREATE FUNCTION taskiem_app_runs_over(p_limit int) RETURNS TABLE (tenant_id uuid, request_id uuid, run_id uuid, person_id uuid, customer_id text, reads boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT q.tenant_id, q.id, q.run_id, q.person_id, q.customer_id, q.reads FROM app_requests q
    JOIN runs r ON r.id = q.run_id AND r.tenant_id = q.tenant_id
    JOIN person_apps p ON p.person_id = q.person_id AND p.tenant_id = q.tenant_id
   WHERE q.state = 'working' AND q.run_id IS NOT NULL AND q.created_at BETWEEN now() - interval '60 days' AND now() - interval '45 seconds'
     AND r.status IN ('completed', 'failed', 'cancelled')
   ORDER BY q.created_at LIMIT least(greatest(p_limit, 1), 200)
$$;
-- When the account of the person in scope was last recovered: what a company
-- tied to it before is not theirs until they bring it again.
CREATE FUNCTION taskiem_person_recovered_at(p_person uuid) RETURNS timestamptz
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT max(r.done_at) FROM account_recoveries r WHERE r.user_id = p_person AND p_person = taskiem_person_scope()
$$;
-- People who removed an app whose company did not hear of it, for three
-- days, each time longer after the last: told again under the same number.
-- One who added it again meanwhile is not one who left.
CREATE FUNCTION taskiem_app_removals_untold(p_limit int) RETURNS TABLE (tenant_id uuid, request_id uuid, customer_id text, tries int, language text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT q.tenant_id, q.id, q.customer_id, q.tries, q.language FROM app_requests q
    JOIN app_customers c ON c.tenant_id = q.tenant_id AND c.customer_id = q.customer_id AND c.removed_at IS NOT NULL
   WHERE q.kind = 'removed' AND q.state = 'trouble' AND q.created_at > now() - interval '3 days'
     AND q.ended_at < now() - least(interval '10 minutes' * power(2, least(q.tries, 8) - 1), interval '12 hours')
   ORDER BY q.ended_at LIMIT least(greatest(p_limit, 1), 200)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_tell_to(uuid, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_tell_to(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_tell_to(uuid, text) TO taskiem_app;
ALTER FUNCTION taskiem_person_recovered_at(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_person_recovered_at(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_recovered_at(uuid) TO taskiem_app;
ALTER FUNCTION taskiem_app_runs_over(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_runs_over(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_runs_over(int) TO taskiem_app;
ALTER FUNCTION taskiem_app_removals_untold(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_removals_untold(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_removals_untold(int) TO taskiem_app;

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
    state = CASE WHEN r.state IN ('asking', 'needs', 'waiting') OR r.state = 'working' AND r.tries = 0 AND r.run_id IS NULL AND r.kind <> 'removed' THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
CREATE OR REPLACE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  -- An answer that came later is kept 7 days from when it came.
  WITH r AS (UPDATE app_requests SET input = NULL, needs = NULL, asked = NULL, why = NULL, answer = CASE WHEN ended_at >= now() - interval '7 days' THEN answer END
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR needs IS NOT NULL OR asked IS NOT NULL OR why IS NOT NULL OR answer IS NOT NULL AND COALESCE(ended_at, created_at) < now() - interval '7 days') RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM c)
$$;
-- +goose StatementEnd

-- An app's card in a chat between people.
ALTER TABLE people_messages DROP CONSTRAINT people_messages_card_type_check,
  ADD CONSTRAINT people_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved', 'app'));
ALTER TABLE group_messages DROP CONSTRAINT group_messages_card_type_check,
  ADD CONSTRAINT group_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved', 'app'));

-- +goose Down
DELETE FROM people_messages WHERE card_type = 'app';
DELETE FROM group_messages WHERE card_type = 'app';
ALTER TABLE people_messages DROP CONSTRAINT people_messages_card_type_check,
  ADD CONSTRAINT people_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved'));
ALTER TABLE group_messages DROP CONSTRAINT group_messages_card_type_check,
  ADD CONSTRAINT group_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved'));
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
DROP FUNCTION taskiem_person_recovered_at(uuid);
DROP FUNCTION taskiem_app_removals_untold(int);
DROP FUNCTION taskiem_app_runs_over(int);
DROP FUNCTION taskiem_app_tell_to(uuid, text);
DROP FUNCTION taskiem_app_request_space(uuid, uuid);
DROP INDEX app_requests_runs;
ALTER TABLE person_apps DROP COLUMN offers;
DELETE FROM app_requests WHERE kind IN ('link', 'stopped', 'unlinked', 'tell', 'choices');
UPDATE app_requests SET state = 'cancelled' WHERE state IN ('needs', 'waiting');
ALTER TABLE app_customers DROP COLUMN linked_at, DROP COLUMN account;
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check, DROP CONSTRAINT app_requests_state_check;
ALTER TABLE app_requests DROP COLUMN language, DROP COLUMN shown_at, DROP COLUMN said, DROP COLUMN digest, DROP COLUMN ref, DROP COLUMN wait_until, DROP COLUMN needs_at, DROP COLUMN asked, DROP COLUMN needs, DROP COLUMN turn,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try')),
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'working', 'done', 'sorry', 'trouble', 'unknown', 'cancelled'));
