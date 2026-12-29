-- +goose Up
-- A product taken off the shop (Show on your storefront), or out of the
-- catalogue, is off the price lists that hold it too, as the switch says,
-- until it shows again: kept on the list with its price, never offered.
-- Written by Taskiem after each copy of the catalogue.
ALTER TABLE price_list_items ADD COLUMN hidden boolean NOT NULL DEFAULT false;
GRANT UPDATE (hidden) ON price_list_items TO taskiem_app;

-- An order whose text message could not go (the month's texts are used
-- up): its supplier was told nothing, and the business is told so.
ALTER TABLE purchase_orders ADD COLUMN not_told boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE purchase_orders DROP COLUMN not_told;
ALTER TABLE price_list_items DROP COLUMN hidden;
