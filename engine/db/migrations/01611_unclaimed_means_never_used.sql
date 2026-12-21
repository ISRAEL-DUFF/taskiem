-- An invitation link lets whoever reads a mailbox make a passkey on the
-- account it names, so it is only for an account nobody can be using
-- (00171). That was read as: no password, no passkey, no membership. A
-- person whose account began with their phone has none of those, yet it
-- is theirs: a number, a wallet, a PIN. A partner's invitation to their
-- email then gave the mailbox a passkey on it.
--
-- An account is unclaimed only when it has none of a person's marks: no
-- password, passkey or membership, no verified phone, no chat, no money
-- space, PIN or pay key, no authenticator in any business, and it has
-- never been signed in to. Anyone else is invited as an existing person
-- is: they sign in themselves and accept.
--
-- Sessions are removed some time after they end (00356), so that an
-- account was ever signed in to is kept apart, written once by the tables
-- that hold sessions.

-- +goose Up
CREATE TABLE user_signed_in (
  user_id  uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE user_signed_in ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_signed_in FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON user_signed_in TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON user_signed_in TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON user_signed_in FROM PUBLIC;
GRANT SELECT, INSERT ON user_signed_in TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_user_signed_in() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  INSERT INTO user_signed_in (user_id) VALUES (NEW.user_id) ON CONFLICT DO NOTHING;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_user_signed_in() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_user_signed_in() FROM PUBLIC;
CREATE TRIGGER sessions_signed_in AFTER INSERT ON sessions
  FOR EACH ROW EXECUTE FUNCTION taskiem_user_signed_in();
CREATE TRIGGER invitee_sessions_signed_in AFTER INSERT ON invitee_sessions
  FOR EACH ROW EXECUTE FUNCTION taskiem_user_signed_in();

-- Those who signed in before this was kept, as far as anything still
-- shows it: a session not yet removed, a device, a phone that signed in.
INSERT INTO user_signed_in (user_id, first_at)
SELECT s.user_id, min(s.at) FROM (
  SELECT user_id, created_at AS at FROM sessions
  UNION ALL SELECT user_id, created_at FROM invitee_sessions
  UNION ALL SELECT user_id, first_seen_at FROM user_devices
  UNION ALL SELECT user_id, last_signin_at FROM user_phones WHERE last_signin_at IS NOT NULL
) s GROUP BY s.user_id
ON CONFLICT DO NOTHING;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_unclaimed(p_user uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active' AND u.password_hash IS NULL)
     AND NOT EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM user_phones p WHERE p.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM user_signed_in s WHERE s.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM slack_bindings b WHERE b.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM money_spaces m WHERE m.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM whatsapp_pins w WHERE w.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM pay_keys k WHERE k.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM member_mfa f WHERE f.user_id = p_user AND f.totp_confirmed_at IS NOT NULL)
$$;
-- +goose StatementEnd

-- A link sent before this, to an account that is someone's after all,
-- works no longer (the check and the use both ask the function above);
-- it is removed so it does not wait out its seven days.
DELETE FROM invitation_links l WHERE l.used_at IS NULL AND NOT taskiem_auth_unclaimed(l.user_id);

-- +goose Down
-- 00171's body.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_unclaimed(p_user uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active' AND u.password_hash IS NULL)
     AND NOT EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user)
     AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = p_user)
$$;
-- +goose StatementEnd
DROP TRIGGER invitee_sessions_signed_in ON invitee_sessions;
DROP TRIGGER sessions_signed_in ON sessions;
DROP FUNCTION taskiem_user_signed_in();
DROP TABLE user_signed_in;
