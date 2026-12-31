-- +goose Up
-- A payroll an approver sent back says who sent it back and why, on its
-- page and its card, until it is worked out again; and each time it was
-- sent back is counted, so those who approve are told when it is ready
-- again (api/payroll_cards_live.go).
ALTER TABLE payroll_run_changes
  ADD COLUMN note text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
  ADD COLUMN sent_back int NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE payroll_run_changes DROP COLUMN sent_back, DROP COLUMN note;
