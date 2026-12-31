-- Results, three faults put right (docs/spec/school-results.md 9, 10):
--
-- code_keyed is whether a report card's code_hash was made with the key
-- the public check looks codes up with. Cards made by the app before it
-- was given that key are not, so the check called them forged; the
-- schools' hourly check makes their hashes again from the code sealed on
-- the card.
--
-- head_from_template is whether a head's comment was filled in from the
-- school's templates on approving, rather than typed: approving again,
-- after the class was sent back, works it out again.
--
-- correction_untold is whether a correction to a result already sent
-- reached nobody, so the hourly check tells it again.
--
-- taskiem_public_school_family_results is what a family's published
-- results are now, for the page a link sent earlier opens: the current
-- card's id, and whether the result is held. The page then does not show
-- figures corrected since, or say a released result is held.

-- +goose Up
ALTER TABLE school_report_cards ADD COLUMN code_keyed boolean NOT NULL DEFAULT false;
CREATE INDEX school_report_cards_unkeyed ON school_report_cards (tenant_id) WHERE NOT code_keyed;
GRANT UPDATE (code_hash, code_keyed) ON school_report_cards TO taskiem_app;

ALTER TABLE school_student_terms ADD COLUMN head_from_template boolean NOT NULL DEFAULT false;
GRANT UPDATE (head_from_template) ON school_student_terms TO taskiem_app;
-- Those filled in before this was kept: the ones that read as a template.
ALTER TABLE school_student_terms NO FORCE ROW LEVEL SECURITY;
ALTER TABLE school_results_setup NO FORCE ROW LEVEL SECURITY;
UPDATE school_student_terms st SET head_from_template = true FROM school_results_setup su
 WHERE su.tenant_id = st.tenant_id AND st.head_comment <> ''
   AND EXISTS (SELECT 1 FROM jsonb_array_elements(su.comment_templates) x WHERE x->>'text' = st.head_comment);
ALTER TABLE school_results_setup FORCE ROW LEVEL SECURITY;
ALTER TABLE school_student_terms FORCE ROW LEVEL SECURITY;

ALTER TABLE school_result_notices ADD COLUMN correction_untold boolean NOT NULL DEFAULT false;

CREATE POLICY dispatch ON school_result_notices FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, term_id, student_id, state) ON school_result_notices TO taskiem_dispatch;
GRANT SELECT (term_id) ON school_report_cards TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_school_family_results(p_token_hash bytea)
RETURNS TABLE (student_id uuid, term_id uuid, state text, card_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH l AS (
    SELECT f.tenant_id, f.family_id FROM taskiem_public_school_family(p_token_hash) f WHERE f.expires_at > now()
  )
  SELECT c.student_id, c.term_id, COALESCE(n.state, ''), CASE WHEN n.state = 'held' THEN NULL ELSE c.id END
    FROM l JOIN school_students s ON s.family_id = l.family_id AND s.tenant_id = l.tenant_id
           JOIN school_report_cards c ON c.student_id = s.id AND c.tenant_id = l.tenant_id AND c.replaced_at IS NULL
           LEFT JOIN school_result_notices n ON n.tenant_id = c.tenant_id AND n.term_id = c.term_id AND n.student_id = c.student_id
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_school_family_results(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_school_family_results(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_school_family_results(bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_school_family_results(bytea);
REVOKE SELECT (term_id) ON school_report_cards FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, term_id, student_id, state) ON school_result_notices FROM taskiem_dispatch;
DROP POLICY dispatch ON school_result_notices;
ALTER TABLE school_result_notices DROP COLUMN correction_untold;
ALTER TABLE school_student_terms DROP COLUMN head_from_template;
REVOKE UPDATE (code_hash, code_keyed) ON school_report_cards FROM taskiem_app;
DROP INDEX school_report_cards_unkeyed;
ALTER TABLE school_report_cards DROP COLUMN code_keyed;
