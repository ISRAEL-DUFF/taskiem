-- The chat's conversation, given to the model (docs/spec/chat-understanding-plan.md,
-- PR 2): the last messages of a person's conversation with Taskiem in a
-- business, on one channel, read back from chat_history. This keeps only
-- when that window was last cleared (cancel, something done, sign-out):
-- messages before it are never given. No words are kept here.

-- +goose Up
CREATE TABLE chat_windows (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  channel     text NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'slack', 'web')),
  cleared_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, channel)
);
ALTER TABLE chat_windows ENABLE ROW LEVEL SECURITY;
ALTER TABLE chat_windows FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON chat_windows TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON chat_windows TO taskiem_app;

-- +goose Down
DROP TABLE chat_windows;
