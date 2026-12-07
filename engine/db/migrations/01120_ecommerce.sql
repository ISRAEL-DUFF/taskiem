-- E-commerce (docs/spec/ecommerce.md, decision 0075), phase E0: the area's
-- switch, the order desk's record of who holds an order, and where an
-- order's buyer came from.
--
-- The area is a row of business_areas as the five stored areas are. No row
-- is written here: a business with none follows the default in engine/areas,
-- which is off for E-commerce until an owner turns it on.
--
-- desk_orders holds one row per order on the desk: the sales person it was
-- given to and their answer. desk_events is what happened to it (given,
-- answered, the buyer's details opened), for the audit and the figures.
--
-- storefront_orders.source is the word a seller's own link carried
-- (?src=facebook-dec): a word, never a tracker.

-- +goose Up
ALTER TABLE business_areas DROP CONSTRAINT business_areas_area_check;
ALTER TABLE business_areas ADD CONSTRAINT business_areas_area_check
  CHECK (area IN ('storefront', 'orders', 'stock', 'money', 'links', 'ecommerce'));

ALTER TABLE storefront_orders ADD COLUMN source text CHECK (source IS NULL OR source ~ '^[a-z0-9][a-z0-9_-]{0,39}$');

CREATE TABLE desk_orders (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  order_id    uuid NOT NULL REFERENCES storefront_orders(id),
  reference   text NOT NULL,
  -- Who holds it; nobody when the business has no sales person yet.
  holder      uuid REFERENCES users(id),
  given_at    timestamptz,
  given_by    text NOT NULL DEFAULT '',
  state       text NOT NULL DEFAULT 'new' CHECK (state IN ('new', 'confirmed', 'cancelled')),
  reason      text NOT NULL DEFAULT '' CHECK (length(reason) <= 300),
  answered_by uuid REFERENCES users(id),
  answered_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, order_id),
  CHECK ((state = 'new') = (answered_at IS NULL))
);
CREATE UNIQUE INDEX desk_orders_reference ON desk_orders (tenant_id, reference);
CREATE INDEX desk_orders_holder ON desk_orders (tenant_id, holder, state);
ALTER TABLE desk_orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_orders FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_orders TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON desk_orders TO taskiem_app;

CREATE TABLE desk_events (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  order_id   uuid NOT NULL,
  kind       text NOT NULL CHECK (kind IN ('given', 'answered', 'opened')),
  user_id    uuid REFERENCES users(id),
  by         text NOT NULL DEFAULT '',
  detail     jsonb NOT NULL DEFAULT '{}',
  at         timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, order_id) REFERENCES desk_orders (tenant_id, order_id)
);
CREATE INDEX desk_events_order ON desk_events (tenant_id, order_id, at);
-- A buyer's details opened by one person are recorded once per order.
CREATE UNIQUE INDEX desk_events_opened ON desk_events (tenant_id, order_id, user_id) WHERE kind = 'opened';
ALTER TABLE desk_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_events TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON desk_events TO taskiem_app;

-- +goose Down
DROP TABLE desk_events;
DROP TABLE desk_orders;
ALTER TABLE storefront_orders DROP COLUMN source;
DELETE FROM business_areas WHERE area = 'ecommerce';
ALTER TABLE business_areas DROP CONSTRAINT business_areas_area_check;
ALTER TABLE business_areas ADD CONSTRAINT business_areas_area_check
  CHECK (area IN ('storefront', 'orders', 'stock', 'money', 'links'));
