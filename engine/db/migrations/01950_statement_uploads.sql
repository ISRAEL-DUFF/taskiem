-- +goose Up
-- A bank statement uploaded with the wrong file, or read the wrong way
-- round, is taken out again: each line keeps the upload it came with, so
-- the upload is undone as one (moneylog.UndoUploadTx). Lines uploaded
-- before have none, and are taken out one by one.
ALTER TABLE money_entries ADD COLUMN upload_id uuid;
CREATE INDEX money_entries_upload ON money_entries (tenant_id, upload_id) WHERE upload_id IS NOT NULL;
ALTER TABLE money_statement_waiting ADD COLUMN upload_id uuid;
ALTER TABLE money_statement_waiting DROP CONSTRAINT money_statement_waiting_decision_check;
ALTER TABLE money_statement_waiting ADD CONSTRAINT money_statement_waiting_decision_check CHECK (decision IN ('same', 'different', 'removed'));

-- +goose Down
UPDATE money_statement_waiting SET decision = 'different' WHERE decision = 'removed';
ALTER TABLE money_statement_waiting DROP CONSTRAINT money_statement_waiting_decision_check;
ALTER TABLE money_statement_waiting ADD CONSTRAINT money_statement_waiting_decision_check CHECK (decision IN ('same', 'different'));
ALTER TABLE money_statement_waiting DROP COLUMN upload_id;
DROP INDEX money_entries_upload;
ALTER TABLE money_entries DROP COLUMN upload_id;
