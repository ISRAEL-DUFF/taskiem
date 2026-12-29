-- +goose NO TRANSACTION
-- What the staff console reads (01990 to 02350) from tables that are large
-- or that sign-in and money write to all day, so built CONCURRENTLY
-- (CONTRIBUTING.md, Migrations).

-- +goose Up
CREATE INDEX CONCURRENTLY audit_log_account_finds ON audit_log (actor_id, at) WHERE action = 'account.find';
CREATE INDEX CONCURRENTLY phone_codes_user ON phone_codes (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX CONCURRENTLY email_verifications_user ON email_verifications (user_id);
CREATE INDEX CONCURRENTLY member_mfa_user ON member_mfa (user_id);
CREATE INDEX CONCURRENTLY storefront_orders_refund_due ON storefront_orders (updated_at) WHERE status = 'refund_due';
CREATE INDEX CONCURRENTLY order_part_refunds_open ON order_part_refunds (created_at) WHERE status <> 'refunded';
CREATE INDEX CONCURRENTLY customer_messages_failed ON customer_messages (tenant_id, created_at) WHERE delivery = 'failed';
CREATE INDEX CONCURRENTLY runs_to_settle ON runs (id) WHERE status = 'needs_reconciliation';
CREATE INDEX CONCURRENTLY payments_unknown ON payments (run_id) WHERE status = 'unknown';
CREATE INDEX CONCURRENTLY bill_payments_unknown ON bill_payments (run_id) WHERE status = 'unknown';
CREATE INDEX CONCURRENTLY money_entries_wallets ON money_entries (recorded_at) WHERE channel = 'iswallet/taskiem';
CREATE INDEX CONCURRENTLY payments_purchases ON payments (created_at) WHERE kind = 'bill';
CREATE INDEX CONCURRENTLY rider_payouts_pending ON rider_payouts (created_at) WHERE status = 'pending';
CREATE INDEX CONCURRENTLY storefront_media_unreviewed ON storefront_media (created_at) WHERE moderation = 'unreviewed';
CREATE INDEX CONCURRENTLY ai_interactions_at ON ai_interactions (created_at);
CREATE INDEX CONCURRENTLY api_keys_prefix ON api_keys (prefix);
CREATE INDEX CONCURRENTLY workflow_versions_template ON workflow_versions (template_id, workflow_id) WHERE template_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS workflow_versions_template;
DROP INDEX CONCURRENTLY IF EXISTS api_keys_prefix;
DROP INDEX CONCURRENTLY IF EXISTS ai_interactions_at;
DROP INDEX CONCURRENTLY IF EXISTS storefront_media_unreviewed;
DROP INDEX CONCURRENTLY IF EXISTS rider_payouts_pending;
DROP INDEX CONCURRENTLY IF EXISTS payments_purchases;
DROP INDEX CONCURRENTLY IF EXISTS money_entries_wallets;
DROP INDEX CONCURRENTLY IF EXISTS bill_payments_unknown;
DROP INDEX CONCURRENTLY IF EXISTS payments_unknown;
DROP INDEX CONCURRENTLY IF EXISTS runs_to_settle;
DROP INDEX CONCURRENTLY IF EXISTS customer_messages_failed;
DROP INDEX CONCURRENTLY IF EXISTS order_part_refunds_open;
DROP INDEX CONCURRENTLY IF EXISTS storefront_orders_refund_due;
DROP INDEX CONCURRENTLY IF EXISTS member_mfa_user;
DROP INDEX CONCURRENTLY IF EXISTS email_verifications_user;
DROP INDEX CONCURRENTLY IF EXISTS phone_codes_user;
DROP INDEX CONCURRENTLY IF EXISTS audit_log_account_finds;
