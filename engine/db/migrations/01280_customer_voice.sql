-- Customers and parents by voice (docs/spec/voice.md §9.4, §12, D24,
-- §35, §36; V7).
--
-- customer_said: what a customer or parent said to a business, kept with
-- their message: a voice note's recording, kept for the business's
-- customers' keeping time (customer_keep_days, 30 days unless chosen) in
-- the business's own private storage, as its own recordings are, and
-- deleted by the keeping sweep (taskiem_customer_voice_due); its words,
-- sealed under the customer's subject as the message is; the answer given
-- at once from their own records (sealed too: it names their orders and
-- what they owe); a promise to pay read from it (plan, sealed), for the
-- bursar to record; and what staff made of it (an order, a plan). A typed
-- question answered at once has a row too (voice false). This changes
-- 00411's "phase 1 keeps no copy" for voice notes only: a customer's voice
-- note to a business with voice on is kept to play back (D24), and the
-- business's notice to its customers says so. Photos and files sent on
-- WhatsApp are still not kept.
--
-- message_id goes NULL when the message is deleted (STOP, erasure, the
-- year's purge): the recording is then deleted at the next sweep, its
-- time brought forward where it is deleted by STOP.
--
-- voice_answers_heard: an answer heard from someone who is not a member (a
-- customer's voice note, a question asked on the family page) counts in
-- the business's month with no user.
--
-- school_family_links.voice_minutes: the school's voice minutes a month as
-- they were when the link was minted, so the family page (which cannot
-- read the school's plan) knows when its voice is used up; NULL, no voice
-- on that link. school_family_voice: questions asked on a link each day
-- (20 at most), and their seconds. taskiem_public_school_family_voice is
-- the public role's one check and count of it.

-- +goose Up
ALTER TABLE voice_answers_heard ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE tenant_voice_settings
  ADD COLUMN customer_answers boolean NOT NULL DEFAULT true,
  ADD COLUMN customer_keep_days int NOT NULL DEFAULT 30 CHECK (customer_keep_days IN (30, 90, 365));

-- The once-said notice that voice notes are kept, per thread.
ALTER TABLE customer_conversations ADD COLUMN voice_notice_at timestamptz;
ALTER TABLE person_conversations ADD COLUMN voice_notice text CHECK (length(voice_notice) <= 300);
-- The person's copy of what became of their voice note: seconds, words,
-- kept until, the answer given, and its state.
ALTER TABLE person_messages ADD COLUMN voice jsonb CHECK (voice IS NULL OR jsonb_typeof(voice) = 'object');

CREATE TABLE customer_said (
  id               uuid PRIMARY KEY,
  tenant_id        uuid NOT NULL REFERENCES tenants(id),
  message_id       uuid UNIQUE REFERENCES customer_messages(id) ON DELETE SET NULL,
  conversation_id  uuid REFERENCES customer_conversations(id) ON DELETE SET NULL,
  channel          text NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'app')),
  voice            boolean NOT NULL,
  seconds          int NOT NULL DEFAULT 0 CHECK (seconds BETWEEN 0 AND 600),
  -- reading: being put in words; answered: answered at once; to_business:
  -- for staff; not_worded: kept, not put in words (over the month's
  -- voice); nothing_heard: no words in it.
  state            text NOT NULL CHECK (state IN ('reading', 'answered', 'to_business', 'not_worded', 'nothing_heard')),
  words            jsonb,
  answered         jsonb,
  plan             jsonb,
  audio_path       text,
  audio_type       text,
  audio_until      timestamptz,
  made_kind        text CHECK (made_kind IN ('order', 'plan')),
  made_id          uuid,
  made_by          text,
  made_at          timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  CHECK ((audio_path IS NULL) = (audio_until IS NULL))
);
CREATE INDEX customer_said_due ON customer_said (audio_until) WHERE audio_path IS NOT NULL;
CREATE INDEX customer_said_conversation ON customer_said (tenant_id, conversation_id);
ALTER TABLE customer_said ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_said FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer_said TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON customer_said TO taskiem_app;

-- The keeping sweep, across businesses: recordings past their time, ids
-- and storage paths only.
GRANT SELECT (tenant_id, id, message_id, audio_path, audio_until) ON customer_said TO taskiem_dispatch;
CREATE POLICY dispatch_sweep ON customer_said FOR SELECT TO taskiem_dispatch
  USING (audio_path IS NOT NULL AND (audio_until <= now() OR message_id IS NULL));
-- +goose StatementBegin
CREATE FUNCTION taskiem_customer_voice_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.tenant_id, c.id, c.audio_path FROM customer_said c
  WHERE c.audio_path IS NOT NULL AND (c.audio_until <= now() OR c.message_id IS NULL)
  ORDER BY c.audio_until LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_customer_voice_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_customer_voice_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_customer_voice_due() TO taskiem_app;

-- The family page's voice.
ALTER TABLE school_family_links ADD COLUMN voice_minutes int CHECK (voice_minutes >= 0);

CREATE TABLE school_family_voice (
  link_id    uuid NOT NULL REFERENCES school_family_links(id) ON DELETE CASCADE,
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  day        date NOT NULL,
  questions  int NOT NULL DEFAULT 0 CHECK (questions >= 0),
  seconds    int NOT NULL DEFAULT 0 CHECK (seconds >= 0),
  PRIMARY KEY (link_id, day)
);
ALTER TABLE school_family_voice ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_family_voice FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON school_family_voice TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, DELETE ON school_family_voice TO taskiem_app;
CREATE POLICY dispatch ON school_family_voice TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE ON school_family_voice TO taskiem_dispatch;

-- What the check reads of the business's voice: on or off, and the
-- month's seconds, as the allowance counts them (api/voice_allowance.go).
CREATE POLICY dispatch_family_voice ON tenant_voice_settings FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, voice_on) ON tenant_voice_settings TO taskiem_dispatch;
GRANT SELECT (seconds, over) ON voice_commands TO taskiem_dispatch;
CREATE POLICY dispatch_month ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (received_at >= now() - interval '32 days');
CREATE POLICY dispatch_month ON voice_answers_heard FOR SELECT TO taskiem_dispatch USING (heard_at >= now() - interval '32 days');
CREATE POLICY dispatch_family ON voice_answers_heard FOR INSERT TO taskiem_dispatch WITH CHECK (user_id IS NULL AND command_id IS NULL);
GRANT SELECT (tenant_id, seconds, heard_at), INSERT (tenant_id, seconds) ON voice_answers_heard TO taskiem_dispatch;
CREATE POLICY dispatch_month ON delivery_said FOR SELECT TO taskiem_dispatch USING (said_at >= now() - interval '32 days');
GRANT SELECT (tenant_id, seconds, said_at) ON delivery_said TO taskiem_dispatch;

