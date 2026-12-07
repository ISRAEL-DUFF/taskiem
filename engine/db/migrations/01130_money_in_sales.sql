-- Money in that is not for an invoice, phase 2 leftovers (docs/spec/
-- money-in-not-for-an-invoice.md Q9, "As built: phase 2 leftovers
-- (server)"): Record it as a sale.
--
-- Where the business keeps stock, money in explained as "A sale with no
-- invoice" can be recorded as the sale it was (what was sold, how many,
-- at what price), so the stock goes down. The money is counted once, as
-- an explanation of reason sale (money_entry_reasons), which now names
-- the sale it recorded (sale_id); the sale (stock_sales, status
-- explained) names no money of its own (entry_id stays NULL), so
-- taskiem_money_entry_counted, the journal's Sales and Money in by kind
-- count the explanation and never the sale as well. It is for the whole
-- of what is left of the payment or a part.
--
-- Undoing the explanation undoes the sale: the sale is marked undone
-- (undone_at, undone_by, once) and its stock comes back by an adjustment
-- per item, in the same transaction. Deferred checks keep the two
-- together at commit: an explained sale has its explanation, of the same
-- amount; it is undone exactly when its explanation is.
--
-- Money already counted cannot be given to a sale as well: a sale naming
-- money (a terminal's sale given its items, a cash sale's takings, a
-- waiting sale matched to its money) goes through the part check under
-- the payment's lock, as matches and explanations do (00213, 01120).
-- +goose Up
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_status, DROP CONSTRAINT stock_sales_entry,
  -- explained: recorded from money in explained as a sale with no
  -- invoice; the explanation counts the money.
  ADD CONSTRAINT stock_sales_status CHECK (status IN ('recorded', 'waiting', 'matched', 'credit', 'explained')),
  ADD CONSTRAINT stock_sales_entry CHECK ((status IN ('waiting', 'credit', 'explained')) = (entry_id IS NULL)),
  ADD COLUMN undone_at timestamptz,
  ADD COLUMN undone_by text CHECK (length(undone_by) <= 200),
  ADD CONSTRAINT stock_sales_undone CHECK ((undone_at IS NULL) = (undone_by IS NULL) AND (undone_at IS NULL OR status = 'explained'));
GRANT UPDATE (undone_at, undone_by) ON stock_sales TO taskiem_app;

ALTER TABLE money_entry_reasons ADD COLUMN sale_id uuid REFERENCES stock_sales(id),
  ADD CONSTRAINT money_entry_reasons_sale CHECK (sale_id IS NULL OR reason = 'sale' AND undoes IS NULL);
-- A sale is recorded from one explanation.
CREATE UNIQUE INDEX money_entry_reasons_sale_once ON money_entry_reasons (sale_id) WHERE sale_id IS NOT NULL;

-- A sale is a record: once its money is matched, nothing about it
-- changes; before, only its match may be written. A sale recorded from
-- explained money is undone once, with its explanation, and nothing else.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_stock_sale_kept() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.status = 'waiting' AND NEW.status = 'matched' AND NEW.undone_at IS NULL THEN
    RETURN NEW;
  END IF;
  IF OLD.status = 'explained' AND OLD.undone_at IS NULL AND NEW.undone_at IS NOT NULL
     AND (to_jsonb(NEW) - ARRAY['undone_at', 'undone_by']) = (to_jsonb(OLD) - ARRAY['undone_at', 'undone_by']) THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'a sale is never changed; correct the stock with an adjustment' USING ERRCODE = 'check_violation';
END
$$;
-- +goose StatementEnd

