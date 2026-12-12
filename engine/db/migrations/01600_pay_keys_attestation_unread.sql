-- +goose Up
-- What a phone's secure hardware says of its pay key (attestation, 01522)
-- is written beside the key and read by no function. The functions' role
-- held SELECT on the whole table (00740), so the new columns became
-- readable by it, and a definer could have handed them to any caller.
-- The role now reads only the columns the pay keys' functions use; it
-- still writes the attestation (INSERT is the table's).
REVOKE SELECT ON pay_keys FROM taskiem_dispatch;
GRANT SELECT (id, user_id, device_id, device_name, platform, public_key, created_at, last_used_at) ON pay_keys TO taskiem_dispatch;

-- +goose Down
REVOKE SELECT (id, user_id, device_id, device_name, platform, public_key, created_at, last_used_at) ON pay_keys FROM taskiem_dispatch;
GRANT SELECT ON pay_keys TO taskiem_dispatch;
