-- Wallets, for staff (docs/operator-console.md#wallets): how Taskiem's
-- wallets do as a whole, the businesses whose wallet does not do what it
-- should, and which money space is a person's. States, times and counts:
-- never an amount, a name of a person or an account number.
-- +goose Up
GRANT SELECT (created_at) ON receive_money TO taskiem_dispatch;
GRANT SELECT (failures, last_ok_at) ON money_lookbacks TO taskiem_dispatch;
CREATE INDEX money_entries_wallets ON money_entries (recorded_at) WHERE channel = 'iswallet/taskiem';

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_wallet_health()
RETURNS TABLE (wallets bigint, last_in timestamptz, in_day bigint, in_day_before bigint, read_back bigint, not_read bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT (SELECT count(*) FROM receive_money),
         (SELECT max(e.recorded_at) FROM money_entries e WHERE e.channel = 'iswallet/taskiem' AND e.direction = 'in' AND e.corrects IS NULL AND e.recorded_at > now() - interval '30 days'),
         count(*) FILTER (WHERE x.recorded_at > now() - interval '1 day'),
         count(*) FILTER (WHERE x.recorded_at <= now() - interval '1 day'),
         -- Taken in by the look-back half an hour or more after it came:
         -- iswallet's notice of it never did.
         count(*) FILTER (WHERE x.recorded_at > now() - interval '1 day' AND x.source = 'lookup' AND x.recorded_at - x.occurred_at >= interval '30 minutes'),
         (SELECT count(*) FROM money_lookbacks l JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active' WHERE l.channel = 'iswallet/taskiem' AND l.failures >= 3)
    FROM (SELECT e.recorded_at, e.occurred_at, e.source FROM money_entries e
           WHERE e.channel = 'iswallet/taskiem' AND e.direction = 'in' AND e.corrects IS NULL AND e.recorded_at > now() - interval '2 days') x;
END $$;

-- no_number: its wallet has none an hour after it was made. not_read: its
-- payments could not be read back three times in a row. failed: its last
-- withdrawal, or automatic sweep, failed. waiting: one was sent a day ago,
-- and the bank has not said how it went.
CREATE FUNCTION taskiem_ops_wallet_trouble()
RETURNS TABLE (tenant_id uuid, name text, what text, since timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH w AS (
    SELECT m.tenant_id, t.name, m.account_number IS NOT NULL AS numbered, m.created_at, m.withdraw_workflow_id, m.sweep_workflow_id
      FROM receive_money m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind <> 'personal'
  )
  SELECT * FROM (
    SELECT w.tenant_id, w.name, 'no_number'::text, w.created_at FROM w WHERE NOT w.numbered AND w.created_at < now() - interval '1 hour'
    UNION ALL
    SELECT w.tenant_id, w.name, 'not_read', COALESCE(l.last_ok_at, w.created_at) FROM w JOIN money_lookbacks l ON l.tenant_id = w.tenant_id AND l.channel = 'iswallet/taskiem' AND l.failures >= 3
    UNION ALL
    SELECT w.tenant_id, w.name, CASE WHEN r.status = 'failed' THEN 'failed' ELSE 'waiting' END, r.started_at
      FROM w CROSS JOIN LATERAL unnest(ARRAY[w.withdraw_workflow_id, w.sweep_workflow_id]) AS f(id)
      CROSS JOIN LATERAL (SELECT q.id, q.status, q.started_at FROM runs q WHERE q.tenant_id = w.tenant_id AND q.workflow_id = f.id AND q.started_at > now() - interval '14 days'
                           ORDER BY q.started_at DESC LIMIT 1) r
     WHERE f.id IS NOT NULL
       AND (r.status = 'failed' OR r.status IN ('running', 'waiting') AND r.started_at < now() - interval '1 day'
            AND EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id AND e.type = 'StepCompleted' AND e.step_id IN ('withdraw', 'sweep')))
  ) x(tenant_id, name, what, since) ORDER BY x.what = 'no_number', x.since LIMIT 500;
END $$;

CREATE FUNCTION taskiem_ops_money_space(p_person uuid)
RETURNS uuid LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN (SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_person);
END $$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_wallet_health() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_wallet_trouble() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_money_space(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_wallet_health(), taskiem_ops_wallet_trouble(), taskiem_ops_money_space(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_wallet_health(), taskiem_ops_wallet_trouble(), taskiem_ops_money_space(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_money_space(uuid);
DROP FUNCTION taskiem_ops_wallet_trouble();
DROP FUNCTION taskiem_ops_wallet_health();
DROP INDEX money_entries_wallets;
REVOKE SELECT (failures, last_ok_at) ON money_lookbacks FROM taskiem_dispatch;
REVOKE SELECT (created_at) ON receive_money FROM taskiem_dispatch;
