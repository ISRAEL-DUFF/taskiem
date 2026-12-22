-- Orders accepted with no person at the seller (business links §7.1).
--
-- link_orders.change_by: who made the change on an order, a person at
-- the seller or Taskiem itself ("system:link-orders", the order at the
-- seller's own prices). The buyer takes a person's change as the
-- seller's standing offer; one Taskiem made is checked again when the
-- buyer takes it.
--
-- storefronts.catalogue_read_at: when the last refresh of the copy of
-- the catalogue began to read the catalogue's table. A write to the
-- table's rows after it (table_row_changes) leaves the copy behind: no
-- order is then accepted by itself at the copy's prices.
-- +goose Up
ALTER TABLE link_orders ADD COLUMN change_by text;
ALTER TABLE storefronts ADD COLUMN catalogue_read_at timestamptz;

-- +goose Down
ALTER TABLE storefronts DROP COLUMN catalogue_read_at;
ALTER TABLE link_orders DROP COLUMN change_by;
