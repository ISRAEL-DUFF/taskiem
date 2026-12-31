-- Orders to be paid now, accepted by themselves, and money back for what
-- did not come (docs/spec/business-links.md, §16.11).
--
-- A place that accepts every order by itself takes a linked business's
-- order too when it is paid right after, at the seller's prices, with
-- enough in stock: at once as it comes, or when the worker looks again
-- (kind accept: the switch was just turned on, stock came in).
--
-- Items of a paid order that did not come, once the seller said or agreed
-- so, are given back: a refund of its own (missing), and there may be a
-- second one of the same payment when more is agreed later.
--
-- +goose Up
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund', 'accept'));

ALTER TABLE link_refunds DROP CONSTRAINT link_refunds_reason_check;
ALTER TABLE link_refunds ADD CONSTRAINT link_refunds_reason_check CHECK (reason IN ('cancelled', 'late', 'missing'));
ALTER TABLE link_refunds DROP CONSTRAINT link_refunds_order_id_entry_id_key;
CREATE UNIQUE INDEX link_refunds_once ON link_refunds (order_id, entry_id) WHERE reason <> 'missing';
CREATE INDEX link_refunds_order ON link_refunds (order_id);

-- The buyer's order: its refund is for what did not come, the order not
-- cancelled.
ALTER TABLE purchase_orders ADD COLUMN refund_missing boolean NOT NULL DEFAULT false;
-- What of a bill's payments came back, for what did not come: no longer
-- waited for as counted by the seller.
ALTER TABLE bills ADD COLUMN back_kobo bigint NOT NULL DEFAULT 0 CHECK (back_kobo >= 0);

-- +goose Down
ALTER TABLE bills DROP COLUMN back_kobo;
ALTER TABLE purchase_orders DROP COLUMN refund_missing;
DELETE FROM link_orders_due WHERE kind = 'accept' OR kind = 'refund' AND object_id IN (SELECT id FROM link_refunds WHERE reason = 'missing');
DROP INDEX link_refunds_order;
DROP INDEX link_refunds_once;
DELETE FROM link_refunds WHERE reason = 'missing';
ALTER TABLE link_refunds ADD CONSTRAINT link_refunds_order_id_entry_id_key UNIQUE (order_id, entry_id);
ALTER TABLE link_refunds DROP CONSTRAINT link_refunds_reason_check;
ALTER TABLE link_refunds ADD CONSTRAINT link_refunds_reason_check CHECK (reason IN ('cancelled', 'late'));
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund'));
