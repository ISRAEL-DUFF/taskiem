-- Sending a business its money back (docs/operator-console.md#payments-to-taskiem,
-- decision 0093): what was really paid, and each refund.
-- +goose Up
-- What a payment brought, where that is not what was asked: a wrong amount.
ALTER TABLE billing_payments
  ADD COLUMN paid_kobo bigint CHECK (paid_kobo >= 0),
  ADD COLUMN paid_currency text;
-- Those before this said it in words only. Each business's rows are the
-- app's alone, so the owner lifts that to write them.
ALTER TABLE billing_payments NO FORCE ROW LEVEL SECURITY;
UPDATE billing_payments SET paid_kobo = (regexp_match(failure, '^paid (\d{1,18}) '))[1]::bigint, paid_currency = COALESCE(NULLIF((regexp_match(failure, '^paid \d+ ([A-Z]*), '))[1], ''), 'NGN')
 WHERE status = 'mismatch' AND failure ~ '^paid \d{1,18} ';
ALTER TABLE billing_payments FORCE ROW LEVEL SECURITY;

CREATE TABLE billing_refunds (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  payment_id    uuid NOT NULL REFERENCES billing_payments(id),
  amount_kobo   bigint NOT NULL CHECK (amount_kobo > 0),
  currency      text NOT NULL DEFAULT 'NGN',
  way           text NOT NULL CHECK (way IN ('provider', 'hand')),
  -- sending: decided, and asked of the payment company once (begun_at).
  -- sent: it has it. unknown: its answer was lost and it does not know the
  -- refund, so a person looks. Only failed gives the money back to be sent.
  state         text NOT NULL CHECK (state IN ('sending', 'sent', 'done', 'failed', 'unknown')),
  provider_ref  text,            -- the company's id for it
  provider_says text,            -- its word for the state, or why it refused
  reason        text NOT NULL,
  asked_by      text NOT NULL,
  approved_by   text NOT NULL,
  made_at       timestamptz NOT NULL DEFAULT now(),
  begun_at      timestamptz,
  checked_at    timestamptz,
  ended_at      timestamptz,
  ended_by      text             -- the staff who said how it ended, when the company did not
);
CREATE INDEX billing_refunds_payment ON billing_refunds (payment_id);
CREATE INDEX billing_refunds_going ON billing_refunds (made_at) WHERE state IN ('sending', 'sent');
CREATE INDEX billing_refunds_tenant ON billing_refunds (tenant_id);
ALTER TABLE billing_refunds ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing_refunds FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON billing_refunds TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY revenue ON billing_refunds FOR SELECT TO taskiem_revenue USING (true);
REVOKE ALL ON billing_refunds FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE (state, provider_ref, provider_says, begun_at, checked_at, ended_at, ended_by) ON billing_refunds TO taskiem_app;
GRANT SELECT ON billing_refunds TO taskiem_revenue;

CREATE POLICY revenue ON billing_payments FOR SELECT TO taskiem_revenue USING (true);
GRANT SELECT (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, channel, created_at, verified_at, paid_kobo, paid_currency) ON billing_payments TO taskiem_revenue;
GRANT SELECT (paid_reference) ON invoices TO taskiem_revenue;

