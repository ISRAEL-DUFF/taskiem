-- How a business's things come (docs/spec/understanding.md, phase 4):
-- "1 carton of Indomie is 40 pieces", told in the chat or learnt when
-- staff answer how many of what a product is sold by a customer's "2
-- cartons" was. A sale or an order in another unit than the one the
-- product is sold or counted by is converted by it; with none known, it
-- is asked, never guessed.

-- +goose Up
CREATE TABLE item_units (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  -- The thing, by its name folded as the chat matches names
  -- (matchKey): the same for its product and its stock item.
  item        text NOT NULL CHECK (length(item) BETWEEN 1 AND 200),
  -- The unit people say ("carton"), for one, lower case.
  unit        text NOT NULL CHECK (length(unit) BETWEEN 1 AND 40),
  -- How many of what the thing is sold or counted by one of it is.
  per         bigint NOT NULL CHECK (per BETWEEN 1 AND 1000000),
  made_by     text NOT NULL CHECK (length(made_by) BETWEEN 1 AND 200),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, item, unit)
);
ALTER TABLE item_units ENABLE ROW LEVEL SECURITY;
ALTER TABLE item_units FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON item_units TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON item_units TO taskiem_app;

-- +goose Down
DROP TABLE item_units;
