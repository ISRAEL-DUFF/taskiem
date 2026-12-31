-- Support cases and notes (docs/operator-console.md#support-cases): what
-- someone asked Taskiem for help with, what was answered, and what staff
-- wrote for each other. A case is a person's, or, for someone with no
-- account, has where they wrote from. Staff reach these in the platform
-- chain's scope, where what they do is audited; a person reaches their own
-- in their person scope, and never a note.
--
-- What is written is sealed by the server (api/support_box.go) under a key
-- the platform's KMS root key seals: the database never has the words.
-- +goose Up
CREATE TABLE support_boxes (
  id         uuid PRIMARY KEY,
  box_key    text NOT NULL,
  kms_key    text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE support_cases (
  id            bigint GENERATED ALWAYS AS IDENTITY (START WITH 1001) PRIMARY KEY,
  ref           uuid NOT NULL UNIQUE,
  box_id        uuid NOT NULL REFERENCES support_boxes (id),
  sealed        bytea NOT NULL,         -- its subject, and where they wrote from when they have no account
  about         text NOT NULL CHECK (about IN ('orders', 'money', 'account', 'messages', 'workflows', 'billing', 'other')),
  source        text NOT NULL CHECK (source IN ('staff', 'web', 'app', 'whatsapp', 'telegram')),
  person_id     uuid,
  tenant_id     uuid,
  -- open: they wait for us. waiting: we wait for them.
  state         text NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'waiting', 'closed')),
  assignee      uuid REFERENCES operators (id),
  opened_at     timestamptz NOT NULL DEFAULT now(),
  reply_due_at  timestamptz NOT NULL,   -- the first reply, in support hours
  replied_at    timestamptz,            -- the first reply
  waiting_since timestamptz,            -- they wait for us since
  updated_at    timestamptz NOT NULL DEFAULT now(),
  closed_at     timestamptz,
  CHECK ((state = 'open') = (waiting_since IS NOT NULL)),
  CHECK ((state = 'closed') = (closed_at IS NOT NULL))
);
CREATE INDEX support_cases_open ON support_cases (waiting_since) WHERE state = 'open';
CREATE INDEX support_cases_person ON support_cases (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX support_cases_tenant ON support_cases (tenant_id) WHERE tenant_id IS NOT NULL;
CREATE INDEX support_cases_updated ON support_cases (updated_at);

CREATE TABLE support_entries (
  id       uuid PRIMARY KEY,
  case_id  bigint NOT NULL REFERENCES support_cases (id) ON DELETE CASCADE,
  at       timestamptz NOT NULL DEFAULT clock_timestamp(),
  -- message: from them. reply: to them. note and event: for staff alone.
  kind     text NOT NULL CHECK (kind IN ('message', 'reply', 'note', 'event')),
  written_by text NOT NULL,             -- 'person', or the operator
  box_id   uuid REFERENCES support_boxes (id),
  sealed   bytea,                       -- what was written
  event    text CHECK (length(event) <= 300), -- or what happened
  sent_to  text[],                      -- a reply: the ways it went, once known
  CHECK ((kind = 'event') = (event IS NOT NULL) AND (kind = 'event') = (sealed IS NULL) AND (sealed IS NULL) = (box_id IS NULL))
);
CREATE INDEX support_entries_case ON support_entries (case_id, at);

-- What staff wrote about a business or a person, for each other.
CREATE TABLE staff_notes (
  id         uuid PRIMARY KEY,
  tenant_id  uuid,
  person_id  uuid,
  at         timestamptz NOT NULL DEFAULT now(),
  written_by text NOT NULL,
  box_id     uuid NOT NULL REFERENCES support_boxes (id),
  sealed     bytea NOT NULL,
  CHECK (num_nonnulls(tenant_id, person_id) = 1)
);
CREATE INDEX staff_notes_tenant ON staff_notes (tenant_id, at) WHERE tenant_id IS NOT NULL;
CREATE INDEX staff_notes_person ON staff_notes (person_id, at) WHERE person_id IS NOT NULL;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['support_boxes', 'support_cases', 'support_entries', 'staff_notes'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY no_direct_access ON %I TO taskiem_app USING (false) WITH CHECK (false)', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO taskiem_dispatch', t);
  END LOOP;
END $$;
-- +goose StatementEnd

-- The key to seal with now (null p_id), a new one being made each month, or
-- the one something was sealed with. It opens with the platform's KMS alone.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_box(p_id uuid) RETURNS TABLE (id uuid, box_key text, kms_key text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT b.id, b.box_key, b.kms_key FROM support_boxes b
   WHERE CASE WHEN p_id IS NULL THEN b.created_at > now() - interval '30 days' ELSE b.id = p_id END ORDER BY b.created_at DESC, b.id LIMIT 1
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_support_box_add(p_id uuid, p_box_key text, p_kms_key text) RETURNS void
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO support_boxes (id, box_key, kms_key) VALUES (p_id, p_box_key, p_kms_key)
$$;
-- +goose StatementEnd

-- Who on the staff answers cases: the roles that have case.manage
-- (engine/ops/roles.go). A case left with anyone else is nobody's.
-- +goose StatementBegin
CREATE FUNCTION taskiem_answers_cases(p_status text, p_roles text[]) RETURNS boolean
LANGUAGE sql IMMUTABLE AS $$ SELECT p_status = 'active' AND p_roles && ARRAY['owner', 'support', 'finance'] $$;
-- +goose StatementEnd

-- A case, and the first thing said in it: by the person (p_person in their
-- own scope), or written down by staff. The same p_entry again is the same
-- question sent twice: nothing is made, and it gives the first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_open(p_ref uuid, p_entry uuid, p_box uuid, p_sealed bytea, p_body bytea, p_about text, p_source text, p_person uuid, p_tenant uuid, p_due timestamptz, p_by text, p_assignee uuid)
RETURNS TABLE (number bigint, due timestamptz, made boolean) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v support_cases;
BEGIN
  IF p_source = 'staff' THEN
    PERFORM taskiem_platform_check();
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_entry::text));
  ELSIF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a case is opened by its person' USING ERRCODE = '42501';
  ELSE
    -- One at a time, so that the count below holds.
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_person::text));
  END IF;
  SELECT c.* INTO v FROM support_entries e JOIN support_cases c ON c.id = e.case_id
   WHERE e.id = p_entry AND c.person_id IS NOT DISTINCT FROM p_person AND (c.source = 'staff') = (p_source = 'staff');
  IF v.id IS NOT NULL THEN
    RETURN QUERY SELECT v.id, v.reply_due_at, false;
    RETURN;
  END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry) THEN RAISE EXCEPTION 'this id was used for another message' USING ERRCODE = '55000'; END IF;
  -- Those that wait for us, not those we answered.
  IF p_source <> 'staff' AND (SELECT count(*) FROM support_cases c WHERE c.person_id = p_person AND c.state = 'open') >= 5 THEN
    RAISE EXCEPTION 'you have 5 questions open with us already: write in one of them' USING ERRCODE = '55000';
  END IF;
  IF p_tenant IS NOT NULL AND NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal' AND t.status <> 'deleted'
      AND (p_source = 'staff' OR EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = t.id AND m.user_id = p_person))) THEN
    IF p_source = 'staff' THEN RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002'; END IF;
    p_tenant := NULL;  -- where they were signed in is not a business of theirs
  END IF;
  INSERT INTO support_cases (ref, box_id, sealed, about, source, person_id, tenant_id, reply_due_at, waiting_since, assignee)
    VALUES (p_ref, p_box, p_sealed, p_about, p_source, p_person, p_tenant, p_due, now(), p_assignee) RETURNING * INTO v;
  INSERT INTO support_entries (id, case_id, kind, written_by, box_id, sealed) VALUES (p_entry, v.id, 'message', p_by, p_box, p_body);
  RETURN QUERY SELECT v.id, v.reply_due_at, true;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_cases(p_state text, p_assignee uuid, p_person uuid, p_tenant uuid, p_limit int, p_offset int)
