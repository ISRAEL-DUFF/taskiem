-- Pay now, for orders between linked businesses (docs/spec/business-links.md,
-- "Paying for an order now"). The buyer says how it pays when it places the
-- order: now, right after the seller accepts, or later, on the terms the
-- seller gives it (as every order was until now: null reads later).
--
-- An accepted order to be paid now waits, awaiting_payment, until pay_by; its
-- invoice, raised at acceptance, carries the same pay_by and waits too. It
-- is never counted owed: not a debt, not against a limit, no reminders. Paid,
-- the order is prepared; not paid in time, order and invoice are cancelled
-- and nobody owes anything. Money that came for an order then cancelled goes
-- back to the buyer's Taskiem wallet: a row of link_refunds, sent by the
-- worker, one per payment to give back.
--
-- +goose Up
ALTER TABLE purchase_orders
  ADD COLUMN pay          text CHECK (pay IN ('now', 'later')),
  -- The bill it is paid through (bills), the buyer's own.
  ADD COLUMN pay_bill     uuid,
  -- Mirrored from the seller: until when it can be paid; paid, and how; what
  -- goes back of a cancelled order's money (due while it is on its way, by_hand
  -- when the seller sends it itself), and when it was back.
  ADD COLUMN pay_by       timestamptz,
  ADD COLUMN pay_paid_at  timestamptz,
  ADD COLUMN pay_paid_how text CHECK (pay_paid_how IN ('wallet', 'transfer', 'other')),
  ADD COLUMN refund_status text CHECK (refund_status IN ('due', 'by_hand', 'sent')),
  ADD COLUMN refund_kobo  bigint CHECK (refund_kobo > 0),
  ADD COLUMN refunded_at  timestamptz,
  -- Sent back by the seller itself, not into the wallet.
  ADD COLUMN refund_by_hand boolean NOT NULL DEFAULT false;
ALTER TABLE purchase_orders DROP CONSTRAINT purchase_orders_seller_status_check;
ALTER TABLE purchase_orders ADD CONSTRAINT purchase_orders_seller_status_check CHECK (seller_status IN ('proposed', 'received', 'changed', 'accepted',
  'awaiting_payment', 'ready', 'dispatched', 'delivered', 'declined', 'cancelled'));

ALTER TABLE link_orders
  ADD COLUMN pay      text CHECK (pay IN ('now', 'later')),
  ADD COLUMN pay_by   timestamptz,
  ADD COLUMN paid_at  timestamptz,
  ADD COLUMN paid_how text CHECK (paid_how IN ('wallet', 'transfer', 'other')),
  -- Why a cancelled order was: its day to pay passed.
  ADD COLUMN unpaid_at timestamptz;
CREATE INDEX link_orders_pay_invoice ON link_orders (tenant_id, invoice_id) WHERE pay = 'now' AND invoice_id IS NOT NULL;

-- An account number given for an order that was cancelled is closed too.
ALTER TABLE customer_invoice_accounts DROP CONSTRAINT customer_invoice_accounts_closed_by_check;
ALTER TABLE customer_invoice_accounts ADD CONSTRAINT customer_invoice_accounts_closed_by_check CHECK (closed_by IN ('wallet', 'paid', 'invoiced', 'cancelled'));

ALTER TABLE customer_invoices ADD COLUMN pay_by timestamptz;
GRANT UPDATE (pay_by) ON customer_invoices TO taskiem_app;
ALTER TABLE bills ADD COLUMN pay_by timestamptz;

ALTER TABLE customer_invoices DROP CONSTRAINT customer_invoices_status_check;
ALTER TABLE customer_invoices ADD CONSTRAINT customer_invoices_status_check
  CHECK (status IN ('draft', 'recorded', 'sent', 'part_paid', 'paid', 'overdue', 'void', 'awaiting_payment'));

