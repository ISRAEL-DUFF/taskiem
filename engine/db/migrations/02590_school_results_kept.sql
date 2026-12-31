-- Results, two faults put right (docs/spec/school-results.md 4, 8.1):
--
-- subjects is what a class took when its results were approved: they stay
-- its results' subjects however the class's list changes after. Null for a
-- class not approved.
--
-- A term keeps the set-up of its first scores; while no class of the term
-- is approved, those who set results up may take the school's set-up as it
-- is now for it.

-- +goose Up
ALTER TABLE school_class_results ADD COLUMN subjects uuid[];
ALTER TABLE school_class_results NO FORCE ROW LEVEL SECURITY;
ALTER TABLE school_class_subjects NO FORCE ROW LEVEL SECURITY;
ALTER TABLE school_terms NO FORCE ROW LEVEL SECURITY;
UPDATE school_class_results r SET subjects = ARRAY(
  SELECT cs.subject_id FROM school_class_subjects cs JOIN school_terms t ON t.session_id = cs.session_id
   WHERE t.id = r.term_id AND cs.class_id = r.class_id ORDER BY cs.position)
 WHERE r.state IN ('approved', 'published');
ALTER TABLE school_terms FORCE ROW LEVEL SECURITY;
ALTER TABLE school_class_subjects FORCE ROW LEVEL SECURITY;
ALTER TABLE school_class_results FORCE ROW LEVEL SECURITY;
GRANT UPDATE (setup) ON school_term_results_setup TO taskiem_app;

-- +goose Down
REVOKE UPDATE (setup) ON school_term_results_setup FROM taskiem_app;
ALTER TABLE school_class_results DROP COLUMN subjects;
