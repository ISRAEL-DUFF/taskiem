-- E-commerce E4 (docs/spec/ecommerce.md §8): remittance for a rider far
-- from the business.
--
-- riders.keeps_fee: the rider keeps their fee from the cash they take at
-- the door and sends back the rest. deliveries.fee_kept_kobo is how much
-- of a delivery's fee was kept that way: it is not owed back, and not
-- paid again in a payout.

-- +goose Up
ALTER TABLE riders ADD COLUMN keeps_fee boolean NOT NULL DEFAULT false;
ALTER TABLE deliveries ADD COLUMN fee_kept_kobo bigint NOT NULL DEFAULT 0 CHECK (fee_kept_kobo >= 0);
ALTER TABLE deliveries ADD CONSTRAINT deliveries_fee_kept_check CHECK (fee_kept_kobo <= fee_kobo);

-- +goose Down
ALTER TABLE deliveries DROP CONSTRAINT deliveries_fee_kept_check;
ALTER TABLE deliveries DROP COLUMN fee_kept_kobo;
ALTER TABLE riders DROP COLUMN keeps_fee;
