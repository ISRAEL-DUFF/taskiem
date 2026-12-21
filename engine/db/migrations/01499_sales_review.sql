-- Sales between two parties, after review (docs/spec/invoices-and-money-log.md
-- §6.7, §6.8):
--
-- * customer_invoice_accounts.closed_by takes invoiced: an order's account
--   number closed because the order was invoiced (its invoice is paid
--   instead; "Invoice this order", or a linked order's invoice).
-- * bill_payments.close_transfer: Pay from wallet asked for the bill's
--   open account number (the seller's) to be closed once the payment is
--   paid, never before; transfer_closed_at: done (the api's bill payments
--   tick, or at once wallet to wallet; tried for a week). A payment that
--   fails or is rejected leaves the number open.
-- * customer_receipts and customer_credit_notes: tell_tries and tell_after,
--   how often telling the chats of one failed and when it is tried again
--   (backing off; given up after ten tries, with an error logged), so one
--   that cannot be told never holds the others back; tell_claimed_until,
--   the lease of the server telling it, so two servers never send one
--   twice (taken in the claiming UPDATE; cleared once told; taken again
--   once it has run out).
-- * A receipt for a past payment, numbered after a live receipt of the
--   same business was issued, takes its own clearly marked series,
--   RCT-YYYY-Pnnnn (the counter's series RCP), so past and live receipts
--   never interleave out of order.
-- * taskiem_receipt_backfill_due: businesses still under twenty tries,
--   fewest tries first, so one that keeps failing never starves the rest.
-- * link_orders' ready, picked up, arrived and delivered times write the
--   order's steps as they are set (01498 filled them once).
-- * The customer door does not write the sales menu's summary to the
--   chain (customer.sales with summary).
-- +goose Up
ALTER TABLE customer_invoice_accounts DROP CONSTRAINT customer_invoice_accounts_closed_by_check;
ALTER TABLE customer_invoice_accounts ADD CONSTRAINT customer_invoice_accounts_closed_by_check CHECK (closed_by IN ('wallet', 'paid', 'invoiced'));

ALTER TABLE bill_payments ADD COLUMN close_transfer boolean NOT NULL DEFAULT false;
ALTER TABLE bill_payments ADD COLUMN transfer_closed_at timestamptz;
CREATE INDEX bill_payments_close_transfer ON bill_payments (tenant_id) WHERE close_transfer AND transfer_closed_at IS NULL AND status = 'paid';
GRANT SELECT (close_transfer, transfer_closed_at) ON bill_payments TO taskiem_dispatch;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_bill_payments_tenants() RETURNS SETOF uuid
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT p.tenant_id FROM bill_payments p
   WHERE p.status = 'pending'
      OR (p.status = 'paid' AND p.paired_at IS NULL AND p.alerted_at IS NULL AND p.sent_at IS NOT NULL AND p.sent_at < now() - interval '3 days')
      OR (p.status = 'paid' AND p.close_transfer AND p.transfer_closed_at IS NULL AND p.sent_at > now() - interval '7 days')
$$;
-- +goose StatementEnd

ALTER TABLE customer_receipts ADD COLUMN tell_tries int NOT NULL DEFAULT 0;
ALTER TABLE customer_receipts ADD COLUMN tell_after timestamptz;
ALTER TABLE customer_receipts ADD COLUMN tell_claimed_until timestamptz;
ALTER TABLE customer_credit_notes ADD COLUMN tell_tries int NOT NULL DEFAULT 0;
ALTER TABLE customer_credit_notes ADD COLUMN tell_after timestamptz;
ALTER TABLE customer_credit_notes ADD COLUMN tell_claimed_until timestamptz;
GRANT UPDATE (tell_tries, tell_after, tell_claimed_until) ON customer_receipts TO taskiem_app;
GRANT UPDATE (tell_tries, tell_after, tell_claimed_until) ON customer_credit_notes TO taskiem_app;
GRANT SELECT (tell_tries, tell_after, tell_claimed_until) ON customer_receipts TO taskiem_dispatch;
GRANT SELECT (tell_tries, tell_after, tell_claimed_until) ON customer_credit_notes TO taskiem_dispatch;

-- The businesses with a receipt or credit note to tell now: not one given
-- up on, backing off, or being told by another server.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_docs_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM (
    SELECT r.tenant_id FROM customer_receipts r WHERE (r.told_at IS NULL OR (r.voided_at IS NOT NULL AND r.void_told_at IS NULL))
       AND r.tell_tries < 10 AND (r.tell_after IS NULL OR r.tell_after <= now())
       AND (r.tell_claimed_until IS NULL OR r.tell_claimed_until <= now())
    UNION
    SELECT c.tenant_id FROM customer_credit_notes c WHERE c.told_at IS NULL
       AND c.tell_tries < 10 AND (c.tell_after IS NULL OR c.tell_after <= now())
       AND (c.tell_claimed_until IS NULL OR c.tell_claimed_until <= now())
  ) d
  LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd

ALTER TABLE customer_doc_counters DROP CONSTRAINT customer_doc_counters_series_check;
ALTER TABLE customer_doc_counters ADD CONSTRAINT customer_doc_counters_series_check CHECK (series IN ('RCT', 'CRN', 'RCP'));
ALTER TABLE customer_receipts DROP CONSTRAINT customer_receipts_number_check;
ALTER TABLE customer_receipts ADD CONSTRAINT customer_receipts_number_check CHECK (number ~ '^RCT-[0-9]{4}-P?[0-9]{4,}$');

GRANT SELECT (tries) ON receipt_backfill_due TO taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_receipt_backfill_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id FROM receipt_backfill_due d WHERE d.tries < 20
   ORDER BY d.tries, d.tenant_id LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd

-- A linked order's ready, picked up, arrived and delivered times, as they
-- are set: its steps (01498's fill wrote those set before).
-- +goose StatementBegin
CREATE FUNCTION taskiem_link_order_step() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.ready_at IS NOT NULL AND (TG_OP = 'INSERT' OR OLD.ready_at IS NULL) THEN
    INSERT INTO storefront_order_steps (tenant_id, order_id, status, at) VALUES (NEW.tenant_id, NEW.order_id, 'ready', NEW.ready_at);
  END IF;
  IF NEW.picked_up_at IS NOT NULL AND (TG_OP = 'INSERT' OR OLD.picked_up_at IS NULL) THEN
    INSERT INTO storefront_order_steps (tenant_id, order_id, status, at) VALUES (NEW.tenant_id, NEW.order_id, 'on_the_way', NEW.picked_up_at);
  END IF;
  IF NEW.arrived_at IS NOT NULL AND (TG_OP = 'INSERT' OR OLD.arrived_at IS NULL) THEN
    INSERT INTO storefront_order_steps (tenant_id, order_id, status, at) VALUES (NEW.tenant_id, NEW.order_id, 'arrived', NEW.arrived_at);
  END IF;
  IF NEW.delivered_at IS NOT NULL AND (TG_OP = 'INSERT' OR OLD.delivered_at IS NULL) THEN
    INSERT INTO storefront_order_steps (tenant_id, order_id, status, at) VALUES (NEW.tenant_id, NEW.order_id, 'delivered', NEW.delivered_at);
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_link_order_step() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_link_order_step() FROM PUBLIC;
CREATE TRIGGER link_order_step AFTER INSERT OR UPDATE OF ready_at, picked_up_at, arrived_at, delivered_at ON link_orders
  FOR EACH ROW EXECUTE FUNCTION taskiem_link_order_step();

-- The customer door, as 01498's, but the sales menu's summary is not
-- written to the chain.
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
     AND NOT (p_action = 'customer.rate' AND COALESCE(p_detail ->> 'read', '') = 'true')
     -- Nor is the sales menu's summary (customer.sales with summary),
     -- read each time the chat opens: the list, a sale and its papers are.
     AND NOT (p_action = 'customer.sales' AND COALESCE(p_detail ->> 'summary', '') = 'true') THEN
    PERFORM taskiem_audit_append(p_tenant, 'person', p_person::text, p_action, p_person::text,
      (CASE WHEN jsonb_typeof(p_detail) = 'object' THEN p_detail - 'code_hash' - 'index_key' ELSE COALESCE(p_detail, '{}') END) || jsonb_build_object('door', 'customer'));
  END IF;
  PERFORM set_config('app.person_business', p_tenant::text, true);
END
$$;
-- +goose StatementEnd

-- +goose Down
-- The customer door as 01498 left it.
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

DROP TRIGGER link_order_step ON link_orders;
DROP FUNCTION taskiem_link_order_step();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_receipt_backfill_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id FROM receipt_backfill_due d LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
REVOKE SELECT (tries) ON receipt_backfill_due FROM taskiem_dispatch;

ALTER TABLE customer_receipts DROP CONSTRAINT customer_receipts_number_check;
ALTER TABLE customer_receipts ADD CONSTRAINT customer_receipts_number_check CHECK (number ~ '^RCT-[0-9]{4}-[0-9]{4,}$');
ALTER TABLE customer_doc_counters DROP CONSTRAINT customer_doc_counters_series_check;
ALTER TABLE customer_doc_counters ADD CONSTRAINT customer_doc_counters_series_check CHECK (series IN ('RCT', 'CRN'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_docs_due(p_limit int)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM (
    SELECT r.tenant_id FROM customer_receipts r WHERE r.told_at IS NULL OR (r.voided_at IS NOT NULL AND r.void_told_at IS NULL)
    UNION
    SELECT c.tenant_id FROM customer_credit_notes c WHERE c.told_at IS NULL
  ) d
  LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER TABLE customer_credit_notes DROP COLUMN tell_claimed_until, DROP COLUMN tell_after, DROP COLUMN tell_tries;
ALTER TABLE customer_receipts DROP COLUMN tell_claimed_until, DROP COLUMN tell_after, DROP COLUMN tell_tries;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_bill_payments_tenants() RETURNS SETOF uuid
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT p.tenant_id FROM bill_payments p
   WHERE p.status = 'pending'
      OR (p.status = 'paid' AND p.paired_at IS NULL AND p.alerted_at IS NULL AND p.sent_at IS NOT NULL AND p.sent_at < now() - interval '3 days')
$$;
-- +goose StatementEnd
DROP INDEX bill_payments_close_transfer;
ALTER TABLE bill_payments DROP COLUMN transfer_closed_at, DROP COLUMN close_transfer;

UPDATE customer_invoice_accounts SET closed_by = 'paid' WHERE closed_by = 'invoiced';
ALTER TABLE customer_invoice_accounts DROP CONSTRAINT customer_invoice_accounts_closed_by_check;
ALTER TABLE customer_invoice_accounts ADD CONSTRAINT customer_invoice_accounts_closed_by_check CHECK (closed_by IN ('wallet', 'paid'));
