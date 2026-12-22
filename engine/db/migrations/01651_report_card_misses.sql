-- Report card checks that found nothing (docs/schools.md#report-cards):
-- counted by the hour where every form host sees the count, overall and
-- for each school, so guessing at codes from many addresses is seen and
-- slowed however many processes answer. A miss with no school known (no
-- card has the code) counts overall only; a wrong name for an older
-- code's card counts for its school too. Nothing of the code, the name
-- or the address is kept. Rows a week old are removed as new ones come.

-- +goose Up
CREATE TABLE report_card_misses (
  tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  hour      timestamptz NOT NULL,
  misses    int NOT NULL DEFAULT 0 CHECK (misses >= 0),
  PRIMARY KEY (tenant_id, hour)
);
ALTER TABLE report_card_misses ENABLE ROW LEVEL SECURITY;
ALTER TABLE report_card_misses FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON report_card_misses TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT ON report_card_misses TO taskiem_app;
CREATE POLICY dispatch ON report_card_misses TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON report_card_misses TO taskiem_dispatch;

-- Every school together: no tenant, so no tenant's scope reads it.
CREATE TABLE report_card_misses_all (
  hour   timestamptz PRIMARY KEY,
  misses int NOT NULL DEFAULT 0 CHECK (misses >= 0)
);
ALTER TABLE report_card_misses_all ENABLE ROW LEVEL SECURITY;
ALTER TABLE report_card_misses_all FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON report_card_misses_all TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON report_card_misses_all TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON report_card_misses_all TO taskiem_dispatch;

-- The misses of the last hour (this hour's and the one before, so the
-- count does not drop to nothing on the hour): overall, and one school's
-- (0 when p_tenant is NULL).
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_report_card_pressure(p_tenant uuid)
RETURNS TABLE (all_misses int, school_misses int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT COALESCE((SELECT sum(a.misses) FROM report_card_misses_all a WHERE a.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int,
         COALESCE((SELECT sum(m.misses) FROM report_card_misses m WHERE m.tenant_id = p_tenant AND m.hour >= date_trunc('hour', now()) - interval '1 hour'), 0)::int
$$;
-- +goose StatementEnd

-- Counts one miss, for the school too when one is named and is a tenant,
-- and answers as taskiem_public_report_card_pressure.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_report_card_miss(p_tenant uuid)
RETURNS TABLE (all_misses int, school_misses int)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  INSERT INTO report_card_misses_all AS a (hour, misses) VALUES (date_trunc('hour', now()), 1)
    ON CONFLICT (hour) DO UPDATE SET misses = a.misses + 1;
  IF p_tenant IS NOT NULL AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant) THEN
    INSERT INTO report_card_misses AS m (tenant_id, hour, misses) VALUES (p_tenant, date_trunc('hour', now()), 1)
      ON CONFLICT (tenant_id, hour) DO UPDATE SET misses = m.misses + 1;
  END IF;
  IF random() < 0.01 THEN
    DELETE FROM report_card_misses_all WHERE hour < now() - interval '7 days';
    DELETE FROM report_card_misses WHERE hour < now() - interval '7 days';
  END IF;
  RETURN QUERY SELECT * FROM taskiem_public_report_card_pressure(p_tenant);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_report_card_pressure(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_public_report_card_miss(uuid) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_public_report_card_pressure(uuid), taskiem_public_report_card_miss(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_report_card_pressure(uuid), taskiem_public_report_card_miss(uuid) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_report_card_miss(uuid);
DROP FUNCTION taskiem_public_report_card_pressure(uuid);
DROP TABLE report_card_misses_all;
DROP TABLE report_card_misses;
