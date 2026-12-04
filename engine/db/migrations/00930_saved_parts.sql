-- Smartos (docs/spec/saved-smart-objects.md): a saved thing of kind smart
-- holds no details, only its parts, other saved things of the same owner
-- (an account, a phone, a place). Each request takes the part it needs.
--
-- saved_parts: one row a part of a Smarto: its label ("GTB", "home",
-- "MTN"), whether it is the main one of its kind, its place in the list.
-- The owner columns repeat the Smarto's, so the same policies reach it as
-- saved_objects. A part belongs to the same owner as its Smarto, is never
-- a Smarto itself, and may be a part of several Smartos; at most one main
-- part of a kind in a Smarto.
-- +goose Up
ALTER TABLE saved_objects DROP CONSTRAINT saved_objects_kind_check,
  ADD CONSTRAINT saved_objects_kind_check CHECK (kind IN ('bank_account', 'person', 'place', 'text', 'provider_account', 'file', 'custom', 'smart'));

CREATE TABLE saved_parts (
  smart_id   uuid NOT NULL REFERENCES saved_objects(id) ON DELETE CASCADE,
  part_id    uuid NOT NULL REFERENCES saved_objects(id) ON DELETE CASCADE,
  person_id  uuid REFERENCES users(id) ON DELETE CASCADE,
  tenant_id  uuid REFERENCES tenants(id) ON DELETE CASCADE,
  -- The part's kind, kept to hold one main part a kind.
  part_kind  text NOT NULL,
  label      text NOT NULL CHECK (length(label) BETWEEN 1 AND 20),
  main       boolean NOT NULL DEFAULT false,
  position   integer NOT NULL DEFAULT 0,
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (smart_id, part_id),
  CHECK (smart_id <> part_id),
  CHECK ((person_id IS NULL) <> (tenant_id IS NULL))
);
CREATE UNIQUE INDEX saved_parts_main ON saved_parts (smart_id, part_kind) WHERE main;
CREATE INDEX saved_parts_part ON saved_parts (part_id);

-- A part is the Smarto's owner's, never a Smarto; the owner columns are
-- the Smarto's.
-- +goose StatementBegin
CREATE FUNCTION saved_parts_check() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  sm saved_objects%ROWTYPE;
  pt saved_objects%ROWTYPE;
BEGIN
  SELECT * INTO sm FROM saved_objects WHERE id = NEW.smart_id;
  SELECT * INTO pt FROM saved_objects WHERE id = NEW.part_id;
  IF sm.kind <> 'smart' THEN
    RAISE EXCEPTION 'saved_parts: % is not a Smarto', NEW.smart_id USING ERRCODE = 'check_violation';
  END IF;
  IF pt.kind = 'smart' THEN
    RAISE EXCEPTION 'saved_parts: a Smarto is never a part' USING ERRCODE = 'check_violation';
  END IF;
  IF sm.person_id IS DISTINCT FROM pt.person_id OR sm.tenant_id IS DISTINCT FROM pt.tenant_id THEN
    RAISE EXCEPTION 'saved_parts: a part belongs to its Smarto''s owner' USING ERRCODE = 'check_violation';
  END IF;
  NEW.person_id := sm.person_id;
  NEW.tenant_id := sm.tenant_id;
  NEW.part_kind := pt.kind;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER saved_parts_check BEFORE INSERT OR UPDATE ON saved_parts FOR EACH ROW EXECUTE FUNCTION saved_parts_check();

ALTER TABLE saved_parts ENABLE ROW LEVEL SECURITY;
ALTER TABLE saved_parts FORCE ROW LEVEL SECURITY;
CREATE POLICY person_own ON saved_parts TO taskiem_app
  USING (person_id IS NOT NULL AND person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL)
  WITH CHECK (person_id IS NOT NULL AND person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL);
CREATE POLICY tenant_isolation ON saved_parts TO taskiem_app
  USING (tenant_id IS NOT NULL AND tenant_id = ANY (taskiem_tenant_scope()))
  WITH CHECK (tenant_id IS NOT NULL AND tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON saved_parts TO taskiem_app;

-- +goose Down
DROP TABLE saved_parts;
DROP FUNCTION saved_parts_check();
DELETE FROM saved_objects WHERE kind = 'smart';
ALTER TABLE saved_objects DROP CONSTRAINT saved_objects_kind_check,
  ADD CONSTRAINT saved_objects_kind_check CHECK (kind IN ('bank_account', 'person', 'place', 'text', 'provider_account', 'file', 'custom'));
