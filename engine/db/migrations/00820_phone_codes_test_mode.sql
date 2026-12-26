-- Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
-- docs/messages.md, api/phone_codes_to_chat.go): while Termii's sender ID
-- and WhatsApp's code template wait for approval, a code goes to the
-- person's Taskiem chat instead of by SMS. A sign-in code for an account
-- that is signed in nowhere would be stuck there, so the API asks whether
-- the account has a live session anywhere (a business's or the person's
-- own side, which the API's role cannot see) and, when it has none,
-- answers the code itself. Only a yes or no leaves the function.

-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_live_session(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now())
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_live_session(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_live_session(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_live_session(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_live_session(uuid);
