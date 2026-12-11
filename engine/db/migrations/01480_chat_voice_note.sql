-- A voice note in the Taskiem chat, kept and played back, and what was
-- heard in it quoted at the top of the reply (decided with the founder on
-- 10 December 2026).
--
-- chat_history gains, on the person's own voice note (kind voice) sent in
-- the Taskiem chat on the web or in the app:
--   voice_path     the recording in the business's own private storage,
--                  as a voice command keeps its own (voice_commands.audio_path);
--                  NULL once deleted or past its keeping time;
--   voice_type     its type;
--   voice_seconds  how long it is (kept after the recording goes, so the
--                  note still says how long it was);
--   voice_until    when it is deleted: the business's keeping time for
--                  voice recordings (tenant_voice_settings.keep_days), as
--                  voice commands' audio_until;
-- and on Taskiem's reply to it:
--   heard          what was heard, sealed as the body is: the words and the
--                  beta line, drawn as a quote at the top of the reply.
--
-- The history's purge leaves a row whose recording is still kept: the
-- recordings' sweep (taskiem_chat_voice_due) deletes the file first and
-- clears the path, and the row goes on the next purge.
-- +goose Up
ALTER TABLE chat_history ADD COLUMN voice_path text, ADD COLUMN voice_type text, ADD COLUMN voice_seconds integer,
  ADD COLUMN voice_until timestamptz, ADD COLUMN heard jsonb;
GRANT UPDATE (voice_path, voice_type, voice_seconds, voice_until, heard) ON chat_history TO taskiem_app;
-- The dispatch role sees, across businesses, which recordings are due
-- (where they are and whose), and that a row's recording is still kept.
CREATE POLICY dispatch_read_voice_due ON chat_history FOR SELECT TO taskiem_dispatch USING (voice_path IS NOT NULL AND voice_until <= now());
GRANT SELECT (tenant_id, voice_path, voice_until) ON chat_history TO taskiem_dispatch;

-- Recordings past their keeping time, or whose message is past the
-- history's: across businesses, reading no words.
-- +goose StatementBegin
CREATE FUNCTION taskiem_chat_voice_due()
RETURNS TABLE (tenant_id uuid, id uuid, voice_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT h.tenant_id, h.id, h.voice_path FROM chat_history h
  WHERE h.voice_path IS NOT NULL AND (h.voice_until <= now() OR h.expires_at <= now())
  ORDER BY h.voice_until LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_chat_voice_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_chat_voice_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_chat_voice_due() TO taskiem_app;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_chat_history_purge()
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
BEGIN
  DELETE FROM chat_history h WHERE h.expires_at <= now() AND h.voice_path IS NULL;
  GET DIAGNOSTICS n = ROW_COUNT;
  DELETE FROM chat_live_buttons b WHERE b.expires_at <= now();
  RETURN n;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_chat_history_purge()
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
BEGIN
  DELETE FROM chat_history h WHERE h.expires_at <= now();
  GET DIAGNOSTICS n = ROW_COUNT;
  DELETE FROM chat_live_buttons b WHERE b.expires_at <= now();
  RETURN n;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_chat_voice_due();
REVOKE SELECT (tenant_id, voice_path, voice_until) ON chat_history FROM taskiem_dispatch;
DROP POLICY dispatch_read_voice_due ON chat_history;
REVOKE UPDATE (voice_path, voice_type, voice_seconds, voice_until, heard) ON chat_history FROM taskiem_app;
ALTER TABLE chat_history DROP COLUMN voice_path, DROP COLUMN voice_type, DROP COLUMN voice_seconds, DROP COLUMN voice_until, DROP COLUMN heard;
