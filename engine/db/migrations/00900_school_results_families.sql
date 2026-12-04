-- Results, step R7 (docs/spec/school-results.md 10): families.
--
-- school_result_notices is what each student's family was told of a
-- published term, once: the result (sent), or "see the bursar" while the
-- school holds results back and the student is not cleared (held), and
-- when a held result later went by itself (released) and why. It keeps
-- the channels the message went on, and whether nobody could be reached.
--
-- Each report card also gets a copy for its family's page: the PDF,
-- drawn when the card is made, encrypted under a key of its own
-- (family_pdf), the key sealed in the vault under the student (family_key).
-- The family page's view carries the key only for a result the family may
-- see, so the public role hands over bytes that only a link to a cleared
-- (or not held) child's page can open.

-- +goose Up
CREATE TABLE school_result_notices (
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  term_id          uuid NOT NULL REFERENCES school_terms(id),
  student_id       uuid NOT NULL REFERENCES school_students(id),
  class_id         uuid NOT NULL REFERENCES school_classes(id),
  family_id        uuid REFERENCES school_families(id),
  state            text NOT NULL CHECK (state IN ('sent', 'held', 'released')),
  channels         jsonb NOT NULL DEFAULT '{}',
  nobody           boolean NOT NULL DEFAULT false,
  told_at          timestamptz NOT NULL DEFAULT now(),
  told_by          text NOT NULL,
  released_at      timestamptz,
  released_reason  text NOT NULL DEFAULT '' CHECK (length(released_reason) <= 40),
  corrected_at     timestamptz,
  PRIMARY KEY (term_id, student_id)
);
CREATE INDEX school_result_notices_class ON school_result_notices (tenant_id, term_id, class_id);
CREATE INDEX school_result_notices_held ON school_result_notices (tenant_id, student_id) WHERE state = 'held';
ALTER TABLE school_result_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_result_notices FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_result_notices TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON school_result_notices TO taskiem_app;

ALTER TABLE school_report_cards ADD COLUMN family_pdf bytea, ADD COLUMN family_key jsonb;

-- A card's family copy, for the family page (GET /s/{token}/card/{id}):
-- only a current card of a child in the link's family, while the link
-- works. The bytes open only with the key in the link's sealed view.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_school_family_card(p_token_hash bytea, p_card uuid)
RETURNS TABLE (card_id uuid, student_id uuid, family_pdf bytea)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH l AS (
    SELECT f.tenant_id, f.family_id FROM taskiem_public_school_family(p_token_hash) f WHERE f.expires_at > now()
  )
  SELECT c.id, c.student_id, c.family_pdf
    FROM l JOIN school_students s ON s.family_id = l.family_id AND s.tenant_id = l.tenant_id
           JOIN school_report_cards c ON c.student_id = s.id AND c.tenant_id = l.tenant_id
   WHERE c.id = p_card AND c.replaced_at IS NULL AND c.family_pdf IS NOT NULL
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_school_family_card(bytea, uuid) OWNER TO taskiem_dispatch;
GRANT SELECT (student_id, family_pdf) ON school_report_cards TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_school_family_card(bytea, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_school_family_card(bytea, uuid) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_school_family_card(bytea, uuid);
REVOKE SELECT (student_id, family_pdf) ON school_report_cards FROM taskiem_dispatch;
ALTER TABLE school_report_cards DROP COLUMN family_pdf, DROP COLUMN family_key;
DROP TABLE school_result_notices;
