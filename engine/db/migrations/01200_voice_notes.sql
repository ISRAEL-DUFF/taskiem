-- The listening buddy, B1 (docs/spec/voice.md §25.2): what is said only to
-- be kept is a note, never a failure. A note is a voice command in state
-- note, joined to what it is about (voice_note_links: a customer, a
-- product, a supplier, a staff member, by id, with the name as said,
-- sealed) and dated by the day it is about (about_on: "on Friday"), when
-- it says one.

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send', 'note'));
ALTER TABLE voice_commands ADD COLUMN about_on date;
CREATE INDEX voice_commands_notes ON voice_commands (tenant_id, said_at DESC) WHERE state = 'note';

CREATE TABLE voice_note_links (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  command_id  uuid NOT NULL REFERENCES voice_commands(id) ON DELETE CASCADE,
  kind        text NOT NULL CHECK (kind IN ('customer', 'product', 'supplier', 'staff')),
  ref         text NOT NULL CHECK (length(ref) BETWEEN 1 AND 80),
  name        jsonb NOT NULL CHECK (name ? '$pii'),
  PRIMARY KEY (command_id, kind, ref)
);
CREATE INDEX voice_note_links_ref ON voice_note_links (tenant_id, kind, ref);
ALTER TABLE voice_note_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_note_links FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON voice_note_links TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON voice_note_links TO taskiem_app;

-- +goose Down
DROP TABLE voice_note_links;
DROP INDEX voice_commands_notes;
ALTER TABLE voice_commands DROP COLUMN about_on;
UPDATE voice_commands SET state = 'nothing' WHERE state = 'note';
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send'));
