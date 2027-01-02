-- Business apps, a company whose system confirms nothing
-- (docs/spec/business-apps.md §14.2). Payments are not held off any more: the
-- systems companies depend on are down for a day at times, and one person's
-- payment says nothing of everybody's. While it confirms nothing for anyone,
-- who is about to pay is told that it is slow, and chooses.
--
-- * pay_held_at: since when it has confirmed nothing, and people are told so;
--   over with the first payment it confirms.
-- * pay_heard_at: when its system last confirmed a payment, kept all the time
--   now (within a minute), so that only payments made since then count.

-- +goose Up
UPDATE business_apps b SET pay_heard_at = (SELECT max(p.told_at) FROM app_payments p WHERE p.tenant_id = b.tenant_id AND p.run_id IS NULL);

-- +goose Down
UPDATE business_apps SET pay_heard_at = NULL WHERE pay_held_at IS NULL;
