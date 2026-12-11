-- The Taskiem chat's page order card (decided with the founder on 10
-- December 2026): an order from the business's page is one card in the
-- Taskiem chat of each person who works the orders, which follows it from
-- New to Delivered. The card's words are kept in chat_history (kind
-- page_order); this says which order each person's card is about, so
--   - the card is written once per order and person (a run started again
--     writes no second card);
--   - the chat's live stream can tell a person's open card that its order
--     moved on (the order's status, its rider's taps, the customer's
--     rating);
--   - the separate "Needs your OK" and "needs a rider" alerts of an order
--     whose card the person has are not shown beside it.
-- message_id is the chat_history row (none until it is written; a row
-- whose message was never kept is removed).
-- +goose Up
CREATE TABLE page_order_cards (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  order_id    uuid NOT NULL REFERENCES storefront_orders(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  message_id  uuid,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, order_id, user_id)
);
CREATE INDEX page_order_cards_person ON page_order_cards (tenant_id, user_id, created_at DESC);
ALTER TABLE page_order_cards ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_order_cards FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON page_order_cards TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON page_order_cards TO taskiem_app;

-- +goose Down
DROP TABLE page_order_cards;
