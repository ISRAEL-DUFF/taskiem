-- Staff find a person by their exact phone, email or id, and once they say
-- why, see how the person signs in and which businesses they are in
-- (docs/operator-console.md#find-a-person). Only in the platform chain's
-- scope, so every look is recorded beside it.
-- +goose Up
GRANT SELECT (created_at, last_used_at) ON webauthn_credentials TO taskiem_dispatch;
CREATE POLICY dispatch ON member_mfa FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (user_id, totp_confirmed_at, totp_locked_until) ON member_mfa TO taskiem_dispatch;
CREATE POLICY dispatch ON email_verifications FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (user_id, created_at, expires_at, used_at, failures) ON email_verifications TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_find_people(p_number text, p_email text, p_id uuid)
RETURNS TABLE (person_id uuid, found text, status text, number text, email text, created_at timestamptz, businesses int, owns int)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH hit AS (
    SELECT DISTINCT ON (x.id) x.id, x.how FROM (
      SELECT u.id, 'id' AS how, 0 AS n FROM users u WHERE u.id = p_id
      UNION ALL SELECT p.user_id, 'phone', 1 FROM user_phones p WHERE p.number = p_number
      UNION ALL SELECT u.id, 'email', 1 FROM users u WHERE lower(u.email) = lower(p_email)
      UNION ALL SELECT b.user_id, 'whatsapp', 2 FROM whatsapp_bindings b WHERE b.number = p_number
      UNION ALL SELECT b.user_id, 'telegram', 3 FROM telegram_bindings b WHERE b.number = p_number
    ) x ORDER BY x.id, x.n)
  SELECT u.id, h.how, CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
         COALESCE((SELECT p.number FROM user_phones p WHERE p.user_id = u.id), (SELECT b.number FROM whatsapp_bindings b WHERE b.user_id = u.id)), u.email, u.created_at,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND t.kind <> 'personal' AND t.status <> 'deleted')::int,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND m.role = 'owner' AND t.kind <> 'personal' AND t.status <> 'deleted')::int
    FROM hit h JOIN users u ON u.id = h.id ORDER BY h.how, u.id;
END
$$;
-- +goose StatementEnd

-- One person, for staff who said why. No code, key, hash, address of a
-- device or token is in it; their money space is a status alone.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_person(p_id uuid) RETURNS jsonb
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v jsonb;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT jsonb_build_object(
    'id', u.id,
    'name', COALESCE((SELECT p.name FROM person_profiles p WHERE p.person_id = u.id), ''),
    'status', CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
    'chats_suspended', COALESCE((SELECT p.suspended FROM person_profiles p WHERE p.person_id = u.id), false),
    'email', u.email, 'email_confirmed', u.email_verified_at IS NOT NULL,
    'created_at', u.created_at, 'deleted_at', u.deleted_at,
    'last_used_at', taskiem_person_last_used(u.id),
    'phone', (SELECT jsonb_build_object('number', p.number, 'confirmed_at', p.verified_at, 'last_signin_at', p.last_signin_at) FROM user_phones p WHERE p.user_id = u.id),
    'password', u.password_hash IS NOT NULL AND u.password_hash <> '', 'passkey_only', u.passkey_only,
    'passkeys', (SELECT jsonb_build_object('count', count(*), 'last_used_at', max(c.last_used_at)) FROM webauthn_credentials c WHERE c.user_id = u.id),
    'authenticator', (SELECT jsonb_build_object('on', count(m.totp_confirmed_at) > 0, 'locked_until', max(m.totp_locked_until) FILTER (WHERE m.totp_locked_until > now())) FROM member_mfa m WHERE m.user_id = u.id),
    'pin', (SELECT jsonb_build_object('set_at', p.set_at, 'locked_until', CASE WHEN p.locked_until > now() THEN p.locked_until END) FROM whatsapp_pins p WHERE p.user_id = u.id),
    'whatsapp', (SELECT jsonb_build_object('number', b.number, 'since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM whatsapp_bindings b WHERE b.user_id = u.id),
    'telegram', (SELECT jsonb_build_object('since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM telegram_bindings b WHERE b.user_id = u.id),
    'sessions', (SELECT COALESCE(jsonb_agg(jsonb_build_object('how', x.auth_method, 'device', x.device_platform, 'since', x.created_at, 'last_at', x.last_used_at) ORDER BY COALESCE(x.last_used_at, x.created_at) DESC), '[]')
       FROM (SELECT s.* FROM (SELECT s.auth_method, s.device_platform, s.created_at, s.last_used_at FROM sessions s WHERE s.user_id = u.id AND s.revoked_at IS NULL AND s.expires_at > now()
             ORDER BY COALESCE(s.last_used_at, s.created_at) DESC LIMIT 20) s) x),
    'codes', (SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY x.at DESC), '[]') FROM (
       SELECT c.* FROM (
         SELECT c.purpose AS what, c.sent_via AS via, c.created_at AS at, c.expires_at, c.sends, c.failures, c.locked_until, c.proven_at IS NOT NULL AS used FROM phone_codes c
          WHERE c.user_id = u.id OR c.number = (SELECT p.number FROM user_phones p WHERE p.user_id = u.id)
         UNION ALL SELECT 'chat_sign_in', c.channel, c.created_at, c.expires_at, c.sends, c.failures, c.locked_until, false FROM chat_signin_codes c WHERE c.user_id = u.id
         UNION ALL SELECT 'whatsapp_link', 'whatsapp', c.created_at, c.expires_at, c.sends, c.failures, NULL, false FROM whatsapp_otps c WHERE c.user_id = u.id
         UNION ALL SELECT 'password_reset', c.origin, c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL FROM password_resets c WHERE c.user_id = u.id
         UNION ALL SELECT 'email_confirm', 'email', c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL FROM email_verifications c WHERE c.user_id = u.id
       ) c ORDER BY c.at DESC LIMIT 20) x),
    'businesses', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', x.id, 'name', x.name, 'status', x.status, 'roles', x.roles) ORDER BY ('owner' = ANY (x.roles)) DESC, x.name, x.id), '[]')
       FROM (SELECT t.id, t.name, t.status, array_agg(DISTINCT m.role ORDER BY m.role) AS roles FROM memberships m JOIN tenants t ON t.id = m.tenant_id
              WHERE m.user_id = u.id AND t.kind <> 'personal' AND t.status <> 'deleted' GROUP BY t.id, t.name, t.status) x),
    'money_space', (SELECT t.status FROM money_spaces s JOIN tenants t ON t.id = s.tenant_id WHERE s.user_id = u.id LIMIT 1),
    'data_requests', (SELECT count(*) FROM data_requests d WHERE d.person_id = u.id AND d.closed_at IS NULL))
  INTO v FROM users u WHERE u.id = p_id;
  RETURN v;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_find_people(text, text, uuid)', 'taskiem_ops_person(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_person(uuid);
DROP FUNCTION taskiem_ops_find_people(text, text, uuid);
REVOKE SELECT (user_id, created_at, expires_at, used_at, failures) ON email_verifications FROM taskiem_dispatch;
DROP POLICY dispatch ON email_verifications;
REVOKE SELECT (user_id, totp_confirmed_at, totp_locked_until) ON member_mfa FROM taskiem_dispatch;
DROP POLICY dispatch ON member_mfa;
REVOKE SELECT (created_at, last_used_at) ON webauthn_credentials FROM taskiem_dispatch;
