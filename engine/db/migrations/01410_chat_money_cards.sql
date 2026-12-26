-- The Taskiem chat's money cards (the website's chat demos, built in the
-- app; decided with the founder on 10 December 2026).
--
-- chat_history gains four kinds, each a card in the Taskiem conversation
-- on the web and in the app, its text (JSON) what the card shows:
--   money_in    money that came in: amount, account, when, who from (short)
--               and, when one fits, the invoice it may be for;
--   matched     "Matched to INV-0001. It is now paid." with Undo;
--   money_week  Monday's card: last week's money in and out, invoices
--               paid, fees, not explained and leaks;
--   leak        a leak found, closed from the card.
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak'));

-- +goose Down
DELETE FROM chat_history WHERE kind IN ('money_in', 'matched', 'money_week', 'leak');
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending'));
