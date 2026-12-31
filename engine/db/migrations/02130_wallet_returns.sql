-- Money sent back (docs/operator-console.md#money-to-send-back): what is in
-- a Taskiem wallet that nobody holds any more, returned to who paid it, or
-- to the person whose closed account it was. Two of the staff send it
-- (api/ops_returns.go); a job sees it through, each under one key at
-- iswallet, so it leaves once.
-- +goose Up
CREATE TABLE wallet_returns (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  alarm_id      uuid NOT NULL REFERENCES money_alarms (id),
  from_wallet   text NOT NULL,
  how           text NOT NULL CHECK (how IN ('wallet', 'bank')),
  to_tenant     uuid,                       -- how = wallet: whose it goes back to
  to_wallet     text,
  bank          text,                       -- how = bank: its name and the last digits
  last4         text CHECK (length(last4) = 4),
  account_name  text,                       -- as the bank says it
  sealed        text,                       -- the account, sealed (secrets.SealPlatform)
  kms_key       text,
  amount_kobo   bigint NOT NULL CHECK (amount_kobo > 0),
  state         text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'sending', 'sent', 'paid', 'failed')),
  provider_id   text,
  first_sent_at timestamptz,
  next_at       timestamptz,
  tries         int NOT NULL DEFAULT 0,
  error         text,
  asked_by      text NOT NULL,
  approved_by   text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  done_at       timestamptz,
  CHECK ((how = 'wallet') = (to_tenant IS NOT NULL AND to_wallet IS NOT NULL)),
  CHECK ((how = 'bank') = (last4 IS NOT NULL AND account_name IS NOT NULL)),
  CHECK (how = 'wallet' OR (sealed IS NULL) = (state IN ('paid', 'failed')))
);
-- One on its way, or gone, for each alarm.
CREATE UNIQUE INDEX wallet_returns_one ON wallet_returns (alarm_id) WHERE state IN ('sending', 'sent', 'paid');
CREATE INDEX wallet_returns_due ON wallet_returns (next_at) WHERE state IN ('sending', 'sent', 'paid');
ALTER TABLE wallet_returns ENABLE ROW LEVEL SECURITY;
ALTER TABLE wallet_returns FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON wallet_returns TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON wallet_returns TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON wallet_returns FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON wallet_returns TO taskiem_dispatch;

GRANT SELECT (account_name, mode, wallet_id) ON receive_money TO taskiem_dispatch;

