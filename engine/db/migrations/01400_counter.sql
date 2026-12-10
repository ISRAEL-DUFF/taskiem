-- +goose Up
-- The counter (docs/spec/counter.md §5, §11; decision 0076), phases C0 and
-- C1: a sale says where it was made and, for cash, what the buyer gave.
-- Both are written with the sale: the trigger that keeps a sale unchanged
-- stays as it is. A line whose price was changed keeps the listed price
-- beside the price sold, in the sale's lines (listed_kobo).
ALTER TABLE stock_sales
  ADD COLUMN via text CHECK (via IN ('counter', 'chat', 'voice', 'web', 'workflow')),
  ADD COLUMN tendered_kobo bigint,
  ADD CONSTRAINT stock_sales_tendered CHECK (tendered_kobo IS NULL
    OR (paid_how = 'cash' AND tendered_kobo >= amount_kobo AND tendered_kobo <= 100000000000));

-- Whether those who sell but may not manage invoices (a cashier) may sell
-- on credit. Off until the owner turns it on.
ALTER TABLE stock_settings ADD COLUMN cashier_credit boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE stock_settings DROP COLUMN cashier_credit;
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_tendered, DROP COLUMN tendered_kobo, DROP COLUMN via;
