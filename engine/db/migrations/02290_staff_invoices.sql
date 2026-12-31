-- What businesses pay Taskiem, for its staff (docs/operator-console.md#who-pays,
-- decision 0092): every plan, every invoice, and who issues them.
--
-- taskiem_dispatch may not read an amount of these tables (00092), and does
-- not start to: a role of its own reads them, which no login is a member of,
-- and whose functions answer staff only.
-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'taskiem_revenue') THEN
    CREATE ROLE taskiem_revenue NOLOGIN NOBYPASSRLS;
  END IF;
  IF NOT (SELECT rolsuper FROM pg_roles WHERE rolname = current_user) AND NOT pg_has_role(current_user, 'taskiem_revenue', 'MEMBER') THEN
    EXECUTE format('GRANT taskiem_revenue TO %I', current_user);
  END IF;
END $$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA public TO taskiem_revenue;
GRANT EXECUTE ON FUNCTION taskiem_platform_check(), taskiem_tenant_scope() TO taskiem_revenue;
CREATE POLICY revenue ON tenants FOR SELECT TO taskiem_revenue USING (true);
CREATE POLICY revenue ON plans FOR SELECT TO taskiem_revenue USING (true);
CREATE POLICY revenue ON subscriptions FOR SELECT TO taskiem_revenue USING (true);
CREATE POLICY revenue ON invoices FOR SELECT TO taskiem_revenue USING (true);
GRANT SELECT (id, name, status, kind) ON tenants TO taskiem_revenue;
GRANT SELECT (id, name, monthly_kobo, annual_kobo) ON plans TO taskiem_revenue;
GRANT SELECT (tenant_id, plan_id, billing_interval, status, period_end, trial_end, comp_until, past_due_since, cancel_at_period_end, pending_plan_id,
              credit_kobo, next_action_at, created_at) ON subscriptions TO taskiem_revenue;
-- Never who it was billed to, which has an email address.
GRANT SELECT (id, tenant_id, number, kind, plan_id, billing_interval, meta, subtotal_kobo, vat_kobo, total_kobo, status, issued_at, due_at, paid_at) ON invoices TO taskiem_revenue;
CREATE INDEX invoices_issued ON invoices (issued_at DESC);

