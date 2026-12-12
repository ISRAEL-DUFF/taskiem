-- An authenticator app is kept per business (member_mfa), but it is the
-- person's factor. A session in a business where the person has none (a
-- workspace started a moment ago) must not count them as someone with no
-- factor, for whom a sign-in moments ago is proof enough to add a passkey
-- or a password. The server asks here whether the person has a confirmed
-- authenticator in any business they are still a member of. A tenant's
-- own query cannot see the other tenants' rows.

-- +goose Up
CREATE POLICY dispatch ON member_mfa FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, user_id, totp_confirmed_at) ON member_mfa TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_has_totp_anywhere(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM member_mfa f
                  WHERE f.user_id = p_user AND f.totp_confirmed_at IS NOT NULL
                    AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = f.tenant_id AND m.user_id = p_user))
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_has_totp_anywhere(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_has_totp_anywhere(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_has_totp_anywhere(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_has_totp_anywhere(uuid);
REVOKE SELECT (tenant_id, user_id, totp_confirmed_at) ON member_mfa FROM taskiem_dispatch;
DROP POLICY dispatch ON member_mfa;
