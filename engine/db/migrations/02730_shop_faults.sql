-- +goose Up
-- What an order's status page says that its status alone does not
-- (docs/help/problems.md, Shop): the booking form keeps the deposit when
-- the customer cancels, so nothing is said to be refunded; a quote's price
-- was taken and is being put on it; a name is on a full class's waiting
-- list. Yes or no each, nothing personal.
GRANT SELECT (waitlist) ON storefront_orders TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_order_notes(p_reference text, p_status_hash bytea)
RETURNS TABLE (keeps_payment boolean, price_taken boolean, waitlist boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.kind = 'booking' AND COALESCE((SELECT a.options->>'cancel_refund' = 'keep_deposit' FROM storefront_actions a WHERE a.id = o.action_id), false),
         o.status = 'received' AND o.price_change IS NOT NULL, o.waitlist
    FROM storefront_orders o
   WHERE o.reference = p_reference AND o.status_hash = p_status_hash
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_order_notes(text, bytea) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_order_notes(text, bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_order_notes(text, bytea) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_order_notes(text, bytea);
REVOKE SELECT (waitlist) ON storefront_orders FROM taskiem_dispatch;
