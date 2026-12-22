-- Report card checks (docs/schools.md#report-cards): the wait for an
-- older code must not say whether a card has the code.
--
-- A wrong name for an older code's card counts for its school, and a
-- school past its ceiling slowed the checks of its cards. A code no card
-- has belongs to no school, so it was never slowed that way, and how long
-- the answer took told the two apart. The form host now slows every
-- check of an older code alike while any one school is past its ceiling.
-- For that, taskiem_public_report_card_pressure, asked with no school,
-- answers the most misses any one school has in the last hour (it
-- answered 0). Asked with a school it answers as before.

-- +goose Up
CREATE INDEX report_card_misses_hour ON report_card_misses (hour);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_report_card_pressure(p_tenant uuid)
RETURNS TABLE (all_misses int, school_misses int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE((SELECT sum(a.misses) FROM report_card_misses_all a WHERE a.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int,
         CASE WHEN p_tenant IS NULL THEN
           COALESCE((SELECT max(x.n) FROM (SELECT sum(m.misses) AS n FROM report_card_misses m
                      WHERE m.hour >= date_trunc('hour', now()) - interval '1 hour' GROUP BY m.tenant_id) x), 0)::int
         ELSE
           COALESCE((SELECT sum(m.misses) FROM report_card_misses m WHERE m.tenant_id = p_tenant AND m.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int
         END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_report_card_pressure(p_tenant uuid)
RETURNS TABLE (all_misses int, school_misses int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE((SELECT sum(a.misses) FROM report_card_misses_all a WHERE a.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int,
         COALESCE((SELECT sum(m.misses) FROM report_card_misses m WHERE m.tenant_id = p_tenant AND m.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int
$$;
-- +goose StatementEnd
DROP INDEX report_card_misses_hour;
