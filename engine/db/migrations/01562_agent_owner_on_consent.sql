-- +goose Up
-- A field agent signs a business up for an owner who is there with them.
-- When the owner's number already belongs to a Taskiem person, the
-- business was made theirs at once, before they agreed: a business they
-- never asked for sat in their account (security audit BIZ-8). It now has
-- no owner until the owner sends the consent code from their number; the
-- consent makes them its owner.
CREATE POLICY dispatch_owner_on_consent ON memberships FOR INSERT TO taskiem_dispatch
  WITH CHECK (role = 'owner' AND EXISTS (SELECT 1 FROM agent_sessions x
    WHERE x.tenant_id = memberships.tenant_id AND x.owner_user = memberships.user_id AND x.kind = 'onboarding' AND x.consent_at IS NOT NULL));
GRANT INSERT (tenant_id, user_id, role) ON memberships TO taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_agent_session_consent(p_number text, p_code text, p_telegram_id bigint)
RETURNS TABLE (outcome text, session_id uuid, tenant_id uuid, tenant_name text, agent_name text, agent_code text, owner_user uuid, expires_at timestamptz)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  s agent_sessions;
  h bytea := sha256(convert_to(p_number || ':' || p_code, 'UTF8'));
  e timestamptz := now() + interval '24 hours';
  a agents;
  tname text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM agent_sessions x WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now()) THEN
    RETURN QUERY SELECT 'none'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  SELECT * INTO s FROM agent_sessions x
   WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now() AND x.consent_failures < 5 AND x.consent_hash = h
   FOR UPDATE;
  IF NOT FOUND THEN
    UPDATE agent_sessions x SET consent_failures = x.consent_failures + 1
     WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now();
    IF EXISTS (SELECT 1 FROM agent_sessions x WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now() AND x.consent_failures < 5) THEN
      RETURN QUERY SELECT 'wrong'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
    END IF;
    RETURN QUERY SELECT 'locked'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  IF (p_telegram_id IS NULL AND EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.number = p_number AND b.user_id <> s.owner_user))
     OR (p_telegram_id IS NOT NULL AND EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.telegram_id = p_telegram_id AND b.user_id <> s.owner_user)) THEN
    RETURN QUERY SELECT 'number_taken'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  UPDATE agent_sessions x SET status = 'active', consent_at = now(), expires_at = e, consent_hash = NULL WHERE x.id = s.id;
  UPDATE tenants t SET agent_id = s.agent_id WHERE t.id = s.tenant_id AND t.agent_id IS NULL;
  -- The owner agreed: the business is theirs from here. Until now it had
  -- no owner, so nothing showed in the account of a person who never asked
  -- for it (agents.go).
  INSERT INTO memberships (tenant_id, user_id, role) VALUES (s.tenant_id, s.owner_user, 'owner') ON CONFLICT DO NOTHING;
  IF p_telegram_id IS NULL AND NOT EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.user_id = s.owner_user) THEN
    INSERT INTO whatsapp_bindings (user_id, number) VALUES (s.owner_user, p_number);
  ELSIF p_telegram_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.user_id = s.owner_user) THEN
    INSERT INTO telegram_bindings (user_id, telegram_id) VALUES (s.owner_user, p_telegram_id);
  END IF;
  SELECT * INTO a FROM agents x WHERE x.id = s.agent_id;
  SELECT t.name INTO tname FROM tenants t WHERE t.id = s.tenant_id;
  RETURN QUERY SELECT 'ok'::text, s.id, s.tenant_id, tname, a.name, a.code, s.owner_user, e;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_agent_session_consent(p_number text, p_code text, p_telegram_id bigint)
RETURNS TABLE (outcome text, session_id uuid, tenant_id uuid, tenant_name text, agent_name text, agent_code text, owner_user uuid, expires_at timestamptz)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  s agent_sessions;
  h bytea := sha256(convert_to(p_number || ':' || p_code, 'UTF8'));
  e timestamptz := now() + interval '24 hours';
  a agents;
  tname text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM agent_sessions x WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now()) THEN
    RETURN QUERY SELECT 'none'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  SELECT * INTO s FROM agent_sessions x
   WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now() AND x.consent_failures < 5 AND x.consent_hash = h
   FOR UPDATE;
  IF NOT FOUND THEN
    UPDATE agent_sessions x SET consent_failures = x.consent_failures + 1
     WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now();
    IF EXISTS (SELECT 1 FROM agent_sessions x WHERE x.owner_number = p_number AND x.status = 'pending' AND x.expires_at > now() AND x.consent_failures < 5) THEN
      RETURN QUERY SELECT 'wrong'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
    END IF;
    RETURN QUERY SELECT 'locked'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  IF (p_telegram_id IS NULL AND EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.number = p_number AND b.user_id <> s.owner_user))
     OR (p_telegram_id IS NOT NULL AND EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.telegram_id = p_telegram_id AND b.user_id <> s.owner_user)) THEN
    RETURN QUERY SELECT 'number_taken'::text, NULL::uuid, NULL::uuid, NULL::text, NULL::text, NULL::text, NULL::uuid, NULL::timestamptz; RETURN;
  END IF;
  UPDATE agent_sessions x SET status = 'active', consent_at = now(), expires_at = e, consent_hash = NULL WHERE x.id = s.id;
  UPDATE tenants t SET agent_id = s.agent_id WHERE t.id = s.tenant_id AND t.agent_id IS NULL;
  IF p_telegram_id IS NULL AND NOT EXISTS (SELECT 1 FROM whatsapp_bindings b WHERE b.user_id = s.owner_user) THEN
    INSERT INTO whatsapp_bindings (user_id, number) VALUES (s.owner_user, p_number);
  ELSIF p_telegram_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM telegram_bindings b WHERE b.user_id = s.owner_user) THEN
    INSERT INTO telegram_bindings (user_id, telegram_id) VALUES (s.owner_user, p_telegram_id);
  END IF;
  SELECT * INTO a FROM agents x WHERE x.id = s.agent_id;
  SELECT t.name INTO tname FROM tenants t WHERE t.id = s.tenant_id;
  RETURN QUERY SELECT 'ok'::text, s.id, s.tenant_id, tname, a.name, a.code, s.owner_user, e;
END
$$;
-- +goose StatementEnd
REVOKE INSERT (tenant_id, user_id, role) ON memberships FROM taskiem_dispatch;
DROP POLICY dispatch_owner_on_consent ON memberships;
