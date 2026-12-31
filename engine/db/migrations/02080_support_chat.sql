-- A question for Taskiem's staff may come from the Taskiem chat too
-- ("talk to a person", docs/operator-console.md#support-cases).
-- +goose Up
ALTER TABLE support_cases DROP CONSTRAINT support_cases_source_check;
ALTER TABLE support_cases ADD CONSTRAINT support_cases_source_check CHECK (source IN ('staff', 'web', 'app', 'chat', 'whatsapp', 'telegram'));

-- +goose Down
UPDATE support_cases SET source = 'web' WHERE source = 'chat';
ALTER TABLE support_cases DROP CONSTRAINT support_cases_source_check;
ALTER TABLE support_cases ADD CONSTRAINT support_cases_source_check CHECK (source IN ('staff', 'web', 'app', 'whatsapp', 'telegram'));
