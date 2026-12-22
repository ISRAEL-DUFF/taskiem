-- One order, one approval card (docs/spec/mobile-app-look.md, "One card, closed
-- everywhere"; 16 December 2026): each approval request sent on a chat app
-- is kept with the platform's id of the message, so that once the
-- approval is decided anywhere (the app, the web, a button on Telegram,
-- WhatsApp or Slack) the message can say so: on Telegram and Slack it is
-- edited in place ("Accepted by Ada, 14:02.") and its buttons taken away;
-- WhatsApp, which cannot change a message it sent, gets a short reply to
-- it. closed_at marks a message dealt with (once); close_error what went
-- wrong, the message then let go.
-- +goose Up
CREATE TABLE approval_messages (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  run_id      uuid NOT NULL,
  step_id     text NOT NULL,
  level       int NOT NULL,
  user_id     uuid NOT NULL REFERENCES users(id),
  channel     text NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'slack')),
  message_id  text NOT NULL CHECK (length(message_id) BETWEEN 1 AND 200),
  sent_at     timestamptz NOT NULL DEFAULT now(),
  closed_at   timestamptz,
  close_error text CHECK (length(close_error) <= 500)
);
CREATE INDEX approval_messages_open ON approval_messages (tenant_id, run_id, step_id) WHERE closed_at IS NULL;
ALTER TABLE approval_messages ENABLE ROW LEVEL SECURITY;
ALTER TABLE approval_messages FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON approval_messages TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON approval_messages TO taskiem_app;
GRANT UPDATE (closed_at, close_error) ON approval_messages TO taskiem_app;

-- +goose Down
DROP TABLE approval_messages;
