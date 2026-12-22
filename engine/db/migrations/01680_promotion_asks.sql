-- With four-eyes publishing, a promotion needs a second person: not an
-- author of the version. A version that came from Git under an email
-- that is no member's has makers Taskiem cannot tell
-- (workflow_versions.maker_unknown), so no one person can be shown not
-- to be its author. Two different people then promote it, as two
-- different people approve its runs. The first person's promotion is
-- kept here; the second person's deploys.
-- +goose Up
CREATE TABLE promotion_asks (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  workflow_id  uuid NOT NULL,
  version      int  NOT NULL,
  environment  text NOT NULL,
  asked_by     uuid NOT NULL,
  asked_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (workflow_id, version, environment, asked_by),
  FOREIGN KEY (workflow_id, version) REFERENCES workflow_versions (workflow_id, version)
);
ALTER TABLE promotion_asks ENABLE ROW LEVEL SECURITY;
ALTER TABLE promotion_asks FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON promotion_asks TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON promotion_asks TO taskiem_app;

-- +goose Down
DROP TABLE promotion_asks;
