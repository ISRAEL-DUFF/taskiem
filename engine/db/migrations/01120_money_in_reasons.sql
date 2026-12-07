-- Money in that is not for an invoice, phase 1 (docs/spec/
-- money-in-not-for-an-invoice.md 7.1, 9; settled with the founder on 6
-- December 2026).
--
-- money_entry_reasons: what a person said money in was when it was not
-- for an invoice, an order or a sale ("Owner's money", "A loan", "From
-- our own account", "A sale with no invoice", "Not ours: to send back",
-- or Other in the business's own words), for the whole of what was left
-- of it or a part. Append-only as matches are: undone by a row naming it
-- (undoes), never changed, but for being copied to the kept money_matches
-- table (mirrored_at, once) and, for money to send back, being sent back
-- once (sent_back_*, then copied once more: sent_back_mirrored_at).
--
-- An explanation counts like a match: taskiem_money_entry_counted adds
-- the explanations not undone, so what is left of a payment
-- (taskiem_money_entry_left), To match, leaks and splits follow, and the
-- 00213 part trigger, which every match and explanation goes through
-- under the payment's lock, refuses matches and explanations that would
-- add up to more than the payment counts for.
--
-- money_in_words: the business's own words for Other, offered again as
-- quick choices, its most used first.
--
-- money_in_rules: standing rules for a payer ("always treat money from
-- this payer as a loan"), made by an owner. Phase 4 marks money with them;
-- the table is here so an explanation can name the rule that made it.
--
-- money_match_state gains the state explained (nothing left after
-- matches and explanations, at least one explanation), and
-- payer_customers: the customers the payer was remembered for when
-- matching looked at the money (payer memory is sealed, so the leak rule
-- reads it from here).
--
-- taskiem_money_could_be_owed says why money in could be owed (the four
-- cases of 5.1), or NULL: the leak rule and To match's "Could be owed"
-- read it.
-- +goose Up
CREATE TABLE money_in_rules (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  reason      text NOT NULL CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other')),
  words       text NOT NULL DEFAULT '' CHECK (length(words) <= 60),
  note        text NOT NULL DEFAULT '' CHECK (length(note) <= 120),
  by_account  text CHECK (length(by_account) <= 200),
  by_name     text CHECK (length(by_name) <= 200),
  created_by  text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  stopped_at  timestamptz,
  stopped_by  text,
  CHECK ((by_account IS NULL) <> (by_name IS NULL)),
  CHECK ((reason = 'other') = (words <> ''))
);
CREATE INDEX money_in_rules_open ON money_in_rules (tenant_id) WHERE stopped_at IS NULL;
ALTER TABLE money_in_rules ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_rules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_rules TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_in_rules TO taskiem_app;
GRANT UPDATE (stopped_at, stopped_by) ON money_in_rules TO taskiem_app;

CREATE TABLE money_entry_reasons (
  id                     uuid PRIMARY KEY,
  tenant_id              uuid NOT NULL REFERENCES tenants(id),
  entry_id               uuid NOT NULL REFERENCES money_entries(id),
  reason                 text NOT NULL CHECK (reason IN ('owner_money', 'loan', 'own_transfer', 'sale', 'not_ours', 'other')),
  words                  text NOT NULL DEFAULT '' CHECK (length(words) <= 60),
  amount_kobo            bigint NOT NULL CHECK (amount_kobo > 0),
  note                   text NOT NULL DEFAULT '' CHECK (length(note) <= 120),
  how                    text NOT NULL CHECK (how IN ('person', 'recognised', 'rule')),
  rule_id                uuid REFERENCES money_in_rules(id),
  by                     text NOT NULL CHECK (length(by) <= 200),
  undoes                 uuid REFERENCES money_entry_reasons(id),
  -- Money to send back, sent back: the payout or refund that sent it (a
  -- money log entry going out), or a person's word ("sent from my bank").
  sent_back_entry        uuid REFERENCES money_entries(id),
  sent_back_note         text CHECK (length(sent_back_note) <= 120),
  sent_back_by           text CHECK (length(sent_back_by) <= 200),
  sent_back_at           timestamptz,
  mirrored_at            timestamptz,
  sent_back_mirrored_at  timestamptz,
  created_at             timestamptz NOT NULL DEFAULT now(),
  CHECK ((reason = 'other') = (words <> '')),
  CHECK ((how = 'rule') = (rule_id IS NOT NULL)),
  CHECK (sent_back_at IS NULL OR reason = 'not_ours' AND undoes IS NULL AND sent_back_by IS NOT NULL
         AND (sent_back_entry IS NOT NULL OR sent_back_note IS NOT NULL)),
  CHECK (sent_back_mirrored_at IS NULL OR sent_back_at IS NOT NULL)
);
CREATE INDEX money_entry_reasons_entry ON money_entry_reasons (entry_id);
CREATE INDEX money_entry_reasons_tenant ON money_entry_reasons (tenant_id, created_at DESC);
-- An explanation is undone once.
CREATE UNIQUE INDEX money_entry_reasons_undone_once ON money_entry_reasons (undoes) WHERE undoes IS NOT NULL;
CREATE INDEX money_entry_reasons_unmirrored ON money_entry_reasons (created_at)
  WHERE mirrored_at IS NULL OR sent_back_at IS NOT NULL AND sent_back_mirrored_at IS NULL;
CREATE INDEX money_entry_reasons_to_send_back ON money_entry_reasons (tenant_id) WHERE reason = 'not_ours' AND undoes IS NULL AND sent_back_at IS NULL;
ALTER TABLE money_entry_reasons ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_entry_reasons FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_entry_reasons TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_entry_reasons TO taskiem_app;
GRANT UPDATE (mirrored_at, sent_back_entry, sent_back_note, sent_back_by, sent_back_at, sent_back_mirrored_at) ON money_entry_reasons TO taskiem_app;

-- Nothing about an explanation ever changes but: being copied (once),
-- being sent back (once, all its sent_back columns together), and that
-- being copied (once).
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_entry_reason_kept() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  moving constant text[] := ARRAY['mirrored_at', 'sent_back_entry', 'sent_back_note', 'sent_back_by', 'sent_back_at', 'sent_back_mirrored_at'];
BEGIN
  IF (to_jsonb(NEW) - moving) IS DISTINCT FROM (to_jsonb(OLD) - moving)
     OR OLD.mirrored_at IS NOT NULL AND NEW.mirrored_at IS DISTINCT FROM OLD.mirrored_at
     OR OLD.sent_back_mirrored_at IS NOT NULL AND NEW.sent_back_mirrored_at IS DISTINCT FROM OLD.sent_back_mirrored_at
     OR OLD.sent_back_at IS NOT NULL AND (NEW.sent_back_at IS DISTINCT FROM OLD.sent_back_at OR NEW.sent_back_entry IS DISTINCT FROM OLD.sent_back_entry
        OR NEW.sent_back_note IS DISTINCT FROM OLD.sent_back_note OR NEW.sent_back_by IS DISTINCT FROM OLD.sent_back_by)
     OR NEW.sent_back_at IS NULL AND (NEW.sent_back_entry IS NOT NULL OR NEW.sent_back_note IS NOT NULL OR NEW.sent_back_by IS NOT NULL) THEN
    RAISE EXCEPTION 'what money was is never changed; undo it instead' USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER money_entry_reason_kept BEFORE UPDATE ON money_entry_reasons
  FOR EACH ROW EXECUTE FUNCTION taskiem_money_entry_reason_kept();
-- An explanation is a part of its payment: never more in all than it
-- counts for, checked under the payment's lock (00213).
CREATE TRIGGER money_entry_reason_part BEFORE INSERT ON money_entry_reasons
  FOR EACH ROW EXECUTE FUNCTION taskiem_money_entry_part();

CREATE TABLE money_in_words (
  tenant_id     uuid NOT NULL REFERENCES tenants(id),
  folded        text NOT NULL CHECK (length(folded) BETWEEN 1 AND 60),
  words         text NOT NULL CHECK (length(words) BETWEEN 1 AND 60),
  uses          int NOT NULL DEFAULT 1 CHECK (uses >= 0),
  hidden        boolean NOT NULL DEFAULT false,
  last_used_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, folded)
);
ALTER TABLE money_in_words ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_words FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_words TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_in_words TO taskiem_app;
GRANT UPDATE (words, uses, hidden, last_used_at) ON money_in_words TO taskiem_app;

ALTER TABLE money_match_state DROP CONSTRAINT money_match_state_state_check;
ALTER TABLE money_match_state ADD CONSTRAINT money_match_state_state_check CHECK (state IN ('matched', 'suggested', 'unmatched', 'explained'));
ALTER TABLE money_match_state ADD COLUMN payer_customers text[] NOT NULL DEFAULT '{}' CHECK (cardinality(payer_customers) <= 50);

-- What an entry counts towards now: its matches, sales and riders' parts,
-- and its explanations not undone.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_entry_counted(p_entry uuid) RETURNS bigint
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT COALESCE((SELECT sum(p.amount_kobo) FROM customer_invoice_payments p WHERE p.entry_id = p_entry AND p.undoes IS NULL
                     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)), 0)
       + COALESCE((SELECT sum(p.amount_kobo) FROM storefront_order_payments p WHERE p.entry_id = p_entry AND p.undoes IS NULL
                     AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)), 0)
       + COALESCE((SELECT sum(x.amount_kobo) FROM stock_sales x WHERE x.entry_id = p_entry), 0)
       + COALESCE((SELECT sum(r.amount_kobo) FROM rider_remittance_parts r WHERE r.entry_id = p_entry), 0)
       + COALESCE((SELECT sum(x.amount_kobo) FROM money_entry_reasons x WHERE x.entry_id = p_entry AND x.undoes IS NULL
                     AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = x.id)), 0)
