-- A business whose last owner is lost
-- (docs/operator-console.md#replace-a-lost-owner): someone who proved they
-- may speak for it becomes an owner. Support asks, an Owner agrees, its
-- owners and members are told, and it takes 72 hours; an owner who uses
-- Taskiem meanwhile stops it by that alone (api/ops_owners.go).
-- +goose Up
CREATE TABLE owner_replacements (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users (id), -- the new owner
  proofs      text[] NOT NULL CHECK (cardinality(proofs) >= 2),
  note        text NOT NULL CHECK (length(note) BETWEEN 1 AND 500),
  asked_by    text NOT NULL,
  started_by  text NOT NULL,
  started_at  timestamptz NOT NULL DEFAULT now(),
  ends_at     timestamptz NOT NULL,
  stopped_at  timestamptz,
  stopped_by  text,
  stopped_why text CHECK (length(stopped_why) BETWEEN 1 AND 500),
  done_at     timestamptz,
  CHECK (num_nonnulls(stopped_at, stopped_by, stopped_why) IN (0, 3)),
  CHECK (stopped_at IS NULL OR done_at IS NULL)
);
CREATE UNIQUE INDEX owner_replacements_standing ON owner_replacements (tenant_id) WHERE stopped_at IS NULL AND done_at IS NULL;
CREATE INDEX owner_replacements_tenant ON owner_replacements (tenant_id, started_at DESC);
CREATE INDEX owner_replacements_user ON owner_replacements (user_id);
ALTER TABLE owner_replacements ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner_replacements FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON owner_replacements TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON owner_replacements TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON owner_replacements FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON owner_replacements TO taskiem_dispatch;

-- +goose StatementBegin
-- When someone last used Taskiem themselves: signed in or asked for a page
-- anywhere, or wrote to it on a chat app. Null: never.
CREATE FUNCTION taskiem_last_used(p_user uuid)
RETURNS timestamptz LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT GREATEST((SELECT max(GREATEST(s.created_at, s.last_used_at)) FROM sessions s WHERE s.user_id = p_user),
                  (SELECT max(b.last_active_at) FROM whatsapp_bindings b WHERE b.user_id = p_user),
                  (SELECT max(b.last_active_at) FROM telegram_bindings b WHERE b.user_id = p_user),
                  (SELECT max(c.last_inbound_at) FROM slack_bindings b JOIN slack_contacts c ON c.address = 'sl:' || b.team_id || ':' || b.slack_user_id
                    WHERE b.user_id = p_user AND b.verified_at IS NOT NULL))
$$;

-- A business's owners, and when each last used Taskiem.
CREATE FUNCTION taskiem_ops_owners_seen(p_tenant uuid)
RETURNS TABLE (person uuid, active boolean, locked boolean, seen_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT u.id, u.status = 'active', EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = u.id AND l.ended_at IS NULL), taskiem_last_used(u.id)
    FROM (SELECT DISTINCT m.user_id FROM memberships m WHERE m.tenant_id = p_tenant AND m.role = 'owner') o JOIN users u ON u.id = o.user_id
   ORDER BY 4 DESC NULLS LAST;
END $$;

-- Begins it. Its rules are refused with 55000, in words for staff.
CREATE FUNCTION taskiem_ops_owner_replace(p_tenant uuid, p_user uuid, p_proofs text[], p_note text, p_asked_by text, p_by text, p_wait interval, p_quiet interval)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid; v_status text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT t.status INTO v_status FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal';
  IF v_status IS NULL OR v_status = 'deleted' THEN
    RAISE EXCEPTION 'no such organisation' USING ERRCODE = 'P0002';
  ELSIF v_status <> 'active' THEN
    RAISE EXCEPTION 'the business is suspended: resume it first' USING ERRCODE = '55000';
  ELSIF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the new owner needs an account that is open' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = p_user AND l.ended_at IS NULL) THEN
    RAISE EXCEPTION 'the new owner''s account is locked' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = p_tenant AND m.user_id = p_user AND m.role = 'owner') THEN
    RAISE EXCEPTION 'they are an owner of it already' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = p_tenant AND m.role = 'owner' AND u.status = 'active'
                 AND taskiem_last_used(u.id) > now() - p_quiet) THEN
    RAISE EXCEPTION 'an owner used Taskiem in the last % days: they can add an owner themselves, in Members', extract(day FROM p_quiet) USING ERRCODE = '55000';
  END IF;
  INSERT INTO owner_replacements (tenant_id, user_id, proofs, note, asked_by, started_by, ends_at)
    VALUES (p_tenant, p_user, p_proofs, p_note, p_asked_by, p_by, now() + p_wait) RETURNING id INTO v_id;
  RETURN v_id;
END $$;