RETURNS TABLE (id bigint, ref uuid, box_id uuid, sealed bytea, about text, source text, person_id uuid, person_name text, tenant_id uuid, tenant_name text, state text, assignee uuid, assignee_email text,
  opened_at timestamptz, reply_due_at timestamptz, replied_at timestamptz, waiting_since timestamptz, updated_at timestamptz, closed_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT c.id, c.ref, c.box_id, c.sealed, c.about, c.source, c.person_id,
         COALESCE((SELECT p.name FROM person_profiles p WHERE p.person_id = c.person_id), ''),
         c.tenant_id, (SELECT t.name FROM tenants t WHERE t.id = c.tenant_id), c.state, o.id, o.email,
         c.opened_at, c.reply_due_at, c.replied_at, c.waiting_since, c.updated_at, c.closed_at
    FROM support_cases c LEFT JOIN operators o ON o.id = c.assignee AND taskiem_answers_cases(o.status, o.roles)
   WHERE CASE p_state WHEN 'all' THEN true WHEN 'unassigned' THEN c.state <> 'closed' AND o.id IS NULL ELSE c.state = p_state END
     AND (p_assignee IS NULL OR o.id = p_assignee AND c.state <> 'closed')
     AND (p_person IS NULL OR c.person_id = p_person) AND (p_tenant IS NULL OR c.tenant_id = p_tenant)
   ORDER BY c.closed_at DESC NULLS FIRST, (c.state = 'open') DESC, c.waiting_since, c.updated_at DESC, c.id LIMIT p_limit OFFSET p_offset;
END
$$;
-- +goose StatementEnd

-- One case with all that was said in it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_case(p_id bigint) RETURNS jsonb
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v jsonb;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT to_jsonb(c) - 'assignee' || jsonb_build_object(
    'person_name', COALESCE((SELECT p.name FROM person_profiles p WHERE p.person_id = c.person_id), ''),
    'tenant_name', (SELECT t.name FROM tenants t WHERE t.id = c.tenant_id),
    'assignee', o.id, 'assignee_email', o.email,
    'entries', (SELECT COALESCE(jsonb_agg(to_jsonb(e) - 'case_id' ORDER BY e.at, e.id), '[]') FROM support_entries e WHERE e.case_id = c.id))
    INTO v FROM support_cases c LEFT JOIN operators o ON o.id = c.assignee AND taskiem_answers_cases(o.status, o.roles) WHERE c.id = p_id;
  RETURN v;
END
$$;
-- +goose StatementEnd

-- Refuses when the person wrote in a case after p_seen, the last thing
-- whoever answers or closes it saw there.
-- +goose StatementBegin
CREATE FUNCTION taskiem_case_unread(p_id bigint, p_seen uuid) RETURNS void
LANGUAGE plpgsql STABLE SET search_path = public, pg_temp AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.case_id = p_id AND e.kind = 'message'
      AND e.at > COALESCE((SELECT s.at FROM support_entries s WHERE s.id = p_seen AND s.case_id = p_id), '-infinity')) THEN
    RAISE EXCEPTION 'they wrote again since you opened this case: read it first' USING ERRCODE = '55000';
  END IF;
