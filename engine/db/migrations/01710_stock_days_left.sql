-- E-commerce (docs/spec/ecommerce.md §10.4): how many days each product's
-- stock lasts at the pace it is delivered, and the owner told when it
-- falls under the business's number.
--
-- stock_settings.low_days is that number, in days (5 until the business
-- sets its own). stock_running_low holds what is under it now: a product
-- (rider_id NULL: the business's whole count), or what one rider holds of
-- it, with when the riders' sweep found it so. The owner is told when a
-- row is added, and a row is taken off once back at or above the number,
-- so each time it falls under is told once.

-- +goose Up
ALTER TABLE stock_settings ADD COLUMN low_days int NOT NULL DEFAULT 5 CHECK (low_days BETWEEN 1 AND 60);

CREATE TABLE stock_running_low (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  stock_item_id uuid NOT NULL,
  rider_id      uuid REFERENCES riders(id),
  since         timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, stock_item_id) REFERENCES stock_items (tenant_id, id)
);
CREATE UNIQUE INDEX stock_running_low_one ON stock_running_low
  (tenant_id, stock_item_id, (COALESCE(rider_id, '00000000-0000-0000-0000-000000000000'::uuid)));
ALTER TABLE stock_running_low ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_running_low FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON stock_running_low TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON stock_running_low TO taskiem_app;

-- The sweep's businesses: also those with a delivery made in the last 15
-- days, whose stock has a pace to last at (14 whole days and today).
CREATE INDEX deliveries_delivered ON deliveries (delivered_at) WHERE status = 'delivered';
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_dispatch_tenants()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id FROM deliveries d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.status IN ('offered', 'accepted', 'picked_up', 'arrived') OR d.rated_at > now() - interval '1 day'
      OR (d.status = 'delivered' AND d.finished_at IS NULL AND d.delivered_at > now() - interval '7 days')
      OR (d.status = 'delivered' AND d.delivered_at > now() - interval '15 days')
  UNION
  SELECT r.tenant_id FROM rider_remittances r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active' WHERE r.settled_at IS NULL
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_dispatch_tenants()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id FROM deliveries d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.status IN ('offered', 'accepted', 'picked_up', 'arrived') OR d.rated_at > now() - interval '1 day'
      OR (d.status = 'delivered' AND d.finished_at IS NULL AND d.delivered_at > now() - interval '7 days')
  UNION
  SELECT r.tenant_id FROM rider_remittances r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active' WHERE r.settled_at IS NULL
$$;
-- +goose StatementEnd
DROP INDEX deliveries_delivered;
DROP TABLE stock_running_low;
ALTER TABLE stock_settings DROP COLUMN low_days;
