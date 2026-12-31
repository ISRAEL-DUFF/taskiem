-- The orders to other businesses a Taskiem chat message is about
-- (docs/spec/business-links.md §16.13, "In the Taskiem chat"): purchase_ids
-- are the orders, and purchase_kind what is asked of them: confirm (an order
-- just written, to send) or pay (one accepted, to pay); or, of no order yet,
-- which (which of several businesses of a name is meant). The chat draws
-- the message as a slip of the orders as they stand now.
--
-- No default and nullable: adding them takes the table's lock only
-- briefly (CONTRIBUTING.md, Migrations).

-- +goose Up
ALTER TABLE chat_history
  ADD COLUMN purchase_ids uuid[] CHECK (cardinality(purchase_ids) <= 20),
  ADD COLUMN purchase_kind text CHECK (purchase_kind IN ('confirm', 'pay', 'which'));

-- +goose Down
ALTER TABLE chat_history DROP COLUMN purchase_ids, DROP COLUMN purchase_kind;
