-- Email first, SMS only if the email fails (a storefront's customer who
-- gave both): the SMS is queued held, standing in for its email
-- (fallback_for). The sender never sends a held message; when the email
-- goes, the SMS is dropped, and when the email's attempt fails, it is
-- released to be sent at once. A dropped stand-in costs nothing: the SMS
-- allowance does not count it.
-- +goose Up
ALTER TABLE platform_messages DROP CONSTRAINT platform_messages_status_check;
ALTER TABLE platform_messages ADD CONSTRAINT platform_messages_status_check
  CHECK (status IN ('pending', 'held', 'sent', 'dead', 'unknown', 'dropped'));
ALTER TABLE platform_messages ADD COLUMN fallback_for uuid REFERENCES platform_messages(id);
ALTER TABLE platform_messages ADD CONSTRAINT platform_messages_held_fallback
  CHECK (status <> 'held' OR fallback_for IS NOT NULL);
CREATE INDEX platform_messages_fallback ON platform_messages (tenant_id, fallback_for) WHERE status = 'held';

-- +goose Down
DROP INDEX platform_messages_fallback;
ALTER TABLE platform_messages DROP CONSTRAINT platform_messages_held_fallback;
UPDATE platform_messages SET status = 'dropped', last_error = 'held when email-first was undone', finished_at = now(),
  recipient = NULL, body = NULL WHERE status = 'held';
ALTER TABLE platform_messages DROP COLUMN fallback_for;
ALTER TABLE platform_messages DROP CONSTRAINT platform_messages_status_check;
ALTER TABLE platform_messages ADD CONSTRAINT platform_messages_status_check
  CHECK (status IN ('pending', 'sent', 'dead', 'unknown', 'dropped'));
