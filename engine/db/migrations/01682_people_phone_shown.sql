-- The phone of someone a person chats with (taskiem_people_phone, 00471)
-- answered whenever the two had a chat. Whether its owner chose to show
-- the number, and whether either had blocked the other, was asked by the
-- API before it called. Those checks are now the function's own, so it
-- answers the same whoever calls it: the owner shows their number
-- (person_privacy.show_number), neither has blocked the other, and the
-- owner's account is not suspended. The API's checks stay.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_people_phone(p_peer uuid) RETURNS text
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  me uuid := taskiem_person_scope();
  v text;
BEGIN
  IF me IS NULL THEN
    RAISE EXCEPTION 'for a person''s own transaction' USING ERRCODE = '42501';
  END IF;
  SELECT p.number INTO v FROM user_phones p
    JOIN person_profiles f ON f.person_id = p.user_id AND f.active AND NOT f.deleted AND NOT f.suspended
   WHERE p.user_id = p_peer
     AND EXISTS (SELECT 1 FROM people_chats c WHERE c.person_id = me AND c.peer_id = p_peer)
     AND EXISTS (SELECT 1 FROM person_privacy s WHERE s.person_id = p_peer AND s.show_number)
     AND NOT EXISTS (SELECT 1 FROM people_blocks b
                      WHERE (b.person_id = me AND b.blocked_id = p_peer) OR (b.person_id = p_peer AND b.blocked_id = me));
  RETURN v;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- 00471's body.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_people_phone(p_peer uuid) RETURNS text
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v text;
BEGIN
  IF taskiem_person_scope() IS NULL THEN
    RAISE EXCEPTION 'for a person''s own transaction' USING ERRCODE = '42501';
  END IF;
  SELECT p.number INTO v FROM user_phones p JOIN person_profiles f ON f.person_id = p.user_id AND f.active AND NOT f.deleted
   WHERE p.user_id = p_peer
     AND EXISTS (SELECT 1 FROM people_chats c WHERE c.person_id = taskiem_person_scope() AND c.peer_id = p_peer);
  RETURN v;
END
$$;
-- +goose StatementEnd
