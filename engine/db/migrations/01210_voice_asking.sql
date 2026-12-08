-- Voice B2, asking (docs/spec/voice.md §25.3, §25.5): what Taskiem could
-- not finish, it asks about in a sentence, with likely answers as taps.
-- ask is what the question wants (amount, customer, confirm, again,
-- words), question its words, choices the taps ({label, value}).
--
-- Patient: a recording is kept while its question waits. The keeping
-- sweep skips what waits for the person (unsorted, waiting, held,
-- ready_to_pay), and when one is answered its keeping time starts again
-- from then, so nothing waiting on the person loses its sound.
--
-- The evening reminder is a setting (remind_evening, on by default).

-- +goose Up
ALTER TABLE voice_commands
  ADD COLUMN ask text CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words')),
  ADD COLUMN question text CHECK (length(question) <= 500),
  ADD COLUMN choices jsonb CHECK (choices IS NULL OR jsonb_typeof(choices) = 'array' AND jsonb_array_length(choices) <= 6);
ALTER TABLE tenant_voice_settings ADD COLUMN remind_evening boolean NOT NULL DEFAULT true;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay')
  ORDER BY v.audio_until LIMIT 500
$$;

-- Answered, kept or sorted by someone (sorted_at set): the recording's
-- keeping time counts from then.
CREATE FUNCTION taskiem_voice_kept_from_sorting() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.sorted_at IS NOT NULL AND NEW.sorted_at IS DISTINCT FROM OLD.sorted_at AND NEW.audio_until IS NOT NULL THEN
    NEW.audio_until := greatest(NEW.audio_until, now() + make_interval(days => coalesce(
      (SELECT keep_days FROM tenant_voice_settings s WHERE s.tenant_id = NEW.tenant_id), 90)));
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER voice_kept_from_sorting BEFORE UPDATE OF sorted_at ON voice_commands
  FOR EACH ROW EXECUTE FUNCTION taskiem_voice_kept_from_sorting();

DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard')
    OR (audio_path IS NOT NULL AND audio_until <= now() AND state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay')));

-- +goose Down
DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard') OR (audio_path IS NOT NULL AND audio_until <= now()));
DROP TRIGGER voice_kept_from_sorting ON voice_commands;
DROP FUNCTION taskiem_voice_kept_from_sorting();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
ALTER TABLE tenant_voice_settings DROP COLUMN remind_evening;
ALTER TABLE voice_commands DROP COLUMN choices, DROP COLUMN question, DROP COLUMN ask;
