-- With four-eyes publishing, a second person is second to everything a
-- deployment brings an environment: every version since the one it has.
-- An environment that goes back to a lower version has either run that
-- version before, and takes nothing new, or has not. deployments keeps
-- only what runs now, so every version an environment has run is kept
-- here, from this migration on (what each runs today is copied in).
-- +goose Up
CREATE TABLE deployment_versions (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  workflow_id  uuid NOT NULL,
  environment  text NOT NULL,
  version      int  NOT NULL,
  first_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (workflow_id, environment, version),
  FOREIGN KEY (workflow_id, version) REFERENCES workflow_versions (workflow_id, version)
);
ALTER TABLE deployment_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE deployment_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON deployment_versions TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON deployment_versions TO taskiem_app;
INSERT INTO deployment_versions (tenant_id, workflow_id, environment, version, first_at)
  SELECT tenant_id, workflow_id, environment, version, deployed_at FROM deployments;

-- +goose Down
DROP TABLE deployment_versions;
