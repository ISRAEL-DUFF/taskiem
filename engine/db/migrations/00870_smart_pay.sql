-- Smartos in requests (docs/spec/saved-smart-objects.md, phase 2).
--
-- payments: the Smarto a payment's account was taken from, and that
-- part's label, so its card says "Adeyemi · GTB ••6789" and Change lists
-- the Smarto's other accounts. The Smarto's name is kept as it was when
-- paid.
--
-- saved_parts: how often a part that is not the main one was chosen for
-- its kind, and whether making it the main one was offered (once).
--
-- chat_history: a payment card follows its payment when Change prepares
-- it again to another account: its payment_id, and its words, written
-- again in the person's language for the account now taken.
-- +goose Up
ALTER TABLE payments ADD COLUMN smart_id uuid,
  ADD COLUMN smart_name text NOT NULL DEFAULT '',
  ADD COLUMN smart_label text NOT NULL DEFAULT '';
ALTER TABLE saved_parts ADD COLUMN picks integer NOT NULL DEFAULT 0,
  ADD COLUMN offered boolean NOT NULL DEFAULT false;
GRANT UPDATE (payment_id, body) ON chat_history TO taskiem_app;

-- +goose Down
REVOKE UPDATE (payment_id, body) ON chat_history FROM taskiem_app;
ALTER TABLE saved_parts DROP COLUMN picks, DROP COLUMN offered;
ALTER TABLE payments DROP COLUMN smart_id, DROP COLUMN smart_name, DROP COLUMN smart_label;
