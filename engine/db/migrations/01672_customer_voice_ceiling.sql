-- What customers' voice notes may spend of a business's voice minutes. A
-- customer has no account, so anyone who can send a voice note to the
-- business's number has it put in words, and the business pays. The
-- notes were counted in the same month as the business's own people's
-- voice commands, with nothing of their own, so one number could spend
-- the month. Two bounds, both counted here so that every server sees
-- the same count, as for customers' AI (01640):
--
--   customer_voice_daily_minutes: the minutes of customers' voice notes
--     put in words per UTC day, per business. Reached, a note is kept
--     for staff to play and not put in words until the next day; the
--     business's own people's voice is not touched. 0 or unset: the
--     platform default. Set like any limit, from the plan
--     (deploy/plans.yaml).
--   customer_voice_heard: how many of one conversation's notes were put
--     in words on a day, and their seconds. A conversation is one
--     customer at one of the business's numbers, so this is the bound
--     per address too.
-- +goose Up
ALTER TABLE tenant_limits ADD COLUMN customer_voice_daily_minutes int CHECK (customer_voice_daily_minutes >= 0);

CREATE TABLE customer_voice_heard (
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  conversation_id  uuid NOT NULL REFERENCES customer_conversations(id) ON DELETE CASCADE,
  day              date NOT NULL,
  notes            int NOT NULL DEFAULT 0 CHECK (notes >= 0),
  seconds          int NOT NULL DEFAULT 0 CHECK (seconds >= 0),
  PRIMARY KEY (tenant_id, conversation_id, day)
);
ALTER TABLE customer_voice_heard ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_voice_heard FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_voice_heard TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON customer_voice_heard TO taskiem_app;

-- +goose Down
DROP TABLE customer_voice_heard;
ALTER TABLE tenant_limits DROP COLUMN customer_voice_daily_minutes;
