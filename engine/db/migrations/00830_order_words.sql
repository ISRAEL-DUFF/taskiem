-- The words a business's customers use for its things (docs/spec/
-- understanding.md, phase 4): when staff pick the item for a line of a
-- customer's order that matched nothing ("3 crate malt"), or add it as a
-- new product, the line's words for the thing ("malt") are kept with the
-- item, so the next order that says them is matched at once. Only the
-- words for a thing are kept, folded; nothing of who said them.

-- +goose Up
CREATE TABLE order_words (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  -- The words, folded (lower case, no accents), without how many or
  -- the unit: "malt", "indomie chicken".
  words       text NOT NULL CHECK (length(words) BETWEEN 1 AND 120),
  -- The catalogue's item they name (storefront.Item.ID).
  item_id     text NOT NULL CHECK (length(item_id) BETWEEN 1 AND 100),
  made_by     text NOT NULL CHECK (length(made_by) BETWEEN 1 AND 200),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, words)
);
ALTER TABLE order_words ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_words FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_words TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON order_words TO taskiem_app;

-- +goose Down
DROP TABLE order_words;
