-- Voice VT10 (docs/spec/voice.md §49): a name heard that sounds like more
-- than one of the business's own is asked about (name), a tap for each.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which', 'pick', 'chat', 'follow', 'name'));

-- +goose Down
UPDATE voice_commands SET ask = 'words' WHERE ask = 'name';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which', 'pick', 'chat', 'follow'));
