-- Smartos phase 4 review fixes (docs/spec/saved-smart-objects.md, "Phase
-- 4 review fixes").
--
--   - saved_dismissals.sealed: the full account number a No was said for,
--     sealed for the owner as saved accounts are (bound to the row), so
--     No hides that account only, not every account of the bank with the
--     same last four digits. account keeps the bank's code and the last
--     four, to narrow the rows opened. Rows from before have none, and
--     are read as before.
--   - A No for one account may be said more than once (each to a thing
--     since grouped, say): the one-row rule holds for 'group' only.
-- +goose Up
ALTER TABLE saved_dismissals ADD COLUMN sealed jsonb;
DROP INDEX saved_dismissals_one;
CREATE UNIQUE INDEX saved_dismissals_one ON saved_dismissals (a, b) WHERE what = 'group';
CREATE INDEX saved_dismissals_account ON saved_dismissals (a, account) WHERE what = 'add_account';

-- +goose Down
DROP INDEX saved_dismissals_account;
DROP INDEX saved_dismissals_one;
DELETE FROM saved_dismissals d USING saved_dismissals e
  WHERE d.what = 'add_account' AND e.what = 'add_account' AND d.a = e.a AND d.account = e.account AND d.id > e.id;
CREATE UNIQUE INDEX saved_dismissals_one ON saved_dismissals (a, what, COALESCE(b, a), account);
ALTER TABLE saved_dismissals DROP COLUMN sealed;
