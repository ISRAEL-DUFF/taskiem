-- A busy day of orders, review fixes: an order a person put on the way
-- (no rider: the business took it out itself, POST /v1/orders/{ref}/move)
-- stays on the way when its status is written again as accepted or paid
-- (the customer paying its link on the way). It goes back to ready only
-- when its status itself left a rider's steps: the rider let it go.
--
-- A batch that never answered (the server stopped under it) is taken up
-- again after ten minutes, its time written anew (api/order_batch.go).
-- +goose Up
GRANT UPDATE (created_at) ON order_batches TO taskiem_app;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_restage() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    IF NEW.status IN ('accepted', 'paid') AND OLD.stage = 'on_the_way'
       AND OLD.status NOT IN ('dispatched', 'on_the_way', 'arrived') THEN
      NULL; -- out with the business itself: it stays on the way
    ELSE
      NEW.stage := taskiem_order_stage(NEW.status, OLD.stage);
    END IF;
  END IF;
  -- Moving an order on keeps it taken by whoever is on it.
  IF NEW.stage IS DISTINCT FROM OLD.stage AND NEW.taken_by IS NOT NULL THEN
    NEW.taken_active_at := now();
  END IF;
  IF NEW.stage IN ('done', 'cancelled') THEN
    NEW.taken_by := NULL;
    NEW.taken_at := NULL;
    NEW.taken_active_at := NULL;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
REVOKE UPDATE (created_at) ON order_batches FROM taskiem_app;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_restage() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    NEW.stage := taskiem_order_stage(NEW.status, OLD.stage);
  END IF;
  IF NEW.stage IS DISTINCT FROM OLD.stage AND NEW.taken_by IS NOT NULL THEN
    NEW.taken_active_at := now();
  END IF;
  IF NEW.stage IN ('done', 'cancelled') THEN
    NEW.taken_by := NULL;
    NEW.taken_at := NULL;
    NEW.taken_active_at := NULL;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