$$;
-- +goose StatementEnd
-- A definer the dispatch role owns (taskiem_public_school_family_students,
-- 00216) works out a customer's credit through it; and the copy to
-- money_matches finds the tenants with explanations to copy.
CREATE POLICY dispatch ON money_entry_reasons FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (id, tenant_id, entry_id, amount_kobo, undoes, mirrored_at, sent_back_at, sent_back_mirrored_at) ON money_entry_reasons TO taskiem_dispatch;

-- Tenants with matches or explanations to copy to money_matches.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_unmirrored_payment_tenants()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.tenant_id FROM customer_invoice_payments p WHERE p.mirrored_at IS NULL
  UNION
  SELECT o.tenant_id FROM storefront_order_payments o WHERE o.mirrored_at IS NULL
  UNION
  SELECT x.tenant_id FROM money_entry_reasons x WHERE x.mirrored_at IS NULL OR x.sent_back_at IS NOT NULL AND x.sent_back_mirrored_at IS NULL
$$;
-- +goose StatementEnd

-- Why money in could be owed (5.1), or NULL: an open suggestion for it;
-- an open invoice sent before it came with exactly what is left of it
-- due (or, taking part payments, more), or an order placed before it
-- waiting for exactly that; the payer remembered for a customer with an
-- invoice or order open; or matching held it (a credit naming a
-- customer's account with the wrong number or reference: not money that
-- went back, nor money in another currency). Under the caller's tenant
-- scope, as every query of the app.
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_could_be_owed(p_entry uuid) RETURNS text
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  WITH e AS (
    SELECT e.id, e.tenant_id, COALESCE(e.occurred_at, e.recorded_at) AS at, taskiem_money_entry_left(e.id) AS left_kobo
      FROM money_entries e WHERE e.id = p_entry AND e.currency = 'NGN'
  ), s AS (
    SELECT s.held_reason, s.payer_customers FROM money_match_state s WHERE s.entry_id = p_entry
  )
  SELECT COALESCE(
    (SELECT 'Matching held it: ' || s.held_reason || '.' FROM s
      WHERE s.held_reason IS NOT NULL AND s.held_reason NOT LIKE 'the money went back%' AND s.held_reason NOT LIKE 'part of this payment went back%'
        AND s.held_reason NOT LIKE 'paid in %'),
    (SELECT 'It could be for ' || COALESCE(i.number, o.reference) || ' (Taskiem suggested it).'
       FROM money_suggestions g LEFT JOIN customer_invoices i ON i.id = g.invoice_id LEFT JOIN storefront_orders o ON o.id = g.order_id
      WHERE g.entry_id = p_entry AND g.status = 'open' ORDER BY g.score DESC, g.created_at LIMIT 1),
    (SELECT 'It could be for ' || i.number || CASE WHEN i.total_kobo - i.paid_kobo = e.left_kobo THEN ' (the same amount is due).' ELSE ' (it takes part payments).' END
       FROM e JOIN customer_invoices i ON i.tenant_id = e.tenant_id
      WHERE i.status IN ('sent', 'part_paid', 'overdue') AND i.sent_at <= e.at AND e.left_kobo > 0
        AND (i.total_kobo - i.paid_kobo = e.left_kobo OR i.allow_part_payments AND e.left_kobo < i.total_kobo - i.paid_kobo)
      ORDER BY i.total_kobo - i.paid_kobo = e.left_kobo DESC, i.sent_at DESC LIMIT 1),
    (SELECT 'It could be for order ' || o.reference || ' (the same amount is due).'
       FROM e JOIN storefront_orders o ON o.tenant_id = e.tenant_id
      WHERE o.created_at <= e.at AND e.left_kobo > 0
        AND (o.pay_to_kobo IS NOT NULL AND o.status NOT IN ('refunded', 'refund_due', 'cancelled', 'declined', 'expired')
          OR o.pay_to_kobo IS NULL AND o.paid_at IS NULL AND o.kind NOT IN ('enquiry', 'callback') AND COALESCE(o.deposit_kobo, o.total_kobo) >= 100
          AND (o.status = 'awaiting_payment' OR o.payment = 'none' AND o.status IN ('received', 'accepted')
            OR o.payment = 'on_delivery' AND o.status IN ('received', 'accepted', 'dispatched', 'on_the_way', 'arrived')))
        AND CASE WHEN o.pay_to_kobo IS NOT NULL THEN GREATEST(o.pay_to_kobo - o.paid_kobo, 0)
                 WHEN o.paid_at IS NULL THEN GREATEST(COALESCE(o.deposit_kobo, o.total_kobo) - o.paid_kobo, 0) ELSE 0 END = e.left_kobo
      ORDER BY o.created_at DESC LIMIT 1),
    (SELECT 'The payer paid before for a customer who still owes.' FROM e, s
      WHERE cardinality(s.payer_customers) > 0 AND e.left_kobo > 0
        AND (EXISTS (SELECT 1 FROM customer_invoices i WHERE i.tenant_id = e.tenant_id AND i.customer_id = ANY (s.payer_customers)
                      AND i.status IN ('sent', 'part_paid', 'overdue'))
          OR EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = e.tenant_id AND o.subject_id = ANY (s.payer_customers)
                      AND o.paid_at IS NULL AND o.status = 'awaiting_payment')))
  )
