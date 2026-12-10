-- The Taskiem chat's selling and stock cards (the website's chat demos,
-- built in the app; decided with the founder on 10 December 2026).
--
-- chat_history gains five kinds, each a card in the Taskiem conversation
-- on the web and in the app, its text (JSON) what the card shows:
--   sale       a sale recorded from the chat's Sell sheet: its reference,
--              lines, total, how it was paid and what is left of its items;
--   low_stock  "stock" answered: the items running low, grouped by
--              supplier, with what to reorder;
--   reorder    a stock answer's reorder offer for one low item;
--   expense    money spent said in the chat, to check and save;
--   spending   "what did I spend this month?": spending by label.
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending'));

-- +goose Down
DELETE FROM chat_history WHERE kind IN ('sale', 'low_stock', 'reorder', 'expense', 'spending');
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add'));
