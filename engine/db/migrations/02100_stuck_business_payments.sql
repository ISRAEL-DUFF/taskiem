-- One queue of stuck payments (docs/operator-console.md#money-alarms): a
-- business's too, beside those out of people's own wallets (01860). Ids
-- only, as there: what each is, is read in the business's own scope, which
-- also drops a test's run, and one that stopped at something that is not a
-- payment.
--
-- parked: a run that waits for a person at some step. unknown: a payment, a
-- bill to a linked business, or a withdrawal to the business's own bank,
-- that was taken and whose run ended with nobody knowing how it went.
-- +goose Up
GRANT SELECT (run_id) ON bill_payments TO taskiem_dispatch;
GRANT SELECT (withdraw_workflow_id, sweep_workflow_id) ON receive_money TO taskiem_dispatch;
GRANT SELECT (workflow_id) ON runs TO taskiem_dispatch;
GRANT SELECT (type, step_id) ON run_events TO taskiem_dispatch;
CREATE INDEX runs_to_settle ON runs (id) WHERE status = 'needs_reconciliation';
CREATE INDEX payments_unknown ON payments (run_id) WHERE status = 'unknown';
CREATE INDEX bill_payments_unknown ON bill_payments (run_id) WHERE status = 'unknown';

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stuck_business_payments(p_run uuid)
RETURNS TABLE (tenant_id uuid, run_id uuid, state text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT ON (x.run_id) x.tenant_id, x.run_id, x.state
    FROM (
      SELECT r.tenant_id, r.id AS run_id, 'parked' AS state FROM runs r
       WHERE r.status = 'needs_reconciliation'
      UNION ALL
      SELECT p.tenant_id, p.run_id, 'unknown' FROM payments p WHERE p.status = 'unknown' AND p.run_id IS NOT NULL
      UNION ALL
      SELECT b.tenant_id, b.run_id, 'unknown' FROM bill_payments b WHERE b.status = 'unknown' AND b.run_id IS NOT NULL
      UNION ALL
      -- Its payment step answered, so the money was taken; the run then
      -- failed waiting for the bank's word.
      SELECT r.tenant_id, r.id, 'unknown' FROM receive_money m
        JOIN runs r ON r.tenant_id = m.tenant_id AND r.workflow_id IN (m.withdraw_workflow_id, m.sweep_workflow_id)
       WHERE r.status IN ('failed', 'cancelled') AND r.started_at > now() - interval '90 days'
         AND EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id AND e.type = 'StepCompleted' AND e.step_id IN ('withdraw', 'sweep'))
    ) x
   WHERE (p_run IS NULL OR x.run_id = p_run)
     AND NOT EXISTS (SELECT 1 FROM money_spaces s WHERE s.tenant_id = x.tenant_id)
   ORDER BY x.run_id, x.state
   LIMIT 10000
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_stuck_business_payments(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_stuck_business_payments(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_stuck_business_payments(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_stuck_business_payments(uuid);
DROP INDEX bill_payments_unknown;
DROP INDEX payments_unknown;
DROP INDEX runs_to_settle;
REVOKE SELECT (type, step_id) ON run_events FROM taskiem_dispatch;
REVOKE SELECT (workflow_id) ON runs FROM taskiem_dispatch;
REVOKE SELECT (withdraw_workflow_id, sweep_workflow_id) ON receive_money FROM taskiem_dispatch;
REVOKE SELECT (run_id) ON bill_payments FROM taskiem_dispatch;
