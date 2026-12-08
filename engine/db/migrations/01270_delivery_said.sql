-- Riders by voice (docs/spec/voice.md §9.3, §33; V6).
--
-- delivery_said: a rider's step said by voice, kept on the business's own
-- delivery, so its order shows "said by voice" and what the rider said.
-- The rider may be a business on Taskiem (their own microphone: the
-- command, with its recording, is in their business, command_id naming
-- it there) or a rider reached on WhatsApp or Telegram, whose voice note
-- to the business is put in words and not kept. words is sealed: a rider
-- can say a customer's name. step is what it did: a step (picked_up,
-- arrived, delivered, cash), a word with no step (on_my_way: on the way to
-- pick up; not_home: the customer could not be reached; short: less cash
-- than is due, nothing recorded), or heard (a voice note with nothing it
-- fitted, kept only to count it). seconds counts a voice note in the
-- business's voice allowance (its own microphone's count in the rider's
-- business instead). wrong_at: the rider said it was the wrong one
-- ("Wrong one?", WRONG on WhatsApp); the business was told, nothing was
-- undone.

-- voice_commands: a rider's questions (ask delivery: which one; cash:
-- cash said that is not what is due) and needs_photo, a rider's
-- "delivered" that waits for the photo the business asks for (the step
-- happens when the photo is sent).

-- +goose Up
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words', 'delivery', 'cash'));
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send', 'note', 'sending', 'needs_photo'));
-- A recording waits while its rider's delivered waits for the photo.
DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard', 'sending') OR unsealed
    OR (audio_path IS NOT NULL AND audio_until <= now() AND state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'sending', 'needs_photo')));
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending', 'needs_photo')
    AND NOT EXISTS (SELECT 1 FROM voice_commands p WHERE p.part_of = v.id
      AND p.state IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending', 'needs_photo'))
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
CREATE TABLE delivery_said (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  delivery_id uuid REFERENCES deliveries(id) ON DELETE CASCADE,
  rider_id    uuid REFERENCES riders(id) ON DELETE SET NULL,
  step        text NOT NULL CHECK (step IN ('accept', 'cant', 'picked_up', 'on_my_way', 'arrived', 'not_home', 'delivered', 'cash', 'short', 'heard')),
  words       jsonb CHECK (words IS NULL OR words ? '$pii'),
  by_name     text NOT NULL DEFAULT '',
  command_id  uuid,
  channel     text NOT NULL CHECK (channel IN ('app', 'web', 'whatsapp', 'telegram')),
  seconds     int NOT NULL DEFAULT 0 CHECK (seconds BETWEEN 0 AND 600),
  said_at     timestamptz NOT NULL DEFAULT now(),
  wrong_at    timestamptz,
  CHECK ((step = 'heard') = (delivery_id IS NULL))
);
CREATE INDEX delivery_said_delivery ON delivery_said (tenant_id, delivery_id, said_at);
CREATE INDEX delivery_said_month ON delivery_said (tenant_id, said_at) WHERE seconds > 0;
CREATE INDEX delivery_said_command ON delivery_said (tenant_id, command_id) WHERE command_id IS NOT NULL;
ALTER TABLE delivery_said ENABLE ROW LEVEL SECURITY;
ALTER TABLE delivery_said FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON delivery_said TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (wrong_at) ON delivery_said TO taskiem_app;

-- +goose Down
DROP TABLE delivery_said;
DROP POLICY dispatch_sweep ON voice_commands;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard', 'sending') OR unsealed
    OR (audio_path IS NOT NULL AND audio_until <= now() AND state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'sending')));
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending')
    AND NOT EXISTS (SELECT 1 FROM voice_commands p WHERE p.part_of = v.id
      AND p.state IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending'))
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
UPDATE voice_commands SET state = 'unsorted', ask = NULL WHERE state = 'needs_photo';
UPDATE voice_commands SET ask = 'words' WHERE ask IN ('delivery', 'cash');
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_state_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_state_check CHECK (state IN
  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send', 'note', 'sending'));
ALTER TABLE voice_commands DROP CONSTRAINT voice_commands_ask_check;
ALTER TABLE voice_commands ADD CONSTRAINT voice_commands_ask_check CHECK (ask IN ('amount', 'customer', 'confirm', 'again', 'words'));
