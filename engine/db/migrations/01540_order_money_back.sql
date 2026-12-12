-- Money a rail took back after it was counted towards a storefront order
-- (docs/matching.md, Money that went back). An order that has gone on
-- (its workflow was started, it was paid at its checkout page, or it was
-- decided since) cannot go back to unpaid, so it is marked instead: when
-- the money first went back, and how much of what it was paid has.
-- +goose Up
ALTER TABLE storefront_orders ADD COLUMN money_back_at timestamptz;
ALTER TABLE storefront_orders ADD COLUMN money_back_kobo bigint NOT NULL DEFAULT 0 CHECK (money_back_kobo >= 0);

-- +goose Down
ALTER TABLE storefront_orders DROP COLUMN money_back_kobo;
ALTER TABLE storefront_orders DROP COLUMN money_back_at;
