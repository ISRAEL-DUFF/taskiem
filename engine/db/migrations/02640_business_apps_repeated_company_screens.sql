-- Repeated payments, as the company sees them (docs/spec/business-apps.md
-- §14.5, "The company's screens").
--
-- * taskiem_app_known: the name and phone of the people who pay a company
--   again and again, each only where the person lets that company see it and
--   still has its app. The name is the copy in person_profiles: this role
--   never reads users.name. Of a business, its own name and number.
-- * say_kept: the company keeps the old price after all, and the person, who
--   was told of a new one, was not told that yet. The round tells them.

-- +goose Up
ALTER TABLE app_agreements ADD COLUMN say_kept boolean NOT NULL DEFAULT false;
CREATE INDEX app_agreements_company ON app_agreements (tenant_id, id DESC) WHERE state IN ('active', 'ended');
GRANT SELECT (customer_id) ON app_agreements TO taskiem_dispatch;

-- p_customers: these of its customers, or NULL for all. p_sees: what its app
-- asks to see now. p_name, p_phone: part of one, or NULL.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_known(p_tenant uuid, p_customers text[], p_sees text[], p_name text, p_phone text) RETURNS TABLE (customer_id text, name text, phone text, business boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT (p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'a business reads the people of its own app only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  WITH k AS (
    SELECT c.customer_id AS id, p.for_business AS b,
      CASE WHEN 'name' = ANY (p.sees) AND 'name' = ANY (p_sees) THEN CASE WHEN p.for_business THEN t.name ELSE u.name END END AS n,
      CASE WHEN 'phone' = ANY (p.sees) AND 'phone' = ANY (p_sees) THEN CASE WHEN p.for_business THEN (SELECT w.display_number FROM whatsapp_numbers w WHERE w.tenant_id = p.person_id AND w.status = 'active' ORDER BY w.display_number LIMIT 1)
        ELSE (SELECT f.number FROM user_phones f WHERE f.user_id = p.person_id) END END AS f
    FROM app_customers c
      JOIN person_apps p ON p.person_id = c.person_id AND p.tenant_id = c.tenant_id
      LEFT JOIN person_profiles u ON u.person_id = p.person_id AND NOT p.for_business AND NOT u.deleted
      LEFT JOIN tenants t ON t.id = p.person_id AND p.for_business
    WHERE c.tenant_id = p_tenant AND c.removed_at IS NULL AND (p_customers IS NULL OR c.customer_id = ANY (p_customers))
      AND EXISTS (SELECT 1 FROM app_agreements g WHERE g.tenant_id = p_tenant AND g.customer_id = c.customer_id AND g.state IN ('active', 'ended'))
  )
  SELECT k.id, k.n, k.f, k.b FROM k
   WHERE (k.n IS NOT NULL OR k.f IS NOT NULL)
     AND (p_name IS NULL AND p_phone IS NULL
       OR position(lower(p_name) IN lower(k.n)) > 0
       OR position(p_phone IN regexp_replace(k.f, '\D', '', 'g')) > 0);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_known(uuid, text[], text[], text, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_known(uuid, text[], text[], text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_known(uuid, text[], text[], text, text) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_app_known(uuid, text[], text[], text, text);
REVOKE SELECT (customer_id) ON app_agreements FROM taskiem_dispatch;
DROP INDEX app_agreements_company;
ALTER TABLE app_agreements DROP COLUMN say_kept;
