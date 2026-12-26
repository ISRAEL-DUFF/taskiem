-- Paying by voice (docs/spec/voice.md §38): a payment said to the
-- microphone waits one hour for the person's PIN, fingerprint or passkey;
-- after that it is refused, and prepared again (its account checked
-- again) if still wanted. Null: a payment prepared any other way, which
-- waits as before.

-- +goose Up
ALTER TABLE payments ADD COLUMN expires_at timestamptz;

-- +goose Down
ALTER TABLE payments DROP COLUMN expires_at;
