-- Orders on You (GET /v1/me/orders) and an invoiced order: an order
-- with a live, sent invoice (customer_invoices.order_id, or its linked
-- order's link_orders.invoice_id; not voided, not a draft) is paid through
-- that invoice (docs/spec/invoices-and-money-log.md §6.7), so its row
-- names the invoice (invoice_id, invoice_number, invoice_status) and pay
-- is false, as "Your orders with" and the order's own page already say.
-- The function keeps 00467's arguments, columns, owner, person scope and
-- earlier rule; the definer now reads three columns of link_orders.

-- +goose Up
GRANT SELECT (tenant_id, order_id, invoice_id) ON link_orders TO taskiem_dispatch;
CREATE POLICY dispatch ON link_orders FOR SELECT TO taskiem_dispatch USING (true);

DROP FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int);
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_orders(p_user uuid, p_key bytea, p_business uuid, p_reference text,
  p_before_at timestamptz, p_before_ref text, p_limit int)
RETURNS TABLE (business_id uuid, business text, photo jsonb, reference text, kind text, booking_type text, state text, summary text,
  total_kobo bigint, due_kobo bigint, pay boolean, made_at timestamptz, earlier boolean,
  invoice_id uuid, invoice_number text, invoice_status text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_user IS NULL OR p_user IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person''s orders are their own' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  WITH mine AS (
    SELECT o.id, o.tenant_id, o.reference, o.kind, o.status, o.service_name, o.total_kobo, o.extra_kobo, o.payment, o.created_at,
           m.earlier AS was_earlier,
           GREATEST(o.total_kobo + o.extra_kobo - o.paid_kobo, 0) AS left_kobo,
           (SELECT sum(CASE WHEN l ->> 'quantity' ~ '^[0-9]{1,6}$' THEN (l ->> 'quantity')::int ELSE 1 END)
              FROM jsonb_array_elements(CASE WHEN jsonb_typeof(o.basket) = 'array' THEN o.basket ELSE '[]'::jsonb END) l) AS qty,
           CASE WHEN o.starts_at IS NOT NULL AND o.ends_at IS NOT NULL
                THEN GREATEST(round(extract(epoch FROM o.ends_at - o.starts_at) / 86400)::int, 1) END AS days,
           COALESCE((
             SELECT string_agg(COALESCE(l ->> 'quantity', '1') || ' × ' || COALESCE(l ->> 'name', '')
                      || COALESCE(' (' || (SELECT string_agg(op ->> 'choice', ', ')
                                             FROM jsonb_array_elements(CASE WHEN jsonb_typeof(l -> 'options') = 'array' THEN l -> 'options' ELSE '[]'::jsonb END) op) || ')', ''),
                      ', ' ORDER BY n)
               FROM jsonb_array_elements(CASE WHEN jsonb_typeof(o.basket) = 'array' THEN o.basket ELSE '[]'::jsonb END) WITH ORDINALITY x(l, n)), '') AS lines
      FROM taskiem_person_order_ids(p_user, p_key) m
      JOIN storefront_orders o ON o.id = m.order_id
     WHERE o.forgotten_at IS NULL
       AND o.kind NOT IN ('enquiry', 'callback', 'quote', 'trade')
       AND (p_business IS NULL OR o.tenant_id = p_business)
       AND (p_reference IS NULL OR o.reference = p_reference)
       AND (p_before_at IS NULL OR (o.created_at, o.reference) < (p_before_at, COALESCE(p_before_ref, '')))
  )
  SELECT t.id, t.name,
         COALESCE(
           (SELECT med.urls FROM business_profile bp JOIN storefront_media med ON med.tenant_id = bp.tenant_id AND med.id = bp.logo_media
             WHERE bp.tenant_id = t.id AND med.moderation <> 'rejected' AND jsonb_typeof(med.urls) = 'object'),
           -- The published page's logo, unless the moderators rejected
           -- its picture since (the snapshot keeps its media id).
           (SELECT snap.model -> 'logo' FROM storefronts s
              JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
             WHERE s.tenant_id = t.id AND s.status = 'published' AND jsonb_typeof(snap.model -> 'logo') = 'object'
               AND snap.model -> 'logo' <> '{}'::jsonb
               AND EXISTS (SELECT 1 FROM storefront_media med WHERE med.tenant_id = t.id AND med.id::text = snap.model -> 'card' ->> 'logo'
                             AND med.moderation <> 'rejected'))),
         o.reference,
         CASE WHEN o.kind IN ('booking', 'hire', 'space', 'class', 'tickets') THEN 'booking' ELSE 'order' END,
         CASE o.kind WHEN 'booking' THEN 'service' WHEN 'hire' THEN 'hire' WHEN 'space' THEN 'space'
                     WHEN 'class' THEN 'class' WHEN 'tickets' THEN 'tickets' END,
         o.status,
         CASE WHEN o.was_earlier THEN '' ELSE left(CASE
           WHEN o.kind = 'booking' THEN COALESCE(NULLIF(o.service_name, ''), o.lines)
           WHEN o.kind = 'hire' AND COALESCE(o.service_name, '') <> '' THEN
             CASE WHEN COALESCE(o.days, 1) > 0 AND COALESCE(o.qty, 1) / COALESCE(o.days, 1) > 1
                  THEN (o.qty / o.days)::text || ' × ' ELSE '' END
             || o.service_name || COALESCE(', ' || o.days || CASE WHEN o.days = 1 THEN ' day' ELSE ' days' END, '')
           WHEN o.kind = 'tickets' AND COALESCE(o.service_name, '') <> '' THEN
             COALESCE(o.qty, 1)::text || CASE WHEN COALESCE(o.qty, 1) = 1 THEN ' ticket, ' ELSE ' tickets, ' END || o.service_name
           WHEN o.kind IN ('space', 'class') AND COALESCE(o.service_name, '') <> '' THEN
             CASE WHEN o.kind = 'class' AND COALESCE(o.qty, 1) > 1 THEN o.qty::text || ' places, ' ELSE '' END || o.service_name
           ELSE o.lines END, 200) END,
         o.total_kobo + o.extra_kobo,
         CASE WHEN o.was_earlier THEN 0::bigint ELSE o.left_kobo END,
         -- Pay: by the one rule; never for an earlier order, nor for an
         -- invoiced one (paid through its invoice), nor while the business
         -- blocked the person or turned Orders off.
         (NOT o.was_earlier AND inv.id IS NULL AND taskiem_order_payable_now(o.status, o.payment, o.left_kobo)
           AND NOT EXISTS (SELECT 1 FROM customer_conversations c WHERE c.tenant_id = t.id AND c.person_id = p_user AND c.line = 'app' AND c.blocked_at IS NOT NULL)
           AND NOT EXISTS (SELECT 1 FROM business_areas b WHERE b.tenant_id = t.id AND b.area = 'orders' AND NOT b.enabled)),
         o.created_at,
         o.was_earlier,
         inv.id, inv.number, inv.status
    FROM mine o
    JOIN tenants t ON t.id = o.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN users u ON u.id = p_user AND u.status = 'active'
    -- The invoice the order is paid through (api invoicedSQL): sent (or
    -- recorded as owed) and not voided, made from it or from its linked
    -- order; never named on an earlier order's short row.
    LEFT JOIN LATERAL (
      SELECT i.id, i.number, i.status FROM customer_invoices i
       WHERE NOT o.was_earlier AND i.tenant_id = o.tenant_id AND i.voided_at IS NULL AND i.status NOT IN ('draft', 'void')
         AND (i.order_id = o.id OR i.id = (SELECT lo.invoice_id FROM link_orders lo WHERE lo.tenant_id = o.tenant_id AND lo.order_id = o.id))
       ORDER BY i.created_at DESC LIMIT 1) inv ON true
   ORDER BY o.created_at DESC, o.reference DESC
   LIMIT LEAST(GREATEST(p_limit, 1), 101);
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
  ALTER FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) FROM PUBLIC;
  GRANT EXECUTE ON FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) TO taskiem_app;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int);
