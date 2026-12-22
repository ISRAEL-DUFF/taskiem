-- Two readers trusted a row the business could write itself.
--
-- A conversation that names a person (customer_conversations.person_id)
-- is what lets the business back into that person's own copy
-- (taskiem_customer_reach), and let it read their account's phone
-- (taskiem_auth_phone_of, 01674). The table's policy asks only that the
-- row is the business's own, so a business could write a row naming any
-- person.
--
-- A row now names a person only when that person is the one writing,
-- through the door into this business (taskiem_customer_enter), or has
-- an order with the business made in the app (storefront_orders.person_id),
-- which is when the business may write first. It is a trigger and not
-- column grants: the app role holds the table's INSERT and UPDATE as a
-- whole, and column grants would be a list of every other column, to be
-- kept in step by each later migration that adds one.
--
-- And the phone of a person's account is read in their own scope alone.
-- A business holds the number its customer gave it, sealed on their
-- conversation and their orders; nothing in the product read the
-- account's number for a business.
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_conversation_person_guard() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.person_id IS NULL THEN
    RETURN NEW;
  END IF;
  IF TG_OP = 'UPDATE' AND NEW.person_id IS NOT DISTINCT FROM OLD.person_id AND NEW.tenant_id = OLD.tenant_id THEN
    RETURN NEW;
  END IF;
  IF NEW.person_id = taskiem_person_scope() AND NEW.tenant_id = taskiem_person_business() THEN
    RETURN NEW;
  END IF;
  IF EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = NEW.tenant_id AND o.person_id = NEW.person_id) THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'a conversation names a person who opened it or ordered in the app' USING ERRCODE = '42501';
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_conversation_person_guard() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_conversation_person_guard() FROM PUBLIC;
CREATE TRIGGER conversation_person_guard BEFORE INSERT OR UPDATE OF person_id, tenant_id ON customer_conversations
  FOR EACH ROW EXECUTE FUNCTION taskiem_conversation_person_guard();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_phone_of(p_user uuid)
RETURNS text LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_user IS NULL THEN
    RETURN NULL;
  END IF;
  IF p_user IS NOT DISTINCT FROM taskiem_person_scope() THEN
    RETURN (SELECT p.number FROM user_phones p WHERE p.user_id = p_user);
  END IF;
  RAISE EXCEPTION 'a person''s phone number is their own' USING ERRCODE = '42501';
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER conversation_person_guard ON customer_conversations;
DROP FUNCTION taskiem_conversation_person_guard();
-- 01674's body.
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
