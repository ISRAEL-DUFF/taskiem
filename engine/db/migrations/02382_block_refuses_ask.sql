-- As 01890, but a block of a business that asked to connect since the two
-- began to trade counts as its refusal (taskiem_links_unwanted, 02230): the
-- ask was forgotten.
-- +goose Up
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
  v_kept boolean;
BEGIN
  SELECT * INTO l FROM business_links WHERE id = p_link AND v_me IN (a_tenant, b_tenant) FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such link' USING ERRCODE = 'P0002';
  END IF;
  v_other := CASE WHEN l.a_tenant = v_me THEN l.b_tenant ELSE l.a_tenant END;
  v_view := CASE WHEN l.status = 'active' THEN 'active' ELSE taskiem_link_view(l, v_me) END;
  v_ask := CASE WHEN l.status = 'active' OR (l.status = 'blocked' AND NOT taskiem_link_blocked_by(l, v_me) AND l.connect_by = v_me)
                THEN COALESCE(taskiem_link_connect(l, v_me), '') ELSE '' END;
  v_kept := COALESCE(l.connect_by = v_other AND l.connect_until > now(), false);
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
           -- An ask of theirs that stands is refused by it, and kept: read by
           -- the one that asked as not answered yet, like a decline.
           connect_by = CASE WHEN v_kept THEN connect_by END, connect_actor = CASE WHEN v_kept THEN connect_actor END, connect_role = CASE WHEN v_kept THEN connect_role END,
           connect_at = CASE WHEN v_kept THEN connect_at END, connect_until = CASE WHEN v_kept THEN connect_until END, connect_declined = v_kept, connect_hidden = v_kept AND connect_hidden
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

-- +goose Down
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
