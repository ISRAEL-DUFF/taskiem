-- Voice VT4 (docs/spec/build-plan-voice-top-notch.md): what is said about
-- the last thing said ("undo that", "no, it was 3", "same for Indomie")
-- keeps which command it speaks of, so the tap that follows acts on that
-- one and no other. When one recording made several things, which of them
-- is asked (follow), a tap for each.

-- +goose Up
ALTER TABLE voice_commands ADD COLUMN follows uuid REFERENCES voice_commands(id) ON DELETE SET NULL;
CREATE INDEX voice_commands_follows ON voice_commands (follows) WHERE follows IS NOT NULL;
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which', 'pick', 'chat', 'follow'));

-- +goose Down
UPDATE voice_commands SET ask = 'words' WHERE ask = 'follow';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which', 'pick', 'chat'));
DROP INDEX voice_commands_follows;
ALTER TABLE voice_commands DROP COLUMN follows;
