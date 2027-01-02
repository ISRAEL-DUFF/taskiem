-- Business apps, repeated payments (docs/spec/business-apps.md §14.5;
-- docs/contracts/app-v1.md, "Repeated payments"): a person agrees once, with
-- their Taskiem PIN, and each later payment goes by itself from their
-- Taskiem wallet, never over what they agreed, never before they were told a
-- day ahead, never after its last day.
--
-- * app_agreements: what was asked, and what the person agreed to. What it
--   says is never changed but by their yes: a new price waits beside it.
-- * app_agreement_payments: each payment of it, one for each of its dates
--   (or of its periods, when the company asks each time): what it is, when
--   the person is told, and what became of it. next_at is when the server's
--   round is to do the next thing, so a server that stops loses nothing.
-- * app_agreement_events: what the company's system is told, until it
--   answers, in order.
-- * app_payments.agreement_id: the payment it was made with. Nobody but the
--   round pays one of these.

-- +goose Up
CREATE TABLE app_agreements (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  -- NULL once the person deleted their account.
  person_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  customer_id   text NOT NULL,
  -- The request it was asked in.
  request_id    uuid NOT NULL,
  command       text NOT NULL DEFAULT '',
  language      text NOT NULL DEFAULT 'en',
  plan          text NOT NULL DEFAULT '',
  -- The app and the company as they were named, for who reads it after the
  -- app is gone.
  handle        text NOT NULL,
  app_name      text NOT NULL,
  company       text NOT NULL,
  ref           text NOT NULL CHECK (char_length(ref) BETWEEN 1 AND 64),
  what_for      text NOT NULL CHECK (char_length(what_for) BETWEEN 1 AND 40),
  -- Who starts each payment: date (Taskiem) or ask (the company).
  starts        text NOT NULL CHECK (starts IN ('date', 'ask')),
  amount_kobo   bigint NOT NULL CHECK (amount_kobo >= 100),
  every         text NOT NULL CHECK (every IN ('week', 'month', 'term')),
  months        int NOT NULL CHECK (months BETWEEN 1 AND 12),
  pay_day       int NOT NULL DEFAULT 0 CHECK (pay_day BETWEEN 0 AND 31),
  first_is      text NOT NULL DEFAULT '' CHECK (first_is IN ('', 'full', 'days_left')),
  first_kobo    bigint NOT NULL DEFAULT 0 CHECK (first_kobo >= 0),
  state         text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'declined', 'cancelled', 'active', 'ended')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  until         timestamptz NOT NULL,
  -- Once agreed: the day it started, and the last day it is for.
  agreed_at     timestamptz,
  agreed_with   text CHECK (agreed_with IN ('pin', 'passkey', 'fingerprint')),
  joined_on     date,
  ends_on       date,
  -- When the round is to end it, when no payment of it does.
  look_at       timestamptz,
  ended_at      timestamptz,
  ended_why     text CHECK (ended_why IN ('stopped', 'removed', 'new_price', 'finished', 'company', 'closed')),
  -- A new price the company asks for: from a payment's date, and whether
  -- the person agreed.
  price_kobo    bigint CHECK (price_kobo >= 100),
  price_from    date,
  price_why     text CHECK (char_length(price_why) <= 60),
  price_ok      boolean,
  price_told_at timestamptz,
  CHECK ((state IN ('active', 'ended')) = (agreed_at IS NOT NULL)),
  CHECK ((state = 'ended') = (ended_at IS NOT NULL)),
  CHECK ((price_kobo IS NULL) = (price_from IS NULL))
);
CREATE UNIQUE INDEX app_agreements_ref ON app_agreements (tenant_id, customer_id, ref) WHERE state IN ('asked', 'active');
CREATE INDEX app_agreements_list ON app_agreements (tenant_id, created_at DESC);
CREATE INDEX app_agreements_person ON app_agreements (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX app_agreements_request ON app_agreements (request_id);
CREATE INDEX app_agreements_look ON app_agreements (look_at) WHERE state = 'active' AND look_at IS NOT NULL;

CREATE TABLE app_agreement_payments (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  agreement_id  uuid NOT NULL REFERENCES app_agreements(id),
  person_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  -- Which of its dates, or periods: 0 is the one made as they agreed.
  seq           int NOT NULL CHECK (seq >= 0),
  on_day        date NOT NULL,
  amount_kobo   bigint NOT NULL CHECK (amount_kobo >= 100),
  what_for      text NOT NULL CHECK (char_length(what_for) BETWEEN 1 AND 40),
  -- The company's own number for it, when it asked for it.
  ref           text CHECK (char_length(ref) BETWEEN 1 AND 64),
  -- planned (the person was not told yet), told, paying, unpaid (tried
  -- again), skipped; and over: paid, missed, cancelled.
  state         text NOT NULL DEFAULT 'planned' CHECK (state IN ('planned', 'told', 'paying', 'unpaid', 'skipped', 'paid', 'missed', 'cancelled')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  told_at       timestamptz,
  -- Not before; and once tried, until when it is tried again.
  pay_at        timestamptz,
  try_until     timestamptz,
  tries         int NOT NULL DEFAULT 0,
  -- What the round does next, and when; NULL: nothing.
  next_at       timestamptz,
  payment_id    uuid REFERENCES app_payments(id),
  -- Why it was not paid: no_money, limit, no_wallet or not_possible.
  why           text CHECK (char_length(why) <= 40),
  closed_at     timestamptz
);
CREATE UNIQUE INDEX app_agreement_payments_one ON app_agreement_payments (agreement_id, seq) WHERE state NOT IN ('missed', 'cancelled');
CREATE UNIQUE INDEX app_agreement_payments_ref ON app_agreement_payments (tenant_id, agreement_id, ref) WHERE ref IS NOT NULL;
CREATE INDEX app_agreement_payments_due ON app_agreement_payments (next_at) WHERE next_at IS NOT NULL;
CREATE INDEX app_agreement_payments_person ON app_agreement_payments (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX app_agreement_payments_payment ON app_agreement_payments (payment_id) WHERE payment_id IS NOT NULL;

CREATE TABLE app_agreement_events (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  agreement_id  uuid NOT NULL REFERENCES app_agreements(id),
  -- In the order they came.
  n             bigint GENERATED ALWAYS AS IDENTITY,
  what          text NOT NULL CHECK (what IN ('agreed', 'new_price', 'skipped', 'not_skipped', 'unpaid', 'ended')),
  why           text CHECK (char_length(why) <= 40),
  amount_kobo   bigint NOT NULL,
  on_day        date,
  payment_ref   text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  tries         int NOT NULL DEFAULT 0,
  next_at       timestamptz DEFAULT now(),
  told_at       timestamptz,
  trouble       text CHECK (char_length(trouble) <= 500)
);
CREATE INDEX app_agreement_events_due ON app_agreement_events (next_at) WHERE next_at IS NOT NULL;
CREATE INDEX app_agreement_events_agreement ON app_agreement_events (agreement_id, n);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['app_agreements', 'app_agreement_payments', 'app_agreement_events'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
    EXECUTE format('CREATE POLICY tenant_isolation ON %I TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()))', t);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE ON %I TO taskiem_app', t);
  END LOOP;
END
$$;
-- +goose StatementEnd
CREATE POLICY person_reads ON app_agreements FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
CREATE POLICY person_reads ON app_agreement_payments FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
GRANT SELECT (id, tenant_id, person_id, state, look_at, amount_kobo, ends_on, ended_at, ended_why), UPDATE (person_id, state, ended_at, ended_why, look_at) ON app_agreements TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, agreement_id, person_id, state, next_at, closed_at), UPDATE (person_id, state, next_at, closed_at) ON app_agreement_payments TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, agreement_id, n, next_at), INSERT (id, tenant_id, agreement_id, what, why, amount_kobo) ON app_agreement_events TO taskiem_dispatch;

ALTER TABLE app_payments ADD COLUMN agreement_id uuid REFERENCES app_agreements(id);
CREATE INDEX app_payments_agreement ON app_payments (agreement_id) WHERE agreement_id IS NOT NULL;
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked', 'tell', 'choices', 'call', 'repeat'));
ALTER TABLE payments DROP CONSTRAINT payments_confirmed_with_check,
  ADD CONSTRAINT payments_confirmed_with_check CHECK (confirmed_with IN ('passkey', 'pin', 'fingerprint', 'agreement'));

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

-- +goose Down
-- +goose StatementBegin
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
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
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
$$;
-- +goose StatementEnd
UPDATE payments SET confirmed_with = NULL WHERE confirmed_with = 'agreement';
ALTER TABLE payments DROP CONSTRAINT payments_confirmed_with_check,
  ADD CONSTRAINT payments_confirmed_with_check CHECK (confirmed_with IN ('passkey', 'pin', 'fingerprint'));
-- A payment of one keeps its request, which is a command's again.
UPDATE app_requests SET kind = 'command' WHERE kind = 'repeat';
ALTER TABLE app_requests DROP CONSTRAINT app_requests_kind_check,
  ADD CONSTRAINT app_requests_kind_check CHECK (kind IN ('command', 'added', 'removed', 'try', 'link', 'stopped', 'unlinked', 'tell', 'choices', 'call'));
ALTER TABLE app_payments DROP COLUMN agreement_id;
DROP TABLE app_agreement_events;
DROP TABLE app_agreement_payments;
DROP TABLE app_agreements;
