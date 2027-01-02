-- People chatting with people: a group's newest mark without row-level
-- security's check on each member's row (docs/spec/people-chatting.md, "As
-- built: stage 5b, load test", fix 1).
--
-- The ticks' wake-up asked for max(marks_at) per group under member_read,
-- meaning to stop at the newest row of group_members_marks. Postgres
-- guesses that policy lets almost no row through, so once the table has
-- been analysed (as it is on any live server) it reads every member of the
-- group instead, checking each. taskiem_group_newest_mark checks the person
-- in scope once, as member_read does, and reads the newest mark alone;
-- anyone else is answered NULL, as member_read hid every row from them.

-- +goose Up
GRANT SELECT (marks_at) ON group_members TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_group_newest_mark(p_group uuid, p_since timestamptz) RETURNS timestamptz
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT CASE WHEN taskiem_group_member(p_group)
    THEN (SELECT m.marks_at FROM group_members m
           WHERE m.group_id = p_group AND m.marks_at > p_since AND m.person_id <> taskiem_person_scope()
           ORDER BY m.marks_at DESC LIMIT 1) END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_group_newest_mark(uuid, timestamptz) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_group_newest_mark(uuid, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_group_newest_mark(uuid, timestamptz) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_group_newest_mark(uuid, timestamptz);
REVOKE SELECT (marks_at) ON group_members FROM taskiem_dispatch;