-- One question asked on a family page (kind voice or typed): 'ok' once
-- counted (p_record), or when it may be asked (not p_record); 'expired'
-- for an expired link; 'off' for voice where the school's voice is off or
-- the link has none; 'over' for voice past the school's month; 'limited'
-- past 20 questions on the link today; NULL for a token nobody minted.
-- A voice question's seconds count in the school's month.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_school_family_voice(p_token_hash bytea, p_kind text, p_seconds int, p_record boolean)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l record;
  minutes int;
  used bigint;
  asked int;
  today date := (now() AT TIME ZONE 'Africa/Lagos')::date;
  month_start timestamptz := date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos';
BEGIN
  IF p_kind NOT IN ('voice', 'typed') OR p_seconds IS NULL OR p_seconds < 0 OR p_seconds > 60 THEN
    RETURN NULL;
  END IF;
  SELECT f.* INTO l FROM taskiem_public_school_family(p_token_hash) f;
  IF NOT FOUND THEN
    RETURN NULL;
  END IF;
  IF l.expires_at <= now() THEN
    RETURN 'expired';
  END IF;
  IF p_kind = 'voice' THEN
    SELECT k.voice_minutes INTO minutes FROM school_family_links k WHERE k.id = l.link_id;
    IF minutes IS NULL OR NOT COALESCE((SELECT s.voice_on FROM tenant_voice_settings s WHERE s.tenant_id = l.tenant_id), true) THEN
      RETURN 'off';
    END IF;
    IF minutes > 0 THEN
      used := (SELECT COALESCE(sum(v.seconds), 0) FROM voice_commands v WHERE v.tenant_id = l.tenant_id AND NOT v.over AND v.received_at >= month_start)
            + (SELECT COALESCE(sum(h.seconds), 0) FROM voice_answers_heard h WHERE h.tenant_id = l.tenant_id AND h.heard_at >= month_start)
            + (SELECT COALESCE(sum(d.seconds), 0) FROM delivery_said d WHERE d.tenant_id = l.tenant_id AND d.seconds > 0 AND d.said_at >= month_start);
      IF used + p_seconds > minutes::bigint * 60 THEN
        RETURN 'over';
      END IF;
    END IF;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('family-voice:' || l.link_id::text, 0));
  SELECT v.questions INTO asked FROM school_family_voice v WHERE v.link_id = l.link_id AND v.day = today;
  IF COALESCE(asked, 0) >= 20 THEN
    RETURN 'limited';
  END IF;
  IF NOT p_record THEN
    RETURN 'ok';
  END IF;
  INSERT INTO school_family_voice (link_id, tenant_id, day, questions, seconds) VALUES (l.link_id, l.tenant_id, today, 1, p_seconds)
    ON CONFLICT (link_id, day) DO UPDATE SET questions = school_family_voice.questions + 1, seconds = school_family_voice.seconds + EXCLUDED.seconds;
  IF p_kind = 'voice' AND p_seconds > 0 THEN
    INSERT INTO voice_answers_heard (tenant_id, seconds) VALUES (l.tenant_id, p_seconds);
  END IF;
  RETURN 'ok';
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_school_family_voice(bytea, text, int, boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_school_family_voice(bytea, text, int, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_school_family_voice(bytea, text, int, boolean) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_school_family_voice(bytea, text, int, boolean);
REVOKE SELECT (tenant_id, seconds, said_at) ON delivery_said FROM taskiem_dispatch;
DROP POLICY dispatch_month ON delivery_said;
REVOKE SELECT (tenant_id, seconds, heard_at), INSERT (tenant_id, seconds) ON voice_answers_heard FROM taskiem_dispatch;
DROP POLICY dispatch_family ON voice_answers_heard;
DROP POLICY dispatch_month ON voice_answers_heard;
DROP POLICY dispatch_month ON voice_commands;
REVOKE SELECT (seconds, over) ON voice_commands FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, voice_on) ON tenant_voice_settings FROM taskiem_dispatch;
DROP POLICY dispatch_family_voice ON tenant_voice_settings;
DROP TABLE school_family_voice;
ALTER TABLE school_family_links DROP COLUMN voice_minutes;
DROP FUNCTION taskiem_customer_voice_due();
DROP TABLE customer_said;
ALTER TABLE person_messages DROP COLUMN voice;
ALTER TABLE person_conversations DROP COLUMN voice_notice;
ALTER TABLE customer_conversations DROP COLUMN voice_notice_at;
ALTER TABLE tenant_voice_settings DROP COLUMN customer_keep_days, DROP COLUMN customer_answers;
DELETE FROM voice_answers_heard WHERE user_id IS NULL;
ALTER TABLE voice_answers_heard ALTER COLUMN user_id SET NOT NULL;
