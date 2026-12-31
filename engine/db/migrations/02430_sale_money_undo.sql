-- +goose Up
-- Money matched to a sale waiting for it can be taken back: the sale waits
-- again, the money goes back to be matched, and the two are remembered as
-- not each other's, so the same money is not taken for it by itself again
-- (engine/stock: MatchSales).
CREATE TABLE stock_sale_refusals (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  sale_id    uuid NOT NULL REFERENCES stock_sales(id),
  entry_id   uuid NOT NULL REFERENCES money_entries(id),
  by         text NOT NULL CHECK (length(by) <= 200),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (sale_id, entry_id)
);
CREATE INDEX stock_sale_refusals_tenant ON stock_sale_refusals (tenant_id);
ALTER TABLE stock_sale_refusals ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_sale_refusals FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON stock_sale_refusals TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON stock_sale_refusals TO taskiem_app;
GRANT SELECT, DELETE ON stock_sale_refusals TO taskiem_closing;
CREATE POLICY closing ON stock_sale_refusals TO taskiem_closing USING (true);

-- As 01190, and a match taken back: only the match goes, and only with its
-- refusal written.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_stock_sale_kept() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  match constant text[] := ARRAY['status', 'entry_id', 'matched_how', 'matched_at'];
BEGIN
  IF OLD.undone_at IS NULL AND NEW.undone_at IS NOT NULL AND OLD.status <> 'matched'
     AND (to_jsonb(NEW) - ARRAY['undone_at', 'undone_by']) = (to_jsonb(OLD) - ARRAY['undone_at', 'undone_by']) THEN
    RETURN NEW;
  END IF;
  IF OLD.status = 'matched' AND NEW.status = 'waiting' AND (to_jsonb(NEW) - match) = (to_jsonb(OLD) - match)
     AND EXISTS (SELECT 1 FROM stock_sale_refusals f WHERE f.sale_id = OLD.id AND f.entry_id = OLD.entry_id) THEN
    RETURN NEW;
  END IF;
  IF OLD.undone_at IS NOT NULL OR OLD.status <> 'waiting' OR NEW.status <> 'matched' OR NEW.undone_at IS NOT NULL THEN
    RAISE EXCEPTION 'a sale is never changed; correct the stock with an adjustment' USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_stock_sale_kept() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.undone_at IS NULL AND NEW.undone_at IS NOT NULL AND OLD.status <> 'matched'
     AND (to_jsonb(NEW) - ARRAY['undone_at', 'undone_by']) = (to_jsonb(OLD) - ARRAY['undone_at', 'undone_by']) THEN
    RETURN NEW;
  END IF;
  IF OLD.undone_at IS NOT NULL OR OLD.status <> 'waiting' OR NEW.status <> 'matched' OR NEW.undone_at IS NOT NULL THEN
    RAISE EXCEPTION 'a sale is never changed; correct the stock with an adjustment' USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
DROP TABLE stock_sale_refusals;
