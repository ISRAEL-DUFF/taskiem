-- Merging two customers (docs/spec/app-finishing-touches.md, item 2): the
-- same customer kept as two ("Xenos" and "Xenos cloud technologies") made
-- one by the owner, and undone if it was wrong. A merge moves one
-- customer's invoices, money and accounts onto the other and keeps here
-- what it moved and from where, so Undo puts each back.
--
-- A customer of the book merged into another keeps their record, marked
-- merged_into: the name lookup leaves them out until the merge is undone.
-- +goose Up
CREATE TABLE customer_merges (
  id             uuid PRIMARY KEY,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  from_customer  text NOT NULL,            -- who was merged (Invoice.CustomerID)
  into_customer  text NOT NULL,            -- who they were merged into
  moved          jsonb NOT NULL,           -- what moved, as it was: sealed values stay sealed
  merged_by      text NOT NULL,
  merged_at      timestamptz NOT NULL DEFAULT now(),
  undone_by      text,
  undone_at      timestamptz,
  CHECK (from_customer <> into_customer)
);
CREATE INDEX customer_merges_tenant ON customer_merges (tenant_id, merged_at DESC);
ALTER TABLE customer_merges ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_merges FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_merges TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON customer_merges TO taskiem_app;
GRANT UPDATE (undone_by, undone_at) ON customer_merges TO taskiem_app;

ALTER TABLE invoice_customers ADD COLUMN merged_into text;
GRANT UPDATE (merged_into) ON invoice_customers TO taskiem_app;

-- What a merge moves besides invoices (whose customer, subject_id and
-- customer_key are granted already): the customer's money, what the
-- payers they paid as were learnt to be, and their accounts.
GRANT UPDATE (customer_id) ON money_entry_customers TO taskiem_app;
GRANT UPDATE (customer_id) ON money_payers TO taskiem_app;
GRANT UPDATE (customer_id) ON customer_accounts TO taskiem_app;

-- A customer known by an email only (an invoice sent to an email, the
-- tester's ispend) can be in the book too, under their email's subject as
-- a phone's customer is under their phone's: a debt or a payment recorded
-- for them joins the invoices sent to them.
ALTER TABLE invoice_customers DROP CONSTRAINT invoice_customers_customer_id_check;
ALTER TABLE invoice_customers ADD CONSTRAINT invoice_customers_customer_id_check
  CHECK (customer_id = 'key:book:' || id::text OR (customer_id = subject_id AND (subject_id LIKE 'phone:%' OR subject_id LIKE 'email:%')));

-- The Taskiem chat's Who owes you cards (api/chat_debtors.go): the list
-- under "who owes me" and a payment recorded.
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt', 'order_day', 'debtors', 'debt_paid'));

-- +goose Down
DELETE FROM chat_history WHERE kind IN ('debtors', 'debt_paid');
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt', 'order_day'));
ALTER TABLE invoice_customers DROP CONSTRAINT invoice_customers_customer_id_check;
ALTER TABLE invoice_customers ADD CONSTRAINT invoice_customers_customer_id_check
  CHECK (customer_id = 'key:book:' || id::text OR (customer_id = subject_id AND subject_id LIKE 'phone:%')) NOT VALID;
REVOKE UPDATE (customer_id) ON customer_accounts FROM taskiem_app;
REVOKE UPDATE (customer_id) ON money_payers FROM taskiem_app;
REVOKE UPDATE (customer_id) ON money_entry_customers FROM taskiem_app;
REVOKE UPDATE (merged_into) ON invoice_customers FROM taskiem_app;
ALTER TABLE invoice_customers DROP COLUMN merged_into;
DROP TABLE customer_merges;
