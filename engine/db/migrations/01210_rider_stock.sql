-- E-commerce E3 (docs/spec/ecommerce.md §7): stock held by riders (a
-- delivery agent is a rider with stock, decision 0075).
--
-- A stock item's count stays the business's whole count, moved only by
-- stock_movements as before. Of that count, rider_stock says how much
-- each rider holds, and stock_sendings how much is on the way to one. What
-- is on the shelf is the count less both. So nothing changes for a
-- business with no rider holding anything.
--
-- A sending is 'sent' until the rider says it arrived ('arrived'), or that
-- not all came ('asked', until the business records how many did:
-- 'short', the rest a stock loss). rider_stock_moves is what happened to a
-- rider's holding, for their row and for the losses against them.

-- +goose Up
CREATE TABLE rider_stock (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  rider_id      uuid NOT NULL REFERENCES riders(id),
  stock_item_id uuid NOT NULL,
  count         bigint NOT NULL DEFAULT 0 CHECK (count >= 0),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, rider_id, stock_item_id),
  FOREIGN KEY (tenant_id, stock_item_id) REFERENCES stock_items (tenant_id, id)
);
CREATE INDEX rider_stock_item ON rider_stock (tenant_id, stock_item_id);
ALTER TABLE rider_stock ENABLE ROW LEVEL SECURITY;
ALTER TABLE rider_stock FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rider_stock TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON rider_stock TO taskiem_app;

CREATE TABLE stock_sendings (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  rider_id      uuid NOT NULL REFERENCES riders(id),
  stock_item_id uuid NOT NULL,
  quantity      bigint NOT NULL CHECK (quantity BETWEEN 1 AND 1000000),
  -- How many arrived, once known.
  arrived       bigint CHECK (arrived IS NULL OR arrived >= 0),
  status        text NOT NULL DEFAULT 'sent' CHECK (status IN ('sent', 'asked', 'arrived', 'short')),
  carrier       text NOT NULL DEFAULT '' CHECK (length(carrier) <= 80),
  waybill       text NOT NULL DEFAULT '' CHECK (length(waybill) <= 80),
  sent_by       text NOT NULL,
  sent_at       timestamptz NOT NULL DEFAULT now(),
  answered_at   timestamptz,
  answered_by   text NOT NULL DEFAULT '',
  -- When the rider was sent its card in their chat.
  told_at       timestamptz,
  FOREIGN KEY (tenant_id, stock_item_id) REFERENCES stock_items (tenant_id, id),
  CHECK (arrived IS NULL OR arrived <= quantity),
  CHECK ((status IN ('arrived', 'short')) = (arrived IS NOT NULL))
);
CREATE INDEX stock_sendings_open ON stock_sendings (tenant_id, rider_id) WHERE status IN ('sent', 'asked');
CREATE INDEX stock_sendings_item ON stock_sendings (tenant_id, stock_item_id) WHERE status IN ('sent', 'asked');
ALTER TABLE stock_sendings ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_sendings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON stock_sendings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON stock_sendings TO taskiem_app;

CREATE TABLE rider_stock_moves (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  rider_id      uuid NOT NULL REFERENCES riders(id),
  stock_item_id uuid NOT NULL,
  kind          text NOT NULL CHECK (kind IN ('arrived', 'lost_on_way', 'delivered', 'returned', 'counted')),
  -- The change to what the rider holds (lost_on_way: what never reached
  -- them, which changes nothing they hold).
  change        bigint NOT NULL,
  -- What was lost: on the way, or found missing at a count.
  lost          bigint NOT NULL DEFAULT 0 CHECK (lost >= 0),
  reference     text NOT NULL DEFAULT '',
  actor         text NOT NULL,
  at            timestamptz NOT NULL DEFAULT now(),
  key           text NOT NULL CHECK (length(key) BETWEEN 1 AND 200),
  UNIQUE (tenant_id, key)
);
CREATE INDEX rider_stock_moves_rider ON rider_stock_moves (tenant_id, rider_id, at);
ALTER TABLE rider_stock_moves ENABLE ROW LEVEL SECURITY;
ALTER TABLE rider_stock_moves FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rider_stock_moves TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON rider_stock_moves TO taskiem_app;

-- +goose Down
DROP TABLE rider_stock_moves;
DROP TABLE stock_sendings;
DROP TABLE rider_stock;
