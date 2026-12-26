-- Voice VF9 (docs/spec/build-plan-voice-fixes.md, vf-gap-which): a
-- command read two ways as likely ("paid Tunde 5,000": Tunde paid you, or
-- you paid Tunde) asks which, its two readings as taps.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash', 'which'));

-- +goose Down
UPDATE voice_commands SET ask = 'words' WHERE ask = 'which';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash'));
