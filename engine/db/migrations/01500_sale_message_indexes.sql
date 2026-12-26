-- +goose NO TRANSACTION
-- A sale's page finds the message each of its documents came in (See in
-- chat, engine/sales messageOf): an order's or invoice's card by the
-- reference or invoice id it carries, in the business's customer thread,
-- the person's own copy, or a linked business's chat. The message tables
-- are large, so the indexes are built CONCURRENTLY (CONTRIBUTING.md,
-- Migrations), and hold only the messages with a card.

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS customer_messages_card_reference ON customer_messages (tenant_id, (card ->> 'reference')) WHERE card IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS customer_messages_card_invoice ON customer_messages (tenant_id, (card ->> 'invoice_id')) WHERE card IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS person_messages_card_reference ON person_messages (person_id, (card ->> 'reference')) WHERE card IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS person_messages_card_invoice ON person_messages (person_id, (card ->> 'invoice_id')) WHERE card IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS link_messages_card_id ON link_messages (tenant_id, link_id, (card ->> 'doc'), (card ->> 'id')) WHERE kind = 'card';

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS link_messages_card_id;
DROP INDEX CONCURRENTLY IF EXISTS person_messages_card_invoice;
DROP INDEX CONCURRENTLY IF EXISTS person_messages_card_reference;
DROP INDEX CONCURRENTLY IF EXISTS customer_messages_card_invoice;
DROP INDEX CONCURRENTLY IF EXISTS customer_messages_card_reference;
