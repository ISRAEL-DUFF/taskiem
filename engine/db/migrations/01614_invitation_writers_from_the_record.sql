-- An invitation's roles are each their own writer's grant (01602). One
-- written before that has no entry per role, so every role is read as
-- invited_by's: the last person to invite. Where an earlier writer's
-- roles were merged in, a role written by someone since removed would
-- stand whenever the later writer could have given it, though they never
-- did.
--
-- The audit log says who invited with which roles (member.invite). Each
-- role of such an invitation is given to the last writer the log shows
-- inviting that person with it, and to invited_by where the log shows
-- nobody. Accepting then asks each role's own writer (api/roles.go), so a
-- role whose writer has gone lapses. A partner's and SCIM's invitations
-- are left as they are.

-- +goose Up
UPDATE member_invitations i SET role_writers = w.writers
  FROM (SELECT p.tenant_id, p.user_id,
               jsonb_object_agg(r.role, COALESCE(
                 (SELECT l.actor_id FROM audit_log l
                   WHERE l.tenant_id = p.tenant_id AND l.action = 'member.invite' AND l.target = p.user_id::text
                     AND l.actor_type IN ('user', 'api_key') AND jsonb_typeof(l.detail->'roles') = 'array' AND l.detail->'roles' ? r.role
                   ORDER BY l.chain_seq DESC LIMIT 1),
                 p.invited_by)) AS writers
          FROM member_invitations p CROSS JOIN LATERAL unnest(p.roles) AS r(role)
         WHERE p.role_writers = '{}'::jsonb AND p.source = 'manual'
         GROUP BY p.tenant_id, p.user_id) w
 WHERE i.tenant_id = w.tenant_id AND i.user_id = w.user_id;

-- +goose Down
-- The entries are kept: they say only what the log already does.
SELECT 1;