-- What one payment brought, how much of it an invoice used, what went or is
-- going back, and what is still owed back. Read as whoever asks may.
-- +goose StatementBegin
CREATE FUNCTION taskiem_billing_back(p_payment uuid) RETURNS TABLE (paid bigint, applied bigint, refunded bigint, owed bigint)
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT x.paid, x.applied, x.refunded, GREATEST(x.paid - x.applied - x.refunded, 0)
    FROM (SELECT CASE p.status WHEN 'success' THEN COALESCE(p.paid_kobo, p.amount_kobo) WHEN 'mismatch' THEN COALESCE(p.paid_kobo, 0) ELSE 0 END AS paid,
                 CASE WHEN p.status = 'success' AND i.paid_reference = p.reference THEN i.total_kobo ELSE 0 END AS applied,
                 COALESCE((SELECT sum(r.amount_kobo) FROM billing_refunds r WHERE r.payment_id = p.id AND r.state <> 'failed'), 0)::bigint AS refunded
            FROM billing_payments p JOIN invoices i ON i.id = p.invoice_id WHERE p.id = p_payment) x
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION taskiem_billing_back(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_billing_back(uuid) TO taskiem_app, taskiem_revenue;

-- Payments to Taskiem, the newest first: back are those with money to send
-- back or on its way, which may be old.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_payments(p_state text, p_from timestamptz, p_to timestamptz, p_reference text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, tenant_id uuid, name text, invoice_id uuid, invoice text, provider text, reference text, method text, status text, asked_kobo bigint,
               paid_kobo bigint, currency text, refunded_kobo bigint, owed_kobo bigint, refund_state text, at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT p.id, p.tenant_id, t.name, p.invoice_id, i.number, p.provider, p.reference, p.method, p.status, p.amount_kobo,
         b.paid, COALESCE(p.paid_currency, 'NGN'), b.refunded, b.owed, r.state, COALESCE(p.verified_at, p.created_at)
    FROM billing_payments p JOIN tenants t ON t.id = p.tenant_id JOIN invoices i ON i.id = p.invoice_id
    CROSS JOIN LATERAL taskiem_billing_back(p.id) b
    LEFT JOIN LATERAL (SELECT x.state FROM billing_refunds x WHERE x.payment_id = p.id ORDER BY x.made_at DESC, x.id LIMIT 1) r ON true
   WHERE (p_from IS NULL OR COALESCE(p.verified_at, p.created_at) >= p_from) AND (p_to IS NULL OR COALESCE(p.verified_at, p.created_at) < p_to)
     AND (p_reference = '' OR p.reference = p_reference)
     AND CASE p_state WHEN '' THEN true
              WHEN 'back' THEN p.status IN ('success', 'mismatch') AND (b.owed > 0 OR EXISTS (SELECT 1 FROM billing_refunds x WHERE x.payment_id = p.id AND x.state IN ('sending', 'sent', 'unknown')))
              WHEN 'refunded' THEN b.refunded > 0
              WHEN 'paid' THEN p.status IN ('success', 'mismatch')
              WHEN 'failed' THEN p.status IN ('failed', 'abandoned')
              ELSE p.status = p_state END
   ORDER BY COALESCE(p.verified_at, p.created_at) DESC, p.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_payment_of(p_id uuid) RETURNS TABLE (tenant_id uuid, name text, status text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT p.tenant_id, t.name, t.status FROM billing_payments p JOIN tenants t ON t.id = p.tenant_id WHERE p.id = p_id;
END $$;
-- +goose StatementEnd

-- The billing job's: refunds to ask for, or to ask after. One asked for and
-- not answered is looked up after 5 minutes; one the company has, every
-- hour, and every day once it is a week old.
-- +goose StatementBegin
CREATE FUNCTION taskiem_billing_refunds_due(p_now timestamptz, p_limit int) RETURNS TABLE (tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT r.tenant_id, r.id FROM billing_refunds r
   WHERE r.way = 'provider' AND (r.state = 'sending' AND (r.begun_at IS NULL OR COALESCE(r.checked_at, r.begun_at) <= p_now - interval '5 minutes')
      OR r.state = 'sent' AND COALESCE(r.checked_at, r.begun_at) <= p_now - CASE WHEN r.made_at > p_now - interval '7 days' THEN interval '1 hour' ELSE interval '1 day' END)
   ORDER BY r.checked_at NULLS FIRST, r.made_at LIMIT p_limit
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_payments(text, timestamptz, timestamptz, text, int, int)', 'taskiem_ops_payment_of(uuid)', 'taskiem_billing_refunds_due(timestamptz, int)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_revenue', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_billing_refunds_due(timestamptz, int);
DROP FUNCTION taskiem_ops_payment_of(uuid);
DROP FUNCTION taskiem_ops_payments(text, timestamptz, timestamptz, text, int, int);
DROP FUNCTION taskiem_billing_back(uuid);
DROP TABLE billing_refunds;
DROP POLICY revenue ON billing_payments;
REVOKE ALL ON billing_payments FROM taskiem_revenue;
REVOKE SELECT (paid_reference) ON invoices FROM taskiem_revenue;
ALTER TABLE billing_payments DROP COLUMN paid_kobo, DROP COLUMN paid_currency;
