-- Voice V1, Undo (docs/spec/voice.md §7): a sale said by voice and
-- recorded at once can be undone from its command while its money has
-- not been matched to it. The sale is kept, marked undone (when, by whom);
-- its stock goes back with counter movements, its takings with a reversed
-- entry, a credit sale's debt is voided: each in its own record, as any
-- correction is. An undone sale is in no day's figures and waits for no
-- money.
--
-- The business's monthly voice minutes follow its plan (D14, §18):
-- voice_minutes_monthly, as the AI's tokens do. Over it, recordings are
-- still kept, to play and fill in by hand.
--
-- The evening notice (§7): once a day, after the business closes, each
-- person with voice commands to sort is told how many, in the bell
-- (voice_told keeps that it was told); and a recording waiting to be
-- sorted is warned of seven days before it is deleted (warned_at).

-- +goose Up
CREATE TABLE voice_told (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  day        date NOT NULL,
  told_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, day)
);
ALTER TABLE voice_told ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_told FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON voice_told TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON voice_told TO taskiem_app;

ALTER TABLE voice_commands ADD COLUMN warned_at timestamptz;
GRANT SELECT (twice, twice_seen, warned_at) ON voice_commands TO taskiem_dispatch;
CREATE POLICY dispatch_tell ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (state IN ('held', 'ready_to_pay', 'unsorted', 'waiting') OR twice AND NOT twice_seen);

-- +goose StatementBegin
-- Who has voice commands waiting to be sorted (said in the last 120
-- days), across businesses: the sweep tells them.
CREATE FUNCTION taskiem_voice_to_tell()
RETURNS TABLE (tenant_id uuid, user_id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT v.tenant_id, v.user_id FROM voice_commands v
    JOIN tenants t ON t.id = v.tenant_id AND t.status = 'active'
  WHERE (v.state IN ('held', 'ready_to_pay', 'unsorted', 'waiting') OR v.twice AND NOT v.twice_seen)
    AND v.received_at > now() - interval '120 days'
  LIMIT 2000
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_voice_to_tell() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_voice_to_tell() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_voice_to_tell() TO taskiem_app;
ALTER TABLE tenant_limits ADD COLUMN voice_minutes_monthly int CHECK (voice_minutes_monthly >= 0);
-- undone_at and undone_by are on stock_sales already (01150, a sale
-- recorded from explained money, undone with its explanation): a sale said
-- by voice may be undone as well, whatever its status but matched.
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_undone,
  ADD CONSTRAINT stock_sales_undone CHECK ((undone_at IS NULL) = (undone_by IS NULL)),
  ADD CONSTRAINT stock_sales_undone_unmatched CHECK (undone_at IS NULL OR status <> 'matched');

-- A sale is a record: once its money is matched, nothing about it changes;
-- before, only its match may be written, or it may be undone, once (a sale
-- recorded from explained money with its explanation, 01150; a sale said
-- by voice from its command).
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

CREATE OR REPLACE FUNCTION taskiem_stock_due_tenants(p_before timestamptz)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT m.tenant_id FROM stock_movements m
    JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
   WHERE m.mirrored_at IS NULL
  UNION
  SELECT i.tenant_id FROM stock_items i
    JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.mirrored_at IS DISTINCT FROM i.updated_at
  UNION
  SELECT s.tenant_id FROM stock_sales s
    JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active'
   WHERE s.status = 'waiting' AND s.undone_at IS NULL
$$;
-- +goose StatementEnd
GRANT SELECT (undone_at) ON stock_sales TO taskiem_dispatch;

-- +goose Down
DROP FUNCTION taskiem_voice_to_tell();
DROP POLICY dispatch_tell ON voice_commands;
REVOKE SELECT (twice, twice_seen, warned_at) ON voice_commands FROM taskiem_dispatch;
ALTER TABLE voice_commands DROP COLUMN warned_at;
DROP TABLE voice_told;
REVOKE SELECT (undone_at) ON stock_sales FROM taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_stock_due_tenants(p_before timestamptz)
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT m.tenant_id FROM stock_movements m
    JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active'
   WHERE m.mirrored_at IS NULL
  UNION
  SELECT i.tenant_id FROM stock_items i
    JOIN tenants t ON t.id = i.tenant_id AND t.status = 'active'
   WHERE i.mirrored_at IS DISTINCT FROM i.updated_at
  UNION
  SELECT s.tenant_id FROM stock_sales s
    JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active'
   WHERE s.status = 'waiting'
$$;
-- As 01150 left it.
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
-- 01150's check, NOT VALID: sales undone by voice are kept as they are.
ALTER TABLE stock_sales DROP CONSTRAINT stock_sales_undone_unmatched, DROP CONSTRAINT stock_sales_undone,
  ADD CONSTRAINT stock_sales_undone CHECK ((undone_at IS NULL) = (undone_by IS NULL) AND (undone_at IS NULL OR status = 'explained')) NOT VALID;
ALTER TABLE tenant_limits DROP COLUMN voice_minutes_monthly;
