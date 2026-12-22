-- The price a buyer was shown for a line it named no price for
-- (business links §7.1).
--
-- purchase_lines.shown_kobo: on an order to a linked supplier, the
-- supplier's price for the line in the buyer's own copy of its prices
-- when the order was sent, for a line the buyer gave no price. The
-- seller's side may accept the line at that price and no other: any
-- other price goes back to the buyer as the seller's change. Empty when
-- the buyer named a price, or was shown none.
-- +goose Up
ALTER TABLE purchase_lines ADD COLUMN shown_kobo bigint CHECK (shown_kobo IS NULL OR shown_kobo > 0);
GRANT UPDATE (shown_kobo) ON purchase_lines TO taskiem_app;

-- +goose Down
REVOKE UPDATE (shown_kobo) ON purchase_lines FROM taskiem_app;
ALTER TABLE purchase_lines DROP COLUMN shown_kobo;
