-- Money alarms (docs/runbooks/money-alarms.md). Three things that were only
-- written to a log, where nobody was told: a business that paid Taskiem
-- twice, money that came in for a wallet nobody holds, and an account
-- moderators closed while its wallet held money. Each is kept here until a
-- person deals with it and says how (taskiem alarms close), and an alarm
-- stays up meanwhile.
--
-- And the background jobs that move or count money: when each last finished
-- a round, so that one that stops raises an alarm too.
-- +goose Up
CREATE TABLE money_alarms (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind        text NOT NULL CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet')),
  -- What it is about, in its kind: the same thing heard again is one alarm.
  ref         text NOT NULL CHECK (length(ref) BETWEEN 1 AND 600),
  -- The business charged, or the closed account's money space. No foreign
  -- key: the alarm outlives them.
  tenant_id   uuid,
  amount_kobo bigint CHECK (amount_kobo >= 0),   -- null: not known
  detail      jsonb NOT NULL DEFAULT '{}',       -- ids to look it up by; no names or numbers of people
  raised_at   timestamptz NOT NULL DEFAULT now(),
  closed_at   timestamptz,
  closed_by   text,
  note        text,
  UNIQUE (kind, ref),
  CHECK ((closed_at IS NULL) = (note IS NULL) AND (closed_at IS NULL) = (closed_by IS NULL))
);
CREATE INDEX money_alarms_open ON money_alarms (raised_at) WHERE closed_at IS NULL;
ALTER TABLE money_alarms ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_alarms FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON money_alarms TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON money_alarms TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON money_alarms FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON money_alarms TO taskiem_dispatch;

CREATE TABLE money_jobs (
  job        text PRIMARY KEY CHECK (length(job) BETWEEN 1 AND 60),
  last_ok_at timestamptz NOT NULL DEFAULT now(),
  last_error text,
  error_at   timestamptz
);
ALTER TABLE money_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_jobs FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON money_jobs TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON money_jobs TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON money_jobs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON money_jobs TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_money_alarm_raise(p_kind text, p_ref text, p_tenant uuid, p_kobo bigint, p_detail jsonb)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO money_alarms (kind, ref, tenant_id, amount_kobo, detail) VALUES (p_kind, p_ref, p_tenant, p_kobo, p_detail)
  ON CONFLICT (kind, ref) DO NOTHING
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_money_alarms()
RETURNS TABLE (id uuid, kind text, ref text, tenant_id uuid, amount_kobo bigint, detail jsonb, raised_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.id, a.kind, a.ref, a.tenant_id, a.amount_kobo, a.detail, a.raised_at
    FROM money_alarms a WHERE a.closed_at IS NULL ORDER BY a.raised_at, a.id LIMIT 1000
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_money_alarm_close(p_id uuid, p_note text, p_by text)
RETURNS TABLE (kind text, ref text, tenant_id uuid, amount_kobo bigint)
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE money_alarms a SET closed_at = now(), closed_by = p_by, note = p_note
   WHERE a.id = p_id AND a.closed_at IS NULL
  RETURNING a.kind, a.ref, a.tenant_id, a.amount_kobo
$$;
-- +goose StatementEnd

-- A job began (p_began: known from now on, if it was not), finished a
-- round, or could not (p_error).
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_job_beat(p_job text, p_began boolean, p_error text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO money_jobs AS j (job, last_error, error_at) VALUES (p_job, p_error, CASE WHEN p_error IS NOT NULL THEN now() END)
  ON CONFLICT (job) DO UPDATE SET
    last_ok_at = CASE WHEN p_began OR p_error IS NOT NULL THEN j.last_ok_at ELSE now() END,
    last_error = COALESCE(p_error, j.last_error),
    error_at   = COALESCE(EXCLUDED.error_at, j.error_at)
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_money_jobs()
RETURNS TABLE (job text, idle_seconds float8, last_error text, error_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT j.job, GREATEST(extract(epoch FROM now() - j.last_ok_at), 0)::float8,
         CASE WHEN j.error_at > j.last_ok_at THEN j.last_error END, CASE WHEN j.error_at > j.last_ok_at THEN j.error_at END
    FROM money_jobs j ORDER BY j.job
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY[
    'taskiem_money_alarm_raise(text, text, uuid, bigint, jsonb)', 'taskiem_ops_money_alarms()',
    'taskiem_ops_money_alarm_close(uuid, text, text)', 'taskiem_money_job_beat(text, boolean, text)', 'taskiem_ops_money_jobs()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- What was only logged until now, from the records that kept it. Row-level
-- security is forced even on the schema owner, who runs this, and would
-- hide every row from it: lifted for the owner for this, and forced again.
-- Deposits to a wallet nobody holds were counted by the day only
-- (app_event_drops), so they cannot be brought in.
ALTER TABLE audit_log NO FORCE ROW LEVEL SECURITY;
ALTER TABLE wallet_transfers_in NO FORCE ROW LEVEL SECURITY;
ALTER TABLE receive_money NO FORCE ROW LEVEL SECURITY;
ALTER TABLE money_alarms NO FORCE ROW LEVEL SECURITY;
INSERT INTO money_alarms (kind, ref, tenant_id, amount_kobo, detail, raised_at)
  SELECT 'charged_twice', a.target, a.tenant_id, (a.detail->>'amount_kobo')::bigint, jsonb_strip_nulls(jsonb_build_object(
           'invoice', a.detail->>'invoice', 'why', COALESCE(a.detail->>'reason', 'cancelled'), 'paid_reference', a.detail->>'paid_reference')), a.at
    FROM audit_log a WHERE a.action = 'billing.payment.unapplied'
  ON CONFLICT DO NOTHING;
INSERT INTO money_alarms (kind, ref, amount_kobo, detail, raised_at)
  SELECT 'no_owner', 'transfer:' || w.transfer_id, w.amount_kobo, jsonb_build_object('wallet', w.to_wallet, 'from_tenant', w.tenant_id), w.done_at
    FROM wallet_transfers_in w LEFT JOIN receive_money r ON r.tenant_id = w.tenant_id
   WHERE w.outcome = 'dropped' AND r.mode IS DISTINCT FROM 'test'
  ON CONFLICT DO NOTHING;
INSERT INTO money_alarms (kind, ref, tenant_id, detail, raised_at)
  SELECT 'closed_wallet', a.tenant_id::text, a.tenant_id, jsonb_build_object('wallet', r.wallet_id), a.at
    FROM audit_log a JOIN receive_money r ON r.tenant_id = a.tenant_id AND r.mode = 'live'
   WHERE a.action = 'you.wallet.close' AND a.detail->>'how' = 'closed_by_moderators'
  ON CONFLICT DO NOTHING;
ALTER TABLE audit_log FORCE ROW LEVEL SECURITY;
ALTER TABLE wallet_transfers_in FORCE ROW LEVEL SECURITY;
ALTER TABLE receive_money FORCE ROW LEVEL SECURITY;
ALTER TABLE money_alarms FORCE ROW LEVEL SECURITY;

-- +goose Down
DROP FUNCTION taskiem_ops_money_jobs();
DROP FUNCTION taskiem_money_job_beat(text, boolean, text);
DROP FUNCTION taskiem_ops_money_alarm_close(uuid, text, text);
DROP FUNCTION taskiem_ops_money_alarms();
DROP FUNCTION taskiem_money_alarm_raise(text, text, uuid, bigint, jsonb);
DROP TABLE money_jobs;
DROP TABLE money_alarms;
