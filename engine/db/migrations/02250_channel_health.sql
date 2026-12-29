-- The services that carry Taskiem's messages (docs/operator-console.md#message-channels):
-- WhatsApp, texts, email, Telegram, Slack, email in and USSD. Each is asked
-- every two minutes whether it answers, and says whether real messages go
-- through, so that an outage raises an alarm before anyone reports it. And
-- businesses' own WhatsApp numbers: how Meta sees each, and staff's switch
-- for one that is abused.
-- +goose Up
CREATE TABLE channel_health (
  channel         text PRIMARY KEY CHECK (channel ~ '^[a-z_]{1,40}$'),
  -- The last time it was asked, and what came of it.
  checked_at      timestamptz,
  check_ok_at     timestamptz,
  check_fails     int NOT NULL DEFAULT 0,  -- in a row
  check_bad_since timestamptz,
  check_error     text,
  note            text,                    -- it answers, but something is to be looked at
  balance         numeric(14,2),
  currency        text,
  balance_low     boolean NOT NULL DEFAULT false,
  -- What real messages said of it.
  sent_ok_at      timestamptz,
  send_fails      int NOT NULL DEFAULT 0,  -- in a row
  send_bad_since  timestamptz,
  send_bad_at     timestamptz,
  send_error      text,
  came_at         timestamptz,             -- the last thing that came in by it
  -- Staff said it was taken off the server on purpose.
  off_at          timestamptz,
  off_by          text,
  off_why         text CHECK (length(off_why) <= 1000),
  CHECK ((off_at IS NULL) = (off_by IS NULL) AND (off_at IS NULL) = (off_why IS NULL))
);
ALTER TABLE channel_health ENABLE ROW LEVEL SECURITY;
ALTER TABLE channel_health FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON channel_health TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON channel_health TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON channel_health FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON channel_health TO taskiem_dispatch;

-- It was asked: p_error is why it did not answer. One that is asked is set
-- up, whatever staff said before.
-- +goose StatementBegin
CREATE FUNCTION taskiem_channel_checked(p_channel text, p_error text, p_note text, p_balance numeric, p_currency text, p_low boolean)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO channel_health AS c (channel, checked_at, check_ok_at, check_fails, check_bad_since, check_error, note, balance, currency, balance_low)
    VALUES (p_channel, now(), CASE WHEN p_error IS NULL THEN now() END, CASE WHEN p_error IS NULL THEN 0 ELSE 1 END,
            CASE WHEN p_error IS NOT NULL THEN now() END, p_error, p_note, p_balance, p_currency, COALESCE(p_low, false))
  ON CONFLICT (channel) DO UPDATE SET
    checked_at      = now(),
    check_ok_at     = COALESCE(EXCLUDED.check_ok_at, c.check_ok_at),
    -- Each scheduler asks: two at once are one failure, so no more are
    -- counted than there were rounds since the first (every two minutes).
    check_fails     = CASE WHEN p_error IS NULL THEN 0 ELSE LEAST(c.check_fails, floor(extract(epoch FROM now() - c.check_bad_since) / 90)::int) + 1 END,
    check_bad_since = CASE WHEN p_error IS NOT NULL THEN COALESCE(c.check_bad_since, now()) END,
    check_error     = p_error,
    -- What was known of it stands while it does not answer.
    note            = CASE WHEN p_error IS NULL THEN p_note ELSE c.note END,
    balance         = CASE WHEN p_error IS NULL THEN p_balance ELSE c.balance END,
    currency        = CASE WHEN p_error IS NULL THEN p_currency ELSE c.currency END,
    balance_low     = CASE WHEN p_error IS NULL THEN COALESCE(p_low, false) ELSE c.balance_low END,
    off_at = NULL, off_by = NULL, off_why = NULL
$$;
-- +goose StatementEnd