-- +goose StatementBegin
-- Who holds or held a Taskiem wallet, by the wallet or by its tenant, the
-- one still open first. holder is the name on the wallet: only to check a
-- bank's name against (never shown).
CREATE FUNCTION taskiem_ops_wallet_holder(p_wallet text, p_tenant uuid)
RETURNS TABLE (tenant_id uuid, kind text, status text, name text, wallet_id text, mode text, holder text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT t.id, t.kind, t.status, t.name, r.wallet_id, r.mode, COALESCE(r.account_name, '')
    FROM receive_money r JOIN tenants t ON t.id = r.tenant_id
   WHERE (r.wallet_id = p_wallet OR p_wallet IS NULL AND r.tenant_id = p_tenant) ORDER BY t.status = 'deleted' LIMIT 1;
END $$;

-- An alarm nobody closed.
CREATE FUNCTION taskiem_ops_money_alarm(p_id uuid)
RETURNS TABLE (id uuid, kind text, ref text, tenant_id uuid, amount_kobo bigint, detail jsonb, raised_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT a.id, a.kind, a.ref, a.tenant_id, a.amount_kobo, a.detail, a.raised_at FROM money_alarms a WHERE a.id = p_id AND a.closed_at IS NULL;
END $$;

CREATE FUNCTION taskiem_ops_wallet_return_ask(p_alarm uuid, p_from text, p_how text, p_tenant uuid, p_wallet text, p_bank text, p_last4 text, p_name text,
  p_sealed text, p_kms text, p_kobo bigint, p_by text)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  -- One asked for before and never sent is over: its account is forgotten.
  UPDATE wallet_returns SET state = 'failed', error = 'asked for again', sealed = NULL, kms_key = NULL, done_at = now() WHERE alarm_id = p_alarm AND state = 'asked';
  INSERT INTO wallet_returns (alarm_id, from_wallet, how, to_tenant, to_wallet, bank, last4, account_name, sealed, kms_key, amount_kobo, asked_by)
  VALUES (p_alarm, p_from, p_how, p_tenant, p_wallet, p_bank, p_last4, p_name, p_sealed, p_kms, p_kobo, p_by) RETURNING id INTO v_id;
  RETURN v_id;
END $$;

-- A second person said yes: it goes. False when it was asked for again, or
-- went already.
CREATE FUNCTION taskiem_ops_wallet_return_go(p_id uuid, p_by text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE wallet_returns r SET state = 'sending', approved_by = p_by, next_at = now() WHERE r.id = p_id AND r.state = 'asked'
     AND EXISTS (SELECT 1 FROM money_alarms a WHERE a.id = r.alarm_id AND a.closed_at IS NULL);
  RETURN FOUND;
END $$;

-- The last one two people agreed to for each open alarm, as staff see them.
-- One only asked for waits in Requests.
CREATE FUNCTION taskiem_ops_wallet_returns()
RETURNS TABLE (alarm_id uuid, id uuid, how text, bank text, last4 text, account_name text, amount_kobo bigint, state text, error text, asked_by text, approved_by text, at timestamptz, went_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT DISTINCT ON (r.alarm_id) r.alarm_id, r.id, r.how, r.bank, r.last4, r.account_name, r.amount_kobo, r.state, r.error, r.asked_by, r.approved_by, COALESCE(r.done_at, r.first_sent_at, r.created_at), r.first_sent_at
    FROM wallet_returns r JOIN money_alarms a ON a.id = r.alarm_id AND a.closed_at IS NULL WHERE r.approved_by IS NOT NULL ORDER BY r.alarm_id, r.created_at DESC;
END $$;

-- Those to send or to ask after, each taken for two minutes; and those that
-- arrived, while their alarm is still open.
CREATE FUNCTION taskiem_wallet_returns_due(p_limit int)
RETURNS TABLE (id uuid, alarm_id uuid, from_wallet text, how text, to_tenant uuid, to_wallet text, bank text, last4 text, account_name text, sealed text, kms_key text,
  amount_kobo bigint, state text, provider_id text, first_sent_at timestamptz, tries int, approved_by text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  -- A request lapses after 7 days: the account it was for is forgotten.
  UPDATE wallet_returns w SET state = 'failed', error = 'lapsed', sealed = NULL, kms_key = NULL, done_at = now() WHERE w.state = 'asked' AND w.created_at < now() - interval '8 days';
  RETURN QUERY
  UPDATE wallet_returns r SET next_at = now() + interval '2 minutes'
   WHERE r.id IN (SELECT d.id FROM wallet_returns d WHERE d.next_at <= now() AND (d.state IN ('sending', 'sent')
                 OR d.state = 'paid' AND EXISTS (SELECT 1 FROM money_alarms a WHERE a.id = d.alarm_id AND a.closed_at IS NULL)) ORDER BY d.next_at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING r.id, r.alarm_id, r.from_wallet, r.how, r.to_tenant, r.to_wallet, r.bank, r.last4, r.account_name, r.sealed, r.kms_key, r.amount_kobo, r.state, r.provider_id, r.first_sent_at, r.tries, r.approved_by;
END $$;

-- It is about to be sent: written before, so a lost answer is known of.
CREATE FUNCTION taskiem_wallet_return_sending(p_id uuid)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE wallet_returns SET first_sent_at = COALESCE(first_sent_at, now()), tries = tries + 1 WHERE id = p_id AND state = 'sending';
END $$;

-- How it went: sent (with the bank), paid, failed, or, with the state as it
-- was, not known yet.
CREATE FUNCTION taskiem_wallet_return_went(p_id uuid, p_state text, p_provider text, p_error text)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE wallet_returns r SET state = p_state, provider_id = COALESCE(p_provider, r.provider_id), error = p_error,
      sealed = CASE WHEN p_state IN ('paid', 'failed') THEN NULL ELSE r.sealed END, kms_key = CASE WHEN p_state IN ('paid', 'failed') THEN NULL ELSE r.kms_key END,
      done_at = CASE WHEN p_state IN ('paid', 'failed') THEN now() END,
      next_at = now() + LEAST(interval '1 minute' * power(2, LEAST(r.tries, 6)), interval '1 hour')
   WHERE r.id = p_id AND r.state IN ('sending', 'sent');
END $$;

-- Two agreed on what iswallet told them of one whose end its records never
-- say: that it arrived, or that it did not. False when it ended meanwhile.
CREATE FUNCTION taskiem_ops_wallet_return_settle(p_id uuid, p_paid boolean)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE wallet_returns r SET state = CASE WHEN p_paid THEN 'paid' ELSE 'failed' END, error = CASE WHEN NOT p_paid THEN 'told' END,
         sealed = NULL, kms_key = NULL, done_at = now(), next_at = now()
   WHERE r.id = p_id AND r.state IN ('sending', 'sent') AND r.first_sent_at < now() - interval '1 day';
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_ops_wallet_holder(text, uuid)', 'taskiem_ops_money_alarm(uuid)',
    'taskiem_ops_wallet_return_ask(uuid, text, text, uuid, text, text, text, text, text, text, bigint, text)',
    'taskiem_ops_wallet_return_go(uuid, text)', 'taskiem_ops_wallet_returns()', 'taskiem_wallet_returns_due(integer)',
    'taskiem_wallet_return_sending(uuid)', 'taskiem_wallet_return_went(uuid, text, text, text)',
    'taskiem_ops_wallet_return_settle(uuid, boolean)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_wallet_return_settle(uuid, boolean);
DROP FUNCTION taskiem_wallet_return_went(uuid, text, text, text);
DROP FUNCTION taskiem_wallet_return_sending(uuid);
DROP FUNCTION taskiem_wallet_returns_due(integer);
DROP FUNCTION taskiem_ops_wallet_returns();
DROP FUNCTION taskiem_ops_wallet_return_go(uuid, text);
DROP FUNCTION taskiem_ops_wallet_return_ask(uuid, text, text, uuid, text, text, text, text, text, text, bigint, text);
DROP FUNCTION taskiem_ops_money_alarm(uuid);
DROP FUNCTION taskiem_ops_wallet_holder(text, uuid);
REVOKE SELECT (account_name, mode, wallet_id) ON receive_money FROM taskiem_dispatch;
DROP TABLE wallet_returns;
