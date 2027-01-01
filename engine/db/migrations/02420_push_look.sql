-- How a notification is drawn on a phone (docs/spec/chat-push.md, "What a
-- phone shows"): its words there, the line icon, whose face, its buttons.
-- Kept beside a push while it waits, and beside a bell item whose words on
-- a phone are not the bell's.

-- +goose Up
-- +goose StatementBegin
SELECT set_config('lock_timeout', '5s', true);
-- +goose StatementEnd
ALTER TABLE push_outbox ADD COLUMN look jsonb;
ALTER TABLE notifications ADD COLUMN look jsonb;
-- What the app can draw itself (push.Draws): 0, the phone draws a plain
-- title and body.
ALTER TABLE push_subscriptions ADD COLUMN draws smallint NOT NULL DEFAULT 0 CHECK (draws BETWEEN 0 AND 100);
-- "Show my balance" on a notification of money: only for who turned it on.
ALTER TABLE person_notify ADD COLUMN balance boolean NOT NULL DEFAULT false;

-- How the person signed in on a phone app install whose session still
-- stands (the latest), so a notification's own Reply is held to what the
-- app itself is held to there (a business that wants passkeys).
-- +goose StatementBegin
CREATE FUNCTION taskiem_push_device_method(p_user uuid, p_device uuid)
RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.auth_method FROM sessions s WHERE s.user_id = p_user AND s.device_id = p_device AND s.revoked_at IS NULL AND s.expires_at > now()
   ORDER BY s.created_at DESC LIMIT 1
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_push_device_method(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_push_device_method(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_push_device_method(uuid, uuid) TO taskiem_app;

-- What each business was told of money into its Taskiem wallet (once a
-- deposit), so several in a day are one notice that adds them up.
CREATE TABLE money_in_notices (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  entry_id     uuid NOT NULL REFERENCES money_entries(id),
  amount_kobo  bigint NOT NULL CHECK (amount_kobo > 0),
  told_at      timestamptz NOT NULL DEFAULT clock_timestamp(),
  PRIMARY KEY (tenant_id, entry_id)
);
CREATE INDEX money_in_notices_told ON money_in_notices (tenant_id, told_at);
ALTER TABLE money_in_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_notices FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_notices TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_in_notices TO taskiem_app;

-- A sign-in on a device the person has not signed in on is told to their
-- phones, once for the device: those kept already were not news.
ALTER TABLE user_devices ADD COLUMN told_at timestamptz;
UPDATE user_devices SET told_at = first_seen_at;
-- Whether a sign-in just made is on a device new to the person, marking it
-- told. p_app is the phone app's install (null for a browser): one with an
-- earlier session of theirs is not new, whichever way they signed in.
-- +goose StatementBegin
CREATE FUNCTION taskiem_auth_device_new(p_user uuid, p_device bytea, p_app uuid)
RETURNS boolean LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH t AS (INSERT INTO user_devices AS d (user_id, device_hash, told_at) VALUES (p_user, p_device, now())
    ON CONFLICT (user_id, device_hash) DO UPDATE SET told_at = now() WHERE d.told_at IS NULL RETURNING 1)
  SELECT EXISTS (SELECT 1 FROM t) AND (p_app IS NULL
    OR (SELECT count(*) FROM (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.device_id = p_app LIMIT 2) x) < 2)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_auth_device_new(uuid, bytea, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_auth_device_new(uuid, bytea, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_auth_device_new(uuid, bytea, uuid) TO taskiem_app;

-- As 00447; money into the wallet is with orders and bills.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money' OR p_group LIKE 'money_in:%'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd

-- As 00447, the push taking the notice's look, and its words there.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_from_notice() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_kind text;
  v_tag text;
BEGIN
  IF NEW.read_at IS NOT NULL OR (TG_OP = 'UPDATE' AND NEW.count = OLD.count) THEN
    RETURN NEW;
  END IF;
  v_kind := taskiem_push_kind(NEW.kind, NEW.group_key, NEW.link);
  IF v_kind IS NULL OR NOT EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.tenant_id = NEW.tenant_id AND s.user_id = NEW.user_id) THEN
    RETURN NEW;
  END IF;
  -- A conversation's own tag (one notification per chat), else the group's.
  v_tag := COALESCE(substring(NEW.link FROM '^/chat\?with=([A-Za-z0-9-]{1,80})'), NEW.group_key);
  BEGIN
    -- A newer push for the same person and conversation takes the place of
    -- one still waiting (a retried older one would replace it on the phone).
    DELETE FROM push_outbox o WHERE o.tenant_id = NEW.tenant_id AND o.user_id = NEW.user_id AND o.tag = left(v_tag, 200);
    INSERT INTO push_outbox (id, tenant_id, user_id, kind, title, body, link, tag, look)
    VALUES (gen_random_uuid(), NEW.tenant_id, NEW.user_id, v_kind, left(COALESCE(NEW.look->>'title', NEW.title), 200),
            left(CASE WHEN NEW.look ? 'title' THEN COALESCE(NEW.look->>'body', '') ELSE COALESCE(NEW.look->>'body', NEW.body) END, 1000),
            CASE WHEN NEW.link LIKE '/%' AND NEW.link NOT LIKE '//%' THEN left(NEW.link, 500) ELSE '/' END, left(v_tag, 200), NEW.look);
    PERFORM pg_notify('push_outbox', '');
  EXCEPTION WHEN OTHERS THEN
    RETURN NEW;
  END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_from_notice() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_kind text;
  v_tag text;
BEGIN
  IF NEW.read_at IS NOT NULL OR (TG_OP = 'UPDATE' AND NEW.count = OLD.count) THEN
    RETURN NEW;
  END IF;
  v_kind := taskiem_push_kind(NEW.kind, NEW.group_key, NEW.link);
  IF v_kind IS NULL OR NOT EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.tenant_id = NEW.tenant_id AND s.user_id = NEW.user_id) THEN
    RETURN NEW;
  END IF;
  -- A conversation's own tag (one notification per chat), else the group's.
  v_tag := COALESCE(substring(NEW.link FROM '^/chat\?with=([A-Za-z0-9-]{1,80})'), NEW.group_key);
  BEGIN
    -- A newer push for the same person and conversation takes the place of
    -- one still waiting (a retried older one would replace it on the phone).
    DELETE FROM push_outbox o WHERE o.tenant_id = NEW.tenant_id AND o.user_id = NEW.user_id AND o.tag = left(v_tag, 200);
    INSERT INTO push_outbox (id, tenant_id, user_id, kind, title, body, link, tag)
    VALUES (gen_random_uuid(), NEW.tenant_id, NEW.user_id, v_kind, left(NEW.title, 200), left(NEW.body, 1000),
            CASE WHEN NEW.link LIKE '/%' AND NEW.link NOT LIKE '//%' THEN left(NEW.link, 500) ELSE '/' END, left(v_tag, 200));
    PERFORM pg_notify('push_outbox', '');
  EXCEPTION WHEN OTHERS THEN
    RETURN NEW;
  END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_auth_device_new(uuid, bytea, uuid);
ALTER TABLE user_devices DROP COLUMN told_at;
DROP TABLE money_in_notices;
DROP FUNCTION taskiem_push_device_method(uuid, uuid);
ALTER TABLE person_notify DROP COLUMN balance;
ALTER TABLE push_subscriptions DROP COLUMN draws;
ALTER TABLE notifications DROP COLUMN look;
ALTER TABLE push_outbox DROP COLUMN look;