-- An invoice to be paid now is awaiting its payment until it is paid or
-- void: never sent, part paid or overdue, the statuses of a debt.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoice_status() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  paid bigint;
  n_old int;
  amended boolean := false;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF OLD.voided_at IS NOT NULL AND (NEW.voided_at IS DISTINCT FROM OLD.voided_at OR NEW.sent_at IS DISTINCT FROM OLD.sent_at
        OR NEW.lines IS DISTINCT FROM OLD.lines) THEN
      RAISE EXCEPTION 'invoice % is void', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND NEW.sent_at IS NULL THEN
      RAISE EXCEPTION 'invoice % was sent', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.recorded_at IS NOT NULL AND NEW.recorded_at IS DISTINCT FROM OLD.recorded_at THEN
      RAISE EXCEPTION 'invoice % was recorded', OLD.number USING ERRCODE = '23514';
    END IF;
    -- What was sent to the customer is not changed afterwards, but
    -- amended: lines added at the end, each a recorded amendment.
    IF OLD.sent_at IS NOT NULL AND (NEW.customer IS DISTINCT FROM OLD.customer OR NEW.currency IS DISTINCT FROM OLD.currency) THEN
      RAISE EXCEPTION 'invoice % was sent and cannot be changed; void it and send another', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND (NEW.lines IS DISTINCT FROM OLD.lines OR NEW.total_kobo IS DISTINCT FROM OLD.total_kobo) THEN
      n_old := jsonb_array_length(OLD.lines);
      IF jsonb_array_length(NEW.lines) <= n_old
         OR COALESCE((SELECT jsonb_agg(x.e ORDER BY x.i) FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i <= n_old), '[]'::jsonb) IS DISTINCT FROM OLD.lines THEN
        RAISE EXCEPTION 'invoice % was sent and cannot be changed; amend it', OLD.number USING ERRCODE = '23514';
      END IF;
      IF EXISTS (SELECT 1 FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i > n_old AND NOT EXISTS (
            SELECT 1 FROM customer_invoice_amendments a WHERE a.invoice_id = NEW.id AND a.id::text = x.e->>'amendment' AND a.line = x.e))
         OR (SELECT count(*) FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment')
            <> (SELECT count(DISTINCT e->>'amendment') FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment') THEN
        RAISE EXCEPTION 'invoice % changes only by a recorded amendment, once', OLD.number USING ERRCODE = '23514';
      END IF;
      NEW.total_kobo := (SELECT COALESCE(sum((e->>'quantity')::bigint * (e->>'unit_kobo')::bigint), 0) FROM jsonb_array_elements(NEW.lines) e);
      amended := true;
    END IF;
  END IF;
  SELECT COALESCE(sum(p.amount_kobo), 0) INTO paid FROM customer_invoice_payments p
   WHERE p.invoice_id = NEW.id AND p.undoes IS NULL
     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id);
  IF amended AND NEW.total_kobo < paid THEN
    RAISE EXCEPTION 'invoice %: the total cannot go below what was paid', OLD.number USING ERRCODE = '23514';
  END IF;
  NEW.paid_kobo := paid;
  IF paid >= NEW.total_kobo AND NEW.paid_at IS NULL THEN
    NEW.paid_at := now();
  ELSIF paid < NEW.total_kobo THEN
    NEW.paid_at := NULL;
  END IF;
  NEW.status := CASE
    WHEN NEW.voided_at IS NOT NULL THEN 'void'
    WHEN paid >= NEW.total_kobo THEN 'paid'
    WHEN NEW.sent_at IS NULL AND NEW.recorded_at IS NULL THEN 'draft'
    WHEN NEW.pay_by IS NOT NULL THEN 'awaiting_payment'
    WHEN NEW.due_on IS NOT NULL AND NEW.due_on + COALESCE(NEW.due_time, '24:00') <= (now() AT TIME ZONE 'Africa/Lagos') THEN 'overdue'
    WHEN paid > 0 THEN 'part_paid'
    WHEN NEW.sent_at IS NULL THEN 'recorded'
    ELSE 'sent' END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- Its page takes a payment as any open invoice's does.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_invoice_request(p_token_hash bytea, p_kind text, p_amount_kobo bigint)
RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  inv customer_invoices%ROWTYPE;
  due bigint;
  rid uuid;
BEGIN
  IF p_kind NOT IN ('transfer', 'link') OR p_amount_kobo < 0 THEN
    RETURN NULL;
  END IF;
  SELECT i.* INTO inv FROM customer_invoices i JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.page_token_hash = p_token_hash AND i.status IN ('recorded', 'sent', 'part_paid', 'overdue', 'awaiting_payment') FOR UPDATE OF i;
  IF NOT FOUND THEN
    RETURN NULL;
  END IF;
  due := inv.total_kobo - inv.paid_kobo;
  IF p_amount_kobo > 0 AND p_amount_kobo <> due
     AND (NOT inv.allow_part_payments OR p_amount_kobo > due OR p_amount_kobo < LEAST(100000, due)) THEN
    RETURN NULL;
  END IF;
  SELECT r.id INTO rid FROM customer_invoice_requests r WHERE r.invoice_id = inv.id AND r.kind = p_kind;
  IF rid IS NOT NULL THEN
    RETURN rid;
  END IF;
  IF (SELECT count(*) FROM customer_invoice_accounts a WHERE a.invoice_id = inv.id AND a.kind = p_kind AND a.created_at > now() - interval '1 hour') >= 5
     OR (SELECT count(*) FROM customer_invoice_accounts a WHERE a.invoice_id = inv.id AND a.kind = p_kind) >= 20 THEN
    RETURN NULL;
  END IF;
  rid := gen_random_uuid();
  INSERT INTO customer_invoice_requests (id, tenant_id, invoice_id, kind, amount_kobo) VALUES (rid, inv.tenant_id, inv.id, p_kind, p_amount_kobo);
  RETURN rid;
END
$$;
-- +goose StatementEnd

-- Money to give back to a linked buyer: what it paid for an order then
-- cancelled (cancelled), or money that came for one already cancelled
-- (late). status: due (the worker sends it: seller's wallet to buyer's),
-- short (the seller's wallet has less: short_kobo to add; tried again by
-- itself), by_hand (one side has no wallet it can go by: the seller sends it
-- back and says so), sent, or void (the payment it gave back was undone).
CREATE TABLE link_refunds (
  id           uuid PRIMARY KEY,
  tenant_id    uuid NOT NULL REFERENCES tenants(id),          -- the seller
  order_id     uuid NOT NULL REFERENCES link_orders(order_id),
  link_id      uuid NOT NULL REFERENCES business_links(id),
  buyer_tenant uuid NOT NULL REFERENCES tenants(id),
  -- The money in it gives back (money_entries), the seller's; null for a
  -- payment only recorded, with no movement in the money log (by_hand).
  entry_id     uuid,
  reason       text NOT NULL CHECK (reason IN ('cancelled', 'late')),
  amount_kobo  bigint NOT NULL CHECK (amount_kobo > 0),
  status       text NOT NULL DEFAULT 'due' CHECK (status IN ('due', 'short', 'by_hand', 'sent', 'void')),
  short_kobo   bigint CHECK (short_kobo > 0),
  payout_ref   text,
  -- When the rail was first asked: from then on it is only asked the same
  -- again, never sent another way.
  asked_at     timestamptz,
  -- Refusals (nothing moved): the next ask is a new one, under its own key.
  attempt      int NOT NULL DEFAULT 0,
  sent_at      timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (order_id, entry_id)
);
ALTER TABLE link_refunds ENABLE ROW LEVEL SECURITY;
ALTER TABLE link_refunds FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON link_refunds TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON link_refunds TO taskiem_app;
CREATE POLICY dispatch ON link_refunds FOR SELECT TO taskiem_dispatch USING (true);
-- Only what taskiem_money_entry_left reads, called from a definer.
GRANT SELECT (entry_id, reason, amount_kobo, status) ON link_refunds TO taskiem_dispatch;
CREATE INDEX link_refunds_entry ON link_refunds (entry_id);

-- Money that came for an order already cancelled is nobody else's while it
-- waits to go back: nothing of it is left to count.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_entry_left(p_entry uuid) RETURNS bigint
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) - taskiem_money_entry_reversed(e.id) - taskiem_money_entry_counted(e.id)
         - COALESCE((SELECT sum(r.amount_kobo) FROM link_refunds r WHERE r.entry_id = e.id AND r.reason = 'late' AND r.status IN ('due', 'short', 'by_hand')), 0)::bigint
    FROM money_entries e WHERE e.id = p_entry
