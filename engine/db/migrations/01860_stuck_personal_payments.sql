-- Payments out of a person's own wallet that nobody knows the end of
-- (docs/runbooks/stuck-withdrawals.md; taskiem payments stuck). A business
-- settles its own on its run's page; a money space has no members, so an
-- engineer does it, and must first find them.
--
-- Two kinds: parked (the run waits for a person: the payment may or may not
-- have left) and unknown (the run ended after its payment was accepted, and
-- the bank never said how it went). Ids only: the amounts are read in the
-- money space's own scope.
-- +goose Up
CREATE POLICY unknown_ends ON payments FOR SELECT TO taskiem_dispatch USING (status = 'unknown');
GRANT SELECT (tenant_id, run_id) ON payments TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stuck_payments(p_run uuid)
RETURNS TABLE (tenant_id uuid, user_id uuid, run_id uuid, state text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT m.tenant_id, m.user_id, x.run_id, x.state
    FROM money_spaces m
    CROSS JOIN LATERAL (
      SELECT r.id AS run_id, 'parked' AS state FROM runs r
       WHERE r.tenant_id = m.tenant_id AND r.status = 'needs_reconciliation'
      UNION
      SELECT s.run_id, 'unknown' FROM money_space_spends s
       WHERE s.tenant_id = m.tenant_id AND s.outcome = 'unknown' AND s.run_id IS NOT NULL
      UNION
      SELECT p.run_id, 'unknown' FROM payments p
       WHERE p.tenant_id = m.tenant_id AND p.status = 'unknown' AND p.run_id IS NOT NULL
    ) x
   WHERE p_run IS NULL OR x.run_id = p_run
   ORDER BY x.run_id
   LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_stuck_payments(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_stuck_payments(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_stuck_payments(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_stuck_payments(uuid);
REVOKE SELECT (tenant_id, run_id) ON payments FROM taskiem_dispatch;
DROP POLICY unknown_ends ON payments;
