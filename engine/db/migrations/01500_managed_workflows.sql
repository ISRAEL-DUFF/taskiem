-- The workflows Taskiem makes and keeps for a business (Pay one person,
-- Withdraw to my bank, Send my money to my bank, Pay bills from linked
-- suppliers, Buy bills, Pay riders) are not the business's to change
-- (security audit, finding PAY-2): a version with another account written
-- into the pay step sent every properly confirmed payment there.
--
-- workflows.managed marks such a workflow with what it is. Each version
-- Taskiem writes for it is kept in managed_workflow_versions with its
-- digest: the server refuses a version it did not write, deploys only the
-- newest one it wrote, and before a managed start compares the deployed
-- version with this record. The worker pays without an approval of its
-- own only from a version recorded here (finding PAY-1).
-- +goose Up
ALTER TABLE workflows ADD COLUMN managed text CHECK (length(managed) BETWEEN 1 AND 100);

CREATE TABLE managed_workflow_versions (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  workflow_id  uuid NOT NULL,
  version      int  NOT NULL,
  digest       bytea NOT NULL CHECK (length(digest) = 32),
  written_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (workflow_id, version),
  FOREIGN KEY (workflow_id, version) REFERENCES workflow_versions (workflow_id, version)
);
CREATE INDEX managed_workflow_versions_tenant ON managed_workflow_versions (tenant_id);
ALTER TABLE managed_workflow_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE managed_workflow_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON managed_workflow_versions TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
-- Written once, never changed: no UPDATE, no DELETE.
GRANT SELECT, INSERT ON managed_workflow_versions TO taskiem_app;

-- A workflow once managed stays managed, under the same name.
-- +goose StatementBegin
CREATE FUNCTION taskiem_workflows_managed_kept() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.managed IS NOT NULL AND NEW.managed IS DISTINCT FROM OLD.managed THEN
    RAISE EXCEPTION 'workflow % is kept by Taskiem (%): the mark is not taken off', OLD.id, OLD.managed
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER workflows_managed_kept BEFORE UPDATE ON workflows
  FOR EACH ROW EXECUTE FUNCTION taskiem_workflows_managed_kept();

-- +goose Down
DROP TRIGGER workflows_managed_kept ON workflows;
DROP FUNCTION taskiem_workflows_managed_kept();
DROP TABLE managed_workflow_versions;
ALTER TABLE workflows DROP COLUMN managed;
