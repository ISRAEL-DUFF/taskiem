-- Reading photos with AI is on for every business (the founder, 26
-- December 2026): a photo a phone or a browser cannot read, handwriting
-- mostly, is read by the AI model by itself, so a person only takes the
-- photo. An owner can still turn it off in Settings. A business whose
-- owner had turned it off keeps it off: each change is in the audit log,
-- and off with one there is an owner's choice.
-- +goose Up
ALTER TABLE tenants ALTER COLUMN ai_photo_reading SET DEFAULT true;
-- Row-level security is forced even on the schema owner, who runs this, and
-- would hide every business from it: lifted for the owner for this update
-- only (the application role is unaffected), and forced again after.
ALTER TABLE tenants NO FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_log NO FORCE ROW LEVEL SECURITY;
UPDATE tenants SET ai_photo_reading = true
  WHERE NOT ai_photo_reading
    AND id NOT IN (SELECT tenant_id FROM audit_log WHERE action = 'settings.ai_photo_reading');
ALTER TABLE tenants FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_log FORCE ROW LEVEL SECURITY;

-- +goose Down
ALTER TABLE tenants ALTER COLUMN ai_photo_reading SET DEFAULT false;
