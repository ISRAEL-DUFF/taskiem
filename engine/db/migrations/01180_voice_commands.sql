-- Voice commands (docs/spec/voice.md §20, V1). Each recording said to
-- Taskiem in the app or on the web is stored first, then read in the
-- background, per person in the order said, and ends in one state: a
-- record made at once, a record waiting to send its message (held), a
-- payment ready for the PIN, an answer, not sorted yet, waiting for a tap,
-- nothing to do, or undone. The words heard are personal data: sealed (an
-- x-pii envelope under the tenant's subject keys). The recording sits in
-- the business's own private storage until its keeping time (30, 90 or
-- 365 days, the owner's choice; 90 by default), when the nightly sweep
-- deletes the file and keeps the row and its words.

-- +goose Up
CREATE TABLE voice_commands (
  id            uuid PRIMARY KEY,               -- made by the phone: sending twice stores once
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  user_id       uuid NOT NULL REFERENCES users(id),
  channel       text NOT NULL DEFAULT 'app' CHECK (channel IN ('app', 'web', 'whatsapp')),
  said_where    text NOT NULL DEFAULT '' CHECK (length(said_where) <= 40),
  said_at       timestamptz NOT NULL,
  received_at   timestamptz NOT NULL DEFAULT now(),
  seconds       int NOT NULL DEFAULT 0 CHECK (seconds BETWEEN 0 AND 600),
  bytes         int NOT NULL DEFAULT 0,
  audio_path    text,                            -- the private bucket; NULL once deleted
  audio_type    text,
  audio_until   timestamptz,                     -- when the recording is deleted
  state         text NOT NULL DEFAULT 'received' CHECK (state IN
                  ('received', 'heard', 'recorded', 'held', 'ready_to_pay', 'answered',
                   'unsorted', 'waiting', 'nothing', 'undone', 'sent', 'dont_send')),
  claimed_at    timestamptz,                     -- when the reader took it (state heard)
  words         jsonb CHECK (words IS NULL OR words ? '$pii'),
  language      text,
  action        text,                            -- the chat action read ("sales.sell"), if any
  line          text NOT NULL DEFAULT '',        -- what became of it, in words
  reason        text NOT NULL DEFAULT '',        -- why it waits
  made_kind     text,                            -- what it made: payment, …
  made_id       uuid,
  twice         boolean NOT NULL DEFAULT false,  -- the same words within a minute before
  twice_seen    boolean NOT NULL DEFAULT false,
  sorted_by     uuid REFERENCES users(id),
  sorted_at     timestamptz,
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX voice_commands_person ON voice_commands (tenant_id, user_id, said_at DESC);
CREATE INDEX voice_commands_tenant ON voice_commands (tenant_id, said_at DESC);
CREATE INDEX voice_commands_open ON voice_commands (state, received_at) WHERE state IN ('received', 'heard');
CREATE INDEX voice_commands_audio ON voice_commands (audio_until) WHERE audio_path IS NOT NULL;
ALTER TABLE voice_commands ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_commands FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON voice_commands TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON voice_commands TO taskiem_app;

-- The business's voice settings (Settings › Voice; D9, D13, D20, D21).
CREATE TABLE tenant_voice_settings (
  tenant_id        uuid PRIMARY KEY REFERENCES tenants(id),
  voice_on         boolean NOT NULL DEFAULT true,
  at_once          boolean NOT NULL DEFAULT true,  -- off: every record waits for a tap (§19)
  keep_days        int NOT NULL DEFAULT 90 CHECK (keep_days IN (30, 90, 365)),
  big_figure_kobo  bigint CHECK (big_figure_kobo IS NULL OR big_figure_kobo > 0),
  updated_at       timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE tenant_voice_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_voice_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_voice_settings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON tenant_voice_settings TO taskiem_app;

-- Across businesses, the reader's sweep sees only who has commands left
-- unread (no words, no recording), and the keeping sweep only which
-- recordings are past their time.
GRANT SELECT (id, tenant_id, user_id, state, received_at, claimed_at, audio_path, audio_until) ON voice_commands TO taskiem_dispatch;
CREATE POLICY dispatch_sweep ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('received', 'heard') OR (audio_path IS NOT NULL AND audio_until <= now()));

-- +goose StatementBegin
CREATE FUNCTION taskiem_voice_unread()
RETURNS TABLE (tenant_id uuid, user_id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT v.tenant_id, v.user_id FROM voice_commands v
  WHERE (v.state = 'received' AND v.received_at <= now() - interval '20 seconds')
     OR (v.state = 'heard' AND v.claimed_at <= now() - interval '3 minutes')
  LIMIT 200
$$;
CREATE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_voice_unread() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_voice_recordings_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_voice_unread() FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION taskiem_voice_recordings_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_voice_unread() TO taskiem_app;
GRANT EXECUTE ON FUNCTION taskiem_voice_recordings_due() TO taskiem_app;

-- A voice command is read as the Taskiem chat reads words, in a
-- conversation of its own (address voice:<command id>), so it never
-- takes the place of what the person's own chat is waiting for.
ALTER TABLE chat_sessions DROP CONSTRAINT chat_sessions_number_check;
ALTER TABLE chat_sessions ADD CONSTRAINT chat_sessions_number_check CHECK (number ~ '^\+[1-9][0-9]{6,14}$' OR number ~ '^tg:[1-9][0-9]{0,19}$' OR number ~ '^sl:[A-Z0-9]{1,24}:[A-Z0-9]{1,24}$'
  OR number ~ '^web:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
  OR number ~ '^voice:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$');

-- +goose Down
DELETE FROM chat_sessions WHERE number LIKE 'voice:%';
ALTER TABLE chat_sessions DROP CONSTRAINT chat_sessions_number_check;
ALTER TABLE chat_sessions ADD CONSTRAINT chat_sessions_number_check CHECK (number ~ '^\+[1-9][0-9]{6,14}$' OR number ~ '^tg:[1-9][0-9]{0,19}$' OR number ~ '^sl:[A-Z0-9]{1,24}:[A-Z0-9]{1,24}$'
  OR number ~ '^web:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$');
DROP FUNCTION taskiem_voice_recordings_due();
DROP FUNCTION taskiem_voice_unread();
DROP TABLE tenant_voice_settings;
DROP TABLE voice_commands;
