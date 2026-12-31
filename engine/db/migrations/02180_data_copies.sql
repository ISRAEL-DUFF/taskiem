-- A copy of someone's own data, as a file they download
-- (docs/runbooks/data-requests.md, api/data_copy.go): made as it is
-- downloaded and never kept, so this is only that they asked, and the
-- link they were given.
-- +goose Up
ALTER TABLE phone_codes DROP CONSTRAINT phone_codes_purpose_check;
ALTER TABLE phone_codes ADD CONSTRAINT phone_codes_purpose_check CHECK (purpose IN ('pay_key', 'sign_in', 'change_new', 'change_old', 'delete', 'pin', 'copy'));

CREATE TABLE person_data_copies (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  person_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash  bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  asked_at    timestamptz NOT NULL DEFAULT now(),
  -- How they proved it is them: phone_code, passkey or password.
  how         text NOT NULL,
  expires_at  timestamptz NOT NULL
);
CREATE INDEX person_data_copies_person ON person_data_copies (person_id, asked_at);
ALTER TABLE person_data_copies ENABLE ROW LEVEL SECURITY;
ALTER TABLE person_data_copies FORCE ROW LEVEL SECURITY;
CREATE POLICY person_own ON person_data_copies TO taskiem_app
  USING (person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL)
  WITH CHECK (person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL);
GRANT SELECT, INSERT, DELETE ON person_data_copies TO taskiem_app;

-- How a person signs in, for the copy of their data, asked for by
-- themselves: their numbers, chat apps, passkeys (names, never keys),
-- where they signed in, and what they agreed to.
GRANT SELECT (name, created_at) ON webauthn_credentials TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_signing_in()
RETURNS jsonb LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH me AS (SELECT taskiem_person_scope() AS id WHERE taskiem_person_business() IS NULL)
  SELECT jsonb_build_object(
    'phones', (SELECT jsonb_agg(jsonb_build_object('number', p.number, 'confirmed_at', p.verified_at, 'last_signed_in_at', p.last_signin_at)) FROM user_phones p JOIN me ON p.user_id = me.id),
    'whatsapp', (SELECT jsonb_agg(jsonb_build_object('number', b.number, 'connected_at', b.verified_at, 'last_used_at', b.last_active_at)) FROM whatsapp_bindings b JOIN me ON b.user_id = me.id),
    'telegram', (SELECT jsonb_agg(jsonb_build_object('username', b.username, 'number', b.number, 'telegram_id', b.telegram_id::text, 'connected_at', b.verified_at, 'last_used_at', b.last_active_at)) FROM telegram_bindings b JOIN me ON b.user_id = me.id),
    'slack', (SELECT jsonb_agg(jsonb_build_object('user', b.slack_user_id, 'connected_at', b.verified_at)) FROM slack_bindings b JOIN me ON b.user_id = me.id WHERE b.verified_at IS NOT NULL),
    'passkeys', (SELECT jsonb_agg(jsonb_build_object('name', k.name, 'made_at', k.created_at, 'last_used_at', k.last_used_at) ORDER BY k.created_at) FROM webauthn_credentials k JOIN me ON k.user_id = me.id),
    'signed_in', (SELECT jsonb_agg(jsonb_build_object('device', x.device_name, 'kind', x.device_platform, 'how', x.auth_method, 'ip_address', x.ip, 'at', x.created_at, 'last_used_at', x.last_used_at, 'ended_at', x.revoked_at) ORDER BY x.created_at DESC) FROM sessions x JOIN me ON x.user_id = me.id),
    'agreed_to', (SELECT jsonb_agg(jsonb_build_object('document', a.document, 'version', a.version, 'where', a.channel, 'at', a.accepted_at) ORDER BY a.accepted_at) FROM terms_acceptances a JOIN me ON a.user_id = me.id WHERE a.accepted_at IS NOT NULL))
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_person_signing_in() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_person_signing_in() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_signing_in() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_person_signing_in();
REVOKE SELECT (name, created_at) ON webauthn_credentials FROM taskiem_dispatch;
DROP TABLE person_data_copies;
DELETE FROM phone_codes WHERE purpose = 'copy';
ALTER TABLE phone_codes DROP CONSTRAINT phone_codes_purpose_check;
ALTER TABLE phone_codes ADD CONSTRAINT phone_codes_purpose_check CHECK (purpose IN ('pay_key', 'sign_in', 'change_new', 'change_old', 'delete', 'pin'));
