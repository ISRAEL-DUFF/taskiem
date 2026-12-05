-- Money on You, phase 5 (docs/spec/personal-money.md §10.1, "As built:
-- phase 5 (server)"): paying a business's order or invoice, and a
-- friend's share card, from the person's own wallet.
--
--   - you_pays: what a payment on You pays (an order, an invoice, a
--     share card), kept beside the payment in the payer's money space.
--     Its state follows the payment's status (a trigger, in the
--     transaction that changed it): prepared, live (confirmed and on its
--     way, or not known yet), paid, or ended (failed, refused,
--     cancelled, sent back). One target is paid from a wallet once: at
--     most one payment per target is live or paid (you_pays_one_live),
--     across every person, so two confirms at once, or two members of a
--     group paying one share, cannot both go.
--   - Once paid, its target is settled once (settled_at): the business's
--     line of money in counted towards the order or invoice (wallet to
--     wallet), a share card marked paid with its line in the chat.
--     taskiem_you_pays_due finds the money spaces with some to settle.
--   - taskiem_you_pays_busy says whether a target is being paid, or was
--     paid, from any wallet: its state only.
-- +goose Up
CREATE TABLE you_pays (
  payment_id  uuid PRIMARY KEY REFERENCES payments(id),
  -- The payer's money space, and the payer.
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  person_id   uuid NOT NULL,
  kind        text NOT NULL CHECK (kind IN ('order', 'invoice', 'share')),
  -- What is paid, the same for every payer: order:<business>:<reference>,
  -- invoice:<business>:<invoice>, share:<conversation or group>:<message>.
  target      text NOT NULL CHECK (length(target) BETWEEN 1 AND 300),
  -- An order's or an invoice's business.
  business_id uuid REFERENCES tenants(id),
  -- The order's reference, the invoice's id, or the share card's message.
  reference   text NOT NULL CHECK (length(reference) BETWEEN 1 AND 120),
  -- The payer's chat it is from: with the business (an invoice), or the
  -- payer's own copy of a people chat (a share); a group's share: its group.
  chat_id     uuid,
  group_id    uuid,
  -- The friend a share is paid to.
  friend_id   uuid,
  -- Wallet to wallet (the business's or the friend's Taskiem wallet), or
  -- by bank (the collection account the pay link would use, or the
  -- friend's own bank account).
  to_wallet   boolean NOT NULL,
  -- What it pays, in words ("Order 7KQ2 from Mama's Kitchen").
  title       text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
  amount_kobo bigint NOT NULL CHECK (amount_kobo > 0),
  state       text NOT NULL DEFAULT 'prepared' CHECK (state IN ('prepared', 'live', 'paid', 'ended')),
  -- Settled once paid: counted (the business's line counted towards it),
  -- by_bank (paid into its collection account: the business's matching
  -- counts it), not_counted (the order or invoice could not take it: the
  -- line waits in the business's To match), marked (a share card marked
  -- paid), not_marked (the card was gone).
  settled_at  timestamptz,
  outcome     text CHECK (outcome IN ('counted', 'by_bank', 'not_counted', 'marked', 'not_marked')),
  tries       int NOT NULL DEFAULT 0,
  next_at     timestamptz NOT NULL DEFAULT now(),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX you_pays_one_live ON you_pays (target) WHERE state IN ('live', 'paid');
CREATE INDEX you_pays_due ON you_pays (next_at) WHERE state = 'paid' AND settled_at IS NULL;
CREATE INDEX you_pays_tenant ON you_pays (tenant_id, created_at);
ALTER TABLE you_pays ENABLE ROW LEVEL SECURITY;
ALTER TABLE you_pays FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON you_pays TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON you_pays TO taskiem_app;
CREATE POLICY dispatch ON you_pays FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, target, state, settled_at, next_at) ON you_pays TO taskiem_dispatch;

-- In the transaction that changed the payment's status, in its money
-- space's scope.
-- +goose StatementBegin
CREATE FUNCTION you_pays_follow() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    UPDATE you_pays SET state = CASE
        WHEN NEW.status IN ('sending', 'waiting_ok', 'unknown') THEN 'live'
        WHEN NEW.status = 'paid' THEN 'paid'
        WHEN NEW.status = 'prepared' THEN 'prepared'
        ELSE 'ended' END
     WHERE payment_id = NEW.id;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER you_pays_follow AFTER UPDATE OF status ON payments FOR EACH ROW EXECUTE FUNCTION you_pays_follow();

-- Whether a target is on its way or paid from a Taskiem wallet: that
-- state only, never whose.
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_pays_busy(p_target text)
RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT max(y.state) FROM you_pays y
   WHERE y.target = p_target AND y.state IN ('live', 'paid') AND length(p_target) BETWEEN 1 AND 300
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_pays_busy(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_pays_busy(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_pays_busy(text) TO taskiem_app;

-- The money spaces, and their persons, with a paid target still to
-- settle: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_pays_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id, m.user_id FROM you_pays y JOIN money_spaces m ON m.tenant_id = y.tenant_id
   WHERE y.state = 'paid' AND y.settled_at IS NULL AND y.next_at <= now()
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_pays_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_pays_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_pays_due(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_you_pays_due(int);
DROP FUNCTION taskiem_you_pays_busy(text);
DROP TRIGGER you_pays_follow ON payments;
DROP FUNCTION you_pays_follow();
DROP TABLE you_pays;
