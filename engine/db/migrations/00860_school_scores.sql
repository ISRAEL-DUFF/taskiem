-- Results, step R2 (docs/spec/school-results.md 5, 12): score sheets
-- brought in for a class and term, the scores they carried, what each
-- student's term record holds from a class sheet (days, comment, ratings),
-- and the set-up a term was scored with.
--
-- The rules this schema keeps (the reading and checking of a sheet are
-- engine/schools/sheets.go's):
--   - one score per student, term, subject and assessment; a blank is
--     absent (value NULL), never zero;
--   - scores follow the student, not the class: a student who moves class
--     in the term keeps them;
--   - one record per student and term;
--   - a term keeps the set-up of its first upload.
-- +goose Up
CREATE TABLE school_score_uploads (
  id               uuid PRIMARY KEY,
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  term_id          uuid NOT NULL REFERENCES school_terms(id),
  class_id         uuid NOT NULL REFERENCES school_classes(id),
  subject_id       uuid REFERENCES school_subjects(id),   -- a subject sheet's; NULL for a class sheet
  file_name        text NOT NULL CHECK (length(file_name) <= 200),
  file_hash        text NOT NULL,
  subjects         uuid[] NOT NULL,                       -- the subjects it carried
  students         int NOT NULL,
  changes          jsonb NOT NULL DEFAULT '[]',          -- [{"subject": "Mathematics", "changed": 12, "new": false}]
  uploaded_by_user uuid REFERENCES users(id),
  created_by       text NOT NULL,
  created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX school_score_uploads_class ON school_score_uploads (tenant_id, term_id, class_id, created_at DESC);
ALTER TABLE school_score_uploads ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_score_uploads FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_score_uploads TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_score_uploads TO taskiem_app;

CREATE TABLE school_scores (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  term_id      uuid NOT NULL REFERENCES school_terms(id),
  student_id   uuid NOT NULL REFERENCES school_students(id),
  subject_id   uuid NOT NULL REFERENCES school_subjects(id),
  assessment   text NOT NULL,
  value        numeric(5,2) CHECK (value IS NULL OR value >= 0),   -- NULL: absent
  upload_id    uuid NOT NULL REFERENCES school_score_uploads(id),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (term_id, student_id, subject_id, assessment)
);
CREATE INDEX school_scores_subject ON school_scores (tenant_id, term_id, subject_id);
ALTER TABLE school_scores ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_scores FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_scores TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON school_scores TO taskiem_app;

CREATE TABLE school_student_terms (
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  term_id          uuid NOT NULL REFERENCES school_terms(id),
  student_id       uuid NOT NULL REFERENCES school_students(id),
  days_present     int CHECK (days_present IS NULL OR days_present >= 0),
  days_open        int CHECK (days_open IS NULL OR days_open >= 0),
  teacher_comment  text NOT NULL DEFAULT '' CHECK (length(teacher_comment) <= 500),
  ratings          jsonb NOT NULL DEFAULT '{}',          -- {"Punctuality": 4, …}
  updated_by       text NOT NULL,
  updated_at       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (term_id, student_id)
);
ALTER TABLE school_student_terms ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_student_terms FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_student_terms TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_student_terms TO taskiem_app;
GRANT UPDATE (days_present, days_open, teacher_comment, ratings, updated_by, updated_at) ON school_student_terms TO taskiem_app;

CREATE TABLE school_term_results_setup (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  term_id     uuid PRIMARY KEY REFERENCES school_terms(id),
  setup       jsonb NOT NULL,      -- the results set-up as it was at the term's first upload
  created_at  timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE school_term_results_setup ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_term_results_setup FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_term_results_setup TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_term_results_setup TO taskiem_app;

-- +goose Down
DROP TABLE school_term_results_setup;
DROP TABLE school_student_terms;
DROP TABLE school_scores;
DROP TABLE school_score_uploads;
