-- What one of Taskiem's staff asks for and another approves (decision
-- 0078, docs/operator-console.md#two-people). One table for every kind;
-- what a kind does is the API's (api/ops_requests.go), in the transaction
-- that approves it. That nobody approves their own, that one lapses, and
-- that it is decided once, are held here.
-- +goose Up
CREATE TABLE operator_requests (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind        text NOT NULL CHECK (kind ~ '^[a-z]+(\.[a-z]+)+$' AND length(kind) <= 60),
  target      text NOT NULL CHECK (length(target) BETWEEN 1 AND 254),
  target_name text NOT NULL DEFAULT '' CHECK (length(target_name) <= 300),
  detail      jsonb NOT NULL DEFAULT '{}',
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 1000),
  asked_by    uuid NOT NULL REFERENCES operators(id),
  asked_at    timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  state       text NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'approved', 'refused', 'withdrawn', 'lapsed')),
  decided_by  uuid REFERENCES operators(id),
  decided_at  timestamptz,
  note        text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
  CHECK ((state IN ('waiting', 'lapsed')) = (decided_by IS NULL) AND (decided_by IS NULL) = (decided_at IS NULL)),
  CHECK (state NOT IN ('approved', 'refused') OR decided_by <> asked_by),
  CHECK (state <> 'withdrawn' OR decided_by = asked_by),
  CHECK (expires_at <= asked_at + interval '7 days')
);
-- The same thing waits once.
CREATE UNIQUE INDEX operator_requests_waiting ON operator_requests (kind, target) WHERE state = 'waiting';
CREATE INDEX operator_requests_asked ON operator_requests (asked_at DESC);
ALTER TABLE operator_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE operator_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON operator_requests TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON operator_requests TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON operator_requests FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON operator_requests TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_request_add(p_kind text, p_target text, p_name text, p_detail jsonb, p_reason text, p_by uuid)
RETURNS uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_id uuid;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM operators o WHERE o.id = p_by AND o.status = 'active') THEN
    RAISE EXCEPTION 'this account is turned off' USING ERRCODE = '42501';
  END IF;
  IF p_kind LIKE 'staff.%' AND EXISTS (SELECT 1 FROM operators o WHERE o.id = p_by AND o.email = p_target) THEN
    RAISE EXCEPTION 'nobody changes their own role' USING ERRCODE = '42501';
  END IF;
  UPDATE operator_requests q SET state = 'lapsed'
   WHERE q.kind = p_kind AND q.target = p_target AND q.state = 'waiting' AND q.expires_at <= now();
  INSERT INTO operator_requests (kind, target, target_name, detail, reason, asked_by, expires_at)
  VALUES (p_kind, p_target, left(p_name, 300), p_detail, p_reason, p_by, now() + interval '7 days')
  ON CONFLICT (kind, target) WHERE state = 'waiting' DO NOTHING RETURNING id INTO v_id;
  IF v_id IS NULL THEN
    RAISE EXCEPTION 'this has been asked for already and is waiting' USING ERRCODE = '55000';
  END IF;
  RETURN v_id;
END
$$;
-- +goose StatementEnd

