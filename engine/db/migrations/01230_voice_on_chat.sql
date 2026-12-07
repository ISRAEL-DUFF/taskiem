-- Voice B4, on WhatsApp (docs/spec/voice.md §12, §25.3): a voice note to
-- Taskiem is a voice command, and what it came to is said back in the
-- chat it came from; a question is a message with buttons, and a reply
-- to it answers it.
--
-- chat_channel, chat_addr: the chat a command came from (whatsapp or
-- telegram, and the person's address there), to say back what it came
-- to. asked_msg: the chat message that asked its question, so a reply
-- quoting it is its answer.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_channel_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_channel_check CHECK (channel IN ('app', 'web', 'whatsapp', 'telegram'));
ALTER TABLE voice_commands
  ADD COLUMN chat_channel text CHECK (chat_channel IN ('whatsapp', 'telegram')),
  ADD COLUMN chat_addr text CHECK (chat_addr IS NULL OR length(chat_addr) <= 64),
  ADD COLUMN asked_msg text CHECK (asked_msg IS NULL OR length(asked_msg) <= 256);
CREATE INDEX voice_commands_asked_msg ON voice_commands (tenant_id, asked_msg) WHERE asked_msg IS NOT NULL;

-- +goose Down
DROP INDEX voice_commands_asked_msg;
ALTER TABLE voice_commands DROP COLUMN asked_msg, DROP COLUMN chat_addr, DROP COLUMN chat_channel;
DELETE FROM voice_commands WHERE channel = 'telegram';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_channel_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_channel_check CHECK (channel IN ('app', 'web', 'whatsapp'));
