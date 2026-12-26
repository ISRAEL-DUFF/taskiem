-- Reconciliation R0: today's figures made right
-- (docs/spec/reconciliation-plan.md §5).
--
-- money_entries keeps, for a sale or a withdrawal on a POS terminal, the
-- terminal (its serial number), how the customer paid, and what the
-- provider says will reach the business's account. Entries written before
-- have the terminal in their note only ("Terminal 2033ABCD"); the log is
-- never changed, so the reports read it from there.
--
-- A customer withdrawing cash at a terminal is a kind of its own
-- (pos_withdrawal): the shop hands out what the terminal took, so it is
-- not a sale and not money in.
--
-- settlement is what money in was when it is a payout of sales already in
-- the log (a terminal's or a payment company's, landing in the bank): it
-- is the same money moving, never income twice.
--
-- money_terminals: what the business calls each terminal ("Counter 1").
--
-- money_in_settings.settlements_reviewed_at: when someone last said
-- whether money marked Other in words like "POS settlement" was a payout
-- of sales already counted; only what was marked after it is asked about.
-- +goose Up
ALTER TABLE money_entries
  ADD COLUMN terminal     text CHECK (length(terminal) BETWEEN 1 AND 100),
  ADD COLUMN method       text CHECK (method IN ('card', 'transfer', 'wallet', 'ussd', 'qr', 'other')),
  ADD COLUMN settled_kobo bigint CHECK (settled_kobo >= 0),
  DROP CONSTRAINT money_entries_kind_check,
  ADD CONSTRAINT money_entries_kind_check CHECK (kind IN ('payment', 'account_credit', 'payout', 'refund', 'pos_sale', 'pos_withdrawal', 'fee',
    'statement', 'cash', 'expense', 'correction'));

ALTER TABLE money_entry_reasons
  DROP CONSTRAINT money_entry_reasons_reason_check,
  ADD CONSTRAINT money_entry_reasons_reason_check CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other', 'settlement'));
ALTER TABLE money_in_rules
  DROP CONSTRAINT money_in_rules_reason_check,
  ADD CONSTRAINT money_in_rules_reason_check CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other', 'settlement'));
CREATE INDEX money_entry_reasons_settlement ON money_entry_reasons (tenant_id) WHERE reason = 'settlement' AND undoes IS NULL;

ALTER TABLE money_in_settings ADD COLUMN settlements_reviewed_at timestamptz;

CREATE TABLE money_terminals (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  channel     text NOT NULL CHECK (length(channel) BETWEEN 1 AND 200),
  terminal    text NOT NULL CHECK (length(terminal) BETWEEN 1 AND 100),
  name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  named_by    text NOT NULL CHECK (length(named_by) <= 200),
  named_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, channel, terminal)
);
ALTER TABLE money_terminals ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_terminals FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_terminals TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON money_terminals TO taskiem_app;

-- +goose Down
DROP TABLE money_terminals;
ALTER TABLE money_in_settings DROP COLUMN settlements_reviewed_at;
DROP INDEX money_entry_reasons_settlement;
-- What was marked as a payout goes back to words of the business's own, so
-- the older checks hold; a withdrawal goes back to a sale.
ALTER TABLE money_entry_reasons DISABLE TRIGGER money_entry_reason_kept;
UPDATE money_entry_reasons SET reason = 'other', words = 'POS settlement' WHERE reason = 'settlement';
ALTER TABLE money_entry_reasons ENABLE TRIGGER money_entry_reason_kept;
UPDATE money_in_rules SET reason = 'other', words = 'POS settlement' WHERE reason = 'settlement';
ALTER TABLE money_entries DISABLE TRIGGER money_entry_kept;
UPDATE money_entries SET kind = 'pos_sale' WHERE kind = 'pos_withdrawal';
ALTER TABLE money_entries ENABLE TRIGGER money_entry_kept;
ALTER TABLE money_in_rules
  DROP CONSTRAINT money_in_rules_reason_check,
  ADD CONSTRAINT money_in_rules_reason_check CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other'));
ALTER TABLE money_entry_reasons
  DROP CONSTRAINT money_entry_reasons_reason_check,
  ADD CONSTRAINT money_entry_reasons_reason_check CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other'));
ALTER TABLE money_entries
  DROP CONSTRAINT money_entries_kind_check,
  ADD CONSTRAINT money_entries_kind_check CHECK (kind IN ('payment', 'account_credit', 'payout', 'refund', 'pos_sale', 'fee', 'statement', 'cash', 'expense', 'correction')),
  DROP COLUMN terminal, DROP COLUMN method, DROP COLUMN settled_kobo;
