-- A write of a connector Taskiem did not ship (a business's own, one from
-- the catalogue) is taken to send money out: what it does is its author's
-- to say, whatever category its manifest names. An owner who knows the
-- connector moves no money says so here, with a passkey. Its writes then
-- need no approval on each run (docs/governance.md, Workflows that pay).
--
-- The mark is given for the connector as it was: digest names its hosts
-- and its actions that write (engine/moneyout.Digest). A version with
-- another host or another write has another digest, and the mark no
-- longer holds until an owner gives it again.
-- +goose Up
CREATE TABLE connector_no_money (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  connector   text NOT NULL CHECK (length(connector) BETWEEN 1 AND 200),
  digest      text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
  marked_by   uuid NOT NULL,
  marked_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, connector)
);
ALTER TABLE connector_no_money ENABLE ROW LEVEL SECURITY;
ALTER TABLE connector_no_money FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON connector_no_money TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON connector_no_money TO taskiem_app;

-- +goose Down
DROP TABLE connector_no_money;
