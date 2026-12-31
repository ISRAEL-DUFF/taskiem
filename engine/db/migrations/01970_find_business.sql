-- Staff find a business by what its customer or owner has in hand: its
-- name, id, page address, own website, WhatsApp number, or the number of
-- the account customers pay into (docs/operator-console.md#find-a-business).
-- People's own money spaces are never listed: one opens by its id only.
-- +goose Up
GRANT SELECT (account_number, tenant_id) ON receive_money TO taskiem_dispatch;
CREATE POLICY dispatch ON receive_money FOR SELECT TO taskiem_dispatch USING (true);

-- p_exact is what else was typed can be, already tidied: hosts, page
-- addresses, numbers. p_filter is one of the lists Home links to.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_find_businesses(p_query text, p_hosts text[], p_slugs text[], p_phone text, p_account text, p_filter text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, parent_id uuid, status text, created_at timestamptz, plan_id text, subscription_status text, pool text, kind text, found text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH q AS (SELECT lower(COALESCE(p_query, '')) AS q),
  -- What was typed whole, from the thing it is to the business.
  exact AS (
    SELECT DISTINCT ON (x.id) x.id, x.found FROM (
      SELECT q.q::uuid AS id, 'id' AS found, 1 AS n FROM q WHERE q.q ~ '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$'
      UNION ALL SELECT h.tenant_id, 'website', 2 FROM public_hosts h WHERE h.host = ANY (p_hosts)
      UNION ALL SELECT d.tenant_id, CASE WHEN d.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN d.verified_at IS NULL THEN 6 ELSE 2 END
        FROM storefront_domains d WHERE d.host = ANY (p_hosts) OR d.twin = ANY (p_hosts)
      UNION ALL SELECT e.tenant_id, CASE WHEN e.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN e.verified_at IS NULL THEN 6 ELSE 2 END
        FROM embed_sites e WHERE regexp_replace(e.origin, '^https?://', '') = ANY (p_hosts)
      UNION ALL SELECT s.tenant_id, 'page', 3 FROM storefronts s WHERE s.published_slug = ANY (p_slugs) OR s.slug = ANY (p_slugs)
      UNION ALL SELECT w.tenant_id, 'whatsapp', 4 FROM whatsapp_numbers w WHERE p_phone <> '' AND regexp_replace(w.display_number, '\D', '', 'g') = p_phone
      UNION ALL SELECT r.tenant_id, 'account', 5 FROM receive_money r WHERE p_account <> '' AND r.account_number = p_account) x
    ORDER BY x.id, x.n),
  hit AS (
    SELECT t.id, CASE
      WHEN q.q = '' THEN ''
      WHEN exact.found IS NOT NULL THEN exact.found
      -- What was typed, not a pattern: % and _ are themselves.
      WHEN strpos(lower(t.name), q.q) > 0 THEN 'name'
    END AS found
    FROM tenants t CROSS JOIN q LEFT JOIN exact ON exact.id = t.id
    WHERE t.kind <> 'personal' OR exact.found = 'id')
  SELECT t.id, t.name, t.parent_id, t.status, t.created_at, s.plan_id, s.status, taskiem_tenant_worker_pool(t.id), t.kind, hit.found
    FROM hit JOIN tenants t ON t.id = hit.id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE hit.found IS NOT NULL AND CASE COALESCE(p_filter, '')
     WHEN '' THEN true
     WHEN 'suspended' THEN t.status = 'suspended'
     WHEN 'unpaid' THEN t.status <> 'deleted' AND s.status IN ('past_due', 'degraded')
     WHEN 'trial' THEN t.status <> 'deleted' AND s.status = 'trial'
     ELSE false END
   -- An exact find first; then the newest.
   ORDER BY hit.found = 'name', t.created_at DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500)
  OFFSET GREATEST(COALESCE(p_offset, 0), 0)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_find_businesses(text, text[], text[], text, text, text, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_find_businesses(text, text[], text[], text, text, text, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_find_businesses(text, text[], text[], text, text, text, int, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_find_businesses(text, text[], text[], text, text, text, int, int);
DROP POLICY dispatch ON receive_money;
REVOKE SELECT (account_number, tenant_id) ON receive_money FROM taskiem_dispatch;
