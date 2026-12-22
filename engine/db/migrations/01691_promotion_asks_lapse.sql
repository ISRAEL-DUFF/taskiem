-- A first person's promotion (promotion_asks) counts for seven days and
-- only while they could still promote; asking again after that starts
-- it anew, they can take it back, and it goes when the version deploys.
-- sso: they asked in a session their business's single sign-on vouched
-- for, which stands in for a passkey when the owner asks for one.
-- +goose Up
ALTER TABLE promotion_asks ADD COLUMN sso boolean NOT NULL DEFAULT false;
GRANT UPDATE (asked_at, sso), DELETE ON promotion_asks TO taskiem_app;

-- +goose Down
REVOKE UPDATE (asked_at, sso), DELETE ON promotion_asks FROM taskiem_app;
ALTER TABLE promotion_asks DROP COLUMN sso;
