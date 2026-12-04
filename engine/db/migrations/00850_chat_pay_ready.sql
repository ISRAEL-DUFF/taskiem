-- A payment prepared from the Taskiem chat's words, in the app's and the
-- web's own conversation, is a card that carries the payment (kind
-- pay_ready, with payment_id): its words, and Check and pay on the card,
-- which opens the payment's Confirm there (the PIN on the phone, the
-- passkey on the web), never a link to a web page. WhatsApp keeps its
-- link.
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready'));

-- +goose Down
DELETE FROM chat_history WHERE kind = 'pay_ready';
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip'));
