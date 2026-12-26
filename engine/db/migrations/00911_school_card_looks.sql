-- Results R6, from its review: a report card keeps the school's look as
-- it was when the card was made (its name, colour and address, its logo
-- and the head teacher's signature), so a card printed again later is the
-- card that was published. The pictures are kept once a school, by their
-- hash, however many cards show them.

-- +goose Up
CREATE TABLE school_card_images (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  hash       bytea NOT NULL,
  data       bytea NOT NULL CHECK (length(data) <= 1048576),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, hash)
);
ALTER TABLE school_card_images ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_card_images FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_card_images TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_card_images TO taskiem_app;

-- The look a card was made in; cards made before it have none and are
-- drawn in the school's look of the day.
ALTER TABLE school_report_cards ADD COLUMN look jsonb;

-- +goose Down
ALTER TABLE school_report_cards DROP COLUMN look;
DROP TABLE school_card_images;
