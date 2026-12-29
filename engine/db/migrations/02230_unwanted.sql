-- +goose Up
-- Unwanted contact between businesses and with customers, sign-ups staff
-- block, a field agent's visits, and API keys that leaked
-- (docs/operator-console.md#stop-unwanted-contact, #block-sign-ups,
-- #undo-an-agents-check, #a-leaked-api-key).

-- A business that may not send offers, or ask new businesses to connect:
-- stopped by staff, or by itself when too many said no. One lifted stays,
-- so that only what came after it counts again.
CREATE TABLE business_stops (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  what       text NOT NULL CHECK (what IN ('offers', 'links')),
  stopped_at timestamptz NOT NULL DEFAULT now(),
  stopped_by text NOT NULL,
  reason     text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  lifted_at  timestamptz,
  lifted_by  text,
  PRIMARY KEY (tenant_id, what)
);
ALTER TABLE business_stops ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_stops FORCE ROW LEVEL SECURITY;
CREATE POLICY own ON business_stops FOR SELECT TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON business_stops TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY closing ON business_stops TO taskiem_closing USING (true);
REVOKE ALL ON business_stops FROM PUBLIC;
GRANT SELECT (tenant_id, what, stopped_at, lifted_at) ON business_stops TO taskiem_app;
GRANT SELECT, INSERT, UPDATE ON business_stops TO taskiem_dispatch;
GRANT SELECT, DELETE ON business_stops TO taskiem_closing;

-- Email domains that may not sign up, beside the ones built in; and ways
-- in that are paused.
CREATE TABLE signup_blocks (
  domain text PRIMARY KEY CHECK (domain ~ '^[a-z0-9-]+(\.[a-z0-9-]+)+$' AND length(domain) <= 253),
  reason text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  by     text NOT NULL,
  at     timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE signup_pauses (
  way    text PRIMARY KEY CHECK (way IN ('signup', 'phone', 'app', 'whatsapp', 'telegram', 'slack', 'agent')),
  reason text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  by     text NOT NULL,
  at     timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE signup_blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE signup_blocks FORCE ROW LEVEL SECURITY;
ALTER TABLE signup_pauses ENABLE ROW LEVEL SECURITY;
ALTER TABLE signup_pauses FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON signup_blocks TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY no_direct_access ON signup_pauses TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON signup_blocks TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE POLICY dispatch ON signup_pauses TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON signup_blocks, signup_pauses FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON signup_blocks, signup_pauses TO taskiem_dispatch;

-- A report one business makes of another, from their conversation: kept as
-- a person's report of a business is, with the business it was made for.
ALTER TABLE customer_reports ADD COLUMN from_tenant uuid REFERENCES tenants(id) ON DELETE SET NULL;

GRANT SELECT (name, prefix, last_used_at) ON api_keys TO taskiem_dispatch;
CREATE INDEX api_keys_prefix ON api_keys (prefix);
CREATE INDEX tenant_verifications_actor ON tenant_verifications (actor, created_at DESC);
CREATE INDEX tenant_verifications_removed_actor ON tenant_verifications_removed (actor, created_at DESC);
CREATE POLICY dispatch_read ON tenant_verifications_removed FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT ON tenant_verifications_removed TO taskiem_dispatch;

-- Stops one of the two for a business; false when it is stopped already.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stop(p_tenant uuid, p_what text, p_reason text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  INSERT INTO business_stops AS s (tenant_id, what, reason, stopped_by) VALUES (p_tenant, p_what, left(btrim(p_reason), 500), p_by)
    ON CONFLICT (tenant_id, what) DO UPDATE SET reason = EXCLUDED.reason, stopped_by = EXCLUDED.stopped_by, stopped_at = now(), lifted_at = NULL, lifted_by = NULL
      WHERE s.lifted_at IS NOT NULL;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_stop(uuid,text,text,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_stop(uuid,text,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_stop(uuid,text,text,text) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_unstop(p_tenant uuid, p_what text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE business_stops SET lifted_at = now(), lifted_by = p_by WHERE tenant_id = p_tenant AND what = p_what AND lifted_at IS NULL;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_unstop(uuid,text,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_unstop(uuid,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_unstop(uuid,text,text) TO taskiem_app;

-- What is stopped now: one business's, or everyone's.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_stops(p_tenant uuid) RETURNS TABLE (tenant_id uuid, business text, what text, stopped_at timestamptz, stopped_by text, reason text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, t.name, s.what, s.stopped_at, s.stopped_by, s.reason FROM business_stops s JOIN tenants t ON t.id = s.tenant_id
   WHERE s.lifted_at IS NULL AND (s.tenant_id = p_tenant OR p_tenant IS NULL AND t.status = 'active') ORDER BY s.stopped_at DESC, s.tenant_id, s.what LIMIT 200;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_stops(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_stops(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_stops(uuid) TO taskiem_app;

-- A business's links to others in 30 days: how many, never with whom.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_links(p_tenant uuid) RETURNS TABLE (active bigint, asked bigint, refused bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT count(*) FILTER (WHERE l.status = 'active' AND l.connected),
         -- One made by an order asked nothing; an ask to connect since is
         -- kept beside it (01890).
         count(*) FILTER (WHERE l.requested_by = p_tenant AND l.how <> 'order' AND l.requested_at > now() - interval '30 days' OR l.connect_by = p_tenant AND l.connect_at > now() - interval '30 days'),
         count(*) FILTER (WHERE l.connect_by = p_tenant AND l.connect_at > now() - interval '30 days' AND l.connect_declined
           OR l.requested_by = p_tenant AND l.how <> 'order' AND l.requested_at > now() - interval '30 days' AND l.ended_by IS NULL
           AND (l.status = 'declined' OR l.status = 'blocked' AND taskiem_link_blocked_by(l, CASE WHEN l.a_tenant = p_tenant THEN l.b_tenant ELSE l.a_tenant END)))
    FROM business_links l WHERE p_tenant IN (l.a_tenant, l.b_tenant);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_links(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_links(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_links(uuid) TO taskiem_app;

-- After a business says no to another's request: stops the asker when 5 or
-- more, and at least half of those it asked in 30 days, said no.
-- +goose StatementBegin
CREATE FUNCTION taskiem_links_unwanted(p_link uuid) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_by uuid;
  v_since timestamptz;
  v_asked bigint;
  v_refused bigint;
BEGIN
  -- Asked by the business that answered, in its own scope.
  -- Two that trade without being connected: who asked to connect since.
  SELECT CASE WHEN l.connected THEN l.requested_by ELSE l.connect_by END INTO v_by FROM business_links l WHERE l.id = p_link AND taskiem_link_self() IN (l.a_tenant, l.b_tenant);
  IF v_by = taskiem_link_self() THEN
    RETURN false;
  END IF;
  IF v_by IS NULL THEN
    RETURN false;
  END IF;
  SELECT GREATEST(now() - interval '30 days', (SELECT s.lifted_at FROM business_stops s WHERE s.tenant_id = v_by AND s.what = 'links')) INTO v_since;
  SELECT count(*), count(*) FILTER (WHERE l.connect_by = v_by AND l.connect_declined OR l.requested_by = v_by AND l.how <> 'order' AND l.ended_by IS NULL AND (l.status = 'declined'
           OR l.status = 'blocked' AND taskiem_link_blocked_by(l, CASE WHEN l.a_tenant = v_by THEN l.b_tenant ELSE l.a_tenant END)))
    INTO v_asked, v_refused FROM business_links l
   WHERE l.requested_by = v_by AND l.how <> 'order' AND l.requested_at > v_since OR l.connect_by = v_by AND l.connect_at > v_since;
  IF v_refused < 5 OR v_refused * 2 < v_asked THEN
    RETURN false;
  END IF;
  INSERT INTO business_stops AS s (tenant_id, what, reason, stopped_by)
    VALUES (v_by, 'links', v_refused || ' of the ' || v_asked || ' businesses it asked to connect in 30 days said no', 'system')
    ON CONFLICT (tenant_id, what) DO UPDATE SET reason = EXCLUDED.reason, stopped_by = 'system', stopped_at = now(), lifted_at = NULL, lifted_by = NULL
      WHERE s.lifted_at IS NOT NULL;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_links_unwanted(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_links_unwanted(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_links_unwanted(uuid) TO taskiem_app;

-- As 01890, but for a business that is stopped, and one asked twice in a day.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_request(p_target uuid, p_code text, p_phone text, p_slug text, p_role text, p_actor_type text, p_actor_id text)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  v_target uuid := p_target;
  v_how text := 'search';
  v_link business_links%ROWTYPE;
  v_id uuid;
BEGIN
  IF p_role NOT IN ('supplier', 'customer', 'both') THEN
    RAISE EXCEPTION 'a link''s role is supplier, customer or both' USING ERRCODE = '22023';
  END IF;
  -- Stopped by Taskiem, or because too many said no (business_stops). Said
  -- before the business is looked for, so the answer tells nothing of it.
  IF EXISTS (SELECT 1 FROM business_stops s WHERE s.tenant_id = v_me AND s.what = 'links' AND s.lifted_at IS NULL) THEN
    RAISE EXCEPTION 'link requests are stopped' USING ERRCODE = '55006';
  END IF;
  IF p_code IS NOT NULL THEN
    v_how := 'code';
    SELECT ls.tenant_id INTO v_target FROM link_settings ls JOIN tenants t ON t.id = ls.tenant_id AND t.status = 'active' AND t.kind = 'business'
     WHERE ls.code = lower(p_code);
    IF v_target IS NULL OR v_target = v_me THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF p_target IS NULL THEN
    v_how := 'blind';
    IF p_phone IS NOT NULL THEN
      v_target := taskiem_link_phone_business(p_phone);
    ELSIF p_slug IS NOT NULL THEN
      SELECT s.tenant_id INTO v_target FROM storefronts s JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active' AND t.kind = 'business'
       WHERE s.published_slug = lower(p_slug) AND s.status = 'published';
    END IF;
    IF v_target IS NULL OR v_target = v_me THEN
      RETURN NULL;
    END IF;
  ELSIF v_target = v_me OR NOT (taskiem_link_findable(v_target)
        -- One that ordered from us, or we from it, without being connected.
        OR EXISTS (SELECT 1 FROM business_links b WHERE b.a_tenant = LEAST(v_me, v_target) AND b.b_tenant = GREATEST(v_me, v_target) AND NOT b.connected AND b.begun_at IS NOT NULL)) THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  -- The quota, for requests by search and code: a blind one is counted on
  -- the requester's own side, before this function is called.
  IF v_how <> 'blind' AND (SELECT count(*) FROM business_links WHERE requested_by = v_me AND how <> 'blind' AND requested_at > now() - interval '1 day' AND how <> 'order')
       + (SELECT count(*) FROM business_links WHERE connect_by = v_me AND connect_at > now() - interval '1 day') >= 20 THEN
    RAISE EXCEPTION 'too many link requests today' USING ERRCODE = '53400';
  END IF;

  -- One at a time for the two of them (taskiem_link_shop).
  PERFORM pg_advisory_xact_lock(hashtextextended('link-pair:' || LEAST(v_me, v_target)::text || ':' || GREATEST(v_me, v_target)::text, 0));
  SELECT * INTO v_link FROM business_links WHERE a_tenant = LEAST(v_me, v_target) AND b_tenant = GREATEST(v_me, v_target) FOR UPDATE;
  IF FOUND AND v_how = 'blind' AND taskiem_link_view(v_link, v_me) IS NOT NULL THEN
    -- A business the caller already sees: the row is left as it is, so
    -- nothing about it says whether the number or address was its.
    RETURN NULL;
  END IF;
  IF FOUND AND NOT v_link.connected AND v_link.status = 'blocked' THEN
    IF taskiem_link_blocked_by(v_link, v_target) THEN
      -- Blocked by the business asked: taken and dropped, and read by the
      -- one that asked as an ask not answered yet.
      UPDATE business_links SET connect_by = v_me, connect_actor = p_actor_type || ':' || p_actor_id, connect_role = p_role,
             connect_at = now(), connect_until = now() + interval '30 days', connect_declined = true, connect_hidden = v_how = 'blind',
             blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
       WHERE id = v_link.id AND (connect_by IS DISTINCT FROM v_me OR connect_until <= now() OR connect_hidden);
      RETURN NULL;
    END IF;
    -- By us alone: asking lifts it, and they may trade again.
    UPDATE business_links SET status = 'active', blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL, closing = false WHERE id = v_link.id;
    SELECT * INTO v_link FROM business_links WHERE id = v_link.id;
  END IF;
  IF FOUND AND NOT v_link.connected AND v_link.status = 'active' THEN
    -- They trade already, without being connected (01890): the ask is kept
    -- beside it, and everything between them carries on.
    IF v_link.connect_by = v_target AND NOT v_link.connect_declined AND v_link.connect_until > now() THEN
      RETURN NULL;
    END IF;
    IF v_link.connect_by = v_me AND v_link.connect_until > now() THEN
      UPDATE business_links SET connect_hidden = connect_hidden AND v_how = 'blind', connect_role = CASE WHEN connect_hidden AND v_how <> 'blind' THEN p_role ELSE connect_role END
       WHERE id = v_link.id;
      RETURN NULL;
    END IF;
    UPDATE business_links SET connect_by = v_me, connect_actor = p_actor_type || ':' || p_actor_id, connect_role = p_role,
           connect_at = now(), connect_until = now() + interval '30 days', connect_declined = false, connect_hidden = v_how = 'blind'
     WHERE id = v_link.id;
    PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    PERFORM taskiem_link_audit_other(v_me, v_target, v_link.id, p_actor_type, p_actor_id, 'link.requested', jsonb_build_object('how', v_how));
    RETURN v_target;
  END IF;
  IF FOUND AND v_link.status IN ('requested', 'declined') AND v_link.expires_at > now() AND v_link.requested_by = v_me THEN
    -- Ours, still within its 30 days (declined or not, as far as we know):
    -- shown again if we had cancelled it, and the other side not told
    -- twice. Asked by search or code where a blind one stood, it is that
    -- request now, with its own clock.
    IF v_link.how = 'blind' AND v_how <> 'blind' THEN
      UPDATE business_links SET how = v_how, role = p_role, requester_actor = p_actor_type || ':' || p_actor_id,
             requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false
       WHERE id = v_link.id;
      PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    ELSE
      UPDATE business_links SET requester_hidden = false WHERE id = v_link.id;
    END IF;
    RETURN NULL;
  END IF;
  IF FOUND AND (v_link.status = 'active'
      OR (v_link.status = 'requested' AND v_link.expires_at > now() AND v_link.requested_by = v_target)) THEN
    -- Linked, or a request already waiting either way: nothing new.
    RETURN NULL;
  END IF;
  IF FOUND AND v_link.status = 'blocked' AND taskiem_link_blocked_by(v_link, v_target) THEN
    -- Blocked by the business asked: taken and dropped, and read by the
    -- requester exactly as a declined one is. Within our 30 days the clock
    -- stands (a blind one asked by search or code becomes that request, as
    -- above); after them it starts again. Our own block, if we had one
    -- too, is lifted by asking.
    IF v_link.requested_by = v_me AND v_link.expires_at > now() AND v_link.ended_by IS NULL THEN
      IF v_link.how = 'blind' AND v_how <> 'blind' THEN
        UPDATE business_links SET how = v_how, role = p_role, requester_actor = p_actor_type || ':' || p_actor_id,
               requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false,
               blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
         WHERE id = v_link.id;
        PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
      ELSE
        UPDATE business_links SET requester_hidden = false,
               blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
         WHERE id = v_link.id;
      END IF;
      RETURN NULL;
    END IF;
    UPDATE business_links SET requested_by = v_me, requester_actor = p_actor_type || ':' || p_actor_id, how = v_how, role = p_role,
           requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false, ended_by = NULL, ended_at = NULL,
           blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
     WHERE id = v_link.id;
    PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    RETURN NULL;
  END IF;
  IF FOUND AND v_link.status = 'cancelled' AND v_link.requested_by = v_me AND v_link.requested_at > now() - interval '1 day' THEN
    -- Taken back and asked again within a day: it stands again, and the
    -- other side, who was told of it once, is not told twice.
    UPDATE business_links SET status = 'requested', role = p_role, requester_actor = p_actor_type || ':' || p_actor_id, expires_at = now() + interval '30 days',
           how = v_how, requester_hidden = false WHERE id = v_link.id;
    PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    RETURN NULL;
  END IF;
  -- Anything else (ended, cancelled, declined or expired, or blocked by
  -- us, which asking again lifts) becomes a new request.
  IF FOUND THEN
    v_id := v_link.id;
    UPDATE business_links SET status = 'requested', requested_by = v_me, requester_actor = p_actor_type || ':' || p_actor_id, how = v_how, role = p_role,
           requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false,
           answered_at = NULL, answered_actor = NULL, closing = false, begun_at = NULL, blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL
     WHERE id = v_id;
  ELSE
    v_id := gen_random_uuid();
    INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at)
    VALUES (v_id, LEAST(v_me, v_target), GREATEST(v_me, v_target), 'requested', v_me, p_actor_type || ':' || p_actor_id, v_how, p_role, now() + interval '30 days');
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_id::text, jsonb_build_object('how', v_how, 'role', p_role));
  PERFORM taskiem_link_audit_other(v_me, v_target, v_id, p_actor_type, p_actor_id, 'link.requested', jsonb_build_object('how', v_how));
  RETURN v_target;
END
$function$;
-- +goose StatementEnd

DROP FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_customer_reports(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, tenant_id uuid, business text, reason text, note text, messages integer, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone, taken_by text, taken_at timestamp with time zone, from_business text)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.tenant_id, t.name, r.reason, r.note, COALESCE(r.message_count, jsonb_array_length(r.messages)),
         r.status, r.created_at, r.reviewed_by, r.reviewed_at, w.taken_by, w.taken_at,
         (SELECT f.name FROM tenants f WHERE f.id = r.from_tenant)
    FROM customer_reports r JOIN tenants t ON t.id = r.tenant_id
    LEFT JOIN review_work w ON w.kind = 'customer' AND w.item = r.id
   WHERE (r.status = p_status OR p_status = 'all') AND (p_id IS NULL OR r.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_status = 'open' THEN r.created_at END, r.created_at DESC, r.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) TO taskiem_app;

-- The API key of an id, or of a digest, or those that start so: never the key.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_keys(p_id uuid, p_hash bytea, p_prefix text) RETURNS TABLE (id uuid, tenant_id uuid, business text, name text, prefix text, permissions text[], environment text, created_at timestamptz, last_used_at timestamptz, expires_at timestamptz, revoked_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT k.id, k.tenant_id, t.name, k.name, k.prefix, k.permissions, k.environment, k.created_at, k.last_used_at, k.expires_at, k.revoked_at
    FROM api_keys k JOIN tenants t ON t.id = k.tenant_id WHERE k.id = p_id OR k.key_hash = p_hash OR k.prefix = p_prefix ORDER BY k.created_at DESC LIMIT 20;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_keys(uuid,bytea,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_keys(uuid,bytea,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_keys(uuid,bytea,text) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_key_revoke(p_id uuid) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE api_keys SET revoked_at = now() WHERE id = p_id AND revoked_at IS NULL;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_key_revoke(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_key_revoke(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_key_revoke(uuid) TO taskiem_app;

-- The visits an agent recorded, those taken away last.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_agent_visits(p_agent uuid) RETURNS TABLE (id uuid, tenant_id uuid, business text, at timestamptz, note text, lat double precision, lng double precision, removed_at timestamptz, removed_by text, reason text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT v.id, v.tenant_id, t.name, v.created_at, v.detail->>'note', (v.detail->>'lat')::float8, (v.detail->>'lng')::float8, v.removed_at, v.removed_by, v.reason
    FROM (SELECT g.id, g.tenant_id, g.created_at, g.actor, g.detail, NULL::timestamptz AS removed_at, NULL::text AS removed_by, NULL::text AS reason
            FROM tenant_verifications g WHERE g.method = 'agent_visit'
          UNION ALL SELECT x.id, x.tenant_id, x.created_at, x.actor, x.detail, x.removed_at, x.removed_by, x.reason FROM tenant_verifications_removed x WHERE x.method = 'agent_visit') v
    JOIN agents a ON v.actor = 'agent:' || a.code JOIN tenants t ON t.id = v.tenant_id
   WHERE a.id = p_agent ORDER BY v.removed_at IS NOT NULL, v.created_at DESC, v.id LIMIT 500;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_agent_visits(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_agent_visits(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_agent_visits(uuid) TO taskiem_app;

-- Takes away one visit of an agent's: whether the business is verified still
-- by another check, or null when there was no such visit.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_unverify_visit(p_agent uuid, p_tenant uuid, p_id uuid, p_reason text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_left boolean;
BEGIN
  IF NOT ('ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid = ANY (taskiem_tenant_scope()) AND p_tenant = ANY (taskiem_tenant_scope())) THEN
    RAISE EXCEPTION 'only Taskiem''s operators take a verification away' USING ERRCODE = '42501';
  END IF;
  WITH gone AS (
    DELETE FROM tenant_verifications v USING agents a WHERE v.id = p_id AND v.tenant_id = p_tenant AND v.method = 'agent_visit' AND a.id = p_agent AND v.actor = 'agent:' || a.code
    RETURNING v.id, v.tenant_id, v.level, v.method, v.actor, v.detail, v.created_at)
  INSERT INTO tenant_verifications_removed (id, tenant_id, level, method, actor, detail, created_at, removed_by, reason)
    SELECT g.id, g.tenant_id, g.level, g.method, g.actor, g.detail, g.created_at, p_by, left(btrim(p_reason), 500) FROM gone g;
  IF NOT FOUND THEN
    RETURN NULL;
  END IF;
  SELECT EXISTS (SELECT 1 FROM tenant_verifications v WHERE v.tenant_id = p_tenant AND v.level IN ('business', 'agent_onboarded')) INTO v_left;
  RETURN v_left;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_unverify_visit(uuid,uuid,uuid,text,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_unverify_visit(uuid,uuid,uuid,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_unverify_visit(uuid,uuid,uuid,text,text) TO taskiem_app;

-- Whether staff blocked a domain, or one it is under: the caller names each.
-- +goose StatementBegin
CREATE FUNCTION taskiem_signup_domain_blocked(p_domains text[]) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  RETURN EXISTS (SELECT 1 FROM signup_blocks b WHERE b.domain = ANY (p_domains));
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_signup_domain_blocked(text[]) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_signup_domain_blocked(text[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_signup_domain_blocked(text[]) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_signup_paused(p_way text) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  RETURN EXISTS (SELECT 1 FROM signup_pauses p WHERE p.way = p_way);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_signup_paused(text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_signup_paused(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_signup_paused(text) TO taskiem_app;

-- What staff blocked and paused.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signup_stops() RETURNS TABLE (what text, name text, reason text, by text, at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT 'way'::text, p.way, p.reason, p.by, p.at FROM signup_pauses p UNION ALL SELECT 'domain', b.domain, b.reason, b.by, b.at FROM signup_blocks b ORDER BY 1 DESC, 5 DESC;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_signup_stops() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_signup_stops() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_signup_stops() TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signup_stop(p_what text, p_name text, p_reason text, p_by text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_what = 'way' THEN
    INSERT INTO signup_pauses (way, reason, by) VALUES (p_name, left(btrim(p_reason), 500), p_by) ON CONFLICT DO NOTHING;
  ELSE
    INSERT INTO signup_blocks (domain, reason, by) VALUES (p_name, left(btrim(p_reason), 500), p_by) ON CONFLICT DO NOTHING;
  END IF;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_signup_stop(text,text,text,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_signup_stop(text,text,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_signup_stop(text,text,text,text) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_signup_allow(p_what text, p_name text) RETURNS boolean
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  IF p_what = 'way' THEN
    DELETE FROM signup_pauses WHERE way = p_name;
  ELSE
    DELETE FROM signup_blocks WHERE domain = p_name;
  END IF;
  RETURN FOUND;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_signup_allow(text,text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_signup_allow(text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_signup_allow(text,text) TO taskiem_app;


-- +goose Down
DROP FUNCTION taskiem_ops_signup_allow(text,text);
DROP FUNCTION taskiem_ops_signup_stop(text,text,text,text);
DROP FUNCTION taskiem_ops_signup_stops();
DROP FUNCTION taskiem_signup_paused(text);
DROP FUNCTION taskiem_signup_domain_blocked(text[]);
DROP FUNCTION taskiem_ops_unverify_visit(uuid,uuid,uuid,text,text);
DROP FUNCTION taskiem_ops_agent_visits(uuid);
DROP FUNCTION taskiem_ops_key_revoke(uuid);
DROP FUNCTION taskiem_ops_keys(uuid,bytea,text);
DROP FUNCTION taskiem_links_unwanted(uuid);
DROP FUNCTION taskiem_ops_links(uuid);
DROP FUNCTION taskiem_ops_stops(uuid);
DROP FUNCTION taskiem_ops_unstop(uuid,text,text);
DROP FUNCTION taskiem_ops_stop(uuid,text,text,text);
DROP FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer);
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_customer_reports(p_status text, p_who text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, reporter_id uuid, detached boolean, tenant_id uuid, business text, reason text, note text, messages integer, status text, created_at timestamp with time zone, reviewed_by text, reviewed_at timestamp with time zone, taken_by text, taken_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_moderator_check();
  RETURN QUERY
  SELECT r.id, r.person_id, r.detached_at IS NOT NULL, r.tenant_id, t.name, r.reason, r.note, COALESCE(r.message_count, jsonb_array_length(r.messages)),
         r.status, r.created_at, r.reviewed_by, r.reviewed_at, w.taken_by, w.taken_at
    FROM customer_reports r JOIN tenants t ON t.id = r.tenant_id
    LEFT JOIN review_work w ON w.kind = 'customer' AND w.item = r.id
   WHERE (r.status = p_status OR p_status = 'all') AND (p_id IS NULL OR r.id = p_id) AND (p_who IS NULL OR COALESCE(w.taken_by, '') = p_who)
   ORDER BY CASE WHEN p_status = 'open' THEN r.created_at END, r.created_at DESC, r.id LIMIT p_limit OFFSET p_offset;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_customer_reports(text,text,uuid,integer,integer) TO taskiem_app;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_request(p_target uuid, p_code text, p_phone text, p_slug text, p_role text, p_actor_type text, p_actor_id text)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  v_target uuid := p_target;
  v_how text := 'search';
  v_link business_links%ROWTYPE;
  v_id uuid;
BEGIN
  IF p_role NOT IN ('supplier', 'customer', 'both') THEN
    RAISE EXCEPTION 'a link''s role is supplier, customer or both' USING ERRCODE = '22023';
  END IF;
  IF p_code IS NOT NULL THEN
    v_how := 'code';
    SELECT ls.tenant_id INTO v_target FROM link_settings ls JOIN tenants t ON t.id = ls.tenant_id AND t.status = 'active' AND t.kind = 'business'
     WHERE ls.code = lower(p_code);
    IF v_target IS NULL OR v_target = v_me THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF p_target IS NULL THEN
    v_how := 'blind';
    IF p_phone IS NOT NULL THEN
      v_target := taskiem_link_phone_business(p_phone);
    ELSIF p_slug IS NOT NULL THEN
      SELECT s.tenant_id INTO v_target FROM storefronts s JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active' AND t.kind = 'business'
       WHERE s.published_slug = lower(p_slug) AND s.status = 'published';
    END IF;
    IF v_target IS NULL OR v_target = v_me THEN
      RETURN NULL;
    END IF;
  ELSIF v_target = v_me OR NOT (taskiem_link_findable(v_target)
        -- One that ordered from us, or we from it, without being connected.
        OR EXISTS (SELECT 1 FROM business_links b WHERE b.a_tenant = LEAST(v_me, v_target) AND b.b_tenant = GREATEST(v_me, v_target) AND NOT b.connected AND b.begun_at IS NOT NULL)) THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  -- The quota, for requests by search and code: a blind one is counted on
  -- the requester's own side, before this function is called.
  IF v_how <> 'blind' AND (SELECT count(*) FROM business_links WHERE requested_by = v_me AND how <> 'blind' AND requested_at > now() - interval '1 day' AND how <> 'order')
       + (SELECT count(*) FROM business_links WHERE connect_by = v_me AND connect_at > now() - interval '1 day') >= 20 THEN
    RAISE EXCEPTION 'too many link requests today' USING ERRCODE = '53400';
  END IF;

  -- One at a time for the two of them (taskiem_link_shop).
  PERFORM pg_advisory_xact_lock(hashtextextended('link-pair:' || LEAST(v_me, v_target)::text || ':' || GREATEST(v_me, v_target)::text, 0));
  SELECT * INTO v_link FROM business_links WHERE a_tenant = LEAST(v_me, v_target) AND b_tenant = GREATEST(v_me, v_target) FOR UPDATE;
  IF FOUND AND v_how = 'blind' AND taskiem_link_view(v_link, v_me) IS NOT NULL THEN
    -- A business the caller already sees: the row is left as it is, so
    -- nothing about it says whether the number or address was its.
    RETURN NULL;
  END IF;
  IF FOUND AND NOT v_link.connected AND v_link.status = 'blocked' THEN
    IF taskiem_link_blocked_by(v_link, v_target) THEN
      -- Blocked by the business asked: taken and dropped, and read by the
      -- one that asked as an ask not answered yet.
      UPDATE business_links SET connect_by = v_me, connect_actor = p_actor_type || ':' || p_actor_id, connect_role = p_role,
             connect_at = now(), connect_until = now() + interval '30 days', connect_declined = true, connect_hidden = v_how = 'blind',
             blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
       WHERE id = v_link.id AND (connect_by IS DISTINCT FROM v_me OR connect_until <= now() OR connect_hidden);
      RETURN NULL;
    END IF;
    -- By us alone: asking lifts it, and they may trade again.
    UPDATE business_links SET status = 'active', blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL, closing = false WHERE id = v_link.id;
    SELECT * INTO v_link FROM business_links WHERE id = v_link.id;
  END IF;
  IF FOUND AND NOT v_link.connected AND v_link.status = 'active' THEN
    -- They trade already, without being connected (01890): the ask is kept
    -- beside it, and everything between them carries on.
    IF v_link.connect_by = v_target AND NOT v_link.connect_declined AND v_link.connect_until > now() THEN
      RETURN NULL;
    END IF;
    IF v_link.connect_by = v_me AND v_link.connect_until > now() THEN
      UPDATE business_links SET connect_hidden = connect_hidden AND v_how = 'blind', connect_role = CASE WHEN connect_hidden AND v_how <> 'blind' THEN p_role ELSE connect_role END
       WHERE id = v_link.id;
      RETURN NULL;
    END IF;
    UPDATE business_links SET connect_by = v_me, connect_actor = p_actor_type || ':' || p_actor_id, connect_role = p_role,
           connect_at = now(), connect_until = now() + interval '30 days', connect_declined = false, connect_hidden = v_how = 'blind'
     WHERE id = v_link.id;
    PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    PERFORM taskiem_link_audit_other(v_me, v_target, v_link.id, p_actor_type, p_actor_id, 'link.requested', jsonb_build_object('how', v_how));
    RETURN v_target;
  END IF;
  IF FOUND AND v_link.status IN ('requested', 'declined') AND v_link.expires_at > now() AND v_link.requested_by = v_me THEN
    -- Ours, still within its 30 days (declined or not, as far as we know):
    -- shown again if we had cancelled it, and the other side not told
    -- twice. Asked by search or code where a blind one stood, it is that
    -- request now, with its own clock.
    IF v_link.how = 'blind' AND v_how <> 'blind' THEN
      UPDATE business_links SET how = v_how, role = p_role, requester_actor = p_actor_type || ':' || p_actor_id,
             requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false
       WHERE id = v_link.id;
      PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    ELSE
      UPDATE business_links SET requester_hidden = false WHERE id = v_link.id;
    END IF;
    RETURN NULL;
  END IF;
  IF FOUND AND (v_link.status = 'active'
      OR (v_link.status = 'requested' AND v_link.expires_at > now() AND v_link.requested_by = v_target)) THEN
    -- Linked, or a request already waiting either way: nothing new.
    RETURN NULL;
  END IF;
  IF FOUND AND v_link.status = 'blocked' AND taskiem_link_blocked_by(v_link, v_target) THEN
    -- Blocked by the business asked: taken and dropped, and read by the
    -- requester exactly as a declined one is. Within our 30 days the clock
    -- stands (a blind one asked by search or code becomes that request, as
    -- above); after them it starts again. Our own block, if we had one
    -- too, is lifted by asking.
    IF v_link.requested_by = v_me AND v_link.expires_at > now() AND v_link.ended_by IS NULL THEN
      IF v_link.how = 'blind' AND v_how <> 'blind' THEN
        UPDATE business_links SET how = v_how, role = p_role, requester_actor = p_actor_type || ':' || p_actor_id,
               requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false,
               blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
         WHERE id = v_link.id;
        PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
      ELSE
        UPDATE business_links SET requester_hidden = false,
               blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
         WHERE id = v_link.id;
      END IF;
      RETURN NULL;
    END IF;
    UPDATE business_links SET requested_by = v_me, requester_actor = p_actor_type || ':' || p_actor_id, how = v_how, role = p_role,
           requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false, ended_by = NULL, ended_at = NULL,
           blocked_by = v_target, a_blocked = (a_tenant = v_target), b_blocked = (b_tenant = v_target)
     WHERE id = v_link.id;
    PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_link.id::text, jsonb_build_object('how', v_how, 'role', p_role));
    RETURN NULL;
  END IF;
  -- Anything else (ended, cancelled, declined or expired, or blocked by
  -- us, which asking again lifts) becomes a new request.
  IF FOUND THEN
    v_id := v_link.id;
    UPDATE business_links SET status = 'requested', requested_by = v_me, requester_actor = p_actor_type || ':' || p_actor_id, how = v_how, role = p_role,
           requested_at = now(), expires_at = now() + interval '30 days', requester_hidden = false,
           answered_at = NULL, answered_actor = NULL, closing = false, begun_at = NULL, blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL
     WHERE id = v_id;
  ELSE
    v_id := gen_random_uuid();
    INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at)
    VALUES (v_id, LEAST(v_me, v_target), GREATEST(v_me, v_target), 'requested', v_me, p_actor_type || ':' || p_actor_id, v_how, p_role, now() + interval '30 days');
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.request', v_id::text, jsonb_build_object('how', v_how, 'role', p_role));
  PERFORM taskiem_link_audit_other(v_me, v_target, v_id, p_actor_type, p_actor_id, 'link.requested', jsonb_build_object('how', v_how));
  RETURN v_target;
END
$function$;
-- +goose StatementEnd
REVOKE SELECT ON tenant_verifications_removed FROM taskiem_dispatch;
DROP POLICY dispatch_read ON tenant_verifications_removed;
DROP INDEX tenant_verifications_removed_actor;
DROP INDEX tenant_verifications_actor;
DROP INDEX api_keys_prefix;
REVOKE SELECT (name, prefix, last_used_at) ON api_keys FROM taskiem_dispatch;
ALTER TABLE customer_reports DROP COLUMN from_tenant;
DROP TABLE signup_pauses;
DROP TABLE signup_blocks;
DROP TABLE business_stops;
