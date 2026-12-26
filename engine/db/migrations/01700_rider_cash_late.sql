-- E-commerce (docs/spec/ecommerce.md §10.2): the owner is told when a
-- rider has held cash collected at the door longer than the business's
-- limit.
--
-- dispatch_settings.cash_late_days is the limit, in days (2 until the
-- business sets its own). rider_cash_late holds the riders whose oldest
-- cash is past it now, with when the sweep found it so: the owner is told
-- when a rider is added, and a rider is taken off once below the limit
-- again, so each time the limit is passed is told once.

-- +goose Up
ALTER TABLE dispatch_settings ADD COLUMN cash_late_days int NOT NULL DEFAULT 2 CHECK (cash_late_days BETWEEN 1 AND 30);

CREATE TABLE rider_cash_late (
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  rider_id  uuid NOT NULL REFERENCES riders(id),
  since     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, rider_id)
);
ALTER TABLE rider_cash_late ENABLE ROW LEVEL SECURITY;
ALTER TABLE rider_cash_late FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rider_cash_late TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON rider_cash_late TO taskiem_app;

-- +goose Down
DROP TABLE rider_cash_late;
ALTER TABLE dispatch_settings DROP COLUMN cash_late_days;