CREATE FUNCTION taskiem_ops_owner_replace_stop(p_tenant uuid, p_why text, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE owner_replacements SET stopped_at = now(), stopped_by = p_by, stopped_why = p_why
   WHERE tenant_id = p_tenant AND stopped_at IS NULL AND done_at IS NULL RETURNING id INTO v_id;
  RETURN v_id;
END $$;

-- A business's, the newest first; or, with null, all that stand.
CREATE FUNCTION taskiem_ops_owner_replacements(p_tenant uuid)
RETURNS TABLE (id uuid, tenant_id uuid, name text, person uuid, proofs text[], note text, asked_by text, started_by text, started_at timestamptz, ends_at timestamptz,
               stopped_at timestamptz, stopped_by text, stopped_why text, done_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT o.id, o.tenant_id, t.name, o.user_id, o.proofs, o.note, o.asked_by, o.started_by, o.started_at, o.ends_at, o.stopped_at, o.stopped_by, o.stopped_why, o.done_at
    FROM owner_replacements o JOIN tenants t ON t.id = o.tenant_id
   WHERE o.tenant_id = p_tenant OR p_tenant IS NULL AND o.stopped_at IS NULL AND o.done_at IS NULL
   ORDER BY o.started_at DESC LIMIT 200;
END $$;

-- What is due: those an owner came back to, and those whose wait is over.
CREATE FUNCTION taskiem_owner_replacements_due()
RETURNS TABLE (id uuid, tenant_id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.id, o.tenant_id FROM owner_replacements o
   WHERE o.stopped_at IS NULL AND o.done_at IS NULL
     AND (o.ends_at <= now() OR EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id
            WHERE m.tenant_id = o.tenant_id AND m.role = 'owner' AND u.status = 'active' AND taskiem_last_used(u.id) > o.started_at))
   ORDER BY o.ends_at LIMIT 100
$$;

-- Ends one that is due: 'back' when an owner used Taskiem since it began,
-- 'gone' when the business or the new owner's account no longer is, else
-- 'done', and the caller makes them an owner in this transaction.
CREATE FUNCTION taskiem_owner_replacement_end(p_id uuid)
RETURNS TABLE (outcome text, tenant_id uuid, person uuid)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE o owner_replacements;
BEGIN
  SELECT * INTO o FROM owner_replacements x WHERE x.id = p_id AND x.stopped_at IS NULL AND x.done_at IS NULL FOR UPDATE;
  IF o.id IS NULL THEN RETURN; END IF;
  IF EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id
              WHERE m.tenant_id = o.tenant_id AND m.role = 'owner' AND u.status = 'active' AND taskiem_last_used(u.id) > o.started_at) THEN
    UPDATE owner_replacements SET stopped_at = now(), stopped_by = 'owner', stopped_why = 'An owner used Taskiem again.' WHERE owner_replacements.id = p_id;
    RETURN QUERY SELECT 'back', o.tenant_id, o.user_id;
  ELSIF o.ends_at > now() THEN
    RETURN;
  ELSIF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = o.user_id AND u.status = 'active')
     OR EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = o.user_id AND l.ended_at IS NULL)
     OR NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = o.tenant_id AND t.status = 'active') THEN
    UPDATE owner_replacements SET stopped_at = now(), stopped_by = 'system', stopped_why = 'The business or the new owner''s account is closed, suspended or locked.' WHERE owner_replacements.id = p_id;
    RETURN QUERY SELECT 'gone', o.tenant_id, o.user_id;
  ELSE
    UPDATE owner_replacements SET done_at = now() WHERE owner_replacements.id = p_id;
    RETURN QUERY SELECT 'done', o.tenant_id, o.user_id;
  END IF;
END $$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_last_used(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_owners_seen(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_owner_replace(uuid, uuid, text[], text, text, text, interval, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_owner_replace_stop(uuid, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_owner_replacements(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_owner_replacements_due() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_owner_replacement_end(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_last_used(uuid), taskiem_ops_owners_seen(uuid), taskiem_ops_owner_replace(uuid, uuid, text[], text, text, text, interval, interval),
  taskiem_ops_owner_replace_stop(uuid, text, text), taskiem_ops_owner_replacements(uuid), taskiem_owner_replacements_due(), taskiem_owner_replacement_end(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_owners_seen(uuid), taskiem_ops_owner_replace(uuid, uuid, text[], text, text, text, interval, interval),
  taskiem_ops_owner_replace_stop(uuid, text, text), taskiem_ops_owner_replacements(uuid), taskiem_owner_replacements_due(), taskiem_owner_replacement_end(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_owner_replacement_end(uuid);
DROP FUNCTION taskiem_owner_replacements_due();
DROP FUNCTION taskiem_ops_owner_replacements(uuid);
DROP FUNCTION taskiem_ops_owner_replace_stop(uuid, text, text);
DROP FUNCTION taskiem_ops_owner_replace(uuid, uuid, text[], text, text, text, interval, interval);
DROP FUNCTION taskiem_ops_owners_seen(uuid);
DROP FUNCTION taskiem_last_used(uuid);
DROP TABLE owner_replacements;