END
$$;
-- +goose StatementEnd

-- What staff add to a case. A reply waits for the person, or closes it; it
-- is looked after by whoever answers first. p_seen is the last thing they
-- saw in it: a reply is refused when the person wrote since. The same
-- p_entry again is the same reply sent twice: false, and nothing is done.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_case_add(p_entry uuid, p_id bigint, p_kind text, p_box uuid, p_body bytea, p_operator uuid, p_by text, p_close boolean, p_seen uuid)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_state text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT c.state INTO v_state FROM support_cases c WHERE c.id = p_id FOR UPDATE;
  IF v_state IS NULL THEN RAISE EXCEPTION 'no such case' USING ERRCODE = 'P0002'; END IF;
  IF p_kind NOT IN ('reply', 'note') THEN RAISE EXCEPTION 'staff write a reply or a note' USING ERRCODE = '22023'; END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry AND e.case_id = p_id AND e.kind = p_kind AND e.written_by = p_by) THEN RETURN false; END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry) THEN RAISE EXCEPTION 'this id was used for another message' USING ERRCODE = '55000'; END IF;
  IF p_kind = 'reply' AND v_state = 'closed' THEN
    RAISE EXCEPTION 'this case is closed: open it again to write in it' USING ERRCODE = '55000';
  END IF;
  IF p_kind = 'reply' THEN PERFORM taskiem_case_unread(p_id, p_seen); END IF;
  INSERT INTO support_entries (id, case_id, kind, written_by, box_id, sealed) VALUES (p_entry, p_id, p_kind, p_by, p_box, p_body);
  IF p_kind = 'note' THEN
    UPDATE support_cases SET updated_at = now() WHERE id = p_id;
    RETURN true;
  END IF;
  UPDATE support_cases c SET state = CASE WHEN p_close THEN 'closed' ELSE 'waiting' END, closed_at = CASE WHEN p_close THEN now() END,
         waiting_since = NULL, replied_at = COALESCE(c.replied_at, now()), updated_at = now(),
         assignee = CASE WHEN EXISTS (SELECT 1 FROM operators o WHERE o.id = c.assignee AND taskiem_answers_cases(o.status, o.roles)) THEN c.assignee ELSE p_operator END
   WHERE c.id = p_id;
  IF p_close THEN
    INSERT INTO support_entries (id, case_id, kind, written_by, event) VALUES (gen_random_uuid(), p_id, 'event', p_by, 'Closed');
  END IF;
  RETURN true;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_case_sent(p_entry uuid, p_sent text[]) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE support_entries SET sent_to = p_sent WHERE id = p_entry AND kind = 'reply';
