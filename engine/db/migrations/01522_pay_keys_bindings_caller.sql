-- Pay keys and chat bindings after the security audit of 11 December 2026
-- (PAY-6, MOB-11, SQLB-2; docs/spec/fingerprint-key.md):
--
-- * A pay key is turned on with a passkey only (api/fingerprint_me.go).
--   Keys kept until now may have been turned on with the PIN or a code to
--   the phone, and nothing says which: each is removed, and turned on
--   again.
-- * What the phone's secure hardware says of the key (its attestation) is
--   kept beside it when the phone sends one.
-- * The pay keys' functions and the chat bindings' answer only the person
--   the session is scoped to (taskiem_person_only, 01521).
-- +goose Up
DELETE FROM pay_keys;
ALTER TABLE pay_keys ADD COLUMN attestation_format text CHECK (attestation_format IN ('android-key', 'apple-appattest'));
ALTER TABLE pay_keys ADD COLUMN attestation bytea CHECK (length(attestation) BETWEEN 1 AND 32768);
ALTER TABLE pay_keys ADD CONSTRAINT pay_keys_attestation_whole CHECK ((attestation_format IS NULL) = (attestation IS NULL));

DROP FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_pay_key_put(p_user uuid, p_device uuid, p_name text, p_platform text, p_key bytea, p_attestation_format text, p_attestation bytea)
RETURNS uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  k uuid;
BEGIN
  PERFORM taskiem_person_only(p_user);
  DELETE FROM pay_keys x WHERE x.user_id = p_user AND x.device_id = p_device;
  INSERT INTO pay_keys (user_id, device_id, device_name, platform, public_key, attestation_format, attestation)
  VALUES (p_user, p_device, p_name, p_platform, p_key, p_attestation_format, p_attestation) RETURNING id INTO k;
  RETURN k;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_keys(p_user uuid)
RETURNS TABLE (id uuid, device_id uuid, device_name text, platform text, created_at timestamptz, last_used_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_person_only(p_user);
  SELECT k.id, k.device_id, k.device_name, k.platform, k.created_at, k.last_used_at FROM pay_keys k WHERE k.user_id = p_user ORDER BY k.created_at DESC
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_remove(p_user uuid, p_key uuid)
RETURNS text LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_person_only(p_user);
  DELETE FROM pay_keys k WHERE k.id = p_key AND k.user_id = p_user RETURNING k.device_name
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_challenge(p_user uuid, p_key uuid, p_payment uuid, p_hash bytea, p_ttl interval)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  DELETE FROM pay_key_challenges c WHERE c.expires_at < now() - interval '1 hour';
  IF NOT EXISTS (SELECT 1 FROM pay_keys k WHERE k.id = p_key AND k.user_id = p_user) THEN
    RETURN false;
  END IF;
  INSERT INTO pay_key_challenges (hash, key_id, payment_id, expires_at) VALUES (p_hash, p_key, p_payment, now() + p_ttl);
  RETURN true;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_take(p_user uuid, p_key uuid, p_payment uuid, p_hash bytea)
RETURNS bytea LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_person_only(p_user);
  WITH c AS (DELETE FROM pay_key_challenges c WHERE c.hash = p_hash AND c.key_id = p_key AND c.payment_id = p_payment AND c.expires_at > now() RETURNING c.key_id)
  SELECT k.public_key FROM pay_keys k JOIN c ON c.key_id = k.id WHERE k.user_id = p_user
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_used(p_user uuid, p_key uuid)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT taskiem_person_only(p_user);
  UPDATE pay_keys k SET last_used_at = now() WHERE k.id = p_key AND k.user_id = p_user
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea, text, bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea, text, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea, text, bytea) TO taskiem_app;

