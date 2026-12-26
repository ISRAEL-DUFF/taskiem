-- A business's own bank account, for its customers to pay into when it
-- has no Taskiem wallet and no payments connection takes its invoices
-- (docs/spec/invoice-bank-account.md).
--
-- * business_bank_accounts: one per business, set and changed with the
--   owner's passkey (api). Shown on its invoices' pages and PDFs and in its
--   customers' chats while nothing else takes payments; a customer paying
--   from a Taskiem wallet pays it by bank transfer, and the invoice is
--   counted paid once the transfer goes through. The number is printed on
--   every invoice, so it is kept as it is, not sealed. name_checked: the
--   name came from the bank (a payments connection asked it), else the
--   business typed it.
-- * you_pays.to_own_bank: a wallet payment of an invoice into the
--   business's own bank account: the payer's line, once paid, is written
--   on the business's money too and counted (api you_pays.go).
-- * taskiem_public_invoice_bank_account: an invoice page's business's
--   account, by the page's token, while it is in use.
-- +goose Up
CREATE TABLE business_bank_accounts (
  tenant_id      uuid PRIMARY KEY REFERENCES tenants(id),
  bank_name      text NOT NULL CHECK (length(bank_name) BETWEEN 1 AND 100),
  bank_code      text NOT NULL DEFAULT '' CHECK (length(bank_code) <= 20),
  account_number text NOT NULL CHECK (account_number ~ '^[0-9]{10}$'),
  account_name   text NOT NULL CHECK (length(account_name) BETWEEN 1 AND 200),
  name_checked   boolean NOT NULL DEFAULT false,
  -- in_use: nothing else takes the business's invoices' payments (no
  -- payments connection, no Taskiem wallet giving account numbers), as
  -- the api found when it last looked (on saving it, and each time a card,
  -- a wallet payment or a PDF asks): the invoice page, which cannot ask,
  -- shows it then.
  in_use         boolean NOT NULL DEFAULT false,
  set_by         text NOT NULL,
  set_at         timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE business_bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_bank_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON business_bank_accounts TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON business_bank_accounts TO taskiem_app;
GRANT SELECT (tenant_id, bank_name, account_number, account_name, in_use) ON business_bank_accounts TO taskiem_dispatch;
CREATE POLICY dispatch ON business_bank_accounts FOR SELECT TO taskiem_dispatch USING (true);

ALTER TABLE you_pays ADD COLUMN to_own_bank boolean NOT NULL DEFAULT false;

-- +goose StatementBegin
CREATE FUNCTION taskiem_public_invoice_bank_account(p_token_hash bytea)
RETURNS TABLE (bank_name text, account_number text, account_name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT b.bank_name, b.account_number, b.account_name
    FROM customer_invoices i
    JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
    JOIN business_bank_accounts b ON b.tenant_id = i.tenant_id
   WHERE i.page_token_hash = p_token_hash AND i.sent_at IS NOT NULL AND b.in_use
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_invoice_bank_account(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_invoice_bank_account(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_invoice_bank_account(bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_invoice_bank_account(bytea);
ALTER TABLE you_pays DROP COLUMN to_own_bank;
DROP TABLE business_bank_accounts;