-- 00467's body.
-- +goose StatementBegin
CREATE FUNCTION taskiem_person_orders(p_user uuid, p_key bytea, p_business uuid, p_reference text,
  p_before_at timestamptz, p_before_ref text, p_limit int)
RETURNS TABLE (business_id uuid, business text, photo jsonb, reference text, kind text, booking_type text, state text, summary text,
  total_kobo bigint, due_kobo bigint, pay boolean, made_at timestamptz, earlier boolean)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_user IS NULL OR p_user IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a person''s orders are their own' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY
  WITH mine AS (
    SELECT o.tenant_id, o.reference, o.kind, o.status, o.service_name, o.total_kobo, o.extra_kobo, o.payment, o.created_at,
           m.earlier AS was_earlier,
           GREATEST(o.total_kobo + o.extra_kobo - o.paid_kobo, 0) AS left_kobo,
           (SELECT sum(CASE WHEN l ->> 'quantity' ~ '^[0-9]{1,6}$' THEN (l ->> 'quantity')::int ELSE 1 END)
              FROM jsonb_array_elements(CASE WHEN jsonb_typeof(o.basket) = 'array' THEN o.basket ELSE '[]'::jsonb END) l) AS qty,
           CASE WHEN o.starts_at IS NOT NULL AND o.ends_at IS NOT NULL
                THEN GREATEST(round(extract(epoch FROM o.ends_at - o.starts_at) / 86400)::int, 1) END AS days,
           COALESCE((
             SELECT string_agg(COALESCE(l ->> 'quantity', '1') || ' × ' || COALESCE(l ->> 'name', '')
                      || COALESCE(' (' || (SELECT string_agg(op ->> 'choice', ', ')
                                             FROM jsonb_array_elements(CASE WHEN jsonb_typeof(l -> 'options') = 'array' THEN l -> 'options' ELSE '[]'::jsonb END) op) || ')', ''),
                      ', ' ORDER BY n)
               FROM jsonb_array_elements(CASE WHEN jsonb_typeof(o.basket) = 'array' THEN o.basket ELSE '[]'::jsonb END) WITH ORDINALITY x(l, n)), '') AS lines
      FROM taskiem_person_order_ids(p_user, p_key) m
      JOIN storefront_orders o ON o.id = m.order_id
     WHERE o.forgotten_at IS NULL
       AND o.kind NOT IN ('enquiry', 'callback', 'quote', 'trade')
       AND (p_business IS NULL OR o.tenant_id = p_business)
       AND (p_reference IS NULL OR o.reference = p_reference)
       AND (p_before_at IS NULL OR (o.created_at, o.reference) < (p_before_at, COALESCE(p_before_ref, '')))
  )
  SELECT t.id, t.name,
         COALESCE(
           (SELECT med.urls FROM business_profile bp JOIN storefront_media med ON med.tenant_id = bp.tenant_id AND med.id = bp.logo_media
             WHERE bp.tenant_id = t.id AND med.moderation <> 'rejected' AND jsonb_typeof(med.urls) = 'object'),
           -- The published page's logo, unless the moderators rejected
           -- its picture since (the snapshot keeps its media id).
           (SELECT snap.model -> 'logo' FROM storefronts s
              JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
             WHERE s.tenant_id = t.id AND s.status = 'published' AND jsonb_typeof(snap.model -> 'logo') = 'object'
               AND snap.model -> 'logo' <> '{}'::jsonb
               AND EXISTS (SELECT 1 FROM storefront_media med WHERE med.tenant_id = t.id AND med.id::text = snap.model -> 'card' ->> 'logo'
                             AND med.moderation <> 'rejected'))),
         o.reference,
         CASE WHEN o.kind IN ('booking', 'hire', 'space', 'class', 'tickets') THEN 'booking' ELSE 'order' END,
         CASE o.kind WHEN 'booking' THEN 'service' WHEN 'hire' THEN 'hire' WHEN 'space' THEN 'space'
                     WHEN 'class' THEN 'class' WHEN 'tickets' THEN 'tickets' END,
         o.status,
         CASE WHEN o.was_earlier THEN '' ELSE left(CASE
           WHEN o.kind = 'booking' THEN COALESCE(NULLIF(o.service_name, ''), o.lines)
           WHEN o.kind = 'hire' AND COALESCE(o.service_name, '') <> '' THEN
             CASE WHEN COALESCE(o.days, 1) > 0 AND COALESCE(o.qty, 1) / COALESCE(o.days, 1) > 1
                  THEN (o.qty / o.days)::text || ' × ' ELSE '' END
             || o.service_name || COALESCE(', ' || o.days || CASE WHEN o.days = 1 THEN ' day' ELSE ' days' END, '')
           WHEN o.kind = 'tickets' AND COALESCE(o.service_name, '') <> '' THEN
             COALESCE(o.qty, 1)::text || CASE WHEN COALESCE(o.qty, 1) = 1 THEN ' ticket, ' ELSE ' tickets, ' END || o.service_name
           WHEN o.kind IN ('space', 'class') AND COALESCE(o.service_name, '') <> '' THEN
             CASE WHEN o.kind = 'class' AND COALESCE(o.qty, 1) > 1 THEN o.qty::text || ' places, ' ELSE '' END || o.service_name
           ELSE o.lines END, 200) END,
         o.total_kobo + o.extra_kobo,
         CASE WHEN o.was_earlier THEN 0::bigint ELSE o.left_kobo END,
         -- Pay: by the one rule; never for an earlier order, nor while the
         -- business blocked the person or turned Orders off.
         (NOT o.was_earlier AND taskiem_order_payable_now(o.status, o.payment, o.left_kobo)
           AND NOT EXISTS (SELECT 1 FROM customer_conversations c WHERE c.tenant_id = t.id AND c.person_id = p_user AND c.line = 'app' AND c.blocked_at IS NOT NULL)
           AND NOT EXISTS (SELECT 1 FROM business_areas b WHERE b.tenant_id = t.id AND b.area = 'orders' AND NOT b.enabled)),
         o.created_at,
         o.was_earlier
    FROM mine o
    JOIN tenants t ON t.id = o.tenant_id AND t.status = 'active' AND t.kind = 'business'
    JOIN users u ON u.id = p_user AND u.status = 'active'
   ORDER BY o.created_at DESC, o.reference DESC
   LIMIT LEAST(GREATEST(p_limit, 1), 101);
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
  ALTER FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) OWNER TO taskiem_dispatch;
  REVOKE EXECUTE ON FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) FROM PUBLIC;
  GRANT EXECUTE ON FUNCTION taskiem_person_orders(uuid, bytea, uuid, text, timestamptz, text, int) TO taskiem_app;
END $$;
-- +goose StatementEnd

DROP POLICY dispatch ON link_orders;
REVOKE SELECT (tenant_id, order_id, invoice_id) ON link_orders FROM taskiem_dispatch;