-- The mail server asks itself, connected as the public host is: it may
-- write its own line and no other.
-- +goose StatementBegin
CREATE FUNCTION taskiem_mail_in_checked(p_error text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_channel_checked('email_in', left(p_error, 300), NULL, NULL, NULL, false)
$$;
-- +goose StatementEnd

-- A real message went through it (p_error null), or it refused one for a
-- reason of its own.
-- +goose StatementBegin
CREATE FUNCTION taskiem_channel_sent(p_channel text, p_error text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO channel_health AS c (channel, sent_ok_at, send_fails, send_bad_since, send_bad_at, send_error)
    VALUES (p_channel, CASE WHEN p_error IS NULL THEN now() END, CASE WHEN p_error IS NULL THEN 0 ELSE 1 END,
            CASE WHEN p_error IS NOT NULL THEN now() END, CASE WHEN p_error IS NOT NULL THEN now() END, p_error)
  ON CONFLICT (channel) DO UPDATE SET
    sent_ok_at     = COALESCE(EXCLUDED.sent_ok_at, c.sent_ok_at),
    send_fails     = CASE WHEN p_error IS NULL THEN 0 ELSE c.send_fails + 1 END,
    send_bad_since = CASE WHEN p_error IS NOT NULL THEN COALESCE(c.send_bad_since, now()) END,
    send_bad_at    = COALESCE(EXCLUDED.send_bad_at, c.send_bad_at),
    send_error     = p_error
$$;
-- +goose StatementEnd

-- Something came in by it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_channel_came(p_channel text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO channel_health AS c (channel, came_at) VALUES (p_channel, now()) ON CONFLICT (channel) DO UPDATE SET came_at = now()
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_channels()
RETURNS TABLE (channel text, at timestamptz, checked_at timestamptz, check_ok_at timestamptz, check_fails int, check_bad_since timestamptz, check_error text,
               note text, balance float8, currency text, balance_low boolean, sent_ok_at timestamptz, send_fails int, send_bad_since timestamptz,
               send_bad_at timestamptz, send_error text, came_at timestamptz, off_at timestamptz, off_by text, off_why text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.channel, now(), c.checked_at, c.check_ok_at, c.check_fails, c.check_bad_since, c.check_error, c.note, c.balance::float8, c.currency, c.balance_low,
         c.sent_ok_at, c.send_fails, c.send_bad_since, c.send_bad_at, c.send_error, c.came_at, c.off_at, c.off_by, c.off_why
    FROM channel_health c ORDER BY c.channel
$$;
-- +goose StatementEnd

-- Staff say that one was taken off the server on purpose: one not asked for
-- p_gone. True when it was marked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_channel_off(p_channel text, p_gone interval, p_by text, p_why text)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE channel_health c SET off_at = now(), off_by = p_by, off_why = p_why
   WHERE c.channel = p_channel AND c.off_at IS NULL AND c.checked_at <= now() - p_gone;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- How Meta sees a business's own number, asked every hour.
ALTER TABLE whatsapp_numbers
  ADD COLUMN checked_at  timestamptz,
  ADD COLUMN check_ok_at timestamptz,
  ADD COLUMN check_error text CHECK (length(check_error) <= 300),
  ADD COLUMN quality     text CHECK (length(quality) <= 40),
  ADD COLUMN meta_status text CHECK (length(meta_status) <= 40);

-- An own number staff switched off: neither the business connects one, nor
-- anyone that number, until it is lifted.
CREATE TABLE whatsapp_number_stops (
  tenant_id       uuid PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
  phone_number_id text NOT NULL,
  display_number  text NOT NULL,
  reason          text NOT NULL CHECK (length(reason) BETWEEN 1 AND 1000),
  stopped_by      text NOT NULL,
  stopped_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE whatsapp_number_stops ENABLE ROW LEVEL SECURITY;
ALTER TABLE whatsapp_number_stops FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON whatsapp_number_stops TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON whatsapp_number_stops TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY closing ON whatsapp_number_stops TO taskiem_closing USING (true);
REVOKE ALL ON whatsapp_number_stops FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON whatsapp_number_stops TO taskiem_dispatch;
GRANT SELECT, DELETE ON whatsapp_number_stops TO taskiem_closing;
GRANT UPDATE (status, updated_at) ON whatsapp_numbers TO taskiem_dispatch;
CREATE POLICY dispatch_read ON whatsapp_template_usage FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, month, sent) ON whatsapp_template_usage TO taskiem_dispatch;

-- Whether staff stopped this business's own number, or this number.
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_number_stopped(p_tenant uuid, p_phone_number_id text, p_display text)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM whatsapp_number_stops s
                  WHERE s.tenant_id = p_tenant OR s.phone_number_id = p_phone_number_id OR s.display_number = p_display)
$$;
-- +goose StatementEnd

-- Businesses' own numbers, and those stopped whose business has since
-- disconnected them.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_wa_numbers()
RETURNS TABLE (tenant_id uuid, name text, number text, own_app boolean, connected_at timestamptz, checked_at timestamptz, check_ok_at timestamptz,
               check_error text, quality text, meta_status text, approved int, templates int, sent bigint,
               stopped_at timestamptz, stopped_by text, stop_reason text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.name, COALESCE(n.display_number, s.display_number), COALESCE(n.own_app, false), n.created_at, n.checked_at, n.check_ok_at,
         n.check_error, n.quality, n.meta_status,
         (SELECT count(*) FROM whatsapp_templates w WHERE w.tenant_id = t.id AND w.waba_id = n.waba_id AND w.status = 'approved')::int,
         (SELECT count(*) FROM whatsapp_templates w WHERE w.tenant_id = t.id AND w.waba_id = n.waba_id)::int,
         COALESCE((SELECT sum(u.sent) FROM whatsapp_template_usage u WHERE u.tenant_id = t.id AND u.month = date_trunc('month', now())::date), 0)::bigint,
         s.stopped_at, s.stopped_by, s.reason
    FROM whatsapp_numbers n FULL JOIN whatsapp_number_stops s ON s.tenant_id = n.tenant_id
    JOIN tenants t ON t.id = COALESCE(n.tenant_id, s.tenant_id)
   ORDER BY (s.stopped_at IS NOT NULL) DESC, (n.check_error IS NOT NULL) DESC, t.name
$$;
-- +goose StatementEnd

-- Switches a business's own number off, at once. Null when it has none on.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_wa_number_stop(p_tenant uuid, p_reason text, p_by text)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n record;
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE whatsapp_numbers w SET status = 'disabled', updated_at = now() WHERE w.tenant_id = p_tenant AND w.status = 'active'
    RETURNING w.phone_number_id, w.display_number INTO n;
  IF NOT FOUND THEN RETURN NULL; END IF;
  INSERT INTO whatsapp_number_stops (tenant_id, phone_number_id, display_number, reason, stopped_by)
    VALUES (p_tenant, n.phone_number_id, n.display_number, p_reason, p_by) ON CONFLICT (tenant_id) DO NOTHING;
  RETURN n.display_number;
END $$;
-- +goose StatementEnd

-- Lifts it: the number works again, if it is still connected. Null when it
-- was not stopped.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_wa_number_start(p_tenant uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n record;
BEGIN
  PERFORM taskiem_platform_check();
  DELETE FROM whatsapp_number_stops s WHERE s.tenant_id = p_tenant RETURNING s.phone_number_id, s.display_number INTO n;
  IF NOT FOUND THEN RETURN NULL; END IF;
  UPDATE whatsapp_numbers w SET status = 'active', updated_at = now()
   WHERE w.tenant_id = p_tenant AND w.phone_number_id = n.phone_number_id AND w.status = 'disabled';
  RETURN n.display_number;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_channel_checked(text, text, text, numeric, text, boolean)', 'taskiem_channel_sent(text, text)', 'taskiem_channel_came(text)',
    'taskiem_ops_channels()', 'taskiem_ops_channel_off(text, interval, text, text)', 'taskiem_wa_number_stopped(uuid, text, text)', 'taskiem_ops_wa_numbers()',
    'taskiem_ops_wa_number_stop(uuid, text, text)', 'taskiem_ops_wa_number_start(uuid)', 'taskiem_mail_in_checked(text)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO %s', f, CASE WHEN f LIKE 'taskiem_mail_in%' THEN 'taskiem_public' ELSE 'taskiem_app' END);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_wa_number_start(uuid);
DROP FUNCTION taskiem_ops_wa_number_stop(uuid, text, text);
DROP FUNCTION taskiem_ops_wa_numbers();
DROP FUNCTION taskiem_wa_number_stopped(uuid, text, text);
DROP FUNCTION taskiem_ops_channel_off(text, interval, text, text);
DROP FUNCTION taskiem_ops_channels();
DROP FUNCTION taskiem_channel_came(text);
DROP FUNCTION taskiem_channel_sent(text, text);
DROP FUNCTION taskiem_mail_in_checked(text);
DROP FUNCTION taskiem_channel_checked(text, text, text, numeric, text, boolean);
REVOKE SELECT (tenant_id, month, sent) ON whatsapp_template_usage FROM taskiem_dispatch;
DROP POLICY dispatch_read ON whatsapp_template_usage;
REVOKE UPDATE (status, updated_at) ON whatsapp_numbers FROM taskiem_dispatch;
DROP TABLE whatsapp_number_stops;
ALTER TABLE whatsapp_numbers DROP COLUMN checked_at, DROP COLUMN check_ok_at, DROP COLUMN check_error, DROP COLUMN quality, DROP COLUMN meta_status;
DROP TABLE channel_health;
