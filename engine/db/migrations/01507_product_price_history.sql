-- A price change reaches the shop and the order at once (docs/spec/
-- storefronts.md, "Prices at once"; 16 December 2026). Every price an item
-- has had, with when the shop's copy learned it (engine/storefront
-- KeepPrices: a row only when it differs from the item's last), so an
-- order sent with the price the buyer was shown is charged that price
-- when it really was the item's price within the last two hours
-- (PriceWas), else the price now, with a note; a lower price now always
-- wins. item_id is the catalogue row's id (a product, or one of its sizes
-- and colours), or, for a linked supplier's prices as the buyer's mirror
-- has them, link:<link>:<their item id>, kept in the buyer's business.
-- +goose Up
CREATE TABLE product_price_history (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  item_id     text NOT NULL CHECK (length(item_id) BETWEEN 1 AND 200),
  price_kobo  bigint NOT NULL CHECK (price_kobo >= 0),
  set_at      timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX product_price_history_item ON product_price_history (tenant_id, item_id, set_at);
ALTER TABLE product_price_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_price_history FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product_price_history TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON product_price_history TO taskiem_app;

-- +goose Down
DROP TABLE product_price_history;