-- A sale naming money is a part of that payment: never more in all than
-- it counts for, under the payment's lock (the lock matching takes).
-- After the row is written, so a second sale with the same key is refused
-- by its key first (RecordSale answers the first then), and the sale is
-- counted with the rest.
-- +goose StatementBegin
CREATE FUNCTION taskiem_stock_sale_part() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  countable bigint;
BEGIN
  IF NEW.entry_id IS NULL OR TG_OP = 'UPDATE' AND OLD.entry_id IS NOT DISTINCT FROM NEW.entry_id THEN
    RETURN NULL;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('taskiem money entry ' || NEW.entry_id::text, 0));
  SELECT taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) INTO countable FROM money_entries e WHERE e.id = NEW.entry_id;
  IF countable IS NOT NULL AND taskiem_money_entry_counted(NEW.entry_id) > countable THEN
    RAISE EXCEPTION 'the parts of a payment cannot add up to more than it (% counted of %)', taskiem_money_entry_counted(NEW.entry_id), countable
      USING ERRCODE = '23514';
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER stock_sale_part AFTER INSERT OR UPDATE OF entry_id ON stock_sales
  FOR EACH ROW EXECUTE FUNCTION taskiem_stock_sale_part();

-- At commit: a sale recorded from explained money has its explanation, of
-- reason sale and the sale's amount, and is undone exactly when that
-- explanation is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_stock_sale_explained() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  s stock_sales%ROWTYPE;
  x money_entry_reasons%ROWTYPE;
  undone boolean;
BEGIN
  IF TG_TABLE_NAME = 'stock_sales' THEN
    SELECT * INTO s FROM stock_sales WHERE id = NEW.id;
  ELSE
    SELECT * INTO x FROM money_entry_reasons WHERE id = COALESCE(NEW.undoes, NEW.id);
    IF x.sale_id IS NULL THEN
      RETURN NULL;
    END IF;
    SELECT * INTO s FROM stock_sales WHERE id = x.sale_id;
  END IF;
  IF s.status IS DISTINCT FROM 'explained' THEN
    RETURN NULL;
  END IF;
  SELECT * INTO x FROM money_entry_reasons WHERE sale_id = s.id;
  IF x.id IS NULL OR x.amount_kobo <> s.amount_kobo THEN
    RAISE EXCEPTION 'a sale recorded from money in is counted by its explanation, of the same amount' USING ERRCODE = '23514';
  END IF;
  undone := EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = x.id);
  IF undone <> (s.undone_at IS NOT NULL) THEN
    RAISE EXCEPTION 'a sale recorded from money in is undone with its explanation, and only then' USING ERRCODE = '23514';
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER stock_sale_explained AFTER INSERT OR UPDATE ON stock_sales
  DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.status = 'explained') EXECUTE FUNCTION taskiem_stock_sale_explained();
CREATE CONSTRAINT TRIGGER money_entry_reason_sale AFTER INSERT ON money_entry_reasons
  DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.reason = 'sale') EXECUTE FUNCTION taskiem_stock_sale_explained();

-- +goose Down
DROP TRIGGER money_entry_reason_sale ON money_entry_reasons;
DROP TRIGGER stock_sale_explained ON stock_sales;
DROP FUNCTION taskiem_stock_sale_explained();
DROP TRIGGER stock_sale_part ON stock_sales;
DROP FUNCTION taskiem_stock_sale_part();
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_stock_sale_kept() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.status <> 'waiting' OR NEW.status <> 'matched' THEN
    RAISE EXCEPTION 'a sale is never changed; correct the stock with an adjustment' USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
DROP INDEX money_entry_reasons_sale_once;
ALTER TABLE money_entry_reasons DROP CONSTRAINT money_entry_reasons_sale, DROP COLUMN sale_id;
REVOKE UPDATE (undone_at, undone_by) ON stock_sales FROM taskiem_app;
DELETE FROM stock_sales WHERE status = 'explained';
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_undone, DROP COLUMN undone_by, DROP COLUMN undone_at,
  DROP CONSTRAINT stock_sales_entry, DROP CONSTRAINT stock_sales_status,
  ADD CONSTRAINT stock_sales_status CHECK (status IN ('recorded', 'waiting', 'matched', 'credit')),
  ADD CONSTRAINT stock_sales_entry CHECK ((status IN ('waiting', 'credit')) = (entry_id IS NULL));
