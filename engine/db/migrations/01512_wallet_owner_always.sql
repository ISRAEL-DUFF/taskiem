-- A wallet paid is always known to be its business's (an invoice paid
-- from a wallet stayed "to pay" on both sides, 16 December 2026).
--
-- A business's Taskiem wallet was kept in wallet_accounts only with its
-- bank's code, found by matching the bank's name in the wallet's bank
-- list; when the name did not match, nothing was kept. Paying a linked
-- supplier's bill chooses wallet to wallet from the supplier's own wallet
-- (receive_money), but the money paid is put on the supplier's books
-- through wallet_accounts (taskiem_wallet_tenant): with no row, the
-- transfer was dropped, the supplier's invoice never counted it, and the
-- buyer's bill showed ₦0 left yet "to pay".
--
-- * account_key may be empty: a wallet whose bank's code is not known is
--   kept by its id all the same (found as the wallet paid, never found by
--   an account number: those payments still go by bank).
-- * Every business with a wallet gets its row, from receive_money.
-- * Transfers dropped in the last 60 days are taken up again: those that
--   reached a business's wallet are written into its books and counted
--   towards what they paid (api/you_pay.go WriteWalletTransfersIn).
-- +goose Up
ALTER TABLE wallet_accounts ALTER COLUMN account_key DROP NOT NULL;

INSERT INTO wallet_accounts (tenant_id, account_key, wallet_id, mode)
SELECT m.tenant_id, NULL, m.wallet_id, m.mode FROM receive_money m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted'
 WHERE m.environment = 'prod' AND m.wallet_id IS NOT NULL AND length(m.wallet_id) BETWEEN 1 AND 255 AND m.mode IN ('live', 'test')
ON CONFLICT (tenant_id) DO NOTHING;

UPDATE wallet_transfers_in SET done_at = NULL, outcome = NULL, tries = 0, next_at = now()
 WHERE outcome = 'dropped' AND occurred_at > now() - interval '60 days';

-- +goose Down
DELETE FROM wallet_accounts WHERE account_key IS NULL;
ALTER TABLE wallet_accounts ALTER COLUMN account_key SET NOT NULL;
