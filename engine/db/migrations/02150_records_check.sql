-- The daily check of Taskiem's records against what iswallet and Paystack
-- hold (docs/operator-console.md#records): one row for each wallet and day,
-- and one a day for what businesses paid Taskiem through Paystack. A job
-- fills them (api/ops_records.go); only staff read them.
-- +goose Up
CREATE TABLE money_checks (
  day        date NOT NULL,                 -- in Lagos
  source     text NOT NULL CHECK (source IN ('iswallet', 'paystack')),
  tenant_id  uuid,                          -- whose wallet; null: Paystack
  wallet_id  text NOT NULL DEFAULT '',
  mode       text NOT NULL DEFAULT 'live',
  state      text NOT NULL DEFAULT 'due' CHECK (state IN ('due', 'agrees', 'differs', 'failed')),
  looks      int NOT NULL DEFAULT 0,
  next_at    timestamptz DEFAULT now(),     -- null: not looked at again by itself
  sums       jsonb NOT NULL DEFAULT '{}',
  found      jsonb NOT NULL DEFAULT '[]',   -- each difference: what, which way, how much, when
  kobo       bigint NOT NULL DEFAULT 0,     -- what the differences add up to
  fault      text,                          -- why it could not be looked at, a kind: never a company's words
  checked_at timestamptz,
  UNIQUE NULLS NOT DISTINCT (day, source, tenant_id),
  CHECK ((source = 'iswallet') = (tenant_id IS NOT NULL))
);
CREATE INDEX money_checks_due ON money_checks (next_at) WHERE next_at IS NOT NULL;
CREATE INDEX money_checks_wrong ON money_checks (day) WHERE state IN ('differs', 'failed');
ALTER TABLE money_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_checks FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON money_checks TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON money_checks TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON money_checks FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON money_checks TO taskiem_dispatch;

ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check;
ALTER TABLE money_alarms ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ'));


-- What to look at now: p_day's rows are made the first time, one for each
-- wallet in use then, with those of days in the last week the job missed.
-- Each is taken for ten minutes.
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_checks_due(p_day date, p_mode text, p_paystack boolean, p_limit integer)
RETURNS TABLE (day date, source text, tenant_id uuid, wallet_id text, mode text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  -- Not before the first day ever looked at.
  v_from timestamp := GREATEST(LEAST((SELECT min(c.day) FROM money_checks c), p_day), p_day - 6);
BEGIN
  PERFORM taskiem_platform_check();
  IF p_mode <> '' THEN
    INSERT INTO money_checks (day, source, tenant_id, wallet_id, mode)
    SELECT g.day::date, 'iswallet', r.tenant_id, r.wallet_id, r.mode FROM generate_series(v_from, p_day::timestamp, interval '1 day') g(day), receive_money r
     WHERE r.mode = p_mode AND r.created_at < (g.day + interval '1 day') AT TIME ZONE 'Africa/Lagos'
    ON CONFLICT DO NOTHING;
  END IF;
  IF p_paystack THEN
    INSERT INTO money_checks (day, source) SELECT g.day::date, 'paystack' FROM generate_series(v_from, p_day::timestamp, interval '1 day') g(day) ON CONFLICT DO NOTHING;
  END IF;
  DELETE FROM money_checks c WHERE c.day < p_day - 400;
  RETURN QUERY
  UPDATE money_checks c SET next_at = now() + interval '10 minutes'
   WHERE (c.day, c.source, COALESCE(c.tenant_id, '00000000-0000-0000-0000-000000000000')) IN (
     SELECT d.day, d.source, COALESCE(d.tenant_id, '00000000-0000-0000-0000-000000000000') FROM money_checks d
      WHERE d.next_at <= now() ORDER BY d.next_at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING c.day, c.source, c.tenant_id, c.wallet_id, c.mode;
END $$;

-- What a look found. One that differs is looked at once more two hours
-- later, when what was late has come; one that could not be looked at, every
-- hour for a day.
CREATE FUNCTION taskiem_money_check_done(p_day date, p_source text, p_tenant uuid, p_state text, p_sums jsonb, p_found jsonb, p_kobo bigint, p_fault text)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE money_checks c SET looks = c.looks + 1, state = p_state, sums = p_sums, found = p_found, kobo = p_kobo, fault = p_fault, checked_at = now(),
         next_at = CASE WHEN p_state = 'differs' AND c.looks < 1 THEN now() + interval '2 hours'
                        WHEN p_state = 'failed' AND c.looks < 24 THEN now() + interval '1 hour' END
   WHERE c.day = p_day AND c.source = p_source AND c.tenant_id IS NOT DISTINCT FROM p_tenant;
END $$;

-- The days all looked at, with something still wrong: what the alarm says.
CREATE FUNCTION taskiem_money_checks_wrong()
RETURNS TABLE (day date, source text, differ bigint, failed bigint, kobo bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.day, c.source, count(*) FILTER (WHERE c.state = 'differs'), count(*) FILTER (WHERE c.state = 'failed'), COALESCE(sum(c.kobo) FILTER (WHERE c.state = 'differs'), 0)::bigint
    FROM money_checks c WHERE c.day > current_date - 10 GROUP BY c.day, c.source
  HAVING bool_and(c.next_at IS NULL) AND bool_or(c.state IN ('differs', 'failed'));
END $$;

-- The last days, for staff.
CREATE FUNCTION taskiem_ops_money_checks(p_days integer)
RETURNS TABLE (day date, source text, looked bigint, agree bigint, differ bigint, failed bigint, waiting bigint, kobo bigint,
               their_in bigint, their_in_kobo bigint, our_in bigint, our_in_kobo bigint, their_out bigint, their_out_kobo bigint, our_out bigint, our_out_kobo bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.day, c.source, count(*) FILTER (WHERE c.looks > 0), count(*) FILTER (WHERE c.state = 'agrees'), count(*) FILTER (WHERE c.state = 'differs'),
         count(*) FILTER (WHERE c.state = 'failed'), count(*) FILTER (WHERE c.next_at IS NOT NULL), COALESCE(sum(c.kobo) FILTER (WHERE c.state = 'differs'), 0)::bigint,
         COALESCE(sum((c.sums->>'their_in')::bigint), 0)::bigint, COALESCE(sum((c.sums->>'their_in_kobo')::bigint), 0)::bigint,
         COALESCE(sum((c.sums->>'our_in')::bigint), 0)::bigint, COALESCE(sum((c.sums->>'our_in_kobo')::bigint), 0)::bigint,
         COALESCE(sum((c.sums->>'their_out')::bigint), 0)::bigint, COALESCE(sum((c.sums->>'their_out_kobo')::bigint), 0)::bigint,
         COALESCE(sum((c.sums->>'our_out')::bigint), 0)::bigint, COALESCE(sum((c.sums->>'our_out_kobo')::bigint), 0)::bigint
    FROM money_checks c WHERE c.day > current_date - LEAST(p_days, 90) - 1 GROUP BY c.day, c.source ORDER BY c.day DESC, c.source;
END $$;

-- Those that differ or could not be looked at, the latest day first; one,
-- given its day, source and wallet's tenant.
CREATE FUNCTION taskiem_ops_money_checks_wrong(p_day date, p_source text, p_tenant uuid)
RETURNS TABLE (day date, source text, tenant_id uuid, tenant_name text, person uuid, wallet_id text, mode text, state text, found jsonb, kobo bigint, fault text, checked_at timestamptz, again boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.day, c.source, c.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, m.user_id, c.wallet_id, c.mode, c.state, c.found, c.kobo, c.fault, c.checked_at, c.next_at IS NOT NULL
    FROM money_checks c LEFT JOIN tenants t ON t.id = c.tenant_id LEFT JOIN money_spaces m ON m.tenant_id = c.tenant_id
   WHERE CASE WHEN p_day IS NULL THEN c.state IN ('differs', 'failed') AND c.day > current_date - 31
              ELSE c.day = p_day AND c.source = p_source AND c.tenant_id IS NOT DISTINCT FROM p_tenant END
   ORDER BY c.day DESC, c.kobo DESC, c.tenant_id LIMIT 200;
END $$;

-- Which businesses to read plan payments of, for the check: those of these
-- references, and those with one that went through and was begun in the week
-- before p_to. The payments themselves are read as each business.
CREATE FUNCTION taskiem_ops_plan_payers(p_provider text, p_refs text[], p_to timestamptz)
RETURNS SETOF uuid LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT DISTINCT b.tenant_id FROM billing_payments b
   WHERE b.provider = p_provider AND (b.reference = ANY (p_refs) OR b.status = 'success' AND b.created_at >= p_to - interval '7 days' AND b.created_at < p_to);
END $$;

-- What staff sent back out of a wallet (02130) is no movement of its
-- holder's own log.
CREATE FUNCTION taskiem_ops_wallet_returned(p_wallet text, p_from timestamptz, p_to timestamptz)
RETURNS TABLE (amount_kobo bigint, at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT r.amount_kobo, r.first_sent_at FROM wallet_returns r
   WHERE r.from_wallet = p_wallet AND r.state IN ('sending', 'sent', 'paid') AND r.first_sent_at >= p_from AND r.first_sent_at < p_to;
END $$;

DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_money_checks_due(date, text, boolean, integer)', 'taskiem_money_check_done(date, text, uuid, text, jsonb, jsonb, bigint, text)',
    'taskiem_money_checks_wrong()', 'taskiem_ops_money_checks(integer)', 'taskiem_ops_money_checks_wrong(date, text, uuid)',
    'taskiem_ops_plan_payers(text, text[], timestamptz)', 'taskiem_ops_wallet_returned(text, timestamptz, timestamptz)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_wallet_returned(text, timestamptz, timestamptz), taskiem_ops_plan_payers(text, text[], timestamptz),
  taskiem_ops_money_checks_wrong(date, text, uuid), taskiem_ops_money_checks(integer), taskiem_money_checks_wrong(),
  taskiem_money_check_done(date, text, uuid, text, jsonb, jsonb, bigint, text), taskiem_money_checks_due(date, text, boolean, integer);
DELETE FROM money_alarms WHERE kind = 'records_differ';
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check;
ALTER TABLE money_alarms ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet'));
DROP TABLE money_checks;
