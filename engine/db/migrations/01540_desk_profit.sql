-- +goose Up
-- E-commerce E5 (docs/spec/ecommerce.md §10, §11): what the desk made.
--
-- desk_commission is what a sales person earns for an order that was
-- delivered and paid: an amount, or a share of what the buyer paid, for
-- one person or (user_id NULL) for everyone without a rule of their own.
-- desk_sources are the words a business's own links carry (?src=), with a
-- name; desk_source_spend is what the business says it spent on one, for
-- a day or for a whole month. Nothing is read from an advertiser.

CREATE TABLE desk_commission (
  id        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  user_id   uuid REFERENCES users(id),
  kind      text NOT NULL CHECK (kind IN ('amount', 'percent')),
  -- Kobo for an amount; hundredths of a percent for a share (250 is 2.5%).
  value     bigint NOT NULL CHECK (value >= 0),
  set_by    text NOT NULL,
  set_at    timestamptz NOT NULL DEFAULT now(),
  CHECK ((kind = 'amount' AND value <= 100000000) OR (kind = 'percent' AND value <= 10000))
);
CREATE UNIQUE INDEX desk_commission_one ON desk_commission (tenant_id, COALESCE(user_id, '00000000-0000-0000-0000-000000000000'));
ALTER TABLE desk_commission ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_commission FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_commission TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON desk_commission TO taskiem_app;

CREATE TABLE desk_sources (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  word       text NOT NULL CHECK (word ~ '^[a-z0-9][a-z0-9_-]{0,39}$'),
  name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
  -- A person paid by what they bring.
  marketer   boolean NOT NULL DEFAULT false,
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, word)
);
ALTER TABLE desk_sources ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_sources FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_sources TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (name, marketer), DELETE ON desk_sources TO taskiem_app;

CREATE TABLE desk_source_spend (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  word        text NOT NULL CHECK (word ~ '^[a-z0-9][a-z0-9_-]{0,39}$'),
  -- The day it was spent; the month's first day when it is for the month.
  day         date NOT NULL,
  whole_month boolean NOT NULL DEFAULT false,
  amount_kobo bigint NOT NULL CHECK (amount_kobo BETWEEN 1 AND 1000000000000),
  entered_by  text NOT NULL,
  entered_at  timestamptz NOT NULL DEFAULT now(),
  CHECK (NOT whole_month OR extract(day FROM day) = 1),
  UNIQUE (tenant_id, word, day, whole_month)
);
ALTER TABLE desk_source_spend ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_source_spend FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_source_spend TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (amount_kobo, entered_by, entered_at), DELETE ON desk_source_spend TO taskiem_app;

-- Profit reads the desk's orders by when they came, were answered and
-- were delivered.
CREATE INDEX desk_orders_created ON desk_orders (tenant_id, created_at);
CREATE INDEX desk_orders_answered ON desk_orders (tenant_id, answered_at) WHERE answered_at IS NOT NULL;

-- +goose Down
DROP INDEX desk_orders_answered;
DROP INDEX desk_orders_created;
DROP TABLE desk_source_spend;
DROP TABLE desk_sources;
DROP TABLE desk_commission;
