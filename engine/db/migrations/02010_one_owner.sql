-- One Owner alone (decision 0082, docs/operator-console.md#one-owner): what
-- takes two people is theirs to do while nobody else could approve it. What
-- can be undone is done at once; what cannot waits a day, can be stopped
-- until then, and goes through by itself. With a second Owner who can
-- approve, it takes two again. Someone who joined, or was given a role,
-- approves nothing for 24 hours.

-- +goose Up
ALTER TABLE operators ADD COLUMN approves_from timestamptz NOT NULL DEFAULT now() + interval '24 hours';
ALTER TABLE operators NO FORCE ROW LEVEL SECURITY;
UPDATE operators SET approves_from = created_at;
ALTER TABLE operators FORCE ROW LEVEL SECURITY;

-- Coming back, or being given a role one had not, begins the day again,
-- whichever function did it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_operators_new_again() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  NEW.approves_from := now() + interval '24 hours';
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER operators_new_again BEFORE UPDATE OF status, roles ON operators
  FOR EACH ROW WHEN (NEW.status = 'active' AND (OLD.status <> 'active' OR NOT NEW.roles <@ OLD.roles)) EXECUTE FUNCTION taskiem_operators_new_again();

-- Whether p_id is an Owner with no other who could approve: none that has
-- ever had a way to sign in and is past their first day. A passkey since
-- reset counts, and so does an Owner turned off within a day: neither makes
-- the one who did it alone at once. Of two new ones, the first is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_alone(p_id uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (
    SELECT 1 FROM operators o WHERE o.id = p_id AND o.status = 'active' AND 'owner' = ANY (o.roles) AND NOT EXISTS (
      SELECT 1 FROM operators x WHERE x.id <> o.id AND 'owner' = ANY (x.roles)
         AND (x.status = 'active' AND (x.approves_from <= now() OR x.approves_from <= o.approves_from)
              OR x.status <> 'active' AND x.disabled_at > now() - interval '24 hours' AND x.approves_from <= x.disabled_at)
         AND (x.oidc_subject IS NOT NULL OR EXISTS (SELECT 1 FROM operator_credentials c WHERE c.operator_id = x.id))))
$$;
-- +goose StatementEnd

-- What someone may do about requests now.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_standing(p_id uuid) RETURNS TABLE (alone boolean, approves_from timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_ops_alone(o.id), o.approves_from FROM operators o WHERE o.id = p_id
$$;
-- +goose StatementEnd

-- goes_at: when one asked for by an Owner alone goes through by itself.
-- fault: why it could not, the last time it was tried.
ALTER TABLE operator_requests
  ADD COLUMN goes_at timestamptz,
  ADD COLUMN fault text NOT NULL DEFAULT '' CHECK (length(fault) <= 1000),
  ADD COLUMN tried_at timestamptz,
  DROP CONSTRAINT operator_requests_check1,
  ADD CONSTRAINT operator_requests_two_or_alone CHECK (state NOT IN ('approved', 'refused') OR decided_by <> asked_by
    OR state = 'approved' AND goes_at IS NOT NULL AND decided_at >= goes_at);

DROP FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_request_add(p_kind text, p_target text, p_name text, p_detail jsonb, p_reason text, p_by uuid, p_goes interval)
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
  IF p_goes IS NOT NULL THEN
    -- One change to the staff at a time: an Owner added now ends this, or
    -- is added after it.
    PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
    IF NOT taskiem_ops_alone(p_by) THEN
      RAISE EXCEPTION 'another Owner can approve this, or could until a day ago: ask for it' USING ERRCODE = '55000';
    END IF;
  END IF;
  UPDATE operator_requests q SET state = 'lapsed'
   WHERE q.kind = p_kind AND q.target = p_target AND q.state = 'waiting' AND q.expires_at <= now();
  INSERT INTO operator_requests (kind, target, target_name, detail, reason, asked_by, expires_at, goes_at)
  VALUES (p_kind, p_target, left(p_name, 300), p_detail, p_reason, p_by, now() + interval '7 days', now() + p_goes)
  ON CONFLICT (kind, target) WHERE state = 'waiting' DO NOTHING RETURNING id INTO v_id;
  IF v_id IS NULL THEN
    RAISE EXCEPTION 'this has been asked for already and is waiting' USING ERRCODE = '55000';
  END IF;
  RETURN v_id;
END
$$;
-- +goose StatementEnd

DROP FUNCTION taskiem_ops_requests(boolean, uuid);
-- With p_by, only what they asked for and what is of one of p_kinds.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_requests(p_waiting boolean, p_id uuid, p_by uuid, p_kinds text[])
RETURNS TABLE (id uuid, kind text, target text, target_name text, detail jsonb, reason text, asked_by text, asked_by_id uuid, asked_by_active boolean, asked_by_roles text[],
               asked_at timestamptz, expires_at timestamptz, state text, decided_by text, decided_at timestamptz, note text, goes_at timestamptz, fault text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH q AS (SELECT r.*, CASE WHEN r.state = 'waiting' AND r.expires_at <= now() THEN 'lapsed' ELSE r.state END AS now_state FROM operator_requests r)
  SELECT q.id, q.kind, q.target, q.target_name, q.detail, q.reason, a.email, a.id, a.status = 'active', a.roles,
         q.asked_at, q.expires_at, q.now_state, d.email, q.decided_at, q.note,
         CASE WHEN q.now_state <> 'waiting' OR taskiem_ops_alone(q.asked_by) THEN q.goes_at END, q.fault
    FROM q JOIN operators a ON a.id = q.asked_by LEFT JOIN operators d ON d.id = q.decided_by
   WHERE (p_id IS NULL OR q.id = p_id) AND (p_waiting IS NULL OR (q.now_state = 'waiting') = p_waiting)
     AND (p_by IS NULL OR q.asked_by = p_by OR q.kind = ANY (p_kinds))
   ORDER BY CASE WHEN q.now_state = 'waiting' THEN q.asked_at END, q.asked_at DESC LIMIT 300
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_request_decide(p_id uuid, p_state text, p_by uuid, p_note text)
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
  IF p_state = 'refused' AND q.asked_by = p_by OR p_state = 'approved' AND q.asked_by = p_by AND (q.goes_at IS NULL OR NOT taskiem_ops_alone(p_by)) THEN
    RAISE EXCEPTION 'you asked for this: someone else decides it' USING ERRCODE = '42501';
  END IF;
  IF p_state = 'approved' AND q.asked_by = p_by AND q.goes_at > now() THEN
    RAISE EXCEPTION 'this waits a day, so that it can still be stopped' USING ERRCODE = '42501';
  END IF;
  IF p_state = 'approved' AND q.asked_by <> p_by AND v_by.approves_from > now() THEN
    RAISE EXCEPTION 'new staff approve nothing in their first 24 hours' USING ERRCODE = '42501';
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

-- Those whose day has passed, asked for by an Owner who is still alone; one
-- that could not be done is tried again every ten minutes.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_requests_due() RETURNS TABLE (id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT q.id FROM operator_requests q
   WHERE q.state = 'waiting' AND q.goes_at <= now() AND q.expires_at > now() AND (q.tried_at IS NULL OR q.tried_at < now() - interval '10 minutes')
     AND taskiem_ops_alone(q.asked_by)
   ORDER BY q.goes_at
$$;
-- +goose StatementEnd

-- Notes that one could not be done, and answers whether that is news.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_request_fault(p_id uuid, p_fault text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_was text;
BEGIN
  SELECT q.fault INTO v_was FROM operator_requests q WHERE q.id = p_id AND q.state = 'waiting' FOR UPDATE;
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  UPDATE operator_requests q SET fault = left(p_fault, 1000), tried_at = now() WHERE q.id = p_id;
  RETURN v_was = '';
END
$$;
-- +goose StatementEnd

-- The same as taskiem_ops_standing for who the record names, for the lawful
-- requests' own role, which does not read operators.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_actor_standing(p_actor text) RETURNS TABLE (id uuid, email text, alone boolean, approves_from timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.email, taskiem_ops_alone(o.id), o.approves_from FROM operators o WHERE 'operator:' || o.email = p_actor
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_actor_standing(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_actor_standing(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_actor_standing(text) TO taskiem_safety;

-- An authority's request recorded by an Owner who is alone is approved a
-- day after it was recorded.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_lawful_alone() RETURNS TABLE (id uuid, by_id uuid, by_email text, goes_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT l.id, o.id, o.email, l.recorded_at + interval '24 hours'
    FROM lawful_requests l CROSS JOIN LATERAL taskiem_ops_actor_standing(l.recorded_by) o
   WHERE l.state = 'recorded' AND o.alone
$$;
-- +goose StatementEnd
ALTER TABLE lawful_requests DROP CONSTRAINT lawful_requests_check1,
  ADD CONSTRAINT lawful_requests_two_or_a_day CHECK (approved_by IS NULL OR approved_by <> recorded_by OR approved_at >= recorded_at + interval '24 hours');
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_lawful_step(p_id uuid, p_step text, p_by text, p_n int, p_text text, p_at timestamptz) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l lawful_requests%ROWTYPE;
BEGIN
  PERFORM taskiem_moderator_check();
  IF COALESCE(p_by, '') = '' THEN
    RAISE EXCEPTION 'an operator is named' USING ERRCODE = '22023';
  END IF;
  SELECT * INTO l FROM lawful_requests WHERE id = p_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such request' USING ERRCODE = 'P0002';
  END IF;
  IF p_step = 'approve' THEN
    IF l.state <> 'recorded' THEN
      RAISE EXCEPTION 'only a recorded request is approved' USING ERRCODE = '55000';
    END IF;
    PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
    IF l.recorded_by = p_by AND NOT EXISTS (SELECT 1 FROM taskiem_ops_lawful_alone() a WHERE a.id = p_id AND a.goes_at <= now()) THEN
      RAISE EXCEPTION 'a second operator approves: not the one who recorded it' USING ERRCODE = '42501';
    END IF;
    IF l.recorded_by <> p_by AND EXISTS (SELECT 1 FROM taskiem_ops_actor_standing(p_by) o WHERE o.approves_from > now()) THEN
      RAISE EXCEPTION 'new staff approve nothing in their first 24 hours' USING ERRCODE = '42501';
    END IF;
    UPDATE lawful_requests SET state = 'approved', approved_by = p_by, approved_at = now() WHERE id = p_id;
  ELSIF p_step = 'answered' THEN
    IF l.state NOT IN ('approved', 'answered') THEN
      RAISE EXCEPTION 'a request is answered only once a second operator approved it' USING ERRCODE = '55000';
    END IF;
    UPDATE lawful_requests SET state = 'answered', answered_by = p_by, answered_at = now(), messages_given = p_n WHERE id = p_id;
  ELSIF p_step = 'refuse' THEN
    IF l.state NOT IN ('recorded', 'approved') OR COALESCE(btrim(p_text), '') = '' THEN
      RAISE EXCEPTION 'an unanswered request is refused, with why' USING ERRCODE = '55000';
    END IF;
    UPDATE lawful_requests SET state = 'refused', answered_by = p_by, answered_at = now(), refused_reason = btrim(p_text) WHERE id = p_id;
  ELSIF p_step = 'told' THEN
    IF p_at IS NULL AND COALESCE(btrim(p_text), '') = '' THEN
      RAISE EXCEPTION 'say when the person was told, or why the law forbids telling them' USING ERRCODE = '22023';
    END IF;
    UPDATE lawful_requests SET told_at = p_at, not_told_reason = CASE WHEN p_at IS NULL THEN btrim(p_text) END WHERE id = p_id;
  ELSE
    RAISE EXCEPTION 'no such step' USING ERRCODE = '22023';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_staff_off(p_id uuid, p_by uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
  v_by operators%ROWTYPE;
BEGIN
  -- Two Owners turning each other off at once: the second finds itself off.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v_by FROM operators o WHERE o.id = p_by;
  IF v_by.status IS DISTINCT FROM 'active' OR NOT 'owner' = ANY (v_by.roles) THEN
    RAISE EXCEPTION 'only an Owner turns someone off' USING ERRCODE = '42501';
  END IF;
  IF p_id = p_by THEN
    RAISE EXCEPTION 'you cannot turn yourself off: another Owner does' USING ERRCODE = '42501';
  END IF;
  SELECT * INTO v FROM operators o WHERE o.id = p_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such person' USING ERRCODE = 'P0002';
  END IF;
  IF v.status <> 'active' THEN
    RAISE EXCEPTION '% is turned off already', v.email USING ERRCODE = '55000';
  END IF;
  IF 'owner' = ANY (v.roles) AND v_by.approves_from > now() THEN
    RAISE EXCEPTION 'a new Owner cannot turn another off in their first 24 hours' USING ERRCODE = '42501';
  END IF;
  PERFORM taskiem_ops_operator_disable(v.email, 'operator:' || v_by.email);
  RETURN v.email;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_ops_alone(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_standing(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_requests(boolean, uuid, uuid, text[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_requests_due() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_request_fault(uuid, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_lawful_alone() OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_alone(uuid),
  taskiem_ops_standing(uuid),
  taskiem_ops_request_add(text, text, text, jsonb, text, uuid, interval),
  taskiem_ops_requests(boolean, uuid, uuid, text[]),
  taskiem_ops_requests_due(),
  taskiem_ops_request_fault(uuid, text),
  taskiem_ops_lawful_alone() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_standing(uuid),
  taskiem_ops_request_add(text, text, text, jsonb, text, uuid, interval),
  taskiem_ops_requests(boolean, uuid, uuid, text[]),
  taskiem_ops_requests_due(),
  taskiem_ops_request_fault(uuid, text),
  taskiem_ops_lawful_alone() TO taskiem_app;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_staff_off(p_id uuid, p_by uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
  v_by operators%ROWTYPE;
BEGIN
  -- Two Owners turning each other off at once: the second finds itself off.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v_by FROM operators o WHERE o.id = p_by;
  IF v_by.status IS DISTINCT FROM 'active' OR NOT 'owner' = ANY (v_by.roles) THEN
    RAISE EXCEPTION 'only an Owner turns someone off' USING ERRCODE = '42501';
  END IF;
  IF p_id = p_by THEN
    RAISE EXCEPTION 'you cannot turn yourself off: another Owner does' USING ERRCODE = '42501';
  END IF;
  SELECT * INTO v FROM operators o WHERE o.id = p_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such person' USING ERRCODE = 'P0002';
  END IF;
  IF v.status <> 'active' THEN
    RAISE EXCEPTION '% is turned off already', v.email USING ERRCODE = '55000';
  END IF;
  PERFORM taskiem_ops_operator_disable(v.email, 'operator:' || v_by.email);
  RETURN v.email;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_lawful_step(p_id uuid, p_step text, p_by text, p_n int, p_text text, p_at timestamptz) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l lawful_requests%ROWTYPE;
BEGIN
  PERFORM taskiem_moderator_check();
  IF COALESCE(p_by, '') = '' THEN
    RAISE EXCEPTION 'an operator is named' USING ERRCODE = '22023';
  END IF;
  SELECT * INTO l FROM lawful_requests WHERE id = p_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such request' USING ERRCODE = 'P0002';
  END IF;
  IF p_step = 'approve' THEN
    IF l.state <> 'recorded' THEN
      RAISE EXCEPTION 'only a recorded request is approved' USING ERRCODE = '55000';
    END IF;
    IF l.recorded_by = p_by THEN
      RAISE EXCEPTION 'a second operator approves: not the one who recorded it' USING ERRCODE = '42501';
    END IF;
    UPDATE lawful_requests SET state = 'approved', approved_by = p_by, approved_at = now() WHERE id = p_id;
  ELSIF p_step = 'answered' THEN
    IF l.state NOT IN ('approved', 'answered') THEN
      RAISE EXCEPTION 'a request is answered only once a second operator approved it' USING ERRCODE = '55000';
    END IF;
    UPDATE lawful_requests SET state = 'answered', answered_by = p_by, answered_at = now(), messages_given = p_n WHERE id = p_id;
  ELSIF p_step = 'refuse' THEN
    IF l.state NOT IN ('recorded', 'approved') OR COALESCE(btrim(p_text), '') = '' THEN
      RAISE EXCEPTION 'an unanswered request is refused, with why' USING ERRCODE = '55000';
    END IF;
    UPDATE lawful_requests SET state = 'refused', answered_by = p_by, answered_at = now(), refused_reason = btrim(p_text) WHERE id = p_id;
  ELSIF p_step = 'told' THEN
    IF p_at IS NULL AND COALESCE(btrim(p_text), '') = '' THEN
      RAISE EXCEPTION 'say when the person was told, or why the law forbids telling them' USING ERRCODE = '22023';
    END IF;
    UPDATE lawful_requests SET told_at = p_at, not_told_reason = CASE WHEN p_at IS NULL THEN btrim(p_text) END WHERE id = p_id;
  ELSE
    RAISE EXCEPTION 'no such step' USING ERRCODE = '22023';
  END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE lawful_requests DROP CONSTRAINT lawful_requests_two_or_a_day,
  ADD CONSTRAINT lawful_requests_check1 CHECK (approved_by IS NULL OR approved_by <> recorded_by) NOT VALID;
DROP FUNCTION taskiem_ops_lawful_alone();
DROP FUNCTION taskiem_ops_actor_standing(text);
DROP FUNCTION taskiem_ops_request_fault(uuid, text);
DROP FUNCTION taskiem_ops_requests_due();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_request_decide(p_id uuid, p_state text, p_by uuid, p_note text)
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
DROP FUNCTION taskiem_ops_requests(boolean, uuid, uuid, text[]);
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
DROP FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid, interval);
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
ALTER FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_requests(boolean, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid), taskiem_ops_requests(boolean, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_request_add(text, text, text, jsonb, text, uuid), taskiem_ops_requests(boolean, uuid) TO taskiem_app;
ALTER TABLE operator_requests DROP CONSTRAINT operator_requests_two_or_alone, DROP COLUMN goes_at, DROP COLUMN fault, DROP COLUMN tried_at,
  ADD CONSTRAINT operator_requests_check1 CHECK (state NOT IN ('approved', 'refused') OR decided_by <> asked_by) NOT VALID;
DROP FUNCTION taskiem_ops_standing(uuid);
DROP FUNCTION taskiem_ops_alone(uuid);
DROP TRIGGER operators_new_again ON operators;
DROP FUNCTION taskiem_operators_new_again();
ALTER TABLE operators DROP COLUMN approves_from;
