-- +goose Up
-- An account whose email nobody has proved (security audit AUTH-1, GAP-8):
-- it has a real email (not a placeholder), no one has confirmed it, and no
-- password was chosen from a link that reached its mailbox. Such an
-- account may have been made for the person by a business (adding a
-- member, SCIM) or by someone who signed up with an address that is not
-- theirs. Until the mailbox is proved it accepts no invitation, moves to
-- no other mailbox, and is joined to no business on the strength of its
-- email; a password link sent to the mailbox claims it. can_sign_in is
-- whether a password signs in to it today.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_account_unproved(p_user uuid)
RETURNS TABLE (unproved boolean, can_sign_in boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT u.email NOT LIKE '%.taskiem.invalid' AND u.email_verified_at IS NULL AND u.password_chosen_at IS NULL,
         u.password_hash IS NOT NULL
    FROM users u WHERE u.id = p_user
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_account_unproved(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_account_unproved(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_account_unproved(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_auth_account_unproved(uuid);
