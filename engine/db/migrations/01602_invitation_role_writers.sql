-- An invitation's roles are each their own writer's grant. One writer was
-- kept for the whole invitation, and a later invitation to the same person
-- merged the roles and replaced the writer: a role written by someone since
-- removed was then taken up as the later writer's. role_writers keeps, for
-- each role, who wrote it (a person's id, "key:" and an API key's, or
-- "partner:" and a partner's). A role with no entry is invited_by's.
-- Accepting asks each role's own writer again (api/roles.go).

-- +goose Up
ALTER TABLE member_invitations ADD COLUMN role_writers jsonb NOT NULL DEFAULT '{}'::jsonb
  CHECK (jsonb_typeof(role_writers) = 'object');

-- +goose Down
ALTER TABLE member_invitations DROP COLUMN role_writers;
