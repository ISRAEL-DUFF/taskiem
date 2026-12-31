-- Work that waits and should not (docs/operator-console.md#stuck-work):
-- orders, forms and emails on their way in, copies between businesses, files
-- to delete, webhooks and polls that stopped, data tables and customers'
-- keys. And how the connected services answer, and the keys the server
-- itself runs on (docs/operator-console.md#connected-services).
-- +goose Up

-- What was sent to us and could not be read, so was dropped: which inbox,
-- never what was in it.
CREATE TABLE inbox_drops (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  kind       text NOT NULL CHECK (kind IN ('orders', 'forms', 'family', 'emails', 'kept')),
  at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX inbox_drops_at ON inbox_drops (at);
ALTER TABLE inbox_drops ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox_drops FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON inbox_drops TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON inbox_drops TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY closing ON inbox_drops TO taskiem_closing USING (true) WITH CHECK (true);
REVOKE ALL ON inbox_drops FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON inbox_drops TO taskiem_dispatch;
GRANT SELECT, DELETE ON inbox_drops TO taskiem_closing;

-- Kept 30 days.
-- +goose StatementBegin
CREATE FUNCTION taskiem_inbox_dropped(p_kind text, p_tenant uuid)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM inbox_drops WHERE at < now() - interval '30 days';
  INSERT INTO inbox_drops (kind, tenant_id) VALUES (p_kind, p_tenant);
$$;
-- +goose StatementEnd

-- Why a copy could not be made, the last time. The wait between tries is
-- worked out from the tries, which never end: power(2, 1024) is no number,
-- and one copy that failed for six weeks would have stopped them all.
ALTER TABLE link_mirrors_due ADD COLUMN last_error text CHECK (length(last_error) <= 500), ADD COLUMN failing_since timestamptz;
ALTER TABLE link_orders_due ADD COLUMN last_error text CHECK (length(last_error) <= 500), ADD COLUMN failing_since timestamptz;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_mirrors_claim(p_limit int)
RETURNS TABLE (tenant_id uuid, invoice_id uuid)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE link_mirrors_due d SET due_at = now() + interval '1 minute' * LEAST(60, power(2, LEAST(d.tries, 10))), tries = d.tries + 1
   WHERE (d.tenant_id, d.invoice_id) IN (SELECT x.tenant_id, x.invoice_id FROM link_mirrors_due x WHERE x.due_at <= now()
                                          ORDER BY x.due_at LIMIT LEAST(GREATEST(p_limit, 1), 100) FOR UPDATE SKIP LOCKED)
  RETURNING d.tenant_id, d.invoice_id
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_orders_claim(p_limit int)
RETURNS TABLE (tenant_id uuid, kind text, object_id uuid)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE link_orders_due d SET due_at = now() + interval '1 minute' * LEAST(60, power(2, LEAST(d.tries, 10))), tries = d.tries + 1
   WHERE (d.tenant_id, d.kind, d.object_id) IN (SELECT x.tenant_id, x.kind, x.object_id FROM link_orders_due x WHERE x.due_at <= now()
                                                ORDER BY x.due_at LIMIT LEAST(GREATEST(p_limit, 1), 100) FOR UPDATE SKIP LOCKED)
  RETURNING d.tenant_id, d.kind, d.object_id
$$;
-- +goose StatementEnd

-- Since when a poll has failed.
ALTER TABLE trigger_polls ADD COLUMN failing_since timestamptz;
UPDATE trigger_polls SET failing_since = now() WHERE last_error IS NOT NULL;
CREATE POLICY dispatch ON trigger_polls FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, connector, trigger_name, connection, last_error, failing_since) ON trigger_polls TO taskiem_dispatch;

-- Since when a webhook subscription has been wrong at its provider. One the
-- business paused there is its own affair.
ALTER TABLE remote_subscriptions ADD COLUMN failing_since timestamptz;
-- +goose StatementBegin
CREATE FUNCTION taskiem_remote_subscription_failing() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.desired = 'present' AND (NEW.state = 'failed' OR NEW.last_error IS NOT NULL OR COALESCE(NEW.remote_status IN ('failing', 'broken', 'missing'), false)) THEN
    NEW.failing_since := COALESCE(NEW.failing_since, now());
  ELSE
    NEW.failing_since := NULL;
  END IF;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER remote_subscription_failing BEFORE INSERT OR UPDATE ON remote_subscriptions
  FOR EACH ROW EXECUTE FUNCTION taskiem_remote_subscription_failing();
GRANT SELECT (connector, last_error, failing_since, expires_at) ON remote_subscriptions TO taskiem_dispatch;

GRANT SELECT (updated_at, error) ON data_table_projects TO taskiem_dispatch;
GRANT SELECT (failing_since, last_error) ON tenant_byok_keys TO taskiem_dispatch;

-- Everything that waits too long, by what it is, one row each. Not for the
-- app itself: the functions below count it, and list it to staff.
-- +goose StatementBegin
CREATE FUNCTION taskiem_stuck_rows()
RETURNS TABLE (kind text, tenant_id uuid, what text, since timestamptz, error text)
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT 'orders', x.tenant_id, NULL::text, x.created_at, NULL::text FROM storefront_inbox x WHERE x.created_at < now() - interval '10 minutes'
  UNION ALL
  SELECT 'forms', x.tenant_id, NULL, x.created_at, NULL FROM form_inbox x WHERE x.created_at < now() - interval '10 minutes'
  UNION ALL
  SELECT 'family', x.tenant_id, NULL, x.created_at, NULL FROM school_family_inbox x WHERE x.created_at < now() - interval '10 minutes'
  UNION ALL
  SELECT 'emails', x.tenant_id, NULL, x.created_at, NULL FROM email_inbox x WHERE x.created_at < now() - interval '10 minutes'
  UNION ALL
  SELECT 'kept', x.tenant_id, NULL, x.created_at, NULL FROM form_left_inbox x WHERE x.created_at < now() - interval '1 hour'
  UNION ALL
  SELECT 'unread', x.tenant_id, x.kind, x.at, NULL FROM inbox_drops x WHERE x.at > now() - interval '3 days'
  UNION ALL
  -- Five tries take about half an hour.
  SELECT 'bill_copies', x.tenant_id, NULL, COALESCE(x.failing_since, x.due_at), x.last_error FROM link_mirrors_due x WHERE x.tries >= 5
  UNION ALL
  -- Money to send back to a buyer is on the same list, and is no copy.
  SELECT CASE WHEN x.kind = 'refund' THEN 'refunds' ELSE 'order_copies' END, x.tenant_id, CASE WHEN x.kind <> 'refund' THEN x.kind END,
         COALESCE(x.failing_since, x.due_at), x.last_error FROM link_orders_due x WHERE x.tries >= 5
  UNION ALL
  SELECT 'form_files', x.tenant_id, NULL, x.queued_at, NULL FROM form_file_deletions x WHERE x.queued_at < now() - interval '1 day'
  UNION ALL
  SELECT 'webhooks', x.tenant_id, x.connector, COALESCE(x.failing_since, x.expires_at), x.last_error FROM remote_subscriptions x
   WHERE x.desired = 'present' AND (x.failing_since < now() - interval '1 hour' OR x.expires_at < now() - interval '1 hour')
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = x.tenant_id AND t.status = 'active')
  UNION ALL
  SELECT 'polls', x.tenant_id, x.connector, x.failing_since, x.last_error FROM trigger_polls x
   WHERE x.failing_since < now() - interval '1 hour'
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = x.tenant_id AND t.status = 'active')
     -- One nobody asks for any more keeps the last thing it said.
     AND EXISTS (SELECT 1 FROM triggers g WHERE g.tenant_id = x.tenant_id AND g.connector = x.connector AND g.trigger_name = x.trigger_name
                    AND COALESCE(g.connection, '') = x.connection AND g.type = 'connector_event' AND g.environment = 'prod')
  UNION ALL
  SELECT 'tables', x.tenant_id, NULL, x.updated_at, x.error FROM data_table_projects x
   WHERE NOT x.own AND x.status <> 'ready' AND (x.status = 'failed' OR x.updated_at < now() - interval '30 minutes')
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = x.tenant_id AND t.status = 'active')
  UNION ALL
  -- Renewed two weeks before, or tried every six hours since.
  SELECT 'table_keys', x.tenant_id, NULL, x.token_expires_at - interval '14 days', NULL FROM data_table_projects x
   WHERE NOT x.own AND x.status = 'ready' AND x.token_expires_at < now() + interval '12 days'
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = x.tenant_id AND t.status = 'active')
  UNION ALL
  SELECT 'own_keys', x.tenant_id, NULL, COALESCE(x.failing_since, now()), x.last_error FROM tenant_byok_keys x
   WHERE x.status = 'unavailable' AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = x.tenant_id AND t.status = 'active')
