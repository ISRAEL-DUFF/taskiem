-- Airtime, data, electricity and TV; bills between linked businesses; and
-- riders' pay and cash that stand still (docs/operator-console.md#airtime-and-bills,
-- #rider-pay), for staff: counts, states and times. What one purchase is, is
-- read in its own business's or person's scope (api/ops_bills.go).
-- +goose Up
CREATE POLICY purchases ON payments FOR SELECT TO taskiem_dispatch USING (kind = 'bill');
GRANT SELECT (id, kind, created_at, reason) ON payments TO taskiem_dispatch;
CREATE INDEX payments_purchases ON payments (created_at) WHERE kind = 'bill';
CREATE POLICY dispatch ON payment_bills FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (payment_id, category, biller_name) ON payment_bills TO taskiem_dispatch;
CREATE POLICY dispatch ON rider_payouts FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, net_kobo, status, run_id, created_at) ON rider_payouts TO taskiem_dispatch;
CREATE INDEX rider_payouts_pending ON rider_payouts (created_at) WHERE status = 'pending';
CREATE POLICY dispatch ON rider_cash_late FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, rider_id, since) ON rider_cash_late TO taskiem_dispatch;
GRANT SELECT (rider_id, amount_kobo, paid_kobo) ON rider_remittances TO taskiem_dispatch;

