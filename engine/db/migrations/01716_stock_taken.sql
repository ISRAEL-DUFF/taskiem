-- When an accepted order's stock was taken (business links §7.1, check 7).
--
-- storefront_orders.stock_taken_at: set in the transaction that lowers
-- the stock of an accepted order's items (engine/stock OrderLines). Until
-- it is set, what an accepted or paid order from the business's own shop,
-- chat or app is about to take is not left for a linked order accepted
-- with no person, however long ago the order was placed or accepted.
-- Orders accepted before this was kept are taken as lowered.
--
-- So no such order holds stock for ever, each is put on the worker's list
-- as it is accepted (kind shop_stock): the worker lowers what the
-- accepting call did not, tries again when that fails, and after its
-- last try marks the order taken with a note and alerts the business to
-- count the items.
-- +goose Up
ALTER TABLE storefront_orders ADD COLUMN stock_taken_at timestamptz;
UPDATE storefront_orders SET stock_taken_at = COALESCE(decided_at, updated_at, now())
 WHERE status IN ('accepted', 'paid') AND kind IN ('order', 'chat', 'app', 'trade');

ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check
  CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust', 'shop_stock'));

-- +goose StatementBegin
CREATE FUNCTION taskiem_shop_stock_note() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  INSERT INTO link_orders_due (tenant_id, kind, object_id, due_at)
    VALUES (NEW.tenant_id, 'shop_stock', NEW.id, now() + interval '2 minutes')
  ON CONFLICT (tenant_id, kind, object_id) DO NOTHING;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_shop_stock_note() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_shop_stock_note() FROM PUBLIC;
CREATE TRIGGER storefront_order_stock_due_new AFTER INSERT ON storefront_orders
  FOR EACH ROW WHEN (NEW.kind IN ('order', 'chat', 'app') AND NEW.status IN ('accepted', 'paid') AND NEW.stock_taken_at IS NULL)
  EXECUTE FUNCTION taskiem_shop_stock_note();
CREATE TRIGGER storefront_order_stock_due AFTER UPDATE ON storefront_orders
  FOR EACH ROW WHEN (NEW.kind IN ('order', 'chat', 'app') AND NEW.status IN ('accepted', 'paid') AND NEW.stock_taken_at IS NULL
                     AND OLD.status IS DISTINCT FROM NEW.status)
  EXECUTE FUNCTION taskiem_shop_stock_note();

-- +goose Down
DROP TRIGGER storefront_order_stock_due ON storefront_orders;
DROP TRIGGER storefront_order_stock_due_new ON storefront_orders;
DROP FUNCTION taskiem_shop_stock_note();
DELETE FROM link_orders_due WHERE kind = 'shop_stock';
ALTER TABLE link_orders_due DROP CONSTRAINT link_orders_due_kind_check;
ALTER TABLE link_orders_due ADD CONSTRAINT link_orders_due_kind_check
  CHECK (kind IN ('order', 'mirror', 'invoice', 'receipt', 'prices', 'credit', 'start', 'stock', 'adjust'));
ALTER TABLE storefront_orders DROP COLUMN stock_taken_at;
