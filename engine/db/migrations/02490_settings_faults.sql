-- +goose Up
-- The WhatsApp link follows a person's number: when they change their phone
-- (phoneChangeVerify) and the WhatsApp linked to them is the old number, the
-- new one, proven by its code, is linked in its place. The old number, which
-- the network may give to somebody else, is a stranger from then on, as
-- after an unlink (00389). The PIN stays: it is the person's, and only they
-- know it. 'moved', 'unlinked' (the new number is another account's
-- WhatsApp), or 'none' (no WhatsApp linked, or one that is not the old
-- phone).
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_follow_phone(p_user uuid, p_old text, p_new text)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user AND b.number = p_old;
  IF NOT FOUND THEN
    RETURN 'none';
  END IF;
  UPDATE users u SET email = 'released+' || u.id || '@phone.taskiem.invalid'
   WHERE u.id = p_user AND u.email LIKE 'owner+%@phone.taskiem.invalid';
  UPDATE whatsapp_contacts c SET current_tenant = NULL, updated_at = now() WHERE c.number IN (p_old, p_new);
  IF EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.number = p_new) THEN
    RETURN 'unlinked';
  END IF;
  INSERT INTO whatsapp_bindings (user_id, number) VALUES (p_user, p_new);
  RETURN 'moved';
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_wa_follow_phone(uuid, text, text) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_wa_follow_phone(uuid, text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_wa_follow_phone(uuid, text, text) TO taskiem_app;

-- Whether a person signed in on this device before: a code sign-in on one
-- they never used is told to them (phoneSignedIn).
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_device_known(p_user uuid, p_device bytea)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.device_hash = p_device)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_device_known(uuid, bytea) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_auth_device_known(uuid, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_device_known(uuid, bytea) TO taskiem_app;

-- A payment that arrives for an invoice closed because another was asked
-- for in its place, or because the subscription was cancelled meanwhile,
-- pays it after all (billing.paidLate): a person who opened the payment
-- page twice and paid the first one was left with no plan (00092).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_invoice_immutable() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  late boolean := TG_OP = 'UPDATE' AND OLD.status = 'void' AND NEW.status = 'paid'
    AND (OLD.closed_reason LIKE 'superseded by %' OR OLD.closed_reason = 'subscription cancelled')
    AND NEW.closed_reason = OLD.closed_reason AND NEW.paid_at IS NOT NULL AND NEW.paid_reference IS NOT NULL;
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'invoices are never deleted (void them)' USING ERRCODE = '42501';
  END IF;
  IF (NEW.id, NEW.tenant_id, NEW.number, NEW.kind, NEW.plan_id, NEW.billing_interval, NEW.period_start, NEW.period_end, NEW.currency,
      NEW.lines, NEW.subtotal_kobo, NEW.vat_rate_bp, NEW.vat_kobo, NEW.total_kobo, NEW.bill_to, NEW.meta, NEW.issued_at, NEW.due_at)
     IS DISTINCT FROM
     (OLD.id, OLD.tenant_id, OLD.number, OLD.kind, OLD.plan_id, OLD.billing_interval, OLD.period_start, OLD.period_end, OLD.currency,
      OLD.lines, OLD.subtotal_kobo, OLD.vat_rate_bp, OLD.vat_kobo, OLD.total_kobo, OLD.bill_to, OLD.meta, OLD.issued_at, OLD.due_at) THEN
    RAISE EXCEPTION 'invoice % is issued and cannot change', OLD.number USING ERRCODE = '42501';
  END IF;
  IF OLD.status <> 'open' AND NEW.status IS DISTINCT FROM OLD.status
     AND NOT (OLD.status = 'uncollectible' AND NEW.status = 'paid') AND NOT late THEN
    RAISE EXCEPTION 'invoice % is % and final', OLD.number, OLD.status USING ERRCODE = '42501';
  END IF;
  IF OLD.status IN ('paid', 'void') AND NOT late
     AND (NEW.paid_at, NEW.paid_reference, NEW.closed_reason) IS DISTINCT FROM (OLD.paid_at, OLD.paid_reference, OLD.closed_reason) THEN
    RAISE EXCEPTION 'invoice % is % and final', OLD.number, OLD.status USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- Setup alerts a person takes by email (Settings > Notifications, Setup
-- problems): queued with the alert, sent by the alerter (alerts.Emails).
CREATE TABLE alert_emails (
  alert_id      uuid NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  tenant_id     uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  attempts      int NOT NULL DEFAULT 0,
  claimed_until timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (alert_id, user_id)
);
CREATE INDEX alert_emails_due ON alert_emails (created_at);
ALTER TABLE alert_emails ENABLE ROW LEVEL SECURITY;
ALTER TABLE alert_emails FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON alert_emails TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON alert_emails TO taskiem_app;
GRANT SELECT, DELETE ON alert_emails TO taskiem_closing;
CREATE POLICY closing ON alert_emails TO taskiem_closing USING (true);
CREATE POLICY dispatch ON alert_emails TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, UPDATE, DELETE ON alert_emails TO taskiem_dispatch;
GRANT SELECT (id, title, body, link) ON alerts TO taskiem_dispatch;
CREATE POLICY dispatch_read ON alerts FOR SELECT TO taskiem_dispatch USING (true);

-- +goose StatementBegin
CREATE FUNCTION taskiem_alert_emails_claim(p_limit int)
RETURNS TABLE (alert_id uuid, user_id uuid, tenant_id uuid, email text, title text, body text, link text, attempts int)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
#variable_conflict use_column
BEGIN
  DELETE FROM alert_emails WHERE created_at < now() - interval '1 day';
  RETURN QUERY
  WITH due AS MATERIALIZED (
    SELECT e.alert_id, e.user_id FROM alert_emails e WHERE e.claimed_until IS NULL OR e.claimed_until < now()
     ORDER BY e.created_at LIMIT p_limit FOR UPDATE SKIP LOCKED
  ), taken AS (
    UPDATE alert_emails e SET claimed_until = now() + interval '5 minutes', attempts = e.attempts + 1
      FROM due WHERE e.alert_id = due.alert_id AND e.user_id = due.user_id
    RETURNING e.alert_id, e.user_id, e.tenant_id, e.attempts
  )
  SELECT t.alert_id, t.user_id, t.tenant_id, u.email, a.title, a.body, COALESCE(a.link, ''), t.attempts
    FROM taken t JOIN users u ON u.id = t.user_id AND u.status = 'active' AND u.email_verified_at IS NOT NULL
    JOIN alerts a ON a.id = t.alert_id
    JOIN memberships m ON m.user_id = t.user_id AND m.tenant_id = t.tenant_id;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_alert_emails_claim(int) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_alert_emails_claim(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_alert_emails_claim(int) TO taskiem_app;

-- A person's signed-in phones wherever they are: in any business, or on
-- their own side (You), which no business's scope reads (devices.go).
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_person_phones(p_user uuid)
RETURNS TABLE (device_id uuid, name text, platform text, signed_in_at timestamptz, last_used_at timestamptz, live boolean, token_hash bytea)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.device_id, COALESCE(s.device_name, ''), COALESCE(s.device_platform, ''), s.created_at, COALESCE(s.last_used_at, s.created_at),
         s.revoked_at IS NULL AND s.expires_at > now(), s.token_hash
    FROM sessions s WHERE s.user_id = p_user AND s.device_id IS NOT NULL
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_person_phones(uuid) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_auth_person_phones(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_person_phones(uuid) TO taskiem_app;

-- Whether a person's email is confirmed, for a mail about their sign-in.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_email_confirmed(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_email_confirmed(uuid) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_auth_email_confirmed(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_email_confirmed(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_email_confirmed(uuid);
DROP FUNCTION taskiem_auth_person_phones(uuid);
DROP FUNCTION taskiem_alert_emails_claim(int);
DROP POLICY dispatch_read ON alerts;
REVOKE SELECT (id, title, body, link) ON alerts FROM taskiem_dispatch;
DROP TABLE alert_emails;
DROP FUNCTION taskiem_auth_device_known(uuid, bytea);
DROP FUNCTION taskiem_wa_follow_phone(uuid, text, text);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_invoice_immutable() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'invoices are never deleted (void them)' USING ERRCODE = '42501';
  END IF;
  IF (NEW.id, NEW.tenant_id, NEW.number, NEW.kind, NEW.plan_id, NEW.billing_interval, NEW.period_start, NEW.period_end, NEW.currency,
      NEW.lines, NEW.subtotal_kobo, NEW.vat_rate_bp, NEW.vat_kobo, NEW.total_kobo, NEW.bill_to, NEW.meta, NEW.issued_at, NEW.due_at)
     IS DISTINCT FROM
     (OLD.id, OLD.tenant_id, OLD.number, OLD.kind, OLD.plan_id, OLD.billing_interval, OLD.period_start, OLD.period_end, OLD.currency,
      OLD.lines, OLD.subtotal_kobo, OLD.vat_rate_bp, OLD.vat_kobo, OLD.total_kobo, OLD.bill_to, OLD.meta, OLD.issued_at, OLD.due_at) THEN
    RAISE EXCEPTION 'invoice % is issued and cannot change', OLD.number USING ERRCODE = '42501';
  END IF;
  IF OLD.status <> 'open' AND NEW.status IS DISTINCT FROM OLD.status
     AND NOT (OLD.status = 'uncollectible' AND NEW.status = 'paid') THEN
    RAISE EXCEPTION 'invoice % is % and final', OLD.number, OLD.status USING ERRCODE = '42501';
  END IF;
  IF OLD.status IN ('paid', 'void') AND (NEW.paid_at, NEW.paid_reference, NEW.closed_reason) IS DISTINCT FROM (OLD.paid_at, OLD.paid_reference, OLD.closed_reason) THEN
    RAISE EXCEPTION 'invoice % is % and final', OLD.number, OLD.status USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