-- How each biller does over the last seven days, and the last one: bought,
-- delivered, and not; "theirs" are those the buyer's side stopped (the
-- wallet's money or its limit, a number the biller does not know, a hold),
-- which say nothing of the biller. The sentences are the connector's and the
-- wallet's own (connectors/iswallet, api/you_pay.go, engine/payouts); one
-- this does not know counts against the biller.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_purchases()
RETURNS TABLE (category text, biller text, week bigint, week_failed bigint, week_theirs bigint, day bigint, day_failed bigint, day_theirs bigint,
               waiting bigint, oldest timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH p AS (
    SELECT b.category AS c, b.biller_name AS n, x.created_at AS at, x.created_at > now() - interval '1 day' AS today,
           x.status IN ('sending', 'unknown') AND x.created_at < now() - interval '1 hour' AS waits,
           x.status = 'failed' AS bad,
           COALESCE(x.reason, '') = ANY (ARRAY[
             'The biller does not know that number. Nothing was taken.',
             'There is not enough money in the wallet.',
             'The wallet''s limit is reached. Nothing was taken.',
             'Your wallet''s limit for today is reached: nothing left your wallet.',
             'Your wallet does not hold enough for it and the bank''s fee: nothing left your wallet.',
             'Taskiem has paused payments out for everyone for now. Nothing was sent. Try again once they are back on.',
             'Taskiem has paused payments out of this account. Nothing was sent. Write to Taskiem''s support to know why.']) AS buyers
      FROM payments x JOIN payment_bills b ON b.payment_id = x.id
     WHERE x.kind = 'bill' AND x.created_at > now() - interval '7 days' AND x.status IN ('sending', 'paid', 'failed', 'unknown', 'reversed'))
  SELECT p.c, p.n, count(*), count(*) FILTER (WHERE p.bad AND NOT p.buyers), count(*) FILTER (WHERE p.bad AND p.buyers),
         count(*) FILTER (WHERE p.today), count(*) FILTER (WHERE p.today AND p.bad AND NOT p.buyers), count(*) FILTER (WHERE p.today AND p.bad AND p.buyers),
         count(*) FILTER (WHERE p.waits), min(p.at) FILTER (WHERE p.waits)
    FROM p GROUP BY p.c, p.n ORDER BY p.c, count(*) DESC, p.n LIMIT 200;
END
$$;
-- +goose StatementEnd

-- Whose the purchases between two ids are: a receipt shows the first twelve
-- characters of one.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_purchase_of(p_from uuid, p_to uuid) RETURNS TABLE (payment_id uuid, tenant_id uuid, person uuid)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT p.id, p.tenant_id, s.user_id FROM payments p LEFT JOIN money_spaces s ON s.tenant_id = p.tenant_id
   WHERE p.kind = 'bill' AND p.id BETWEEN p_from AND p_to ORDER BY p.id LIMIT 5;
END
$$;
-- +goose StatementEnd

-- Bills between linked businesses, paid from Taskiem: how many stand where.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_link_bills()
RETURNS TABLE (paid bigint, late bigint, unknown bigint, unmatched bigint, oldest timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT count(*) FILTER (WHERE x.w = 'paid'), count(*) FILTER (WHERE x.w = 'late'), count(*) FILTER (WHERE x.w = 'unknown'), count(*) FILTER (WHERE x.w = 'unmatched'),
         min(x.at) FILTER (WHERE x.w <> 'paid')
    FROM (SELECT b.created_at AS at, CASE
             WHEN b.status = 'unknown' THEN 'unknown'
             WHEN b.status = 'pending' AND b.created_at < now() - interval '1 day' THEN 'late'
             WHEN b.status = 'paid' AND b.paired_at IS NULL AND b.sent_at < now() - interval '3 days' AND b.sent_at > now() - interval '90 days' THEN 'unmatched'
             WHEN b.status = 'paid' AND b.created_at > now() - interval '30 days' THEN 'paid' END AS w
            FROM bill_payments b JOIN tenants t ON t.id = b.tenant_id AND t.status <> 'deleted') x;
END
$$;
-- +goose StatementEnd

-- Orders and invoices people paid from their Taskiem wallets, in 30 days:
-- counted; late, paid an hour ago or more and not counted towards the order
-- or invoice yet; slow, a day on their way; and not counted, for the business
-- to match by hand.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_wallet_pays()
RETURNS TABLE (paid bigint, late bigint, slow bigint, unmatched bigint, oldest timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT count(*) FILTER (WHERE x.w = 'paid'), count(*) FILTER (WHERE x.w = 'late'), count(*) FILTER (WHERE x.w = 'slow'), count(*) FILTER (WHERE x.w = 'unmatched'),
         min(x.at) FILTER (WHERE x.w IN ('late', 'slow'))
    FROM (SELECT y.live_at AS at, CASE
             WHEN y.state = 'paid' AND y.settled_at IS NULL AND y.live_at < now() - interval '1 hour' THEN 'late'
             WHEN y.state = 'live' AND y.live_at < now() - interval '1 day' THEN 'slow'
             WHEN y.state = 'paid' AND y.outcome = 'not_counted' AND y.settled_at > now() - interval '30 days' THEN 'unmatched'
             WHEN y.state = 'paid' AND y.settled_at > now() - interval '30 days' THEN 'paid' END AS w
            FROM you_pays y WHERE split_part(y.target, ':', 1) IN ('order', 'invoice')) x;
END
$$;
-- +goose StatementEnd

-- The businesses whose riders' pay or cash stands still, the longest first.
-- stopped: payouts whose run ended without saying how they went, which only
-- the business can call not paid; unsure: those whose run waits for someone
-- to say whether the money left; slow: three days or more on their way (they
-- wait for a yes, mostly). cash: what riders hold past the business's limit.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_rider_pay(p_limit integer, p_offset integer)
RETURNS TABLE (tenant_id uuid, tenant_name text, tenant_status text, stopped bigint, stopped_kobo bigint, unsure bigint, slow bigint,
               riders_late bigint, cash_kobo bigint, oldest timestamptz, asked_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH pay AS (
    SELECT p.tenant_id AS t, p.net_kobo AS k, p.created_at AS at, CASE
             WHEN r.id IS NULL OR r.status IN ('completed', 'failed', 'cancelled') THEN 'stopped'
             WHEN r.status = 'needs_reconciliation' THEN 'unsure'
             WHEN p.created_at < now() - interval '3 days' THEN 'slow' END AS w
      FROM rider_payouts p LEFT JOIN runs r ON r.id = p.run_id
     WHERE p.status = 'pending' AND p.created_at < now() - interval '1 hour'),
  cash AS (
    SELECT l.tenant_id AS t, l.since AS at, (SELECT COALESCE(sum(m.amount_kobo - m.paid_kobo), 0)::bigint FROM rider_remittances m WHERE m.rider_id = l.rider_id AND m.tenant_id = l.tenant_id AND m.settled_at IS NULL) AS k
      FROM rider_cash_late l),
  x AS (
    SELECT pay.t, pay.w, pay.k, pay.at FROM pay WHERE pay.w IS NOT NULL
    UNION ALL SELECT cash.t, 'cash', cash.k, cash.at FROM cash WHERE cash.k > 0)
  SELECT x.t, t.name, t.status, count(*) FILTER (WHERE x.w = 'stopped'), COALESCE(sum(x.k) FILTER (WHERE x.w = 'stopped'), 0)::bigint,
         count(*) FILTER (WHERE x.w = 'unsure'), count(*) FILTER (WHERE x.w = 'slow'),
         count(*) FILTER (WHERE x.w = 'cash'), COALESCE(sum(x.k) FILTER (WHERE x.w = 'cash'), 0)::bigint, min(x.at),
         (SELECT n.at FROM staff_nudges n WHERE n.tenant_id = x.t AND n.what = 'rider_pay')
    FROM x JOIN tenants t ON t.id = x.t WHERE t.status <> 'deleted' GROUP BY x.t, t.name, t.status
   ORDER BY min(x.at), x.t LIMIT LEAST(GREATEST(p_limit, 1), 501) OFFSET GREATEST(p_offset, 0);
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_ops_purchases()', 'taskiem_ops_purchase_of(uuid, uuid)', 'taskiem_ops_link_bills()', 'taskiem_ops_wallet_pays()', 'taskiem_ops_rider_pay(integer, integer)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_rider_pay(integer, integer), taskiem_ops_wallet_pays(), taskiem_ops_link_bills(), taskiem_ops_purchase_of(uuid, uuid), taskiem_ops_purchases();
REVOKE SELECT (rider_id, amount_kobo, paid_kobo) ON rider_remittances FROM taskiem_dispatch;
REVOKE SELECT (tenant_id, rider_id, since) ON rider_cash_late FROM taskiem_dispatch;
DROP POLICY dispatch ON rider_cash_late;
DROP INDEX rider_payouts_pending;
REVOKE SELECT (tenant_id, net_kobo, status, run_id, created_at) ON rider_payouts FROM taskiem_dispatch;
DROP POLICY dispatch ON rider_payouts;
REVOKE SELECT (payment_id, category, biller_name) ON payment_bills FROM taskiem_dispatch;
DROP POLICY dispatch ON payment_bills;
DROP INDEX payments_purchases;
REVOKE SELECT (id, kind, created_at, reason) ON payments FROM taskiem_dispatch;
DROP POLICY purchases ON payments;
