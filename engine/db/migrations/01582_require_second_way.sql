-- The owner's switch: "require a second way to sign in" (security review
-- AUTH-4, founder's decision 3 of 11 December 2026). A second way (a
-- passkey or an authenticator app) stays optional by default. An owner may
-- require one in their business: of the people who can pay, approve,
-- publish or manage members ('privileged'), or of everyone. Seven days
-- after it is turned on (require_second_way_at), a member with neither
-- loses the affected powers there until they add one (api/second_way.go).

-- +goose Up
ALTER TABLE tenants
  ADD COLUMN require_second_way text NOT NULL DEFAULT 'off' CHECK (require_second_way IN ('off', 'privileged', 'everyone')),
  ADD COLUMN require_second_way_at timestamptz,
  ADD CONSTRAINT tenants_second_way_at CHECK ((require_second_way = 'off') = (require_second_way_at IS NULL));

-- +goose Down
ALTER TABLE tenants DROP CONSTRAINT tenants_second_way_at, DROP COLUMN require_second_way_at, DROP COLUMN require_second_way;
