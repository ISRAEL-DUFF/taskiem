-- Voice B3, notes used (docs/spec/voice.md §25.2): what was kept comes
-- back to help.
--
-- from_notes: a question answered from the notes ("what did Ada say
-- about paying?") keeps which notes it answered from, to play them.
-- from_note: a record made from a note (Make it into something) keeps the
-- note it came from; the note stays.
-- bring_back: Bring notes back on their day (Settings › Voice, on): a
-- note about a day shows on Today that morning.

-- +goose Up
ALTER TABLE voice_commands
  ADD COLUMN from_notes uuid[] CHECK (from_notes IS NULL OR cardinality(from_notes) <= 10),
  ADD COLUMN from_note uuid REFERENCES voice_commands(id) ON DELETE SET NULL;
CREATE INDEX voice_commands_from_note ON voice_commands (tenant_id, from_note) WHERE from_note IS NOT NULL;
CREATE INDEX voice_commands_about_on ON voice_commands (tenant_id, about_on) WHERE state = 'note' AND about_on IS NOT NULL;
ALTER TABLE tenant_voice_settings ADD COLUMN bring_back boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE tenant_voice_settings DROP COLUMN bring_back;
DROP INDEX voice_commands_about_on;
DROP INDEX voice_commands_from_note;
ALTER TABLE voice_commands DROP COLUMN from_note, DROP COLUMN from_notes;
