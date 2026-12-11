-- +goose Up
-- Security review AUTH-11: an app sign-up's code was sent by reading the
-- number's counters, then writing them back. Requests sent together each
-- read the same count, so a number was sent more codes than its three, and
-- a count of wrong tries made meanwhile was written over. The send is now
-- one statement: it counts itself and keeps the tries, or sends nothing.

-- A new code for a number signing up in the app: true when it may be sent
-- (fewer than p_max sent while a code lives), false otherwise. The tries
-- so far are kept: a new code is not more guesses.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_signup_code_send(p_number text, p_code_hash text, p_max int, p_ttl interval)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_key bytea := sha256(convert_to('chat-signup:app-code:' || p_number, 'UTF8'));
BEGIN
  INSERT INTO chat_signups AS x (address_hash, channel, step, data, expires_at)
  VALUES (v_key, 'app', 'code', jsonb_build_object('hash', p_code_hash, 'tries', 0, 'sends', 1), now() + p_ttl)
  ON CONFLICT (address_hash) DO UPDATE SET
    channel = 'app', step = 'code', expires_at = EXCLUDED.expires_at, updated_at = now(),
    data = CASE WHEN x.expires_at <= now() THEN EXCLUDED.data
                ELSE x.data || jsonb_build_object('hash', p_code_hash, 'sends', coalesce((x.data->>'sends')::int, 0) + 1) END
  WHERE x.expires_at <= now() OR coalesce((x.data->>'sends')::int, 0) < p_max;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_signup_code_send(text, text, int, interval) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_signup_code_send(text, text, int, interval) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_signup_code_send(text, text, int, interval) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_app_signup_code_send(text, text, int, interval);
