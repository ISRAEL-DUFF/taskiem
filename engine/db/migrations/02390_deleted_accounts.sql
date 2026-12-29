-- Deleting an account also takes the emails it asked to confirm, the phones
-- that paid with a fingerprint, its Slack account, its authenticator and
-- its devices for notifications, also those of businesses that are gone.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_person_delete(p_person uuid, p_key bytea)
RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint := 0;
  m bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'an account is deleted by its own person' USING ERRCODE = '42501';
  END IF;
  IF current_setting('app.person_business', true) IS NOT NULL AND current_setting('app.person_business', true) <> '' THEN
    RAISE EXCEPTION 'a door is open in this transaction' USING ERRCODE = '42501';
  END IF;
  PERFORM 1 FROM users WHERE id = p_person AND status = 'active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such account' USING ERRCODE = 'P0002';
  END IF;
  IF EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted'
              WHERE m.user_id = p_person AND m.role = 'owner') THEN
    RAISE EXCEPTION 'the person owns a business' USING ERRCODE = '55000', HINT = 'owns_business';
  END IF;
  IF EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted'
              WHERE m.user_id = p_person) THEN
    RAISE EXCEPTION 'the person has a role in a business' USING ERRCODE = '55000', HINT = 'in_business';
  END IF;
  IF length(p_key) = 32 THEN
    DELETE FROM customer_phone_index i USING user_phones p
     WHERE p.user_id = p_person AND i.phone_hash = sha256(p_key || convert_to('phone-index:' || p.number, 'UTF8'));
    GET DIAGNOSTICS m = ROW_COUNT;
    n := n + m;
  END IF;
  n := n + taskiem_person_orders_release(p_person);
  UPDATE storefront_orders o SET person_id = NULL WHERE o.person_id = p_person;
  UPDATE customer_conversations c SET person_id = NULL, person_left_at = now() WHERE c.person_id = p_person;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_person AND s.revoked_at IS NULL;
  DELETE FROM user_phones WHERE user_id = p_person;
  DELETE FROM user_devices WHERE user_id = p_person;
  DELETE FROM second_proof_links WHERE user_id = p_person;
  DELETE FROM phone_codes WHERE user_id = p_person;
  DELETE FROM webauthn_credentials WHERE user_id = p_person;
  DELETE FROM whatsapp_pins WHERE user_id = p_person;
  DELETE FROM whatsapp_bindings WHERE user_id = p_person;
  DELETE FROM telegram_bindings WHERE user_id = p_person;
  DELETE FROM people_requests WHERE sender_id = p_person OR recipient_id = p_person;
  -- What signs them in or reaches them elsewhere, and the emails they gave.
  DELETE FROM email_verifications WHERE user_id = p_person;
  DELETE FROM pay_keys WHERE user_id = p_person;
  DELETE FROM slack_bindings WHERE user_id = p_person;
  DELETE FROM member_mfa WHERE user_id = p_person;
  DELETE FROM push_subscriptions WHERE user_id = p_person;
  RETURN n;
END
$$;
-- +goose StatementEnd

-- Those deleted before this. FORCE row security would hide every row from
-- the tables' owner.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  ALTER TABLE users NO FORCE ROW LEVEL SECURITY;
  FOREACH t IN ARRAY ARRAY['email_verifications', 'pay_keys', 'slack_bindings', 'member_mfa', 'push_subscriptions'] LOOP
    EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('DELETE FROM %I x USING users u WHERE u.id = x.user_id AND u.deleted_at IS NOT NULL', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
  END LOOP;
  ALTER TABLE users FORCE ROW LEVEL SECURITY;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_person_delete(p_person uuid, p_key bytea)
RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint := 0;
  m bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'an account is deleted by its own person' USING ERRCODE = '42501';
  END IF;
  IF current_setting('app.person_business', true) IS NOT NULL AND current_setting('app.person_business', true) <> '' THEN
    RAISE EXCEPTION 'a door is open in this transaction' USING ERRCODE = '42501';
  END IF;
  PERFORM 1 FROM users WHERE id = p_person AND status = 'active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such account' USING ERRCODE = 'P0002';
  END IF;
  IF EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted'
              WHERE m.user_id = p_person AND m.role = 'owner') THEN
    RAISE EXCEPTION 'the person owns a business' USING ERRCODE = '55000', HINT = 'owns_business';
  END IF;
  IF EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted'
              WHERE m.user_id = p_person) THEN
    RAISE EXCEPTION 'the person has a role in a business' USING ERRCODE = '55000', HINT = 'in_business';
  END IF;
  IF length(p_key) = 32 THEN
    DELETE FROM customer_phone_index i USING user_phones p
     WHERE p.user_id = p_person AND i.phone_hash = sha256(p_key || convert_to('phone-index:' || p.number, 'UTF8'));
    GET DIAGNOSTICS m = ROW_COUNT;
    n := n + m;
  END IF;
  n := n + taskiem_person_orders_release(p_person);
  UPDATE storefront_orders o SET person_id = NULL WHERE o.person_id = p_person;
  UPDATE customer_conversations c SET person_id = NULL, person_left_at = now() WHERE c.person_id = p_person;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_person AND s.revoked_at IS NULL;
  DELETE FROM user_phones WHERE user_id = p_person;
  DELETE FROM user_devices WHERE user_id = p_person;
  DELETE FROM second_proof_links WHERE user_id = p_person;
  DELETE FROM phone_codes WHERE user_id = p_person;
  DELETE FROM webauthn_credentials WHERE user_id = p_person;
  DELETE FROM whatsapp_pins WHERE user_id = p_person;
  DELETE FROM whatsapp_bindings WHERE user_id = p_person;
  DELETE FROM telegram_bindings WHERE user_id = p_person;
  DELETE FROM people_requests WHERE sender_id = p_person OR recipient_id = p_person;
  RETURN n;
END
$$;
-- +goose StatementEnd
