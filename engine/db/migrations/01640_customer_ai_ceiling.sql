-- What customers' messages may spend of a business's AI budget. A
-- customer has no account, so anyone who can write to the business's
-- number can have their words read by the model, and the business pays.
-- Two bounds, both counted here so that every server sees the same count:
--
--   customer_ai_daily_tokens: the tokens the model may spend reading
--     customers' messages per UTC day, per business. Reached, customers'
--     messages are read without the model until the next day; the
--     business's own people's AI is not touched. 0 or unset: the platform
--     default. Set like any limit, from the plan (deploy/plans.yaml).
--   customer_ai_reads: how many of one conversation's messages the model
--     read on a day. A conversation is one customer at one of the
--     business's numbers, so this is the bound per address too.
-- +goose Up
ALTER TABLE tenant_limits ADD COLUMN customer_ai_daily_tokens bigint CHECK (customer_ai_daily_tokens >= 0);

CREATE TABLE customer_ai_reads (
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  conversation_id  uuid NOT NULL REFERENCES customer_conversations(id) ON DELETE CASCADE,
  day              date NOT NULL,
  reads            int NOT NULL DEFAULT 0 CHECK (reads >= 0),
  PRIMARY KEY (tenant_id, conversation_id, day)
);
ALTER TABLE customer_ai_reads ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_ai_reads FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_ai_reads TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON customer_ai_reads TO taskiem_app;

-- +goose Down
DROP TABLE customer_ai_reads;
ALTER TABLE tenant_limits DROP COLUMN customer_ai_daily_tokens;
