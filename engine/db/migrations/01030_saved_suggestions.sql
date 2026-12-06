-- Smartos, phase 4 (docs/spec/saved-smart-objects.md, "As built: phase
-- 4"): suggestions are offers, and "Not now" is remembered.
--
-- saved_dismissals: what an owner let go. what = 'group': two saved
-- things offered to be grouped (a < b; a suggestion of several is let go
-- by each of its pairs, and offered again only with a new one). what =
-- 'add_account': adding an account paid to a saved thing or Smarto (a),
-- the account named by its bank's code and last four digits. The owner
-- columns are a's (a trigger sets them), so the same policies reach it as
-- saved_objects.
-- +goose Up
CREATE TABLE saved_dismissals (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  person_id  uuid REFERENCES users(id) ON DELETE CASCADE,
  tenant_id  uuid REFERENCES tenants(id) ON DELETE CASCADE,
  what       text NOT NULL CHECK (what IN ('group', 'add_account')),
  a          uuid NOT NULL REFERENCES saved_objects(id) ON DELETE CASCADE,
  b          uuid REFERENCES saved_objects(id) ON DELETE CASCADE,
  account    text NOT NULL DEFAULT '' CHECK (length(account) <= 40),
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((person_id IS NULL) <> (tenant_id IS NULL)),
  CHECK (what = 'group' AND b IS NOT NULL AND a < b AND account = '' OR what = 'add_account' AND b IS NULL AND account <> '')
);
CREATE UNIQUE INDEX saved_dismissals_one ON saved_dismissals (a, what, COALESCE(b, a), account);
CREATE INDEX saved_dismissals_b ON saved_dismissals (b) WHERE b IS NOT NULL;
CREATE INDEX saved_dismissals_person ON saved_dismissals (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX saved_dismissals_tenant ON saved_dismissals (tenant_id) WHERE tenant_id IS NOT NULL;

-- Both things are one owner's; the owner columns are theirs.
-- +goose StatementBegin
CREATE FUNCTION saved_dismissals_check() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  x saved_objects%ROWTYPE;
  y saved_objects%ROWTYPE;
BEGIN
  SELECT * INTO x FROM saved_objects WHERE id = NEW.a;
  IF NEW.b IS NOT NULL THEN
    SELECT * INTO y FROM saved_objects WHERE id = NEW.b;
    IF x.person_id IS DISTINCT FROM y.person_id OR x.tenant_id IS DISTINCT FROM y.tenant_id THEN
      RAISE EXCEPTION 'saved_dismissals: both are one owner''s' USING ERRCODE = 'check_violation';
    END IF;
  END IF;
  NEW.person_id := x.person_id;
  NEW.tenant_id := x.tenant_id;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER saved_dismissals_check BEFORE INSERT OR UPDATE ON saved_dismissals FOR EACH ROW EXECUTE FUNCTION saved_dismissals_check();

ALTER TABLE saved_dismissals ENABLE ROW LEVEL SECURITY;
ALTER TABLE saved_dismissals FORCE ROW LEVEL SECURITY;
CREATE POLICY person_own ON saved_dismissals TO taskiem_app
  USING (person_id IS NOT NULL AND person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL)
  WITH CHECK (person_id IS NOT NULL AND person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL);
CREATE POLICY tenant_isolation ON saved_dismissals TO taskiem_app
  USING (tenant_id IS NOT NULL AND tenant_id = ANY (taskiem_tenant_scope()))
  WITH CHECK (tenant_id IS NOT NULL AND tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON saved_dismissals TO taskiem_app;

-- +goose Down
DROP TABLE saved_dismissals;
DROP FUNCTION saved_dismissals_check();
