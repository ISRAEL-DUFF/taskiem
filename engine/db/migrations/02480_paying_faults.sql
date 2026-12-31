-- +goose Up
-- A rider paid from Payments (a list, or on their own) for deliveries is
-- paid as a payout: it takes the deliveries it pays for, so they are never
-- due again in Pay riders. payment_id is the payment it follows.
ALTER TABLE rider_payouts
  ADD COLUMN payment_id uuid REFERENCES payments(id),
  -- A payment of less than what is due pays part of its last delivery.
  ADD COLUMN part_delivery_id uuid REFERENCES deliveries(id),
  ADD COLUMN part_kobo bigint NOT NULL DEFAULT 0 CHECK (part_kobo >= 0);
CREATE UNIQUE INDEX rider_payouts_payment ON rider_payouts (payment_id) WHERE payment_id IS NOT NULL AND status IN ('pending', 'paid');
-- How much of the fee is paid already by such a payment.
ALTER TABLE deliveries ADD COLUMN fee_part_kobo bigint NOT NULL DEFAULT 0 CHECK (fee_part_kobo >= 0);
ALTER TABLE deliveries ADD CONSTRAINT deliveries_fee_part_check CHECK (fee_kept_kobo + fee_part_kobo <= fee_kobo);

-- "remind me 7 days before @car insurance is due": how many days before
-- the date it is told. One may be asked for the day and another before it.
ALTER TABLE saved_reminders ADD COLUMN days_before int NOT NULL DEFAULT 0 CHECK (days_before BETWEEN 0 AND 180);
ALTER TABLE saved_reminders DROP CONSTRAINT saved_reminders_object_id_field_tell_user_key;
ALTER TABLE saved_reminders ADD CONSTRAINT saved_reminders_once UNIQUE (object_id, field, tell_user, days_before);

-- What an approver wrote with their decision, for whoever asked (it was in
-- the audit log only).
ALTER TABLE approval_decisions ADD COLUMN comment text CHECK (length(comment) <= 500);

-- +goose Down
ALTER TABLE approval_decisions DROP COLUMN comment;
DELETE FROM saved_reminders WHERE days_before <> 0;
ALTER TABLE saved_reminders DROP CONSTRAINT saved_reminders_once;
ALTER TABLE saved_reminders ADD CONSTRAINT saved_reminders_object_id_field_tell_user_key UNIQUE (object_id, field, tell_user);
ALTER TABLE saved_reminders DROP COLUMN days_before;
ALTER TABLE deliveries DROP COLUMN fee_part_kobo;
DROP INDEX rider_payouts_payment;
ALTER TABLE rider_payouts DROP COLUMN part_kobo, DROP COLUMN part_delivery_id, DROP COLUMN payment_id;
