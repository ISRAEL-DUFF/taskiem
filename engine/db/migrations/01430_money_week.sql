-- The weekly money card and Your accountant (the Taskiem chat's money
-- cards, decided with the founder on 10 December 2026).
--
-- Each Monday from 08:00 Lagos, last week's money (Monday to Sunday) is a
-- card (chat_history kind money_week, migration 01410) in the Taskiem chat
-- of each person who gets the daily money summary. The week is taken once
-- per business in money_digests (kind weekly, period its Monday), in the
-- same transaction that writes the cards, so restarts and several api
-- replicas never send one twice.
--
-- Your accountant, in Money's settings: a name, an email and which files
-- to send (statement, log, invoices, journal), saved once per business.
-- Taskiem emails the chosen files when someone presses Send to my
-- accountant; each send is kept, for the business's limit and its history.
-- +goose Up
ALTER TABLE money_digests DROP CONSTRAINT money_digests_kind_check;
ALTER TABLE money_digests ADD CONSTRAINT money_digests_kind_check CHECK (kind IN ('daily', 'monthly', 'sales_evening', 'weekly'));

CREATE TABLE money_accountants (
  tenant_id   uuid PRIMARY KEY REFERENCES tenants(id),
  name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
  email       text NOT NULL CHECK (char_length(email) BETWEEN 3 AND 254),
  files       text[] NOT NULL CHECK (cardinality(files) >= 1 AND files <@ ARRAY['statement', 'log', 'invoices', 'journal']),
  updated_by  uuid,
  updated_at  timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE money_accountants ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_accountants FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_accountants TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON money_accountants TO taskiem_app;

CREATE TABLE money_accountant_sends (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL,
  email       text NOT NULL,
  period_from date NOT NULL,
  period_to   date NOT NULL,
  files       text[] NOT NULL,
  sent_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX money_accountant_sends_recent ON money_accountant_sends (tenant_id, sent_at);
ALTER TABLE money_accountant_sends ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_accountant_sends FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_accountant_sends TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON money_accountant_sends TO taskiem_app;

-- +goose Down
DROP TABLE money_accountant_sends;
DROP TABLE money_accountants;
DELETE FROM money_digests WHERE kind = 'weekly';
ALTER TABLE money_digests DROP CONSTRAINT money_digests_kind_check;
ALTER TABLE money_digests ADD CONSTRAINT money_digests_kind_check CHECK (kind IN ('daily', 'monthly', 'sales_evening'));
