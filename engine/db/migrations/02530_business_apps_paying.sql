-- Business apps, paying (docs/spec/business-apps.md §14, phase A3;
-- docs/contracts/app-v1.md, "Being paid"): a company's system asks to be
-- paid, the person pays from their Taskiem wallet or by bank transfer, and
-- the company is told until it answers.
--
-- What is kept is the payment: how much, what for, the company's own number
-- for it, whether it was paid and whether the company said so. Never what it
-- is for at the company: its balance stays the company's.
--
-- * app_payments: one request to be paid. Its id is the payment's number the
--   company is told (pay_…), the same each time. The company's own number
--   (ref) is one payment for one person: asked again while it is open, the
--   new one takes its place. Telling the company is a column, not a thing in
--   a server's memory: a server that stops between paid and told loses
--   nothing.
-- * app_payment_refunds: money the company sends back out of its own wallet,
--   once for each ref of its own; or that Taskiem sends back of a payment
--   that came twice, or short.
-- * you_pays gains the kind app (a payment from the wallet on You), with the
--   most the person lets this app be paid in a day.
-- * customer_invoice_accounts gains the fourth owner app_payment_id: the
--   account number made for one payment by transfer.
-- * person_apps.day_limit_kobo: that most, 50,000 naira to start.

-- +goose Up
CREATE TABLE app_payments (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  -- NULL once the person deleted their account.
  person_id     uuid REFERENCES users(id) ON DELETE SET NULL,
  customer_id   text NOT NULL,
  -- The request it was asked in, and the turn telling the company is.
  request_id    uuid NOT NULL,
  turn          int NOT NULL CHECK (turn BETWEEN 1 AND 101),
  command       text NOT NULL DEFAULT '',
  language      text NOT NULL DEFAULT 'en',
  ref           text NOT NULL CHECK (char_length(ref) BETWEEN 1 AND 64),
  what_for      text NOT NULL CHECK (char_length(what_for) BETWEEN 1 AND 40),
  amount_kobo   bigint NOT NULL CHECK (amount_kobo >= 100),
  -- asked, declined (not now), cancelled (another took its place, or the
  -- app was removed), paid.
  state         text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'declined', 'cancelled', 'paid')),
  until         timestamptz NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now(),
  -- Once paid: how, the line in the company's money log, and the payment on
  -- the person's own side (their receipt).
  paid_at       timestamptz,
  -- What came: at least what was asked.
  paid_kobo     bigint,
  paid_how      text CHECK (paid_how IN ('wallet', 'transfer')),
  entry_id      uuid,
  payer_payment uuid,
  late          boolean NOT NULL DEFAULT false,
  -- Telling the company: until it answered (told_at) or a day went by
  -- (gave_up_at). alerted_at: its own people were told.
  tell_next_at  timestamptz,
  tell_tries    int NOT NULL DEFAULT 0,
  told_at       timestamptz,
  alerted_at    timestamptz,
  gave_up_at    timestamptz,
  why           text CHECK (char_length(why) <= 500),
  CHECK ((state = 'paid') = (paid_at IS NOT NULL)),
  CHECK ((state = 'paid') = (paid_kobo IS NOT NULL))
);
CREATE UNIQUE INDEX app_payments_ref ON app_payments (tenant_id, customer_id, ref) WHERE state = 'asked';
CREATE INDEX app_payments_paid ON app_payments (tenant_id, customer_id, ref) WHERE state = 'paid';
CREATE INDEX app_payments_list ON app_payments (tenant_id, created_at DESC);
CREATE INDEX app_payments_request ON app_payments (request_id);
CREATE INDEX app_payments_person ON app_payments (person_id) WHERE person_id IS NOT NULL;
CREATE INDEX app_payments_due ON app_payments (tell_next_at) WHERE state = 'paid' AND told_at IS NULL AND gave_up_at IS NULL;

CREATE TABLE app_payment_refunds (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  payment_id    uuid NOT NULL REFERENCES app_payments(id),
  -- The company's own number for it; Taskiem's own begin with "taskiem:".
  ref           text NOT NULL CHECK (char_length(ref) BETWEEN 1 AND 80),
  amount_kobo   bigint NOT NULL CHECK (amount_kobo > 0),
  -- The money that came in it is of.
  entry_id      uuid NOT NULL,
  reason        text NOT NULL DEFAULT 'company' CHECK (reason IN ('company', 'twice', 'wrong_amount')),
  -- due, short (the company's wallet has too little: it goes by itself once
  -- there is more), sent, by_hand (no wallet to send it to, or the wallet
  -- refused: the company sends it itself).
  state         text NOT NULL DEFAULT 'due' CHECK (state IN ('due', 'short', 'sent', 'by_hand')),
  short_kobo    bigint,
  attempt       int NOT NULL DEFAULT 1,
  -- Asked of the wallet, and not yet known to have gone.
  asked_at      timestamptz,
  payout_ref    text,
  tries         int NOT NULL DEFAULT 0,
  next_at       timestamptz NOT NULL DEFAULT now(),
  created_at    timestamptz NOT NULL DEFAULT now(),
  sent_at       timestamptz,
  UNIQUE (payment_id, ref)
);
CREATE INDEX app_payment_refunds_due ON app_payment_refunds (next_at) WHERE state IN ('due', 'short');
CREATE INDEX app_payment_refunds_tenant ON app_payment_refunds (tenant_id, created_at DESC);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['app_payments', 'app_payment_refunds'] LOOP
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
CREATE POLICY person_reads ON app_payments FOR SELECT TO taskiem_app
  USING (person_id = taskiem_person_scope() AND (taskiem_person_business() IS NULL OR tenant_id = taskiem_person_business()));
