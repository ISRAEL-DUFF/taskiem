-- +goose Up
-- People who should be told and were not (docs/help/problems.md, Settings).

-- A task or an order from the desk given to a person is a push of "Orders
-- and money", which every device takes from the start; as an alert it reached
-- only owners and admins.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money'
      OR p_group LIKE 'task:%' OR p_group LIKE 'desk:%'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd

-- Keys that stop, or have, of which nobody was told yet: an API key about to
-- end, one whose maker left (it stops with them, api/auth.go), and a
-- business's own encryption key Taskiem cannot use, where no rule tells of
-- it (engine/alerts/keysstop.go). Only ids: names are read in the business's
-- own transaction.
GRANT SELECT (id) ON tenant_byok_keys TO taskiem_dispatch;
GRANT SELECT (kind) ON alert_rules TO taskiem_dispatch;
GRANT SELECT (tenant_id, kind, dedup_key) ON alerts TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_keys_stopping(p_before timestamptz, p_limit int)
RETURNS TABLE (tenant_id uuid, what text, id uuid, at timestamptz, dedup text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH live AS (
    SELECT k.tenant_id, k.id, k.expires_at, k.created_at, k.last_used_at,
           EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id AND u.status = 'active'
                    WHERE m.tenant_id = k.tenant_id AND m.user_id = k.owner_id) AS held
      FROM api_keys k WHERE k.revoked_at IS NULL AND k.expires_at > now()
  ), found AS (
    SELECT l.tenant_id, 'api_key_ending' AS what, l.id, l.expires_at AS at, l.id::text || '@' || extract(epoch FROM l.expires_at)::bigint AS dedup
      FROM live l WHERE l.held AND l.expires_at < p_before AND l.expires_at - l.created_at > interval '8 days'
    UNION ALL
    SELECT l.tenant_id, 'api_key_owner_left', l.id, l.expires_at, l.id::text
      FROM live l WHERE NOT l.held AND l.last_used_at > now() - interval '90 days'
    UNION ALL
    SELECT b.tenant_id, 'key_health', b.id, b.failing_since, b.id::text || '@' || extract(epoch FROM b.failing_since)::bigint
      FROM tenant_byok_keys b
     WHERE b.status = 'unavailable' AND b.failing_since IS NOT NULL
       AND NOT EXISTS (SELECT 1 FROM alert_rules r WHERE r.tenant_id = b.tenant_id AND r.enabled AND r.kind = 'key_health')
  )
  SELECT f.tenant_id, f.what, f.id, f.at, f.dedup FROM found f JOIN tenants t ON t.id = f.tenant_id AND t.status = 'active'
   WHERE NOT EXISTS (SELECT 1 FROM alerts a WHERE a.tenant_id = f.tenant_id AND a.kind = f.what AND a.dedup_key = f.dedup)
   ORDER BY f.at LIMIT p_limit
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_keys_stopping(timestamptz, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_keys_stopping(timestamptz, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_keys_stopping(timestamptz, int) TO taskiem_app;

-- Members whose WhatsApp or Telegram has been silent so long that it rests
-- within p_warn days (taskiem_bindings_dormant_sweep), each with one
-- business of theirs to be told in (api/chat_dormant.go).
-- +goose StatementBegin
CREATE FUNCTION taskiem_bindings_resting_soon(p_days int, p_warn int, p_limit int)
RETURNS TABLE (channel text, user_id uuid, tenant_id uuid, last_active_at timestamptz, dedup text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH quiet AS (
    SELECT 'whatsapp' AS channel, b.user_id, b.last_active_at, 'whatsapp:' || b.user_id || ':' || extract(epoch FROM b.last_active_at)::bigint AS dedup
      FROM whatsapp_bindings b WHERE b.dormant_at IS NULL
    UNION ALL
    SELECT 'telegram', b.user_id, b.last_active_at, 'telegram:' || b.user_id || ':' || extract(epoch FROM b.last_active_at)::bigint
      FROM telegram_bindings b WHERE b.dormant_at IS NULL
  )
  SELECT q.channel, q.user_id, h.tenant_id, q.last_active_at, q.dedup
    FROM quiet q
    JOIN LATERAL (SELECT m.tenant_id FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
                   WHERE m.user_id = q.user_id ORDER BY (m.role = 'owner') DESC, m.tenant_id LIMIT 1) h ON true
   WHERE p_days > p_warn AND q.last_active_at < now() - make_interval(days => p_days - p_warn) AND q.last_active_at >= now() - make_interval(days => p_days)
     AND NOT EXISTS (SELECT 1 FROM alerts a WHERE a.tenant_id = h.tenant_id AND a.kind = 'chat_resting' AND a.dedup_key = q.dedup)
   ORDER BY q.last_active_at LIMIT p_limit
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_bindings_resting_soon(int, int, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_bindings_resting_soon(int, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_bindings_resting_soon(int, int, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_bindings_resting_soon(int, int, int);
DROP FUNCTION taskiem_keys_stopping(timestamptz, int);
REVOKE SELECT (tenant_id, kind, dedup_key) ON alerts FROM taskiem_dispatch;
REVOKE SELECT (kind) ON alert_rules FROM taskiem_dispatch;
REVOKE SELECT (id) ON tenant_byok_keys FROM taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd
