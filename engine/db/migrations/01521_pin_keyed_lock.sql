-- The PIN after the security audit of 11 December 2026 (AUTH-5, PAY-7,
-- DATA-9, SQLB-2; docs/spec/transaction-pin.md):
--
-- * What is kept is no longer a hash of four digits that anyone holding
--   the table could try offline. The server keys the PIN with a secret
--   the database never holds (TASKIEM_PIN_KEY, engine/secrets) and hands
--   over only that keyed value (pin_mac), 32 bytes. Every PIN set before
--   cannot be keyed (nothing of the PIN is kept): each is removed, and
--   set again.
-- * The check and its count are one function (taskiem_pin_try): the kept
--   value is compared here and never returned to the application.
-- * The lock lengthens. Wrong tries are counted since the last right PIN:
--   the fifth locks it for 15 minutes, the tenth for an hour, the
--   fifteenth for a day, and the twentieth switches the PIN off (off_at)
--   until it is set again.
-- * A PIN set with a hold (after only a code to the phone) opens nothing
--   that moves money or approves until pays_from.
-- * Each function answers only the person the session is scoped to
--   (taskiem_person_scope): taskiem_person_only refuses anyone else.
-- +goose Up

-- Refuses a call for a person other than the one in scope.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_only(p_user uuid)
RETURNS void LANGUAGE plpgsql STABLE SET search_path = public, pg_temp AS $$
BEGIN
  IF p_user IS NULL OR p_user IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'taskiem: this belongs to another person' USING ERRCODE = '42501';
  END IF;
END
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION taskiem_person_only(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_person_only(uuid) TO taskiem_app, taskiem_dispatch;

INSERT INTO pin_removals AS r (user_id, why) SELECT p.user_id, 'removed' FROM whatsapp_pins p
ON CONFLICT (user_id) DO UPDATE SET removed_at = now(), why = 'removed';
DELETE FROM whatsapp_pins;

DROP FUNCTION taskiem_wa_pin_set(uuid, text);
DROP FUNCTION taskiem_pin_set_hold(uuid, text, interval);
DROP FUNCTION taskiem_wa_pin_state(uuid);
DROP FUNCTION taskiem_wa_pin_lock(uuid);
DROP FUNCTION taskiem_wa_pin_result(uuid, boolean, int, interval);
DROP FUNCTION taskiem_pin_pays_from(uuid);
DROP FUNCTION taskiem_pin_was_removed(uuid);

ALTER TABLE whatsapp_pins DROP COLUMN pin_hash;
ALTER TABLE whatsapp_pins ADD COLUMN pin_mac bytea NOT NULL CHECK (length(pin_mac) = 32);
ALTER TABLE whatsapp_pins ADD COLUMN off_at timestamptz;

-- Sets (or replaces) the person's PIN, opening p_hold from now (nothing
-- behind a passkey or an authenticator, 24 hours after only a code to the
-- phone). Its wrong tries, its lock and its switching off start afresh.
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_set(p_user uuid, p_mac bytea, p_hold interval)
RETURNS void LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  INSERT INTO whatsapp_pins AS p (user_id, pin_mac, pays_from) VALUES (p_user, p_mac, now() + p_hold)
  ON CONFLICT (user_id) DO UPDATE SET pin_mac = EXCLUDED.pin_mac, set_at = now(), pays_from = now() + p_hold,
    failures = 0, failed_since = NULL, locked_until = NULL, off_at = NULL;
END
$$;
-- +goose StatementEnd

