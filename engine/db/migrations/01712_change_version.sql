-- The supplier's change a buyer takes is the one it saw (business links
-- §7.1).
--
-- purchase_orders.change_version: on an order to a linked supplier whose
-- supplier answered with a change, the name of that change as the
-- supplier's side made it (a digest of its lines), mirrored with the
-- change. The buyer's accept or counter says which change its person saw;
-- the supplier's side takes it only when that is its change now, line
-- for line. Empty when there is no change, and on a change mirrored
-- before this was kept: its lines alone are compared.
-- +goose Up
ALTER TABLE purchase_orders ADD COLUMN change_version text CHECK (change_version IS NULL OR length(change_version) <= 64);

-- +goose Down
ALTER TABLE purchase_orders DROP COLUMN change_version;
