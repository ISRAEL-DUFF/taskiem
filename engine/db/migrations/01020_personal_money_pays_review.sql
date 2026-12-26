-- Money on You, phase 5 review fixes (server) (docs/spec/personal-money.md,
-- "Phase 5 review fixes (server)").
--
--   - you_pays.live_at: when the payment was claimed to be sent; with
--     claim_checked_at, a payment claimed and left with no run (the
--     server stopped between claiming it and starting its run) is found
--     after ten minutes (taskiem_you_pays_stuck) and given back
--     (cancelled), so its target is free for anyone again.
--   - you_pays.undone_at: a share card marked paid by a wallet payment
--     the bank then sent back is unmarked once, with a line in the chat;
--     taskiem_you_pays_due also finds those.
--   - taskiem_you_pays_friend_ok: whether a friend may be paid a share
--     from the wallet of the person in scope: their account active (not
--     suspended by Taskiem's moderators, not deleted), they did not block
--     the person, and their own money space is not held. One yes or no,
--     never which.
--   - taskiem_you_invoices_payable: of an invoice card's invoices, the
--     ones sent to the person in scope by that business, payable now in
--     naira, with something due and no payment of it from a Taskiem
--     wallet on its way or paid but not counted yet: their ids only.
--     (customer_conversations.subject_id read for it.)
-- +goose Up
ALTER TABLE you_pays ADD COLUMN live_at timestamptz, ADD COLUMN claim_checked_at timestamptz, ADD COLUMN undone_at timestamptz;
UPDATE you_pays SET live_at = created_at WHERE state = 'live';
CREATE INDEX you_pays_stuck ON you_pays (live_at) WHERE state = 'live' AND claim_checked_at IS NULL;
CREATE INDEX you_pays_undo ON you_pays (next_at) WHERE state = 'ended' AND outcome = 'marked' AND undone_at IS NULL;
GRANT SELECT (outcome, live_at, claim_checked_at, undone_at) ON you_pays TO taskiem_dispatch;
GRANT SELECT (subject_id) ON customer_conversations TO taskiem_dispatch;

-- The payment's status, followed (01010), and when it went live.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION you_pays_follow() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    UPDATE you_pays SET state = CASE
        WHEN NEW.status IN ('sending', 'waiting_ok', 'unknown') THEN 'live'
        WHEN NEW.status = 'paid' THEN 'paid'
        WHEN NEW.status = 'prepared' THEN 'prepared'
        ELSE 'ended' END,
      live_at = CASE WHEN NEW.status IN ('sending', 'waiting_ok') AND OLD.status = 'prepared' THEN now() ELSE live_at END,
      claim_checked_at = CASE WHEN NEW.status IN ('sending', 'waiting_ok') AND OLD.status = 'prepared' THEN NULL ELSE claim_checked_at END,
      next_at = CASE WHEN NEW.status IN ('failed', 'rejected', 'cancelled', 'reversed') THEN now() ELSE next_at END
     WHERE payment_id = NEW.id;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd

-- The money spaces, and their persons, with a paid target still to
-- settle, or a share card marked paid by a payment sent back since: ids
-- only.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_you_pays_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id, m.user_id FROM you_pays y JOIN money_spaces m ON m.tenant_id = y.tenant_id
   WHERE y.next_at <= now()
     AND (y.state = 'paid' AND y.settled_at IS NULL OR y.state = 'ended' AND y.outcome = 'marked' AND y.undone_at IS NULL)
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd

-- The money spaces with a payment of an order, an invoice or a share card
-- claimed more than ten minutes ago and not looked at since: ids only.
-- Whether its run started is read in the money space's own scope.
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_pays_stuck(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id FROM you_pays y
   WHERE y.state = 'live' AND y.claim_checked_at IS NULL AND y.live_at < now() - interval '10 minutes'
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_pays_stuck(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_pays_stuck(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_pays_stuck(int) TO taskiem_app;

-- Whether the person in scope may pay p_friend a share from their wallet.
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_pays_friend_ok(p_friend uuid)
RETURNS boolean LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_person_scope();
BEGIN
  IF v_me IS NULL OR p_friend IS NULL THEN
    RAISE EXCEPTION 'a share is paid from a person''s own transaction' USING ERRCODE = '42501';
  END IF;
  RETURN EXISTS (SELECT 1 FROM person_profiles p WHERE p.person_id = p_friend AND p.active AND NOT p.deleted)
     AND NOT EXISTS (SELECT 1 FROM people_blocks b WHERE b.person_id = p_friend AND b.blocked_id = v_me)
     AND NOT EXISTS (SELECT 1 FROM money_spaces m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = p_friend AND t.status = 'suspended');
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_pays_friend_ok(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_pays_friend_ok(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_pays_friend_ok(uuid) TO taskiem_app;

-- Of p_invoices, the ones p_business sent the person in scope that their
-- wallet may pay now: payable, in naira, something due, and not being
-- paid (nor paid and still to be counted) from a Taskiem wallet, by the
-- key api/you_pays.go gives an invoice (invoice:<business>:<id>:<due>).
-- +goose StatementBegin
CREATE FUNCTION taskiem_you_invoices_payable(p_business uuid, p_invoices uuid[])
RETURNS TABLE (id uuid) LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_person_scope();
BEGIN
  IF v_me IS NULL THEN
    RAISE EXCEPTION 'a person''s invoices are their own' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT i.id FROM customer_invoices i
   WHERE i.tenant_id = p_business AND i.id = ANY (p_invoices[1:100])
     AND i.sent_at IS NOT NULL AND i.status IN ('sent', 'part_paid', 'overdue') AND i.total_kobo > i.paid_kobo
     AND (COALESCE(i.currency, '') = '' OR upper(i.currency) = 'NGN')
     AND i.customer_id IS NOT NULL
     AND EXISTS (SELECT 1 FROM customer_conversations c WHERE c.tenant_id = p_business AND c.person_id = v_me AND c.line = 'app'
                   AND c.subject_id = i.customer_id)
     AND NOT EXISTS (SELECT 1 FROM you_pays y WHERE y.state IN ('live', 'paid')
                       AND y.target = 'invoice:' || p_business::text || ':' || i.id::text || ':' || (i.total_kobo - i.paid_kobo)::text);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_you_invoices_payable(uuid, uuid[]) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_you_invoices_payable(uuid, uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_you_invoices_payable(uuid, uuid[]) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_you_invoices_payable(uuid, uuid[]);
DROP FUNCTION taskiem_you_pays_friend_ok(uuid);
DROP FUNCTION taskiem_you_pays_stuck(int);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_you_pays_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT y.tenant_id, m.user_id FROM you_pays y JOIN money_spaces m ON m.tenant_id = y.tenant_id
   WHERE y.state = 'paid' AND y.settled_at IS NULL AND y.next_at <= now()
   LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION you_pays_follow() RETURNS trigger LANGUAGE plpgsql AS $$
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
REVOKE SELECT (subject_id) ON customer_conversations FROM taskiem_dispatch;
REVOKE SELECT (outcome, live_at, claim_checked_at, undone_at) ON you_pays FROM taskiem_dispatch;
DROP INDEX you_pays_undo;
DROP INDEX you_pays_stuck;
ALTER TABLE you_pays DROP COLUMN undone_at, DROP COLUMN claim_checked_at, DROP COLUMN live_at;
