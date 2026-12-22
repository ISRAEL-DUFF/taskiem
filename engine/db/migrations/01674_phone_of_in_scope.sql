-- A person's phone number, for their own account page
-- (taskiem_auth_phone_of, 00448). It answered for any user id, whoever
-- asked: with no scope, in another person's scope, or in the scope of a
-- business that had never been given the number. It now answers in the
-- person's own scope (taskiem_person_scope), or to a business in scope
-- that already has the person as a customer (a conversation of theirs
-- with it), and refuses anyone else. Every caller reads it one of those
-- two ways.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_phone_of(p_user uuid)
RETURNS text LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_user IS NULL THEN
    RETURN NULL;
  END IF;
  IF p_user IS NOT DISTINCT FROM taskiem_person_scope()
     OR EXISTS (SELECT 1 FROM customer_conversations c WHERE c.person_id = p_user AND c.tenant_id = ANY (taskiem_tenant_scope())) THEN
    RETURN (SELECT p.number FROM user_phones p WHERE p.user_id = p_user);
  END IF;
  RAISE EXCEPTION 'a person''s phone number is their own' USING ERRCODE = '42501';
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_phone_of(p_user uuid)
RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.number FROM user_phones p WHERE p.user_id = p_user
$$;
-- +goose StatementEnd
