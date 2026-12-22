-- A person who shows their number shows it "to someone they chat with or
-- added" (people-chatting.md). taskiem_people_phone (01682) asked only
-- that the caller had a copy of a chat with them, which anyone makes by
-- opening one. It now asks for the owner's side as the API does
-- (getPeopleChat, people.NumberShownToTx): the chat is no longer a
-- request (either copy accepted, as taskiem_people_between counts
-- chatting), or the owner added the caller to their contacts. The
-- caller's own account must be in use too, as reaching the chat asks
-- (taskiem_people_reach_try), and no business is in scope.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_people_phone(p_peer uuid) RETURNS text
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  me uuid := taskiem_person_scope();
  v text;
BEGIN
  IF me IS NULL OR taskiem_person_business() IS NOT NULL OR cardinality(COALESCE(taskiem_tenant_scope(), '{}'::uuid[])) > 0 THEN
    RAISE EXCEPTION 'for a person''s own transaction' USING ERRCODE = '42501';
  END IF;
  SELECT p.number INTO v FROM user_phones p
    JOIN person_profiles f ON f.person_id = p.user_id AND f.active AND NOT f.deleted AND NOT f.suspended
   WHERE p.user_id = p_peer AND p_peer <> me
     AND EXISTS (SELECT 1 FROM person_profiles mine WHERE mine.person_id = me AND mine.active AND NOT mine.deleted)
     AND EXISTS (SELECT 1 FROM people_chats c WHERE c.person_id = me AND c.peer_id = p_peer)
     AND EXISTS (SELECT 1 FROM person_privacy s WHERE s.person_id = p_peer AND s.show_number)
     AND (EXISTS (SELECT 1 FROM person_contacts k WHERE k.person_id = p_peer AND k.contact_id = me)
          OR EXISTS (SELECT 1 FROM people_chats c
                      WHERE ((c.person_id = me AND c.peer_id = p_peer) OR (c.person_id = p_peer AND c.peer_id = me))
                        AND c.accepted_at IS NOT NULL))
     AND NOT EXISTS (SELECT 1 FROM people_blocks b
                      WHERE (b.person_id = me AND b.blocked_id = p_peer) OR (b.person_id = p_peer AND b.blocked_id = me));
  RETURN v;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- 01682's body.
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
