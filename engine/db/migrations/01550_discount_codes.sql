-- +goose Up
-- E-commerce E6 (docs/spec/ecommerce.md §9.2): discount codes. A business
-- makes codes: a word, an amount or a share off the goods, the products
-- it is for, a last day and how many orders may use it. An order form
-- that takes codes asks "Have a code?"; the server takes it off the
-- total. An order keeps the code it used and what came off.

CREATE TABLE discount_codes (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  code       text NOT NULL CHECK (code ~ '^[A-Z0-9]{3,20}$'),
  kind       text NOT NULL CHECK (kind IN ('amount', 'percent')),
  -- Kobo for an amount; hundredths of a percent for a share.
  value      bigint NOT NULL CHECK (value > 0),
  -- The products it is for; none is every product.
  items      text[] NOT NULL DEFAULT '{}',
  last_day   date,
  max_uses   integer CHECK (max_uses > 0),
  -- The source (desk_sources.word) an order using it is counted under,
  -- when it came with none: a marketer's code names them.
  source     text CHECK (source IS NULL OR source ~ '^[a-z0-9][a-z0-9_-]{0,39}$'),
  active     boolean NOT NULL DEFAULT true,
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, code),
  CHECK ((kind = 'amount' AND value <= 10000000000) OR (kind = 'percent' AND value <= 10000)),
  CHECK (cardinality(items) <= 50)
);
ALTER TABLE discount_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE discount_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON discount_codes TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE (kind, value, items, last_day, max_uses, source, active), DELETE ON discount_codes TO taskiem_app;

ALTER TABLE storefront_orders
  ADD COLUMN discount_kobo bigint NOT NULL DEFAULT 0 CHECK (discount_kobo >= 0),
  ADD COLUMN discount_code text;
CREATE INDEX storefront_orders_discount_code ON storefront_orders (tenant_id, discount_code) WHERE discount_code IS NOT NULL;

-- A code as the public page may use it now: none when it is unknown, off,
-- past its last day or used up, so the page says one thing for all of
-- them. Orders that did not go ahead do not use a code up.
GRANT SELECT (tenant_id, code, kind, value, items, last_day, max_uses, active) ON discount_codes TO taskiem_dispatch;
CREATE POLICY dispatch ON discount_codes FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (discount_code) ON storefront_orders TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_discount(p_storefront uuid, p_code text)
RETURNS TABLE (kind text, value bigint, items text[])
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT c.kind, c.value, c.items FROM discount_codes c
    JOIN storefronts s ON s.tenant_id = c.tenant_id AND s.status = 'published'
    JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active'
   WHERE s.id = p_storefront AND c.code = upper(btrim(p_code)) AND c.active
     AND (c.last_day IS NULL OR c.last_day >= (now() AT TIME ZONE 'Africa/Lagos')::date)
     AND (c.max_uses IS NULL OR c.max_uses > (SELECT count(*) FROM storefront_orders o WHERE o.tenant_id = c.tenant_id AND o.discount_code = c.code
           AND o.status NOT IN ('cancelled', 'declined', 'expired', 'refunded', 'refund_due')))
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_discount(uuid, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_discount(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_discount(uuid, text) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_discount(uuid, text);
REVOKE SELECT (discount_code) ON storefront_orders FROM taskiem_dispatch;
DROP INDEX storefront_orders_discount_code;
ALTER TABLE storefront_orders DROP COLUMN discount_code, DROP COLUMN discount_kobo;
DROP TABLE discount_codes;
