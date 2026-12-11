-- +goose Up
-- A business resets a member's passkeys only when the person is wholly its
-- own (00027). A person's own side was not counted: their money space (the
-- You wallet) is no membership, and neither is a personal account by
-- phone. A passkey that guards those is not the business's to delete
-- (security audit AUTHZ-3).

-- Whether a person belongs anywhere but this tenant: another business, or
-- a side of their own (a money space, or a phone they sign in with).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_member_elsewhere(p_user uuid, p_tenant uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = p_user AND m.tenant_id <> p_tenant)
      OR EXISTS (SELECT 1 FROM money_spaces s WHERE s.user_id = p_user)
      OR EXISTS (SELECT 1 FROM user_phones p WHERE p.user_id = p_user)
$$;
-- +goose StatementEnd

-- For such a person the business lifts only its own hold: its "passkeys
-- for administrators" rule lets them in without their passkey for a
-- while, so they can sort their passkeys out themselves. Their own "only
-- sign in with my passkey" and the deployment's switch are not the
-- business's to lift.
CREATE TABLE passkey_hold_waivers (
  tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  until       timestamptz NOT NULL,
  granted_by  text NOT NULL CHECK (length(granted_by) <= 200),
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id)
);
ALTER TABLE passkey_hold_waivers ENABLE ROW LEVEL SECURITY;
ALTER TABLE passkey_hold_waivers FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON passkey_hold_waivers TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON passkey_hold_waivers TO taskiem_app;
CREATE POLICY dispatch ON passkey_hold_waivers FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, user_id, until) ON passkey_hold_waivers TO taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_passkey_rule(p_user uuid, p_tenant uuid)
RETURNS TABLE (passkey_only boolean, require_admin_passkeys boolean, has_passkey boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT u.passkey_only,
         COALESCE((SELECT t.require_admin_passkeys FROM tenants t WHERE t.id = p_tenant), false)
           AND NOT EXISTS (SELECT 1 FROM passkey_hold_waivers w WHERE w.tenant_id = p_tenant AND w.user_id = p_user AND w.until > now()),
         EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user)
    FROM users u WHERE u.id = p_user
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_passkey_rule(p_user uuid, p_tenant uuid)
RETURNS TABLE (passkey_only boolean, require_admin_passkeys boolean, has_passkey boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT u.passkey_only,
         COALESCE((SELECT t.require_admin_passkeys FROM tenants t WHERE t.id = p_tenant), false),
         EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user)
    FROM users u WHERE u.id = p_user
$$;
-- +goose StatementEnd
DROP TABLE passkey_hold_waivers;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_auth_member_elsewhere(p_user uuid, p_tenant uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = p_user AND m.tenant_id <> p_tenant)
$$;
-- +goose StatementEnd
