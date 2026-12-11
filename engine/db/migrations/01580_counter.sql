-- +goose Up
-- The counter (docs/spec/counter.md §5, §11; decision 0076), phases C0 and
-- C1: a sale says where it was made and, for cash, what the buyer gave.
-- Both are written with the sale: the trigger that keeps a sale unchanged
-- stays as it is. A line whose price was changed keeps the listed price
-- beside the price sold, in the sale's lines (listed_kobo).
ALTER TABLE stock_sales
  ADD COLUMN via text CHECK (via IN ('counter', 'chat', 'voice', 'web', 'workflow')),
  ADD COLUMN tendered_kobo bigint,
  -- Made on a phone with no connection and sent later (counter §8): its
  -- prices are those the phone showed, whatever is listed by then.
  ADD COLUMN offline boolean NOT NULL DEFAULT false,
  ADD CONSTRAINT stock_sales_tendered CHECK (tendered_kobo IS NULL
    OR (paid_how = 'cash' AND tendered_kobo >= amount_kobo AND tendered_kobo <= 100000000000));

-- Whether those who sell but may not manage invoices (a cashier) may sell
-- on credit. Off until the owner turns it on.
ALTER TABLE stock_settings ADD COLUMN cashier_credit boolean NOT NULL DEFAULT false;

-- An API key made before sale.price existed could change a price with
-- table.edit alone: it keeps doing so. A key's permissions are still cut
-- to its owner's, so a cashier's key gains nothing.
UPDATE api_keys SET permissions = array_append(permissions, 'sale.price')
  WHERE 'table.edit' = ANY (permissions) AND NOT ('sale.price' = ANY (permissions)) AND revoked_at IS NULL;

-- +goose Down
UPDATE api_keys SET permissions = array_remove(permissions, 'sale.price') WHERE 'sale.price' = ANY (permissions);
ALTER TABLE stock_settings DROP COLUMN cashier_credit;
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_tendered, DROP COLUMN tendered_kobo, DROP COLUMN offline, DROP COLUMN via;
