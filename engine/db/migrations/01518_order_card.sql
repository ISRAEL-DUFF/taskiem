-- A busy day of orders, phase 6: what the customer sees
-- (docs/spec/busy-day.md).
--
-- * storefront_order_stages: when each order reached each stage, written
--   by the database as its stage changes (whoever changes it), so the
--   customer's card says when it was accepted, made ready and so on, and a
--   place's usual time to ready can be worked out from its own orders.
-- * business_places.show_wait: the place shows customers how long its
--   orders usually take ("usually ready in about 40 minutes"); off unless
--   the business turns it on.
-- * order_item_removals: an item taken off an order (We're out for today),
--   so the customer's card says "Parfait was sold out" with what went
--   back, whether or not they had paid.
-- +goose Up
CREATE TABLE storefront_order_stages (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  order_id   uuid NOT NULL REFERENCES storefront_orders(id) ON DELETE CASCADE,
  stage      text NOT NULL,
  place_id   uuid,
  at         timestamptz NOT NULL DEFAULT now(),
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY
);
CREATE INDEX storefront_order_stages_order ON storefront_order_stages (order_id, at);
CREATE INDEX storefront_order_stages_ready ON storefront_order_stages (tenant_id, place_id, at) WHERE stage = 'ready';
ALTER TABLE storefront_order_stages ENABLE ROW LEVEL SECURITY;
ALTER TABLE storefront_order_stages FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON storefront_order_stages TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON storefront_order_stages TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT ON storefront_order_stages TO taskiem_app;
GRANT SELECT, INSERT ON storefront_order_stages TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_order_stage_step() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage THEN
    RETURN NULL;
  END IF;
  INSERT INTO storefront_order_stages (tenant_id, order_id, stage, place_id) VALUES (NEW.tenant_id, NEW.id, NEW.stage, NEW.place_id);
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_stage_step() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_stage_step() FROM PUBLIC;
CREATE TRIGGER storefront_orders_stage_step AFTER INSERT OR UPDATE OF stage ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_stage_step();

-- The orders still open, each at its stage since now (as good a start as
-- the history has).
INSERT INTO storefront_order_stages (tenant_id, order_id, stage, place_id, at)
SELECT tenant_id, id, stage, place_id, COALESCE(decided_at, created_at) FROM storefront_orders
 WHERE stage NOT IN ('done', 'cancelled') AND created_at > now() - interval '30 days';

ALTER TABLE business_places ADD COLUMN show_wait boolean NOT NULL DEFAULT false;

CREATE TABLE order_item_removals (
  id           uuid PRIMARY KEY,
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  order_id     uuid NOT NULL REFERENCES storefront_orders(id) ON DELETE CASCADE,
  product_id   text NOT NULL,
  name         text NOT NULL,
  quantity     int NOT NULL CHECK (quantity > 0),
  less_kobo    bigint NOT NULL CHECK (less_kobo >= 0),
  -- why: out (sold out today).
  why          text NOT NULL DEFAULT 'out',
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (order_id, product_id)
);
ALTER TABLE order_item_removals ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_item_removals FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_item_removals TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON order_item_removals TO taskiem_app;

-- An order's own records go with it (as its ratings do).
ALTER TABLE order_part_refunds DROP CONSTRAINT order_part_refunds_order_id_fkey,
  ADD CONSTRAINT order_part_refunds_order_id_fkey FOREIGN KEY (order_id) REFERENCES storefront_orders(id) ON DELETE CASCADE;
ALTER TABLE order_held DROP CONSTRAINT order_held_order_id_fkey,
  ADD CONSTRAINT order_held_order_id_fkey FOREIGN KEY (order_id) REFERENCES storefront_orders(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE order_held DROP CONSTRAINT order_held_order_id_fkey,
  ADD CONSTRAINT order_held_order_id_fkey FOREIGN KEY (order_id) REFERENCES storefront_orders(id);
ALTER TABLE order_part_refunds DROP CONSTRAINT order_part_refunds_order_id_fkey,
  ADD CONSTRAINT order_part_refunds_order_id_fkey FOREIGN KEY (order_id) REFERENCES storefront_orders(id);
DROP TABLE order_item_removals;
ALTER TABLE business_places DROP COLUMN show_wait;
DROP TRIGGER storefront_orders_stage_step ON storefront_orders;
DROP FUNCTION taskiem_order_stage_step();
DROP TABLE storefront_order_stages;
