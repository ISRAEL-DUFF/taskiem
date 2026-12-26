-- The Taskiem chat's money-in card (decided with the founder on
-- 10 December 2026).
--
-- money_in_settings.show_matched_from_kobo: money that matched an invoice
-- or order by itself shows as a card only from this amount (₦50,000 to
-- start); money that needs an answer always shows.
--
-- money_in_cards: the money-in card each member was shown for a payment
-- (its chat_history row), so a match, a No or an undo made from any card
-- updates that row, and a payment gets one card per member.
-- +goose Up
ALTER TABLE money_in_settings ADD COLUMN show_matched_from_kobo bigint NOT NULL DEFAULT 5000000
  CHECK (show_matched_from_kobo >= 0 AND show_matched_from_kobo <= 100000000000);

CREATE TABLE money_in_cards (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  entry_id    uuid NOT NULL REFERENCES money_entries(id),
  user_id     uuid NOT NULL,
  card_id     uuid NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, entry_id, user_id)
);
ALTER TABLE money_in_cards ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_cards FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_cards TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON money_in_cards TO taskiem_app;

-- +goose Down
DROP TABLE money_in_cards;
ALTER TABLE money_in_settings DROP COLUMN show_matched_from_kobo;
