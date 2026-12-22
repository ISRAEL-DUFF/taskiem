-- A person who blocks a business has stopped its messages. The way back
-- into the person's copy (taskiem_customer_reach) refused a new message
-- after the Block, and not an edit: the business could still change the
-- words of a reply it had sent, and the person's copy took them. An edit
-- writes to the person as a new message does, so it is refused the same
-- way. Nothing else of the function changes.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_reach(p_tenant uuid, p_person uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_stopped timestamptz;
  v_found boolean;
BEGIN
  -- A person's own transaction never reaches a person: after the door it
  -- has the business in scope, and would open someone else's copy.
  IF taskiem_person_scope() IS NOT NULL
     OR (taskiem_person_business() IS NOT NULL AND taskiem_person_reached() IS NULL) THEN
    RAISE EXCEPTION 'the way back is for the business''s own transaction' USING ERRCODE = '42501';
  END IF;
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  IF p_action NOT IN ('customer.message', 'customer.read', 'customer.block', 'customer.typing', 'customer.link', 'customer.whatsapp',
      'customer_chat.message.edit') THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, person_blocked_at INTO v_found, v_stopped FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF NOT COALESCE(v_found, false) THEN
    RAISE EXCEPTION 'no conversation with that customer in the app' USING ERRCODE = 'P0002';
  END IF;
  -- A new message, and new words in one already sent: both write to the
  -- person's copy, so neither passes after the person's Block.
  IF v_stopped IS NOT NULL AND p_action IN ('customer.message', 'customer.whatsapp', 'customer_chat.message.edit') THEN
    RAISE EXCEPTION 'this customer has stopped messages' USING ERRCODE = '42501', HINT = 'stopped';
  END IF;
  IF p_action <> 'customer.read' AND p_action <> 'customer.typing' THEN
    PERFORM taskiem_audit_append(p_tenant, COALESCE(p_detail ->> 'actor_type', 'system'), COALESCE(p_detail ->> 'actor', 'system'), p_action,
      p_person::text, (COALESCE(p_detail, '{}') - 'actor' - 'actor_type') || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_reach', p_person::text, true);
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_reach(p_tenant uuid, p_person uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_stopped timestamptz;
  v_found boolean;
BEGIN
  -- A person's own transaction never reaches a person: after the door it
  -- has the business in scope, and would open someone else's copy.
  IF taskiem_person_scope() IS NOT NULL
     OR (taskiem_person_business() IS NOT NULL AND taskiem_person_reached() IS NULL) THEN
    RAISE EXCEPTION 'the way back is for the business''s own transaction' USING ERRCODE = '42501';
  END IF;
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'tenant % not in scope', p_tenant USING ERRCODE = '42501';
  END IF;
  IF p_action NOT IN ('customer.message', 'customer.read', 'customer.block', 'customer.typing', 'customer.link', 'customer.whatsapp',
      'customer_chat.message.edit') THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, person_blocked_at INTO v_found, v_stopped FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF NOT COALESCE(v_found, false) THEN
    RAISE EXCEPTION 'no conversation with that customer in the app' USING ERRCODE = 'P0002';
  END IF;
  IF v_stopped IS NOT NULL AND p_action IN ('customer.message', 'customer.whatsapp') THEN
    RAISE EXCEPTION 'this customer has stopped messages' USING ERRCODE = '42501', HINT = 'stopped';
  END IF;
  IF p_action <> 'customer.read' AND p_action <> 'customer.typing' THEN
    PERFORM taskiem_audit_append(p_tenant, COALESCE(p_detail ->> 'actor_type', 'system'), COALESCE(p_detail ->> 'actor', 'system'), p_action,
      p_person::text, (COALESCE(p_detail, '{}') - 'actor' - 'actor_type') || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_reach', p_person::text, true);
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd
