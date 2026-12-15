-- Sales between two parties (docs/spec/invoices-and-money-log.md §6.8):
-- every sale between a business and one customer (a person, a WhatsApp
-- or Telegram customer, a linked business), worked out as it is read, never
-- kept: an order with its invoice when it has one, or an invoice of no
-- order, with its payments, their receipts and its credit notes.
--
-- * customer_invoices.order_id: the order an invoice was made from
--   ("Invoice this order", POST /v1/orders/{reference}/invoice), in the
--   same business; one invoice not voided per order. A linked order's
--   invoice stays named by link_orders.invoice_id (both are read).
-- * storefront_order_steps: each status an order took, and when (and,
--   where known, who decided it), written by a trigger from now on and
--   filled once from what the orders keep (created_at, decided_at,
--   paid_at, completed_at, refunded_at, a linked order's ready, picked up,
--   arrived and delivered times, and the status it is in now at its last
--   change): the sale page's "Placed, Accepted 21:10, On the way 21:20".
-- * receipt_backfill_due: the businesses with payments counted before
--   receipts were issued (01496), and when this ran. The API's sweep
--   (api/sales_backfill.go) issues each such payment its receipt once, in
--   date order per business, numbered by the payment's own year, marked
--   told so nothing is sent into any chat, voided where the payment was
--   undone; school term invoices keep their own receipts. Its row is
--   deleted when it is done.
-- * The customer door takes customer.sales: a person reads their sales
--   with the business (of no area, even when the business blocked them).
-- * bills.purchase_id: the linked buyer's purchase order a bill was
--   raised for (the seller's link_orders.source_id), mirrored with it.
-- * Indexes for reading one customer's sales.
-- +goose Up
ALTER TABLE storefront_orders ADD CONSTRAINT storefront_orders_tenant_id_id_key UNIQUE (tenant_id, id);
ALTER TABLE customer_invoices ADD COLUMN order_id uuid;
ALTER TABLE customer_invoices ADD CONSTRAINT customer_invoices_order_fkey FOREIGN KEY (tenant_id, order_id) REFERENCES storefront_orders (tenant_id, id);
CREATE INDEX customer_invoices_order ON customer_invoices (tenant_id, order_id) WHERE order_id IS NOT NULL;
CREATE UNIQUE INDEX customer_invoices_order_live ON customer_invoices (tenant_id, order_id) WHERE order_id IS NOT NULL AND voided_at IS NULL;

-- A linked buyer's bill names the purchase order it was raised for, as
-- the seller's link_orders.invoice_id does (mirrored with the bill), so
-- the buyer's sale groups them from its own rows.
ALTER TABLE bills ADD COLUMN purchase_id uuid;
CREATE INDEX bills_purchase ON bills (tenant_id, purchase_id) WHERE purchase_id IS NOT NULL;
UPDATE bills b SET purchase_id = lo.source_id FROM link_orders lo
 WHERE lo.link_id = b.link_id AND lo.invoice_id = b.source_id AND lo.buyer_tenant = b.tenant_id;

CREATE INDEX storefront_orders_subject ON storefront_orders (tenant_id, subject_id, created_at DESC);
CREATE INDEX link_orders_invoice ON link_orders (tenant_id, invoice_id) WHERE invoice_id IS NOT NULL;
CREATE INDEX purchase_orders_link ON purchase_orders (tenant_id, link_id, created_at) WHERE link_id IS NOT NULL;

CREATE TABLE storefront_order_steps (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  order_id   uuid NOT NULL REFERENCES storefront_orders(id) ON DELETE CASCADE,
  status     text NOT NULL CHECK (length(status) BETWEEN 1 AND 40),
  at         timestamptz NOT NULL,
  by         text CHECK (length(by) <= 200),
  -- filled: a step filled once from what the order kept (its time may be
  -- that of the order's last change).
  filled     boolean NOT NULL DEFAULT false
);
CREATE INDEX storefront_order_steps_order ON storefront_order_steps (tenant_id, order_id, at);
ALTER TABLE storefront_order_steps ENABLE ROW LEVEL SECURITY;
ALTER TABLE storefront_order_steps FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON storefront_order_steps TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON storefront_order_steps FOR INSERT TO taskiem_dispatch WITH CHECK (true);
GRANT SELECT ON storefront_order_steps TO taskiem_app;
GRANT INSERT ON storefront_order_steps TO taskiem_dispatch;

-- Each status an order takes, as it takes it (whoever changes it: the
-- business, the customer through the door, a sweep).
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_step() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'INSERT' OR NEW.status IS DISTINCT FROM OLD.status THEN
    INSERT INTO storefront_order_steps (tenant_id, order_id, status, at, by)
    VALUES (NEW.tenant_id, NEW.id, NEW.status, clock_timestamp(),
      CASE WHEN NEW.status IN ('accepted', 'declined') AND NEW.decided_by IS NOT NULL THEN left(NEW.decided_by, 200)
           WHEN COALESCE(current_setting('app.person_scope', true), '') <> '' THEN 'customer' END);
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_step() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_step() FROM PUBLIC;
CREATE TRIGGER storefront_order_step AFTER INSERT OR UPDATE OF status ON storefront_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_order_step();

-- Filled once from what the orders keep.
INSERT INTO storefront_order_steps (tenant_id, order_id, status, at, by, filled)
SELECT DISTINCT ON (x.order_id, x.status) x.tenant_id, x.order_id, x.status, x.at, x.by, true FROM (
  SELECT o.tenant_id, o.id AS order_id, 'received' AS status, o.created_at AS at, NULL::text AS by, 1 AS n FROM storefront_orders o
  UNION ALL
  SELECT o.tenant_id, o.id, CASE WHEN o.status = 'declined' THEN 'declined' ELSE 'accepted' END, o.decided_at, left(o.decided_by, 200), 2
    FROM storefront_orders o WHERE o.decided_at IS NOT NULL
     -- A cancellation keeps its time there too: whether it was accepted
     -- first is not known.
     AND o.status NOT IN ('cancelled', 'expired', 'refund_due', 'refunded')
  UNION ALL
  SELECT o.tenant_id, o.id, 'paid', o.paid_at, NULL, 3 FROM storefront_orders o WHERE o.paid_at IS NOT NULL
  UNION ALL
  SELECT l.tenant_id, l.order_id, 'ready', l.ready_at, NULL, 4 FROM link_orders l WHERE l.ready_at IS NOT NULL
  UNION ALL
  SELECT l.tenant_id, l.order_id, 'on_the_way', l.picked_up_at, NULL, 5 FROM link_orders l WHERE l.picked_up_at IS NOT NULL
  UNION ALL
  SELECT l.tenant_id, l.order_id, 'arrived', l.arrived_at, NULL, 6 FROM link_orders l WHERE l.arrived_at IS NOT NULL
  UNION ALL
  SELECT l.tenant_id, l.order_id, 'delivered', l.delivered_at, NULL, 7 FROM link_orders l WHERE l.delivered_at IS NOT NULL
  UNION ALL
  SELECT o.tenant_id, o.id, 'completed', o.completed_at, NULL, 8 FROM storefront_orders o WHERE o.completed_at IS NOT NULL
  UNION ALL
  SELECT o.tenant_id, o.id, 'refunded', o.refunded_at, NULL, 9 FROM storefront_orders o WHERE o.refunded_at IS NOT NULL
  UNION ALL
  -- The status it is in now, at its last change, when none of the above is it.
  SELECT o.tenant_id, o.id, o.status, COALESCE(o.changed_at, o.updated_at), NULL, 10 FROM storefront_orders o
   WHERE o.status NOT IN ('received', 'accepted', 'declined', 'paid', 'completed', 'refunded')
) x ORDER BY x.order_id, x.status, x.n;

-- The businesses whose payments were counted before receipts were issued.
CREATE TABLE receipt_backfill_due (
  tenant_id  uuid PRIMARY KEY REFERENCES tenants(id),
  before     timestamptz NOT NULL,
  tries      int NOT NULL DEFAULT 0
);
ALTER TABLE receipt_backfill_due ENABLE ROW LEVEL SECURITY;
ALTER TABLE receipt_backfill_due FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON receipt_backfill_due TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON receipt_backfill_due FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT, UPDATE (tries), DELETE ON receipt_backfill_due TO taskiem_app;
GRANT SELECT (tenant_id) ON receipt_backfill_due TO taskiem_dispatch;

INSERT INTO receipt_backfill_due (tenant_id, before)
SELECT DISTINCT x.tenant_id, now() FROM (
  SELECT p.tenant_id FROM customer_invoice_payments p
   WHERE p.undoes IS NULL
     AND NOT EXISTS (SELECT 1 FROM school_term_invoices s WHERE s.invoice_id = p.invoice_id)
     AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.part_id = p.id)
  UNION
  SELECT p.tenant_id FROM storefront_order_payments p
   WHERE p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.part_id = p.id)
  UNION
  SELECT o.tenant_id FROM storefront_orders o
   WHERE o.paid_at IS NOT NULL
     AND NOT EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.order_id = o.id)
     AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.order_id = o.id)
) x;

-- The businesses with receipts still to issue for earlier payments: their
-- ids only, for the sweep.
-- +goose StatementBegin
CREATE FUNCTION taskiem_receipt_backfill_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id FROM receipt_backfill_due d LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_receipt_backfill_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_receipt_backfill_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_receipt_backfill_due(int) TO taskiem_app;

-- The customer door, as 01495's, with customer.sales.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_enter(p_person uuid, p_tenant uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_area text[];
  v_thread boolean;
  v_blocked boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'the customer door is for the person signed in' USING ERRCODE = '42501';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant AND status = 'active' AND kind = 'business') THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  v_area := CASE p_action
    WHEN 'customer.start' THEN ARRAY['orders']
    WHEN 'customer.chat' THEN ARRAY['orders']
    WHEN 'customer.block' THEN ARRAY[]::text[]
    WHEN 'customer.shop' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.book' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.order' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.booking' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.pay' THEN ARRAY['orders']
    WHEN 'customer.orders' THEN ARRAY['orders']
    -- Customers' tools (made tools T5): workflows, of no area.
    WHEN 'customer.tools' THEN ARRAY[]::text[]
    WHEN 'customer.tool' THEN ARRAY[]::text[]
    WHEN 'customer.answer' THEN ARRAY[]::text[]
    -- A look from Discover (01493): an item's page, a service's free times.
    WHEN 'customer.look' THEN ARRAY['storefront']
    -- Rating an order or a booking (01495).
    WHEN 'customer.rate' THEN ARRAY[]::text[]
    -- A person's sales with the business (01498): their orders and
    -- invoices, payments, receipts and credit notes, read only.
    WHEN 'customer.sales' THEN ARRAY[]::text[]
  END;
  IF v_area IS NULL THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, blocked_at IS NOT NULL INTO v_thread, v_blocked FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF COALESCE(v_blocked, false) AND p_action NOT IN ('customer.block', 'customer.look', 'customer.rate', 'customer.sales') THEN
    RAISE EXCEPTION 'the business does not take messages from this customer' USING ERRCODE = '42501', HINT = 'blocked';
  END IF;
  IF p_action = 'customer.look' THEN
    -- A look from Discover (01493), with or without a conversation: while
    -- the business's listing may be shown, and never by a person who
    -- reported it (their reports' keyed digest, given by the caller as
    -- the market's definers take it). Read only, and not written to the
    -- chain: who looked is kept nowhere.
    IF NOT (p_detail ? 'reporter') THEN
      RAISE EXCEPTION 'a look names its reporter digest' USING ERRCODE = '22023';
    END IF;
    IF NOT (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant) AND taskiem_discover_open(p_tenant))
       OR EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.site_id = p_tenant
                   AND r.ip_hash = decode(p_detail ->> 'reporter', 'hex')) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF NOT COALESCE(v_thread, false) THEN
    IF p_action <> 'customer.start' THEN
      RAISE EXCEPTION 'no conversation with the business' USING ERRCODE = 'P0002';
    END IF;
    -- Opening one: from its published shop, its live chat link (the
    -- code's keyed hash, checked here, never a word from the caller), an
    -- order the person placed with it (in the app, or a confirmed one
    -- found by their phone), or its listing in Discover.
    IF NOT (EXISTS (SELECT 1 FROM storefronts WHERE tenant_id = p_tenant AND status = 'published')
        OR EXISTS (SELECT 1 FROM customer_chat_codes c WHERE c.tenant_id = p_tenant AND c.replaced_at IS NULL
                    AND p_detail ? 'code_hash' AND c.code_hash = decode(p_detail ->> 'code_hash', 'hex'))
        OR EXISTS (SELECT 1 FROM storefront_orders WHERE tenant_id = p_tenant AND person_id = p_person)
        -- Listed in Discover with its Chat button (00461): the public may
        -- start a chat from its listing, while the listing may be shown.
        OR (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant AND d.can_chat) AND taskiem_discover_open(p_tenant))
        -- A confirmed storefront order of theirs with it, found through the
        -- phone index by their own verified phone (stage 2's "theirs":
        -- made after the phone was verified, or confirmed with "These are
        -- mine"). The caller gives only the narrowed index key; the hash is
        -- made here from the person's phone, so a wrong key finds nothing.
        OR (p_detail ? 'index_key' AND EXISTS (SELECT 1 FROM taskiem_customer_phone_orders(p_person, decode(p_detail ->> 'index_key', 'hex'), p_tenant, 1)))) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(v_area) a(area)
      JOIN business_areas b ON b.tenant_id = p_tenant AND b.area = a.area AND NOT b.enabled) THEN
    RAISE EXCEPTION 'the business has turned this off' USING ERRCODE = '55000', HINT = 'area_off';
  END IF;
  -- The person's first chat with the business: a sign-up code it owes for
  -- (an account made through its link) is charged now, once. Rolled back
  -- with the start if the start fails.
  IF p_action = 'customer.start' AND NOT COALESCE(v_thread, false) THEN
    PERFORM taskiem_customer_signup_charge(p_person, p_tenant);
  END IF;
  PERFORM set_config('app.tenant_scope', '{' || p_tenant::text || '}', true);
  -- Reading an answer of one's own run is asked again and again: checked,
  -- not written to the chain (its start was).
  -- Nor is reading a rating to show or change it (customer.rate with
  -- read): only giving or changing one is.
  IF p_action NOT IN ('customer.answer', 'customer.look')
     AND NOT (p_action = 'customer.rate' AND COALESCE(p_detail ->> 'read', '') = 'true') THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
-- The customer door as 01495 left it.
CREATE OR REPLACE FUNCTION taskiem_customer_enter(p_person uuid, p_tenant uuid, p_action text, p_detail jsonb)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_area text[];
  v_thread boolean;
  v_blocked boolean;
BEGIN
  IF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'the customer door is for the person signed in' USING ERRCODE = '42501';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant AND status = 'active' AND kind = 'business') THEN
    RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
  END IF;
  v_area := CASE p_action
    WHEN 'customer.start' THEN ARRAY['orders']
    WHEN 'customer.chat' THEN ARRAY['orders']
    WHEN 'customer.block' THEN ARRAY[]::text[]
    WHEN 'customer.shop' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.book' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.order' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.booking' THEN ARRAY['storefront', 'orders']
    WHEN 'customer.pay' THEN ARRAY['orders']
    WHEN 'customer.orders' THEN ARRAY['orders']
    -- Customers' tools (made tools T5): workflows, of no area.
    WHEN 'customer.tools' THEN ARRAY[]::text[]
    WHEN 'customer.tool' THEN ARRAY[]::text[]
    WHEN 'customer.answer' THEN ARRAY[]::text[]
    -- A look from Discover (01493): an item's page, a service's free times.
    WHEN 'customer.look' THEN ARRAY['storefront']
    -- Rating an order or a booking (01495).
    WHEN 'customer.rate' THEN ARRAY[]::text[]
  END;
  IF v_area IS NULL THEN
    RAISE EXCEPTION 'the customer door has no action %', p_action USING ERRCODE = '22023';
  END IF;
  SELECT true, blocked_at IS NOT NULL INTO v_thread, v_blocked FROM customer_conversations
   WHERE tenant_id = p_tenant AND person_id = p_person AND line = 'app';
  IF COALESCE(v_blocked, false) AND p_action NOT IN ('customer.block', 'customer.look', 'customer.rate') THEN
    RAISE EXCEPTION 'the business does not take messages from this customer' USING ERRCODE = '42501', HINT = 'blocked';
  END IF;
  IF p_action = 'customer.look' THEN
    -- A look from Discover (01493), with or without a conversation: while
    -- the business's listing may be shown, and never by a person who
    -- reported it (their reports' keyed digest, given by the caller as
    -- the market's definers take it). Read only, and not written to the
    -- chain: who looked is kept nowhere.
    IF NOT (p_detail ? 'reporter') THEN
      RAISE EXCEPTION 'a look names its reporter digest' USING ERRCODE = '22023';
    END IF;
    IF NOT (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant) AND taskiem_discover_open(p_tenant))
       OR EXISTS (SELECT 1 FROM page_reports r WHERE r.kind = 'discover' AND r.site_id = p_tenant
                   AND r.ip_hash = decode(p_detail ->> 'reporter', 'hex')) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  ELSIF NOT COALESCE(v_thread, false) THEN
    IF p_action <> 'customer.start' THEN
      RAISE EXCEPTION 'no conversation with the business' USING ERRCODE = 'P0002';
    END IF;
    -- Opening one: from its published shop, its live chat link (the
    -- code's keyed hash, checked here, never a word from the caller), an
    -- order the person placed with it (in the app, or a confirmed one
    -- found by their phone), or its listing in Discover.
    IF NOT (EXISTS (SELECT 1 FROM storefronts WHERE tenant_id = p_tenant AND status = 'published')
        OR EXISTS (SELECT 1 FROM customer_chat_codes c WHERE c.tenant_id = p_tenant AND c.replaced_at IS NULL
                    AND p_detail ? 'code_hash' AND c.code_hash = decode(p_detail ->> 'code_hash', 'hex'))
        OR EXISTS (SELECT 1 FROM storefront_orders WHERE tenant_id = p_tenant AND person_id = p_person)
        -- Listed in Discover with its Chat button (00461): the public may
        -- start a chat from its listing, while the listing may be shown.
        OR (EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = p_tenant AND d.can_chat) AND taskiem_discover_open(p_tenant))
        -- A confirmed storefront order of theirs with it, found through the
        -- phone index by their own verified phone (stage 2's "theirs":
        -- made after the phone was verified, or confirmed with "These are
        -- mine"). The caller gives only the narrowed index key; the hash is
        -- made here from the person's phone, so a wrong key finds nothing.
        OR (p_detail ? 'index_key' AND EXISTS (SELECT 1 FROM taskiem_customer_phone_orders(p_person, decode(p_detail ->> 'index_key', 'hex'), p_tenant, 1)))) THEN
      RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002';
    END IF;
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(v_area) a(area)
      JOIN business_areas b ON b.tenant_id = p_tenant AND b.area = a.area AND NOT b.enabled) THEN
    RAISE EXCEPTION 'the business has turned this off' USING ERRCODE = '55000', HINT = 'area_off';
  END IF;
  -- The person's first chat with the business: a sign-up code it owes for
  -- (an account made through its link) is charged now, once. Rolled back
  -- with the start if the start fails.
  IF p_action = 'customer.start' AND NOT COALESCE(v_thread, false) THEN
    PERFORM taskiem_customer_signup_charge(p_person, p_tenant);
  END IF;
  PERFORM set_config('app.tenant_scope', '{' || p_tenant::text || '}', true);
  -- Reading an answer of one's own run is asked again and again: checked,
  -- not written to the chain (its start was).
  -- Nor is reading a rating to show or change it (customer.rate with
  -- read): only giving or changing one is.
  IF p_action NOT IN ('customer.answer', 'customer.look')
     AND NOT (p_action = 'customer.rate' AND COALESCE(p_detail ->> 'read', '') = 'true') THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd

DROP FUNCTION taskiem_receipt_backfill_due(int);
DROP TABLE receipt_backfill_due;
DROP TRIGGER storefront_order_step ON storefront_orders;
DROP FUNCTION taskiem_order_step();
DROP TABLE storefront_order_steps;
DROP INDEX bills_purchase;
ALTER TABLE bills DROP COLUMN purchase_id;
DROP INDEX purchase_orders_link;
DROP INDEX link_orders_invoice;
DROP INDEX storefront_orders_subject;
DROP INDEX customer_invoices_order_live;
DROP INDEX customer_invoices_order;
ALTER TABLE customer_invoices DROP CONSTRAINT customer_invoices_order_fkey;
ALTER TABLE customer_invoices DROP COLUMN order_id;
ALTER TABLE storefront_orders DROP CONSTRAINT storefront_orders_tenant_id_id_key;
