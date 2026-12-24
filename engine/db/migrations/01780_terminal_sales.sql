-- Sales on a POS terminal whose company is the business's bank (OPay,
-- Moniepoint; docs/spec/reconciliation-plan.md, R2): each sale is paid
-- into the business's own account there by itself, so there is no payout to
-- keep. What each day came to is read from the money log.
--
-- money_sale_missing: a sale the company says was paid that the business
-- says did not reach its account there. Taken back, the row goes; both are
-- in the audit log.
--
-- A new leak, sale_missing, for those.
-- +goose Up
CREATE TABLE money_sale_missing (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  entry_id    uuid NOT NULL REFERENCES money_entries(id),
  missing_at  timestamptz NOT NULL,
  missing_by  text NOT NULL CHECK (length(missing_by) <= 200),
  PRIMARY KEY (tenant_id, entry_id)
);
ALTER TABLE money_sale_missing ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_sale_missing FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_sale_missing TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON money_sale_missing TO taskiem_app;

ALTER TABLE money_leaks DROP CONSTRAINT money_leaks_kind_check;
ALTER TABLE money_leaks ADD CONSTRAINT money_leaks_kind_check CHECK (kind IN ('unmatched', 'overdue', 'duplicate', 'overpaid', 'void_paid', 'fee', 'rider_owes',
  'stock_short', 'stock_negative', 'stock_count', 'payout_late', 'payout_missing', 'not_paid_out', 'sale_missing'));

-- +goose Down
DELETE FROM money_leak_events WHERE leak_id IN (SELECT id FROM money_leaks WHERE kind = 'sale_missing');
DELETE FROM money_leaks WHERE kind = 'sale_missing';
ALTER TABLE money_leaks DROP CONSTRAINT money_leaks_kind_check;
ALTER TABLE money_leaks ADD CONSTRAINT money_leaks_kind_check CHECK (kind IN ('unmatched', 'overdue', 'duplicate', 'overpaid', 'void_paid', 'fee', 'rider_owes',
  'stock_short', 'stock_negative', 'stock_count', 'payout_late', 'payout_missing', 'not_paid_out'));
DROP TABLE money_sale_missing;
