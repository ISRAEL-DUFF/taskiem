-- Money in that is not for an invoice, phase 3: the chat (docs/spec/
-- money-in-not-for-an-invoice.md §3.5, "As built: phase 3").
--
-- A reply to a money-in message ("₦50,000 came in on 3 Dec through
-- Paystack (main). Is this for INV-0104?") says what the money was:
-- "that was my money", "loan", "for POS settlement". WhatsApp and Slack
-- send only the id of the message a reply quotes, so each money-in
-- message sent to a member is kept under its id, for that member only,
-- naming the money it was about, for two weeks. Nothing personal is kept:
-- the money is named by its id.
-- +goose Up
CREATE TABLE chat_money_sent (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  channel     text NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'slack')),
  message_id  text NOT NULL CHECK (length(message_id) BETWEEN 1 AND 200),
  entry_id    uuid NOT NULL REFERENCES money_entries(id),
  expires_at  timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, user_id, channel, message_id)
);
CREATE INDEX chat_money_sent_expiry ON chat_money_sent (expires_at);
ALTER TABLE chat_money_sent ENABLE ROW LEVEL SECURITY;
ALTER TABLE chat_money_sent FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON chat_money_sent TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON chat_money_sent TO taskiem_app;

-- +goose Down
DROP TABLE chat_money_sent;
