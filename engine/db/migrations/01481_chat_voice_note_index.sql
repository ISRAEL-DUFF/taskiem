-- +goose NO TRANSACTION
-- The Taskiem chat's kept voice notes (01480): the recordings' sweep finds
-- those past their keeping time. chat_history is large, so the index is
-- built CONCURRENTLY (CONTRIBUTING.md, Migrations), and holds only the
-- rows whose recording is still kept.

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS chat_history_voice_until ON chat_history (voice_until) WHERE voice_path IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS chat_history_voice_until;
