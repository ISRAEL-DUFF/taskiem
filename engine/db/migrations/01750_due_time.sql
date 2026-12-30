-- A time of day for when a debt or an invoice is due (docs/invoices.md):
-- due_time beside due_on, Lagos time; null, the end of that day, as
-- before. The business's credit terms take one too (credit_time), and the
-- same day (credit_days 0). A debt with a time is overdue from that time;
-- reminders still count whole days from the day.

-- +goose Up
ALTER TABLE customer_invoices ADD COLUMN due_time time CHECK (due_time IS NULL OR due_on IS NOT NULL);
GRANT UPDATE (due_time) ON customer_invoices TO taskiem_app;
ALTER TABLE customer_invoice_settings ADD COLUMN credit_time time CHECK (credit_time IS NULL OR credit_days IS NOT NULL);
ALTER TABLE customer_invoice_settings DROP CONSTRAINT customer_invoice_settings_credit_days_check;
ALTER TABLE customer_invoice_settings ADD CONSTRAINT customer_invoice_settings_credit_days_check CHECK (credit_days BETWEEN 0 AND 365);
ALTER TABLE bills ADD COLUMN due_time time;
GRANT SELECT (due_time) ON bills TO taskiem_dispatch;

-- Overdue from its time, or from the end of its day ('24:00' is the next
-- day's midnight).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoice_status() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  paid bigint;
  n_old int;
  amended boolean := false;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF OLD.voided_at IS NOT NULL AND (NEW.voided_at IS DISTINCT FROM OLD.voided_at OR NEW.sent_at IS DISTINCT FROM OLD.sent_at
        OR NEW.lines IS DISTINCT FROM OLD.lines) THEN
      RAISE EXCEPTION 'invoice % is void', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND NEW.sent_at IS NULL THEN
      RAISE EXCEPTION 'invoice % was sent', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.recorded_at IS NOT NULL AND NEW.recorded_at IS DISTINCT FROM OLD.recorded_at THEN
      RAISE EXCEPTION 'invoice % was recorded', OLD.number USING ERRCODE = '23514';
    END IF;
    -- What was sent to the customer is not changed afterwards, but
    -- amended: lines added at the end, each a recorded amendment.
    IF OLD.sent_at IS NOT NULL AND (NEW.customer IS DISTINCT FROM OLD.customer OR NEW.currency IS DISTINCT FROM OLD.currency) THEN
      RAISE EXCEPTION 'invoice % was sent and cannot be changed; void it and send another', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND (NEW.lines IS DISTINCT FROM OLD.lines OR NEW.total_kobo IS DISTINCT FROM OLD.total_kobo) THEN
      n_old := jsonb_array_length(OLD.lines);
      IF jsonb_array_length(NEW.lines) <= n_old
         OR COALESCE((SELECT jsonb_agg(x.e ORDER BY x.i) FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i <= n_old), '[]'::jsonb) IS DISTINCT FROM OLD.lines THEN
        RAISE EXCEPTION 'invoice % was sent and cannot be changed; amend it', OLD.number USING ERRCODE = '23514';
      END IF;
      IF EXISTS (SELECT 1 FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i > n_old AND NOT EXISTS (
            SELECT 1 FROM customer_invoice_amendments a WHERE a.invoice_id = NEW.id AND a.id::text = x.e->>'amendment' AND a.line = x.e))
         OR (SELECT count(*) FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment')
            <> (SELECT count(DISTINCT e->>'amendment') FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment') THEN
        RAISE EXCEPTION 'invoice % changes only by a recorded amendment, once', OLD.number USING ERRCODE = '23514';
      END IF;
      NEW.total_kobo := (SELECT COALESCE(sum((e->>'quantity')::bigint * (e->>'unit_kobo')::bigint), 0) FROM jsonb_array_elements(NEW.lines) e);
      amended := true;
    END IF;
  END IF;
  SELECT COALESCE(sum(p.amount_kobo), 0) INTO paid FROM customer_invoice_payments p
   WHERE p.invoice_id = NEW.id AND p.undoes IS NULL
     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id);
  IF amended AND NEW.total_kobo < paid THEN
    RAISE EXCEPTION 'invoice %: the total cannot go below what was paid', OLD.number USING ERRCODE = '23514';
  END IF;
  NEW.paid_kobo := paid;
  IF paid >= NEW.total_kobo AND NEW.paid_at IS NULL THEN
    NEW.paid_at := now();
  ELSIF paid < NEW.total_kobo THEN
    NEW.paid_at := NULL;
  END IF;
  NEW.status := CASE
    WHEN NEW.voided_at IS NOT NULL THEN 'void'
    WHEN paid >= NEW.total_kobo THEN 'paid'
    WHEN NEW.sent_at IS NULL AND NEW.recorded_at IS NULL THEN 'draft'
    WHEN NEW.due_on IS NOT NULL AND NEW.due_on + COALESCE(NEW.due_time, '24:00') <= (now() AT TIME ZONE 'Africa/Lagos') THEN 'overdue'
    WHEN paid > 0 THEN 'part_paid'
    WHEN NEW.sent_at IS NULL THEN 'recorded'
    ELSE 'sent' END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoices_overdue()
RETURNS TABLE (tenant_id uuid, id uuid, number text)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE customer_invoices i SET updated_at = now()
   WHERE i.status IN ('recorded', 'sent', 'part_paid') AND i.due_on <= (now() AT TIME ZONE 'Africa/Lagos')::date
     AND i.due_on + COALESCE(i.due_time, '24:00') <= (now() AT TIME ZONE 'Africa/Lagos')
  RETURNING i.tenant_id, i.id, i.number
$$;
-- +goose StatementEnd

-- The invoice's page and the customer's page show the time.
DROP FUNCTION taskiem_public_customer_invoice(bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_customer_invoice(p_token_hash bytea)
RETURNS TABLE (tenant_id uuid, number text, status text, lines jsonb, total_kobo bigint, paid_kobo bigint, currency text, due_on date, note text, sent_at timestamptz, due_time time)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.tenant_id, i.number, i.status, i.lines, i.total_kobo, i.paid_kobo, i.currency, i.due_on, i.note, i.sent_at, i.due_time
    FROM customer_invoices i JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.page_token_hash = p_token_hash AND (i.sent_at IS NOT NULL OR i.recorded_at IS NOT NULL)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_customer_invoice(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_customer_invoice(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_customer_invoice(bytea) TO taskiem_public;
DROP FUNCTION taskiem_public_customer_link(bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_customer_link(p_token_hash bytea)
RETURNS TABLE (tenant_id uuid, number text, status text, lines jsonb, total_kobo bigint, paid_kobo bigint, due_on date, due_time time)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.tenant_id, i.number, i.status, i.lines, i.total_kobo, i.paid_kobo, i.due_on, i.due_time
    FROM invoice_customer_links l
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active'
    JOIN customer_invoices i ON i.tenant_id = l.tenant_id AND i.customer_id = l.customer_id
   WHERE l.page_token_hash = p_token_hash AND i.status IN ('recorded', 'sent', 'part_paid', 'overdue')
   ORDER BY COALESCE(i.due_on, (COALESCE(i.sent_at, i.recorded_at) AT TIME ZONE 'Africa/Lagos')::date), COALESCE(i.sent_at, i.recorded_at), i.number
   LIMIT 50
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_customer_link(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_customer_link(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_customer_link(bytea) TO taskiem_public;

-- A linked business's bill follows its invoice's time.
DROP TRIGGER customer_invoice_link_mirror_change ON customer_invoices;
CREATE TRIGGER customer_invoice_link_mirror_change AFTER UPDATE ON customer_invoices
  FOR EACH ROW WHEN (NEW.customer_key LIKE 'link:%' AND NEW.sent_at IS NOT NULL AND (
    OLD.number IS DISTINCT FROM NEW.number OR OLD.lines IS DISTINCT FROM NEW.lines OR OLD.total_kobo IS DISTINCT FROM NEW.total_kobo
    OR OLD.paid_kobo IS DISTINCT FROM NEW.paid_kobo OR OLD.due_on IS DISTINCT FROM NEW.due_on OR OLD.due_time IS DISTINCT FROM NEW.due_time OR OLD.voided_at IS DISTINCT FROM NEW.voided_at
    OR OLD.disputed IS DISTINCT FROM NEW.disputed OR OLD.allow_part_payments IS DISTINCT FROM NEW.allow_part_payments
    OR OLD.sent_at IS DISTINCT FROM NEW.sent_at OR OLD.customer_key IS DISTINCT FROM NEW.customer_key))
  EXECUTE FUNCTION taskiem_link_mirror_note();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_reconcile() RETURNS int
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_n int;
BEGIN
  WITH sides AS (
    SELECT l.id AS link, l.answered_at, s.seller, s.buyer FROM business_links l
      CROSS JOIN LATERAL (VALUES (l.a_tenant, l.b_tenant), (l.b_tenant, l.a_tenant)) s(seller, buyer)
     WHERE l.status = 'active'
  ), wrong AS (
    SELECT i.tenant_id, i.id FROM sides x
      JOIN customer_invoices i ON i.tenant_id = x.seller AND i.customer_key = 'link:' || x.buyer::text AND i.sent_at IS NOT NULL
      LEFT JOIN bills b ON b.tenant_id = x.buyer AND b.link_id = x.link AND b.source_id = i.id
     WHERE (i.sent_at >= x.answered_at OR b.id IS NOT NULL OR (i.voided_at IS NULL AND i.paid_kobo < i.total_kobo))
       AND (b.id IS NULL OR b.reference <> i.number OR b.amount_kobo <> i.total_kobo OR b.paid_kobo <> i.paid_kobo
        OR b.due_on IS DISTINCT FROM i.due_on OR b.due_time IS DISTINCT FROM i.due_time OR b.voided <> (i.voided_at IS NOT NULL))
  ), put AS (
    INSERT INTO link_mirrors_due (tenant_id, invoice_id) SELECT tenant_id, id FROM wrong
    ON CONFLICT (tenant_id, invoice_id) DO UPDATE SET due_at = now()
    RETURNING 1
  )
  SELECT count(*) INTO v_n FROM put;
  RETURN v_n;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER customer_invoice_link_mirror_change ON customer_invoices;
CREATE TRIGGER customer_invoice_link_mirror_change AFTER UPDATE ON customer_invoices
  FOR EACH ROW WHEN (NEW.customer_key LIKE 'link:%' AND NEW.sent_at IS NOT NULL AND (
    OLD.number IS DISTINCT FROM NEW.number OR OLD.lines IS DISTINCT FROM NEW.lines OR OLD.total_kobo IS DISTINCT FROM NEW.total_kobo
    OR OLD.paid_kobo IS DISTINCT FROM NEW.paid_kobo OR OLD.due_on IS DISTINCT FROM NEW.due_on OR OLD.voided_at IS DISTINCT FROM NEW.voided_at
    OR OLD.disputed IS DISTINCT FROM NEW.disputed OR OLD.allow_part_payments IS DISTINCT FROM NEW.allow_part_payments
    OR OLD.sent_at IS DISTINCT FROM NEW.sent_at OR OLD.customer_key IS DISTINCT FROM NEW.customer_key))
  EXECUTE FUNCTION taskiem_link_mirror_note();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_reconcile() RETURNS int
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_n int;
BEGIN
  WITH sides AS (
    SELECT l.id AS link, l.answered_at, s.seller, s.buyer FROM business_links l
      CROSS JOIN LATERAL (VALUES (l.a_tenant, l.b_tenant), (l.b_tenant, l.a_tenant)) s(seller, buyer)
     WHERE l.status = 'active'
  ), wrong AS (
    SELECT i.tenant_id, i.id FROM sides x
      JOIN customer_invoices i ON i.tenant_id = x.seller AND i.customer_key = 'link:' || x.buyer::text AND i.sent_at IS NOT NULL
      LEFT JOIN bills b ON b.tenant_id = x.buyer AND b.link_id = x.link AND b.source_id = i.id
     WHERE (i.sent_at >= x.answered_at OR b.id IS NOT NULL OR (i.voided_at IS NULL AND i.paid_kobo < i.total_kobo))
       AND (b.id IS NULL OR b.reference <> i.number OR b.amount_kobo <> i.total_kobo OR b.paid_kobo <> i.paid_kobo
        OR b.due_on IS DISTINCT FROM i.due_on OR b.voided <> (i.voided_at IS NOT NULL))
  ), put AS (
    INSERT INTO link_mirrors_due (tenant_id, invoice_id) SELECT tenant_id, id FROM wrong
    ON CONFLICT (tenant_id, invoice_id) DO UPDATE SET due_at = now()
    RETURNING 1
  )
  SELECT count(*) INTO v_n FROM put;
  RETURN v_n;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_public_customer_link(bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_customer_link(p_token_hash bytea)
RETURNS TABLE (tenant_id uuid, number text, status text, lines jsonb, total_kobo bigint, paid_kobo bigint, due_on date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.tenant_id, i.number, i.status, i.lines, i.total_kobo, i.paid_kobo, i.due_on
    FROM invoice_customer_links l
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active'
    JOIN customer_invoices i ON i.tenant_id = l.tenant_id AND i.customer_id = l.customer_id
   WHERE l.page_token_hash = p_token_hash AND i.status IN ('recorded', 'sent', 'part_paid', 'overdue')
   ORDER BY COALESCE(i.due_on, (COALESCE(i.sent_at, i.recorded_at) AT TIME ZONE 'Africa/Lagos')::date), COALESCE(i.sent_at, i.recorded_at), i.number
   LIMIT 50
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_customer_link(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_customer_link(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_customer_link(bytea) TO taskiem_public;
DROP FUNCTION taskiem_public_customer_invoice(bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_customer_invoice(p_token_hash bytea)
RETURNS TABLE (tenant_id uuid, number text, status text, lines jsonb, total_kobo bigint, paid_kobo bigint, currency text, due_on date, note text, sent_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.tenant_id, i.number, i.status, i.lines, i.total_kobo, i.paid_kobo, i.currency, i.due_on, i.note, i.sent_at
    FROM customer_invoices i JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.page_token_hash = p_token_hash AND (i.sent_at IS NOT NULL OR i.recorded_at IS NOT NULL)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_customer_invoice(bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_customer_invoice(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_customer_invoice(bytea) TO taskiem_public;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoices_overdue()
RETURNS TABLE (tenant_id uuid, id uuid, number text)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE customer_invoices i SET updated_at = now()
   WHERE i.status IN ('recorded', 'sent', 'part_paid') AND i.due_on < (now() AT TIME ZONE 'Africa/Lagos')::date
  RETURNING i.tenant_id, i.id, i.number
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoice_status() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  paid bigint;
  n_old int;
  amended boolean := false;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF OLD.voided_at IS NOT NULL AND (NEW.voided_at IS DISTINCT FROM OLD.voided_at OR NEW.sent_at IS DISTINCT FROM OLD.sent_at
        OR NEW.lines IS DISTINCT FROM OLD.lines) THEN
      RAISE EXCEPTION 'invoice % is void', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND NEW.sent_at IS NULL THEN
      RAISE EXCEPTION 'invoice % was sent', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.recorded_at IS NOT NULL AND NEW.recorded_at IS DISTINCT FROM OLD.recorded_at THEN
      RAISE EXCEPTION 'invoice % was recorded', OLD.number USING ERRCODE = '23514';
    END IF;
    -- What was sent to the customer is not changed afterwards, but
    -- amended: lines added at the end, each a recorded amendment.
    IF OLD.sent_at IS NOT NULL AND (NEW.customer IS DISTINCT FROM OLD.customer OR NEW.currency IS DISTINCT FROM OLD.currency) THEN
      RAISE EXCEPTION 'invoice % was sent and cannot be changed; void it and send another', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND (NEW.lines IS DISTINCT FROM OLD.lines OR NEW.total_kobo IS DISTINCT FROM OLD.total_kobo) THEN
      n_old := jsonb_array_length(OLD.lines);
      IF jsonb_array_length(NEW.lines) <= n_old
         OR COALESCE((SELECT jsonb_agg(x.e ORDER BY x.i) FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i <= n_old), '[]'::jsonb) IS DISTINCT FROM OLD.lines THEN
        RAISE EXCEPTION 'invoice % was sent and cannot be changed; amend it', OLD.number USING ERRCODE = '23514';
      END IF;
      IF EXISTS (SELECT 1 FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i > n_old AND NOT EXISTS (
            SELECT 1 FROM customer_invoice_amendments a WHERE a.invoice_id = NEW.id AND a.id::text = x.e->>'amendment' AND a.line = x.e))
         OR (SELECT count(*) FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment')
            <> (SELECT count(DISTINCT e->>'amendment') FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment') THEN
        RAISE EXCEPTION 'invoice % changes only by a recorded amendment, once', OLD.number USING ERRCODE = '23514';
      END IF;
      NEW.total_kobo := (SELECT COALESCE(sum((e->>'quantity')::bigint * (e->>'unit_kobo')::bigint), 0) FROM jsonb_array_elements(NEW.lines) e);
      amended := true;
    END IF;
  END IF;
  SELECT COALESCE(sum(p.amount_kobo), 0) INTO paid FROM customer_invoice_payments p
   WHERE p.invoice_id = NEW.id AND p.undoes IS NULL
     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id);
  IF amended AND NEW.total_kobo < paid THEN
    RAISE EXCEPTION 'invoice %: the total cannot go below what was paid', OLD.number USING ERRCODE = '23514';
  END IF;
  NEW.paid_kobo := paid;
  IF paid >= NEW.total_kobo AND NEW.paid_at IS NULL THEN
    NEW.paid_at := now();
  ELSIF paid < NEW.total_kobo THEN
    NEW.paid_at := NULL;
  END IF;
  NEW.status := CASE
    WHEN NEW.voided_at IS NOT NULL THEN 'void'
    WHEN paid >= NEW.total_kobo THEN 'paid'
    WHEN NEW.sent_at IS NULL AND NEW.recorded_at IS NULL THEN 'draft'
    WHEN NEW.due_on IS NOT NULL AND NEW.due_on < (now() AT TIME ZONE 'Africa/Lagos')::date THEN 'overdue'
    WHEN paid > 0 THEN 'part_paid'
    WHEN NEW.sent_at IS NULL THEN 'recorded'
    ELSE 'sent' END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
ALTER TABLE bills DROP COLUMN due_time;
-- The same day has no equal before: one day.
UPDATE customer_invoice_settings SET credit_days = 1 WHERE credit_days = 0;
ALTER TABLE customer_invoice_settings DROP CONSTRAINT customer_invoice_settings_credit_days_check;
ALTER TABLE customer_invoice_settings ADD CONSTRAINT customer_invoice_settings_credit_days_check CHECK (credit_days BETWEEN 1 AND 365);
ALTER TABLE customer_invoice_settings DROP COLUMN credit_time;
ALTER TABLE customer_invoices DROP COLUMN due_time;
