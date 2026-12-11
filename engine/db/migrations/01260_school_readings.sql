-- Voice V4 (docs/spec/voice.md §29): a teacher reads one assessment of one
-- subject of a class aloud, in parts; the register fills from each part's
-- words, matched on the server to the class's students (their names are
-- never sent to the speech service).
--
-- The rules this schema keeps (engine/schools/readings.go applies them):
--   - one draft per reader, class, term, subject and assessment;
--   - what was heard (the parts' words, each student's score as heard, the
--     names not placed) is sealed: it says children's names;
--   - a part is kept once by its number: the same part sent again stores
--     nothing twice;
--   - a part's sound is kept for the business's voice keeping time, then
--     deleted by the sweep (taskiem_school_reading_audio_due);
--   - submitted, a reading is an upload of its own kind (voice) of that one
--     assessment, kept with the reading and its length.
-- +goose Up
CREATE TABLE school_readings (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  term_id       uuid NOT NULL REFERENCES school_terms(id),
  class_id      uuid NOT NULL REFERENCES school_classes(id),
  subject_id    uuid NOT NULL REFERENCES school_subjects(id),
  assessment    text NOT NULL CHECK (length(assessment) BETWEEN 1 AND 60),
  user_id       uuid NOT NULL REFERENCES users(id),
  state         text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'submitted', 'undone')),
  body          jsonb NOT NULL CHECK (body ? '$pii'),
  seconds       int NOT NULL DEFAULT 0 CHECK (seconds >= 0),
  upload_id     uuid REFERENCES school_score_uploads(id),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  submitted_at  timestamptz,
  undone_at     timestamptz
);
CREATE UNIQUE INDEX school_readings_draft ON school_readings (tenant_id, term_id, class_id, subject_id, assessment, user_id) WHERE state = 'draft';
ALTER TABLE school_readings ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_readings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_readings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON school_readings TO taskiem_app;

CREATE TABLE school_reading_parts (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  reading_id   uuid NOT NULL REFERENCES school_readings(id) ON DELETE CASCADE,
  seq          int NOT NULL CHECK (seq BETWEEN 1 AND 500),
  seconds      int NOT NULL CHECK (seconds BETWEEN 0 AND 120),
  said_at      timestamptz NOT NULL,
  heard_at     timestamptz NOT NULL DEFAULT now(),
  audio_path   text,
  audio_type   text,
  audio_until  timestamptz,
  PRIMARY KEY (reading_id, seq)
);
CREATE INDEX school_reading_parts_due ON school_reading_parts (audio_until) WHERE audio_path IS NOT NULL;
ALTER TABLE school_reading_parts ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_reading_parts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_reading_parts TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON school_reading_parts TO taskiem_app;
GRANT UPDATE (audio_path, audio_type, audio_until) ON school_reading_parts TO taskiem_app;

-- A reading submitted is an upload of its own kind.
ALTER TABLE school_score_uploads DROP CONSTRAINT school_score_uploads_kind_check;
ALTER TABLE school_score_uploads ADD CONSTRAINT school_score_uploads_kind_check CHECK (kind IN ('sheet', 'edit', 'correction', 'voice'));
ALTER TABLE school_score_uploads
  ADD COLUMN reading_id uuid REFERENCES school_readings(id),
  ADD COLUMN seconds int NOT NULL DEFAULT 0 CHECK (seconds >= 0);

-- The keeping sweep, across businesses: parts' sound past its time, ids
-- and storage paths only.
GRANT SELECT (tenant_id, reading_id, seq, audio_path, audio_until) ON school_reading_parts TO taskiem_dispatch;
CREATE POLICY dispatch_sweep ON school_reading_parts FOR SELECT TO taskiem_dispatch
  USING (audio_path IS NOT NULL AND audio_until <= now());

-- +goose StatementBegin
CREATE FUNCTION taskiem_school_reading_audio_due()
RETURNS TABLE (tenant_id uuid, reading_id uuid, seq int, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.tenant_id, p.reading_id, p.seq, p.audio_path FROM school_reading_parts p
  WHERE p.audio_path IS NOT NULL AND p.audio_until <= now()
  ORDER BY p.audio_until LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_school_reading_audio_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_school_reading_audio_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_school_reading_audio_due() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_school_reading_audio_due();
DROP POLICY dispatch_sweep ON school_reading_parts;
REVOKE SELECT (tenant_id, reading_id, seq, audio_path, audio_until) ON school_reading_parts FROM taskiem_dispatch;
ALTER TABLE school_score_uploads DROP COLUMN seconds, DROP COLUMN reading_id;
DROP TABLE school_reading_parts;
DROP TABLE school_readings;
DELETE FROM school_scores WHERE upload_id IN (SELECT id FROM school_score_uploads WHERE kind = 'voice');
DELETE FROM school_score_uploads WHERE kind = 'voice';
ALTER TABLE school_score_uploads DROP CONSTRAINT school_score_uploads_kind_check;
ALTER TABLE school_score_uploads ADD CONSTRAINT school_score_uploads_kind_check CHECK (kind IN ('sheet', 'edit', 'correction'));
