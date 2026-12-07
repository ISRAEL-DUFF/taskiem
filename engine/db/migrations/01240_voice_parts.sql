-- Voice V2 (docs/spec/voice.md §27): several things said in one recording
-- are each a command of their own, sharing the recording. The first keeps
-- the recording and is part 1 of n; the others point at it (part_of) and
-- are read straight after it, in the order said. An answered question
-- keeps its figure and what is in it (answer), for the line and its page.

-- +goose Up
ALTER TABLE voice_commands
  ADD COLUMN part_of uuid REFERENCES voice_commands(id) ON DELETE CASCADE,
  ADD COLUMN part smallint NOT NULL DEFAULT 1 CHECK (part BETWEEN 1 AND 20),
  ADD COLUMN parts smallint NOT NULL DEFAULT 1 CHECK (parts BETWEEN 1 AND 20),
  ADD COLUMN answer jsonb CHECK (answer IS NULL OR jsonb_typeof(answer) = 'object');
CREATE INDEX voice_commands_parts ON voice_commands (part_of) WHERE part_of IS NOT NULL;

-- +goose Down
DROP INDEX voice_commands_parts;
ALTER TABLE voice_commands DROP COLUMN answer, DROP COLUMN parts, DROP COLUMN part, DROP COLUMN part_of;
