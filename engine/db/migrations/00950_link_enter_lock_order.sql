-- Two linked businesses acting at once deadlocked (seen in CI: two
-- taskiem_link_enter calls, each holding its own business's audit chain
-- head and waiting for the other's): each call appends to its own chain
-- first, then the other's, so the two take the same two locks in opposite
-- orders. Both heads are now locked together first, in one order (by the
-- business's id), before either line is appended.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_enter(p_link uuid, p_actor_type text, p_actor_id text, p_action text, p_detail jsonb)
RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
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
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_link_enter(p_link uuid, p_actor_type text, p_actor_id text, p_action text, p_detail jsonb)
RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_me uuid := taskiem_link_self();
  v_other uuid;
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
  PERFORM taskiem_audit_append(v_me, p_actor_type, p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('business', v_other));
  PERFORM set_config('app.tenant_scope', '{' || v_other::text || '}', true);
  PERFORM taskiem_audit_append(v_other, p_actor_type, 'link:' || v_me::text || '/' || p_actor_id, p_action, p_link::text,
    COALESCE(p_detail, '{}') || jsonb_build_object('link', p_link, 'business', v_me));
  RETURN v_other;
END
$$;
-- +goose StatementEnd
