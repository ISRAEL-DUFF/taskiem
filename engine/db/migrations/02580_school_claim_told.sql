-- +goose Up
-- Why the school dismissed a payment a family said it made, in the words
-- the family is told: set from now on, when the form says the family reads
-- it. Reasons kept before stay the school's alone.
ALTER TABLE school_payment_claims ADD COLUMN family_note text CHECK (length(family_note) <= 300);
GRANT UPDATE (family_note) ON school_payment_claims TO taskiem_app;
GRANT SELECT (family_note) ON school_payment_claims TO taskiem_dispatch;

-- An override past its end does not stop another for the same student and
-- term: the service keeps to one that counts, under the student's lock.
DROP INDEX school_clearance_overrides_one;
CREATE UNIQUE INDEX school_clearance_overrides_one ON school_clearance_overrides (student_id, term_id, ends_on) WHERE withdrawn_at IS NULL;

-- As in 00216, with a dismissed claim's words.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_school_family_requests(p_token_hash bytea)
RETURNS TABLE (kind text, id uuid, student_id uuid, amount_kobo bigint, paid_on date, how text, status text, instalments jsonb, decided_instalments jsonb,
               decision_note text, created_at timestamptz, decided_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH l AS (
    SELECT f.tenant_id, f.family_id FROM taskiem_public_school_family(p_token_hash) f WHERE f.expires_at > now()
  )
  SELECT 'claim', c.id, c.student_id, c.amount_kobo, c.paid_on, c.how, c.status, NULL::jsonb, NULL::jsonb,
         CASE WHEN c.status = 'dismissed' THEN c.family_note END, c.created_at, c.resolved_at
    FROM l JOIN school_payment_claims c ON c.tenant_id = l.tenant_id AND c.family_id = l.family_id
   WHERE c.status = 'open' OR c.created_at > now() - interval '90 days'
  UNION ALL
  SELECT 'plan', p.id, p.student_id, NULL, NULL, NULL, p.status, p.instalments, p.decided_instalments, p.decision_note, p.created_at, p.decided_at
    FROM l JOIN school_plan_requests p ON p.tenant_id = l.tenant_id AND p.family_id = l.family_id
   WHERE p.status = 'requested' OR p.created_at > now() - interval '90 days'
   ORDER BY 11 DESC
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_school_family_requests(p_token_hash bytea)
RETURNS TABLE (kind text, id uuid, student_id uuid, amount_kobo bigint, paid_on date, how text, status text, instalments jsonb, decided_instalments jsonb,
               decision_note text, created_at timestamptz, decided_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH l AS (
    SELECT f.tenant_id, f.family_id FROM taskiem_public_school_family(p_token_hash) f WHERE f.expires_at > now()
  )
  SELECT 'claim', c.id, c.student_id, c.amount_kobo, c.paid_on, c.how, c.status, NULL::jsonb, NULL::jsonb, NULL::text, c.created_at, c.resolved_at
    FROM l JOIN school_payment_claims c ON c.tenant_id = l.tenant_id AND c.family_id = l.family_id
   WHERE c.status = 'open' OR c.created_at > now() - interval '90 days'
  UNION ALL
  SELECT 'plan', p.id, p.student_id, NULL, NULL, NULL, p.status, p.instalments, p.decided_instalments, p.decision_note, p.created_at, p.decided_at
    FROM l JOIN school_plan_requests p ON p.tenant_id = l.tenant_id AND p.family_id = l.family_id
   WHERE p.status = 'requested' OR p.created_at > now() - interval '90 days'
   ORDER BY 11 DESC
$$;
-- +goose StatementEnd
REVOKE SELECT (family_note) ON school_payment_claims FROM taskiem_dispatch;
ALTER TABLE school_payment_claims DROP COLUMN family_note;
DROP INDEX school_clearance_overrides_one;
-- Of several for one term, the newest stays; the others have ended.
UPDATE school_clearance_overrides o SET withdrawn_at = now(), withdrawn_by = 'system:migration'
 WHERE withdrawn_at IS NULL AND EXISTS (SELECT 1 FROM school_clearance_overrides n WHERE n.student_id = o.student_id AND n.term_id = o.term_id AND n.withdrawn_at IS NULL AND n.ends_on > o.ends_on);
CREATE UNIQUE INDEX school_clearance_overrides_one ON school_clearance_overrides (student_id, term_id) WHERE withdrawn_at IS NULL;