-- One whose week has passed reads as lapsed, whether or not it is marked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_requests(p_waiting boolean, p_id uuid)
RETURNS TABLE (id uuid, kind text, target text, target_name text, detail jsonb, reason text, asked_by text, asked_by_id uuid, asked_by_active boolean, asked_by_roles text[],
               asked_at timestamptz, expires_at timestamptz, state text, decided_by text, decided_at timestamptz, note text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH q AS (SELECT r.*, CASE WHEN r.state = 'waiting' AND r.expires_at <= now() THEN 'lapsed' ELSE r.state END AS now_state FROM operator_requests r)
  SELECT q.id, q.kind, q.target, q.target_name, q.detail, q.reason, a.email, a.id, a.status = 'active', a.roles,
         q.asked_at, q.expires_at, q.now_state, d.email, q.decided_at, q.note
    FROM q JOIN operators a ON a.id = q.asked_by LEFT JOIN operators d ON d.id = q.decided_by
   WHERE (p_id IS NULL OR q.id = p_id) AND (p_waiting IS NULL OR (q.now_state = 'waiting') = p_waiting)
   ORDER BY CASE WHEN q.now_state = 'waiting' THEN q.asked_at END, q.asked_at DESC LIMIT 300
$$;
-- +goose StatementEnd

-- Decides one, once: the caller does what it asks for in the same
-- transaction, or neither happens.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_request_decide(p_id uuid, p_state text, p_by uuid, p_note text)
RETURNS void LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  q operator_requests%ROWTYPE;
  v_by operators%ROWTYPE;
BEGIN
  -- One change to the staff at a time (as adding and turning off), and
  -- before any row is held: an Owner who is being turned off now approves
  -- nothing.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO q FROM operator_requests r WHERE r.id = p_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such request' USING ERRCODE = 'P0002';
  END IF;
  IF q.state <> 'waiting' OR q.expires_at <= now() THEN
    RAISE EXCEPTION 'this request is % already', CASE WHEN q.state = 'waiting' THEN 'lapsed' ELSE q.state END USING ERRCODE = '55000';
  END IF;
  SELECT * INTO v_by FROM operators o WHERE o.id = p_by AND o.status = 'active' FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'this account is turned off' USING ERRCODE = '42501';
  END IF;
  IF p_state = 'withdrawn' AND q.asked_by <> p_by THEN
    RAISE EXCEPTION 'only the person who asked can take a request back' USING ERRCODE = '42501';
  END IF;
  IF p_state IN ('approved', 'refused') AND q.asked_by = p_by THEN
    RAISE EXCEPTION 'you asked for this: someone else decides it' USING ERRCODE = '42501';
  END IF;
  IF q.kind LIKE 'staff.%' AND q.target = v_by.email THEN
    RAISE EXCEPTION 'nobody decides about their own role' USING ERRCODE = '42501';
  END IF;
  IF p_state = 'approved' THEN
    IF NOT EXISTS (SELECT 1 FROM operators o WHERE o.id = q.asked_by AND o.status = 'active') THEN
      RAISE EXCEPTION 'the person who asked for this has been turned off: refuse it, and ask again if it is still needed' USING ERRCODE = '55000';
    END IF;
    -- Staff and their roles are the Owners', whatever the API's table says.
    IF q.kind LIKE 'staff.%' AND NOT 'owner' = ANY (v_by.roles) THEN
      RAISE EXCEPTION 'only an Owner approves this' USING ERRCODE = '42501';
    END IF;
    IF q.kind LIKE 'staff.%' AND NOT EXISTS (SELECT 1 FROM operators o WHERE o.id = q.asked_by AND 'owner' = ANY (o.roles)) THEN
      RAISE EXCEPTION 'the person who asked for this is not an Owner any more: refuse it, and ask again if it is still needed' USING ERRCODE = '55000';
    END IF;
  END IF;
  UPDATE operator_requests r SET state = p_state, decided_by = p_by, decided_at = now(), note = p_note WHERE r.id = p_id;
END
$$;
-- +goose StatementEnd

-- Turning someone off, here or from the CLI, ends what they asked for and
-- what was asked about them: neither can be approved if they come back.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_requests_end() RETURNS trigger
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  UPDATE operator_requests q SET state = 'lapsed'
   WHERE q.state = 'waiting' AND (q.asked_by = NEW.id OR q.kind LIKE 'staff.%' AND q.target = NEW.email);
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_requests_end() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_requests_end() FROM PUBLIC;
CREATE TRIGGER operators_off_requests AFTER UPDATE OF status ON operators
  FOR EACH ROW WHEN (OLD.status = 'active' AND NEW.status <> 'active') EXECUTE FUNCTION taskiem_ops_requests_end();

-- Suspending or resuming a business settles what waits about it: an old
-- request does not lift a newer suspension. Called before the business is
-- changed, with the lock every decision takes, so neither waits on the other.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_requests_settle(p_tenant uuid) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  UPDATE operator_requests q SET state = 'lapsed'
   WHERE q.state = 'waiting' AND q.kind IN ('business.suspend', 'business.resume') AND q.target = p_tenant::text;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_requests_settle(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_requests_settle(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_requests_settle(uuid) TO taskiem_app;

ALTER FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_requests(boolean, uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_request_decide(uuid, text, uuid, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid), taskiem_ops_requests(boolean, uuid),
  taskiem_ops_request_decide(uuid, text, uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid), taskiem_ops_requests(boolean, uuid),
  taskiem_ops_request_decide(uuid, text, uuid, text) TO taskiem_app;

-- +goose Down
DROP TRIGGER operators_off_requests ON operators;
DROP FUNCTION taskiem_ops_requests_end();
DROP FUNCTION taskiem_ops_requests_settle(uuid);
DROP FUNCTION taskiem_ops_request_decide(uuid, text, uuid, text);
DROP FUNCTION taskiem_ops_requests(boolean, uuid);
DROP FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid);
DROP TABLE operator_requests;
