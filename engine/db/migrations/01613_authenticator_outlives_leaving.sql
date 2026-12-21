-- An authenticator app is the person's factor (01601): while they have
-- one, a sign-in moments ago is not proof enough to add a passkey or a
-- password. That was asked only of businesses they are still in, so
-- whoever held their number could take their role away in the business
-- where the authenticator was, and then count as a person with no factor.
--
-- The authenticator now goes on counting for 180 days after the person
-- leaves the business it was kept in. member_mfa keeps when they left
-- (member_until), written when their last role there goes, however it
-- goes. Nothing of the secret is kept or used for this.
--
-- A code to a phone no longer opens a business where the person has an
-- authenticator until its code is given (api/personal.go), so a device
-- may now be proved by one.

-- +goose Up
ALTER TABLE member_mfa ADD COLUMN member_until timestamptz;
GRANT SELECT (member_until), UPDATE (member_until) ON member_mfa TO taskiem_dispatch;
CREATE POLICY dispatch_member_until ON member_mfa FOR UPDATE TO taskiem_dispatch USING (true) WITH CHECK (true);

-- +goose StatementBegin
CREATE FUNCTION taskiem_member_mfa_left() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  UPDATE member_mfa f SET member_until = now()
   WHERE f.tenant_id = OLD.tenant_id AND f.user_id = OLD.user_id AND f.totp_confirmed_at IS NOT NULL
     AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = OLD.tenant_id AND m.user_id = OLD.user_id);
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_member_mfa_left() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_member_mfa_left() FROM PUBLIC;
CREATE TRIGGER memberships_mfa_left AFTER DELETE ON memberships
  FOR EACH ROW EXECUTE FUNCTION taskiem_member_mfa_left();

-- Those who left before this was kept: counted from today.
UPDATE member_mfa f SET member_until = now()
 WHERE f.totp_confirmed_at IS NOT NULL
   AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = f.tenant_id AND m.user_id = f.user_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_has_totp_anywhere(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM member_mfa f
                  WHERE f.user_id = p_user AND f.totp_confirmed_at IS NOT NULL
                    AND (EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = f.tenant_id AND m.user_id = p_user)
                         OR f.member_until > now() - interval '180 days'))
$$;
-- +goose StatementEnd

ALTER TABLE user_devices DROP CONSTRAINT user_devices_proved_by_check;
ALTER TABLE user_devices ADD CONSTRAINT user_devices_proved_by_check
  CHECK (proved_by IS NULL OR proved_by IN ('passkey', 'email', 'pin', 'password', 'totp'));

-- A session a code made, already inside a business where its person has
-- an authenticator, entered before the code was asked: it ends, and the
-- person signs in again and gives the code.
UPDATE sessions s SET revoked_at = now()
 WHERE s.revoked_at IS NULL AND s.tenant_id IS NOT NULL AND s.auth_method IN ('phone', 'chat')
   AND EXISTS (SELECT 1 FROM member_mfa f WHERE f.tenant_id = s.tenant_id AND f.user_id = s.user_id AND f.totp_confirmed_at IS NOT NULL);

-- +goose Down
UPDATE user_devices SET proved_at = NULL, proved_by = NULL WHERE proved_by = 'totp';
ALTER TABLE user_devices DROP CONSTRAINT user_devices_proved_by_check;
ALTER TABLE user_devices ADD CONSTRAINT user_devices_proved_by_check
  CHECK (proved_by IS NULL OR proved_by IN ('passkey', 'email', 'pin', 'password'));
-- 01601's body.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_has_totp_anywhere(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM member_mfa f
                  WHERE f.user_id = p_user AND f.totp_confirmed_at IS NOT NULL
                    AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = f.tenant_id AND m.user_id = p_user))
$$;
-- +goose StatementEnd
DROP TRIGGER memberships_mfa_left ON memberships;
DROP FUNCTION taskiem_member_mfa_left();
DROP POLICY dispatch_member_until ON member_mfa;
REVOKE SELECT (member_until), UPDATE (member_until) ON member_mfa FROM taskiem_dispatch;
ALTER TABLE member_mfa DROP COLUMN member_until;
