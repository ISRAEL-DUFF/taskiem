-- Repeated payments, what a review found (docs/spec/business-apps.md §14.5):
--
-- * price_was_kobo, price_since: the price before the one they pay now, and
--   the day this one started. A payment of a day before it, one that waited
--   while its company was not receiving payments, is still of that price.
-- * say_ended: the person was not told yet that it ended. The round tells
--   them, so a server that stops as it ends loses nothing; look_at is when.
-- * A person who is forgotten: their agreements are locked before their
--   payments, as everywhere else, so the two never wait for each other.

-- +goose Up
ALTER TABLE app_agreements ADD COLUMN price_was_kobo bigint CHECK (price_was_kobo >= 100), ADD COLUMN price_since date, ADD COLUMN say_ended boolean NOT NULL DEFAULT false,
  ADD CONSTRAINT app_agreements_price_was CHECK ((price_was_kobo IS NULL) = (price_since IS NULL));
CREATE INDEX app_agreements_say_ended ON app_agreements (look_at) WHERE say_ended;
GRANT SELECT (say_ended), UPDATE (say_ended) ON app_agreements TO taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_money_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT 'tell', p.tenant_id, p.id FROM app_payments p
    WHERE p.state = 'paid' AND p.told_at IS NULL AND p.gave_up_at IS NULL AND p.tell_next_at <= now()
    ORDER BY p.tell_next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'refund', r.tenant_id, r.id FROM app_payment_refunds r
    WHERE r.state IN ('due', 'short') AND r.next_at <= now()
    ORDER BY r.next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'hold', a.tenant_id, a.tenant_id FROM business_apps a
    WHERE a.pay_look_at <= now()
    ORDER BY a.pay_look_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'repeat', d.tenant_id, d.id FROM app_agreement_payments d
    WHERE d.next_at <= now()
    ORDER BY d.next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'over', g.tenant_id, g.id FROM app_agreements g
    WHERE (g.state = 'active' OR g.say_ended) AND g.look_at <= now()
    ORDER BY g.look_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  -- Of one agreement, the first the company has not answered to.
  (SELECT 'event', e.tenant_id, e.id FROM app_agreement_events e
    WHERE e.next_at <= now() AND NOT EXISTS (SELECT 1 FROM app_agreement_events b WHERE b.agreement_id = e.agreement_id AND b.n < e.n AND b.next_at IS NOT NULL)
    ORDER BY e.next_at LIMIT least(greatest(p_limit, 1), 200))
$$;

