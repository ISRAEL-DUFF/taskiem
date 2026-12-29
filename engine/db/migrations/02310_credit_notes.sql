-- Credit on an invoice that was paid, credit notes, and the emails about a
-- plan as staff see them (docs/operator-console.md#credit-notes, decision
-- 0094).
-- +goose Up
CREATE TABLE billing_credits (
  id             uuid PRIMARY KEY,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  invoice_id     uuid NOT NULL REFERENCES invoices(id),
  -- next: taken off the next invoice, before its VAT, so it has no VAT of
  -- its own. note: a credit note, with the invoice's VAT, sent back as money.
  way            text NOT NULL CHECK (way IN ('next', 'note')),
  number         text UNIQUE,
  line           int CHECK (line >= 0),   -- the invoice's line it is for, from 0
  description    text NOT NULL,
  subtotal_kobo  bigint NOT NULL CHECK (subtotal_kobo > 0),
  vat_rate_bp    int NOT NULL,
  vat_kobo       bigint NOT NULL CHECK (vat_kobo >= 0),
  total_kobo     bigint NOT NULL CHECK (total_kobo = subtotal_kobo + vat_kobo),
  bill_to        jsonb NOT NULL,
  issuer         jsonb,
  reason         text NOT NULL,
  asked_by       text NOT NULL,
  approved_by    text NOT NULL,
  issued_at      timestamptz NOT NULL,
  CHECK ((way = 'note') = (number IS NOT NULL)),
  CHECK (way = 'note' OR vat_kobo = 0)
);
CREATE INDEX billing_credits_invoice ON billing_credits (invoice_id);
CREATE INDEX billing_credits_tenant ON billing_credits (tenant_id, issued_at DESC);
CREATE INDEX billing_credits_issued ON billing_credits (issued_at);
ALTER TABLE billing_credits ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing_credits FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON billing_credits TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY revenue ON billing_credits FOR SELECT TO taskiem_revenue USING (true);
REVOKE ALL ON billing_credits FROM PUBLIC;
-- Written once: nobody may change or delete one.
GRANT SELECT, INSERT ON billing_credits TO taskiem_app;
GRANT SELECT (id, tenant_id, invoice_id, way, number, line, description, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, issued_at) ON billing_credits TO taskiem_revenue;

-- Credit notes are numbered as invoices are: one after the other, with no
-- gap, each year (in Lagos) from 1.
CREATE TABLE billing_note_counters (
  year  int PRIMARY KEY,
  last  bigint NOT NULL
);
ALTER TABLE billing_note_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing_note_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY none ON billing_note_counters TO taskiem_app USING (false);
CREATE POLICY revenue ON billing_note_counters TO taskiem_revenue USING (true) WITH CHECK (true);
REVOKE ALL ON billing_note_counters FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON billing_note_counters TO taskiem_revenue;

-- +goose StatementBegin
CREATE FUNCTION taskiem_next_credit_note_number(p_prefix text, p_at timestamptz) RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_year int := extract(year FROM p_at AT TIME ZONE 'Africa/Lagos')::int;
  v_n bigint;
BEGIN
  PERFORM taskiem_platform_check();
  IF p_prefix !~ '^[A-Z][A-Z0-9]{1,9}$' THEN
    RAISE EXCEPTION 'invoice prefix %: 2-10 capital letters or digits', p_prefix USING ERRCODE = '22023';
  END IF;
  INSERT INTO billing_note_counters (year, last) VALUES (v_year, 1)
    ON CONFLICT (year) DO UPDATE SET last = billing_note_counters.last + 1
    RETURNING last INTO v_n;
  RETURN p_prefix || '-CN-' || v_year || '-' || lpad(v_n::text, 6, '0');
END $$;
-- +goose StatementEnd

