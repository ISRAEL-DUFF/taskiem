-- +goose Up
-- E-commerce E6 (docs/spec/ecommerce.md §14, 9): orders from other tools.
-- A business that sells on WooCommerce or keeps its orders in a sheet
-- sends them to its desk: by a signed webhook, or a file brought in. An
-- order keeps where it came from and the other tool's own id for it, so
-- one sent twice is one order.

ALTER TABLE storefront_orders
  ADD COLUMN outside_source text CHECK (outside_source IS NULL OR outside_source ~ '^[a-z0-9][a-z0-9_-]{0,39}$'),
  ADD COLUMN outside_ref text CHECK (outside_ref IS NULL OR length(outside_ref) BETWEEN 1 AND 120),
  ADD CHECK ((outside_source IS NULL) = (outside_ref IS NULL));
CREATE UNIQUE INDEX storefront_orders_outside ON storefront_orders (tenant_id, outside_source, outside_ref) WHERE outside_ref IS NOT NULL;

-- desk_inbound is a webhook a business gave another tool: what it sends
-- (WooCommerce's order, or Taskiem's plain shape), the form its orders
-- join, and its signing secret, sealed. The address carries the row's id,
-- which says nothing; the signature is what is trusted.
CREATE TABLE desk_inbound (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
  kind       text NOT NULL CHECK (kind IN ('woocommerce', 'plain')),
  -- The order form its orders join; NULL is the home page's.
  action_id  uuid,
  secret     jsonb NOT NULL,
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_at    timestamptz,
  orders     integer NOT NULL DEFAULT 0
);
CREATE INDEX desk_inbound_tenant ON desk_inbound (tenant_id);
ALTER TABLE desk_inbound ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_inbound FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_inbound TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (last_at, orders), DELETE ON desk_inbound TO taskiem_app;

-- The business a webhook's address belongs to, for a delivery that comes
-- with no session: its id only, and only while the business is active.
GRANT SELECT (id, tenant_id) ON desk_inbound TO taskiem_dispatch;
CREATE POLICY dispatch ON desk_inbound FOR SELECT TO taskiem_dispatch USING (true);
-- +goose StatementBegin
CREATE FUNCTION taskiem_desk_inbound_tenant(p_id uuid) RETURNS uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.tenant_id FROM desk_inbound i JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active' WHERE i.id = p_id
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_desk_inbound_tenant(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_desk_inbound_tenant(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_desk_inbound_tenant(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_desk_inbound_tenant(uuid);
DROP TABLE desk_inbound;
DROP INDEX storefront_orders_outside;
ALTER TABLE storefront_orders DROP COLUMN outside_ref, DROP COLUMN outside_source;
