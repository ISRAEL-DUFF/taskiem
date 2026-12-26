-- Results R6 to R8, fixes from their review.
--
-- When a student's details are erased, what their report cards hold
-- outside the vault goes too: the public check's view (sealed under the
-- card's code, which is printed on the paper card) is emptied, and the
-- family copy (already unreadable, its key erased) is dropped.
--
-- A term can be marked as the last of its session (ends_session): its
-- results then show the session's figures. Left unset, the third term of
-- a session of three or more is the last.

-- +goose Up
GRANT UPDATE (check_view, family_pdf, family_key) ON school_report_cards TO taskiem_app;

ALTER TABLE school_terms ADD COLUMN ends_session boolean;
GRANT UPDATE (ends_session) ON school_terms TO taskiem_app;

-- +goose Down
REVOKE UPDATE (ends_session) ON school_terms FROM taskiem_app;
ALTER TABLE school_terms DROP COLUMN ends_session;
REVOKE UPDATE (check_view, family_pdf, family_key) ON school_report_cards FROM taskiem_app;
