-- +goose Up
-- Business apps in Telegram and WhatsApp (docs/spec/business-apps.md §6.7): where the
-- person last asked an app something. What it answers or says later goes
-- there too, beside their Taskiem chat.
ALTER TABLE person_apps ADD COLUMN last_on text NOT NULL DEFAULT 'app' CHECK (last_on IN ('app', 'telegram', 'whatsapp'));

-- +goose Down
ALTER TABLE person_apps DROP COLUMN last_on;
