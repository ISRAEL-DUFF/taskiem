-- Pay from wallet on a linked supplier's bill, wallet to wallet
-- (docs/spec/invoices-and-money-log.md §6.7, "Pay from wallet"): when both
-- businesses hold Taskiem wallets in the same mode and bills are paid from
-- the buyer's wallet, the money goes wallet to wallet, at once and free,
-- and the supplier's invoice counts it exactly in the same transaction as
-- its line of money in.
--
-- * bill_payments.route: how a payment went, bank (a payout to the
--   supplier's standing account, paired by its token) or wallet (a
--   transfer to the supplier's Taskiem wallet, counted when its line is
--   written). reason: why one failed, in the payer's words (the wallet's
--   limit, too little in it). confirmed_with: the step-up the payer paid it
--   at once with (pin, fingerprint, passkey), for the audit. pay_key: the
--   Idempotency-Key Pay from wallet started it with, so a repeat answers it.
-- * bill_pay_settings.shape: the shape of the managed pay-linked-bill
--   workflow the business has; 2 can pay wallet to wallet. A business set
--   up before it pays by bank until paying bills is set up again.
-- +goose Up
ALTER TABLE bill_payments ADD COLUMN route text NOT NULL DEFAULT 'bank' CHECK (route IN ('bank', 'wallet'));
ALTER TABLE bill_payments ADD COLUMN reason text CHECK (length(reason) <= 300);
ALTER TABLE bill_payments ADD COLUMN confirmed_with text CHECK (confirmed_with IN ('pin', 'fingerprint', 'passkey'));
ALTER TABLE bill_payments ADD COLUMN pay_key text CHECK (length(pay_key) BETWEEN 1 AND 300);
CREATE UNIQUE INDEX bill_payments_pay_key ON bill_payments (tenant_id, pay_key) WHERE pay_key IS NOT NULL;
CREATE INDEX bill_payments_payout_ref ON bill_payments (tenant_id, payout_ref) WHERE payout_ref IS NOT NULL;
ALTER TABLE bill_pay_settings ADD COLUMN shape integer NOT NULL DEFAULT 1 CHECK (shape BETWEEN 1 AND 100);

-- +goose Down
ALTER TABLE bill_pay_settings DROP COLUMN shape;
DROP INDEX bill_payments_payout_ref;
DROP INDEX bill_payments_pay_key;
ALTER TABLE bill_payments DROP COLUMN pay_key;
ALTER TABLE bill_payments DROP COLUMN confirmed_with;
ALTER TABLE bill_payments DROP COLUMN reason;
ALTER TABLE bill_payments DROP COLUMN route;