-- Who Taskiem's invoices are from: the latest is printed on each new one.
CREATE TABLE invoice_issuer (
  id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
  address  text NOT NULL CHECK (length(address) BETWEEN 1 AND 500),
  tin      text NOT NULL DEFAULT '' CHECK (length(tin) <= 50),
  email    text NOT NULL DEFAULT '' CHECK (length(email) <= 254),
  set_by   text NOT NULL,
  set_at   timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE invoice_issuer ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice_issuer FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON invoice_issuer TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY revenue ON invoice_issuer TO taskiem_revenue USING (true) WITH CHECK (true);
REVOKE ALL ON invoice_issuer FROM PUBLIC;
GRANT SELECT, INSERT ON invoice_issuer TO taskiem_revenue;

-- Printed on every invoice, so any business may read it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_invoice_issuer() RETURNS TABLE (name text, address text, tin text, email text, set_by text, set_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT i.name, i.address, i.tin, i.email, i.set_by, i.set_at FROM invoice_issuer i ORDER BY i.id DESC LIMIT 1
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_invoice_issuer_set(p_name text, p_address text, p_tin text, p_email text, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO invoice_issuer (name, address, tin, email, set_by) VALUES (p_name, p_address, p_tin, p_email, p_by);
END $$;
-- +goose StatementEnd

-- How many businesses are on each plan, by how it stands, and what those
-- would pay in a month at its price, before VAT.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_plan_counts() RETURNS TABLE (status text, plan_id text, plan text, n bigint, monthly_kobo bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.status, s.plan_id, p.name, count(*), sum(CASE s.billing_interval WHEN 'annual' THEN p.annual_kobo / 12 ELSE p.monthly_kobo END)::bigint
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id
   WHERE t.status <> 'deleted' AND t.kind <> 'personal' GROUP BY s.status, s.plan_id, p.name ORDER BY s.status, count(*) DESC, s.plan_id;
END $$;
-- +goose StatementEnd

-- The businesses and their plans. An invoice a business only began to pay,
-- choosing a plan, is owed by nobody: it has credit_left_kobo (Checkout,
-- ChangePlan). The unpaid come longest unpaid first.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_subscriptions(p_status text, p_limit int, p_offset int)
RETURNS TABLE (tenant_id uuid, name text, suspended boolean, plan text, billing_interval text, status text, period_end timestamptz, trial_end timestamptz, comp_until timestamptz,
               past_due_since timestamptz, ends boolean, next_plan text, credit_kobo bigint, invoice_id uuid, invoice text, owed_kobo bigint, due_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, t.name, t.status = 'suspended', p.name, s.billing_interval, s.status, s.period_end, s.trial_end, s.comp_until,
         s.past_due_since, s.cancel_at_period_end, n.name, s.credit_kobo, i.id, i.number, i.total_kobo, i.due_at
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id LEFT JOIN plans n ON n.id = s.pending_plan_id
    LEFT JOIN LATERAL (SELECT x.id, x.number, x.total_kobo, x.due_at FROM invoices x
                        WHERE x.tenant_id = s.tenant_id AND x.status IN ('open', 'uncollectible') AND NOT x.meta ? 'credit_left_kobo' ORDER BY x.issued_at DESC LIMIT 1) i ON true
   WHERE t.status <> 'deleted' AND t.kind <> 'personal'
     AND CASE p_status WHEN '' THEN true WHEN 'unpaid' THEN s.status IN ('past_due', 'degraded') ELSE s.status = p_status END
   ORDER BY CASE WHEN p_status = 'unpaid' THEN s.past_due_since WHEN p_status = 'trial' THEN s.trial_end WHEN p_status = 'comped' THEN s.comp_until
                 WHEN p_status = 'active' THEN s.period_end END NULLS LAST, s.created_at DESC, s.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $$;
-- +goose StatementEnd

-- Every invoice, the newest first: of a state, issued between two times, or
-- with one number. begun is one a business only began to pay.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_invoices(p_state text, p_from timestamptz, p_to timestamptz, p_number text, p_limit int, p_offset int)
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

-- Whose an invoice is: the rest is read with that business in scope.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_invoice_of(p_id uuid) RETURNS TABLE (tenant_id uuid, name text, status text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT i.tenant_id, t.name, t.status FROM invoices i JOIN tenants t ON t.id = i.tenant_id WHERE i.id = p_id;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_invoice_issuer()', 'taskiem_ops_invoice_issuer_set(text, text, text, text, text)', 'taskiem_ops_plan_counts()',
                           'taskiem_ops_subscriptions(text, int, int)', 'taskiem_ops_invoices(text, timestamptz, timestamptz, text, int, int)', 'taskiem_ops_invoice_of(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_revenue', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_invoice_of(uuid);
DROP FUNCTION taskiem_ops_invoices(text, timestamptz, timestamptz, text, int, int);
DROP FUNCTION taskiem_ops_subscriptions(text, int, int);
DROP FUNCTION taskiem_ops_plan_counts();
DROP FUNCTION taskiem_ops_invoice_issuer_set(text, text, text, text, text);
DROP FUNCTION taskiem_invoice_issuer();
DROP TABLE invoice_issuer;
DROP INDEX invoices_issued;
DROP POLICY revenue ON invoices;
DROP POLICY revenue ON subscriptions;
DROP POLICY revenue ON plans;
DROP POLICY revenue ON tenants;
REVOKE ALL ON invoices, subscriptions, plans, tenants FROM taskiem_revenue;
REVOKE EXECUTE ON FUNCTION taskiem_platform_check(), taskiem_tenant_scope() FROM taskiem_revenue;
REVOKE USAGE ON SCHEMA public FROM taskiem_revenue;
