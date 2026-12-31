-- +goose NO TRANSACTION
-- What 02450 to 02490 look up in tables that are large or written to all
-- day, so built CONCURRENTLY (CONTRIBUTING.md, Migrations): the lines of one
-- statement upload, the one payout a payment is (02480: never two), and a
-- business's last handover, which each handover counts from
-- (api/chat_briefing.go lastHandoverTx).

-- +goose Up
CREATE INDEX CONCURRENTLY money_entries_upload ON money_entries (tenant_id, upload_id) WHERE upload_id IS NOT NULL;
CREATE UNIQUE INDEX CONCURRENTLY rider_payouts_payment ON rider_payouts (payment_id) WHERE payment_id IS NOT NULL AND status IN ('pending', 'paid');
CREATE INDEX CONCURRENTLY audit_log_handovers ON audit_log (tenant_id, at DESC) WHERE action = 'chat.handover';

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS audit_log_handovers;
DROP INDEX CONCURRENTLY IF EXISTS rider_payouts_payment;
DROP INDEX CONCURRENTLY IF EXISTS money_entries_upload;
