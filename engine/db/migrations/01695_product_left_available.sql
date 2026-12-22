-- How many are left, read by a linked business (taskiem_product_left,
-- 01681): of what the seller offers its link. A list holds an item, or
-- one size of an item, as not available to its buyers, and the buyer is
-- not offered it (links.Flat); the function still answered its count.
-- It now leaves out an item the list holds as not available, and a size
-- held so. Nothing else of the function changes.
-- +goose Up
GRANT SELECT (available) ON price_list_items TO taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH on_sale AS (
    SELECT c.row_id AS id, c.item
      FROM storefront_catalogue c
      JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)
  ), shown AS (
    SELECT id FROM on_sale
    UNION
    SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z
  ), linked AS (
    -- The caller's own active links to the seller, and whether the
    -- seller shares a price list with each.
    SELECT l.id, EXISTS (SELECT 1 FROM price_list_shares s WHERE s.tenant_id = p_tenant AND s.link_id = l.id) AS has_list
      FROM business_links l
     WHERE l.status = 'active'
       AND ((l.a_tenant = p_tenant AND l.b_tenant = ANY (taskiem_tenant_scope()))
         OR (l.b_tenant = p_tenant AND l.a_tenant = ANY (taskiem_tenant_scope())))
  ), listed AS (
    -- What the list offers: not an item it holds as not available.
    SELECT i.item_id AS id, i.sizes
      FROM linked k
      JOIN price_list_shares s ON s.tenant_id = p_tenant AND s.link_id = k.id
      JOIN price_list_items i ON i.list_id = s.list_id AND i.available
  ), shop AS (
    -- With no list shared: the seller's storefront catalogue, as the
    -- link is shown it.
    SELECT c.row_id AS id, c.item
      FROM storefront_catalogue c
     WHERE c.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)
       AND EXISTS (SELECT 1 FROM linked k WHERE NOT k.has_list)
  ), offered AS (
    SELECT id FROM listed
    UNION
    SELECT z->>'item_id' FROM listed, jsonb_array_elements(CASE WHEN jsonb_typeof(sizes->'sizes') = 'array' THEN sizes->'sizes' ELSE '[]'::jsonb END) z
     WHERE COALESCE((z->>'available')::boolean, false)
    UNION
    SELECT id FROM shop
    UNION
    SELECT z->>'id' FROM shop, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z
  )
  SELECT p.product_id, GREATEST(i.count, 0) / p.uses
    FROM product_stock p
    JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    JOIN tenants t ON t.id = p.tenant_id AND t.status = 'active'
   WHERE p.tenant_id = p_tenant
     AND p.product_id = ANY (p_products[1:2000])
     AND (p_tenant = ANY (taskiem_tenant_scope())
          OR p.product_id IN (SELECT id FROM shown)
          OR p.product_id IN (SELECT id FROM offered))
$$;
-- +goose StatementEnd

-- +goose Down
-- 01681's body.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_product_left(p_tenant uuid, p_products text[])
RETURNS TABLE (product_id text, sales_left bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH on_sale AS (
    SELECT c.row_id AS id, c.item
      FROM storefront_catalogue c
      JOIN storefronts s ON s.id = c.storefront_id AND s.status IN ('published', 'closed')
     WHERE s.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)
  ), shown AS (
    SELECT id FROM on_sale
    UNION
    SELECT z->>'id' FROM on_sale, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z
  ), linked AS (
    -- The caller's own active links to the seller, and whether the
    -- seller shares a price list with each.
    SELECT l.id, EXISTS (SELECT 1 FROM price_list_shares s WHERE s.tenant_id = p_tenant AND s.link_id = l.id) AS has_list
      FROM business_links l
     WHERE l.status = 'active'
       AND ((l.a_tenant = p_tenant AND l.b_tenant = ANY (taskiem_tenant_scope()))
         OR (l.b_tenant = p_tenant AND l.a_tenant = ANY (taskiem_tenant_scope())))
  ), listed AS (
    SELECT i.item_id AS id, i.sizes
      FROM linked k
      JOIN price_list_shares s ON s.tenant_id = p_tenant AND s.link_id = k.id
      JOIN price_list_items i ON i.list_id = s.list_id
  ), shop AS (
    -- With no list shared: the seller's storefront catalogue, as the
    -- link is shown it.
    SELECT c.row_id AS id, c.item
      FROM storefront_catalogue c
     WHERE c.tenant_id = p_tenant AND COALESCE((c.item->>'available')::boolean, false)
       AND EXISTS (SELECT 1 FROM linked k WHERE NOT k.has_list)
  ), offered AS (
    SELECT id FROM listed
    UNION
    SELECT z->>'item_id' FROM listed, jsonb_array_elements(CASE WHEN jsonb_typeof(sizes->'sizes') = 'array' THEN sizes->'sizes' ELSE '[]'::jsonb END) z
    UNION
    SELECT id FROM shop
    UNION
    SELECT z->>'id' FROM shop, jsonb_array_elements(CASE WHEN jsonb_typeof(item->'sizes') = 'array' THEN item->'sizes' ELSE '[]'::jsonb END) z
  )
  SELECT p.product_id, GREATEST(i.count, 0) / p.uses
    FROM product_stock p
    JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
    JOIN tenants t ON t.id = p.tenant_id AND t.status = 'active'
   WHERE p.tenant_id = p_tenant
     AND p.product_id = ANY (p_products[1:2000])
     AND (p_tenant = ANY (taskiem_tenant_scope())
          OR p.product_id IN (SELECT id FROM shown)
          OR p.product_id IN (SELECT id FROM offered))
$$;
-- +goose StatementEnd
REVOKE SELECT (available) ON price_list_items FROM taskiem_dispatch;
