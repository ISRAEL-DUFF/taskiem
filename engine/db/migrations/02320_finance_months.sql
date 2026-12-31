-- A month of what Taskiem invoiced and was paid, with its VAT, for the
-- accountant (docs/operator-console.md#month-end, decision 0095).
-- +goose Up
-- When an invoice was cancelled: a month that ended does not change when
-- one of its invoices is cancelled later, the later month does.
ALTER TABLE invoices ADD COLUMN voided_at timestamptz;
ALTER TABLE invoices NO FORCE ROW LEVEL SECURITY;
-- Nobody wrote down when those before now were: taken out of their own month.
UPDATE invoices SET voided_at = issued_at WHERE status = 'void';
ALTER TABLE invoices FORCE ROW LEVEL SECURITY;
CREATE INDEX invoices_voided ON invoices (voided_at) WHERE voided_at IS NOT NULL;
CREATE INDEX invoices_paid ON invoices (paid_at) WHERE paid_at IS NOT NULL;
-- +goose StatementBegin
CREATE FUNCTION taskiem_invoice_voided() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  NEW.voided_at := CASE WHEN NEW.status <> 'void' THEN NULL WHEN OLD.status = 'void' THEN OLD.voided_at ELSE now() END;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER invoices_voided_at BEFORE UPDATE ON invoices FOR EACH ROW EXECUTE FUNCTION taskiem_invoice_voided();
GRANT SELECT (vat_rate_bp, voided_at) ON invoices TO taskiem_revenue;

-- What counts in a period, each with its sign: invoices, those cancelled,
-- and credit notes. By 'issued', an invoice counts when it is issued, and
-- one a business only began to pay (credit_left_kobo) once it is paid; by
-- 'paid', when it is paid.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_sales(p_from timestamptz, p_to timestamptz, p_by text)
RETURNS TABLE (what text, at timestamptz, number text, of_invoice text, tenant_id uuid, name text, plan text, billing_interval text, issued_at timestamptz, paid_at timestamptz,
               plan_kobo bigint, extra_kobo bigint, credit_kobo bigint, subtotal_kobo bigint, vat_rate_bp int, vat_kobo bigint, total_kobo bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_by NOT IN ('issued', 'paid') THEN
    RAISE EXCEPTION 'sales are by issued or paid' USING ERRCODE = '22023';
  END IF;
  RETURN QUERY
  WITH counted AS (
    SELECT 'invoice'::text AS what, CASE WHEN p_by = 'paid' OR i.meta ? 'credit_left_kobo' THEN i.paid_at ELSE i.issued_at END AS at, 1 AS sign, i.id
      FROM invoices i
     WHERE i.issued_at >= p_from AND i.issued_at < p_to OR i.paid_at >= p_from AND i.paid_at < p_to
    UNION ALL
    SELECT 'cancelled', i.voided_at, -1, i.id FROM invoices i
     WHERE p_by = 'issued' AND i.voided_at >= p_from AND i.voided_at < p_to AND NOT i.meta ? 'credit_left_kobo')
  SELECT c.what, c.at, i.number, NULL::text, i.tenant_id, t.name, p.name, i.billing_interval, i.issued_at, i.paid_at,
         c.sign * l.plan, c.sign * l.extra, c.sign * l.credit, c.sign * i.subtotal_kobo, i.vat_rate_bp, c.sign * i.vat_kobo, c.sign * i.total_kobo
    FROM counted c JOIN invoices i ON i.id = c.id JOIN tenants t ON t.id = i.tenant_id JOIN plans p ON p.id = i.plan_id
    CROSS JOIN LATERAL (
      SELECT COALESCE(sum((x->>'amount_kobo')::bigint) FILTER (WHERE x->>'kind' NOT IN ('whatsapp_overage', 'ai_overage') AND (x->>'amount_kobo')::bigint > 0), 0)::bigint AS plan,
             COALESCE(sum((x->>'amount_kobo')::bigint) FILTER (WHERE x->>'kind' IN ('whatsapp_overage', 'ai_overage')), 0)::bigint AS extra,
             COALESCE(sum((x->>'amount_kobo')::bigint) FILTER (WHERE (x->>'amount_kobo')::bigint < 0), 0)::bigint AS credit
        FROM jsonb_array_elements(i.lines) x) l
   WHERE c.at >= p_from AND c.at < p_to
  UNION ALL
  SELECT 'credit_note', n.issued_at, n.number, i.number, n.tenant_id, t.name, p.name, i.billing_interval, i.issued_at, i.paid_at,
         0::bigint, 0::bigint, -n.subtotal_kobo, -n.subtotal_kobo, n.vat_rate_bp, -n.vat_kobo, -n.total_kobo
    FROM billing_credits n JOIN invoices i ON i.id = n.invoice_id JOIN tenants t ON t.id = n.tenant_id JOIN plans p ON p.id = i.plan_id
   WHERE n.way = 'note' AND n.issued_at >= p_from AND n.issued_at < p_to
  ORDER BY 2, 3, 1;
END $$;
-- +goose StatementEnd

-- What came in from businesses, and what went back to them, each with its
-- sign, before what the payment company keeps. A refund counts once it is
-- known to have gone.
CREATE INDEX billing_payments_verified ON billing_payments (verified_at) WHERE status IN ('success', 'mismatch');
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_takings(p_from timestamptz, p_to timestamptz)
RETURNS TABLE (what text, at timestamptz, tenant_id uuid, name text, invoice text, provider text, reference text, way text, currency text, amount_kobo bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT 'payment'::text, p.verified_at, p.tenant_id, t.name, i.number, p.provider, p.reference, COALESCE(p.channel, p.method), COALESCE(p.paid_currency, 'NGN'), COALESCE(p.paid_kobo, p.amount_kobo)
    FROM billing_payments p JOIN invoices i ON i.id = p.invoice_id JOIN tenants t ON t.id = p.tenant_id
   WHERE p.status IN ('success', 'mismatch') AND p.verified_at >= p_from AND p.verified_at < p_to
  UNION ALL
  SELECT 'refund', r.ended_at, r.tenant_id, t.name, i.number, p.provider, p.reference, r.way, r.currency, -r.amount_kobo
    FROM billing_refunds r JOIN billing_payments p ON p.id = r.payment_id JOIN invoices i ON i.id = p.invoice_id JOIN tenants t ON t.id = r.tenant_id
   WHERE r.state = 'done' AND r.ended_at >= p_from AND r.ended_at < p_to
  ORDER BY 2, 7, 1;
END $$;
-- +goose StatementEnd

-- The months Finance has closed, each with its figures as they were. The
-- last of a month is the one that stands.
CREATE TABLE billing_month_closings (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  month      date NOT NULL CHECK (extract(day FROM month) = 1),
  figures    jsonb NOT NULL,
  note       text NOT NULL,
  closed_by  text NOT NULL,
  closed_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX billing_month_closings_month ON billing_month_closings (month, id DESC);
ALTER TABLE billing_month_closings ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing_month_closings FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON billing_month_closings TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY revenue ON billing_month_closings TO taskiem_revenue USING (true) WITH CHECK (true);
REVOKE ALL ON billing_month_closings FROM PUBLIC;
GRANT SELECT, INSERT ON billing_month_closings TO taskiem_revenue;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_month_closings(p_month date) RETURNS TABLE (month date, figures jsonb, note text, closed_by text, closed_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT m.month, m.figures, m.note, m.closed_by, m.closed_at FROM billing_month_closings m WHERE m.month = p_month ORDER BY m.id DESC LIMIT 20;
END $$;
-- +goose StatementEnd

-- One at a time for a month: who comes second sees the first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_month_lock(p_month date) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  PERFORM pg_advisory_xact_lock(hashtextextended('finance_month/' || p_month, 0));
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_month_close(p_month date, p_figures jsonb, p_note text, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF now() < (p_month + interval '1 month') AT TIME ZONE 'Africa/Lagos' THEN
    RAISE EXCEPTION 'the month has not ended' USING ERRCODE = '22023';
  END IF;
  INSERT INTO billing_month_closings (month, figures, note, closed_by) VALUES (p_month, p_figures, p_note, p_by);
END $$;
-- +goose StatementEnd

-- The last three months that ended, had something in them, and are not closed.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_months_open() RETURNS TABLE (month date, ended_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT m.first, m.till FROM (
    SELECT (date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') - make_interval(months => k))::date AS first,
           (date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') - make_interval(months => k)) AT TIME ZONE 'Africa/Lagos' AS since,
           (date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') - make_interval(months => k - 1)) AT TIME ZONE 'Africa/Lagos' AS till
      FROM generate_series(1, 3) k) m
   WHERE NOT EXISTS (SELECT 1 FROM billing_month_closings c WHERE c.month = m.first)
     AND (EXISTS (SELECT 1 FROM taskiem_ops_sales(m.since, m.till, 'issued')) OR EXISTS (SELECT 1 FROM taskiem_ops_takings(m.since, m.till)));
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_sales(timestamptz, timestamptz, text)', 'taskiem_ops_takings(timestamptz, timestamptz)', 'taskiem_ops_month_closings(date)',
                           'taskiem_ops_month_lock(date)', 'taskiem_ops_month_close(date, jsonb, text, text)', 'taskiem_ops_months_open()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_revenue', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_months_open();
DROP FUNCTION taskiem_ops_month_close(date, jsonb, text, text);
DROP FUNCTION taskiem_ops_month_lock(date);
DROP FUNCTION taskiem_ops_month_closings(date);
DROP TABLE billing_month_closings;
DROP FUNCTION taskiem_ops_takings(timestamptz, timestamptz);
DROP INDEX billing_payments_verified;
DROP FUNCTION taskiem_ops_sales(timestamptz, timestamptz, text);
REVOKE SELECT (vat_rate_bp, voided_at) ON invoices FROM taskiem_revenue;
DROP TRIGGER invoices_voided_at ON invoices;
DROP FUNCTION taskiem_invoice_voided();
DROP INDEX invoices_paid;
DROP INDEX invoices_voided;
ALTER TABLE invoices DROP COLUMN voided_at;
