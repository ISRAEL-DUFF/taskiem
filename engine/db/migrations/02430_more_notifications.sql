-- Ten more notifications (docs/spec/chat-push.md, "What a phone shows"):
-- money leaving a business, bills and invoices due, bookings, ratings, a
-- payslip, someone's work, the account's own changes, the Taskiem plan and
-- the morning's money.

-- +goose Up
-- +goose StatementBegin
SELECT set_config('lock_timeout', '5s', true);
-- +goose StatementEnd

-- The daily money summary: a kind of its own a device takes when it is
-- turned on there.
ALTER TABLE push_subscriptions
  DROP CONSTRAINT push_subscriptions_kinds_check,
  ADD CONSTRAINT push_subscriptions_kinds_check CHECK (kinds <@ ARRAY['business', 'customers', 'orders', 'approvals', 'alerts', 'summary', 'you']);
ALTER TABLE push_outbox
  DROP CONSTRAINT push_outbox_kind_check,
  ADD CONSTRAINT push_outbox_kind_check CHECK (kind IN ('business', 'customers', 'orders', 'approvals', 'alerts', 'summary', 'you', 'person', 'request', 'group', 'group_invite', 'test'));

-- Whether a phone's session ended in the last few minutes: a password
-- changed signs every phone out, and those very phones must hear of it.
-- +goose StatementBegin
CREATE FUNCTION taskiem_push_device_ended(p_user uuid, p_device uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.device_id = p_device AND s.revoked_at > now() - interval '5 minutes')
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_push_device_ended(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_push_device_ended(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_push_device_ended(uuid, uuid) TO taskiem_app;

-- The phones and browsers of the person in scope that only their
-- businesses notify, each once: a change to the account, or to their work,
-- is told on those too.
GRANT SELECT (endpoint, endpoint_hash, p256dh, auth, preview, draws) ON push_subscriptions TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_push_elsewhere()
RETURNS TABLE (id uuid, user_id uuid, kind text, endpoint text, p256dh text, auth text, preview boolean, platform text, kinds text[], draws smallint, device_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT ON (b.endpoint_hash) b.id, b.user_id, b.kind, b.endpoint, b.p256dh, b.auth, b.preview, b.platform, b.kinds, b.draws, b.device_id
    FROM push_subscriptions b
   WHERE b.user_id = taskiem_person_scope() AND b.tenant_id IS NOT NULL
     AND NOT EXISTS (SELECT 1 FROM push_subscriptions y WHERE y.user_id = b.user_id AND y.tenant_id IS NULL AND y.endpoint_hash = b.endpoint_hash)
   ORDER BY b.endpoint_hash, b.last_ok_at DESC NULLS LAST, b.id
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_push_elsewhere() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_push_elsewhere() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_push_elsewhere() TO taskiem_app;

-- As 02420, with the new groups: money out, what is due, bookings and
-- payslips are with orders and money, ratings with customers.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' OR p_group LIKE 'rating:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'work:%' OR p_group LIKE 'plan:%' THEN 'alerts'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money' OR p_group LIKE 'money_in:%'
      OR p_group LIKE 'money_out:%' OR p_group LIKE 'money_failed:%' OR p_group LIKE 'due:%' OR p_group LIKE 'booking:%' OR p_group LIKE 'payslip:%'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd

-- How each payment a business sent ended, for its people to be told: a
-- payment (to a person, or a purchase), or a bill of a linked business.
-- Written in the transaction that ended it (as you_payment_ends, 01000),
-- so an end is told even when the server stops right after.
CREATE TABLE business_payment_ends (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  payment_id      uuid REFERENCES payments(id) ON DELETE CASCADE,
  bill_payment_id uuid REFERENCES bill_payments(id) ON DELETE CASCADE,
  -- cancelled: a list's payment let go, which may have been the last the
  -- list waited for.
  status          text NOT NULL CHECK (status IN ('paid', 'failed', 'unknown', 'reversed', 'rejected', 'cancelled')),
  amount_kobo     bigint NOT NULL CHECK (amount_kobo > 0),
  -- Paid from an owner's own saved account: told to owners only.
  personal        boolean NOT NULL DEFAULT false,
  at              timestamptz NOT NULL DEFAULT now(),
  told_at         timestamptz,
  -- Told among the day's payments sent, which add up.
  said            boolean NOT NULL DEFAULT false,
  CHECK ((payment_id IS NULL) <> (bill_payment_id IS NULL))
);
CREATE UNIQUE INDEX business_payment_ends_payment ON business_payment_ends (payment_id, status) WHERE payment_id IS NOT NULL;
CREATE UNIQUE INDEX business_payment_ends_bill ON business_payment_ends (bill_payment_id, status) WHERE bill_payment_id IS NOT NULL;
CREATE INDEX business_payment_ends_due ON business_payment_ends (tenant_id) WHERE told_at IS NULL;
CREATE INDEX business_payment_ends_said ON business_payment_ends (tenant_id, told_at) WHERE said;
ALTER TABLE business_payment_ends ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_payment_ends FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON business_payment_ends TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON business_payment_ends TO taskiem_app;
CREATE POLICY dispatch ON business_payment_ends FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, told_at) ON business_payment_ends TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION business_payment_ended() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status IS NOT DISTINCT FROM OLD.status OR EXISTS (SELECT 1 FROM money_spaces m WHERE m.tenant_id = NEW.tenant_id) THEN
    RETURN NULL;
  END IF;
  IF NEW.status IN ('paid', 'failed', 'unknown', 'reversed', 'rejected') OR (NEW.status = 'cancelled' AND NEW.batch_id IS NOT NULL) THEN
    INSERT INTO business_payment_ends (tenant_id, payment_id, status, amount_kobo, personal)
    VALUES (NEW.tenant_id, NEW.id, NEW.status, NEW.amount_kobo, NEW.personal) ON CONFLICT DO NOTHING;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER business_payment_ended AFTER UPDATE OF status ON payments FOR EACH ROW EXECUTE FUNCTION business_payment_ended();

-- +goose StatementBegin
CREATE FUNCTION business_bill_payment_ended() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status AND NEW.status IN ('paid', 'failed', 'unknown', 'rejected') THEN
    INSERT INTO business_payment_ends (tenant_id, bill_payment_id, status, amount_kobo)
    VALUES (NEW.tenant_id, NEW.id, NEW.status, NEW.amount_kobo) ON CONFLICT DO NOTHING;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER business_bill_payment_ended AFTER UPDATE OF status ON bill_payments FOR EACH ROW EXECUTE FUNCTION business_bill_payment_ended();

-- The businesses with an end to tell: ids only, in no order, so ones whose
-- list is still on its way never keep the others waiting.
-- +goose StatementBegin
CREATE FUNCTION taskiem_business_payment_ends_due(p_limit int)
RETURNS SETOF uuid LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT e.tenant_id FROM business_payment_ends e WHERE e.told_at IS NULL GROUP BY e.tenant_id ORDER BY random() LIMIT GREATEST(LEAST(p_limit, 500), 1)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_business_payment_ends_due(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_business_payment_ends_due(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_business_payment_ends_due(int) TO taskiem_app;

-- What a morning's reminder told of: a bill the day before it is due and
-- once when it is late, an invoice once when it is late. One whose day is
-- moved is told for the new day.
CREATE TABLE due_told (
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  what      text NOT NULL CHECK (what IN ('bill_tomorrow', 'bill_late', 'invoice_late')),
  ref       uuid NOT NULL,
  due_on    date NOT NULL,
  told_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, what, ref, due_on)
);
ALTER TABLE due_told ENABLE ROW LEVEL SECURITY;
ALTER TABLE due_told FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON due_told TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON due_told TO taskiem_app;
CREATE POLICY dispatch ON due_told FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, what, ref, due_on) ON due_told TO taskiem_dispatch;
GRANT SELECT (status, pay_by) ON bills TO taskiem_dispatch;

-- The businesses with a bill due tomorrow, or a bill or an invoice that
-- fell due in the last three days, not told of yet: ids only.
-- +goose StatementBegin
CREATE FUNCTION taskiem_due_tenants(p_today date)
RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT b.tenant_id FROM bills b
   WHERE b.status NOT IN ('paid', 'void') AND NOT b.voided AND b.pay_by IS NULL AND (b.due_on = p_today + 1 OR b.due_on BETWEEN p_today - 3 AND p_today - 1)
     AND NOT EXISTS (SELECT 1 FROM due_told d WHERE d.tenant_id = b.tenant_id AND d.ref = b.id AND d.due_on = b.due_on
       AND d.what = CASE WHEN b.due_on > p_today THEN 'bill_tomorrow' ELSE 'bill_late' END)
  UNION
  SELECT DISTINCT i.tenant_id FROM customer_invoices i
   WHERE i.status IN ('sent', 'part_paid', 'overdue') AND i.kind = 'invoice' AND i.pay_by IS NULL AND i.due_on BETWEEN p_today - 3 AND p_today - 1
     AND NOT EXISTS (SELECT 1 FROM due_told d WHERE d.tenant_id = i.tenant_id AND d.ref = i.id AND d.due_on = i.due_on AND d.what = 'invoice_late')
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_due_tenants(date) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_due_tenants(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_due_tenants(date) TO taskiem_app;

-- The morning's money on phones, told once a day, whichever chat apps the
-- summary also goes to; and the businesses with a phone that takes it.
ALTER TABLE money_digests DROP CONSTRAINT money_digests_kind_check;
ALTER TABLE money_digests ADD CONSTRAINT money_digests_kind_check CHECK (kind IN ('daily', 'monthly', 'sales_evening', 'weekly', 'daily_push'));
-- +goose StatementBegin
CREATE FUNCTION taskiem_push_summary_tenants()
RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT s.tenant_id FROM push_subscriptions s WHERE s.tenant_id IS NOT NULL AND 'summary' = ANY (s.kinds)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_push_summary_tenants() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_push_summary_tenants() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_push_summary_tenants() TO taskiem_app;

-- What was told goes with a business that is removed (02210).
GRANT SELECT, DELETE ON business_payment_ends, due_told, money_in_notices TO taskiem_closing;
CREATE POLICY closing ON business_payment_ends TO taskiem_closing USING (true);
CREATE POLICY closing ON due_told TO taskiem_closing USING (true);
CREATE POLICY closing ON money_in_notices TO taskiem_closing USING (true);

-- +goose Down
DROP POLICY closing ON money_in_notices;
REVOKE SELECT, DELETE ON money_in_notices FROM taskiem_closing;
DROP FUNCTION taskiem_push_summary_tenants();
DELETE FROM money_digests WHERE kind = 'daily_push';
ALTER TABLE money_digests DROP CONSTRAINT money_digests_kind_check;
ALTER TABLE money_digests ADD CONSTRAINT money_digests_kind_check CHECK (kind IN ('daily', 'monthly', 'sales_evening', 'weekly'));
DROP FUNCTION taskiem_due_tenants(date);
REVOKE SELECT (status, pay_by) ON bills FROM taskiem_dispatch;
DROP TABLE due_told;
DROP FUNCTION taskiem_business_payment_ends_due(int);
DROP TRIGGER business_bill_payment_ended ON bill_payments;
DROP FUNCTION business_bill_payment_ended();
DROP TRIGGER business_payment_ended ON payments;
DROP FUNCTION business_payment_ended();
DROP TABLE business_payment_ends;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_push_kind(p_kind text, p_group text, p_link text) RETURNS text
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN p_group = 'changes' OR p_group LIKE 'changes:%' OR p_kind = 'run_finished' OR p_group LIKE 'msg:%' THEN NULL
    WHEN p_group LIKE 'react:%' OR p_group LIKE 'reaction%' THEN 'business'
    WHEN p_group LIKE 'customer:%' THEN 'customers'
    WHEN p_group LIKE 'approval:%' THEN 'approvals'
    WHEN p_group LIKE 'order:%' OR p_group LIKE 'bill:%' OR p_group LIKE 'reminder:%' OR p_group LIKE 'notice:%' OR p_group = 'money' OR p_group LIKE 'money_in:%'
      OR p_link LIKE '/bills%' OR p_link LIKE '/invoices%' OR p_link LIKE '/trade-orders%' OR p_link LIKE '/storefront/orders%' OR p_link LIKE '/purchases%' THEN 'orders'
    ELSE 'alerts'
  END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_push_elsewhere();
REVOKE SELECT (endpoint, endpoint_hash, p256dh, auth, preview, draws) ON push_subscriptions FROM taskiem_dispatch;
DROP FUNCTION taskiem_push_device_ended(uuid, uuid);
DELETE FROM push_outbox WHERE kind = 'summary';
ALTER TABLE push_outbox
  DROP CONSTRAINT push_outbox_kind_check,
  ADD CONSTRAINT push_outbox_kind_check CHECK (kind IN ('business', 'customers', 'orders', 'approvals', 'alerts', 'you', 'person', 'request', 'group', 'group_invite', 'test'));
UPDATE push_subscriptions SET kinds = array_remove(kinds, 'summary') WHERE 'summary' = ANY (kinds);
ALTER TABLE push_subscriptions
  DROP CONSTRAINT push_subscriptions_kinds_check,
  ADD CONSTRAINT push_subscriptions_kinds_check CHECK (kinds <@ ARRAY['business', 'customers', 'orders', 'approvals', 'alerts', 'you']);
