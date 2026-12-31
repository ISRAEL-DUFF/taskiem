-- +goose Up
-- A group's admins are told when someone waits to join by its link
-- (docs/spec/people-chatting.md, "Push"): once while anyone is waiting,
-- not once each. The asker in scope, whose own request is waiting, queues
-- one push for each admin now in the group who has not muted it, with
-- pushes of groups on (person_notify), no block between them either way,
-- a device of their own that takes pushes for You now (p_kinds), and no
-- one else waiting already whom that admin was told of. The title (the
-- group's name) and words are the server's. Answers how many were queued,
-- which the API never tells the asker.
-- +goose StatementBegin
CREATE FUNCTION taskiem_group_waiting_push(p_group uuid, p_kinds text[], p_title text, p_body text)
RETURNS int
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_person_scope();
  v_tag text := 'group-waiting:' || p_group::text;
  n int;
BEGIN
  IF v_me IS NULL OR taskiem_person_business() IS NOT NULL OR cardinality(COALESCE(taskiem_tenant_scope(), '{}'::uuid[])) > 0 THEN
    RAISE EXCEPTION 'a wait to join is told by the one waiting' USING ERRCODE = '42501';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM group_join_requests r WHERE r.group_id = p_group AND r.person_id = v_me) THEN
    RETURN 0;
  END IF;
  WITH rcpt AS (
    SELECT m.person_id
      FROM group_members m
     WHERE m.group_id = p_group AND m.left_at IS NULL AND m.role = 'admin' AND m.person_id <> v_me AND NOT m.muted
       AND COALESCE((SELECT o.groups FROM person_notify o WHERE o.person_id = m.person_id), true)
       AND NOT EXISTS (SELECT 1 FROM people_blocks b WHERE (b.person_id = m.person_id AND b.blocked_id = v_me) OR (b.person_id = v_me AND b.blocked_id = m.person_id))
       AND NOT EXISTS (SELECT 1 FROM group_join_requests r WHERE r.group_id = p_group AND r.person_id <> v_me
                         AND NOT EXISTS (SELECT 1 FROM people_blocks b WHERE (b.person_id = m.person_id AND b.blocked_id = r.person_id)
                                                                          OR (b.person_id = r.person_id AND b.blocked_id = m.person_id)))
       AND EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.tenant_id IS NULL AND s.user_id = m.person_id AND 'you' = ANY (s.kinds)
                     AND s.kind = ANY (p_kinds) AND s.failed_since IS NULL AND s.unreached_since IS NULL
                     AND (s.device_id IS NULL OR taskiem_push_device_live(s.user_id, s.device_id)))
  ), older AS (
    DELETE FROM push_outbox o USING rcpt r WHERE o.tenant_id IS NULL AND o.user_id = r.person_id AND o.tag = v_tag
  )
  INSERT INTO push_outbox (id, tenant_id, user_id, kind, title, body, link, tag)
  SELECT gen_random_uuid(), NULL, r.person_id, 'group', left(p_title, 200), left(p_body, 1000), '/you/groups/' || p_group::text, v_tag
    FROM rcpt r;
  GET DIAGNOSTICS n = ROW_COUNT;
  IF n > 0 THEN
    PERFORM pg_notify('push_outbox', '');
  END IF;
  RETURN n;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_group_waiting_push(uuid, text[], text, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_group_waiting_push(uuid, text[], text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_group_waiting_push(uuid, text[], text, text) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_group_waiting_push(uuid, text[], text, text);
