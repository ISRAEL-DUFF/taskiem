-- Money on You (docs/spec/personal-money.md §4, phase 1): a person who
-- opens a wallet is given a money space, a tenant of the new kind
-- personal, made for them alone. Payments, the money log, managed
-- workflows, the wallet's connection and its webhooks all work on a tenant
-- already; the money space is how a person's money uses them.
--
-- The money space has no memberships: money_spaces says whose it is, and
-- the person reaches it only through /v1/me/ (api/money_space.go), as its
-- owner. So nothing that lists a person's businesses by their memberships
-- (the switcher, switching, sign-in, chats, deleting the account) ever
-- sees it, and no session can be moved into it.
--
--   - tenants.kind takes personal; billing never enrols one (no trial, no
--     plan); the operator console's list says which tenants are personal.
--   - receive_money takes a person's wallet (owner type client_end_user)
--     and keeps the tier iswallet gave it.
--   - money_spaces: one per person, with their own daily limit.
--   - money_space_spends: what left the money space by the person's own
--     hand (withdrawals now; payments and bills in phase 2), for the daily
--     limit and the PIN's day; a PIN-confirmed one counts with the PIN's
--     payments in every business (taskiem_pin_paid_today).
--   - money_in_told: each deposit the person was pushed about, so they are
--     told once; taskiem_money_in_due finds the money spaces with money in
--     not yet told.
-- +goose Up
ALTER TABLE tenants DROP CONSTRAINT tenants_kind_check;
ALTER TABLE tenants ADD CONSTRAINT tenants_kind_check CHECK (kind IN ('business', 'workflows', 'personal'));

ALTER TABLE receive_money DROP CONSTRAINT receive_money_owner_type_check;
ALTER TABLE receive_money ADD CONSTRAINT receive_money_owner_type_check
  CHECK (owner_type IN ('client_end_user_business', 'client_end_business', 'client_end_user'));
ALTER TABLE receive_money ADD COLUMN tier text CHECK (length(tier) <= 20);

CREATE TABLE money_spaces (
  user_id         uuid PRIMARY KEY REFERENCES users(id),
  tenant_id       uuid NOT NULL UNIQUE REFERENCES tenants(id),
  -- The person's own most a day (kobo), for withdrawals, payments and
  -- bills together; NULL: none of their own.
  pay_limit_kobo  bigint CHECK (pay_limit_kobo > 0),
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE money_spaces ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_spaces FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_spaces TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
-- The person finds their own money space from their own side.
CREATE POLICY person_own ON money_spaces FOR SELECT TO taskiem_app
  USING (user_id = taskiem_person_scope() AND taskiem_person_business() IS NULL);
GRANT SELECT, INSERT, UPDATE ON money_spaces TO taskiem_app;
CREATE POLICY dispatch ON money_spaces FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (user_id, tenant_id) ON money_spaces TO taskiem_dispatch;

CREATE TABLE money_space_spends (
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  -- The request's own key: asking again with it is the same spend.
  key             text NOT NULL CHECK (length(key) BETWEEN 1 AND 120),
  user_id         uuid NOT NULL REFERENCES users(id),
  kind            text NOT NULL CHECK (kind IN ('withdraw')),
  amount_kobo     bigint NOT NULL CHECK (amount_kobo > 0),
  confirmed_with  text NOT NULL CHECK (confirmed_with IN ('pin', 'passkey')),
  run_id          uuid,
  at              timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, key)
);
CREATE INDEX money_space_spends_day ON money_space_spends (user_id, at);
ALTER TABLE money_space_spends ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_space_spends FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_space_spends TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON money_space_spends TO taskiem_app;
-- Only the PIN's own spends, only the columns its day's total reads.
CREATE POLICY pin_day ON money_space_spends FOR SELECT TO taskiem_dispatch USING (confirmed_with = 'pin');
GRANT SELECT (user_id, amount_kobo, confirmed_with, run_id, at) ON money_space_spends TO taskiem_dispatch;

CREATE TABLE money_in_told (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  -- The deposit: its account and the rail's id for it.
  key        text NOT NULL CHECK (length(key) BETWEEN 1 AND 420),
  told_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, key)
);
ALTER TABLE money_in_told ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_told FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_told TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_in_told TO taskiem_app;
CREATE POLICY dispatch ON money_in_told FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, key) ON money_in_told TO taskiem_dispatch;

