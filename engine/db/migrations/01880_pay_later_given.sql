-- Pay later is something the seller gives (docs/spec/business-links.md,
-- §16.11, the third step).
--
-- A linked business pays for an order as soon as the seller accepts it,
-- unless the seller lets it pay later: up to a limit, or with no limit, and
-- one of the two has to be chosen (pay_later, credit_limit_kobo, no_limit).
-- Neither chosen, it still pays later as it did, and its orders wait for
-- the seller. One switch accepts every order by itself, those within the
-- limit too; the switch a business had of its own (auto_accept) works on
-- until auto_accept_until, and its seller is told before.
--
-- The buyer's mirror of its terms (supplier_terms) is there exactly when it
-- may pay later.
--
-- +goose Up
ALTER TABLE trade_settings
  ADD COLUMN pay_later         boolean NOT NULL DEFAULT false,
  ADD COLUMN no_limit          boolean NOT NULL DEFAULT false,
  ADD COLUMN auto_accept_until timestamptz,
  ADD CONSTRAINT trade_settings_one_limit CHECK (NOT no_limit OR credit_limit_kobo IS NULL);

-- What came off a bill for what did not come, before it was paid, and when;
-- and when what was paid of it came back.
ALTER TABLE bills
  ADD COLUMN off_kobo bigint NOT NULL DEFAULT 0 CHECK (off_kobo >= 0),
  ADD COLUMN off_at   timestamptz,
  ADD COLUMN back_at  timestamptz,
  ADD COLUMN back_by_hand boolean NOT NULL DEFAULT false;

-- billed is how many of each line the order's invoice charged, in the
-- lines' order: what did not come is counted from it, whatever is said later
-- of when invoices are raised. Null on one invoiced before.
ALTER TABLE link_orders
  ADD COLUMN missing_off_kobo bigint NOT NULL DEFAULT 0 CHECK (missing_off_kobo >= 0),
  ADD COLUMN missing_off_at   timestamptz,
  ADD COLUMN billed           jsonb;

ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund', 'accept', 'switch'));

-- Businesses already buying on credit keep it, as it is: those with terms, a
-- limit or their orders accepted by themselves, those with an order that was
-- not paid as it was accepted, and those with an invoice open. Row-level
-- security is forced on the schema's owner too, who runs this: lifted for it
-- for these statements only (the application's role is unaffected).
ALTER TABLE trade_settings NO FORCE ROW LEVEL SECURITY;
ALTER TABLE supplier_terms NO FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders NO FORCE ROW LEVEL SECURITY;
ALTER TABLE storefront_orders NO FORCE ROW LEVEL SECURITY;
ALTER TABLE customer_invoices NO FORCE ROW LEVEL SECURITY;
ALTER TABLE business_links NO FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders_due NO FORCE ROW LEVEL SECURITY;

-- (One to be paid now was invoiced whole, as it was accepted.)
UPDATE link_orders SET billed = (SELECT jsonb_agg((l.x->>'quantity')::bigint ORDER BY l.n) FROM jsonb_array_elements(lines) WITH ORDINALITY AS l(x, n))
 WHERE pay = 'now' AND invoice_id IS NOT NULL AND delivery_id IS NULL AND jsonb_typeof(lines) = 'array';

UPDATE trade_settings SET pay_later = true WHERE terms_days IS NOT NULL OR credit_limit_kobo IS NOT NULL OR auto_accept;
INSERT INTO trade_settings (tenant_id, link_id, invoice_at, auto_accept, updated_by, pay_later)
  SELECT DISTINCT tenant_id, link_id, 'delivered', false, 'system:migration', true FROM (
    SELECT o.tenant_id, o.link_id FROM link_orders o JOIN storefront_orders s ON s.id = o.order_id
     WHERE o.pay IS DISTINCT FROM 'now' AND o.delivery_id IS NULL AND s.status NOT IN ('proposed', 'received', 'changed', 'declined', 'cancelled', 'expired')
    UNION
    SELECT i.tenant_id, l.id FROM customer_invoices i JOIN business_links l
        ON i.customer_key IN ('link:' || l.a_tenant::text, 'link:' || l.b_tenant::text) AND i.tenant_id IN (l.a_tenant, l.b_tenant)
     WHERE i.customer_key LIKE 'link:%' AND i.status IN ('sent', 'part_paid', 'overdue')
  ) x
  ON CONFLICT (tenant_id, link_id) DO UPDATE SET pay_later = true;
UPDATE trade_settings SET auto_accept_until = now() + interval '7 days' WHERE auto_accept;

INSERT INTO supplier_terms (tenant_id, link_id, terms_days, credit_limit_kobo)
  SELECT CASE WHEN l.a_tenant = t.tenant_id THEN l.b_tenant ELSE l.a_tenant END, t.link_id, t.terms_days, t.credit_limit_kobo
    FROM trade_settings t JOIN business_links l ON l.id = t.link_id WHERE t.pay_later AND l.status = 'active'
  ON CONFLICT (tenant_id, link_id) DO NOTHING;
-- Their sellers are told of the one switch, once (the worker, kind switch).
INSERT INTO link_orders_due (tenant_id, kind, object_id) SELECT DISTINCT tenant_id, 'switch', tenant_id FROM trade_settings WHERE auto_accept
  ON CONFLICT DO NOTHING;

ALTER TABLE trade_settings FORCE ROW LEVEL SECURITY;
ALTER TABLE supplier_terms FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders FORCE ROW LEVEL SECURITY;
ALTER TABLE storefront_orders FORCE ROW LEVEL SECURITY;
ALTER TABLE customer_invoices FORCE ROW LEVEL SECURITY;
ALTER TABLE business_links FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders_due FORCE ROW LEVEL SECURITY;

-- +goose Down
ALTER TABLE link_orders_due NO FORCE ROW LEVEL SECURITY;
DELETE FROM link_orders_due WHERE kind = 'switch';
ALTER TABLE link_orders_due FORCE ROW LEVEL SECURITY;
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund', 'accept'));
ALTER TABLE link_orders DROP COLUMN billed, DROP COLUMN missing_off_at, DROP COLUMN missing_off_kobo;
ALTER TABLE bills DROP COLUMN back_at, DROP COLUMN back_by_hand, DROP COLUMN off_at, DROP COLUMN off_kobo;
ALTER TABLE trade_settings DROP CONSTRAINT trade_settings_one_limit, DROP COLUMN auto_accept_until, DROP COLUMN no_limit, DROP COLUMN pay_later;
