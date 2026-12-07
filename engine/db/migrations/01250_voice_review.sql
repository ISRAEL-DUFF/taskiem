-- Voice V1–V3 review (docs/spec/voice.md).
--
-- own_app: said to a business's own WhatsApp number on its own Meta app,
-- where who sent it is only as sure as the business's secret (F2): it is
-- read, and its buttons and replies too, with the rights capped as typed
-- words there are. forwarded: a voice note sent on from someone else,
-- never recorded at once (§16).
--
-- sending: a held invoice being sent, claimed by one Send so two never
-- send it twice. claim: the reading that holds a command (state heard),
-- so what an older reading came to is never kept over a newer one.
--
-- said: what a command came to (its line, why it waits, its question and
-- the question's choices), sealed as its words are: they name customers
-- and say what notes said. The plain columns stay for rows from before,
-- read as they are until they are written again; unsealed marks them,
-- and the sweep seals them a few hundred at a time. all_words: on a
-- recording's first command, the whole recording's words as heard, sealed,
-- for each of the things said in it (§27).
--
-- over: kept over the day's or the month's allowance, not read; it counts
-- for nothing in the allowance. voice_answers_heard: an answer said by
-- voice (Answer by voice), its seconds counted as a recording's are.
--
-- untold_at: what a WhatsApp voice note came to could not be said back in
-- its chat (outside the 24 hours, with no template to send): the bell
-- says it instead.
--
-- Keeping: a recording is kept while any of the things said in it waits
-- or is being read; one of them sorted keeps the recording its time from
-- then.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send', 'note', 'sending'));
ALTER TABLE voice_commands
  ADD COLUMN own_app boolean NOT NULL DEFAULT false,
  ADD COLUMN forwarded boolean NOT NULL DEFAULT false,
  ADD COLUMN over boolean NOT NULL DEFAULT false,
  ADD COLUMN claim uuid,
  ADD COLUMN said jsonb CHECK (said IS NULL OR said ? '$pii'),
  ADD COLUMN all_words jsonb CHECK (all_words IS NULL OR all_words ? '$pii'),
  ADD COLUMN untold_at timestamptz,
  ADD COLUMN unsealed boolean NOT NULL DEFAULT false;
UPDATE voice_commands SET unsealed = true
  WHERE line <> '' OR reason <> '' OR question IS NOT NULL OR choices IS NOT NULL;
CREATE INDEX voice_commands_unsealed ON voice_commands (tenant_id) WHERE unsealed;
UPDATE voice_commands SET over = true WHERE state = 'unsorted' AND reason LIKE 'Over %';
CREATE INDEX voice_commands_over ON voice_commands (tenant_id, received_at) WHERE over;

CREATE TABLE voice_answers_heard (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  command_id  uuid REFERENCES voice_commands(id) ON DELETE SET NULL,
  heard_at    timestamptz NOT NULL DEFAULT now(),
  seconds     int NOT NULL CHECK (seconds BETWEEN 0 AND 600)
);
CREATE INDEX voice_answers_heard_tenant ON voice_answers_heard (tenant_id, heard_at);
ALTER TABLE voice_answers_heard ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_answers_heard FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON voice_answers_heard TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON voice_answers_heard TO taskiem_app;

-- The keeping sweep: a recording waits while any of its things waits or
-- is read (the parts point at the first, which keeps the file).
GRANT SELECT (part_of, unsealed) ON voice_commands TO taskiem_dispatch;
DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard', 'sending') OR unsealed
    OR (audio_path IS NOT NULL AND audio_until <= now() AND state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'sending')));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending')
    AND NOT EXISTS (SELECT 1 FROM voice_commands p WHERE p.part_of = v.id
      AND p.state IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending'))
  ORDER BY v.audio_until LIMIT 500
$$;

-- Rows kept before what they came to was sealed: the sweep seals them.
CREATE FUNCTION taskiem_voice_unsealed()
RETURNS TABLE (tenant_id uuid, id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id FROM voice_commands v WHERE v.unsealed ORDER BY v.tenant_id LIMIT 500
$$;

-- One of the things said in a recording sorted: the recording (on the
-- first) is kept its time from then, as when the first is sorted.
CREATE FUNCTION taskiem_voice_part_sorted() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.part_of IS NOT NULL AND NEW.sorted_at IS NOT NULL AND NEW.sorted_at IS DISTINCT FROM OLD.sorted_at THEN
    UPDATE voice_commands f SET audio_until = greatest(f.audio_until, now() + make_interval(days => coalesce(
      (SELECT keep_days FROM tenant_voice_settings s WHERE s.tenant_id = NEW.tenant_id), 90)))
    WHERE f.tenant_id = NEW.tenant_id AND f.id = NEW.part_of AND f.audio_until IS NOT NULL;
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_voice_unsealed() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_voice_unsealed() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_voice_unsealed() TO taskiem_app;
CREATE TRIGGER voice_part_sorted AFTER UPDATE OF sorted_at ON voice_commands
  FOR EACH ROW EXECUTE FUNCTION taskiem_voice_part_sorted();

-- +goose Down
DROP FUNCTION taskiem_voice_unsealed();
DROP TRIGGER voice_part_sorted ON voice_commands;
DROP FUNCTION taskiem_voice_part_sorted();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay')
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard')
    OR (audio_path IS NOT NULL AND audio_until <= now() AND state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay')));
REVOKE SELECT (part_of, unsealed) ON voice_commands FROM taskiem_dispatch;
DROP TABLE voice_answers_heard;
DROP INDEX voice_commands_over;
UPDATE voice_commands SET state = 'held' WHERE state = 'sending';
DROP INDEX voice_commands_unsealed;
ALTER TABLE voice_commands DROP COLUMN unsealed, DROP COLUMN untold_at, DROP COLUMN all_words, DROP COLUMN said, DROP COLUMN claim,
  DROP COLUMN over, DROP COLUMN forwarded, DROP COLUMN own_app;
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send', 'note'));
