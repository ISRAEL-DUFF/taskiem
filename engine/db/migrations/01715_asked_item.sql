-- The supplier's item a line's price was shown for (business links §7.2).
--
-- purchase_lines.shown_item_id, shown_unit: on an order to a linked
-- supplier, the supplier's own item the line is for, and the unit the
-- supplier counts it in, as the buyer's copy of the supplier's prices had
-- them when the line's price was shown (or, for a line the buyer said is
-- one of the supplier's items, when it was drafted). They go to the
-- supplier with the order: a line that is another item, or the item in
-- another unit, when the order is accepted is the supplier's change,
-- whatever its price. Empty on a line written by hand that was shown no
-- price.
-- +goose Up
ALTER TABLE purchase_lines ADD COLUMN shown_item_id text CHECK (shown_item_id IS NULL OR length(shown_item_id) BETWEEN 1 AND 200);
ALTER TABLE purchase_lines ADD COLUMN shown_unit text CHECK (shown_unit IS NULL OR length(shown_unit) <= 80);
GRANT UPDATE (shown_item_id, shown_unit) ON purchase_lines TO taskiem_app;

-- +goose Down
REVOKE UPDATE (shown_item_id, shown_unit) ON purchase_lines FROM taskiem_app;
ALTER TABLE purchase_lines DROP COLUMN shown_unit;
ALTER TABLE purchase_lines DROP COLUMN shown_item_id;
