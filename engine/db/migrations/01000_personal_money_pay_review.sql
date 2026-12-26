-- Money on You, the phase 2 review (docs/spec/personal-money.md, "Phase 2
-- review fixes").
--
--   - The fingerprint's day (taskiem_fingerprint_paid_today, 00990) reads
--     the fingerprint's withdrawals on You through a policy of its own,
--     not through taskiem_withdrawals_due's (00980).
--   - A Taskiem wallet paid wallet to wallet has its own line in its
--     money log, written durably: wallet_transfers_in keeps each transfer
--     that completed (written in the transaction that recorded the
--     paying step), and a sweep writes the line in the paid wallet's
--     money log, once (its key is transfer:<the transfer's id>), and marks
--     it done. taskiem_wallet_transfers_in_due finds the payers with
--     transfers to write.
--   - taskiem_wallet_tenant answers a wallet held by a tenant on hold too
--     (money reached it all the same); a deleted tenant's not, and that
--     transfer is counted as dropped.
--   - A payment on You that ends (paid, failed, not known, sent back or
--     stopped) is told to its person once per end: you_payment_ends is
--     written by a trigger in the transaction that changed its status;
--     taskiem_you_payment_ends_due finds the money spaces with ends to
--     tell.
-- +goose Up
CREATE POLICY fingerprint_day ON money_space_spends FOR SELECT TO taskiem_dispatch USING (confirmed_with = 'fingerprint');

CREATE TABLE wallet_transfers_in (
  -- The payer's tenant, and iswallet's id for the transfer.
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  transfer_id text NOT NULL CHECK (length(transfer_id) BETWEEN 1 AND 255),
  -- The Taskiem wallet paid (never shown) and how much.
  to_wallet   text NOT NULL CHECK (length(to_wallet) BETWEEN 1 AND 255),
  amount_kobo bigint NOT NULL CHECK (amount_kobo > 0),
  occurred_at timestamptz NOT NULL DEFAULT now(),
  tries       int NOT NULL DEFAULT 0,
  next_at     timestamptz NOT NULL DEFAULT now(),
  -- written: the line is in the paid wallet's money log; dropped: no
  -- tenant that is not deleted holds the wallet (logged, counted).
  done_at     timestamptz,
  outcome     text CHECK (outcome IN ('written', 'dropped')),
  PRIMARY KEY (tenant_id, transfer_id)
);
CREATE INDEX wallet_transfers_in_due ON wallet_transfers_in (next_at) WHERE done_at IS NULL;
ALTER TABLE wallet_transfers_in ENABLE ROW LEVEL SECURITY;
ALTER TABLE wallet_transfers_in FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON wallet_transfers_in TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON wallet_transfers_in TO taskiem_app;
CREATE POLICY dispatch ON wallet_transfers_in FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, next_at, done_at) ON wallet_transfers_in TO taskiem_dispatch;

-- The payers with a transfer whose line is still to write: their ids
-- only, nothing of the money.
-- +goose StatementBegin
CREATE FUNCTION taskiem_wallet_transfers_in_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT w.tenant_id FROM wallet_transfers_in w
   WHERE w.done_at IS NULL AND w.next_at <= now()
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_wallet_transfers_in_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_wallet_transfers_in_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_wallet_transfers_in_due(int) TO taskiem_app;

-- A wallet held by a tenant on hold is still its: the money reached it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_wallet_tenant(p_wallet text)
RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT w.tenant_id FROM wallet_accounts w JOIN tenants t ON t.id = w.tenant_id AND t.status <> 'deleted'
   WHERE w.wallet_id = p_wallet AND length(p_wallet) BETWEEN 1 AND 255
     AND NOT (w.tenant_id = ANY (taskiem_tenant_scope()))
   LIMIT 1
$$;
-- +goose StatementEnd

CREATE TABLE you_payment_ends (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  payment_id uuid NOT NULL REFERENCES payments(id),
  status     text NOT NULL CHECK (status IN ('paid', 'failed', 'unknown', 'reversed', 'rejected')),
  at         timestamptz NOT NULL DEFAULT now(),
  told_at    timestamptz,
  PRIMARY KEY (payment_id, status)
);
CREATE INDEX you_payment_ends_due ON you_payment_ends (tenant_id) WHERE told_at IS NULL;
ALTER TABLE you_payment_ends ENABLE ROW LEVEL SECURITY;
ALTER TABLE you_payment_ends FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON you_payment_ends TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON you_payment_ends TO taskiem_app;
CREATE POLICY dispatch ON you_payment_ends FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, told_at) ON you_payment_ends TO taskiem_dispatch;

-- In the transaction that ended it, in its own tenant's scope: only a
-- money space's payments (money_spaces says whose).
-- +goose StatementBegin
CREATE FUNCTION you_payment_ended() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status IN ('paid', 'failed', 'unknown', 'reversed', 'rejected') AND NEW.status IS DISTINCT FROM OLD.status
     AND EXISTS (SELECT 1 FROM money_spaces m WHERE m.tenant_id = NEW.tenant_id) THEN
    INSERT INTO you_payment_ends (tenant_id, payment_id, status) VALUES (NEW.tenant_id, NEW.id, NEW.status) ON CONFLICT DO NOTHING;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER you_payment_ended AFTER UPDATE OF status ON payments FOR EACH ROW EXECUTE FUNCTION you_payment_ended();

-- The money spaces with an end to tell, and their persons: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_payment_ends_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT e.tenant_id, m.user_id FROM you_payment_ends e JOIN money_spaces m ON m.tenant_id = e.tenant_id
   WHERE e.told_at IS NULL
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_payment_ends_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_payment_ends_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_payment_ends_due(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_you_payment_ends_due(int);
DROP TRIGGER you_payment_ended ON payments;
DROP FUNCTION you_payment_ended();
DROP TABLE you_payment_ends;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_wallet_tenant(p_wallet text)
RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT w.tenant_id FROM wallet_accounts w JOIN tenants t ON t.id = w.tenant_id AND t.status = 'active'
   WHERE w.wallet_id = p_wallet AND length(p_wallet) BETWEEN 1 AND 255
     AND NOT (w.tenant_id = ANY (taskiem_tenant_scope()))
   LIMIT 1
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_wallet_transfers_in_due(int);
DROP TABLE wallet_transfers_in;
DROP POLICY fingerprint_day ON money_space_spends;
