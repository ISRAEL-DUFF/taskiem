-- Bills on iswallet's real API (5 December 2026,
-- docs/integrations/iswallet-answers-2026-12-05-bills.md): a biller is
-- named by its biller_code, which may be longer than the 20 characters
-- the stand-in's ids took (payments.bank_code holds it on a purchase,
-- payment_bills.biller_id beside it); and a biller says whether it checks
-- the customer before a payment (requires_validation): the buy-bill
-- workflow does not ask one that checks none. Existing purchases were all
-- checked.
-- +goose Up
ALTER TABLE payments DROP CONSTRAINT payments_bank_code_check;
ALTER TABLE payments ADD CONSTRAINT payments_bank_code_check CHECK (length(bank_code) BETWEEN 1 AND 60);
ALTER TABLE payment_bills DROP CONSTRAINT payment_bills_biller_id_check;
ALTER TABLE payment_bills ADD CONSTRAINT payment_bills_biller_id_check CHECK (length(biller_id) BETWEEN 1 AND 60);
ALTER TABLE payment_bills ADD COLUMN requires_validation boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE payment_bills DROP COLUMN requires_validation;
ALTER TABLE payment_bills DROP CONSTRAINT payment_bills_biller_id_check;
ALTER TABLE payment_bills ADD CONSTRAINT payment_bills_biller_id_check CHECK (length(biller_id) BETWEEN 1 AND 20);
ALTER TABLE payments DROP CONSTRAINT payments_bank_code_check;
ALTER TABLE payments ADD CONSTRAINT payments_bank_code_check CHECK (length(bank_code) BETWEEN 1 AND 20);