-- The person's PIN as their settings and the pay sheet show it: nothing of
-- the PIN itself. No row when none is set.
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_info(p_user uuid)
RETURNS TABLE (set_at timestamptz, locked_until timestamptz, pays_from timestamptz, off boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN QUERY SELECT p.set_at, CASE WHEN p.locked_until > now() THEN p.locked_until END, CASE WHEN p.pays_from > now() THEN p.pays_from END,
    p.off_at IS NOT NULL FROM whatsapp_pins p WHERE p.user_id = p_user;
END
$$;
-- +goose StatementEnd

-- One try of the person's PIN, the check and its count under the row's
-- lock, so tries sent side by side wait for each other. p_mac is the try,
-- keyed by the server (NULL: not a PIN at all, a wrong try). p_opens:
-- the try would move money or approve, which a PIN inside its hold does
-- not. The outcome:
--   none    no PIN is set
--   off     switched off after too many wrong tries; nothing checked
--   locked  locked until locked_until; nothing checked
--   held    inside its hold until pays_from; nothing checked or counted
--   right   the count starts afresh
--   wrong   counted (failures, since the last right one): the fifth locks
--           it for 15 minutes, the tenth for an hour, the fifteenth for a
--           day (locked_until), the twentieth switches it off (off)
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_try(p_user uuid, p_mac bytea, p_opens boolean)
RETURNS TABLE (outcome text, failures int, locked_until timestamptz, pays_from timestamptz, off boolean)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  r whatsapp_pins;
  n int;
  until timestamptz;
BEGIN
  PERFORM taskiem_person_only(p_user);
  SELECT * INTO r FROM whatsapp_pins p WHERE p.user_id = p_user FOR UPDATE;
  IF NOT FOUND THEN
    RETURN QUERY SELECT 'none'::text, 0, NULL::timestamptz, NULL::timestamptz, false; RETURN;
  END IF;
  IF r.off_at IS NOT NULL THEN
    RETURN QUERY SELECT 'off'::text, r.failures, NULL::timestamptz, NULL::timestamptz, true; RETURN;
  END IF;
  IF r.locked_until > now() THEN
    RETURN QUERY SELECT 'locked'::text, r.failures, r.locked_until, NULL::timestamptz, false; RETURN;
  END IF;
  IF p_opens AND r.pays_from > now() THEN
    RETURN QUERY SELECT 'held'::text, r.failures, NULL::timestamptz, r.pays_from, false; RETURN;
  END IF;
  IF p_mac IS NOT NULL AND p_mac = r.pin_mac THEN
    UPDATE whatsapp_pins p SET failures = 0, failed_since = NULL, locked_until = NULL WHERE p.user_id = p_user;
    RETURN QUERY SELECT 'right'::text, 0, NULL::timestamptz, NULL::timestamptz, false; RETURN;
  END IF;
  n := r.failures + 1;
  until := CASE n WHEN 5 THEN now() + interval '15 minutes' WHEN 10 THEN now() + interval '1 hour' WHEN 15 THEN now() + interval '1 day' END;
  UPDATE whatsapp_pins p SET failures = n, failed_since = COALESCE(p.failed_since, now()), locked_until = until,
    off_at = CASE WHEN n >= 20 THEN now() END WHERE p.user_id = p_user;
  RETURN QUERY SELECT 'wrong'::text, n, until, NULL::timestamptz, n >= 20;
END
$$;
-- +goose StatementEnd

-- Removing it, and whether the last one went when PINs became four
-- digits: the person's own only.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_wa_pin_remove(p_user uuid)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  DELETE FROM whatsapp_pins p WHERE p.user_id = p_user;
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  INSERT INTO pin_removals AS r (user_id, why) VALUES (p_user, 'removed')
  ON CONFLICT (user_id) DO UPDATE SET removed_at = now(), why = 'removed';
  RETURN true;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_renew(p_user uuid)
RETURNS boolean LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_person_only(p_user);
  RETURN EXISTS (SELECT 1 FROM pin_removals r WHERE r.user_id = p_user AND r.why = 'four_digits')
    AND NOT EXISTS (SELECT 1 FROM whatsapp_pins p WHERE p.user_id = p_user);
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_pin_set(uuid, bytea, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pin_info(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pin_try(uuid, bytea, boolean) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_pin_set(uuid, bytea, interval), taskiem_pin_info(uuid), taskiem_pin_try(uuid, bytea, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_pin_set(uuid, bytea, interval), taskiem_pin_info(uuid), taskiem_pin_try(uuid, bytea, boolean) TO taskiem_app;

-- +goose Down
-- The PINs removed are not brought back, and those set since cannot be
-- kept as the earlier hash: they go too.
DELETE FROM whatsapp_pins;
DROP FUNCTION taskiem_pin_try(uuid, bytea, boolean);
DROP FUNCTION taskiem_pin_info(uuid);
DROP FUNCTION taskiem_pin_set(uuid, bytea, interval);
ALTER TABLE whatsapp_pins DROP COLUMN off_at;
ALTER TABLE whatsapp_pins DROP COLUMN pin_mac;
ALTER TABLE whatsapp_pins ADD COLUMN pin_hash text NOT NULL CHECK (pin_hash LIKE '$argon2id$%');
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_pin_renew(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM pin_removals r WHERE r.user_id = p_user AND r.why = 'four_digits')
    AND NOT EXISTS (SELECT 1 FROM whatsapp_pins p WHERE p.user_id = p_user)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_wa_pin_remove(p_user uuid)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  DELETE FROM whatsapp_pins p WHERE p.user_id = p_user;
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  INSERT INTO pin_removals AS r (user_id, why) VALUES (p_user, 'removed')
  ON CONFLICT (user_id) DO UPDATE SET removed_at = now(), why = 'removed';
  RETURN true;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_pin_set(p_user uuid, p_hash text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO whatsapp_pins AS p (user_id, pin_hash, pays_from) VALUES (p_user, p_hash, now())
  ON CONFLICT (user_id) DO UPDATE SET pin_hash = EXCLUDED.pin_hash, set_at = now(), pays_from = now(),
    failures = 0, failed_since = NULL, locked_until = NULL
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_set_hold(p_user uuid, p_hash text, p_hold interval)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO whatsapp_pins AS p (user_id, pin_hash, pays_from) VALUES (p_user, p_hash, now() + p_hold)
  ON CONFLICT (user_id) DO UPDATE SET pin_hash = EXCLUDED.pin_hash, set_at = now(), pays_from = now() + p_hold,
    failures = 0, failed_since = NULL, locked_until = NULL
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_pin_state(p_user uuid)
RETURNS TABLE (pin_hash text, set_at timestamptz, locked_until timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.pin_hash, p.set_at, CASE WHEN p.locked_until > now() THEN p.locked_until END FROM whatsapp_pins p WHERE p.user_id = p_user
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_pin_lock(p_user uuid)
RETURNS TABLE (pin_hash text, locked_until timestamptz)
LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.pin_hash, CASE WHEN p.locked_until > now() THEN p.locked_until END FROM whatsapp_pins p WHERE p.user_id = p_user FOR UPDATE
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_wa_pin_result(p_user uuid, p_ok boolean, p_max int, p_window interval)
RETURNS TABLE (failures int, locked boolean) LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n int;
BEGIN
  IF p_ok THEN
    UPDATE whatsapp_pins p SET failures = 0, failed_since = NULL, locked_until = NULL WHERE p.user_id = p_user;
    RETURN QUERY SELECT 0, false; RETURN;
  END IF;
  UPDATE whatsapp_pins p SET
    failures = CASE WHEN p.failed_since IS NULL OR p.failed_since < now() - p_window THEN 1 ELSE p.failures + 1 END,
    failed_since = CASE WHEN p.failed_since IS NULL OR p.failed_since < now() - p_window THEN now() ELSE p.failed_since END
  WHERE p.user_id = p_user RETURNING p.failures INTO n;
  IF n >= p_max THEN
    UPDATE whatsapp_pins p SET locked_until = now() + p_window, failures = 0, failed_since = NULL WHERE p.user_id = p_user;
    RETURN QUERY SELECT n, true; RETURN;
  END IF;
  RETURN QUERY SELECT COALESCE(n, 0), false;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_pays_from(p_user uuid)
RETURNS timestamptz LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.pays_from FROM whatsapp_pins p WHERE p.user_id = p_user
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_pin_was_removed(p_user uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM pin_removals r WHERE r.user_id = p_user)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_wa_pin_set(uuid, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pin_set_hold(uuid, text, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_wa_pin_state(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_wa_pin_lock(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_wa_pin_result(uuid, boolean, int, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pin_pays_from(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_pin_was_removed(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_wa_pin_set(uuid, text), taskiem_pin_set_hold(uuid, text, interval), taskiem_wa_pin_state(uuid), taskiem_wa_pin_lock(uuid),
  taskiem_wa_pin_result(uuid, boolean, int, interval), taskiem_pin_pays_from(uuid), taskiem_pin_was_removed(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_wa_pin_set(uuid, text), taskiem_pin_set_hold(uuid, text, interval), taskiem_wa_pin_state(uuid), taskiem_wa_pin_lock(uuid),
  taskiem_wa_pin_result(uuid, boolean, int, interval), taskiem_pin_pays_from(uuid), taskiem_pin_was_removed(uuid) TO taskiem_app;
DROP FUNCTION taskiem_person_only(uuid);
