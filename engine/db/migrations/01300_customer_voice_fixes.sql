-- Customers and parents by voice: the review's fixes (docs/spec/voice.md
-- §36; V7 review, S2).
--
-- 1. An app thread's subject follows its person's number. numberMovedTx
--    now moves customer_conversations.subject_id with who's number when
--    the person's phone changes; here, app threads whose number moved
--    before are put right: subject_id becomes the subject of the number
--    the thread now shows (who -> number -> subject). A number a person
--    left can be another customer's, or a school's guardian's, now, and
--    nothing of theirs is ever found under this thread's subject. Threads
--    whose subject was marked apart (00456: a phone that changed hands,
--    "<subject>:<thread id>") keep their mark. What was sealed under the
--    old subject still opens: each envelope names its own subject.
--
-- 2. customer_said.deleted_by: who deleted a recording before its time,
--    'customer' (DELETE on WhatsApp, or in their app) or 'business'
--    (staff); NULL when kept or swept at its time. The business's thread
--    shows "recording deleted by the customer".
--
-- 3. Typing by voice counts its seconds in the allowance's hold, before
--    it is put in words, so two at once cannot both pass the allowance;
--    the count is taken back when the speech service gives no answer.
--    The app may delete its own provisional row.
--
-- 4. The family page's Ask by voice also needs the school's voice notes
--    switch on (Languages: tenant_channel_settings.voice_notes), as every
--    other voice of a business's customers does; off or never set, it is
--    'off'.

-- +goose Up
UPDATE customer_conversations c SET subject_id = c.who -> 'number' ->> 'subject'
 WHERE c.line = 'app'
   AND c.who -> 'number' ->> 'subject' IS NOT NULL
   AND length(c.who -> 'number' ->> 'subject') BETWEEN 1 AND 200
   AND c.subject_id <> c.who -> 'number' ->> 'subject'
   AND c.subject_id NOT LIKE '%:' || c.id::text;

ALTER TABLE customer_said ADD COLUMN deleted_by text CHECK (deleted_by IN ('customer', 'business'));

GRANT DELETE ON voice_answers_heard TO taskiem_app;

CREATE POLICY dispatch_family_voice ON tenant_channel_settings FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, voice_notes) ON tenant_channel_settings TO taskiem_dispatch;

-- As 01280's, with the school's voice notes switch.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_school_family_voice(p_token_hash bytea, p_kind text, p_seconds int, p_record boolean)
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
    IF minutes IS NULL
       OR NOT COALESCE((SELECT s.voice_on FROM tenant_voice_settings s WHERE s.tenant_id = l.tenant_id), true)
       OR NOT COALESCE((SELECT c.voice_notes FROM tenant_channel_settings c WHERE c.tenant_id = l.tenant_id), false) THEN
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

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_school_family_voice(p_token_hash bytea, p_kind text, p_seconds int, p_record boolean)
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
REVOKE SELECT (tenant_id, voice_notes) ON tenant_channel_settings FROM taskiem_dispatch;
DROP POLICY dispatch_family_voice ON tenant_channel_settings;
REVOKE DELETE ON voice_answers_heard FROM taskiem_app;
ALTER TABLE customer_said DROP COLUMN deleted_by;
-- The app threads' subjects put right are not put back: the old numbers
-- may be other people's now.
