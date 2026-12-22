-- What a purchase order was approved at (business links §7.1, stock §6).
--
-- purchase_orders.approved_kobo: what the order was weighed at against
-- the business's purchase limit when it was sent: each line at its own
-- price, a line with none at the linked supplier's price the business
-- was shown. A seller's answer that takes the order above the limit and
-- above this is a new approval. Empty on an order sent before this was
-- kept: its total stands for it.
--
-- link_orders.approved_to_kobo: on the seller's side, the most the order
-- may be accepted at with no new step of the buyer's: the greater of the
-- buyer's purchase limit and what the order was approved at, as the
-- order arrived. An accept above it is put to the buyer as the seller's
-- change, so the buyer's own rule for who approves applies. Empty when
-- the buyer has no limit, and on an order the seller drafted (the buyer
-- confirms that one itself). It is never shown to the seller.
-- +goose Up
ALTER TABLE purchase_orders ADD COLUMN approved_kobo bigint CHECK (approved_kobo IS NULL OR approved_kobo >= 0);
ALTER TABLE link_orders ADD COLUMN approved_to_kobo bigint CHECK (approved_to_kobo IS NULL OR approved_to_kobo >= 0);

-- +goose Down
ALTER TABLE link_orders DROP COLUMN approved_to_kobo;
ALTER TABLE purchase_orders DROP COLUMN approved_kobo;