END
$$;
-- +goose StatementEnd

-- Closes a case with nothing said, when the person wrote nothing after
-- p_seen, or opens it again: whether it changed.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_case_state(p_id bigint, p_closed boolean, p_by text, p_seen uuid) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_state text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT c.state INTO v_state FROM support_cases c WHERE c.id = p_id FOR UPDATE;
  IF v_state IS NULL THEN RAISE EXCEPTION 'no such case' USING ERRCODE = 'P0002'; END IF;
  IF (v_state = 'closed') = p_closed THEN RETURN false; END IF;
  IF p_closed THEN PERFORM taskiem_case_unread(p_id, p_seen); END IF;
  UPDATE support_cases SET state = CASE WHEN p_closed THEN 'closed' ELSE 'open' END, closed_at = CASE WHEN p_closed THEN now() END,
         waiting_since = CASE WHEN NOT p_closed THEN now() END, updated_at = now() WHERE id = p_id;
  INSERT INTO support_entries (id, case_id, kind, written_by, event) VALUES (gen_random_uuid(), p_id, 'event', p_by, CASE WHEN p_closed THEN 'Closed' ELSE 'Opened again' END);
  RETURN true;
END
$$;
-- +goose StatementEnd

-- Who looks after a case; nobody with a null p_to. Whether it changed.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_case_assign(p_id bigint, p_to uuid, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v support_cases; v_email text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT * INTO v FROM support_cases c WHERE c.id = p_id FOR UPDATE;
  IF v.id IS NULL THEN RAISE EXCEPTION 'no such case' USING ERRCODE = 'P0002'; END IF;
  IF v.state = 'closed' THEN RAISE EXCEPTION 'this case is closed' USING ERRCODE = '55000'; END IF;
  IF p_to IS NOT NULL THEN
    SELECT o.email INTO v_email FROM operators o WHERE o.id = p_to AND taskiem_answers_cases(o.status, o.roles);
    IF v_email IS NULL THEN RAISE EXCEPTION 'nobody who answers cases has this id' USING ERRCODE = 'P0002'; END IF;
  END IF;
  IF v.assignee IS NOT DISTINCT FROM p_to THEN RETURN false; END IF;
  UPDATE support_cases SET assignee = p_to, updated_at = now() WHERE id = p_id;
  INSERT INTO support_entries (id, case_id, kind, written_by, event)
    VALUES (gen_random_uuid(), p_id, 'event', p_by, CASE WHEN p_to IS NULL THEN 'Left for anyone' ELSE 'Given to ' || v_email END);
  RETURN true;
END
$$;
-- +goose StatementEnd

-- What waits for staff, for Home: how many, how many past the time for a
-- first reply, and since when the oldest waits.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_cases_waiting()
RETURNS TABLE (waiting bigint, late bigint, oldest timestamptz) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*), count(*) FILTER (WHERE c.replied_at IS NULL AND c.reply_due_at < now()), min(c.waiting_since) FROM support_cases c WHERE c.state = 'open'
$$;
-- +goose StatementEnd

