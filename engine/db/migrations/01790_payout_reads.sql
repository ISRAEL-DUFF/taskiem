-- What each read of payouts and terminals came to, one by one
-- (docs/spec/reconciliation-plan.md, R1 and R2), so that one that cannot
-- be read does not hold up, or speak for, the rest.
--
-- money_settlements: how often a payout's payments could not be read and
-- why, and how many payments the company listed in it. A failed payout
-- that listed payments and has none left was sent again: they are in a
-- later one.
--
-- money_terminal_reads: each terminal whose sales are asked for again, and
-- until when that is done.
-- +goose Up
ALTER TABLE money_settlements
  ADD COLUMN payments_failures int NOT NULL DEFAULT 0 CHECK (payments_failures >= 0),
  ADD COLUMN payments_error    text CHECK (length(payments_error) <= 500),
  ADD COLUMN payments_listed   int NOT NULL DEFAULT 0 CHECK (payments_listed >= 0);
GRANT UPDATE (payments_failures, payments_error, payments_listed) ON money_settlements TO taskiem_app;
UPDATE money_settlements s SET payments_listed = (SELECT count(*) FROM money_settlement_payments p WHERE p.settlement = s.id);

CREATE TABLE money_terminal_reads (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  channel     text NOT NULL CHECK (length(channel) BETWEEN 1 AND 200),
  terminal    text NOT NULL CHECK (length(terminal) BETWEEN 1 AND 100),
  last_ok_at  timestamptz,
  failures    int NOT NULL DEFAULT 0 CHECK (failures >= 0),
  last_error  text CHECK (length(last_error) <= 500),
  PRIMARY KEY (tenant_id, channel, terminal)
);
ALTER TABLE money_terminal_reads ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_terminal_reads FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_terminal_reads TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_terminal_reads TO taskiem_app;
GRANT UPDATE (last_ok_at, failures, last_error) ON money_terminal_reads TO taskiem_app;

-- +goose Down
DROP TABLE money_terminal_reads;
ALTER TABLE money_settlements DROP COLUMN payments_listed, DROP COLUMN payments_error, DROP COLUMN payments_failures;