$$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION taskiem_money_could_be_owed(uuid) TO taskiem_app;

-- +goose Down
REVOKE EXECUTE ON FUNCTION taskiem_money_could_be_owed(uuid) FROM taskiem_app;
DROP FUNCTION taskiem_money_could_be_owed(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_unmirrored_payment_tenants()
RETURNS TABLE (tenant_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT p.tenant_id FROM customer_invoice_payments p WHERE p.mirrored_at IS NULL
  UNION
  SELECT o.tenant_id FROM storefront_order_payments o WHERE o.mirrored_at IS NULL
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_money_entry_counted(p_entry uuid) RETURNS bigint
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT COALESCE((SELECT sum(p.amount_kobo) FROM customer_invoice_payments p WHERE p.entry_id = p_entry AND p.undoes IS NULL
                     AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)), 0)
       + COALESCE((SELECT sum(p.amount_kobo) FROM storefront_order_payments p WHERE p.entry_id = p_entry AND p.undoes IS NULL
                     AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)), 0)
       + COALESCE((SELECT sum(x.amount_kobo) FROM stock_sales x WHERE x.entry_id = p_entry), 0)
       + COALESCE((SELECT sum(r.amount_kobo) FROM rider_remittance_parts r WHERE r.entry_id = p_entry), 0)
$$;
-- +goose StatementEnd
REVOKE SELECT (id, tenant_id, entry_id, amount_kobo, undoes, mirrored_at, sent_back_at, sent_back_mirrored_at) ON money_entry_reasons FROM taskiem_dispatch;
DROP POLICY dispatch ON money_entry_reasons;
UPDATE money_match_state SET state = 'matched' WHERE state = 'explained';
ALTER TABLE money_match_state DROP COLUMN payer_customers;
ALTER TABLE money_match_state DROP CONSTRAINT money_match_state_state_check;
ALTER TABLE money_match_state ADD CONSTRAINT money_match_state_state_check CHECK (state IN ('matched', 'suggested', 'unmatched'));
DROP TABLE money_in_words;
DROP TRIGGER money_entry_reason_part ON money_entry_reasons;
DROP TRIGGER money_entry_reason_kept ON money_entry_reasons;
DROP FUNCTION taskiem_money_entry_reason_kept();
DROP TABLE money_entry_reasons;
DROP TABLE money_in_rules;
