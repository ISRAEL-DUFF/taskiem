-- A busy day of orders, phase 4: the Taskiem chat and notifications
-- (docs/spec/busy-day.md).
--
-- * order_days: each business day a business took orders on, noted by the
--   counts' trigger with the day's first order. The API's sweep
--   (api/order_days.go) posts the day's card in the Taskiem chat of each
--   person who works the orders (carded_at), and once the day has ended
--   sends the day's record and closes it (closed_at).
-- * chat_history kind order_day: the day's card, its body the day only;
--   its figures are read from the counts each time it is shown.
-- * order_notice_prefs: how each person hears of orders on the chat apps
--   and the phone: every order, summaries when busy (the default: no row),
--   or only what needs them.
-- * order_summaries: when a person last had a summary, so a busy spell
--   sends at most one every five minutes.
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt', 'order_day'));

CREATE TABLE order_days (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  day        date NOT NULL,
  first_at   timestamptz NOT NULL DEFAULT now(),
  carded_at  timestamptz,
  closed_at  timestamptz,
  PRIMARY KEY (tenant_id, day)
);
CREATE INDEX order_days_open ON order_days (day) WHERE closed_at IS NULL;
ALTER TABLE order_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_days FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_days TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
CREATE POLICY dispatch ON order_days TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT, UPDATE (carded_at, closed_at) ON order_days TO taskiem_app;
GRANT SELECT, INSERT ON order_days TO taskiem_dispatch;

-- The days there were orders on so far: carded and closed already (no
-- card is posted for a day gone by).
INSERT INTO order_days (tenant_id, day, first_at, carded_at, closed_at)
SELECT tenant_id, day, now(), now(), now() FROM order_day_counts GROUP BY tenant_id, day HAVING sum(orders) > 0;

-- The counts follow every order, in its own transaction; a day's first
-- order notes the day.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_count() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage AND NEW.place_id IS NOT DISTINCT FROM OLD.place_id
     AND NEW.business_day IS NOT DISTINCT FROM OLD.business_day AND NEW.total_kobo IS NOT DISTINCT FROM OLD.total_kobo
     AND NEW.kind IS NOT DISTINCT FROM OLD.kind THEN
    RETURN NULL;
  END IF;
  IF TG_OP IN ('UPDATE', 'DELETE') AND OLD.kind NOT IN ('enquiry', 'callback') THEN
    UPDATE order_day_counts SET orders = orders - 1, total_kobo = total_kobo - OLD.total_kobo
     WHERE tenant_id = OLD.tenant_id AND day = OLD.business_day AND place_id = OLD.place_id AND stage = OLD.stage;
  END IF;
  IF TG_OP IN ('INSERT', 'UPDATE') AND NEW.kind NOT IN ('enquiry', 'callback') THEN
    INSERT INTO order_day_counts AS c (tenant_id, place_id, day, stage, orders, total_kobo)
    VALUES (NEW.tenant_id, NEW.place_id, NEW.business_day, NEW.stage, 1, NEW.total_kobo)
    ON CONFLICT (tenant_id, day, place_id, stage) DO UPDATE SET orders = c.orders + 1, total_kobo = c.total_kobo + EXCLUDED.total_kobo;
    IF TG_OP = 'INSERT' THEN
      INSERT INTO order_days (tenant_id, day) VALUES (NEW.tenant_id, NEW.business_day) ON CONFLICT DO NOTHING;
    END IF;
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd

-- The days whose card is to post or whose record is to send, every
-- business's, for the API's sweep; ids and days only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_days_due(p_limit int)
RETURNS TABLE (tenant_id uuid, day date)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.day FROM order_days d
   WHERE (d.carded_at IS NULL OR d.closed_at IS NULL) AND d.day > current_date - 7
   ORDER BY d.day, d.first_at
   LIMIT GREATEST(LEAST(p_limit, 1000), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_days_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_days_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_days_due(int) TO taskiem_app;


CREATE TABLE order_notice_prefs (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  mode        text NOT NULL CHECK (mode IN ('every', 'busy', 'needs')),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id)
);
ALTER TABLE order_notice_prefs ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_notice_prefs FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_notice_prefs TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON order_notice_prefs TO taskiem_app;

CREATE TABLE order_summaries (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  -- The orders a summary has told of: those that came in up to here.
  told_to    timestamptz NOT NULL,
  sent_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id)
);
ALTER TABLE order_summaries ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_summaries FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_summaries TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON order_summaries TO taskiem_app;
-- The summaries' sweep (taskiem_order_summaries_due) reads when each
-- business was last summarised.
CREATE POLICY dispatch_summaries ON order_summaries FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, told_to, sent_at) ON order_summaries TO taskiem_dispatch;

-- The businesses whose order summaries may be due, for the API's sweep;
-- ids only: those busy now (more than 5 orders in the last 5 minutes),
-- and those summarised in the last half hour with orders since (the end
-- of a burst, told once it calms).
-- +goose StatementBegin
CREATE FUNCTION taskiem_order_summaries_due()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT o.tenant_id FROM storefront_orders o
   WHERE o.created_at > now() - interval '5 minutes' AND o.kind NOT IN ('enquiry', 'callback')
   GROUP BY o.tenant_id HAVING count(*) > 5
  UNION
  SELECT DISTINCT s.tenant_id FROM order_summaries s
   WHERE s.sent_at > now() - interval '30 minutes'
     AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = s.tenant_id AND o.created_at > s.told_to
                   AND o.kind NOT IN ('enquiry', 'callback'))
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_order_summaries_due() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_order_summaries_due() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_order_summaries_due() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_order_summaries_due();
DROP TABLE order_summaries;
DROP TABLE order_notice_prefs;
DROP FUNCTION taskiem_order_days_due(int);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_order_count() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.stage IS NOT DISTINCT FROM OLD.stage AND NEW.place_id IS NOT DISTINCT FROM OLD.place_id
     AND NEW.business_day IS NOT DISTINCT FROM OLD.business_day AND NEW.total_kobo IS NOT DISTINCT FROM OLD.total_kobo
     AND NEW.kind IS NOT DISTINCT FROM OLD.kind THEN
    RETURN NULL;
  END IF;
  IF TG_OP IN ('UPDATE', 'DELETE') AND OLD.kind NOT IN ('enquiry', 'callback') THEN
    UPDATE order_day_counts SET orders = orders - 1, total_kobo = total_kobo - OLD.total_kobo
     WHERE tenant_id = OLD.tenant_id AND day = OLD.business_day AND place_id = OLD.place_id AND stage = OLD.stage;
  END IF;
  IF TG_OP IN ('INSERT', 'UPDATE') AND NEW.kind NOT IN ('enquiry', 'callback') THEN
    INSERT INTO order_day_counts AS c (tenant_id, place_id, day, stage, orders, total_kobo)
    VALUES (NEW.tenant_id, NEW.place_id, NEW.business_day, NEW.stage, 1, NEW.total_kobo)
    ON CONFLICT (tenant_id, day, place_id, stage) DO UPDATE SET orders = c.orders + 1, total_kobo = c.total_kobo + EXCLUDED.total_kobo;
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
DROP TABLE order_days;
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add', 'sale', 'low_stock', 'reorder', 'expense', 'spending', 'money_in', 'matched', 'money_week', 'leak', 'page_order', 'account_read', 'customer_receipt'));
