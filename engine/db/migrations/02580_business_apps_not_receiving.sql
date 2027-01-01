-- Business apps, a company that does not answer for payments
-- (docs/spec/business-apps.md §14.2): what people pay is in its wallet, and
-- its system has not said it has it.
--
-- * One payment not answered for a day, or three of at least two people for
--   an hour: nobody is asked for more money (pay_held_at). The rest of the
--   app works, and the company is asked on. All of them answered, it opens
--   again by itself.
-- * A week with no answer to any of them (from pay_held_at, or the last one,
--   pay_heard_at): the app stops, as Taskiem's people stop one. Only they let
--   it go on.
-- * Telling the company goes on for 30 days, not one. app_payments.late_at:
--   the person, and Taskiem's people, were told after a day.

-- +goose Up
ALTER TABLE business_apps
  ADD COLUMN pay_held_at timestamptz,
  ADD COLUMN pay_heard_at timestamptz,
  -- Its people were last told that it is held; and when to look again,
  -- while it is.
  ADD COLUMN pay_told_at timestamptz,
  ADD COLUMN pay_look_at timestamptz;
CREATE INDEX business_apps_pay_look ON business_apps (pay_look_at) WHERE pay_look_at IS NOT NULL;
ALTER TABLE app_payments ADD COLUMN late_at timestamptz;
CREATE INDEX app_payments_unanswered ON app_payments (tenant_id) WHERE state = 'paid' AND told_at IS NULL;
GRANT UPDATE (pay_held_at, pay_heard_at, pay_told_at, pay_look_at) ON business_apps TO taskiem_app;
GRANT SELECT (pay_held_at, pay_heard_at, pay_look_at), UPDATE (pay_held_at, pay_look_at) ON business_apps TO taskiem_dispatch;
GRANT SELECT (run_id), UPDATE (gave_up_at, tell_next_at) ON app_payments TO taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_money_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT 'tell', p.tenant_id, p.id FROM app_payments p
    WHERE p.state = 'paid' AND p.told_at IS NULL AND p.gave_up_at IS NULL AND p.tell_next_at <= now()
    ORDER BY p.tell_next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'refund', r.tenant_id, r.id FROM app_payment_refunds r
    WHERE r.state IN ('due', 'short') AND r.next_at <= now()
    ORDER BY r.next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'hold', a.tenant_id, a.tenant_id FROM business_apps a
    WHERE a.pay_look_at <= now()
    ORDER BY a.pay_look_at LIMIT least(greatest(p_limit, 1), 200))
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_moderate(p_tenant uuid, p_action text, p_words text, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people check an app' USING ERRCODE = '42501';
  END IF;
  IF COALESCE(p_by, '') = '' OR p_action IN ('check', 'stop') AND COALESCE(btrim(p_words), '') = '' THEN
    RAISE EXCEPTION 'who, and in what words' USING ERRCODE = '22023';
  END IF;
  CASE p_action
    WHEN 'check' THEN UPDATE business_apps SET checked_at = now(), checked_by = p_by, checked_as = left(btrim(p_words), 200) WHERE tenant_id = p_tenant;
    WHEN 'stop' THEN UPDATE business_apps SET stopped_at = now(), stopped_by = p_by, stopped_note = left(btrim(p_words), 500) WHERE tenant_id = p_tenant;
    WHEN 'resume' THEN
      -- One held for payments it never answered gets its week again, and is
      -- asked about them again.
      UPDATE business_apps SET stopped_at = NULL, stopped_by = NULL, stopped_note = NULL,
        pay_held_at = CASE WHEN pay_held_at IS NOT NULL THEN now() END, pay_look_at = CASE WHEN pay_held_at IS NOT NULL THEN now() END WHERE tenant_id = p_tenant;
      IF FOUND THEN
        UPDATE app_payments SET gave_up_at = NULL, tell_next_at = now() WHERE tenant_id = p_tenant AND state = 'paid' AND told_at IS NULL;
        RETURN;
      END IF;
    ELSE RAISE EXCEPTION 'no such action %', p_action USING ERRCODE = '22023';
  END CASE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002';
  END IF;
END
$$;
-- +goose StatementEnd

-- The app of a company that answered for none of its payments for a week
-- stops. The business's own role may not write that; this does, and only
-- when it is so. Whether it did.
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_unheard_stop(p_tenant uuid) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_tenant IS NULL OR NOT p_tenant = ANY (taskiem_tenant_scope()) THEN
    RAISE EXCEPTION 'a business stops its own app only' USING ERRCODE = '42501';
  END IF;
  UPDATE business_apps a SET stopped_at = now(), stopped_by = 'taskiem', stopped_note = 'It has not confirmed payments for a week.'
   WHERE a.tenant_id = p_tenant AND a.stopped_at IS NULL AND a.status <> 'closed' AND greatest(a.pay_held_at, a.pay_heard_at) <= now() - interval '7 days'
     AND a.pay_held_at IS NOT NULL
     AND EXISTS (SELECT 1 FROM app_payments p WHERE p.tenant_id = p_tenant AND p.state = 'paid' AND p.told_at IS NULL AND p.run_id IS NULL);
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  UPDATE app_payments SET gave_up_at = now() WHERE tenant_id = p_tenant AND state = 'paid' AND told_at IS NULL AND run_id IS NULL AND gave_up_at IS NULL;
  RETURN true;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_unheard_stop(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_unheard_stop(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_unheard_stop(uuid) TO taskiem_app;

-- What a person reads of an app says whether it is paid now.
DROP FUNCTION taskiem_app_find(text);
DROP FUNCTION taskiem_person_app_list(uuid);
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_find(p_handle text)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date, pay_held boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on, a.pay_held_at IS NOT NULL
    FROM app_handles h
    JOIN business_apps a ON a.tenant_id = h.tenant_id
    JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, taskiem_person_scope())
   WHERE (h.handle = p_handle OR h.once @> ARRAY[p_handle]) AND h.live_at IS NOT NULL AND (h.free_at IS NULL OR h.free_at > now()) AND a.checked_at IS NOT NULL AND a.status <> 'draft'
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_app_list(p_person uuid)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date,
  sees text[], reminders boolean, added_at timestamptz, last_used_at timestamptz, on_whatsapp boolean, pay_held boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person lists their own apps only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL OR t.status <> 'active' THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on,
         p.sees, p.reminders, p.added_at, p.last_used_at, a.on_whatsapp, a.pay_held_at IS NOT NULL
    FROM person_apps p
    JOIN business_apps a ON a.tenant_id = p.tenant_id
    JOIN tenants t ON t.id = a.tenant_id
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, p_person)
   WHERE p.person_id = p_person
   ORDER BY COALESCE(p.last_used_at, p.added_at) DESC
   LIMIT 60;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_find(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_find(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_find(text) TO taskiem_app;
ALTER FUNCTION taskiem_person_app_list(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_person_app_list(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_app_list(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_person_app_list(uuid);
DROP FUNCTION taskiem_app_find(text);
-- +goose StatementBegin
CREATE FUNCTION taskiem_app_find(p_handle text)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on
    FROM app_handles h
    JOIN business_apps a ON a.tenant_id = h.tenant_id
    JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, taskiem_person_scope())
   WHERE (h.handle = p_handle OR h.once @> ARRAY[p_handle]) AND h.live_at IS NOT NULL AND (h.free_at IS NULL OR h.free_at > now()) AND a.checked_at IS NOT NULL AND a.status <> 'draft'
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_app_list(p_person uuid)
RETURNS TABLE (tenant_id uuid, handle text, business text, checked_as text, checked_at timestamptz, status text, stopped_note text, version int, document jsonb, links text[], closes_on date,
  sees text[], reminders boolean, added_at timestamptz, last_used_at timestamptz, on_whatsapp boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person lists their own apps only' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  SELECT a.tenant_id, v.document ->> 'handle', t.name, a.checked_as, a.checked_at,
         CASE WHEN a.stopped_at IS NOT NULL OR t.status <> 'active' THEN 'stopped' ELSE a.status END, a.stopped_note, v.version, v.document, v.links, a.closes_on,
         p.sees, p.reminders, p.added_at, p.last_used_at, a.on_whatsapp
    FROM person_apps p
    JOIN business_apps a ON a.tenant_id = p.tenant_id
    JOIN tenants t ON t.id = a.tenant_id
    JOIN business_app_versions v ON v.tenant_id = a.tenant_id AND v.version = taskiem_app_version_of(a.tenant_id, a.live_version, a.some_version, a.some_share, p_person)
   WHERE p.person_id = p_person
   ORDER BY COALESCE(p.last_used_at, p.added_at) DESC
   LIMIT 60;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_find(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_find(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_find(text) TO taskiem_app;
ALTER FUNCTION taskiem_person_app_list(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_person_app_list(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_app_list(uuid) TO taskiem_app;
DROP FUNCTION taskiem_app_unheard_stop(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_money_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT 'tell', p.tenant_id, p.id FROM app_payments p
    WHERE p.state = 'paid' AND p.told_at IS NULL AND p.gave_up_at IS NULL AND p.tell_next_at <= now()
    ORDER BY p.tell_next_at LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'refund', r.tenant_id, r.id FROM app_payment_refunds r
    WHERE r.state IN ('due', 'short') AND r.next_at <= now()
    ORDER BY r.next_at LIMIT least(greatest(p_limit, 1), 200))
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_app_moderate(p_tenant uuid, p_action text, p_words text, p_by text) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s people check an app' USING ERRCODE = '42501';
  END IF;
  IF COALESCE(p_by, '') = '' OR p_action IN ('check', 'stop') AND COALESCE(btrim(p_words), '') = '' THEN
    RAISE EXCEPTION 'who, and in what words' USING ERRCODE = '22023';
  END IF;
  CASE p_action
    WHEN 'check' THEN UPDATE business_apps SET checked_at = now(), checked_by = p_by, checked_as = left(btrim(p_words), 200) WHERE tenant_id = p_tenant;
    WHEN 'stop' THEN UPDATE business_apps SET stopped_at = now(), stopped_by = p_by, stopped_note = left(btrim(p_words), 500) WHERE tenant_id = p_tenant;
    WHEN 'resume' THEN UPDATE business_apps SET stopped_at = NULL, stopped_by = NULL, stopped_note = NULL WHERE tenant_id = p_tenant;
    ELSE RAISE EXCEPTION 'no such action %', p_action USING ERRCODE = '22023';
  END CASE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such app' USING ERRCODE = 'P0002';
  END IF;
END
$$;
-- +goose StatementEnd
REVOKE SELECT (run_id), UPDATE (gave_up_at, tell_next_at) ON app_payments FROM taskiem_dispatch;
DROP INDEX app_payments_unanswered;
ALTER TABLE app_payments DROP COLUMN late_at;
ALTER TABLE business_apps DROP COLUMN pay_held_at, DROP COLUMN pay_heard_at, DROP COLUMN pay_told_at, DROP COLUMN pay_look_at;
