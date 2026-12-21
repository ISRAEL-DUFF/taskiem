-- +goose Up
-- E-commerce E6 (docs/spec/ecommerce.md §9.3): a commitment fee. An order
-- form whose buyers may pay at the door may ask for a part of the total
-- when ordering. The order waits (awaiting_payment) for that part, then
-- goes ahead still unpaid: the rest is taken at the door. commitment_kobo
-- is the part; paid_at stays empty until the whole is paid.

ALTER TABLE storefront_orders ADD COLUMN commitment_kobo bigint CHECK (commitment_kobo > 0);
GRANT SELECT (commitment_kobo) ON storefront_orders TO taskiem_dispatch;

-- What the status page asks for now: the commitment while the order waits
-- for it, as a deposit is.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_order_money(p_reference text, p_status_hash bytea)
RETURNS TABLE (due_kobo bigint, paid_kobo bigint, asked_kobo bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.due_kobo, o.paid_kobo,
         CASE WHEN o.pay_to_kobo IS NOT NULL THEN GREATEST(o.pay_to_kobo - o.paid_kobo, 0)
              WHEN o.status = 'awaiting_payment' THEN GREATEST(COALESCE(o.commitment_kobo, o.deposit_kobo, o.total_kobo) - o.paid_kobo, 0)
              ELSE 0 END
    FROM storefront_orders o
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_order_money(p_reference text, p_status_hash bytea)
RETURNS TABLE (due_kobo bigint, paid_kobo bigint, asked_kobo bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.due_kobo, o.paid_kobo,
         CASE WHEN o.pay_to_kobo IS NOT NULL THEN GREATEST(o.pay_to_kobo - o.paid_kobo, 0)
              WHEN o.status = 'awaiting_payment' THEN GREATEST(COALESCE(o.deposit_kobo, o.total_kobo) - o.paid_kobo, 0)
              ELSE 0 END
    FROM storefront_orders o
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd
REVOKE SELECT (commitment_kobo) ON storefront_orders FROM taskiem_dispatch;
ALTER TABLE storefront_orders DROP COLUMN commitment_kobo;
