-- Who raised a business's purchase limit, and from what (stock §6,
-- business links §7.2).
--
-- purchase_limit_raises: one row each time the limit above which a
-- purchase order needs a second person is raised or taken away: who did
-- it (the person, by their user id), what the limit was and what it
-- became (to_kobo empty: no limit). Only an owner raises it. A raise does
-- not cover an order its own raiser drafted before it: such an order is
-- still weighed at the limit as it was (stock.LimitForTx), so nobody
-- lifts the limit, sends their own draft and puts the limit back. Rows
-- are added and read, never changed.
-- +goose Up
CREATE TABLE purchase_limit_raises (
  id         uuid PRIMARY KEY,
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  raised_by  text NOT NULL,
  from_kobo  bigint NOT NULL CHECK (from_kobo >= 0),
  to_kobo    bigint CHECK (to_kobo IS NULL OR to_kobo > from_kobo),
  raised_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX purchase_limit_raises_by ON purchase_limit_raises (tenant_id, raised_by, raised_at);
ALTER TABLE purchase_limit_raises ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_limit_raises FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON purchase_limit_raises TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON purchase_limit_raises TO taskiem_app;

-- +goose Down
DROP TABLE purchase_limit_raises;
