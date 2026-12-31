-- Bank accounts Taskiem pays nothing to
-- (docs/operator-console.md#freeze-a-bank-account): one a thief had money
-- sent to. One of the staff freezes it at once and unfreezing is for two
-- (api/ops_frozen.go). Every payment step asks before it sends
-- (engine/payouts). The account is kept as a hash of its number under a
-- key the database does not have, with its last four digits to tell it by.
-- +goose Up
CREATE TABLE frozen_accounts (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  digest      bytea NOT NULL CHECK (length(digest) = 32),
  last4       text NOT NULL CHECK (last4 ~ '^[0-9]{4}$'),
  bank        text NOT NULL DEFAULT '' CHECK (length(bank) <= 100),
  -- Whose it was when it was frozen from their page.
  tenant_id   uuid REFERENCES tenants (id) ON DELETE SET NULL,
  person_id   uuid REFERENCES users (id) ON DELETE SET NULL,
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  frozen_by   text NOT NULL,
  frozen_at   timestamptz NOT NULL DEFAULT now(),
  lifted_by   text,
  lifted_why  text CHECK (length(lifted_why) BETWEEN 1 AND 500),
  lifted_at   timestamptz,
  CHECK (num_nonnulls(lifted_by, lifted_why, lifted_at) IN (0, 3))
);
CREATE UNIQUE INDEX frozen_accounts_one ON frozen_accounts (digest) WHERE lifted_at IS NULL;
CREATE INDEX frozen_accounts_at ON frozen_accounts (frozen_at DESC);
CREATE INDEX frozen_accounts_tenant ON frozen_accounts (tenant_id) WHERE tenant_id IS NOT NULL;
CREATE INDEX frozen_accounts_person ON frozen_accounts (person_id) WHERE person_id IS NOT NULL;
ALTER TABLE frozen_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE frozen_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON frozen_accounts TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON frozen_accounts TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON frozen_accounts FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON frozen_accounts TO taskiem_dispatch;

-- +goose StatementBegin
-- Whether any of these accounts is frozen, by the hash of its number.
CREATE FUNCTION taskiem_accounts_frozen(p_digests bytea[])
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM frozen_accounts WHERE digest = ANY (p_digests) AND lifted_at IS NULL)
$$;

CREATE FUNCTION taskiem_ops_account_freeze(p_digest bytea, p_last4 text, p_bank text, p_tenant uuid, p_person uuid, p_reason text, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO frozen_accounts (digest, last4, bank, tenant_id, person_id, reason, frozen_by)
    VALUES (p_digest, p_last4, p_bank, p_tenant, p_person, p_reason, p_by) RETURNING id INTO v_id;
  RETURN v_id;
END $$;

-- Whether it was frozen until now.
CREATE FUNCTION taskiem_ops_account_unfreeze(p_id uuid, p_reason text, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE frozen_accounts SET lifted_by = p_by, lifted_why = p_reason, lifted_at = now() WHERE id = p_id AND lifted_at IS NULL;
  RETURN FOUND;
END $$;

-- Those that are frozen, newest first, and with p_past the last hundred
-- that no longer are.
CREATE FUNCTION taskiem_ops_frozen_accounts(p_past boolean)
RETURNS TABLE (id uuid, last4 text, bank text, tenant_id uuid, name text, person uuid, reason text, frozen_by text, frozen_at timestamptz, lifted_by text, lifted_why text, lifted_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT f.id, f.last4, f.bank, f.tenant_id, t.name, f.person_id, f.reason, f.frozen_by, f.frozen_at, f.lifted_by, f.lifted_why, f.lifted_at
    FROM frozen_accounts f LEFT JOIN tenants t ON t.id = f.tenant_id
   WHERE (f.lifted_at IS NOT NULL) = p_past ORDER BY COALESCE(f.lifted_at, f.frozen_at) DESC LIMIT CASE WHEN p_past THEN 100 ELSE 1000 END;
END $$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_accounts_frozen(bytea[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_account_freeze(bytea, text, text, uuid, uuid, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_account_unfreeze(uuid, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_frozen_accounts(boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_accounts_frozen(bytea[]), taskiem_ops_account_freeze(bytea, text, text, uuid, uuid, text, text), taskiem_ops_account_unfreeze(uuid, text, text), taskiem_ops_frozen_accounts(boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_accounts_frozen(bytea[]), taskiem_ops_account_freeze(bytea, text, text, uuid, uuid, text, text), taskiem_ops_account_unfreeze(uuid, text, text), taskiem_ops_frozen_accounts(boolean) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_frozen_accounts(boolean);
DROP FUNCTION taskiem_ops_account_unfreeze(uuid, text, text);
DROP FUNCTION taskiem_ops_account_freeze(bytea, text, text, uuid, uuid, text, text);
DROP FUNCTION taskiem_accounts_frozen(bytea[]);
DROP TABLE frozen_accounts;
