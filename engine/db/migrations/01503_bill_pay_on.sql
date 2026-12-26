-- Paying bills from the wallet, on for everyone with no setup
-- (docs/spec/invoices-and-money-log.md §6.7, "Pay from wallet, wallet to
-- wallet"): a business with a Taskiem wallet is offered Pay from wallet on
-- its suppliers' bills before it ever set paying bills up, and the first
-- Pay from wallet sets it up (or upgrades an older setup to the wallet
-- shape). Money › Bills can turn it off.
--
-- * bill_pay_settings.off: paying bills from Taskiem turned off by the
--   business; bills then offer transfer only. No row at all is on, by
--   default, and so is a row with off false.
-- * bill_pay_settings.workflow_id may be empty: a business that turned it
--   off (or chose an account) before its first payment has no workflow yet.
-- +goose Up
ALTER TABLE bill_pay_settings ADD COLUMN off boolean NOT NULL DEFAULT false;
ALTER TABLE bill_pay_settings ALTER COLUMN workflow_id DROP NOT NULL;

-- +goose Down
DELETE FROM bill_pay_settings WHERE workflow_id IS NULL;
ALTER TABLE bill_pay_settings ALTER COLUMN workflow_id SET NOT NULL;
ALTER TABLE bill_pay_settings DROP COLUMN off;