$$;
-- +goose StatementEnd

-- unpaid: an accepted order's day to pay is over; refund: money to give back.
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust',
  'unpaid', 'refund'));

-- +goose Down
DELETE FROM link_orders_due WHERE kind IN ('unpaid', 'refund');
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust'));
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_entry_left(p_entry uuid) RETURNS bigint
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) - taskiem_money_entry_reversed(e.id) - taskiem_money_entry_counted(e.id)
    FROM money_entries e WHERE e.id = p_entry
$$;
-- +goose StatementEnd
DROP TABLE link_refunds;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_invoice_request(p_token_hash bytea, p_kind text, p_amount_kobo bigint)
RETURNS uuid
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  inv customer_invoices%ROWTYPE;
  due bigint;
  rid uuid;
BEGIN
  IF p_kind NOT IN ('transfer', 'link') OR p_amount_kobo < 0 THEN
    RETURN NULL;
  END IF;
  SELECT i.* INTO inv FROM customer_invoices i JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.page_token_hash = p_token_hash AND i.status IN ('recorded', 'sent', 'part_paid', 'overdue') FOR UPDATE OF i;
  IF NOT FOUND THEN
    RETURN NULL;
  END IF;
  due := inv.total_kobo - inv.paid_kobo;
  IF p_amount_kobo > 0 AND p_amount_kobo <> due
     AND (NOT inv.allow_part_payments OR p_amount_kobo > due OR p_amount_kobo < LEAST(100000, due)) THEN
    RETURN NULL;
  END IF;
  SELECT r.id INTO rid FROM customer_invoice_requests r WHERE r.invoice_id = inv.id AND r.kind = p_kind;
  IF rid IS NOT NULL THEN
    RETURN rid;
  END IF;
  IF (SELECT count(*) FROM customer_invoice_accounts a WHERE a.invoice_id = inv.id AND a.kind = p_kind AND a.created_at > now() - interval '1 hour') >= 5
     OR (SELECT count(*) FROM customer_invoice_accounts a WHERE a.invoice_id = inv.id AND a.kind = p_kind) >= 20 THEN
    RETURN NULL;
  END IF;
  rid := gen_random_uuid();
  INSERT INTO customer_invoice_requests (id, tenant_id, invoice_id, kind, amount_kobo) VALUES (rid, inv.tenant_id, inv.id, p_kind, p_amount_kobo);
  RETURN rid;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_customer_invoice_status() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  paid bigint;
  n_old int;
  amended boolean := false;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF OLD.voided_at IS NOT NULL AND (NEW.voided_at IS DISTINCT FROM OLD.voided_at OR NEW.sent_at IS DISTINCT FROM OLD.sent_at
        OR NEW.lines IS DISTINCT FROM OLD.lines) THEN
      RAISE EXCEPTION 'invoice % is void', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND NEW.sent_at IS NULL THEN
      RAISE EXCEPTION 'invoice % was sent', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.recorded_at IS NOT NULL AND NEW.recorded_at IS DISTINCT FROM OLD.recorded_at THEN
      RAISE EXCEPTION 'invoice % was recorded', OLD.number USING ERRCODE = '23514';
    END IF;
    -- What was sent to the customer is not changed afterwards, but
    -- amended: lines added at the end, each a recorded amendment.
    IF OLD.sent_at IS NOT NULL AND (NEW.customer IS DISTINCT FROM OLD.customer OR NEW.currency IS DISTINCT FROM OLD.currency) THEN
      RAISE EXCEPTION 'invoice % was sent and cannot be changed; void it and send another', OLD.number USING ERRCODE = '23514';
    END IF;
    IF OLD.sent_at IS NOT NULL AND (NEW.lines IS DISTINCT FROM OLD.lines OR NEW.total_kobo IS DISTINCT FROM OLD.total_kobo) THEN
      n_old := jsonb_array_length(OLD.lines);
      IF jsonb_array_length(NEW.lines) <= n_old
         OR COALESCE((SELECT jsonb_agg(x.e ORDER BY x.i) FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i <= n_old), '[]'::jsonb) IS DISTINCT FROM OLD.lines THEN
        RAISE EXCEPTION 'invoice % was sent and cannot be changed; amend it', OLD.number USING ERRCODE = '23514';
      END IF;
      IF EXISTS (SELECT 1 FROM jsonb_array_elements(NEW.lines) WITH ORDINALITY x(e, i) WHERE x.i > n_old AND NOT EXISTS (
            SELECT 1 FROM customer_invoice_amendments a WHERE a.invoice_id = NEW.id AND a.id::text = x.e->>'amendment' AND a.line = x.e))
         OR (SELECT count(*) FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment')
            <> (SELECT count(DISTINCT e->>'amendment') FROM jsonb_array_elements(NEW.lines) e WHERE e ? 'amendment') THEN
        RAISE EXCEPTION 'invoice % changes only by a recorded amendment, once', OLD.number USING ERRCODE = '23514';
      END IF;
      NEW.total_kobo := (SELECT COALESCE(sum((e->>'quantity')::bigint * (e->>'unit_kobo')::bigint), 0) FROM jsonb_array_elements(NEW.lines) e);
      amended := true;
    END IF;
  END IF;
  SELECT COALESCE(sum(p.amount_kobo), 0) INTO paid FROM customer_invoice_payments p
   WHERE p.invoice_id = NEW.id AND p.undoes IS NULL
     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id);
  IF amended AND NEW.total_kobo < paid THEN
    RAISE EXCEPTION 'invoice %: the total cannot go below what was paid', OLD.number USING ERRCODE = '23514';
  END IF;
  NEW.paid_kobo := paid;
  IF paid >= NEW.total_kobo AND NEW.paid_at IS NULL THEN
    NEW.paid_at := now();
  ELSIF paid < NEW.total_kobo THEN
    NEW.paid_at := NULL;
  END IF;
  NEW.status := CASE
    WHEN NEW.voided_at IS NOT NULL THEN 'void'
    WHEN paid >= NEW.total_kobo THEN 'paid'
    WHEN NEW.sent_at IS NULL AND NEW.recorded_at IS NULL THEN 'draft'
    WHEN NEW.due_on IS NOT NULL AND NEW.due_on + COALESCE(NEW.due_time, '24:00') <= (now() AT TIME ZONE 'Africa/Lagos') THEN 'overdue'
    WHEN paid > 0 THEN 'part_paid'
    WHEN NEW.sent_at IS NULL THEN 'recorded'
    ELSE 'sent' END;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
