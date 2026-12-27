-- Closing the account of someone in a business (docs/runbooks/
-- people-moderators.md). An account that owns a business, or has a role in
-- one, cannot be deleted: the business's records name it. A moderator's
-- closure of one came due, failed, and failed again every ten minutes,
-- where nobody saw. Now it waits: said once in the audit chain, shown to
-- moderators with why, and carried out once the role ends. One that fails
-- for another reason is shown the same way.
-- +goose Up
CREATE TABLE people_closure_waits (
  action_id  uuid PRIMARY KEY REFERENCES people_moderation(id) ON DELETE CASCADE,
  why        text NOT NULL CHECK (why IN ('owns_business', 'in_business', 'failed')),
  since      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE people_closure_waits ENABLE ROW LEVEL SECURITY;
ALTER TABLE people_closure_waits FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON people_closure_waits TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY safety_all ON people_closure_waits TO taskiem_safety USING (true) WITH CHECK (true);
REVOKE ALL ON people_closure_waits FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON people_closure_waits TO taskiem_safety;

-- A person's role in businesses, as it keeps their account from being
-- deleted (taskiem_person_delete): owns_business, in_business, or null.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_in_business(p_person uuid) RETURNS text
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN (SELECT CASE WHEN bool_or(m.role = 'owner') THEN 'owns_business' WHEN count(*) > 0 THEN 'in_business' END
            FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' WHERE m.user_id = p_person);
END
$$;
-- +goose StatementEnd

-- What a due closure waits for, null when nothing; p_failed is one that
-- was tried and failed. news is whether that is new, to be said once.
-- +goose StatementBegin
CREATE FUNCTION taskiem_people_closure_wait(p_action uuid, p_failed boolean)
RETURNS TABLE (why text, news boolean) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
DECLARE
  v_why text;
BEGIN
  PERFORM taskiem_moderator_check();
  SELECT COALESCE(taskiem_ops_people_in_business(m.person_id), CASE WHEN p_failed THEN 'failed' END) INTO v_why
    FROM people_moderation m WHERE m.id = p_action AND m.action = 'close' AND m.closed_at IS NULL AND m.lifted_at IS NULL;
  IF v_why IS NULL THEN
    -- Tried next: one that failed before stays shown until it is done.
    DELETE FROM people_closure_waits w WHERE w.action_id = p_action AND w.why <> 'failed';
    RETURN;
  END IF;
  INSERT INTO people_closure_waits AS w (action_id, why) VALUES (p_action, v_why)
  ON CONFLICT (action_id) DO UPDATE SET why = EXCLUDED.why, since = now() WHERE w.why <> EXCLUDED.why;
  RETURN QUERY SELECT v_why, FOUND;
END
$$;
-- +goose StatementEnd

-- The closures that wait, the longest first: one person's, or everyone's.
-- The businesses are named, for a moderator to say whose owner to ask.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_people_closure_waits(p_person uuid)
RETURNS TABLE (action_id uuid, person_id uuid, name text, why text, since timestamptz, businesses text[])
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT w.action_id, m.person_id, COALESCE(p.name, ''), w.why, w.since,
         ARRAY(SELECT t.name FROM memberships b JOIN tenants t ON t.id = b.tenant_id AND t.status <> 'deleted'
                WHERE b.user_id = m.person_id GROUP BY t.id, t.name ORDER BY bool_or(b.role = 'owner') DESC, t.name)
    FROM people_closure_waits w JOIN people_moderation m ON m.id = w.action_id LEFT JOIN person_profiles p ON p.person_id = m.person_id
   WHERE m.closed_at IS NULL AND m.lifted_at IS NULL AND (p_person IS NULL OR m.person_id = p_person)
   ORDER BY w.since LIMIT 500;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_people_in_business(uuid)', 'taskiem_people_closure_wait(uuid, boolean)', 'taskiem_ops_people_closure_waits(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_safety', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_people_closure_waits(uuid);
DROP FUNCTION taskiem_people_closure_wait(uuid, boolean);
DROP FUNCTION taskiem_ops_people_in_business(uuid);
DROP TABLE people_closure_waits;
