-- +goose Up
-- The school ends a family's page links before their days are up
-- (docs/schools.md#the-family-page): one button on the family, and by
-- itself when a guardian's phone changes or a guardian is removed. An
-- ended link is as an expired one: the page says to ask for a new one.
GRANT UPDATE (expires_at) ON school_family_links TO taskiem_app;

-- +goose Down
REVOKE UPDATE (expires_at) ON school_family_links FROM taskiem_app;
