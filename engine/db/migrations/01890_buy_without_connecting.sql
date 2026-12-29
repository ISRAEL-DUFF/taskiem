-- Buying from a business without being connected to it (docs/spec/
-- business-links.md, §16.12, the fourth step).
--
-- A business buys at another's shop prices and pays once the order is
-- accepted, without asking to connect first. Two that do so have a link
-- like any other (status active: the conversation, the orders, the bills
-- and their mirrors are the same), marked connected = false until one asks
-- to connect and the other says yes. The ask is kept beside it
-- (connect_*), read as a request always was: one declined, blocked or
-- waiting looks the same to who asked.
--
-- opened_at is when the buyer last opened the shop (their copy of its
-- prices is kept fresh a while after), begun_at the first thing between
-- the two: before it the seller is shown nothing. closing says a link
-- blocked while it was active still finishes what was on its way.
--
-- +goose Up
ALTER TABLE business_links
  ADD COLUMN connected        boolean NOT NULL DEFAULT true,
  ADD COLUMN connect_by       uuid REFERENCES tenants(id),
  ADD COLUMN connect_actor    text,
  ADD COLUMN connect_role     text CHECK (connect_role IN ('supplier', 'customer', 'both')),
  ADD COLUMN connect_at       timestamptz,
  ADD COLUMN connect_until    timestamptz,
  ADD COLUMN connect_declined boolean NOT NULL DEFAULT false,
  ADD COLUMN connect_hidden   boolean NOT NULL DEFAULT false,
  ADD COLUMN opened_at        timestamptz,
  ADD COLUMN begun_at         timestamptz,
  ADD COLUMN closing          boolean NOT NULL DEFAULT false,
  ADD CONSTRAINT business_links_connect_side CHECK (connect_by IS NULL OR connect_by IN (a_tenant, b_tenant)),
  ADD CONSTRAINT business_links_connect_whole CHECK ((connect_by IS NULL) = (connect_until IS NULL) AND (connect_by IS NULL) = (connect_role IS NULL)),
  ADD CONSTRAINT business_links_connect_open CHECK (connect_by IS NULL OR NOT connected);
ALTER TABLE business_links DROP CONSTRAINT business_links_how_check;
ALTER TABLE business_links ADD CONSTRAINT business_links_how_check CHECK (how IN ('search', 'code', 'blind', 'order'));

ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund', 'accept', 'switch', 'blocked'));

