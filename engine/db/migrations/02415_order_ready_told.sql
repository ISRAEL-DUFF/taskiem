-- When an order's customer was told it is ready to collect. A business
-- that does not use the Ready stage still tells a customer who collects
-- (accepting the order promised it), so being told is kept apart from the
-- stage the order is in.
-- +goose Up
ALTER TABLE storefront_orders ADD COLUMN ready_told_at timestamptz;

-- +goose Down
ALTER TABLE storefront_orders DROP COLUMN ready_told_at;
