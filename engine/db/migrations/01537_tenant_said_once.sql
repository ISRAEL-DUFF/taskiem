-- Things Taskiem says to a business once only (VC4,
-- docs/spec/build-plan-voice-more.md): the offer to keep stock after a
-- sale said while none is kept, and any like it. One row per thing.

-- +goose Up
CREATE TABLE tenant_said_once (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  what       text NOT NULL CHECK (what ~ '^[a-z_]{1,40}$'),
  said_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, what)
);
ALTER TABLE tenant_said_once ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_said_once FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_said_once TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON tenant_said_once TO taskiem_app;

-- +goose Down
DROP TABLE tenant_said_once;