-- Notes about a business or a person, the newest first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_notes(p_tenant uuid, p_person uuid)
RETURNS TABLE (id uuid, at timestamptz, written_by text, box_id uuid, sealed bytea)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT n.id, n.at, n.written_by, n.box_id, n.sealed FROM staff_notes n WHERE n.tenant_id = p_tenant OR n.person_id = p_person ORDER BY n.at DESC, n.id LIMIT 100;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_note_add(p_id uuid, p_tenant uuid, p_person uuid, p_box uuid, p_body bytea, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal' UNION ALL SELECT 1 FROM users u WHERE u.id = p_person AND u.deleted_at IS NULL) THEN
    RAISE EXCEPTION 'nobody to write a note about has this id' USING ERRCODE = 'P0002';
  END IF;
  INSERT INTO staff_notes (id, tenant_id, person_id, box_id, sealed, written_by) VALUES (p_id, p_tenant, p_person, p_box, p_body, p_by);
END
$$;
-- +goose StatementEnd

-- Takes a note away: one's own, or anyone's for an Owner.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_note_remove(p_id uuid, p_by text, p_any boolean)
RETURNS TABLE (tenant_id uuid, person_id uuid, written_by text) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY DELETE FROM staff_notes n WHERE n.id = p_id AND (p_any OR n.written_by = p_by) RETURNING n.tenant_id, n.person_id, n.written_by;
END
$$;
-- +goose StatementEnd

-- --- the person's side: their own cases, in their own scope ---

-- One of them with its messages and replies, or (null) the list, the last
-- touched first. Who on the staff wrote is not in it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_mine(p_id bigint) RETURNS jsonb
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE(jsonb_agg(x.j ORDER BY x.at DESC, x.id DESC), '[]') FROM (
    SELECT c.id, last.at, jsonb_build_object('id', c.id, 'ref', c.ref, 'box_id', c.box_id, 'sealed', c.sealed, 'about', c.about, 'state', c.state, 'opened_at', c.opened_at, 'at', last.at,
        'reply_due_at', CASE WHEN c.replied_at IS NULL AND c.state = 'open' THEN c.reply_due_at END,
        'entries', CASE WHEN p_id IS NULL THEN jsonb_build_array(jsonb_build_object('id', last.id, 'at', last.at, 'mine', last.kind = 'message', 'box_id', last.box_id, 'sealed', last.sealed))
          ELSE (SELECT jsonb_agg(jsonb_build_object('id', e.id, 'at', e.at, 'mine', e.kind = 'message', 'box_id', e.box_id, 'sealed', e.sealed) ORDER BY e.at, e.id)
                  FROM support_entries e WHERE e.case_id = c.id AND e.kind IN ('message', 'reply')) END) AS j
      FROM support_cases c CROSS JOIN LATERAL (SELECT e.* FROM support_entries e WHERE e.case_id = c.id AND e.kind IN ('message', 'reply') ORDER BY e.at DESC, e.id DESC LIMIT 1) last
     WHERE c.person_id = taskiem_person_scope() AND (p_id IS NULL OR c.id = p_id) ORDER BY last.at DESC LIMIT 50) x
$$;
-- +goose StatementEnd

-- The person writes in their case, which opens it again if it was closed:
-- how it was before, and who looks after it, to be told. The same p_entry
-- again is the same message sent twice: nothing is added, and "open" says
-- that nobody is to be told.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_write(p_entry uuid, p_id bigint, p_box uuid, p_body bytea) RETURNS TABLE (was text, assignee_email text)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v support_cases;
BEGIN
  SELECT * INTO v FROM support_cases c WHERE c.id = p_id AND c.person_id = taskiem_person_scope() FOR UPDATE;
  IF v.id IS NULL THEN RAISE EXCEPTION 'no such question' USING ERRCODE = 'P0002'; END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry AND e.case_id = p_id AND e.kind = 'message') THEN
    RETURN QUERY SELECT 'open'::text, NULL::text;
    RETURN;
  END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry) THEN RAISE EXCEPTION 'this id was used for another message' USING ERRCODE = '55000'; END IF;
  IF (SELECT count(*) FROM support_entries e WHERE e.case_id = p_id AND e.kind = 'message' AND e.at > now() - interval '1 hour') >= 20 THEN
    RAISE EXCEPTION 'that is many messages in an hour: we have them, and will answer' USING ERRCODE = '55000';
  END IF;
  IF v.state = 'closed' THEN
    INSERT INTO support_entries (id, case_id, kind, written_by, event) VALUES (gen_random_uuid(), p_id, 'event', 'person', 'Opened again');
  END IF;
  INSERT INTO support_entries (id, case_id, kind, written_by, box_id, sealed) VALUES (p_entry, p_id, 'message', 'person', p_box, p_body);
  UPDATE support_cases c SET state = 'open', closed_at = NULL, waiting_since = COALESCE(c.waiting_since, now()), updated_at = now() WHERE c.id = p_id;
  RETURN QUERY SELECT v.state, (SELECT o.email FROM operators o WHERE o.id = v.assignee AND taskiem_answers_cases(o.status, o.roles));
