-- Voice VC1 (docs/spec/build-plan-voice-more.md, vc-bill-ask): a
-- question the chat asked with its choices (a bill's company or plan)
-- is asked by the voice command with a tap each, its value the words
-- said with that choice.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which', 'pick'));

-- +goose Down
UPDATE voice_commands SET ask = 'words' WHERE ask = 'pick';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which'));
