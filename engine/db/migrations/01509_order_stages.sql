-- A busy day of orders, phase 1: the foundations (build plan "a busy day
-- of orders"; docs/spec/busy-day.md). Nothing a person sees changes yet.
--
-- * order_settings: per business, the stages it uses between accepting
--   and done and what it calls them, when its day ends (10pm unless it
--   says otherwise: an order after that counts on the next day) and how
--   long an order taken ("I'm on it") stays taken while idle.
-- * business_places: where a business works from. Every business that
--   takes orders has one, its main place, made with its first order and
--   never shown while it is the only one. Each order belongs to a place.
-- * storefront_orders.stage: one stage across every kind of order (shop,
--   app, chat, linked): to_accept, awaiting (waiting for the customer to
--   pay or agree a price), working, working2, ready, on_the_way, done,
--   cancelled. A trigger keeps it with the status, whoever changes the
--   status; the stages only a person can move (working to working2 to
--   ready) are kept as the person moves them. A linked order marked
--   ready (link_orders.ready_at) is ready.
-- * storefront_orders.business_day: the day the order counts on, by the
--   business's day end when the order came in.
-- * storefront_orders.taken_by, taken_at, taken_active_at: who is on it,
--   since when, and when they last moved it. Idle past the business's
--   idle time, the order is free again (read as free, never swept).
-- * order_day_counts: orders and their total per business, place, day
--   and stage, changed by a trigger in the same transaction as the order,
--   so the count of a day is read, never worked out by scanning orders.
--   Enquiries and callbacks are not orders and are not counted.
-- * product_kinds and product_place_limits: how each item is sold
--   (counted stock, made daily, made to order, not limited) and, for what
--   is made daily, the most a place sells in a day. An item with no row
--   works as it does today: counted where its stock is on, else not
--   limited.
-- +goose Up
CREATE TABLE order_settings (
  tenant_id          uuid PRIMARY KEY REFERENCES tenants(id),
  working_on         boolean NOT NULL DEFAULT true,
  working_name       text NOT NULL DEFAULT 'Preparing' CHECK (length(working_name) BETWEEN 1 AND 30),
  -- A second step after the first (Cutting, then Sewing); NULL for none.
  working2_name      text CHECK (length(working2_name) BETWEEN 1 AND 30),
  ready_on           boolean NOT NULL DEFAULT true,
  ready_name         text NOT NULL DEFAULT 'Ready' CHECK (length(ready_name) BETWEEN 1 AND 30),
  on_the_way_on      boolean NOT NULL DEFAULT true,
  on_the_way_name    text NOT NULL DEFAULT 'On the way' CHECK (length(on_the_way_name) BETWEEN 1 AND 30),
  day_end            time NOT NULL DEFAULT '22:00',
  take_idle_minutes  int NOT NULL DEFAULT 30 CHECK (take_idle_minutes BETWEEN 5 AND 480),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CHECK (working2_name IS NULL OR working_on)
);
ALTER TABLE order_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_settings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON order_settings TO taskiem_app;

CREATE TABLE business_places (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  address     text CHECK (length(address) <= 300),
  -- Customers may collect from here.
  pickup      boolean NOT NULL DEFAULT false,
  -- The delivery areas sent from here (the names of the storefront's zones).
  zones       text[] NOT NULL DEFAULT '{}' CHECK (cardinality(zones) <= 60),
  -- The first place, and the one an order goes to when nothing else says.
  main        boolean NOT NULL DEFAULT false,
  position    int NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  retired_at  timestamptz,
  UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX business_places_main ON business_places (tenant_id) WHERE main;
CREATE INDEX business_places_tenant ON business_places (tenant_id, position) WHERE retired_at IS NULL;
ALTER TABLE business_places ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_places FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON business_places TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON business_places TO taskiem_app;

ALTER TABLE storefront_orders
  ADD COLUMN stage           text CHECK (stage IN ('to_accept', 'awaiting', 'working', 'working2', 'ready', 'on_the_way', 'done', 'cancelled')),
  ADD COLUMN place_id        uuid,
  ADD COLUMN business_day    date,
  ADD COLUMN taken_by        uuid REFERENCES users(id),
  ADD COLUMN taken_at        timestamptz,
  ADD COLUMN taken_active_at timestamptz,
  ADD CONSTRAINT storefront_orders_place_fkey FOREIGN KEY (tenant_id, place_id) REFERENCES business_places (tenant_id, id),
  ADD CONSTRAINT storefront_orders_taken CHECK ((taken_by IS NULL) = (taken_at IS NULL) AND (taken_by IS NULL) = (taken_active_at IS NULL));

-- The day an instant counts on, for a business whose day ends at day_end
-- (Lagos time): ending in the evening, what comes after it counts on the
-- next day; ending after midnight (a bar's 2am), what comes before it
-- counts on the day before.
-- +goose StatementBegin
CREATE FUNCTION taskiem_business_day(at timestamptz, day_end time) RETURNS date
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT (CASE WHEN day_end = '00:00' THEN at AT TIME ZONE 'Africa/Lagos'
               WHEN day_end >= '12:00' THEN (at AT TIME ZONE 'Africa/Lagos') + ('24:00'::interval - day_end::interval)
               ELSE (at AT TIME ZONE 'Africa/Lagos') - day_end::interval END)::date
$$;
-- +goose StatementEnd

-- The stage an order is in once its status is status, from the stage it
-- was in: accepting or paying puts it to work (where a person has not
-- moved it on already); a rider let go puts it back to ready.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_stage(status text, was text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT CASE
    WHEN status IN ('received', 'proposed', 'changed') THEN 'to_accept'
    WHEN status IN ('awaiting_payment', 'price_changed') THEN 'awaiting'
    WHEN status IN ('accepted', 'paid') THEN
      CASE WHEN was IN ('working', 'working2', 'ready') THEN was
           WHEN was = 'on_the_way' THEN 'ready'
           ELSE 'working' END
    WHEN status IN ('dispatched', 'on_the_way', 'arrived') THEN 'on_the_way'
    WHEN status = 'completed' THEN 'done'
    -- A delivered order refunded afterwards stays delivered.
    WHEN status = 'refunded' AND was = 'done' THEN 'done'
    ELSE 'cancelled' END
$$;
-- +goose StatementEnd

-- Filled once for the orders there are: each business that has orders
-- gets its main place; each order its stage, place and day.
INSERT INTO business_places (tenant_id, name, main)
SELECT DISTINCT tenant_id, 'Main', true FROM storefront_orders;
UPDATE storefront_orders o SET
  stage = taskiem_order_stage(o.status, (SELECT 'ready' FROM link_orders lo WHERE lo.order_id = o.id AND lo.ready_at IS NOT NULL)),
  place_id = p.id,
  business_day = taskiem_business_day(o.created_at, '22:00')
FROM business_places p
WHERE p.tenant_id = o.tenant_id AND p.main;
ALTER TABLE storefront_orders ALTER COLUMN stage SET NOT NULL, ALTER COLUMN place_id SET NOT NULL, ALTER COLUMN business_day SET NOT NULL;
CREATE INDEX storefront_orders_queue ON storefront_orders (tenant_id, stage, place_id, created_at, id);
CREATE INDEX storefront_orders_taken ON storefront_orders (tenant_id, taken_by) WHERE taken_by IS NOT NULL;

-- A new order: its place (the main one, made with the business's first
-- order), its day and its stage. Run as the one placing it, in their
-- business.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_new() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  ends time;
BEGIN
  IF NEW.place_id IS NULL THEN
    SELECT id INTO NEW.place_id FROM business_places WHERE tenant_id = NEW.tenant_id AND main;
    IF NEW.place_id IS NULL THEN
      INSERT INTO business_places (tenant_id, name, main) VALUES (NEW.tenant_id, 'Main', true)
        ON CONFLICT (tenant_id) WHERE main DO NOTHING;
      SELECT id INTO NEW.place_id FROM business_places WHERE tenant_id = NEW.tenant_id AND main;
    END IF;
  END IF;
  SELECT s.day_end INTO ends FROM order_settings s WHERE s.tenant_id = NEW.tenant_id;
  NEW.business_day := taskiem_business_day(COALESCE(NEW.created_at, now()), COALESCE(ends, '22:00'));
  NEW.stage := taskiem_order_stage(NEW.status, NULL);
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER storefront_order_new BEFORE INSERT ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_new();

-- A status changed (by anyone, the dispatch role's sweeps too): the stage
-- follows. A stage moved keeps whoever is on it from going idle; an order
-- no longer open lets go of whoever had taken it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_restage() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    NEW.stage := taskiem_order_stage(NEW.status, OLD.stage);
  END IF;
  -- Moving an order on keeps it taken by whoever is on it.
  IF NEW.stage IS DISTINCT FROM OLD.stage AND NEW.taken_by IS NOT NULL THEN
    NEW.taken_active_at := now();
  END IF;
  IF NEW.stage IN ('done', 'cancelled') THEN
    NEW.taken_by := NULL;
    NEW.taken_at := NULL;
    NEW.taken_active_at := NULL;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER storefront_order_restage BEFORE UPDATE ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_restage();

CREATE TABLE order_day_counts (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  place_id    uuid NOT NULL,
  day         date NOT NULL,
  stage       text NOT NULL,
  orders      bigint NOT NULL DEFAULT 0,
  total_kobo  bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id, day, place_id, stage)
);
ALTER TABLE order_day_counts ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_day_counts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_day_counts TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON order_day_counts TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT ON order_day_counts TO taskiem_app;
GRANT SELECT, INSERT, UPDATE (orders, total_kobo) ON order_day_counts TO taskiem_dispatch;

INSERT INTO order_day_counts (tenant_id, place_id, day, stage, orders, total_kobo)
SELECT tenant_id, place_id, business_day, stage, count(*), COALESCE(sum(total_kobo), 0)
  FROM storefront_orders WHERE kind NOT IN ('enquiry', 'callback')
 GROUP BY tenant_id, place_id, business_day, stage;

-- The counts follow every order, in its own transaction.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_count() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage AND NEW.place_id IS NOT DISTINCT FROM OLD.place_id
     AND NEW.business_day IS NOT DISTINCT FROM OLD.business_day AND NEW.total_kobo IS NOT DISTINCT FROM OLD.total_kobo
     AND NEW.kind IS NOT DISTINCT FROM OLD.kind THEN
    RETURN NULL;
  END IF;
  IF TG_OP IN ('UPDATE', 'DELETE') AND OLD.kind NOT IN ('enquiry', 'callback') THEN
    UPDATE order_day_counts SET orders = orders - 1, total_kobo = total_kobo - OLD.total_kobo
     WHERE tenant_id = OLD.tenant_id AND day = OLD.business_day AND place_id = OLD.place_id AND stage = OLD.stage;
  END IF;
  IF TG_OP IN ('INSERT', 'UPDATE') AND NEW.kind NOT IN ('enquiry', 'callback') THEN
    INSERT INTO order_day_counts AS c (tenant_id, place_id, day, stage, orders, total_kobo)
    VALUES (NEW.tenant_id, NEW.place_id, NEW.business_day, NEW.stage, 1, NEW.total_kobo)
    ON CONFLICT (tenant_id, day, place_id, stage) DO UPDATE SET orders = c.orders + 1, total_kobo = c.total_kobo + EXCLUDED.total_kobo;
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_count() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_count() FROM PUBLIC;
CREATE TRIGGER storefront_order_count AFTER INSERT OR UPDATE OR DELETE ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_count();

-- A linked order the seller marks ready is ready.
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_order_ready() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.ready_at IS NOT NULL AND OLD.ready_at IS NULL THEN
    UPDATE storefront_orders SET stage = 'ready'
     WHERE id = NEW.order_id AND stage IN ('working', 'working2');
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER link_order_ready AFTER UPDATE OF ready_at ON link_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_link_order_ready();

CREATE TABLE product_kinds (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  -- The catalogue row, in the owner's own table.
  product_id  text NOT NULL CHECK (length(product_id) BETWEEN 1 AND 100),
  kind        text NOT NULL CHECK (kind IN ('counted', 'daily', 'to_order', 'unlimited')),
  -- Made to order: the most taken in a day, at all places; NULL for no cap.
  day_cap     int CHECK (day_cap BETWEEN 1 AND 1000000),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, product_id),
  CHECK (day_cap IS NULL OR kind = 'to_order')
);
ALTER TABLE product_kinds ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_kinds FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product_kinds TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON product_kinds TO taskiem_app;

CREATE TABLE product_place_limits (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  product_id   text NOT NULL CHECK (length(product_id) BETWEEN 1 AND 100),
  place_id     uuid NOT NULL,
  daily_limit  int NOT NULL CHECK (daily_limit BETWEEN 1 AND 1000000),
  PRIMARY KEY (tenant_id, product_id, place_id),
  FOREIGN KEY (tenant_id, place_id) REFERENCES business_places (tenant_id, id)
);
ALTER TABLE product_place_limits ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_place_limits FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product_place_limits TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON product_place_limits TO taskiem_app;

-- +goose Down
DROP TABLE product_place_limits;
DROP TABLE product_kinds;
DROP TRIGGER link_order_ready ON link_orders;
DROP FUNCTION taskiem_link_order_ready();
DROP TRIGGER storefront_order_count ON storefront_orders;
DROP FUNCTION taskiem_order_count();
DROP TABLE order_day_counts;
DROP TRIGGER storefront_order_restage ON storefront_orders;
DROP FUNCTION taskiem_order_restage();
DROP TRIGGER storefront_order_new ON storefront_orders;
DROP FUNCTION taskiem_order_new();
DROP INDEX storefront_orders_taken;
DROP INDEX storefront_orders_queue;
ALTER TABLE storefront_orders DROP CONSTRAINT storefront_orders_taken, DROP CONSTRAINT storefront_orders_place_fkey,
  DROP COLUMN taken_active_at, DROP COLUMN taken_at, DROP COLUMN taken_by, DROP COLUMN business_day, DROP COLUMN place_id, DROP COLUMN stage;
DROP FUNCTION taskiem_order_stage(text, text);
DROP FUNCTION taskiem_business_day(timestamptz, time);
DROP TABLE business_places;
DROP TABLE order_settings;