-- An invoice uses of its payment what it asks for, less its credit notes.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_billing_back(p_payment uuid) RETURNS TABLE (paid bigint, applied bigint, refunded bigint, owed bigint)
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT x.paid, x.applied, x.refunded, GREATEST(x.paid - x.applied - x.refunded, 0)
    FROM (SELECT CASE p.status WHEN 'success' THEN COALESCE(p.paid_kobo, p.amount_kobo) WHEN 'mismatch' THEN COALESCE(p.paid_kobo, 0) ELSE 0 END AS paid,
                 CASE WHEN p.status = 'success' AND i.paid_reference = p.reference
                      THEN i.total_kobo - COALESCE((SELECT sum(c.total_kobo) FROM billing_credits c WHERE c.invoice_id = i.id AND c.way = 'note'), 0)::bigint ELSE 0 END AS applied,
                 COALESCE((SELECT sum(r.amount_kobo) FROM billing_refunds r WHERE r.payment_id = p.id AND r.state <> 'failed'), 0)::bigint AS refunded
            FROM billing_payments p JOIN invoices i ON i.id = p.invoice_id WHERE p.id = p_payment) x
$$;
-- +goose StatementEnd

-- Two more ways to look: with extra use, and with credit. A credit note's
-- number finds its invoice.
GRANT SELECT (lines) ON invoices TO taskiem_revenue;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_invoices(p_state text, p_from timestamptz, p_to timestamptz, p_number text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, tenant_id uuid, name text, number text, kind text, plan text, status text, begun boolean, total_kobo bigint, vat_kobo bigint,
               issued_at timestamptz, due_at timestamptz, paid_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT i.id, i.tenant_id, t.name, i.number, i.kind, p.name, i.status, i.status = 'open' AND i.meta ? 'credit_left_kobo', i.total_kobo, i.vat_kobo,
         i.issued_at, i.due_at, i.paid_at
    FROM invoices i JOIN tenants t ON t.id = i.tenant_id JOIN plans p ON p.id = i.plan_id
   WHERE (p_from IS NULL OR i.issued_at >= p_from) AND (p_to IS NULL OR i.issued_at < p_to)
     AND (p_number = '' OR i.number = p_number OR i.id = (SELECT c.invoice_id FROM billing_credits c WHERE c.number = p_number))
     AND CASE p_state WHEN '' THEN true
              WHEN 'owed' THEN i.status IN ('open', 'uncollectible') AND NOT i.meta ? 'credit_left_kobo'
              WHEN 'overdue' THEN i.status IN ('open', 'uncollectible') AND NOT i.meta ? 'credit_left_kobo' AND i.due_at < now()
              WHEN 'begun' THEN i.status = 'open' AND i.meta ? 'credit_left_kobo'
              WHEN 'extra' THEN i.status <> 'void' AND (i.lines @> '[{"kind": "whatsapp_overage"}]' OR i.lines @> '[{"kind": "ai_overage"}]')
              WHEN 'credited' THEN EXISTS (SELECT 1 FROM billing_credits c WHERE c.invoice_id = i.id)
              ELSE i.status = p_state END
   ORDER BY i.issued_at DESC, i.number DESC
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd

-- The emails about a plan: what each was, and to how many. Never to whom.
-- One not sent yet has its words, when it is tried next, and who it still
-- goes to; all three are cleared once it is sent, or given up.
ALTER TABLE billing_notices ADD COLUMN subject text, ADD COLUMN sent_n int, ADD COLUMN body text, ADD COLUMN send_at timestamptz,
  ADD COLUMN tries int NOT NULL DEFAULT 0, ADD COLUMN left_to text[];
GRANT UPDATE (sent_at, sent_n, body, send_at, tries, left_to) ON billing_notices TO taskiem_app;
CREATE INDEX billing_notices_sent ON billing_notices (sent_at DESC);
CREATE INDEX billing_notices_waiting ON billing_notices (send_at) WHERE send_at IS NOT NULL;
CREATE POLICY revenue ON billing_notices FOR SELECT TO taskiem_revenue USING (true);
GRANT SELECT (tenant_id, kind, ref, subject, sent_n, sent_at, send_at) ON billing_notices TO taskiem_revenue;

-- Whose emails are due to be tried again, for the billing job.
-- +goose StatementBegin
CREATE FUNCTION taskiem_billing_notices_due(p_now timestamptz, p_limit int)
RETURNS TABLE (tenant_id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT n.tenant_id FROM billing_notices n WHERE n.send_at <= p_now GROUP BY n.tenant_id ORDER BY min(n.send_at) LIMIT p_limit
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_billing_emails(p_tenant uuid, p_about text, p_limit int, p_offset int)
RETURNS TABLE (tenant_id uuid, name text, kind text, subject text, sent_n int, sent_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT n.tenant_id, t.name, n.kind, n.subject, n.sent_n, n.sent_at
    FROM billing_notices n JOIN tenants t ON t.id = n.tenant_id
   WHERE (p_tenant IS NULL OR n.tenant_id = p_tenant) AND (n.send_at IS NULL OR n.sent_n > 0)
     AND CASE p_about WHEN 'reminders' THEN n.kind IN ('past_due', 'degraded', 'orders_soon', 'reminder')
              WHEN 'papers' THEN n.kind IN ('invoice_copy', 'credit_note')
              WHEN 'nobody' THEN n.sent_n = 0
              ELSE true END
   ORDER BY n.sent_at DESC, n.tenant_id, n.kind, n.ref
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_next_credit_note_number(text, timestamptz)', 'taskiem_ops_billing_emails(uuid, text, int, int)',
    'taskiem_billing_notices_due(timestamptz, int)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_revenue', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_billing_emails(uuid, text, int, int);
DROP POLICY revenue ON billing_notices;
REVOKE ALL ON billing_notices FROM taskiem_revenue;
DROP FUNCTION taskiem_billing_notices_due(timestamptz, int);
DROP INDEX billing_notices_waiting;
DROP INDEX billing_notices_sent;
REVOKE UPDATE (sent_at, sent_n, body, send_at, tries, left_to) ON billing_notices FROM taskiem_app;
ALTER TABLE billing_notices DROP COLUMN subject, DROP COLUMN sent_n, DROP COLUMN body, DROP COLUMN send_at, DROP COLUMN tries, DROP COLUMN left_to;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_invoices(p_state text, p_from timestamptz, p_to timestamptz, p_number text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, tenant_id uuid, name text, number text, kind text, plan text, status text, begun boolean, total_kobo bigint, vat_kobo bigint,
               issued_at timestamptz, due_at timestamptz, paid_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT i.id, i.tenant_id, t.name, i.number, i.kind, p.name, i.status, i.status = 'open' AND i.meta ? 'credit_left_kobo', i.total_kobo, i.vat_kobo,
         i.issued_at, i.due_at, i.paid_at
    FROM invoices i JOIN tenants t ON t.id = i.tenant_id JOIN plans p ON p.id = i.plan_id
   WHERE (p_from IS NULL OR i.issued_at >= p_from) AND (p_to IS NULL OR i.issued_at < p_to) AND (p_number = '' OR i.number = p_number)
     AND CASE p_state WHEN '' THEN true
              WHEN 'owed' THEN i.status IN ('open', 'uncollectible') AND NOT i.meta ? 'credit_left_kobo'
              WHEN 'overdue' THEN i.status IN ('open', 'uncollectible') AND NOT i.meta ? 'credit_left_kobo' AND i.due_at < now()
              WHEN 'begun' THEN i.status = 'open' AND i.meta ? 'credit_left_kobo'
              ELSE i.status = p_state END
   ORDER BY i.issued_at DESC, i.number DESC
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd
REVOKE SELECT (lines) ON invoices FROM taskiem_revenue;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_billing_back(p_payment uuid) RETURNS TABLE (paid bigint, applied bigint, refunded bigint, owed bigint)
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT x.paid, x.applied, x.refunded, GREATEST(x.paid - x.applied - x.refunded, 0)
    FROM (SELECT CASE p.status WHEN 'success' THEN COALESCE(p.paid_kobo, p.amount_kobo) WHEN 'mismatch' THEN COALESCE(p.paid_kobo, 0) ELSE 0 END AS paid,
                 CASE WHEN p.status = 'success' AND i.paid_reference = p.reference THEN i.total_kobo ELSE 0 END AS applied,
                 COALESCE((SELECT sum(r.amount_kobo) FROM billing_refunds r WHERE r.payment_id = p.id AND r.state <> 'failed'), 0)::bigint AS refunded
            FROM billing_payments p JOIN invoices i ON i.id = p.invoice_id WHERE p.id = p_payment) x
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_next_credit_note_number(text, timestamptz);
DROP TABLE billing_note_counters;
DROP TABLE billing_credits;
