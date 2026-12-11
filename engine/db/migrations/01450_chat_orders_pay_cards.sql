-- The Taskiem chat's order and pay cards (the website's chat demos, built
-- in the app; decided with the founder on 10 December 2026).
--
-- chat_history gains two kinds, each a card in the Taskiem conversation
-- on the web and in the app, its text (JSON) what the card shows:
--   page_order    an order from the business's page, followed from New to
--                 Delivered, with the rider chosen in the chat;
--   account_read  account details read from a message, the name checked
--                 with the bank, to pay or save.
-- (A voice note keeps the kind voice.)
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read'));

-- +goose Down
DELETE FROM chat_history WHERE kind IN ('page_order', 'account_read');
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak'));