GRANT SELECT (id, tenant_id, person_id, state, tell_next_at, told_at, gave_up_at, why), UPDATE (person_id, state, why) ON app_payments TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, state, next_at) ON app_payment_refunds TO taskiem_dispatch;

ALTER TABLE app_requests DROP CONSTRAINT app_requests_state_check,
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'needs', 'paying', 'working', 'waiting', 'done', 'sorry', 'trouble', 'unknown', 'cancelled'));
ALTER TABLE person_apps ADD COLUMN day_limit_kobo bigint NOT NULL DEFAULT 5000000 CHECK (day_limit_kobo BETWEEN 0 AND 100000000000);
ALTER TABLE you_pays DROP CONSTRAINT you_pays_kind_check,
  ADD CONSTRAINT you_pays_kind_check CHECK (kind IN ('order', 'invoice', 'share', 'app')),
  ADD COLUMN day_limit_kobo bigint;
ALTER TABLE customer_invoice_accounts ADD COLUMN app_payment_id uuid REFERENCES app_payments(id),
  DROP CONSTRAINT customer_invoice_accounts_one_owner,
  ADD CONSTRAINT customer_invoice_accounts_one_owner CHECK (num_nonnulls(invoice_id, order_id, customer_link_id, app_payment_id) = 1),
  ADD CONSTRAINT customer_invoice_accounts_app_seq UNIQUE (app_payment_id, kind, seq);
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ', 'app_untold'));

-- What is due in any business: a company to tell of a payment, or money to
-- send back. For the server's own round, in no one's scope: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_money_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT 'tell', p.tenant_id, p.id FROM app_payments p
    WHERE p.state = 'paid' AND p.told_at IS NULL AND p.gave_up_at IS NULL AND p.tell_next_at <= now()
    ORDER BY p.tell_next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'refund', r.tenant_id, r.id FROM app_payment_refunds r
    WHERE r.state IN ('due', 'short') AND r.next_at <= now()
    ORDER BY r.next_at LIMIT least(greatest(p_limit, 1), 200))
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
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
CREATE OR REPLACE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  -- An answer that came later is kept 7 days from when it came.
  WITH r AS (UPDATE app_requests SET input = NULL, needs = NULL, asked = NULL, why = NULL, answer = CASE WHEN ended_at >= now() - interval '7 days' THEN answer END
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR needs IS NOT NULL OR asked IS NOT NULL OR why IS NOT NULL OR answer IS NOT NULL AND COALESCE(ended_at, created_at) < now() - interval '7 days') RETURNING 1),
       -- What the company said to a payment, in its own words.
       y AS (UPDATE app_payments SET why = NULL WHERE why IS NOT NULL AND COALESCE(told_at, gave_up_at) < now() - interval '7 days' RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM y) + (SELECT count(*) FROM c)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_money_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_money_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_money_due(int) TO taskiem_app;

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
    state = CASE WHEN r.state IN ('asking', 'needs', 'waiting') OR r.state = 'working' AND r.tries = 0 AND r.run_id IS NULL AND r.kind <> 'removed' THEN 'cancelled' ELSE r.state END WHERE r.person_id = p_person;
  UPDATE app_customers c SET home = NULL, account = NULL, removed_at = COALESCE(c.removed_at, now()) WHERE c.person_id = p_person;
  DELETE FROM person_apps p WHERE p.person_id = p_person;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
CREATE OR REPLACE FUNCTION taskiem_app_sealed_purge() RETURNS bigint
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  -- An answer that came later is kept 7 days from when it came.
  WITH r AS (UPDATE app_requests SET input = NULL, needs = NULL, asked = NULL, why = NULL, answer = CASE WHEN ended_at >= now() - interval '7 days' THEN answer END
              WHERE created_at < now() - interval '7 days' AND (input IS NOT NULL OR needs IS NOT NULL OR asked IS NOT NULL OR why IS NOT NULL OR answer IS NOT NULL AND COALESCE(ended_at, created_at) < now() - interval '7 days') RETURNING 1),
       c AS (UPDATE app_customers SET home = NULL WHERE home_at < now() - interval '7 days' AND home IS NOT NULL RETURNING 1)
  SELECT (SELECT count(*) FROM r) + (SELECT count(*) FROM c)
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_app_money_due(int);
DELETE FROM money_alarms WHERE kind = 'app_untold';
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ'));
DELETE FROM customer_invoice_accounts WHERE app_payment_id IS NOT NULL;
ALTER TABLE customer_invoice_accounts DROP CONSTRAINT customer_invoice_accounts_app_seq, DROP CONSTRAINT customer_invoice_accounts_one_owner,
  DROP COLUMN app_payment_id,
  ADD CONSTRAINT customer_invoice_accounts_one_owner CHECK (num_nonnulls(invoice_id, order_id, customer_link_id) = 1);
DELETE FROM you_pays WHERE kind = 'app';
ALTER TABLE you_pays DROP COLUMN day_limit_kobo, DROP CONSTRAINT you_pays_kind_check,
  ADD CONSTRAINT you_pays_kind_check CHECK (kind IN ('order', 'invoice', 'share'));
ALTER TABLE person_apps DROP COLUMN day_limit_kobo;
UPDATE app_requests SET state = 'cancelled' WHERE state = 'paying';
ALTER TABLE app_requests DROP CONSTRAINT app_requests_state_check,
  ADD CONSTRAINT app_requests_state_check CHECK (state IN ('asking', 'needs', 'working', 'waiting', 'done', 'sorry', 'trouble', 'unknown', 'cancelled'));
DROP TABLE app_payment_refunds;
DROP TABLE app_payments;
