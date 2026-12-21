-- A business's single sign-on, on a domain it has verified, speaks for
-- the addresses under it. An account under such an address that nobody
-- has proved (01561) may be a stranger's: they signed up with the address
-- and a password of their own. Joining that account to the business on
-- the provider's word let the stranger in by the password.
--
-- Before the join, the ways into the account that are not the provider's
-- go: this ends its sessions and removes its phone, linked chats, devices,
-- PIN and pay keys, which a business's own query cannot reach. The caller
-- (api/sso.go) clears the password, passkeys, authenticators and API keys
-- in the same transaction, and marks the email confirmed.
--
-- It acts only on an unproved account whose address is under a verified
-- domain of a business in scope, so it is no way to strip anyone else.

-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_provider_claim(p_user uuid)
RETURNS TABLE (sessions bigint, phone boolean, chats bigint, devices bigint, pay_factors bigint)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_sessions bigint; v_more bigint; v_phone bigint; v_chats bigint; v_devices bigint; v_pay bigint;
BEGIN
  IF NOT EXISTS (
      SELECT 1 FROM users u, taskiem_auth_account_unproved(u.id) a
       WHERE u.id = p_user AND a.unproved
         AND EXISTS (SELECT 1 FROM sso_domains d
                      WHERE d.tenant_id = ANY (taskiem_tenant_scope()) AND d.verified_at IS NOT NULL
                        AND d.domain = lower(split_part(u.email, '@', 2)))) THEN
    RAISE EXCEPTION 'not an unproved account under a verified domain of this business' USING ERRCODE = '42501';
  END IF;
  WITH r AS (UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL RETURNING 1)
  SELECT count(*) INTO v_sessions FROM r;
  WITH r AS (UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL RETURNING 1)
  SELECT count(*) INTO v_more FROM r;
  WITH r AS (DELETE FROM user_phones p WHERE p.user_id = p_user RETURNING 1) SELECT count(*) INTO v_phone FROM r;
  WITH r AS (DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user RETURNING 1) SELECT count(*) INTO v_chats FROM r;
  WITH r AS (DELETE FROM telegram_bindings b WHERE b.user_id = p_user RETURNING 1) SELECT v_chats + count(*) INTO v_chats FROM r;
  WITH r AS (DELETE FROM user_devices d WHERE d.user_id = p_user RETURNING 1) SELECT count(*) INTO v_devices FROM r;
  WITH r AS (DELETE FROM whatsapp_pins w WHERE w.user_id = p_user RETURNING 1) SELECT count(*) INTO v_pay FROM r;
  WITH r AS (DELETE FROM pay_keys k WHERE k.user_id = p_user RETURNING 1) SELECT v_pay + count(*) INTO v_pay FROM r;
  RETURN QUERY SELECT v_sessions + v_more, v_phone > 0, v_chats, v_devices, v_pay;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_provider_claim(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_provider_claim(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_provider_claim(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_provider_claim(uuid);
