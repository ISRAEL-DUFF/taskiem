-- Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md §5).
--
-- A purchase is a payment of kind bill: prepared, carded, confirmed,
-- limited, approved and paid as any payment is, by the business's managed
-- buy-bill workflow (pay_bill with the payment's own key). On the payment
-- itself the biller is the "bank" (bank_name its name, bank_code its id),
-- the customer number (a phone, a meter, a smartcard) the sealed account
-- with its last four digits, and the name the biller found the account's
-- name; what for is airtime (airtime and data), utilities (electricity)
-- or subscriptions (TV), as the money log keeps it.
--
-- payment_bills keeps the rest beside it: the category, the product (a
-- data plan, a bouquet), the meter type, the meter's address (sealed),
-- and once paid a prepaid meter's token (sealed: shown to who may see the
-- payment) and units.
-- +goose Up
ALTER TABLE payments ADD COLUMN kind text NOT NULL DEFAULT 'transfer' CHECK (kind IN ('transfer', 'bill'));
ALTER TABLE payments DROP CONSTRAINT payments_purpose_check;
ALTER TABLE payments ADD CONSTRAINT payments_purpose_check
  CHECK (purpose IN ('bill', 'wages', 'delivery', 'refund', 'stock', 'other', 'airtime', 'utilities', 'subscriptions'));

CREATE TABLE payment_bills (
  payment_id      uuid PRIMARY KEY REFERENCES payments(id),
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  category        text NOT NULL CHECK (category IN ('airtime', 'data', 'electricity', 'tv')),
  biller_id       text NOT NULL CHECK (length(biller_id) BETWEEN 1 AND 20),
  biller_name     text NOT NULL CHECK (length(biller_name) BETWEEN 1 AND 120),
  customer_field  text NOT NULL CHECK (customer_field IN ('phone', 'meter_number', 'smartcard_number')),
  product_code    text CHECK (length(product_code) BETWEEN 1 AND 80),
  product_name    text CHECK (length(product_name) <= 120),
  meter_type      text CHECK (meter_type IN ('prepaid', 'postpaid')),
  -- A phone's network as its prefix shows it, when the network bought on
  -- was said rather than seen (shown, never bought on alone).
  network_guess   text CHECK (length(network_guess) <= 20),
  address_sealed  jsonb CHECK (address_sealed IS NULL OR address_sealed ? '$pii'),
  token_sealed    jsonb CHECK (token_sealed IS NULL OR token_sealed ? '$pii'),
  units           text CHECK (length(units) <= 40),
  created_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE payment_bills ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_bills FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payment_bills TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON payment_bills TO taskiem_app;

-- How a business buys bills: the managed workflow made from the buy-bill
-- template, and what it was made with (as pay_settings is for paying
-- people).
CREATE TABLE bill_settings (
  tenant_id        uuid PRIMARY KEY REFERENCES tenants(id),
  workflow_id      uuid NOT NULL,
  connection       text NOT NULL,
  funding_account  text NOT NULL DEFAULT '',
  shape            integer NOT NULL DEFAULT 1,
  updated_by       text NOT NULL,
  updated_at       timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE bill_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE bill_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON bill_settings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON bill_settings TO taskiem_app;

-- +goose Down
DROP TABLE bill_settings;
DROP TABLE payment_bills;
DELETE FROM payments WHERE kind = 'bill';
ALTER TABLE payments DROP CONSTRAINT payments_purpose_check;
ALTER TABLE payments ADD CONSTRAINT payments_purpose_check
  CHECK (purpose IN ('bill', 'wages', 'delivery', 'refund', 'stock', 'other'));
ALTER TABLE payments DROP COLUMN kind;
