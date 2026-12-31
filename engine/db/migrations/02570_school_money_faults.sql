-- +goose Up
-- A student has one invoice for a term, but one that was voided can be
-- made again: the voided one stays, marked replaced, and one row a term
-- and student is live.
ALTER TABLE school_term_invoices ADD COLUMN replaced_at timestamptz;
ALTER TABLE school_term_invoices DROP CONSTRAINT school_term_invoices_pkey;
ALTER TABLE school_term_invoices ADD PRIMARY KEY (invoice_id);
CREATE UNIQUE INDEX school_term_invoices_live ON school_term_invoices (term_id, student_id) WHERE replaced_at IS NULL;
GRANT UPDATE (replaced_at) ON school_term_invoices TO taskiem_app;

-- A promise some of whose money came is part paid: not kept, not nothing.
ALTER TABLE school_promises DROP CONSTRAINT school_promises_status_check;
ALTER TABLE school_promises ADD CONSTRAINT school_promises_status_check CHECK (status IN ('open', 'kept', 'part_paid', 'missed', 'withdrawn'));

-- +goose Down
UPDATE school_promises SET status = 'missed' WHERE status = 'part_paid';
ALTER TABLE school_promises DROP CONSTRAINT school_promises_status_check;
ALTER TABLE school_promises ADD CONSTRAINT school_promises_status_check CHECK (status IN ('open', 'kept', 'missed', 'withdrawn'));

REVOKE UPDATE (replaced_at) ON school_term_invoices FROM taskiem_app;
DROP INDEX school_term_invoices_live;
DELETE FROM school_term_invoices WHERE replaced_at IS NOT NULL;
ALTER TABLE school_term_invoices DROP CONSTRAINT school_term_invoices_pkey;
ALTER TABLE school_term_invoices ADD PRIMARY KEY (term_id, student_id);
ALTER TABLE school_term_invoices DROP COLUMN replaced_at;
