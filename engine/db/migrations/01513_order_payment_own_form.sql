-- An order's status page reads how its own form takes payment (a customer
-- left on "We are preparing your payment" for good, 16 December 2026).
--
-- taskiem_public_order_payment found the order's form by its kind, so a
-- business with two order forms (a Food front makes one of its own) gave
-- two rows, and the page read whichever came first: a card form's when
-- the order's own took transfers, so it waited for a card page that never
-- came. It now reads the form the order came from (its action_id), as
-- the payment link does (engine/storefront/orders.go PaymentLink), or,
-- naming none, its kind's built-in form; a chat order reads none.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_order_payment(p_reference text, p_status_hash bytea)
RETURNS TABLE (status text, amount_kobo bigint, account_number text, bank_name text, account_name text, expires_at timestamptz, on_late text,
               on_wrong_amount text, waiting boolean, issued_last_hour int, issued int, card boolean, held_until timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH ord AS (
    SELECT o.id, o.kind, o.expires_at, COALESCE(a.options->>'connection', '') AS connection FROM storefront_orders o
      JOIN tenants t ON t.id = o.tenant_id AND t.status = 'active'
      LEFT JOIN storefront_actions a ON a.storefront_id = o.storefront_id
       AND (a.id = o.action_id OR (o.action_id IS NULL AND a.kind = o.kind AND a.builtin))
     WHERE o.reference = p_reference AND o.status_hash = p_status_hash
  )
  SELECT a.status, a.amount_kobo, a.account_number, a.bank_name, a.account_name, a.expires_at, a.on_late, a.on_wrong_amount,
         EXISTS (SELECT 1 FROM customer_invoice_requests r WHERE r.order_id = ord.id AND r.kind = 'transfer'),
         (SELECT count(*)::int FROM customer_invoice_accounts c WHERE c.order_id = ord.id AND c.kind = 'transfer' AND c.created_at > now() - interval '1 hour'),
         (SELECT count(*)::int FROM customer_invoice_accounts c WHERE c.order_id = ord.id AND c.kind = 'transfer'),
         ord.kind <> 'chat' AND (ord.connection NOT LIKE '%/%' OR ord.connection LIKE 'paystack/%'), ord.expires_at
    FROM ord
    LEFT JOIN LATERAL (SELECT * FROM customer_invoice_accounts a WHERE a.order_id = ord.id AND a.kind = 'transfer' ORDER BY a.seq DESC LIMIT 1) a ON true
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_order_payment(p_reference text, p_status_hash bytea)
RETURNS TABLE (status text, amount_kobo bigint, account_number text, bank_name text, account_name text, expires_at timestamptz, on_late text,
               on_wrong_amount text, waiting boolean, issued_last_hour int, issued int, card boolean, held_until timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH ord AS (
    SELECT o.id, o.kind, o.expires_at, COALESCE(a.options->>'connection', '') AS connection FROM storefront_orders o
      JOIN tenants t ON t.id = o.tenant_id AND t.status = 'active'
      LEFT JOIN storefront_actions a ON a.storefront_id = o.storefront_id AND a.kind = o.kind
     WHERE o.reference = p_reference AND o.status_hash = p_status_hash
  )
  SELECT a.status, a.amount_kobo, a.account_number, a.bank_name, a.account_name, a.expires_at, a.on_late, a.on_wrong_amount,
         EXISTS (SELECT 1 FROM customer_invoice_requests r WHERE r.order_id = ord.id AND r.kind = 'transfer'),
         (SELECT count(*)::int FROM customer_invoice_accounts c WHERE c.order_id = ord.id AND c.kind = 'transfer' AND c.created_at > now() - interval '1 hour'),
         (SELECT count(*)::int FROM customer_invoice_accounts c WHERE c.order_id = ord.id AND c.kind = 'transfer'),
         ord.kind <> 'chat' AND (ord.connection NOT LIKE '%/%' OR ord.connection LIKE 'paystack/%'), ord.expires_at
    FROM ord
    LEFT JOIN LATERAL (SELECT * FROM customer_invoice_accounts a WHERE a.order_id = ord.id AND a.kind = 'transfer' ORDER BY a.seq DESC LIMIT 1) a ON true
$$;
-- +goose StatementEnd
