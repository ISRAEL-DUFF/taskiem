-- Money on You, phase 1, after review (docs/spec/personal-money.md, "As
-- built: phase 1", Review fixes).
--
--   - money_space_spends is the truth of a withdrawal: the amount, and now
--     the version and the bank account it was checked against and shown
--     with (to_*), so asking again with its key runs and answers what was
--     asked first. Its outcome (paid, failed, unknown) is written once,
--     when the person is told how it ended (TellWithdrawals); told_at says
--     they were. A spend whose run never started (the engine refused it)
--     is deleted, so it never holds the day's limits; one left by a crash
--     counts for ten minutes only.
--   - The day's limits count a withdrawal unless it is known to have moved
--     nothing (outcome failed): a run that failed after its payment may
--     have reached the bank (unknown) still counts, as payments count
--     'unknown' (taskiem_pin_paid_today, and youSpentTodayTx in Go).
--   - taskiem_withdrawals_due finds the money spaces with a withdrawal
--     whose run ended and whose person was not told yet.
--   - person_notify.money: the person's choice of the "Money in" push.
--   - person_bank_changes: when the person's bank account was first set
--     (checked by the bank) and last changed, for the step-up and the 24
--     hours before withdrawals reach a changed account. Kept past removing
--     the account, so removing and adding again is a change.
-- +goose Up
ALTER TABLE money_space_spends
  ADD COLUMN version           int,
  ADD COLUMN to_bank_code      text CHECK (length(to_bank_code) <= 10),
  ADD COLUMN to_bank_name      text CHECK (length(to_bank_name) <= 120),
  ADD COLUMN to_account_number text CHECK (length(to_account_number) <= 20),
  ADD COLUMN to_account_name   text CHECK (length(to_account_name) <= 200),
  ADD COLUMN outcome           text CHECK (outcome IN ('paid', 'failed', 'unknown')),
  ADD COLUMN outcome_words     text CHECK (length(outcome_words) <= 400),
  ADD COLUMN told_at           timestamptz;
GRANT DELETE ON money_space_spends TO taskiem_app;
-- The money spaces with a withdrawal to tell of: every spend's tenant and
-- outcome (the PIN's day reads only its own rows' columns, as before).
CREATE POLICY withdrawals_due ON money_space_spends FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, outcome) ON money_space_spends TO taskiem_dispatch;

ALTER TABLE person_notify ADD COLUMN money boolean NOT NULL DEFAULT true;

CREATE TABLE person_bank_changes (
  person_id        uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  -- When a bank account the bank named was first saved.
  first_checked_at timestamptz NOT NULL DEFAULT now(),
  -- When it was last changed or removed after that; NULL: never.
  changed_at       timestamptz
);
ALTER TABLE person_bank_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE person_bank_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY person_own ON person_bank_changes TO taskiem_app
  USING (person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL)
  WITH CHECK (person_id = taskiem_person_scope() AND taskiem_person_business() IS NULL);
GRANT SELECT, INSERT, UPDATE, DELETE ON person_bank_changes TO taskiem_app;

-- The PIN's day counts a withdrawal on You unless it moved nothing for
-- certain (outcome failed), or its run never started and the spend is
-- older than ten minutes (a crash between the spend and the run).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (COALESCE((SELECT sum(amount_kobo) FROM payments
   WHERE confirmed_with = 'pin' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'), 0)
   + COALESCE((SELECT sum(s.amount_kobo) FROM money_space_spends s
   WHERE s.confirmed_with = 'pin' AND s.user_id = p_user
     AND s.at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
     AND s.outcome IS DISTINCT FROM 'failed'
     AND (s.run_id IS NOT NULL OR s.at > now() - interval '10 minutes')), 0))::bigint
$$;
-- +goose StatementEnd

-- The money spaces with a withdrawal whose run ended (or is gone) and
-- whose person was not told how: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_withdrawals_due(p_limit int)
RETURNS TABLE (tenant_id uuid, user_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT m.tenant_id, m.user_id FROM money_spaces m
   WHERE EXISTS (SELECT 1 FROM money_space_spends s LEFT JOIN runs r ON r.id = s.run_id
                  WHERE s.tenant_id = m.tenant_id AND s.outcome IS NULL AND s.run_id IS NOT NULL
                    AND (r.id IS NULL OR r.status IN ('completed', 'failed', 'cancelled')))
   ORDER BY m.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 100), 1), 500)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_withdrawals_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_withdrawals_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_withdrawals_due(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_withdrawals_due(int);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_paid_today(p_user uuid)
RETURNS bigint LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT (COALESCE((SELECT sum(amount_kobo) FROM payments
   WHERE confirmed_with = 'pin' AND confirmed_by = p_user::text
     AND status IN ('sending', 'waiting_ok', 'paid', 'unknown')
     AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'), 0)
   + COALESCE((SELECT sum(s.amount_kobo) FROM money_space_spends s LEFT JOIN runs r ON r.id = s.run_id
   WHERE s.confirmed_with = 'pin' AND s.user_id = p_user
     AND s.at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
     AND (r.status IS NULL OR r.status NOT IN ('failed', 'cancelled'))), 0))::bigint
$$;
-- +goose StatementEnd
DROP TABLE person_bank_changes;
ALTER TABLE person_notify DROP COLUMN money;
REVOKE SELECT (tenant_id, outcome) ON money_space_spends FROM taskiem_dispatch;
DROP POLICY withdrawals_due ON money_space_spends;
REVOKE DELETE ON money_space_spends FROM taskiem_app;
ALTER TABLE money_space_spends
  DROP COLUMN told_at, DROP COLUMN outcome_words, DROP COLUMN outcome, DROP COLUMN to_account_name,
  DROP COLUMN to_account_number, DROP COLUMN to_bank_name, DROP COLUMN to_bank_code, DROP COLUMN version;
