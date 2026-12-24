-- Reconciliation R1: what a payment company paid to the business's bank
-- (docs/spec/reconciliation-plan.md).
--
-- money_settlements: one row for each sum a rail says it sent, or is about
-- to send, to the business's own bank account, by the rail's own id. It is
-- a record about money already in the log (the sales), never money in of
-- its own. missing_at is the owner saying it did not arrive.
--
-- A rail that lists none (Monnify) says each in an event as it pays it:
-- that is its row, and covers_from stays null, so nothing is said of what it
-- holds.
--
-- money_settlement_payments: the payments each is made of, by the
-- reference the log has them under. A payment is in one settlement at
-- most.
--
-- money_settlement_reads: each connection read, how it went, and since
-- when its settlements are known whole (covers_from): a sale older than
-- that is never said to be held or left out.
-- +goose Up
CREATE TABLE money_settlements (
  id                 uuid PRIMARY KEY,
  tenant_id          uuid NOT NULL REFERENCES tenants(id),
  channel            text NOT NULL CHECK (length(channel) BETWEEN 1 AND 200),
  settlement_id      text NOT NULL CHECK (length(settlement_id) BETWEEN 1 AND 200),
  status             text NOT NULL CHECK (status IN ('paid', 'pending', 'failed', 'unknown')),
  net_kobo           bigint NOT NULL,   -- below zero when more was taken back than sold
  gross_kobo         bigint CHECK (gross_kobo >= 0),
  fee_kobo           bigint CHECK (fee_kobo >= 0),
  currency           text NOT NULL DEFAULT 'NGN' CHECK (length(currency) BETWEEN 1 AND 10),
  destination        text NOT NULL DEFAULT 'bank' CHECK (destination IN ('bank', 'balance')), -- the business's balance with the rail
  settled_at         timestamptz NOT NULL,           -- the day it is paid, else when first read
  payments_read_at   timestamptz,
  payments_truncated boolean NOT NULL DEFAULT false, -- more payments than were read
  read_at            timestamptz NOT NULL,           -- when the rail last listed it
  missing_at         timestamptz,
  missing_by         text CHECK (length(missing_by) <= 200),
  created_at         timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, channel, settlement_id),
  UNIQUE (id, tenant_id, channel),
  CHECK ((missing_at IS NULL) = (missing_by IS NULL))
);
CREATE INDEX money_settlements_recent ON money_settlements (tenant_id, settled_at DESC, id DESC);

CREATE TABLE money_settlement_payments (
  tenant_id     uuid NOT NULL,
  channel       text NOT NULL,
  reference     text NOT NULL CHECK (length(reference) BETWEEN 1 AND 300),
  settlement    uuid NOT NULL,
  amount_kobo   bigint NOT NULL CHECK (amount_kobo >= 0),
  fee_kobo      bigint CHECK (fee_kobo >= 0),
  occurred_at   timestamptz,
  PRIMARY KEY (tenant_id, channel, reference),
  FOREIGN KEY (settlement, tenant_id, channel) REFERENCES money_settlements (id, tenant_id, channel)
);
CREATE INDEX money_settlement_payments_of ON money_settlement_payments (settlement);

CREATE TABLE money_settlement_reads (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  channel       text NOT NULL CHECK (length(channel) BETWEEN 1 AND 200),
  name          text NOT NULL DEFAULT '' CHECK (length(name) <= 200),   -- the rail's: Paystack
  covers_from   timestamptz,
  last_run_at   timestamptz,
  last_ok_at    timestamptz,
  failures      int NOT NULL DEFAULT 0 CHECK (failures >= 0),
  last_error    text CHECK (length(last_error) <= 500),
  created_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, channel)
);

ALTER TABLE money_settlements ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_settlements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_settlements TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_settlements TO taskiem_app;
GRANT UPDATE (destination, status, net_kobo, gross_kobo, fee_kobo, currency, settled_at, payments_read_at, payments_truncated, read_at, missing_at, missing_by) ON money_settlements TO taskiem_app;
ALTER TABLE money_settlement_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_settlement_payments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_settlement_payments TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_settlement_payments TO taskiem_app;
GRANT UPDATE (settlement, amount_kobo, fee_kobo, occurred_at) ON money_settlement_payments TO taskiem_app;
ALTER TABLE money_settlement_reads ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_settlement_reads FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_settlement_reads TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_settlement_reads TO taskiem_app;
GRANT UPDATE (name, covers_from, last_run_at, last_ok_at, failures, last_error) ON money_settlement_reads TO taskiem_app;

-- Leaks: a payout past its day or failed (payout_late), one the owner says
-- did not arrive (payout_missing), and a sale left out of the payouts
-- after it (not_paid_out).
ALTER TABLE money_leaks DROP CONSTRAINT money_leaks_kind_check;
ALTER TABLE money_leaks ADD CONSTRAINT money_leaks_kind_check CHECK (kind IN ('unmatched', 'overdue', 'duplicate', 'overpaid', 'void_paid', 'fee', 'rider_owes',
  'stock_short', 'stock_negative', 'stock_count', 'payout_late', 'payout_missing', 'not_paid_out'));

-- Across tenants, for the background work: the live prod connections of
-- the rails that list their settlements, not read in the last 3 hours.
-- All of them: a business that does not use Money is passed over without
-- being marked read, so a limit would let those hold back the rest.
CREATE POLICY dispatch ON money_settlement_reads FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, channel, last_run_at) ON money_settlement_reads TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_settlement_targets(p_connectors text[])
RETURNS TABLE (tenant_id uuid, channel text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.tenant_id, c.connector || '/' || c.name FROM connections c JOIN tenants t ON t.id = c.tenant_id AND t.status = 'active'
    LEFT JOIN money_settlement_reads r ON r.tenant_id = c.tenant_id AND r.channel = c.connector || '/' || c.name
   WHERE c.environment = 'prod' AND c.status = 'active' AND c.mode IS DISTINCT FROM 'test' AND c.connector = ANY (p_connectors)
     AND (r.last_run_at IS NULL OR r.last_run_at < now() - interval '3 hours')
   ORDER BY r.last_run_at NULLS FIRST
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_money_settlement_targets(text[]) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_money_settlement_targets(text[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_money_settlement_targets(text[]) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_money_settlement_targets(text[]);
DELETE FROM money_leak_events WHERE leak_id IN (SELECT id FROM money_leaks WHERE kind IN ('payout_late', 'payout_missing', 'not_paid_out'));
DELETE FROM money_leaks WHERE kind IN ('payout_late', 'payout_missing', 'not_paid_out');
ALTER TABLE money_leaks DROP CONSTRAINT money_leaks_kind_check;
ALTER TABLE money_leaks ADD CONSTRAINT money_leaks_kind_check CHECK (kind IN ('unmatched', 'overdue', 'duplicate', 'overpaid', 'void_paid', 'fee', 'rider_owes',
  'stock_short', 'stock_negative', 'stock_count'));
DROP TABLE money_settlement_reads;
DROP TABLE money_settlement_payments;
DROP TABLE money_settlements;
