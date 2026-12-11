-- What a Taskiem chat message is about, so the chat can draw it as such
-- (docs/spec/mobile-app-look.md, "Notices" and "The approval card"):
--
-- - order_ref and order_step: a diary line about an order's step (the
--   order's reference, and accept, decline, ready, dispatched, delivered,
--   cancel or offered), so one order's steps fold into one line that opens
--   to show each step;
-- - approval_run and approval_step: an approval request a chat app was
--   sent, so the chat draws it as a card with the approval as it stands
--   now (the order's lines, Approve and Reject, or what was decided).
--
-- No default and nullable: adding them takes the table's lock only
-- briefly (CONTRIBUTING.md, Migrations).

-- +goose Up
ALTER TABLE chat_history
  ADD COLUMN order_ref text CHECK (length(order_ref) BETWEEN 1 AND 100),
  ADD COLUMN order_step text CHECK (length(order_step) BETWEEN 1 AND 40),
  ADD COLUMN approval_run uuid,
  ADD COLUMN approval_step text CHECK (length(approval_step) BETWEEN 1 AND 200);

-- +goose Down
ALTER TABLE chat_history DROP COLUMN order_ref, DROP COLUMN order_step, DROP COLUMN approval_run, DROP COLUMN approval_step;
