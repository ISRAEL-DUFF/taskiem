-- What a deleted voice command had used of the voice allowance (VF2,
-- docs/spec/build-plan-voice-fixes.md vf-allow-delete). A note, or one
-- kept with nothing to do, may be deleted, and its row goes with it; the
-- allowance (a person's 300 a day and minutes, the business's month) is
-- summed from the rows that stay, so a deletion gave its minutes back and
-- the limits could be passed without end. Its seconds and its place in
-- the day's count are kept here instead, append-only: never changed or
-- deleted by the app.
-- +goose Up
CREATE TABLE voice_deleted_use (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  user_id      uuid NOT NULL REFERENCES users(id),
  received_at  timestamptz NOT NULL,
  seconds      int NOT NULL CHECK (seconds BETWEEN 0 AND 600),
  -- 1: it counted as a voice note of the day (the first of a recording,
  -- not kept over the allowance); 0: its seconds only.
  commands     int NOT NULL DEFAULT 0 CHECK (commands IN (0, 1)),
  -- over: it was kept over the allowance (not read): no seconds, but its
  -- place in the day's recordings kept over it, so deleting never frees
  -- that cap either.
  over         boolean NOT NULL DEFAULT false,
  deleted_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX voice_deleted_use_tenant ON voice_deleted_use (tenant_id, received_at);
ALTER TABLE voice_deleted_use ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_deleted_use FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON voice_deleted_use TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON voice_deleted_use TO taskiem_app;

-- Read with the month as voice_commands is, by the voice of riders,
-- customers and the family page (taskiem_dispatch).
CREATE POLICY dispatch_month ON voice_deleted_use FOR SELECT TO taskiem_dispatch USING (received_at >= now() - interval '32 days');
GRANT SELECT (tenant_id, seconds, received_at) ON voice_deleted_use TO taskiem_dispatch;

-- As 01300's, with the deleted commands' seconds in the month.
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
            + (SELECT COALESCE(sum(d.seconds), 0) FROM delivery_said d WHERE d.tenant_id = l.tenant_id AND d.seconds > 0 AND d.said_at >= month_start)
            + (SELECT COALESCE(sum(x.seconds), 0) FROM voice_deleted_use x WHERE x.tenant_id = l.tenant_id AND x.received_at >= month_start);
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

-- A voice note to Taskiem refused because it is over the person's day or
-- the business's month (VF2 vf-chat-voice).
ALTER TABLE voice_transcripts DROP CONSTRAINT voice_transcripts_reason_check;
ALTER TABLE voice_transcripts ADD CONSTRAINT voice_transcripts_reason_check
  CHECK (reason IN ('too_large', 'too_long', 'unsupported', 'empty', 'provider_error', 'download_error', 'over_day', 'over_month'));

-- +goose Down
UPDATE voice_transcripts SET reason = NULL WHERE reason IN ('over_day', 'over_month');
ALTER TABLE voice_transcripts DROP CONSTRAINT voice_transcripts_reason_check;
ALTER TABLE voice_transcripts ADD CONSTRAINT voice_transcripts_reason_check
  CHECK (reason IN ('too_large', 'too_long', 'unsupported', 'empty', 'provider_error', 'download_error'));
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

REVOKE SELECT (tenant_id, seconds, received_at) ON voice_deleted_use FROM taskiem_dispatch;
DROP POLICY dispatch_month ON voice_deleted_use;
DROP TABLE voice_deleted_use;
