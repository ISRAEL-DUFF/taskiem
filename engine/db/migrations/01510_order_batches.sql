-- A busy day of orders, phase 2: actions on many orders at once (POST
-- /v1/orders/batch; docs/spec/busy-day.md). Each batch is sent with a key
-- of the caller's; sent again with the same key (a retry after a dropped
-- connection) it answers what it answered the first time and moves
-- nothing again. Kept a week.
-- +goose Up
CREATE TABLE order_batches (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  key         text NOT NULL CHECK (length(key) BETWEEN 8 AND 100),
  action      text NOT NULL CHECK (length(action) BETWEEN 1 AND 30),
  result      jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, key)
);
CREATE INDEX order_batches_old ON order_batches (created_at);
ALTER TABLE order_batches ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_batches FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_batches TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON order_batches TO taskiem_app;
GRANT UPDATE (result) ON order_batches TO taskiem_app;

-- +goose Down
DROP TABLE order_batches;
