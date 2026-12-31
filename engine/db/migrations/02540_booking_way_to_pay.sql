-- +goose Up
-- The public booking page says how a booking is paid. When it is paid when
-- booking but the business has no way to take the money online (its form's
-- Paystack or other connection is not connected in prod, or its Taskiem
-- wallet receives none), the booking waits for the business instead
-- (engine/storefront/orders.go), so the page has to know: takes_money, as
-- storefront.TakesMoneyTx reads it. It says only yes or no, never which
-- connection. The owner, taskiem_dispatch, already reads these columns
-- (a business has one receive_money row, always prod's).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_storefront_services(p_storefront uuid)
RETURNS jsonb
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT jsonb_build_object('availability', s.availability,
           'services', (SELECT COALESCE(jsonb_agg(v.item ORDER BY v.position), '[]') FROM storefront_services v WHERE v.storefront_id = s.id),
           'takes_money', COALESCE((
             SELECT CASE WHEN c.way = 'iswallet/taskiem'
                 THEN EXISTS (SELECT 1 FROM receive_money r WHERE r.tenant_id = s.tenant_id AND r.account_number <> '')
                 ELSE EXISTS (SELECT 1 FROM connections k WHERE k.tenant_id = s.tenant_id AND k.environment = 'prod' AND k.status = 'active'
                                AND k.connector = split_part(c.way, '/', 1) AND k.name = substr(c.way, strpos(c.way, '/') + 1)) END
               FROM (SELECT CASE WHEN a.options->>'connection' LIKE '%/%' THEN a.options->>'connection'
                                 ELSE 'paystack/' || COALESCE(NULLIF(a.options->>'connection', ''), 'main') END AS way
                       FROM storefront_actions a WHERE a.storefront_id = s.id AND a.kind = 'booking' AND a.builtin) c), false))
    FROM storefronts s WHERE s.id = p_storefront AND s.status IN ('published', 'closed')
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_storefront_services(p_storefront uuid)
RETURNS jsonb
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT jsonb_build_object('availability', s.availability,
           'services', (SELECT COALESCE(jsonb_agg(v.item ORDER BY v.position), '[]') FROM storefront_services v WHERE v.storefront_id = s.id))
    FROM storefronts s WHERE s.id = p_storefront AND s.status IN ('published', 'closed')
$$;
-- +goose StatementEnd
