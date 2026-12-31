-- Staff looking inside one part of a business, when its owner says yes
-- (decision 0084, docs/operator-console.md#look-inside): what was asked for
-- and why, the owner's answer, and each thing looked at. The rules are held
-- here, whatever code asks: only an owner opens it, for a day at most, for
-- the one who asked, and what was looked at cannot be changed.
-- +goose Up
CREATE TABLE support_access (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  operator_id uuid NOT NULL,
  staff_name  text NOT NULL CHECK (length(staff_name) BETWEEN 1 AND 200),
  part        text NOT NULL CHECK (part IN ('orders', 'messages', 'money', 'workflows')),
  reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  state       text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'open', 'refused', 'ended', 'withdrawn')),
  asked_at    timestamptz NOT NULL DEFAULT now(),
  lapses_at   timestamptz NOT NULL DEFAULT now() + interval '3 days',
  decided_by  uuid,
  decided_via text CHECK (decided_via IN ('web', 'app', 'whatsapp', 'telegram')),
  decided_at  timestamptz,
  ends_at     timestamptz,
  ended_at    timestamptz,
  ended_by    text CHECK (ended_by IN ('owner', 'staff')),
  UNIQUE (tenant_id, id),
  CHECK (state = 'asked' OR state = 'withdrawn' OR decided_by IS NOT NULL),
  CHECK ((state IN ('open', 'ended')) = (ends_at IS NOT NULL))
);
CREATE INDEX support_access_tenant ON support_access (tenant_id, asked_at DESC);
-- One of the staff has one waiting or open for a part at a time; one whose
-- time ran out is closed before another is asked for (api/ops_inside.go).
CREATE UNIQUE INDEX support_access_one ON support_access (tenant_id, operator_id, part) WHERE state IN ('asked', 'open');

CREATE TABLE support_access_looks (
  id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tenant_id uuid NOT NULL,
  access_id uuid NOT NULL,
  at        timestamptz NOT NULL DEFAULT now(),
  -- What was opened: the list, or one thing by its number or id. Never a
  -- customer's name.
  item      text NOT NULL DEFAULT '' CHECK (length(item) <= 100),
  FOREIGN KEY (tenant_id, access_id) REFERENCES support_access (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX support_access_looks_access ON support_access_looks (tenant_id, access_id, id DESC);

ALTER TABLE support_access ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_access FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON support_access TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON support_access FOR SELECT TO taskiem_dispatch USING (true);
REVOKE ALL ON support_access FROM taskiem_app;
GRANT SELECT, INSERT, UPDATE ON support_access TO taskiem_app;
GRANT SELECT (id, tenant_id) ON support_access TO taskiem_dispatch;

ALTER TABLE support_access_looks ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_access_looks FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON support_access_looks TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
REVOKE ALL ON support_access_looks FROM taskiem_app;
GRANT SELECT, INSERT ON support_access_looks TO taskiem_app;

-- +goose StatementBegin
CREATE FUNCTION support_access_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.state <> 'asked' OR NEW.decided_by IS NOT NULL OR NEW.lapses_at > now() + interval '3 days' THEN
      RAISE EXCEPTION 'looking inside a business is asked for first' USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
  END IF;
  IF (NEW.id, NEW.tenant_id, NEW.operator_id, NEW.staff_name, NEW.part, NEW.reason, NEW.asked_at, NEW.lapses_at)
     IS DISTINCT FROM (OLD.id, OLD.tenant_id, OLD.operator_id, OLD.staff_name, OLD.part, OLD.reason, OLD.asked_at, OLD.lapses_at) THEN
    RAISE EXCEPTION 'what was asked for cannot be changed' USING ERRCODE = '42501';
  END IF;
  IF OLD.state = 'asked' AND NEW.state IN ('open', 'refused') THEN
    IF OLD.lapses_at <= now() THEN
      RAISE EXCEPTION 'this was asked too long ago' USING ERRCODE = '55000';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = NEW.tenant_id AND m.user_id = NEW.decided_by AND m.role = 'owner') THEN
      RAISE EXCEPTION 'only an owner of the business can answer this' USING ERRCODE = '42501';
    END IF;
    IF NEW.state = 'open' AND (NEW.ends_at IS NULL OR NEW.ends_at > now() + interval '24 hours') THEN
      RAISE EXCEPTION 'it is open for 24 hours at most' USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
  END IF;
  -- Once open it only ends: never later than was agreed.
  IF OLD.state = 'open' AND NEW.state = 'ended' AND NEW.ends_at = OLD.ends_at AND NEW.decided_by = OLD.decided_by THEN
    RETURN NEW;
  END IF;
  IF OLD.state = 'asked' AND NEW.state = 'withdrawn' AND NEW.decided_by IS NULL THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'this was answered already, or is over' USING ERRCODE = '55000';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER support_access_guard BEFORE INSERT OR UPDATE ON support_access FOR EACH ROW EXECUTE FUNCTION support_access_guard();

-- +goose StatementBegin
CREATE FUNCTION support_access_look_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  PERFORM 1 FROM support_access a WHERE a.tenant_id = NEW.tenant_id AND a.id = NEW.access_id AND a.state = 'open' AND a.ends_at > now() FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'the owner has not said yes to this, or its time is over' USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER support_access_look_guard BEFORE INSERT ON support_access_looks FOR EACH ROW EXECUTE FUNCTION support_access_look_guard();

-- The business a request is about, for the person answering it in a chat,
-- where a button carries its id alone: only when they own the business.
-- +goose StatementBegin
CREATE FUNCTION taskiem_support_access_of(p_id uuid) RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT a.tenant_id FROM support_access a
    JOIN memberships m ON m.tenant_id = a.tenant_id AND m.user_id = taskiem_person_scope() AND m.role = 'owner'
    JOIN tenants t ON t.id = a.tenant_id AND t.status = 'active'
   WHERE a.id = p_id
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_support_access_of(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_support_access_of(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_support_access_of(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_support_access_of(uuid);
DROP TABLE support_access_looks;
DROP TABLE support_access;
DROP FUNCTION support_access_look_guard();
DROP FUNCTION support_access_guard();