CREATE OR REPLACE FUNCTION taskiem_person_apps_forget(p_person uuid) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person forgets their own apps only' USING ERRCODE = '42501';
  END IF;
  -- The agreements first, as everything that changes them and their payments
  -- does.
  PERFORM 1 FROM app_agreements g WHERE g.person_id = p_person ORDER BY g.id FOR UPDATE;
  UPDATE app_requests r SET input = NULL, answer = NULL, needs = NULL, asked = NULL, person_id = NULL,
    state = CASE WHEN r.state IN ('asking', 'needs', 'paying', 'waiting') OR r.state = 'working' AND r.tries = 0 AND r.run_id IS NULL AND r.kind <> 'removed' THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_payments y SET person_id = NULL, why = CASE WHEN y.told_at IS NULL THEN y.why END, state = CASE WHEN y.state = 'asked' THEN 'cancelled' ELSE y.state END WHERE y.person_id = p_person;
  -- What they agreed to pay again and again ends with them, and each
  -- company is told.
  INSERT INTO app_agreement_events (id, tenant_id, agreement_id, what, why, amount_kobo)
    SELECT gen_random_uuid(), g.tenant_id, g.id, 'ended', 'removed', g.amount_kobo FROM app_agreements g WHERE g.person_id = p_person AND g.state = 'active';
  UPDATE app_agreement_payments d SET person_id = NULL,
    closed_at = CASE WHEN d.state IN ('planned', 'told', 'unpaid', 'skipped') THEN now() ELSE d.closed_at END,
    next_at = CASE WHEN d.state = 'paying' THEN d.next_at END,
    state = CASE WHEN d.state IN ('planned', 'told', 'unpaid') THEN 'cancelled' ELSE d.state END WHERE d.person_id = p_person;
  UPDATE app_agreements g SET person_id = NULL, look_at = NULL, say_ended = false,
    ended_at = CASE WHEN g.state = 'active' THEN now() ELSE g.ended_at END, ended_why = CASE WHEN g.state = 'active' THEN 'removed' ELSE g.ended_why END,
    state = CASE g.state WHEN 'active' THEN 'ended' WHEN 'asked' THEN 'cancelled' ELSE g.state END WHERE g.person_id = p_person;
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_money_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT 'tell', p.tenant_id, p.id FROM app_payments p
    WHERE p.state = 'paid' AND p.told_at IS NULL AND p.gave_up_at IS NULL AND p.tell_next_at <= now()
    ORDER BY p.tell_next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'refund', r.tenant_id, r.id FROM app_payment_refunds r
    WHERE r.state IN ('due', 'short') AND r.next_at <= now()
    ORDER BY r.next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'hold', a.tenant_id, a.tenant_id FROM business_apps a
    WHERE a.pay_look_at <= now()
    ORDER BY a.pay_look_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'repeat', d.tenant_id, d.id FROM app_agreement_payments d
    WHERE d.next_at <= now()
    ORDER BY d.next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'over', g.tenant_id, g.id FROM app_agreements g
    WHERE g.state = 'active' AND g.look_at <= now()
    ORDER BY g.look_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  -- Of one agreement, the first the company has not answered to.
  (SELECT 'event', e.tenant_id, e.id FROM app_agreement_events e
    WHERE e.next_at <= now() AND NOT EXISTS (SELECT 1 FROM app_agreement_events b WHERE b.agreement_id = e.agreement_id AND b.n < e.n AND b.next_at IS NOT NULL)
    ORDER BY e.next_at LIMIT least(greatest(p_limit, 1), 200))
$$;

CREATE OR REPLACE FUNCTION taskiem_person_apps_forget(p_person uuid) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE n bigint;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person forgets their own apps only' USING ERRCODE = '42501';
  END IF;
  UPDATE app_requests r SET input = NULL, answer = NULL, needs = NULL, asked = NULL, person_id = NULL,
    state = CASE WHEN r.state IN ('asking', 'needs', 'paying', 'waiting') OR r.state = 'working' AND r.tries = 0 AND r.run_id IS NULL AND r.kind <> 'removed' THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_payments y SET person_id = NULL, why = CASE WHEN y.told_at IS NULL THEN y.why END, state = CASE WHEN y.state = 'asked' THEN 'cancelled' ELSE y.state END WHERE y.person_id = p_person;
  -- What they agreed to pay again and again ends with them, and each
  -- company is told.
  INSERT INTO app_agreement_events (id, tenant_id, agreement_id, what, why, amount_kobo)
    SELECT gen_random_uuid(), g.tenant_id, g.id, 'ended', 'removed', g.amount_kobo FROM app_agreements g WHERE g.person_id = p_person AND g.state = 'active';
  UPDATE app_agreement_payments d SET person_id = NULL,
    closed_at = CASE WHEN d.state IN ('planned', 'told', 'unpaid', 'skipped') THEN now() ELSE d.closed_at END,
    next_at = CASE WHEN d.state = 'paying' THEN d.next_at END,
    state = CASE WHEN d.state IN ('planned', 'told', 'unpaid') THEN 'cancelled' ELSE d.state END WHERE d.person_id = p_person;
  UPDATE app_agreements g SET person_id = NULL, look_at = NULL,
    ended_at = CASE WHEN g.state = 'active' THEN now() ELSE g.ended_at END, ended_why = CASE WHEN g.state = 'active' THEN 'removed' ELSE g.ended_why END,
    state = CASE g.state WHEN 'active' THEN 'ended' WHEN 'asked' THEN 'cancelled' ELSE g.state END WHERE g.person_id = p_person;
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
-- +goose StatementEnd
DROP INDEX app_agreements_say_ended;
ALTER TABLE app_agreements DROP CONSTRAINT app_agreements_price_was, DROP COLUMN price_was_kobo, DROP COLUMN price_since, DROP COLUMN say_ended;
