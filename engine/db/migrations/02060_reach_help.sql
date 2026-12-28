-- Messages and addresses, for staff
-- (docs/operator-console.md#messages-and-addresses): whose form an address
-- is, a person's phones and browsers that take notifications, and
-- unlocking someone's sign-in codes. The rest is read in the business's
-- own scope (api/ops_reach.go).
-- +goose Up
GRANT SELECT (id, platform, created_at, last_sent_at, last_ok_at) ON push_subscriptions TO taskiem_dispatch;

CREATE INDEX customer_messages_failed ON customer_messages (tenant_id, created_at) WHERE delivery = 'failed';

-- A test from staff (kind test) goes to every device of a member's in a
-- business, whatever kinds it takes.
ALTER TABLE push_outbox DROP CONSTRAINT push_outbox_kind_check;
ALTER TABLE push_outbox ADD CONSTRAINT push_outbox_kind_check CHECK (kind IN ('business', 'customers', 'orders', 'approvals', 'alerts', 'you', 'person', 'request', 'group', 'group_invite', 'test'));

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_form_of(p_form text) RETURNS TABLE (tenant_id uuid, endpoint_id uuid)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT e.tenant_id, e.id FROM form_endpoints e WHERE e.public_id = p_form;
END
$$;
-- +goose StatementEnd

-- A person's devices, of their own side and in each business: what they
-- are and whether pushes reach them. Never an address, a key or the name
-- they gave it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_devices(p_person uuid)
RETURNS TABLE (tenant_id uuid, business text, kind text, platform text, created_at timestamptz, last_sent_at timestamptz, last_ok_at timestamptz, failed_since timestamptz, signed_in boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, s.kind, s.platform, s.created_at, s.last_sent_at, s.last_ok_at,
      LEAST(s.failed_since, s.unreached_since), s.device_id IS NULL OR taskiem_push_device_live(s.user_id, s.device_id)
    FROM push_subscriptions s LEFT JOIN tenants t ON t.id = s.tenant_id
   WHERE s.user_id = p_person AND (t.id IS NULL OR t.status = 'active')
   ORDER BY s.tenant_id IS NOT NULL, t.name, s.created_at LIMIT 50;
END
$$;
-- +goose StatementEnd

-- Lets a person ask for a code again, when wrong tries or too many codes
-- stopped them: how many of their codes were stopped. No code is told, and
-- one already sent ends, so an unlock gives nobody more tries at it. Codes
-- that guard something already signed in (a PIN, a new number, a payment)
-- stay locked for their hour.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_codes_unlock(p_person uuid) RETURNS int
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_number text;
  n int;
  total int;
BEGIN
  PERFORM taskiem_platform_check();
  -- The number a sign-in code finds them by, as taskiem_ops_person.
  SELECT x.number INTO v_number FROM (
    SELECT p.number, 1 AS n FROM user_phones p WHERE p.user_id = p_person
    UNION ALL SELECT b.number, 2 FROM whatsapp_bindings b WHERE b.user_id = p_person AND b.dormant_at IS NULL
    UNION ALL SELECT b.number, 3 FROM telegram_bindings b WHERE b.user_id = p_person AND b.dormant_at IS NULL AND b.number IS NOT NULL) x ORDER BY x.n LIMIT 1;
  UPDATE phone_codes c SET locked_until = NULL, failures = 0, sends = 0, expires_at = LEAST(c.expires_at, now())
   WHERE c.purpose = 'sign_in' AND (c.user_id = p_person OR c.user_id IS NULL AND c.number = v_number)
     AND (c.locked_until > now() OR c.window_start > now() - interval '1 hour' AND c.sends >= 5);
  GET DIAGNOSTICS total = ROW_COUNT;
  UPDATE chat_signin_codes c SET locked_until = NULL, failures = 0, strikes = 0, strike_at = NULL, sends = 0, expires_at = LEAST(c.expires_at, now())
   WHERE c.user_id = p_person AND (c.locked_until > now() OR c.window_start > now() - interval '1 hour' AND c.sends >= 5);
  GET DIAGNOSTICS n = ROW_COUNT;
  total := total + n;
  UPDATE whatsapp_otps c SET failures = 0, sends = 0, expires_at = LEAST(c.expires_at, now())
   WHERE c.user_id = p_person AND c.window_start > now() - interval '1 hour' AND c.sends >= 3;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN total + n;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_form_of(text)', 'taskiem_ops_devices(uuid)', 'taskiem_ops_codes_unlock(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP INDEX customer_messages_failed;
DELETE FROM push_outbox WHERE kind = 'test';
ALTER TABLE push_outbox DROP CONSTRAINT push_outbox_kind_check;
ALTER TABLE push_outbox ADD CONSTRAINT push_outbox_kind_check CHECK (kind IN ('business', 'customers', 'orders', 'approvals', 'alerts', 'you', 'person', 'request', 'group', 'group_invite'));
DROP FUNCTION taskiem_ops_codes_unlock(uuid), taskiem_ops_devices(uuid), taskiem_ops_form_of(text);
REVOKE SELECT (id, platform, created_at, last_sent_at, last_ok_at) ON push_subscriptions FROM taskiem_dispatch;
