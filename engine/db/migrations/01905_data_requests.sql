-- Data requests (docs/runbooks/data-requests.md): what people ask of
-- Taskiem about their own data by writing to it, each to be answered
-- within 30 days (the privacy notice, /privacy). Kept until answered, with
-- the day it is due. An account is deleted for its person only through one
-- (taskiem people delete): the owner of the account is written to first,
-- and it waits three days.
-- +goose Up
CREATE TABLE data_requests (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kind         text NOT NULL CHECK (kind IN ('delete', 'copy', 'correct', 'object', 'other')),
  -- Where they wrote from, to answer them. Masked once the request is
  -- closed: the log outlives the need for it.
  contact      text NOT NULL CHECK (length(contact) BETWEEN 3 AND 200),
  note         text NOT NULL CHECK (length(note) BETWEEN 1 AND 1000),
  received_on  date NOT NULL,
  due_on       date NOT NULL GENERATED ALWAYS AS (received_on + 30) STORED,
  recorded_at  timestamptz NOT NULL DEFAULT now(),
  recorded_by  text NOT NULL,
  -- For an account to be deleted: whose, and when they were written to
  -- that it will be. No foreign key: the log outlives the account.
  person_id    uuid,
  warned_at    timestamptz,
  closed_at    timestamptz,
  closed_by    text,
  outcome      text CHECK (outcome IN ('done', 'refused')),
  closing_note text CHECK (length(closing_note) BETWEEN 1 AND 1000),
  CHECK ((person_id IS NULL) = (warned_at IS NULL)),
  CHECK (person_id IS NULL OR kind = 'delete'),
  CHECK (num_nulls(closed_at, closed_by, outcome, closing_note) IN (0, 4))
);
CREATE INDEX data_requests_open ON data_requests (due_on) WHERE closed_at IS NULL;
ALTER TABLE data_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE data_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON data_requests TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON data_requests TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON data_requests FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON data_requests TO taskiem_dispatch;

-- Every function below is for Taskiem's own staff: only in a transaction
-- of the platform's chain, where what they do is audited.
-- +goose StatementBegin
CREATE FUNCTION taskiem_platform_check() RETURNS void
LANGUAGE plpgsql STABLE SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only for Taskiem''s own staff' USING ERRCODE = '42501';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_request_add(p_kind text, p_contact text, p_note text, p_received date, p_by text)
RETURNS TABLE (id bigint, due_on date) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY INSERT INTO data_requests AS d (kind, contact, note, received_on, recorded_by)
    VALUES (p_kind, p_contact, p_note, p_received, p_by) RETURNING d.id, d.due_on;
END
$$;
-- +goose StatementEnd