ALTER TABLE bills DROP COLUMN pay_by;
UPDATE customer_invoice_accounts SET closed_by = 'invoiced' WHERE closed_by = 'cancelled';
ALTER TABLE customer_invoice_accounts DROP CONSTRAINT customer_invoice_accounts_closed_by_check;
ALTER TABLE customer_invoice_accounts ADD CONSTRAINT customer_invoice_accounts_closed_by_check CHECK (closed_by IN ('wallet', 'paid', 'invoiced'));
-- An invoice still to be paid now is an ordinary one again: the status is
-- worked out by the trigger once its pay_by is gone.
UPDATE customer_invoices SET pay_by = NULL WHERE pay_by IS NOT NULL;
ALTER TABLE customer_invoices DROP CONSTRAINT customer_invoices_status_check;
ALTER TABLE customer_invoices ADD CONSTRAINT customer_invoices_status_check
  CHECK (status IN ('draft', 'recorded', 'sent', 'part_paid', 'paid', 'overdue', 'void'));
ALTER TABLE customer_invoices DROP COLUMN pay_by;
DROP INDEX link_orders_pay_invoice;
UPDATE storefront_orders SET status = 'accepted' WHERE kind = 'trade' AND status = 'awaiting_payment';
ALTER TABLE link_orders DROP COLUMN unpaid_at, DROP COLUMN paid_how, DROP COLUMN paid_at, DROP COLUMN pay_by, DROP COLUMN pay;
UPDATE purchase_orders SET seller_status = 'accepted' WHERE seller_status = 'awaiting_payment';
ALTER TABLE purchase_orders DROP CONSTRAINT purchase_orders_seller_status_check;
ALTER TABLE purchase_orders ADD CONSTRAINT purchase_orders_seller_status_check CHECK (seller_status IN ('proposed', 'received', 'changed', 'accepted',
  'ready', 'dispatched', 'delivered', 'declined', 'cancelled'));
ALTER TABLE purchase_orders DROP COLUMN refund_by_hand, DROP COLUMN refunded_at, DROP COLUMN refund_kobo, DROP COLUMN refund_status, DROP COLUMN pay_paid_how, DROP COLUMN pay_paid_at,
  DROP COLUMN pay_by, DROP COLUMN pay_bill, DROP COLUMN pay;
