-- Results, step R5 (docs/spec/school-results.md 7, 8): checking,
-- approving, publishing, and corrections with a second person.
--
-- The rules this schema keeps (engine/schools/approval.go applies them):
--   - one state per class and term: no row is collecting or ready (worked
--     out from the subjects in); a row is approved, published, or sent back
--     (collecting again, with why);
--   - an approved or published class takes no sheet, score or comment;
--     after publishing a score changes only by a correction a second
--     person who approves results agrees to;
--   - a correction waiting keeps what it would change (a score's new
--     values, or a sheet's file, kept only until it is decided);
--   - a score changed in Taskiem (before approving, or by a correction) is
--     an upload of its own kind, so the class's history shows it.
-- +goose Up
ALTER TABLE school_results_setup ADD COLUMN comment_templates jsonb NOT NULL DEFAULT '[]';  -- [{"from": 70, "to": 100, "text": "An excellent result."}, …]

ALTER TABLE school_student_terms ADD COLUMN head_comment text NOT NULL DEFAULT '' CHECK (length(head_comment) <= 500);
GRANT UPDATE (head_comment) ON school_student_terms TO taskiem_app;

ALTER TABLE school_score_uploads ADD COLUMN kind text NOT NULL DEFAULT 'sheet' CHECK (kind IN ('sheet', 'edit', 'correction'));
ALTER TABLE school_score_uploads ADD COLUMN note text NOT NULL DEFAULT '' CHECK (length(note) <= 500);
ALTER TABLE school_score_uploads ADD COLUMN student_id uuid REFERENCES school_students(id);  -- an edit's or a score correction's student

CREATE TABLE school_class_results (
  tenant_id           uuid NOT NULL REFERENCES tenants(id),
  term_id             uuid NOT NULL REFERENCES school_terms(id),
  class_id            uuid NOT NULL REFERENCES school_classes(id),
  state               text NOT NULL CHECK (state IN ('sent_back', 'approved', 'published')),
  approved_by_user    uuid REFERENCES users(id),
  approved_by         text NOT NULL DEFAULT '',
  approved_at         timestamptz,
  published_by        text NOT NULL DEFAULT '',
  published_at        timestamptz,
  sent_back_by        text NOT NULL DEFAULT '',
  sent_back_at        timestamptz,
  sent_back_reason    text NOT NULL DEFAULT '' CHECK (length(sent_back_reason) <= 500),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (term_id, class_id)
);
ALTER TABLE school_class_results ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_class_results FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_class_results TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON school_class_results TO taskiem_app;

CREATE TABLE school_results_corrections (
  id               uuid PRIMARY KEY,
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  term_id          uuid NOT NULL REFERENCES school_terms(id),
  class_id         uuid NOT NULL REFERENCES school_classes(id),
  kind             text NOT NULL CHECK (kind IN ('score', 'sheet')),
  student_id       uuid REFERENCES school_students(id),   -- a score's
  subject_id       uuid REFERENCES school_subjects(id),   -- a score's, or a subject sheet's
  scores           jsonb,                                  -- a score's new values, by assessment (null: blank)
  file_name        text NOT NULL DEFAULT '' CHECK (length(file_name) <= 200),
  file             bytea,                                  -- a sheet's, until it is decided
  summary          jsonb NOT NULL DEFAULT '{}',            -- what it changes, for showing (students by id: their names are sealed)
  reason           text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
  state            text NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'approved', 'declined')),
  asked_by_user    uuid REFERENCES users(id),
  asked_by         text NOT NULL,
  asked_at         timestamptz NOT NULL DEFAULT now(),
  decided_by_user  uuid REFERENCES users(id),
  decided_by       text NOT NULL DEFAULT '',
  decided_at       timestamptz,
  decision_reason  text NOT NULL DEFAULT '' CHECK (length(decision_reason) <= 500)
);
CREATE INDEX school_results_corrections_class ON school_results_corrections (tenant_id, term_id, class_id, asked_at DESC);
ALTER TABLE school_results_corrections ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_results_corrections FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_results_corrections TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_results_corrections TO taskiem_app;
GRANT UPDATE (state, decided_by_user, decided_by, decided_at, decision_reason, file) ON school_results_corrections TO taskiem_app;

-- +goose Down
DROP TABLE school_results_corrections;
DROP TABLE school_class_results;
ALTER TABLE school_score_uploads DROP COLUMN student_id;
ALTER TABLE school_score_uploads DROP COLUMN note;
ALTER TABLE school_score_uploads DROP COLUMN kind;
ALTER TABLE school_student_terms DROP COLUMN head_comment;
ALTER TABLE school_results_setup DROP COLUMN comment_templates;
