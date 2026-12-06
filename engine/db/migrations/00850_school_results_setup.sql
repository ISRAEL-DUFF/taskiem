-- Results, step R1 (docs/spec/school-results.md 4, 12): the school's
-- results set-up (assessments and their maximums, the grading scale, the
-- pass mark, ratings, how positions and a missed exam count, whether
-- results wait for fees), its subjects, each class's subjects in a session
-- with their subject teacher, and each class's class teacher.
--
-- The rules this schema keeps (the rest, such as assessments adding up to
-- 100 and a scale with no gaps, are engine/schools/results.go's):
--   - one set-up per school;
--   - a subject's name is unique in a school (whatever its case);
--   - a class takes a subject once in a session;
--   - a class has one class teacher in a session.
-- +goose Up
CREATE TABLE school_results_setup (
  tenant_id       uuid PRIMARY KEY REFERENCES tenants(id),
  assessments     jsonb NOT NULL,           -- [{"name": "CA1", "max": 10}, …], in order
  scale           jsonb NOT NULL,           -- [{"from": 70, "to": 100, "grade": "A", "word": "Excellent"}, …]
  pass_mark       int NOT NULL CHECK (pass_mark BETWEEN 0 AND 100),
  ratings         jsonb NOT NULL DEFAULT '[]',  -- ["Punctuality", "Neatness", …]
  show_positions  boolean NOT NULL DEFAULT true,
  ties            text NOT NULL DEFAULT 'skip' CHECK (ties IN ('skip', 'dense')),
  missed_exam     text NOT NULL DEFAULT 'absent' CHECK (missed_exam IN ('absent', 'zero')),
  withhold        boolean NOT NULL DEFAULT true,
  updated_by      text NOT NULL,
  updated_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE school_results_setup ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_results_setup FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_results_setup TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON school_results_setup TO taskiem_app;

CREATE TABLE school_subjects (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  name        text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 60),
  short_name  text NOT NULL DEFAULT '' CHECK (length(short_name) <= 20),
  created_by  text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz                -- removed before any class took it
);
CREATE UNIQUE INDEX school_subjects_name ON school_subjects (tenant_id, lower(name)) WHERE deleted_at IS NULL;
ALTER TABLE school_subjects ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_subjects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_subjects TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON school_subjects TO taskiem_app;
GRANT UPDATE (name, short_name, deleted_at) ON school_subjects TO taskiem_app;

CREATE TABLE school_class_subjects (
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  class_id         uuid NOT NULL REFERENCES school_classes(id),
  session_id       uuid NOT NULL REFERENCES school_sessions(id),
  subject_id       uuid NOT NULL REFERENCES school_subjects(id),
  teacher_user_id  uuid REFERENCES users(id),   -- the subject teacher, who may upload its sheet
  position         int NOT NULL DEFAULT 0,
  created_by       text NOT NULL,
  created_at       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (class_id, session_id, subject_id)
);
CREATE INDEX school_class_subjects_teacher ON school_class_subjects (tenant_id, teacher_user_id) WHERE teacher_user_id IS NOT NULL;
CREATE INDEX school_class_subjects_subject ON school_class_subjects (subject_id);
ALTER TABLE school_class_subjects ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_class_subjects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_class_subjects TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON school_class_subjects TO taskiem_app;
GRANT UPDATE (teacher_user_id, position) ON school_class_subjects TO taskiem_app;

CREATE TABLE school_class_teachers (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  class_id    uuid NOT NULL REFERENCES school_classes(id),
  session_id  uuid NOT NULL REFERENCES school_sessions(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  created_by  text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (class_id, session_id)
);
CREATE INDEX school_class_teachers_user ON school_class_teachers (tenant_id, user_id);
ALTER TABLE school_class_teachers ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_class_teachers FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_class_teachers TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON school_class_teachers TO taskiem_app;
GRANT UPDATE (user_id) ON school_class_teachers TO taskiem_app;

-- +goose Down
DROP TABLE school_class_teachers;
DROP TABLE school_class_subjects;
DROP TABLE school_subjects;
DROP TABLE school_results_setup;