$$;
-- +goose StatementEnd

-- How many of each, for the alarms: of no business.
-- +goose StatementBegin
CREATE FUNCTION taskiem_stuck_counts()
RETURNS TABLE (kind text, n bigint, businesses bigint, oldest timestamptz, newest timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.kind, count(*), count(DISTINCT s.tenant_id), min(s.since), max(s.since) FROM taskiem_stuck_rows() s GROUP BY s.kind
$$;
-- +goose StatementEnd

-- Whose they are. A person's own space has no name here.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stuck(p_kind text)
RETURNS TABLE (kind text, tenant_id uuid, business text, n bigint, oldest timestamptz, whats text[], error text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT s.kind, s.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, count(*), min(s.since),
           COALESCE(array_agg(DISTINCT s.what) FILTER (WHERE s.what IS NOT NULL), '{}'),
           (array_agg(s.error ORDER BY s.since DESC) FILTER (WHERE s.error IS NOT NULL))[1]
      FROM taskiem_stuck_rows() s JOIN tenants t ON t.id = s.tenant_id
     WHERE p_kind = '' OR s.kind = p_kind
     GROUP BY s.kind, s.tenant_id, t.kind, t.name ORDER BY min(s.since), s.tenant_id;
END $$;
-- +goose StatementEnd

-- Tries again now what waits in a queue of one business: how many.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stuck_again(p_kind text, p_tenant uuid)
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v bigint;
BEGIN
  PERFORM taskiem_platform_check();
  CASE p_kind
    WHEN 'orders' THEN UPDATE storefront_inbox x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.created_at < now() - interval '10 minutes';
    WHEN 'forms' THEN UPDATE form_inbox x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.created_at < now() - interval '10 minutes';
    WHEN 'family' THEN UPDATE school_family_inbox x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.created_at < now() - interval '10 minutes';
    WHEN 'emails' THEN UPDATE email_inbox x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.created_at < now() - interval '10 minutes';
    WHEN 'kept' THEN UPDATE form_left_inbox x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.created_at < now() - interval '1 hour';
    WHEN 'bill_copies' THEN UPDATE link_mirrors_due x SET due_at = now() WHERE x.tenant_id = p_tenant AND x.tries >= 5;
    WHEN 'order_copies' THEN UPDATE link_orders_due x SET due_at = now() WHERE x.tenant_id = p_tenant AND x.tries >= 5 AND x.kind <> 'refund';
    WHEN 'refunds' THEN UPDATE link_orders_due x SET due_at = now() WHERE x.tenant_id = p_tenant AND x.tries >= 5 AND x.kind = 'refund';
    WHEN 'form_files' THEN UPDATE form_file_deletions x SET claimed_until = NULL WHERE x.tenant_id = p_tenant AND x.queued_at < now() - interval '1 day';
    ELSE RAISE EXCEPTION 'nothing of kind % is tried again here', p_kind;
  END CASE;
  GET DIAGNOSTICS v = ROW_COUNT;
  RETURN v;
END $$;
-- +goose StatementEnd

-- How the connected services answer: what every business's calls came to, in
-- ten minutes at a time, kept a week. Never whose, nor what was asked.
CREATE TABLE connector_calls (
  connector   text NOT NULL CHECK (length(connector) <= 100),
  at          timestamptz NOT NULL,
  ok          bigint NOT NULL DEFAULT 0,
  refused     bigint NOT NULL DEFAULT 0,  -- it answered no: what was asked, or the key
  failed      bigint NOT NULL DEFAULT 0,  -- it did not answer, or could not
  failed_for  int[] NOT NULL DEFAULT '{}',  -- a short sum of each business it failed for: to count them, never to say whose
  fault       text CHECK (length(fault) <= 40),
  last_ok     timestamptz,
  last_failed timestamptz,
  PRIMARY KEY (connector, at)
);
ALTER TABLE connector_calls ENABLE ROW LEVEL SECURITY;
ALTER TABLE connector_calls FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON connector_calls TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON connector_calls TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON connector_calls FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON connector_calls TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_connector_called(p_connector text, p_ok bigint, p_refused bigint, p_failed bigint, p_failed_for int[], p_fault text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM connector_calls WHERE connector = p_connector AND at < now() - interval '7 days';
  INSERT INTO connector_calls AS c (connector, at, ok, refused, failed, failed_for, fault, last_ok, last_failed)
    VALUES (p_connector, date_bin('10 minutes', now(), 'epoch'), p_ok, p_refused, p_failed, COALESCE(p_failed_for[1:100], '{}'), p_fault,
            CASE WHEN p_ok + p_refused > 0 THEN now() END, CASE WHEN p_failed > 0 THEN now() END)
  ON CONFLICT (connector, at) DO UPDATE SET ok = c.ok + EXCLUDED.ok, refused = c.refused + EXCLUDED.refused, failed = c.failed + EXCLUDED.failed,
    failed_for = (ARRAY(SELECT DISTINCT unnest(c.failed_for || EXCLUDED.failed_for)))[1:100], fault = COALESCE(EXCLUDED.fault, c.fault),
    last_ok = COALESCE(EXCLUDED.last_ok, c.last_ok), last_failed = COALESCE(EXCLUDED.last_failed, c.last_failed);
$$;
-- +goose StatementEnd

-- Each service in the last hour, in the last ten to twenty minutes of it,
-- and in the last day.
-- +goose StatementBegin
CREATE FUNCTION taskiem_connector_health()
RETURNS TABLE (connector text, ok bigint, refused bigint, failed bigint, businesses int, now_ok bigint, now_failed bigint,
  day_ok bigint, day_refused bigint, day_failed bigint, last_ok timestamptz, last_failed timestamptz, failing_since timestamptz, fault text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH c AS (SELECT x.*, x.at > now() - interval '1 hour' AS hour, x.at > now() - interval '20 minutes' AS lately, x.at > now() - interval '1 day' AS day FROM connector_calls x)
  SELECT c.connector, COALESCE(sum(c.ok) FILTER (WHERE c.hour), 0)::bigint, COALESCE(sum(c.refused) FILTER (WHERE c.hour), 0)::bigint, COALESCE(sum(c.failed) FILTER (WHERE c.hour), 0)::bigint,
         (SELECT count(DISTINCT w)::int FROM connector_calls y, unnest(y.failed_for) w WHERE y.connector = c.connector AND y.at > now() - interval '1 hour'),
         COALESCE(sum(c.ok + c.refused) FILTER (WHERE c.lately), 0)::bigint, COALESCE(sum(c.failed) FILTER (WHERE c.lately), 0)::bigint,
         COALESCE(sum(c.ok) FILTER (WHERE c.day), 0)::bigint, COALESCE(sum(c.refused) FILTER (WHERE c.day), 0)::bigint, COALESCE(sum(c.failed) FILTER (WHERE c.day), 0)::bigint,
         max(c.last_ok), max(c.last_failed), min(c.at) FILTER (WHERE c.hour AND c.failed > 0),
         (array_agg(c.fault ORDER BY c.at DESC) FILTER (WHERE c.fault IS NOT NULL))[1]
    FROM c GROUP BY c.connector ORDER BY c.connector
$$;
-- +goose StatementEnd

-- The keys and models the server itself runs on: whether each works, and
-- when it ends. Never a value.
CREATE TABLE platform_keys (
  name       text PRIMARY KEY CHECK (name IN ('root_key', 'data_tables', 'speech_model')),
  checked_at timestamptz NOT NULL DEFAULT now(),
  ok_at      timestamptz,
  fails      int NOT NULL DEFAULT 0,  -- in a row
  bad_since  timestamptz,
  error      text CHECK (length(error) <= 500),
  ends_at    timestamptz,
  note       text CHECK (length(note) <= 200)
);
ALTER TABLE platform_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON platform_keys TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON platform_keys TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON platform_keys FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON platform_keys TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_platform_key_checked(p_name text, p_error text, p_ends_at timestamptz, p_note text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO platform_keys AS k (name, ok_at, fails, bad_since, error, ends_at, note)
    VALUES (p_name, CASE WHEN p_error IS NULL THEN now() END, CASE WHEN p_error IS NULL THEN 0 ELSE 1 END, CASE WHEN p_error IS NOT NULL THEN now() END, p_error, p_ends_at, p_note)
  ON CONFLICT (name) DO UPDATE SET checked_at = now(), ok_at = COALESCE(EXCLUDED.ok_at, k.ok_at),
    fails = CASE WHEN p_error IS NULL THEN 0 ELSE k.fails + 1 END,
    bad_since = CASE WHEN p_error IS NOT NULL THEN COALESCE(k.bad_since, now()) END, error = p_error,
    -- What was known of it stands while it does not answer.
    ends_at = CASE WHEN p_error IS NULL THEN p_ends_at ELSE k.ends_at END, note = COALESCE(p_note, k.note)
$$;
-- +goose StatementEnd
-- One the server no longer has.
-- +goose StatementBegin
CREATE FUNCTION taskiem_platform_key_gone(p_name text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM platform_keys WHERE name = p_name
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_platform_keys()
RETURNS TABLE (name text, at timestamptz, checked_at timestamptz, ok_at timestamptz, fails int, bad_since timestamptz, error text, ends_at timestamptz, note text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT k.name, now(), k.checked_at, k.ok_at, k.fails, k.bad_since, k.error, k.ends_at, k.note FROM platform_keys k ORDER BY k.name
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_stuck_rows() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_stuck_rows() FROM PUBLIC;
-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_inbox_dropped(text, uuid)', 'taskiem_stuck_counts()', 'taskiem_ops_stuck(text)', 'taskiem_ops_stuck_again(text, uuid)',
    'taskiem_connector_called(text, bigint, bigint, bigint, integer[], text)', 'taskiem_connector_health()',
    'taskiem_platform_key_checked(text, text, timestamptz, text)', 'taskiem_platform_key_gone(text)', 'taskiem_platform_keys()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_platform_keys();
DROP FUNCTION taskiem_platform_key_gone(text);
DROP FUNCTION taskiem_platform_key_checked(text, text, timestamptz, text);
DROP TABLE platform_keys;
DROP FUNCTION taskiem_connector_health();
DROP FUNCTION taskiem_connector_called(text, bigint, bigint, bigint, integer[], text);
DROP TABLE connector_calls;
DROP FUNCTION taskiem_ops_stuck_again(text, uuid);
DROP FUNCTION taskiem_ops_stuck(text);
DROP FUNCTION taskiem_stuck_counts();
DROP FUNCTION taskiem_stuck_rows();
REVOKE SELECT (failing_since, last_error) ON tenant_byok_keys FROM taskiem_dispatch;
REVOKE SELECT (updated_at, error) ON data_table_projects FROM taskiem_dispatch;
REVOKE SELECT (connector, last_error, failing_since, expires_at) ON remote_subscriptions FROM taskiem_dispatch;
DROP TRIGGER remote_subscription_failing ON remote_subscriptions;
DROP FUNCTION taskiem_remote_subscription_failing();
ALTER TABLE remote_subscriptions DROP COLUMN failing_since;
REVOKE SELECT (tenant_id, connector, trigger_name, connection, last_error, failing_since) ON trigger_polls FROM taskiem_dispatch;
DROP POLICY dispatch ON trigger_polls;
ALTER TABLE trigger_polls DROP COLUMN failing_since;
ALTER TABLE link_orders_due DROP COLUMN last_error, DROP COLUMN failing_since;
ALTER TABLE link_mirrors_due DROP COLUMN last_error, DROP COLUMN failing_since;
DROP FUNCTION taskiem_inbox_dropped(text, uuid);
DROP TABLE inbox_drops;