-- +goose StatementBegin
CREATE FUNCTION taskiem_link_connect(l business_links, p_me uuid)
 RETURNS text
 LANGUAGE sql
 STABLE
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT CASE
    WHEN l.connect_by IS NULL OR l.connect_until <= now() THEN NULL
    -- We asked: a decline is never told.
    WHEN l.connect_by = p_me THEN CASE WHEN l.connect_hidden THEN NULL ELSE 'requested' END
    WHEN l.connect_declined THEN NULL
    ELSE 'asked_us' END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_connect(business_links, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_connect(business_links, uuid) FROM PUBLIC;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_view(l business_links, p_me uuid)
 RETURNS text
 LANGUAGE sql
 STABLE
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT CASE
    -- Buying without being connected (01890): what a card shows is how the
    -- connection stands, never a yes, a no or that the two trade.
    WHEN l.status = 'active' AND NOT l.connected THEN taskiem_link_connect(l, p_me)
    WHEN l.status = 'active' THEN 'active'
    WHEN l.status = 'ended' THEN 'ended'
    WHEN l.status = 'cancelled' THEN NULL
    WHEN l.status = 'blocked' AND taskiem_link_blocked_by(l, p_me) THEN 'blocked'
    -- A link that was made and then blocked reads as ended.
    -- (To one that asked to connect since, still asked: as if declined.)
    WHEN l.status = 'blocked' AND l.ended_by IS NOT NULL THEN COALESCE(CASE WHEN l.connect_by = p_me THEN taskiem_link_connect(l, p_me) END, 'ended')
    WHEN l.requested_by = p_me THEN CASE
      WHEN l.requester_hidden OR l.how = 'blind' THEN NULL
      WHEN l.expires_at > now() THEN 'requested'
      ELSE 'not_accepted' END
    WHEN l.status = 'requested' AND l.expires_at > now() THEN 'asked_us'
    ELSE NULL END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_answer(p_link uuid, p_answer text, p_actor_type text, p_actor_id text)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  l business_links%ROWTYPE;
  v_other uuid;
  v_view text;
  v_both boolean := true;
  -- How an ask to connect stands between two that trade without it.
  v_ask text;
BEGIN
  SELECT * INTO l FROM business_links WHERE id = p_link AND v_me IN (a_tenant, b_tenant) FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such link' USING ERRCODE = 'P0002';
  END IF;
  v_other := CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END;
  v_view := CASE WHEN l.status = 'active' THEN 'active' ELSE taskiem_link_view(l, v_me) END;
  v_ask := CASE WHEN l.status = 'active' OR (l.status = 'blocked' AND NOT taskiem_link_blocked_by(l, v_me) AND l.connect_by = v_me)
                THEN COALESCE(taskiem_link_connect(l, v_me), '') ELSE '' END;
  IF p_answer = 'accept' AND v_ask = 'asked_us' THEN
    -- Connected from here on; both directions when that is what was asked.
    UPDATE business_links SET connected = true, answered_at = now(), answered_actor = p_actor_type || ':' || p_actor_id,
           role = CASE WHEN l.connect_role IS DISTINCT FROM taskiem_link_role(l, l.connect_by) THEN 'both' ELSE role END,
           connect_by = NULL, connect_actor = NULL, connect_role = NULL, connect_at = NULL, connect_until = NULL, connect_declined = false, connect_hidden = false
     WHERE id = p_link;
  ELSIF p_answer = 'decline' AND v_ask = 'asked_us' THEN
    UPDATE business_links SET connect_declined = true WHERE id = p_link;
    v_both := false;
  ELSIF p_answer = 'cancel' AND v_ask = 'requested' THEN
    IF l.connect_declined THEN
      UPDATE business_links SET connect_hidden = true WHERE id = p_link;
    ELSE
      UPDATE business_links SET connect_by = NULL, connect_actor = NULL, connect_role = NULL, connect_at = NULL, connect_until = NULL, connect_hidden = false WHERE id = p_link;
    END IF;
    v_both := NOT l.connect_declined;
  ELSIF p_answer IN ('accept', 'decline') AND v_view = 'asked_us' THEN
    UPDATE business_links SET status = CASE p_answer WHEN 'accept' THEN 'active' ELSE 'declined' END,
           answered_at = now(), answered_actor = p_actor_type || ':' || p_actor_id WHERE id = p_link;
    v_both := p_answer = 'accept';
  ELSIF p_answer = 'block' AND v_view IN ('asked_us', 'active', 'ended') THEN
    -- Our side's block. The other side's, if it blocked first, stands
    -- untouched, and blocked_by stays its.
    UPDATE business_links SET status = 'blocked', blocked_by = COALESCE(blocked_by, v_me),
           a_blocked = a_blocked OR a_tenant = v_me, b_blocked = b_blocked OR b_tenant = v_me,
           answered_at = COALESCE(answered_at, now()),
           ended_by = CASE WHEN l.status = 'active' THEN v_me ELSE ended_by END,
           ended_at = CASE WHEN l.status = 'active' THEN now() ELSE ended_at END,
           -- What is on its way between them is finished all the same.
           closing = closing OR l.status = 'active',
           connect_by = NULL, connect_actor = NULL, connect_role = NULL, connect_at = NULL, connect_until = NULL, connect_declined = false, connect_hidden = false
     WHERE id = p_link;
    -- Ending an active link is told; a block is not, and one between two
    -- that were not connected ends nothing they were told of.
    v_both := l.status = 'active' AND l.connected;
    IF l.status = 'active' THEN
      -- Their orders are settled by the worker, if not at once
      -- (links.BlockedTx).
      INSERT INTO link_orders_due (tenant_id, kind, object_id) VALUES (v_me, 'blocked', p_link)
      ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = now(), tries = 0;
    END IF;
  ELSIF p_answer = 'unblock' AND v_view = 'blocked' THEN
    -- Our own block lifted. While the other side's stands, the link stays
    -- blocked by it. Otherwise a link that was made goes back to ended,
    -- and a request blocked becomes declined: to its requester it still
    -- waits out its 30 days, as it did while blocked, so the unblock is
    -- not told either.
    IF taskiem_link_blocked_by(l, v_other) THEN
      UPDATE business_links SET blocked_by = v_other, a_blocked = a_tenant = v_other, b_blocked = b_tenant = v_other WHERE id = p_link;
    ELSIF NOT l.connected THEN
      -- Two that traded without connecting may again.
      UPDATE business_links SET status = 'active', blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL, closing = false WHERE id = p_link;
    ELSE
      UPDATE business_links SET status = CASE WHEN ended_by IS NOT NULL THEN 'ended' ELSE 'declined' END,
             blocked_by = NULL, a_blocked = false, b_blocked = false WHERE id = p_link;
    END IF;
    v_both := false;
  ELSIF p_answer = 'cancel' AND v_view IN ('requested', 'not_accepted') THEN
    IF l.status = 'requested' THEN
      UPDATE business_links SET status = 'cancelled' WHERE id = p_link;
      v_both := l.expires_at > now();
    ELSE
      UPDATE business_links SET requester_hidden = true WHERE id = p_link;
      v_both := false;
    END IF;
  ELSIF p_answer = 'end' AND v_view = 'active' AND l.connected THEN
    UPDATE business_links SET status = 'ended', ended_by = v_me, ended_at = now() WHERE id = p_link;
  ELSE
    RAISE EXCEPTION 'the link cannot be answered that way now' USING ERRCODE = '55000';
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.' || p_answer, p_link::text, jsonb_build_object('business', v_other));
  IF v_both THEN
    PERFORM taskiem_link_audit_other(v_me, v_other, p_link, p_actor_type, p_actor_id, 'link.' || p_answer, '{}');
  END IF;
  RETURN v_other;
END
$function$;
-- +goose StatementEnd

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

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_enter(p_link uuid, p_actor_type text, p_actor_id text, p_action text, p_detail jsonb)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  v_other uuid;
  v_scope text;
  v_new boolean;
BEGIN
  SELECT CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END, NOT l.connected AND l.begun_at IS NULL INTO v_other, v_new
    FROM business_links l JOIN tenants o ON o.id = CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END AND o.status = 'active'
   WHERE l.id = p_link AND v_me IN (l.a_tenant, l.b_tenant)
     -- Blocked with orders between them: those are finished, or called off
     -- and given back, and nothing new is said (links.closingAction).
     AND (l.status = 'active' OR (l.closing AND l.status IN ('blocked', 'ended')
           AND p_action IN ('link.order.mirror', 'link.order.cancelled', 'link.order.unpaid', 'link.order.received', 'link.order.short', 'link.order.cancel_asked', 'link.bill', 'link.bill.transfer_closed')));
  IF v_other IS NULL THEN
    RAISE EXCEPTION 'no such active link' USING ERRCODE = 'P0002';
  END IF;
  IF p_action !~ '^link\.[a-z_.]+$' THEN
    RAISE EXCEPTION 'a link action is named link.*' USING ERRCODE = '22023';
  END IF;
  -- Both chains' heads, in one order whoever acts (both in scope for the
  -- lock only; each line is then appended as before).
  v_scope := current_setting('app.tenant_scope', true);
  PERFORM set_config('app.tenant_scope', '{' || v_me::text || ',' || v_other::text || '}', true);
  PERFORM 1 FROM audit_chain_heads WHERE tenant_id IN (v_me, v_other) ORDER BY tenant_id FOR UPDATE;
  PERFORM set_config('app.tenant_scope', COALESCE(v_scope, ''), true);
  -- The first thing between two not connected (their first order): from now
  -- on each has the other in its chats. A price looked at is nothing said.
  IF v_new AND p_action <> 'link.prices' THEN
    UPDATE business_links SET begun_at = now() WHERE id = p_link AND begun_at IS NULL;
  END IF;
  IF p_action = 'link.order.sent' THEN
    -- One we sold to, buying from us too.
    UPDATE business_links l SET role = 'both' WHERE l.id = p_link AND NOT l.connected AND taskiem_link_role(l, v_me) = 'customer';
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('business', v_other));
  PERFORM set_config('app.tenant_scope', '{' || v_other::text || '}', true);
  PERFORM taskiem_audit_append(v_other, p_actor_type, 'link:' || v_me::text || '/' || p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('link', p_link, 'business', v_me));
  RETURN v_other;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_explore_links(p_business uuid)
 RETURNS integer
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT count(*)::int FROM business_links l
   WHERE l.status = 'active' AND l.connected AND (l.a_tenant = p_business OR l.b_tenant = p_business)
     AND COALESCE(l.answered_at, l.requested_at) > now() - interval '90 days'
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_phone_linked(p_phone text)
 RETURNS uuid
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT l.id FROM business_links l, (SELECT taskiem_link_self() AS me, taskiem_link_phone_business(p_phone) AS them) x
   WHERE l.status = 'active' AND l.connected AND x.them IS NOT NULL AND x.them <> x.me
     AND l.a_tenant = LEAST(x.me, x.them) AND l.b_tenant = GREATEST(x.me, x.them)
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_explore_open(p_me uuid, p_business uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p_business <> p_me AND taskiem_link_findable(p_business)
     AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = p_business AND s.status = 'suspended')
     -- Reported and not yet looked at: out until an operator has (§2.2).
     AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = p_business AND pr.status = 'open' AND pr.kind <> 'discover')
     AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active' AND l.connected
                      AND l.a_tenant = LEAST(p_me, p_business) AND l.b_tenant = GREATEST(p_me, p_business))
