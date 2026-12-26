-- Money on You, phase 2 (docs/spec/personal-money.md §5, §6, "As built:
-- phase 2"): paying, bills and the Taskiem chat on You.
--
--   - A withdrawal on You may be confirmed with the fingerprint, as a
--     payment is: money_space_spends.confirmed_with takes 'fingerprint',
--     and the fingerprint's day (taskiem_fingerprint_paid_today) counts
--     those withdrawals too, as the PIN's day counts the PIN's (00980): one
--     fingerprint, the same caps across You and every business.
--   - A payment or a purchase prepared on You may carry the request's own
--     key (Idempotency-Key): asked again with it, the payment it made is
--     the answer; asked with another amount or payee, it is refused.
--     payments.request_key and request_sum (a hash of what was asked),
--     unique per money space.
--   - Wallet to wallet reaches a person's wallet too (person wallets join
--     wallet_accounts, in Go). The wallet paid has its own line in its
--     money log: taskiem_wallet_tenant answers which tenant holds a wallet,
--     by its id (a payment wallet to wallet keeps it), nothing else.
-- +goose Up
ALTER TABLE money_space_spends DROP CONSTRAINT money_space_spends_confirmed_with_check;
ALTER TABLE money_space_spends ADD CONSTRAINT money_space_spends_confirmed_with_check
  CHECK (confirmed_with IN ('pin', 'passkey', 'fingerprint'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_fingerprint_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (COALESCE((SELECT sum(amount_kobo) FROM payments
   WHERE confirmed_with = 'fingerprint' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'), 0)
   + COALESCE((SELECT sum(s.amount_kobo) FROM money_space_spends s
   WHERE s.confirmed_with = 'fingerprint' AND s.user_id = p_user
     AND s.at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
     AND s.outcome IS DISTINCT FROM 'failed'
     AND (s.run_id IS NOT NULL OR s.at > now() - interval '10 minutes')), 0))::bigint
$$;
-- +goose StatementEnd

ALTER TABLE payments
  ADD COLUMN request_key text CHECK (length(request_key) BETWEEN 1 AND 80),
  ADD COLUMN request_sum text CHECK (request_sum ~ '^[0-9a-f]{64}$');
CREATE UNIQUE INDEX payments_request_key ON payments (tenant_id, request_key) WHERE request_key IS NOT NULL;

-- The tenant holding a Taskiem wallet, by the wallet's id (never shown:
-- a payment wallet to wallet keeps it, to_wallet), for the wallet paid to
-- have its own line in its money log: its id only, for an active tenant
-- that is not the asker (the transaction's scope).
-- +goose StatementBegin
CREATE FUNCTION taskiem_wallet_tenant(p_wallet text)
RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT w.tenant_id FROM wallet_accounts w JOIN tenants t ON t.id = w.tenant_id AND t.status = 'active'
   WHERE w.wallet_id = p_wallet AND length(p_wallet) BETWEEN 1 AND 255
     AND NOT (w.tenant_id = ANY (taskiem_tenant_scope()))
   LIMIT 1
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_wallet_tenant(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_wallet_tenant(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_wallet_tenant(text) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_wallet_tenant(text);
DROP INDEX payments_request_key;
ALTER TABLE payments DROP COLUMN request_sum, DROP COLUMN request_key;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_fingerprint_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE(sum(amount_kobo), 0)::bigint FROM payments
   WHERE confirmed_with = 'fingerprint' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
$$;
-- +goose StatementEnd
-- A withdrawal confirmed with the fingerprint stays, as one confirmed with
-- a passkey (the strongest way before 00990): it moved money, and the
-- day's limits count it.
UPDATE money_space_spends SET confirmed_with = 'passkey' WHERE confirmed_with = 'fingerprint';
ALTER TABLE money_space_spends DROP CONSTRAINT money_space_spends_confirmed_with_check;
ALTER TABLE money_space_spends ADD CONSTRAINT money_space_spends_confirmed_with_check CHECK (confirmed_with IN ('pin', 'passkey'));
