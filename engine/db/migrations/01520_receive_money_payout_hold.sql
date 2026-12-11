-- A business's withdrawal account, once changed, is paid nothing for 24
-- hours (security audit PAY-3), as a person's own bank account on You
-- (person_bank_changes): payout_changed_at is when the account in the row
-- replaced another. The first account ever saved has none. The withdrawal
-- and the sweep ask it before they pay (payments@1 payout_account).

-- +goose Up
ALTER TABLE receive_money ADD COLUMN payout_changed_at timestamptz;

-- +goose Down
ALTER TABLE receive_money DROP COLUMN payout_changed_at;