$function$;
-- +goose StatementEnd

DROP FUNCTION taskiem_links_of();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_links_of()
 RETURNS TABLE(id uuid, business uuid, name text, slug text, state text, role text, asked_by_us boolean, requested_at timestamp with time zone, expires_at timestamp with time zone, answered_at timestamp with time zone, connected boolean, connect text, begun boolean, closing boolean, opened_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  WITH me AS (SELECT taskiem_link_self() AS id)
  SELECT l.id, o.id, o.name, (SELECT s.published_slug FROM storefronts s WHERE s.tenant_id = o.id AND s.status = 'published'),
         CASE WHEN l.status = 'active' THEN 'active' WHEN l.status = 'blocked' AND l.ended_by IS NOT NULL AND NOT taskiem_link_blocked_by(l, me.id) THEN 'ended'
              ELSE taskiem_link_view(l, me.id) END, taskiem_link_role(l, me.id), l.requested_by = me.id,
         COALESCE(CASE WHEN l.status = 'active' THEN l.connect_at END, l.requested_at), COALESCE(CASE WHEN l.status = 'active' THEN l.connect_until END, l.expires_at), CASE WHEN l.status = 'active' OR l.status = 'ended' THEN l.answered_at END,
         l.connected, CASE WHEN l.status = 'active' OR (l.status = 'blocked' AND NOT taskiem_link_blocked_by(l, me.id) AND l.connect_by = me.id)
                          THEN COALESCE(taskiem_link_connect(l, me.id), '') ELSE '' END, l.connected OR l.begun_at IS NOT NULL, l.closing, l.opened_at
    FROM me, business_links l
    JOIN tenants o ON o.id = CASE WHEN l.a_tenant = (SELECT id FROM me) THEN l.b_tenant ELSE l.a_tenant END
   WHERE (l.a_tenant = me.id OR l.b_tenant = me.id) AND (l.status = 'active' OR taskiem_link_view(l, me.id) IS NOT NULL)
   ORDER BY COALESCE(taskiem_link_view(l, me.id), '') = 'asked_us' DESC, l.requested_at DESC
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_links_of() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_links_of() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_links_of() TO taskiem_app;

-- Which of a seller's tables its shop is read from (below); as storefronts
-- and storefront_catalogue are read.
CREATE POLICY dispatch ON data_tables FOR SELECT TO taskiem_dispatch USING (true);
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_takes_orders(p_business uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT CASE
    WHEN p_business = taskiem_link_self() THEN false
    WHEN l.status = 'blocked' AND taskiem_link_blocked_by(l, p_business) THEN false
    WHEN l.status = 'active' AND l.connected THEN true
    ELSE EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_business AND t.status = 'active' AND t.kind = 'business')
     AND EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = p_business AND s.status = 'published' AND s.orders_paused IS NULL
           -- With something a business can order (links.storefrontItemsTx).
           AND EXISTS (SELECT 1 FROM storefront_catalogue c WHERE c.storefront_id = s.id
                          AND c.table_name = COALESCE((SELECT d.name FROM data_tables d WHERE d.id = s.catalogue_table), '')
                          AND (c.item->>'available')::boolean AND (c.item->>'price_kobo')::bigint > 0
                          AND COALESCE((c.item->>'duration_minutes')::int, 0) = 0 AND COALESCE(c.item->>'variant_of', '') = ''
                          AND COALESCE(NULLIF(c.item->'options', 'null'::jsonb), '[]'::jsonb) = '[]'::jsonb AND COALESCE(c.item->'starts', 'null'::jsonb) = 'null'::jsonb))
     AND NOT EXISTS (SELECT 1 FROM business_areas b WHERE b.tenant_id = p_business AND b.area IN ('links', 'orders', 'storefront') AND NOT b.enabled)
    END
    FROM (SELECT 1) one
    LEFT JOIN business_links l ON l.a_tenant = LEAST(taskiem_link_self(), p_business) AND l.b_tenant = GREATEST(taskiem_link_self(), p_business)
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_takes_orders(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_takes_orders(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_takes_orders(uuid) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_link_shop(p_business uuid, p_actor_type text, p_actor_id text)
 RETURNS TABLE(link uuid, connected boolean)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  l business_links%ROWTYPE;
  v_id uuid;
BEGIN
  -- One at a time for the two of them: the first to meet makes their row,
  -- and one a moment later finds it.
  PERFORM pg_advisory_xact_lock(hashtextextended('link-pair:' || LEAST(v_me, p_business)::text || ':' || GREATEST(v_me, p_business)::text, 0));
  SELECT * INTO l FROM business_links b WHERE b.a_tenant = LEAST(v_me, p_business) AND b.b_tenant = GREATEST(v_me, p_business) FOR UPDATE;
  v_id := l.id;
  IF v_id IS NOT NULL AND l.status = 'active' AND l.connected THEN
    RETURN QUERY SELECT v_id, true;
    RETURN;
  END IF;
  -- Not to be found, and nothing between them: as any unknown business.
  IF p_business = v_me OR (NOT taskiem_link_findable(p_business) AND (v_id IS NULL OR l.begun_at IS NULL)) THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  -- Closed, paused or blocked: the same answer, so a block is never told.
  IF NOT taskiem_link_takes_orders(p_business) THEN
    RAISE EXCEPTION 'they are not taking orders right now' USING ERRCODE = '55000';
  END IF;
  IF v_id IS NOT NULL AND l.status = 'active' THEN
    UPDATE business_links SET opened_at = now() WHERE id = v_id;
    RETURN QUERY SELECT v_id, false;
    RETURN;
  END IF;
  IF (SELECT count(*) FROM business_links b WHERE b.requested_by = v_me AND b.how = 'order' AND b.requested_at > now() - interval '1 day') >= 100 THEN
    RAISE EXCEPTION 'too many shops opened today' USING ERRCODE = '53400';
  END IF;
  IF v_id IS NULL THEN
    v_id := gen_random_uuid();
    INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at, connected, opened_at, answered_at)
    VALUES (v_id, LEAST(v_me, p_business), GREATEST(v_me, p_business), 'active', v_me, p_actor_type || ':' || p_actor_id, 'order', 'supplier',
            now() + interval '30 days', false, now(), now());
  ELSE
    -- One asked, declined, ended, taken back or blocked by us alone
    -- (which buying lifts, as asking does). An ask still within its 30
    -- days goes on beside it, as each side knew it; one between two that
    -- had traded (ended) keeps their conversation.
    UPDATE business_links b SET status = 'active', connected = false, opened_at = now(), closing = false,
           connect_by       = CASE WHEN k.keep THEN l.requested_by END,
           connect_actor    = CASE WHEN k.keep THEN l.requester_actor END,
           connect_role     = CASE WHEN k.keep THEN l.role END,
           connect_at       = CASE WHEN k.keep THEN l.requested_at END,
           connect_until    = CASE WHEN k.keep THEN l.expires_at END,
           connect_declined = k.keep AND l.status <> 'requested',
           connect_hidden   = k.keep AND (l.requester_hidden OR l.how = 'blind'),
           begun_at = CASE WHEN l.ended_by IS NOT NULL THEN COALESCE(l.begun_at, l.ended_at, now()) ELSE l.begun_at END,
           role = CASE WHEN l.ended_by IS NOT NULL THEN CASE WHEN taskiem_link_role(l, v_me) = 'customer' THEN 'both' ELSE taskiem_link_role(l, v_me) END ELSE 'supplier' END,
           requested_by = v_me, requester_actor = p_actor_type || ':' || p_actor_id, how = 'order', requested_at = now(), expires_at = now() + interval '30 days',
           requester_hidden = false, answered_at = now(), answered_actor = NULL,
           blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL
      FROM (SELECT l.ended_by IS NULL AND l.expires_at > now() AND l.status IN ('requested', 'declined', 'blocked') AS keep) k
     WHERE b.id = v_id;
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.shop', v_id::text, jsonb_build_object('business', p_business));
  RETURN QUERY SELECT v_id, false;
END
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_shop(uuid, text, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_shop(uuid, text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_shop(uuid, text, text) TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_link_about(p_link uuid)
 RETURNS TABLE(business uuid, name text, category text, area text, since timestamptz)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT o.id, COALESCE(NULLIF(bp.name, ''), o.name), bp.categories[1],
         COALESCE(NULLIF(bp.area, ''), (SELECT snap.model->'card'->>'area' FROM storefronts s
                                          JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
                                         WHERE s.tenant_id = o.id AND s.status = 'published')),
         o.created_at
    FROM business_links l
    JOIN tenants o ON o.id = CASE WHEN l.a_tenant = taskiem_link_self() THEN l.b_tenant ELSE l.a_tenant END
    LEFT JOIN business_profile bp ON bp.tenant_id = o.id
   WHERE l.id = p_link AND taskiem_link_self() IN (l.a_tenant, l.b_tenant) AND (l.status = 'active' OR taskiem_link_view(l, taskiem_link_self()) IS NOT NULL)
     -- One that only looked at our shop is no one's to read about.
     AND (l.connected OR l.begun_at IS NOT NULL OR l.requested_by = taskiem_link_self())
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_about(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_about(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_link_about(uuid) TO taskiem_app;

-- +goose Down
ALTER TABLE link_orders_due NO FORCE ROW LEVEL SECURITY;
DELETE FROM link_orders_due WHERE kind = 'blocked';
ALTER TABLE link_orders_due FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund', 'accept', 'switch'));
DROP FUNCTION taskiem_link_about(uuid);
DROP FUNCTION taskiem_link_shop(uuid, text, text);
DROP FUNCTION taskiem_link_takes_orders(uuid);
DROP FUNCTION taskiem_links_of();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_links_of()
 RETURNS TABLE(id uuid, business uuid, name text, slug text, state text, role text, asked_by_us boolean, requested_at timestamp with time zone, expires_at timestamp with time zone, answered_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  WITH me AS (SELECT taskiem_link_self() AS id)
  SELECT l.id, o.id, o.name, (SELECT s.published_slug FROM storefronts s WHERE s.tenant_id = o.id AND s.status = 'published'),
         taskiem_link_view(l, me.id), taskiem_link_role(l, me.id), l.requested_by = me.id,
         l.requested_at, l.expires_at, CASE WHEN l.status = 'active' OR l.status = 'ended' THEN l.answered_at END
    FROM me, business_links l
    JOIN tenants o ON o.id = CASE WHEN l.a_tenant = (SELECT id FROM me) THEN l.b_tenant ELSE l.a_tenant END
   WHERE (l.a_tenant = me.id OR l.b_tenant = me.id) AND taskiem_link_view(l, me.id) IS NOT NULL
   ORDER BY taskiem_link_view(l, me.id) = 'asked_us' DESC, l.requested_at DESC
$function$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_links_of() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_links_of() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_links_of() TO taskiem_app;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_view(l business_links, p_me uuid)
 RETURNS text
 LANGUAGE sql
 STABLE
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT CASE
    WHEN l.status = 'active' THEN 'active'
    WHEN l.status = 'ended' THEN 'ended'
    WHEN l.status = 'cancelled' THEN NULL
    WHEN l.status = 'blocked' AND taskiem_link_blocked_by(l, p_me) THEN 'blocked'
    -- A link that was made and then blocked reads as ended.
    WHEN l.status = 'blocked' AND l.ended_by IS NOT NULL THEN 'ended'
    WHEN l.requested_by = p_me THEN CASE
      WHEN l.requester_hidden OR l.how = 'blind' THEN NULL
      WHEN l.expires_at > now() THEN 'requested'
      ELSE 'not_accepted' END
    WHEN l.status = 'requested' AND l.expires_at > now() THEN 'asked_us'
    ELSE NULL END
$function$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_answer(p_link uuid, p_answer text, p_actor_type text, p_actor_id text)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  l business_links%ROWTYPE;
  v_other uuid;
  v_view text;
  v_both boolean := true;
BEGIN
  SELECT * INTO l FROM business_links WHERE id = p_link AND v_me IN (a_tenant, b_tenant) FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such link' USING ERRCODE = 'P0002';
  END IF;
  v_other := CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END;
  v_view := taskiem_link_view(l, v_me);
  IF p_answer IN ('accept', 'decline') AND v_view = 'asked_us' THEN
    UPDATE business_links SET status = CASE p_answer WHEN 'accept' THEN 'active' ELSE 'declined' END,
           answered_at = now(), answered_actor = p_actor_type || ':' || p_actor_id WHERE id = p_link;
    v_both := p_answer = 'accept';
  ELSIF p_answer = 'block' AND v_view IN ('asked_us', 'active', 'ended') THEN
    -- Our side's block. The other side's, if it blocked first, stands
    -- untouched, and blocked_by stays its.
    UPDATE business_links SET status = 'blocked', blocked_by = COALESCE(blocked_by, v_me),
           a_blocked = a_blocked OR a_tenant = v_me, b_blocked = b_blocked OR b_tenant = v_me,
           answered_at = COALESCE(answered_at, now()),
           ended_by = CASE WHEN l.status = 'active' THEN v_me ELSE ended_by END,
           ended_at = CASE WHEN l.status = 'active' THEN now() ELSE ended_at END WHERE id = p_link;
    -- Ending an active link is told; a block is not.
    v_both := l.status = 'active';
  ELSIF p_answer = 'unblock' AND v_view = 'blocked' THEN
    -- Our own block lifted. While the other side's stands, the link stays
    -- blocked by it. Otherwise a link that was made goes back to ended,
    -- and a request blocked becomes declined: to its requester it still
    -- waits out its 30 days, as it did while blocked, so the unblock is
    -- not told either.
    IF taskiem_link_blocked_by(l, v_other) THEN
      UPDATE business_links SET blocked_by = v_other, a_blocked = a_tenant = v_other, b_blocked = b_tenant = v_other WHERE id = p_link;
    ELSE
      UPDATE business_links SET status = CASE WHEN ended_by IS NOT NULL THEN 'ended' ELSE 'declined' END,
             blocked_by = NULL, a_blocked = false, b_blocked = false WHERE id = p_link;
    END IF;
    v_both := false;
  ELSIF p_answer = 'cancel' AND v_view IN ('requested', 'not_accepted') THEN
    IF l.status = 'requested' THEN
      UPDATE business_links SET status = 'cancelled' WHERE id = p_link;
      v_both := l.expires_at > now();
    ELSE
      UPDATE business_links SET requester_hidden = true WHERE id = p_link;
      v_both := false;
    END IF;
  ELSIF p_answer = 'end' AND v_view = 'active' THEN
    UPDATE business_links SET status = 'ended', ended_by = v_me, ended_at = now() WHERE id = p_link;
  ELSE
    RAISE EXCEPTION 'the link cannot be answered that way now' USING ERRCODE = '55000';
  END IF;
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, 'link.' || p_answer, p_link::text, jsonb_build_object('business', v_other));
  IF v_both THEN
    PERFORM taskiem_link_audit_other(v_me, v_other, p_link, p_actor_type, p_actor_id, 'link.' || p_answer, '{}');
  END IF;
  RETURN v_other;
END
$function$;
-- +goose StatementEnd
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
  ELSIF v_target = v_me OR NOT taskiem_link_findable(v_target) THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  -- The quota, for requests by search and code: a blind one is counted on
  -- the requester's own side, before this function is called.
  IF v_how <> 'blind' AND (SELECT count(*) FROM business_links WHERE requested_by = v_me AND how <> 'blind' AND requested_at > now() - interval '1 day') >= 20 THEN
    RAISE EXCEPTION 'too many link requests today' USING ERRCODE = '53400';
  END IF;

  SELECT * INTO v_link FROM business_links WHERE a_tenant = LEAST(v_me, v_target) AND b_tenant = GREATEST(v_me, v_target) FOR UPDATE;
  IF FOUND AND v_how = 'blind' AND taskiem_link_view(v_link, v_me) IS NOT NULL THEN
    -- A business the caller already sees: the row is left as it is, so
    -- nothing about it says whether the number or address was its.
    RETURN NULL;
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
           answered_at = NULL, answered_actor = NULL, blocked_by = NULL, a_blocked = false, b_blocked = false, ended_by = NULL, ended_at = NULL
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
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_enter(p_link uuid, p_actor_type text, p_actor_id text, p_action text, p_detail jsonb)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_me uuid := taskiem_link_self();
  v_other uuid;
  v_scope text;
BEGIN
  SELECT CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END INTO v_other
    FROM business_links l JOIN tenants o ON o.id = CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END AND o.status = 'active'
   WHERE l.id = p_link AND l.status = 'active' AND v_me IN (l.a_tenant, l.b_tenant);
  IF v_other IS NULL THEN
    RAISE EXCEPTION 'no such active link' USING ERRCODE = 'P0002';
  END IF;
  IF p_action !~ '^link\.[a-z_.]+$' THEN
    RAISE EXCEPTION 'a link action is named link.*' USING ERRCODE = '22023';
  END IF;
  -- Both chains' heads, in one order whoever acts (both in scope for the
  -- lock only; each line is then appended as before).
  v_scope := current_setting('app.tenant_scope', true);
  PERFORM set_config('app.tenant_scope', '{' || v_me::text || ',' || v_other::text || '}', true);
  PERFORM 1 FROM audit_chain_heads WHERE tenant_id IN (v_me, v_other) ORDER BY tenant_id FOR UPDATE;
  PERFORM set_config('app.tenant_scope', COALESCE(v_scope, ''), true);
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('business', v_other));
  PERFORM set_config('app.tenant_scope', '{' || v_other::text || '}', true);
  PERFORM taskiem_audit_append(v_other, p_actor_type, 'link:' || v_me::text || '/' || p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('link', p_link, 'business', v_me));
  RETURN v_other;
END
$function$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_explore_links(p_business uuid)
 RETURNS integer
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT count(*)::int FROM business_links l
   WHERE l.status = 'active' AND (l.a_tenant = p_business OR l.b_tenant = p_business)
     AND COALESCE(l.answered_at, l.requested_at) > now() - interval '90 days'
$function$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_phone_linked(p_phone text)
 RETURNS uuid
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT l.id FROM business_links l, (SELECT taskiem_link_self() AS me, taskiem_link_phone_business(p_phone) AS them) x
   WHERE l.status = 'active' AND x.them IS NOT NULL AND x.them <> x.me
     AND l.a_tenant = LEAST(x.me, x.them) AND l.b_tenant = GREATEST(x.me, x.them)
$function$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_explore_open(p_me uuid, p_business uuid)
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT p_business <> p_me AND taskiem_link_findable(p_business)
     AND NOT EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = p_business AND s.status = 'suspended')
     -- Reported and not yet looked at: out until an operator has (§2.2).
     AND NOT EXISTS (SELECT 1 FROM page_reports pr WHERE pr.tenant_id = p_business AND pr.status = 'open' AND pr.kind <> 'discover')
     AND NOT EXISTS (SELECT 1 FROM business_links l WHERE l.status = 'active'
                      AND l.a_tenant = LEAST(p_me, p_business) AND l.b_tenant = GREATEST(p_me, p_business))
$function$;
-- +goose StatementEnd
DROP POLICY dispatch ON data_tables;
DROP FUNCTION taskiem_link_connect(business_links, uuid);
-- Two not connected were never linked, to what stood before: ended.
ALTER TABLE business_links NO FORCE ROW LEVEL SECURITY;
UPDATE business_links SET status = 'ended', ended_by = requested_by, ended_at = now() WHERE status = 'active' AND NOT connected;
UPDATE business_links SET how = 'search' WHERE how = 'order';
ALTER TABLE business_links FORCE ROW LEVEL SECURITY;
ALTER TABLE business_links DROP CONSTRAINT business_links_how_check;
ALTER TABLE business_links ADD CONSTRAINT business_links_how_check CHECK (how IN ('search', 'code', 'blind'));
ALTER TABLE business_links DROP COLUMN closing, DROP COLUMN begun_at, DROP COLUMN opened_at, DROP COLUMN connect_hidden, DROP COLUMN connect_declined,
  DROP COLUMN connect_until, DROP COLUMN connect_at, DROP COLUMN connect_role, DROP COLUMN connect_actor, DROP COLUMN connect_by, DROP COLUMN connected;
