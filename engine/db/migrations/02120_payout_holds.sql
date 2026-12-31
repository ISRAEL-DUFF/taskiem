-- Payments out on hold (decision 0085, docs/operator-console.md#payouts-on-hold):
-- one business's, one person's, or everyone's. Nothing new is sent while
-- one stands (engine/payouts, which every payment step asks); money that
-- comes in is recorded as ever, which a suspension stops. One of the staff
-- puts it on at once, and taking it off is for two (api/ops_holds.go).
-- +goose Up
CREATE TABLE payout_holds (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid REFERENCES tenants (id) ON DELETE CASCADE, -- null: everyone
  -- wallets: from Taskiem wallets. all: also from the accounts businesses
  -- have with a payment company of their own.
  scope       text NOT NULL CHECK (scope IN ('wallets', 'all')),
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  held_by     text NOT NULL,
  held_at     timestamptz NOT NULL DEFAULT now(),
  lifted_by   text,
  lifted_why  text CHECK (length(lifted_why) BETWEEN 1 AND 500),
  lifted_at   timestamptz,
  CHECK (num_nonnulls(lifted_by, lifted_why, lifted_at) IN (0, 3))
);
CREATE UNIQUE INDEX payout_holds_one ON payout_holds (tenant_id, scope) NULLS NOT DISTINCT WHERE lifted_at IS NULL;
CREATE INDEX payout_holds_held ON payout_holds (held_at DESC);
ALTER TABLE payout_holds ENABLE ROW LEVEL SECURITY;
ALTER TABLE payout_holds FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON payout_holds TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON payout_holds TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON payout_holds FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON payout_holds TO taskiem_dispatch;

-- +goose StatementBegin
-- Whose hold stops a payment out of this business (or money space) now:
-- 'one', its own; 'everyone'; or null. p_wallet: it is from a Taskiem wallet.
CREATE FUNCTION taskiem_payouts_held(p_tenant uuid, p_wallet boolean)
RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT CASE WHEN h.tenant_id IS NULL THEN 'everyone' ELSE 'one' END FROM payout_holds h
   WHERE h.lifted_at IS NULL AND (h.scope = 'all' OR p_wallet)
     AND (h.tenant_id IS NULL OR h.tenant_id = p_tenant AND p_tenant = ANY (taskiem_tenant_scope()))
   ORDER BY h.tenant_id IS NULL LIMIT 1
$$;

CREATE FUNCTION taskiem_ops_payouts_hold(p_tenant uuid, p_scope text, p_reason text, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO payout_holds (tenant_id, scope, reason, held_by) VALUES (p_tenant, p_scope, p_reason, p_by) RETURNING id INTO v_id;
  RETURN v_id;
END $$;

-- Whether it stood until now.
CREATE FUNCTION taskiem_ops_payouts_lift(p_id uuid, p_reason text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE payout_holds SET lifted_by = p_by, lifted_why = p_reason, lifted_at = now() WHERE id = p_id AND lifted_at IS NULL;
  RETURN FOUND;
END $$;

-- The holds that stand, newest first, and with p_past the last hundred
-- that do not. A money space gives its person's id, and no name.
CREATE FUNCTION taskiem_ops_payout_holds(p_past boolean)
RETURNS TABLE (id uuid, tenant_id uuid, name text, person uuid, scope text, reason text, held_by text, held_at timestamptz, lifted_by text, lifted_why text, lifted_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT h.id, h.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, s.user_id, h.scope, h.reason, h.held_by, h.held_at, h.lifted_by, h.lifted_why, h.lifted_at
    FROM payout_holds h LEFT JOIN tenants t ON t.id = h.tenant_id LEFT JOIN money_spaces s ON s.tenant_id = h.tenant_id AND t.kind = 'personal'
   WHERE (h.lifted_at IS NOT NULL) = p_past ORDER BY COALESCE(h.lifted_at, h.held_at) DESC LIMIT CASE WHEN p_past THEN 100 ELSE 1000 END;
END $$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_payouts_held(uuid, boolean) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_payouts_hold(uuid, text, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_payouts_lift(uuid, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_payout_holds(boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_payouts_held(uuid, boolean), taskiem_ops_payouts_hold(uuid, text, text, text), taskiem_ops_payouts_lift(uuid, text, text), taskiem_ops_payout_holds(boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_payouts_held(uuid, boolean), taskiem_ops_payouts_hold(uuid, text, text, text), taskiem_ops_payouts_lift(uuid, text, text), taskiem_ops_payout_holds(boolean) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_payout_holds(boolean);
DROP FUNCTION taskiem_ops_payouts_lift(uuid, text, text);
DROP FUNCTION taskiem_ops_payouts_hold(uuid, text, text, text);
DROP FUNCTION taskiem_payouts_held(uuid, boolean);
DROP TABLE payout_holds;
