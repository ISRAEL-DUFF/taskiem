-- Results, step R6 (docs/spec/school-results.md 9): report cards.
--
-- school_results_card is what a school types for its cards: the address
-- under its name, the head teacher's name and title, and their signature
-- (a PNG or JPEG, optional). The name, logo and colour come from the
-- business's look (tenants.brand).
--
-- school_report_cards keeps each student's card for a term as it was
-- made, on publishing or after a correction: what it shows (card, with
-- the student by id: names are sealed and read when it is drawn), its
-- code sealed in the vault under the student (code), the code's hash to
-- find it by (code_hash), and what the public check shows (student, class,
-- term, average) sealed under a key made from the code itself, so only
-- someone holding the card can read it. A card made again is the current
-- one; the one before keeps its code and is marked replaced.

-- +goose Up
CREATE TABLE school_results_card (
  tenant_id       uuid PRIMARY KEY REFERENCES tenants(id),
  address         text NOT NULL DEFAULT '' CHECK (length(address) <= 200),
  head_name       text NOT NULL DEFAULT '' CHECK (length(head_name) <= 80),
  head_title      text NOT NULL DEFAULT '' CHECK (length(head_title) <= 60),
  signature       bytea CHECK (signature IS NULL OR length(signature) <= 307200),
  signature_type  text NOT NULL DEFAULT '' CHECK (signature_type IN ('', 'image/png', 'image/jpeg')),
  updated_by      text NOT NULL,
  updated_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE school_results_card ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_results_card FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_results_card TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON school_results_card TO taskiem_app;

CREATE TABLE school_report_cards (
  id           uuid PRIMARY KEY,
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  term_id      uuid NOT NULL REFERENCES school_terms(id),
  class_id     uuid NOT NULL REFERENCES school_classes(id),
  student_id   uuid NOT NULL REFERENCES school_students(id),
  code         jsonb NOT NULL,                 -- sealed under the student
  code_hash    bytea NOT NULL UNIQUE,
  card         jsonb NOT NULL,                 -- what it shows
  check_view   bytea NOT NULL,                 -- the public check's, sealed under the code
  reason       text NOT NULL CHECK (reason IN ('published', 'correction')),
  made_by      text NOT NULL,
  made_at      timestamptz NOT NULL DEFAULT now(),
  replaced_at  timestamptz,
  replaced_by  uuid REFERENCES school_report_cards(id) DEFERRABLE INITIALLY DEFERRED  -- set just before the new card is added
);
-- One current card per student and term.
CREATE UNIQUE INDEX school_report_cards_current ON school_report_cards (term_id, student_id) WHERE replaced_at IS NULL;
CREATE INDEX school_report_cards_class ON school_report_cards (tenant_id, term_id, class_id);
CREATE INDEX school_report_cards_student ON school_report_cards (tenant_id, student_id, made_at DESC);
ALTER TABLE school_report_cards ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_report_cards FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_report_cards TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_report_cards TO taskiem_app;
GRANT UPDATE (replaced_at, replaced_by) ON school_report_cards TO taskiem_app;

-- The public check (GET /rc/{code} on the form host): a card by its code's hash, with its school, whether it was
-- replaced and when, and the sealed view the code opens; nothing else.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_report_card(p_code_hash bytea)
RETURNS TABLE (tenant_id uuid, card_id uuid, made_at timestamptz, replaced_at timestamptz, check_view bytea)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.tenant_id, c.id, c.made_at, c.replaced_at, c.check_view
    FROM school_report_cards c JOIN tenants t ON t.id = c.tenant_id AND t.status = 'active'
   WHERE c.code_hash = p_code_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_report_card(bytea) OWNER TO taskiem_dispatch;
GRANT SELECT (tenant_id, id, code_hash, made_at, replaced_at, check_view) ON school_report_cards TO taskiem_dispatch;
CREATE POLICY dispatch ON school_report_cards FOR SELECT TO taskiem_dispatch USING (true);
REVOKE EXECUTE ON FUNCTION taskiem_public_report_card(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_report_card(bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_report_card(bytea);
DROP TABLE school_report_cards;
DROP TABLE school_results_card;
