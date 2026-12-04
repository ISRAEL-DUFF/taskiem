-- +goose Up
-- A correction remembers what it was asked against (a fingerprint of the
-- scores and records it covers), so one approved after another changed the
-- same scores is refused rather than undoing it; a declined correction says
-- why.
ALTER TABLE school_results_corrections ADD COLUMN based_on text NOT NULL DEFAULT '';
ALTER TABLE school_results_corrections ADD CONSTRAINT school_results_corrections_declined_why
  CHECK (state <> 'declined' OR length(btrim(decision_reason)) > 0) NOT VALID;

-- +goose Down
ALTER TABLE school_results_corrections DROP CONSTRAINT school_results_corrections_declined_why;
ALTER TABLE school_results_corrections DROP COLUMN based_on;