END
$$;
-- +goose StatementEnd

-- An account is deleted: what its person wrote to us, and what staff wrote
-- about them, go with it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_forget() RETURNS void
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM support_cases c WHERE c.person_id = taskiem_person_scope();
  DELETE FROM staff_notes n WHERE n.person_id = taskiem_person_scope();
$$;
-- +goose StatementEnd

-- Closes the cases we answered that nobody touched for p_after, and says so
-- in each; how many. Its person opens one again by writing in it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_settle(p_after interval) RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH done AS (UPDATE support_cases c SET state = 'closed', closed_at = now(), updated_at = now()
                 WHERE c.state = 'waiting' AND c.updated_at < now() - GREATEST(p_after, interval '7 days') RETURNING c.id),
       said AS (INSERT INTO support_entries (id, case_id, kind, written_by, event)
                SELECT gen_random_uuid(), d.id, 'event', 'taskiem', 'Closed by itself: answered, and nothing more was written' FROM done d RETURNING 1)
  SELECT count(*) FROM said
$$;
-- +goose StatementEnd

-- Cases closed for longer than p_keep; how many went.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_purge(p_keep interval) RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM support_boxes b WHERE b.created_at < now() - interval '60 days' AND NOT EXISTS (SELECT 1 FROM support_cases c WHERE c.box_id = b.id)
    AND NOT EXISTS (SELECT 1 FROM support_entries e WHERE e.box_id = b.id) AND NOT EXISTS (SELECT 1 FROM staff_notes n WHERE n.box_id = b.id);
  WITH gone AS (DELETE FROM support_cases c WHERE c.closed_at < now() - GREATEST(p_keep, interval '30 days') RETURNING 1) SELECT count(*) FROM gone
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_support_open(uuid, uuid, uuid, bytea, bytea, text, text, uuid, uuid, timestamptz, text, uuid)', 'taskiem_ops_cases(text, uuid, uuid, uuid, int, int)', 'taskiem_ops_case(bigint)',
    'taskiem_ops_case_add(uuid, bigint, text, uuid, bytea, uuid, text, boolean, uuid)', 'taskiem_ops_case_sent(uuid, text[])', 'taskiem_ops_case_state(bigint, boolean, text, uuid)', 'taskiem_ops_case_assign(bigint, uuid, text)',
    'taskiem_ops_cases_waiting()', 'taskiem_ops_notes(uuid, uuid)', 'taskiem_ops_note_add(uuid, uuid, uuid, uuid, bytea, text)', 'taskiem_ops_note_remove(uuid, text, boolean)',
    'taskiem_support_box(uuid)', 'taskiem_support_box_add(uuid, text, text)', 'taskiem_support_mine(bigint)', 'taskiem_support_write(uuid, bigint, uuid, bytea)', 'taskiem_support_forget()', 'taskiem_support_settle(interval)', 'taskiem_support_purge(interval)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
-- Used by the functions above alone.
REVOKE EXECUTE ON FUNCTION taskiem_answers_cases(text, text[]), taskiem_case_unread(bigint, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_answers_cases(text, text[]), taskiem_case_unread(bigint, uuid) TO taskiem_dispatch;

-- +goose Down
DROP FUNCTION taskiem_support_box(uuid), taskiem_support_box_add(uuid, text, text), taskiem_support_purge(interval), taskiem_support_settle(interval), taskiem_support_forget(), taskiem_support_write(uuid, bigint, uuid, bytea), taskiem_support_mine(bigint), taskiem_ops_note_remove(uuid, text, boolean),
  taskiem_ops_note_add(uuid, uuid, uuid, uuid, bytea, text), taskiem_ops_notes(uuid, uuid), taskiem_ops_cases_waiting(), taskiem_ops_case_assign(bigint, uuid, text), taskiem_ops_case_state(bigint, boolean, text, uuid),
  taskiem_ops_case_sent(uuid, text[]), taskiem_ops_case_add(uuid, bigint, text, uuid, bytea, uuid, text, boolean, uuid), taskiem_ops_case(bigint), taskiem_ops_cases(text, uuid, uuid, uuid, int, int),
  taskiem_support_open(uuid, uuid, uuid, bytea, bytea, text, text, uuid, uuid, timestamptz, text, uuid), taskiem_answers_cases(text, text[]), taskiem_case_unread(bigint, uuid);
DROP TABLE staff_notes, support_entries, support_cases, support_boxes;
