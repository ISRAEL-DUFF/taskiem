-- +goose Up
-- Every verified custom domain with the embed app it serves, as
-- taskiem_embed_host_app answers for one host: a verified domain of an
-- active app of an active partner that still holds the custom_domains
-- capability. The API keeps them as a set in memory, read every half
-- minute, so a request for a verified domain never waits on the lookups
-- that made-up Host names spend. Up to p_limit, by name.
-- +goose StatementBegin
CREATE FUNCTION taskiem_embed_hosts(p_limit int)
RETURNS TABLE (domain text, app_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.domain, a.id FROM embed_app_domains d
    JOIN embed_apps a ON a.id = d.app_id AND a.tenant_id = d.tenant_id AND a.status = 'active'
    JOIN tenants p ON p.id = a.tenant_id AND p.status = 'active'
    JOIN partners pr ON pr.tenant_id = p.id AND 'custom_domains' = ANY (pr.capabilities)
   WHERE d.verified_at IS NOT NULL
   ORDER BY d.domain
   LIMIT greatest(least(p_limit, 100000), 0)
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_embed_hosts(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_embed_hosts(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_embed_hosts(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_embed_hosts(int);
