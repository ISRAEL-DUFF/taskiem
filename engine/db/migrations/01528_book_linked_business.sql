-- A debt recorded in the chat against a linked business ("Ismarty owes
-- me 100") is the business's own note, kept private: a record of the
-- debtor book, never an invoice the other business sees. link_business
-- is the linked business that record stands for, so each later debt or
-- payment finds the same record, and a search shows it once. At most one
-- record per linked business.
-- +goose Up
ALTER TABLE invoice_customers ADD COLUMN link_business uuid;
CREATE UNIQUE INDEX invoice_customers_link_business ON invoice_customers (tenant_id, link_business)
  WHERE link_business IS NOT NULL AND merged_into IS NULL;
GRANT UPDATE (link_business) ON invoice_customers TO taskiem_app;

-- +goose Down
REVOKE UPDATE (link_business) ON invoice_customers FROM taskiem_app;
DROP INDEX invoice_customers_link_business;
ALTER TABLE invoice_customers DROP COLUMN link_business;