-- The money spaces with money in (settled, in the last three days) that
-- their person was not told of yet: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_in_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT m.tenant_id, m.user_id FROM money_spaces m
    JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind = 'personal'
   WHERE EXISTS (SELECT 1 FROM money_entries e
                  WHERE e.tenant_id = m.tenant_id AND e.direction = 'in' AND e.status = 'settled'
                    AND e.kind IN ('payment', 'account_credit') AND e.recorded_at > now() - interval '3 days'
                    AND NOT EXISTS (SELECT 1 FROM money_in_told x WHERE x.tenant_id = e.tenant_id
                                     AND x.key = e.channel || ':' || COALESCE(e.credit_id, e.reference)))
   ORDER BY m.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 100), 1), 500)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_money_in_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_money_in_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_money_in_due(int) TO taskiem_app;

-- The PIN's day counts what it confirmed on You too: one PIN, the same
-- caps across You and every business. A withdrawal whose run failed or was
-- cancelled moved nothing and is not counted.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (COALESCE((SELECT sum(amount_kobo) FROM payments
   WHERE confirmed_with = 'pin' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'), 0)
   + COALESCE((SELECT sum(s.amount_kobo) FROM money_space_spends s LEFT JOIN runs r ON r.id = s.run_id
   WHERE s.confirmed_with = 'pin' AND s.user_id = p_user
     AND s.at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
     AND (r.status IS NULL OR r.status NOT IN ('failed', 'cancelled'))), 0))::bigint
$$;
-- +goose StatementEnd

-- Billing never enrols a money space: it has no plan, trial or invoice.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_billing_tenants()
RETURNS TABLE (tenant_id uuid, parent_id uuid, subscribed boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.parent_id, EXISTS (SELECT 1 FROM subscriptions s WHERE s.tenant_id = t.id)
    FROM tenants t WHERE t.status <> 'deleted' AND t.kind <> 'personal' ORDER BY t.id
$$;
-- +goose StatementEnd

-- The operator console's tenant list says what each tenant is, so a
-- person's money space is shown as personal, never as a business.
DROP FUNCTION taskiem_ops_tenants(text, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_tenants(p_query text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, parent_id uuid, status text, created_at timestamptz, plan_id text, subscription_status text, pool text, kind text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.name, t.parent_id, t.status, t.created_at, s.plan_id, s.status, taskiem_tenant_worker_pool(t.id), t.kind
    FROM tenants t LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE COALESCE(p_query, '') = '' OR t.id::text = lower(p_query) OR t.name ILIKE '%' || p_query || '%'
   ORDER BY t.created_at DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 100), 1), 500)
  OFFSET GREATEST(COALESCE(p_offset, 0), 0)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_tenants(text, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_tenants(text, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_tenants(text, int, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_tenants(text, int, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_tenants(p_query text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, parent_id uuid, status text, created_at timestamptz, plan_id text, subscription_status text, pool text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.name, t.parent_id, t.status, t.created_at, s.plan_id, s.status, taskiem_tenant_worker_pool(t.id)
    FROM tenants t LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE COALESCE(p_query, '') = '' OR t.id::text = lower(p_query) OR t.name ILIKE '%' || p_query || '%'
   ORDER BY t.created_at DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 100), 1), 500)
  OFFSET GREATEST(COALESCE(p_offset, 0), 0)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_tenants(text, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_tenants(text, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_tenants(text, int, int) TO taskiem_app;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_billing_tenants()
RETURNS TABLE (tenant_id uuid, parent_id uuid, subscribed boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, t.parent_id, EXISTS (SELECT 1 FROM subscriptions s WHERE s.tenant_id = t.id)
    FROM tenants t WHERE t.status <> 'deleted' ORDER BY t.id
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE(sum(amount_kobo), 0)::bigint FROM payments
   WHERE confirmed_with = 'pin' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_money_in_due(int);
DROP TABLE money_in_told;
DROP TABLE money_space_spends;
DROP TABLE money_spaces;
ALTER TABLE receive_money DROP COLUMN tier;
DELETE FROM receive_money WHERE owner_type = 'client_end_user';
ALTER TABLE receive_money DROP CONSTRAINT receive_money_owner_type_check;
ALTER TABLE receive_money ADD CONSTRAINT receive_money_owner_type_check
  CHECK (owner_type IN ('client_end_user_business', 'client_end_business'));
ALTER TABLE tenants DROP CONSTRAINT tenants_kind_check;
UPDATE tenants SET kind = 'workflows' WHERE kind = 'personal';
ALTER TABLE tenants ADD CONSTRAINT tenants_kind_check CHECK (kind IN ('business', 'workflows'));