-- The requests, the one due first first: those open, or every one.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_requests(p_all boolean)
RETURNS TABLE (id bigint, kind text, contact text, note text, received_on date, due_on date, person_id uuid, warned_at timestamptz,
  closed_at timestamptz, closed_by text, outcome text, closing_note text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT d.id, d.kind, d.contact, d.note, d.received_on, d.due_on, d.person_id, d.warned_at, d.closed_at, d.closed_by, d.outcome, d.closing_note
    FROM data_requests d WHERE p_all OR d.closed_at IS NULL
   ORDER BY d.closed_at DESC NULLS FIRST, d.due_on, d.id LIMIT 1000;
END
$$;
-- +goose StatementEnd

-- Closes one, once: whether it was open. p_contact is where they wrote
-- from, masked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_request_close(p_id bigint, p_outcome text, p_note text, p_contact text, p_by text)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE data_requests d SET closed_at = now(), closed_by = p_by, outcome = p_outcome, closing_note = p_note, contact = p_contact
   WHERE d.id = p_id AND d.closed_at IS NULL;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd

-- Whether an authority's request about a person is open. The requests are
-- the safety role's alone (00481); this answers yes or no, to the
-- functions below.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_lawful(p_person uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM lawful_requests l WHERE l.person_id = p_person AND l.state IN ('recorded', 'approved'))
$$;
-- +goose StatementEnd

-- The account with a phone number, an email or an id, for staff asked to
-- delete it: what they need to be sure of, never what is in it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_account(p_number text, p_email text, p_id uuid)
RETURNS TABLE (person_id uuid, status text, number text, email text, email_confirmed boolean, created_at timestamptz, last_used_at timestamptz,
  businesses text[], owns boolean, lawful boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT u.id, CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END, p.number, u.email, u.email_verified_at IS NOT NULL, u.created_at,
         taskiem_person_last_used(u.id),
         ARRAY(SELECT DISTINCT t.name FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' WHERE m.user_id = u.id ORDER BY 1),
         EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' WHERE m.user_id = u.id AND m.role = 'owner'),
         taskiem_person_lawful(u.id)
    FROM users u LEFT JOIN user_phones p ON p.user_id = u.id
   WHERE u.id = p_id OR p.number = p_number OR lower(u.email) = lower(p_email);
END
$$;
-- +goose StatementEnd

-- The account's owner is being written to: the wait begins, or, for
-- another account than before, begins again. Whether it was recorded (the
-- request is an open one to delete an account).
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_request_warned(p_id bigint, p_person uuid)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE data_requests d SET person_id = p_person, warned_at = now() WHERE d.id = p_id AND d.closed_at IS NULL AND d.kind = 'delete';
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  -- Use is written down at most once an hour: from here the next thing they
  -- do, wherever they are signed in or write, is written down at once.
  UPDATE sessions s SET last_used_at = now() - interval '1 hour' WHERE s.user_id = p_person AND s.last_used_at > now() - interval '1 hour';
  UPDATE whatsapp_bindings b SET last_active_at = now() - interval '1 hour' WHERE b.user_id = p_person AND b.last_active_at > now() - interval '1 hour';
  UPDATE telegram_bindings b SET last_active_at = now() - interval '1 hour' WHERE b.user_id = p_person AND b.last_active_at > now() - interval '1 hour';
  RETURN true;
END
$$;
-- +goose StatementEnd

-- Why an account may not be deleted for a request yet, '' when it may;
-- looked at in the transaction that deletes it, with the request locked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_request_hold(p_id bigint, p_person uuid, p_wait interval)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  d data_requests;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT * INTO d FROM data_requests r WHERE r.id = p_id FOR UPDATE;
  RETURN CASE
    WHEN d.id IS NULL OR d.closed_at IS NOT NULL OR d.kind <> 'delete' THEN 'closed'
    WHEN d.person_id IS DISTINCT FROM p_person THEN 'not_warned'
    WHEN d.warned_at > now() - p_wait THEN 'waiting'
    WHEN taskiem_person_lawful(p_person) THEN 'lawful'
    WHEN taskiem_person_last_used(p_person) > d.warned_at THEN 'used'
    ELSE '' END;
END
$$;
-- +goose StatementEnd

-- How many are due within p_days, or late, and the first day due: for the
-- server's own check. Nothing of whose they are.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_data_requests_due(p_today date, p_days int)
RETURNS TABLE (due bigint, late bigint, first_due date) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*), count(*) FILTER (WHERE d.due_on < p_today), min(d.due_on)
    FROM data_requests d WHERE d.closed_at IS NULL AND d.due_on <= p_today + p_days
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  REVOKE EXECUTE ON FUNCTION taskiem_platform_check() FROM PUBLIC;
  GRANT EXECUTE ON FUNCTION taskiem_platform_check() TO taskiem_dispatch;
  ALTER FUNCTION taskiem_person_lawful(uuid) OWNER TO taskiem_safety;
  REVOKE EXECUTE ON FUNCTION taskiem_person_lawful(uuid) FROM PUBLIC;
  GRANT EXECUTE ON FUNCTION taskiem_person_lawful(uuid) TO taskiem_dispatch;
  FOREACH f IN ARRAY ARRAY[
    'taskiem_ops_data_request_add(text, text, text, date, text)', 'taskiem_ops_data_requests(boolean)',
    'taskiem_ops_data_request_close(bigint, text, text, text, text)', 'taskiem_ops_account(text, text, uuid)',
    'taskiem_ops_data_request_warned(bigint, uuid)', 'taskiem_ops_data_request_hold(bigint, uuid, interval)',
    'taskiem_ops_data_requests_due(date, integer)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_data_requests_due(date, integer);
DROP FUNCTION taskiem_ops_data_request_hold(bigint, uuid, interval);
DROP FUNCTION taskiem_ops_data_request_warned(bigint, uuid);
DROP FUNCTION taskiem_ops_account(text, text, uuid);
DROP FUNCTION taskiem_person_lawful(uuid);
DROP FUNCTION taskiem_ops_data_request_close(bigint, text, text, text, text);
DROP FUNCTION taskiem_ops_data_requests(boolean);
DROP FUNCTION taskiem_ops_data_request_add(text, text, text, date, text);
DROP FUNCTION taskiem_platform_check();
DROP TABLE data_requests;
