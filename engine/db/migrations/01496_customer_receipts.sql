-- Receipts and credit notes for every sale (docs/spec/invoices-and-money-log.md
-- §6.7, "Pay in the chat, then a receipt"): whatever path pays an invoice
-- or an order (its account number, matching, a wallet, cash posted in the
-- chat, the customer's credit), the payment gets a numbered receipt of the
-- business's own, sent into the chats the invoice or order went through,
-- for both sides. Schools keep their own series (school_receipts, 00214):
-- a school's term invoice gets no receipt here.
--
-- * customer_receipts: one per payment part (part_key: the invoice's part,
--   the order's part, or the order paid without a money log entry),
--   numbered RCT-YYYY-NNNN per business and year from a counter locked by
--   its row (customer_doc_counters). Voided, never deleted or changed, when
--   its part is undone or its money went back. told_at / void_told_at: the
--   receipt (its voiding) has been sent to the chats (the API's sweep,
--   api/receipts_tell.go), which taskiem_customer_docs_due finds.
-- * customer_credit_notes: money of the customer's kept as their credit
--   with the business: a transfer that came after the invoice was paid,
--   more than was due, or a wallet payment that came after it was paid.
--   One per entry and invoice; numbered CRN-YYYY-NNNN.
-- * Each has a token of its own (sealed; its hash finds it): /r/<token> on
--   the public host answers Valid or Voided, the business, the number, the
--   amount and the date (taskiem_public_receipt, which answers school
--   receipts too).
-- * customer_invoice_accounts.closed_at: an account number no longer to be
--   paid into because the invoice or order was paid another way (closed_by
--   says how: wallet or paid). Money that still comes into it follows the
--   paid-twice rule (kept as credit, with a credit note).
-- +goose Up
CREATE TABLE customer_doc_counters (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  series     text NOT NULL CHECK (series IN ('RCT', 'CRN')),
  year       int NOT NULL CHECK (year BETWEEN 2000 AND 9999),
  next       int NOT NULL DEFAULT 1 CHECK (next >= 1),
  PRIMARY KEY (tenant_id, series, year)
);
ALTER TABLE customer_doc_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_doc_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_doc_counters TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON customer_doc_counters TO taskiem_app;

CREATE TABLE customer_receipts (
  id              uuid PRIMARY KEY,
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  number          text NOT NULL CHECK (number ~ '^RCT-[0-9]{4}-[0-9]{4,}$'),
  invoice_id      uuid REFERENCES customer_invoices(id),
  order_id        uuid REFERENCES storefront_orders(id),
  part_key        text NOT NULL CHECK (part_key ~ '^[a-z_]+:[0-9a-f-]{36}$'),
  part_id         uuid,                        -- customer_invoice_payments.id or storefront_order_payments.id
  amount_kobo     bigint NOT NULL CHECK (amount_kobo > 0),
  total_kobo      bigint NOT NULL CHECK (total_kobo >= 0),
  left_kobo       bigint NOT NULL CHECK (left_kobo >= 0),  -- still to pay after this payment
  method          text NOT NULL CHECK (method IN ('transfer', 'wallet', 'card', 'cash', 'credit', 'other')),
  method_detail   text NOT NULL DEFAULT '' CHECK (length(method_detail) <= 100),  -- the bank, where known
  paid_at         timestamptz NOT NULL,
  token_hash      bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  token           jsonb NOT NULL,              -- the token itself, sealed
  issued_by       text NOT NULL,
  issued_at       timestamptz NOT NULL DEFAULT now(),
  voided_at       timestamptz,
  void_reason     text CHECK (length(void_reason) <= 200),
  told_at         timestamptz,
  void_told_at    timestamptz,
  UNIQUE (tenant_id, number),
  UNIQUE (tenant_id, part_key),
  CHECK (invoice_id IS NOT NULL OR order_id IS NOT NULL)
);
CREATE INDEX customer_receipts_invoice ON customer_receipts (tenant_id, invoice_id, issued_at) WHERE invoice_id IS NOT NULL;
CREATE INDEX customer_receipts_order ON customer_receipts (tenant_id, order_id, issued_at) WHERE order_id IS NOT NULL;
CREATE INDEX customer_receipts_part ON customer_receipts (part_id) WHERE part_id IS NOT NULL;
CREATE INDEX customer_receipts_untold ON customer_receipts (tenant_id) WHERE told_at IS NULL OR (voided_at IS NOT NULL AND void_told_at IS NULL);
ALTER TABLE customer_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_receipts TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON customer_receipts TO taskiem_app;
GRANT UPDATE (voided_at, void_reason, told_at, void_told_at) ON customer_receipts TO taskiem_app;

CREATE TABLE customer_credit_notes (
  id              uuid PRIMARY KEY,
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  number          text NOT NULL CHECK (number ~ '^CRN-[0-9]{4}-[0-9]{4,}$'),
  invoice_id      uuid NOT NULL REFERENCES customer_invoices(id),
  entry_id        uuid NOT NULL,               -- the money log entry kept as credit
  amount_kobo     bigint NOT NULL CHECK (amount_kobo > 0),
  reason          text NOT NULL CHECK (reason IN ('paid_twice', 'overpaid', 'wallet_after_paid')),
  method          text NOT NULL CHECK (method IN ('transfer', 'wallet', 'card', 'cash', 'credit', 'other')),
  token_hash      bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  token           jsonb NOT NULL,
  issued_by       text NOT NULL,
  issued_at       timestamptz NOT NULL DEFAULT now(),
  told_at         timestamptz,
  UNIQUE (tenant_id, number),
  UNIQUE (tenant_id, entry_id, invoice_id)
);
CREATE INDEX customer_credit_notes_invoice ON customer_credit_notes (tenant_id, invoice_id, issued_at);
CREATE INDEX customer_credit_notes_untold ON customer_credit_notes (tenant_id) WHERE told_at IS NULL;
ALTER TABLE customer_credit_notes ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_credit_notes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_credit_notes TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON customer_credit_notes TO taskiem_app;
GRANT UPDATE (told_at) ON customer_credit_notes TO taskiem_app;

-- A receipt is voided, never deleted or renumbered; a credit note is never
-- changed but for being told.
-- +goose StatementBegin
CREATE FUNCTION taskiem_customer_doc_guard() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'a receipt or credit note is never deleted' USING ERRCODE = '23514';
  END IF;
  IF NEW.number <> OLD.number OR NEW.amount_kobo <> OLD.amount_kobo OR NEW.token_hash <> OLD.token_hash THEN
    RAISE EXCEPTION 'a receipt or credit note is never changed' USING ERRCODE = '23514';
  END IF;
  IF TG_TABLE_NAME = 'customer_receipts' THEN
    IF OLD.voided_at IS NOT NULL AND (NEW.voided_at IS DISTINCT FROM OLD.voided_at OR NEW.void_reason IS DISTINCT FROM OLD.void_reason) THEN
      RAISE EXCEPTION 'a voided receipt stays voided' USING ERRCODE = '23514';
    END IF;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER customer_receipt_guard BEFORE UPDATE OR DELETE ON customer_receipts
  FOR EACH ROW EXECUTE FUNCTION taskiem_customer_doc_guard();
CREATE TRIGGER customer_credit_note_guard BEFORE UPDATE OR DELETE ON customer_credit_notes
  FOR EACH ROW EXECUTE FUNCTION taskiem_customer_doc_guard();

-- An account number closed because the invoice or order was paid another way.
ALTER TABLE customer_invoice_accounts ADD COLUMN closed_at timestamptz;
ALTER TABLE customer_invoice_accounts ADD COLUMN closed_by text CHECK (closed_by IN ('wallet', 'paid'));

-- The businesses with a receipt or credit note still to send (or a
-- voiding still to tell): their ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_customer_docs_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM (
    SELECT r.tenant_id FROM customer_receipts r WHERE r.told_at IS NULL OR (r.voided_at IS NOT NULL AND r.void_told_at IS NULL)
    UNION
    SELECT c.tenant_id FROM customer_credit_notes c WHERE c.told_at IS NULL
  ) d
  LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_customer_docs_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_customer_docs_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_customer_docs_due(int) TO taskiem_app;

CREATE POLICY dispatch ON customer_receipts FOR SELECT TO taskiem_dispatch USING (true);
CREATE POLICY dispatch ON customer_credit_notes FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, number, invoice_id, order_id, amount_kobo, left_kobo, paid_at, token_hash, voided_at, told_at, void_told_at) ON customer_receipts TO taskiem_dispatch;
GRANT SELECT (tenant_id, number, invoice_id, amount_kobo, issued_at, token_hash, told_at) ON customer_credit_notes TO taskiem_dispatch;

-- What a receipt's (or credit note's) check page shows, for its token:
-- Valid or Voided, the business, the number, the amount, the date, what
-- it was for and what was still to pay. School receipts answer here too.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_receipt(p_token_hash bytea)
RETURNS TABLE (tenant_id uuid, kind text, number text, amount_kobo bigint, paid_at timestamptz, voided boolean, left_kobo bigint, for_ref text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.tenant_id, 'school', r.number, r.amount_kobo, r.paid_at, r.voided_at IS NOT NULL, r.balance_after_kobo, i.number
    FROM school_receipts r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active' JOIN customer_invoices i ON i.id = r.invoice_id
   WHERE r.token_hash = p_token_hash
  UNION ALL
  SELECT r.tenant_id, 'receipt', r.number, r.amount_kobo, r.paid_at, r.voided_at IS NOT NULL, r.left_kobo, COALESCE(i.number, o.reference)
    FROM customer_receipts r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'
    LEFT JOIN customer_invoices i ON i.id = r.invoice_id LEFT JOIN storefront_orders o ON o.id = r.order_id
   WHERE r.token_hash = p_token_hash
  UNION ALL
  SELECT c.tenant_id, 'credit', c.number, c.amount_kobo, c.issued_at, false, 0::bigint, i.number
    FROM customer_credit_notes c JOIN tenants t ON t.id = c.tenant_id AND t.status = 'active' JOIN customer_invoices i ON i.id = c.invoice_id
   WHERE c.token_hash = p_token_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_receipt(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_receipt(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_receipt(bytea) TO taskiem_public;

-- The Taskiem chat's line for a business: a payment received with its receipt.
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt'));

-- The chat outbox's receipts: a receipt, its voiding or a credit note to a
-- customer on WhatsApp or Telegram (reach_reference names which).
ALTER TABLE whatsapp_outbox DROP CONSTRAINT whatsapp_outbox_kind_check;
ALTER TABLE whatsapp_outbox ADD CONSTRAINT whatsapp_outbox_kind_check CHECK (kind IN ('approval', 'run_outcome', 'alert', 'notice', 'message', 'invoice', 'match',
  'money_daily', 'school_approval', 'school_family', 'rider', 'sales_evening', 'supplier', 'balance', 'payment', 'payment_batch', 'payee_paid', 'payroll_run', 'receipt'));
ALTER TABLE whatsapp_outbox DROP CONSTRAINT whatsapp_outbox_to_check;
ALTER TABLE whatsapp_outbox ADD CONSTRAINT whatsapp_outbox_to_check
  CHECK ((kind = 'payee_paid' OR (kind IN ('message', 'invoice', 'school_family', 'rider', 'supplier', 'balance', 'receipt')) = (user_id IS NULL))
     AND (kind <> 'payee_paid' OR contact_id IS NULL AND reach_reference IS NULL)
     AND (kind <> 'message' OR (contact_id IS NULL) <> (reach_reference IS NULL))
     AND (kind NOT IN ('invoice', 'school_family', 'rider', 'supplier', 'balance') OR (contact_id IS NOT NULL AND reach_reference IS NULL))
     AND (kind <> 'receipt' OR (contact_id IS NOT NULL AND reach_reference IS NOT NULL))
     AND ((kind IN ('invoice', 'balance', 'receipt')) = (invoice_id IS NOT NULL))
     AND ((kind = 'match') = (entry_id IS NOT NULL))
     AND ((kind IN ('money_daily', 'sales_evening')) = (digest_id IS NOT NULL))
     AND ((kind IN ('payment', 'payee_paid')) = (payment_id IS NOT NULL))
     AND ((kind = 'payment_batch') = (batch_id IS NOT NULL)));

-- A wallet payment that came after its invoice was paid is kept as the
-- payer's credit (outcome credit).
ALTER TABLE you_pays DROP CONSTRAINT you_pays_outcome_check;
ALTER TABLE you_pays ADD CONSTRAINT you_pays_outcome_check CHECK (outcome IN ('counted', 'by_bank', 'not_counted', 'marked', 'not_marked', 'credit'));

-- +goose Down
UPDATE you_pays SET outcome = 'not_counted' WHERE outcome = 'credit';
ALTER TABLE you_pays DROP CONSTRAINT you_pays_outcome_check;
ALTER TABLE you_pays ADD CONSTRAINT you_pays_outcome_check CHECK (outcome IN ('counted', 'by_bank', 'not_counted', 'marked', 'not_marked'));
DELETE FROM whatsapp_outbox WHERE kind = 'receipt';
ALTER TABLE whatsapp_outbox DROP CONSTRAINT whatsapp_outbox_to_check;
ALTER TABLE whatsapp_outbox ADD CONSTRAINT whatsapp_outbox_to_check
  CHECK ((kind = 'payee_paid' OR (kind IN ('message', 'invoice', 'school_family', 'rider', 'supplier', 'balance')) = (user_id IS NULL))
     AND (kind <> 'payee_paid' OR contact_id IS NULL AND reach_reference IS NULL)
     AND (kind <> 'message' OR (contact_id IS NULL) <> (reach_reference IS NULL))
     AND (kind NOT IN ('invoice', 'school_family', 'rider', 'supplier', 'balance') OR (contact_id IS NOT NULL AND reach_reference IS NULL))
     AND ((kind IN ('invoice', 'balance')) = (invoice_id IS NOT NULL))
     AND ((kind = 'match') = (entry_id IS NOT NULL))
     AND ((kind IN ('money_daily', 'sales_evening')) = (digest_id IS NOT NULL))
     AND ((kind IN ('payment', 'payee_paid')) = (payment_id IS NOT NULL))
     AND ((kind = 'payment_batch') = (batch_id IS NOT NULL)));
ALTER TABLE whatsapp_outbox DROP CONSTRAINT whatsapp_outbox_kind_check;
ALTER TABLE whatsapp_outbox ADD CONSTRAINT whatsapp_outbox_kind_check CHECK (kind IN ('approval', 'run_outcome', 'alert', 'notice', 'message', 'invoice', 'match',
  'money_daily', 'school_approval', 'school_family', 'rider', 'sales_evening', 'supplier', 'balance', 'payment', 'payment_batch', 'payee_paid', 'payroll_run'));
DELETE FROM chat_history WHERE kind = 'customer_receipt';
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read'));
DROP FUNCTION taskiem_public_receipt(bytea);
DROP FUNCTION taskiem_customer_docs_due(int);
ALTER TABLE customer_invoice_accounts DROP COLUMN closed_by;
ALTER TABLE customer_invoice_accounts DROP COLUMN closed_at;
DROP TRIGGER customer_credit_note_guard ON customer_credit_notes;
DROP TRIGGER customer_receipt_guard ON customer_receipts;
DROP FUNCTION taskiem_customer_doc_guard();
DROP TABLE customer_credit_notes;
DROP TABLE customer_receipts;
DROP TABLE customer_doc_counters;
