-- A request's message is closed once it was closed: closed_at is set only
-- after the send or edit went (or failed for good). A temporary failure
-- (Telegram's flood control, a timeout, WhatsApp's 5xx) is tried again on a
-- later tick: close_tries counts the tries, close_next_at is when the next
-- may go. closing_until is the claim of whoever is closing it now, so that
-- two ticks, or a decision and a tick, never both send.
-- +goose Up
ALTER TABLE approval_messages
  ADD COLUMN close_tries   int NOT NULL DEFAULT 0,
  ADD COLUMN close_next_at timestamptz,
  ADD COLUMN closing_until timestamptz;
GRANT UPDATE (close_tries, close_next_at, closing_until) ON approval_messages TO taskiem_app;

-- +goose Down
REVOKE UPDATE (close_tries, close_next_at, closing_until) ON approval_messages FROM taskiem_app;
ALTER TABLE approval_messages DROP COLUMN close_tries, DROP COLUMN close_next_at, DROP COLUMN closing_until;