-- The chat bindings: each function as it was, behind a check of the
-- caller. The application calls only the checked one.
ALTER FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int) RENAME TO taskiem_wa_otp_issue_inner;
ALTER FUNCTION taskiem_wa_otp_verify(uuid, text, int) RENAME TO taskiem_wa_otp_verify_inner;
ALTER FUNCTION taskiem_wa_unbind(uuid) RENAME TO taskiem_wa_unbind_inner;
ALTER FUNCTION taskiem_tg_unbind(uuid) RENAME TO taskiem_tg_unbind_inner;
ALTER FUNCTION taskiem_tg_code_issue(uuid, bytea, interval, int) RENAME TO taskiem_tg_code_issue_inner;
REVOKE EXECUTE ON FUNCTION taskiem_wa_otp_issue_inner(uuid, text, text, interval, int), taskiem_wa_otp_verify_inner(uuid, text, int), taskiem_wa_unbind_inner(uuid),
  taskiem_tg_unbind_inner(uuid), taskiem_tg_code_issue_inner(uuid, bytea, interval, int) FROM PUBLIC, taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_otp_issue(p_user uuid, p_number text, p_code text, p_ttl interval, p_max_sends int)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN taskiem_wa_otp_issue_inner(p_user, p_number, p_code, p_ttl, p_max_sends);
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_otp_verify(p_user uuid, p_code text, p_max_failures int)
RETURNS TABLE (outcome text, number text) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN QUERY SELECT v.outcome, v.number FROM taskiem_wa_otp_verify_inner(p_user, p_code, p_max_failures) v;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_unbind(p_user uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN taskiem_wa_unbind_inner(p_user);
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_tg_unbind(p_user uuid)
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN taskiem_tg_unbind_inner(p_user);
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_tg_code_issue(p_user uuid, p_code_hash bytea, p_ttl interval, p_max_sends int)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN taskiem_tg_code_issue_inner(p_user, p_code_hash, p_ttl, p_max_sends);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_wa_otp_verify(uuid, text, int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_wa_unbind(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_tg_unbind(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_tg_code_issue(uuid, bytea, interval, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int), taskiem_wa_otp_verify(uuid, text, int), taskiem_wa_unbind(uuid),
  taskiem_tg_unbind(uuid), taskiem_tg_code_issue(uuid, bytea, interval, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int), taskiem_wa_otp_verify(uuid, text, int), taskiem_wa_unbind(uuid),
  taskiem_tg_unbind(uuid), taskiem_tg_code_issue(uuid, bytea, interval, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int);
DROP FUNCTION taskiem_wa_otp_verify(uuid, text, int);
DROP FUNCTION taskiem_wa_unbind(uuid);
DROP FUNCTION taskiem_tg_unbind(uuid);
DROP FUNCTION taskiem_tg_code_issue(uuid, bytea, interval, int);
ALTER FUNCTION taskiem_wa_otp_issue_inner(uuid, text, text, interval, int) RENAME TO taskiem_wa_otp_issue;
ALTER FUNCTION taskiem_wa_otp_verify_inner(uuid, text, int) RENAME TO taskiem_wa_otp_verify;
ALTER FUNCTION taskiem_wa_unbind_inner(uuid) RENAME TO taskiem_wa_unbind;
ALTER FUNCTION taskiem_tg_unbind_inner(uuid) RENAME TO taskiem_tg_unbind;
ALTER FUNCTION taskiem_tg_code_issue_inner(uuid, bytea, interval, int) RENAME TO taskiem_tg_code_issue;
GRANT EXECUTE ON FUNCTION taskiem_wa_otp_issue(uuid, text, text, interval, int), taskiem_wa_otp_verify(uuid, text, int), taskiem_wa_unbind(uuid),
  taskiem_tg_unbind(uuid), taskiem_tg_code_issue(uuid, bytea, interval, int) TO taskiem_app;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_used(p_user uuid, p_key uuid)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE pay_keys k SET last_used_at = now() WHERE k.id = p_key AND k.user_id = p_user
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_take(p_user uuid, p_key uuid, p_payment uuid, p_hash bytea)
RETURNS bytea LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH c AS (DELETE FROM pay_key_challenges c WHERE c.hash = p_hash AND c.key_id = p_key AND c.payment_id = p_payment AND c.expires_at > now() RETURNING c.key_id)
  SELECT k.public_key FROM pay_keys k JOIN c ON c.key_id = k.id WHERE k.user_id = p_user
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_challenge(p_user uuid, p_key uuid, p_payment uuid, p_hash bytea, p_ttl interval)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM pay_key_challenges c WHERE c.expires_at < now() - interval '1 hour';
  IF NOT EXISTS (SELECT 1 FROM pay_keys k WHERE k.id = p_key AND k.user_id = p_user) THEN
    RETURN false;
  END IF;
  INSERT INTO pay_key_challenges (hash, key_id, payment_id, expires_at) VALUES (p_hash, p_key, p_payment, now() + p_ttl);
  RETURN true;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_key_remove(p_user uuid, p_key uuid)
RETURNS text LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM pay_keys k WHERE k.id = p_key AND k.user_id = p_user RETURNING k.device_name
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pay_keys(p_user uuid)
RETURNS TABLE (id uuid, device_id uuid, device_name text, platform text, created_at timestamptz, last_used_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT k.id, k.device_id, k.device_name, k.platform, k.created_at, k.last_used_at FROM pay_keys k WHERE k.user_id = p_user ORDER BY k.created_at DESC
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea, text, bytea);
-- +goose StatementBegin
CREATE FUNCTION taskiem_pay_key_put(p_user uuid, p_device uuid, p_name text, p_platform text, p_key bytea)
RETURNS uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  DELETE FROM pay_keys k WHERE k.user_id = p_user AND k.device_id = p_device;
  INSERT INTO pay_keys (user_id, device_id, device_name, platform, public_key) VALUES (p_user, p_device, p_name, p_platform, p_key) RETURNING id;
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_pay_key_put(uuid, uuid, text, text, bytea) TO taskiem_app;
ALTER TABLE pay_keys DROP CONSTRAINT pay_keys_attestation_whole;
ALTER TABLE pay_keys DROP COLUMN attestation;
ALTER TABLE pay_keys DROP COLUMN attestation_format;
