-- Closing a business (docs/operator-console.md#close-a-business, decision
-- 0090): it stops at once, can be opened again for 30 days, and then what
-- it kept on Taskiem is removed but for its books (engine/db/closing_kept.tsv).
-- +goose Up
CREATE TABLE tenant_closings (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES tenants (id),
  reason        text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  closed_by     text NOT NULL,
  closed_at     timestamptz NOT NULL DEFAULT now(),
  was_suspended_by text CHECK (was_suspended_by IN ('partner', 'operator')), -- reopened, it stays suspended, by whom it was
  remove_at     timestamptz NOT NULL,
  reminded_at   timestamptz,
  try_at        timestamptz NOT NULL,   -- when the job looks at it next
  held          text CHECK (length(held) <= 300), -- why its data is not removed yet
  started_at    timestamptz,            -- its data began to go: no way back
  removed_at    timestamptz,
  reopened_at   timestamptz,
  reopened_by   text,
  reopened_why  text CHECK (length(reopened_why) BETWEEN 1 AND 500),
  CHECK (num_nonnulls(reopened_at, reopened_by, reopened_why) IN (0, 3)),
  CHECK (reopened_at IS NULL OR started_at IS NULL),
  CHECK (removed_at IS NULL OR started_at IS NOT NULL)
);
CREATE UNIQUE INDEX tenant_closings_standing ON tenant_closings (tenant_id) WHERE reopened_at IS NULL;
CREATE INDEX tenant_closings_due ON tenant_closings (try_at) WHERE reopened_at IS NULL AND removed_at IS NULL;
ALTER TABLE tenant_closings ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_closings FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON tenant_closings TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON tenant_closings TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON tenant_closings FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON tenant_closings TO taskiem_dispatch;

-- The role that removes a closed business's rows, and nothing else does: no
-- login is a member of it, and its two functions take a closing that is due.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'taskiem_closing') THEN
    CREATE ROLE taskiem_closing NOLOGIN NOBYPASSRLS;
  END IF;
  IF NOT (SELECT rolsuper FROM pg_roles WHERE rolname = current_user) AND NOT pg_has_role(current_user, 'taskiem_closing', 'MEMBER') THEN
    EXECUTE format('GRANT taskiem_closing TO %I', current_user);
  END IF;
  GRANT taskiem_dispatch TO taskiem_closing;
  GRANT USAGE ON SCHEMA public TO taskiem_closing;
  -- Destroying a person's key drops their number's index (taskiem_phone_index_erased).
  GRANT SELECT (id, tenant_id, subject_id) ON storefront_orders TO taskiem_closing;
  FOR t IN SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
            WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition LOOP
    -- Kept, each with its reason in closing_kept.tsv.
    CONTINUE WHEN t = ANY (ARRAY[
    'audit_log', 'audit_anchors', 'audit_chain_heads', 'secret_reads', 'secret_read_digests', 'support_access',
    'support_access_looks', 'staff_notes', 'support_cases', 'limit_raises', 'tenant_verifications', 'tenant_verifications_removed',
    'page_reports', 'customer_reports', 'moderation_checks', 'payout_holds', 'money_alarms', 'frozen_accounts',
    'owner_replacements', 'tenant_closings', 'subscriptions', 'invoices', 'billing_payments', 'billing_notices',
    'billing_webhook_receipts', 'usage_snapshots', 'tenant_usage', 'tenant_limits', 'tenant_limit_hits', 'container_usage',
    'customer_message_charges', 'whatsapp_template_usage', 'voice_deleted_use', 'money_entries', 'money_entry_reasons', 'money_reversals',
    'money_settlements', 'money_settlement_payments', 'money_fee_rates', 'money_in_rules', 'spend_labels', 'bills',
    'bill_payments', 'payments', 'payment_batches', 'payment_bills', 'you_pays', 'you_payment_ends',
    'wallet_transfers_in', 'wallet_accounts', 'customer_invoices', 'customer_invoice_payments', 'customer_invoice_amendments', 'customer_invoice_accounts',
    'customer_receipts', 'customer_credit_notes', 'customer_doc_counters', 'invoice_customers', 'invoice_customer_links', 'payment_claims',
    'customer_accounts', 'suppliers', 'purchase_orders', 'purchase_lines', 'purchase_payments', 'purchase_receipts',
    'supplier_items', 'stock_sales', 'stock_items', 'storefront_orders', 'storefront_order_payments', 'storefront_order_steps',
    'order_item_removals', 'order_part_refunds', 'storefronts', 'storefront_fronts', 'storefront_actions', 'business_places',
    'riders', 'deliveries', 'rider_payouts', 'rider_remittances', 'rider_remittance_parts', 'school_receipts',
    'school_receipt_counters', 'school_daily_closes', 'school_close_entries', 'school_terms', 'school_sessions', 'school_classes',
    'school_subjects', 'school_students', 'school_families', 'school_enrollments', 'school_fee_items', 'school_term_invoices',
    'school_term_invoicings', 'school_discounts', 'school_student_accounts', 'link_messages', 'link_message_edits', 'link_message_reactions',
    'link_conversations', 'link_orders', 'link_notices', 'link_offers', 'link_blind_requests', 'tenant_keys',
    'tenant_byok_keys', 'subject_keys']);
    EXECUTE format('GRANT SELECT, DELETE ON %I TO taskiem_closing', t);
    EXECUTE format('CREATE POLICY closing ON %I TO taskiem_closing USING (true)', t);
  END LOOP;
  FOREACH t IN ARRAY ARRAY['tenants', 'subject_keys', 'tenant_keys', 'tenant_byok_keys', 'storefronts', 'storefront_actions', 'school_score_uploads', 'riders', 'subscriptions',
                           'business_links', 'whatsapp_contacts', 'telegram_contacts', 'slack_contacts'] LOOP
    IF t <> 'school_score_uploads' THEN
      EXECUTE format('CREATE POLICY closing_change ON %I TO taskiem_closing USING (true) WITH CHECK (true)', t);
    END IF;
    EXECUTE format('GRANT SELECT, UPDATE ON %I TO taskiem_closing', t);
  END LOOP;
  -- What it owed Taskiem is dropped, or paying it would start its plan again.
  CREATE POLICY closing_change ON invoices TO taskiem_closing USING (true) WITH CHECK (true);
  GRANT SELECT (tenant_id, status), UPDATE (status, closed_reason) ON invoices TO taskiem_closing;
  FOREACH t IN ARRAY ARRAY['people_baskets', 'explore_featured'] LOOP
    EXECUTE format('CREATE POLICY closing ON %I TO taskiem_closing USING (true)', t);
    EXECUTE format('GRANT SELECT, DELETE ON %I TO taskiem_closing', t);
  END LOOP;
END
$$;

CREATE FUNCTION taskiem_closing_stands(p_tenant uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM tenant_closings c WHERE c.tenant_id = p_tenant AND c.reopened_at IS NULL)
$$;

-- Records the closing. The caller suspends the business in this transaction.
CREATE FUNCTION taskiem_ops_closing_open(p_tenant uuid, p_reason text, p_by text, p_wait interval)
RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_status text; v_held text; v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT t.status, CASE WHEN t.status = 'suspended' THEN COALESCE(t.suspended_by, 'operator') END INTO v_status, v_held FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal' AND t.status <> 'deleted';
  IF v_status IS NULL THEN
    RAISE EXCEPTION 'no such organisation' USING ERRCODE = 'P0002';
  ELSIF EXISTS (SELECT 1 FROM tenants x WHERE x.parent_id = p_tenant AND x.status <> 'deleted') THEN
    RAISE EXCEPTION 'it has businesses under it: close those first' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = p_tenant AND taskiem_person_lawful(m.user_id)) THEN
    RAISE EXCEPTION 'a legal demand about someone in it is open: its data stays until that is answered' USING ERRCODE = '55000';
  END IF;
  INSERT INTO tenant_closings (tenant_id, reason, closed_by, was_suspended_by, remove_at, try_at)
    VALUES (p_tenant, p_reason, p_by, v_held, now() + p_wait, now() + p_wait - interval '7 days') RETURNING id INTO v_id;
  RETURN v_id;
END $$;

-- Opens it again, and says who had suspended it before, or nobody (empty).
-- Null: no closing stands.
CREATE FUNCTION taskiem_ops_closing_reopen(p_tenant uuid, p_why text, p_by text)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE c tenant_closings;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT * INTO c FROM tenant_closings x WHERE x.tenant_id = p_tenant AND x.reopened_at IS NULL FOR UPDATE;
  IF c.started_at IS NOT NULL THEN
    RAISE EXCEPTION 'its data has been removed: it cannot be opened again' USING ERRCODE = '55000';
  END IF;
  UPDATE tenant_closings SET reopened_at = now(), reopened_by = p_by, reopened_why = p_why WHERE id = c.id;
  RETURN CASE WHEN c.id IS NOT NULL THEN COALESCE(c.was_suspended_by, '') END;
END $$;

-- A business's, the newest first; or, with null, all that stand and are not done.
CREATE FUNCTION taskiem_ops_closings(p_tenant uuid)
RETURNS TABLE (tenant_id uuid, name text, reason text, closed_by text, closed_at timestamptz, remove_at timestamptz, held text, started_at timestamptz, removed_at timestamptz,
               reopened_at timestamptz, reopened_by text, reopened_why text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.tenant_id, t.name, c.reason, c.closed_by, c.closed_at, c.remove_at, c.held, c.started_at, c.removed_at, c.reopened_at, c.reopened_by, c.reopened_why
    FROM tenant_closings c JOIN tenants t ON t.id = c.tenant_id
   WHERE c.tenant_id = p_tenant OR p_tenant IS NULL AND c.reopened_at IS NULL AND c.removed_at IS NULL
   ORDER BY c.closed_at DESC LIMIT 200;
END $$;

-- Takes the next one there is something to do for, for ten minutes: 'remind'
-- a week before, then 'remove'.
CREATE FUNCTION taskiem_closing_next()
RETURNS TABLE (id uuid, tenant_id uuid, name text, what text, remove_at timestamptz, started boolean)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE c tenant_closings;
BEGIN
  SELECT * INTO c FROM tenant_closings x WHERE x.reopened_at IS NULL AND x.removed_at IS NULL AND x.try_at <= now() ORDER BY x.try_at LIMIT 1 FOR UPDATE SKIP LOCKED;
  IF c.id IS NULL THEN RETURN; END IF;
  IF c.remove_at > now() THEN
    UPDATE tenant_closings SET reminded_at = now(), try_at = c.remove_at WHERE tenant_closings.id = c.id;
  ELSE
    UPDATE tenant_closings SET try_at = now() + interval '10 minutes' WHERE tenant_closings.id = c.id;
  END IF;
  RETURN QUERY SELECT c.id, c.tenant_id, t.name, CASE WHEN c.remove_at > now() THEN 'remind' ELSE 'remove' END, c.remove_at, c.started_at IS NOT NULL
    FROM tenants t WHERE t.id = c.tenant_id;
END $$;

-- Why it waits, and when to look again. True: that is new.
CREATE FUNCTION taskiem_closing_hold(p_id uuid, p_held text, p_again interval)
RETURNS boolean LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH was AS (SELECT c.id, c.held FROM tenant_closings c WHERE c.id = p_id AND c.reopened_at IS NULL AND c.removed_at IS NULL FOR UPDATE),
       now_ AS (UPDATE tenant_closings c SET held = p_held, try_at = now() + p_again FROM was WHERE c.id = was.id RETURNING was.held)
  SELECT EXISTS (SELECT 1 FROM now_ WHERE held IS DISTINCT FROM p_held)
$$;

-- Marks that its data begins to go. False: it was opened again meanwhile,
-- or a legal demand about someone in it came.
CREATE FUNCTION taskiem_closing_start(p_id uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM tenant_closings c JOIN memberships m ON m.tenant_id = c.tenant_id WHERE c.id = p_id AND c.started_at IS NULL AND taskiem_person_lawful(m.user_id)) THEN
    RETURN false;
  END IF;
  UPDATE tenant_closings c SET started_at = COALESCE(c.started_at, now()), held = NULL WHERE c.id = p_id AND c.reopened_at IS NULL AND c.removed_at IS NULL AND c.remove_at <= now();
  RETURN FOUND;
END $$;

-- Removes some of a started closing's rows from every table with the policy
-- closing, then destroys its people's keys. Called until it removes none;
-- blocked names the tables whose rows something still points at.
CREATE FUNCTION taskiem_closing_remove(p_id uuid, p_rows int)
RETURNS TABLE (removed bigint, blocked text[])
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v_tenant uuid; r record; n bigint;
BEGIN
  removed := 0;
  SELECT c.tenant_id INTO v_tenant FROM tenant_closings c WHERE c.id = p_id AND c.started_at IS NOT NULL AND c.removed_at IS NULL FOR UPDATE;
  IF v_tenant IS NULL THEN RETURN; END IF;
  UPDATE storefront_actions SET workflow_id = NULL WHERE tenant_id = v_tenant AND workflow_id IS NOT NULL;
  UPDATE school_score_uploads SET reading_id = NULL WHERE tenant_id = v_tenant AND reading_id IS NOT NULL;
  FOR r IN SELECT c.relname, c.relkind FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id'
            WHERE p.polname = 'closing' ORDER BY c.oid DESC LOOP
    BEGIN
      IF r.relkind = 'p' THEN -- run_events
        EXECUTE format('DELETE FROM %1$I WHERE tenant_id = $1 AND run_id IN (SELECT run_id FROM %1$I WHERE tenant_id = $1 LIMIT $2)', r.relname) USING v_tenant, p_rows;
      ELSE
        EXECUTE format('DELETE FROM %1$I WHERE ctid = ANY (ARRAY(SELECT ctid FROM %1$I WHERE tenant_id = $1 LIMIT $2)) AND tenant_id = $1', r.relname) USING v_tenant, p_rows;
      END IF;
      GET DIAGNOSTICS n = ROW_COUNT;
      removed := removed + n;
    EXCEPTION WHEN foreign_key_violation THEN
      blocked := blocked || r.relname::text;
    END;
  END LOOP;
  UPDATE subject_keys SET wrapped_key = NULL, shredded_at = now()
   WHERE tenant_id = v_tenant AND shredded_at IS NULL AND subject_id IN (SELECT k.subject_id FROM subject_keys k WHERE k.tenant_id = v_tenant AND k.shredded_at IS NULL LIMIT p_rows);
  GET DIAGNOSTICS n = ROW_COUNT;
  removed := removed + n;
  RETURN NEXT;
END $$;

-- The end of it: what is kept loses what is not of the books, its keys are
-- destroyed, and the business is deleted.
CREATE FUNCTION taskiem_closing_done(p_id uuid)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v uuid;
BEGIN
  UPDATE tenant_closings c SET removed_at = now(), held = NULL WHERE c.id = p_id AND c.started_at IS NOT NULL AND c.removed_at IS NULL RETURNING c.tenant_id INTO v;
  IF v IS NULL THEN
    RAISE EXCEPTION 'no such closing' USING ERRCODE = 'P0002';
  END IF;
  UPDATE storefronts SET status = 'closed', suspended_at = NULL, suspended_reason = NULL, suspended_by = NULL, status_before_suspension = NULL,
         draft = '{}', closed_message = NULL, catalogue_columns = '{}', services_columns = '{}', availability = '{}', review_note = NULL WHERE tenant_id = v;
  UPDATE riders SET active = false, bank = NULL, bank_shown = NULL WHERE tenant_id = v;
  UPDATE subscriptions SET status = 'cancelled', next_action_at = NULL, authorization_code = NULL, billing_email = NULL, card_brand = NULL, card_last4 = NULL, card_exp = NULL,
         updated_at = now(), updated_by = 'closing' WHERE tenant_id = v;
  UPDATE invoices SET status = 'void', closed_reason = 'the business was closed' WHERE tenant_id = v AND status IN ('open', 'uncollectible');
  UPDATE business_links SET status = 'ended', ended_by = v, ended_at = now() WHERE v IN (a_tenant, b_tenant) AND status IN ('requested', 'active');
  UPDATE whatsapp_contacts SET current_tenant = NULL WHERE current_tenant = v;
  UPDATE telegram_contacts SET current_tenant = NULL WHERE current_tenant = v;
  UPDATE slack_contacts SET current_tenant = NULL WHERE current_tenant = v;
  DELETE FROM people_baskets WHERE business_id = v;
  DELETE FROM explore_featured WHERE business = v;
  UPDATE tenant_keys SET wrapped_kek = '', retired_at = COALESCE(retired_at, now()), destroyed_at = COALESCE(destroyed_at, now()) WHERE tenant_id = v;
  UPDATE tenant_byok_keys SET credentials = '', config = '{}', status = 'retired', retired_at = COALESCE(retired_at, now()) WHERE tenant_id = v;
  UPDATE tenants SET status = 'deleted', brand = '{}' WHERE id = v;
  DELETE FROM discover_dirty WHERE tenant_id = v; -- which that asks for again: its listing is gone already
END $$;

CREATE OR REPLACE FUNCTION public.taskiem_data_table_kept_guard()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  kept text;
  tname text;
BEGIN
  IF current_user IN ('taskiem_dispatch', 'taskiem_closing') OR EXISTS (SELECT 1 FROM pg_roles WHERE rolname = current_user AND rolsuper) THEN
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;
  IF TG_TABLE_NAME = 'data_tables' THEN
    IF TG_OP = 'INSERT' THEN
      kept := NEW.kept_by;
      tname := NEW.name;
    ELSE
      kept := OLD.kept_by;
      tname := OLD.name;
      IF kept IS NULL AND TG_OP = 'UPDATE' THEN
        kept := NEW.kept_by;
      END IF;
    END IF;
  ELSE
    SELECT t.kept_by, t.name INTO kept, tname FROM data_tables t
     WHERE t.id = CASE WHEN TG_OP = 'DELETE' THEN OLD.table_id ELSE NEW.table_id END;
  END IF;
  IF kept IS NOT NULL THEN
    RAISE EXCEPTION 'the data table % is kept by Taskiem (%): it cannot be changed or deleted', tname, kept USING ERRCODE = '42501';
  END IF;
  IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_billing_due(p_now timestamp with time zone, p_limit integer)
 RETURNS TABLE(tenant_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.tenant_id FROM subscriptions s
   WHERE NOT taskiem_closing_stands(s.tenant_id) AND s.next_action_at IS NOT NULL AND s.next_action_at <= p_now
   ORDER BY s.next_action_at LIMIT p_limit
$function$;

-- Finding them: closed, whether or not its data is gone.
CREATE OR REPLACE FUNCTION taskiem_ops_find_businesses(p_query text, p_hosts text[], p_slugs text[], p_phone text, p_account text, p_filter text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, parent_id uuid, status text, created_at timestamptz, plan_id text, subscription_status text, pool text, kind text, found text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH q AS (SELECT lower(COALESCE(p_query, '')) AS q),
  -- What was typed whole, from the thing it is to the business.
  exact AS (
    SELECT DISTINCT ON (x.id) x.id, x.found FROM (
      SELECT q.q::uuid AS id, 'id' AS found, 1 AS n FROM q WHERE q.q ~ '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$'
      UNION ALL SELECT h.tenant_id, 'website', 2 FROM public_hosts h WHERE h.host = ANY (p_hosts)
      UNION ALL SELECT d.tenant_id, CASE WHEN d.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN d.verified_at IS NULL THEN 6 ELSE 2 END
        FROM storefront_domains d WHERE d.host = ANY (p_hosts) OR d.twin = ANY (p_hosts)
      UNION ALL SELECT e.tenant_id, CASE WHEN e.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN e.verified_at IS NULL THEN 6 ELSE 2 END
        FROM embed_sites e WHERE regexp_replace(e.origin, '^https?://', '') = ANY (p_hosts)
      UNION ALL SELECT s.tenant_id, 'page', 3 FROM storefronts s WHERE s.published_slug = ANY (p_slugs) OR s.slug = ANY (p_slugs)
      UNION ALL SELECT w.tenant_id, 'whatsapp', 4 FROM whatsapp_numbers w WHERE p_phone <> '' AND regexp_replace(w.display_number, '\D', '', 'g') = p_phone
      UNION ALL SELECT r.tenant_id, 'account', 5 FROM receive_money r WHERE p_account <> '' AND r.account_number = p_account) x
    ORDER BY x.id, x.n),
  hit AS (
    SELECT t.id, CASE
      WHEN q.q = '' THEN ''
      WHEN exact.found IS NOT NULL THEN exact.found
      -- What was typed, not a pattern: % and _ are themselves.
      WHEN strpos(lower(t.name), q.q) > 0 THEN 'name'
    END AS found
    FROM tenants t CROSS JOIN q LEFT JOIN exact ON exact.id = t.id
    WHERE t.kind <> 'personal' OR exact.found = 'id')
  SELECT t.id, t.name, t.parent_id, t.status, t.created_at, s.plan_id, s.status, taskiem_tenant_worker_pool(t.id), t.kind, hit.found
    FROM hit JOIN tenants t ON t.id = hit.id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE hit.found IS NOT NULL AND CASE COALESCE(p_filter, '')
     WHEN '' THEN true
     WHEN 'suspended' THEN t.status = 'suspended'
     WHEN 'closed' THEN taskiem_closing_stands(t.id)
     WHEN 'unpaid' THEN t.status <> 'deleted' AND s.status IN ('past_due', 'degraded')
     WHEN 'trial' THEN t.status <> 'deleted' AND s.status = 'trial'
     -- Over within a week, or already: what follows is theirs to choose.
     WHEN 'ending' THEN t.status = 'active' AND s.status = 'trial' AND s.trial_end <= now() + interval '7 days'
     -- Three days in, and never a sale, an order, an invoice or a run: of its
     -- own, or of a business under it, which its plan covers. Runs are read
     -- from the count of them, since a run's own record is not kept.
     WHEN 'stuck' THEN t.status = 'active' AND s.status = 'trial' AND t.created_at <= now() - interval '3 days'
       AND NOT EXISTS (SELECT 1 FROM agents a WHERE a.workspace_id = t.id)
       AND NOT EXISTS (SELECT 1 FROM tenants c WHERE (c.id = t.id OR c.parent_id = t.id) AND (
             EXISTS (SELECT 1 FROM stock_sales x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM storefront_orders x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM customer_invoices x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM tenant_usage x WHERE x.tenant_id = c.id AND x.runs_started > 0)))
     ELSE false END
   -- An exact find first; then the newest.
   ORDER BY hit.found = 'name', t.created_at DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500)
  OFFSET GREATEST(COALESCE(p_offset, 0), 0)
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_closing_stands(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_closing_open(uuid, text, text, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_closing_reopen(uuid, text, text) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_closings(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_closing_next() OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_closing_hold(uuid, text, interval) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_closing_start(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_closing_remove(uuid, int) OWNER TO taskiem_closing;
ALTER FUNCTION taskiem_closing_done(uuid) OWNER TO taskiem_closing;
REVOKE EXECUTE ON FUNCTION taskiem_closing_stands(uuid), taskiem_ops_closing_open(uuid, text, text, interval), taskiem_ops_closing_reopen(uuid, text, text), taskiem_ops_closings(uuid),
  taskiem_closing_next(), taskiem_closing_hold(uuid, text, interval), taskiem_closing_start(uuid), taskiem_closing_remove(uuid, int), taskiem_closing_done(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_closing_stands(uuid), taskiem_ops_closing_open(uuid, text, text, interval), taskiem_ops_closing_reopen(uuid, text, text), taskiem_ops_closings(uuid),
  taskiem_closing_next(), taskiem_closing_hold(uuid, text, interval), taskiem_closing_start(uuid), taskiem_closing_remove(uuid, int), taskiem_closing_done(uuid) TO taskiem_app;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_ops_find_businesses(p_query text, p_hosts text[], p_slugs text[], p_phone text, p_account text, p_filter text, p_limit int, p_offset int)
RETURNS TABLE (id uuid, name text, parent_id uuid, status text, created_at timestamptz, plan_id text, subscription_status text, pool text, kind text, found text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH q AS (SELECT lower(COALESCE(p_query, '')) AS q),
  -- What was typed whole, from the thing it is to the business.
  exact AS (
    SELECT DISTINCT ON (x.id) x.id, x.found FROM (
      SELECT q.q::uuid AS id, 'id' AS found, 1 AS n FROM q WHERE q.q ~ '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$'
      UNION ALL SELECT h.tenant_id, 'website', 2 FROM public_hosts h WHERE h.host = ANY (p_hosts)
      UNION ALL SELECT d.tenant_id, CASE WHEN d.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN d.verified_at IS NULL THEN 6 ELSE 2 END
        FROM storefront_domains d WHERE d.host = ANY (p_hosts) OR d.twin = ANY (p_hosts)
      UNION ALL SELECT e.tenant_id, CASE WHEN e.verified_at IS NULL THEN 'website_claimed' ELSE 'website' END, CASE WHEN e.verified_at IS NULL THEN 6 ELSE 2 END
        FROM embed_sites e WHERE regexp_replace(e.origin, '^https?://', '') = ANY (p_hosts)
      UNION ALL SELECT s.tenant_id, 'page', 3 FROM storefronts s WHERE s.published_slug = ANY (p_slugs) OR s.slug = ANY (p_slugs)
      UNION ALL SELECT w.tenant_id, 'whatsapp', 4 FROM whatsapp_numbers w WHERE p_phone <> '' AND regexp_replace(w.display_number, '\D', '', 'g') = p_phone
      UNION ALL SELECT r.tenant_id, 'account', 5 FROM receive_money r WHERE p_account <> '' AND r.account_number = p_account) x
    ORDER BY x.id, x.n),
  hit AS (
    SELECT t.id, CASE
      WHEN q.q = '' THEN ''
      WHEN exact.found IS NOT NULL THEN exact.found
      -- What was typed, not a pattern: % and _ are themselves.
      WHEN strpos(lower(t.name), q.q) > 0 THEN 'name'
    END AS found
    FROM tenants t CROSS JOIN q LEFT JOIN exact ON exact.id = t.id
    WHERE t.kind <> 'personal' OR exact.found = 'id')
  SELECT t.id, t.name, t.parent_id, t.status, t.created_at, s.plan_id, s.status, taskiem_tenant_worker_pool(t.id), t.kind, hit.found
    FROM hit JOIN tenants t ON t.id = hit.id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE hit.found IS NOT NULL AND CASE COALESCE(p_filter, '')
     WHEN '' THEN true
     WHEN 'suspended' THEN t.status = 'suspended'
     WHEN 'unpaid' THEN t.status <> 'deleted' AND s.status IN ('past_due', 'degraded')
     WHEN 'trial' THEN t.status <> 'deleted' AND s.status = 'trial'
     -- Over within a week, or already: what follows is theirs to choose.
     WHEN 'ending' THEN t.status = 'active' AND s.status = 'trial' AND s.trial_end <= now() + interval '7 days'
     -- Three days in, and never a sale, an order, an invoice or a run: of its
     -- own, or of a business under it, which its plan covers. Runs are read
     -- from the count of them, since a run's own record is not kept.
     WHEN 'stuck' THEN t.status = 'active' AND s.status = 'trial' AND t.created_at <= now() - interval '3 days'
       AND NOT EXISTS (SELECT 1 FROM agents a WHERE a.workspace_id = t.id)
       AND NOT EXISTS (SELECT 1 FROM tenants c WHERE (c.id = t.id OR c.parent_id = t.id) AND (
             EXISTS (SELECT 1 FROM stock_sales x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM storefront_orders x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM customer_invoices x WHERE x.tenant_id = c.id)
          OR EXISTS (SELECT 1 FROM tenant_usage x WHERE x.tenant_id = c.id AND x.runs_started > 0)))
     ELSE false END
   -- An exact find first; then the newest.
   ORDER BY hit.found = 'name', t.created_at DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500)
  OFFSET GREATEST(COALESCE(p_offset, 0), 0)
$$;

CREATE OR REPLACE FUNCTION public.taskiem_billing_due(p_now timestamp with time zone, p_limit integer)
 RETURNS TABLE(tenant_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT s.tenant_id FROM subscriptions s
   WHERE s.next_action_at IS NOT NULL AND s.next_action_at <= p_now
   ORDER BY s.next_action_at LIMIT p_limit
$function$;

CREATE OR REPLACE FUNCTION public.taskiem_data_table_kept_guard()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  kept text;
  tname text;
BEGIN
  IF current_user = 'taskiem_dispatch' OR EXISTS (SELECT 1 FROM pg_roles WHERE rolname = current_user AND rolsuper) THEN
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;
  IF TG_TABLE_NAME = 'data_tables' THEN
    IF TG_OP = 'INSERT' THEN
      kept := NEW.kept_by;
      tname := NEW.name;
    ELSE
      kept := OLD.kept_by;
      tname := OLD.name;
      IF kept IS NULL AND TG_OP = 'UPDATE' THEN
        kept := NEW.kept_by;
      END IF;
    END IF;
  ELSE
    SELECT t.kept_by, t.name INTO kept, tname FROM data_tables t
     WHERE t.id = CASE WHEN TG_OP = 'DELETE' THEN OLD.table_id ELSE NEW.table_id END;
  END IF;
  IF kept IS NOT NULL THEN
    RAISE EXCEPTION 'the data table % is kept by Taskiem (%): it cannot be changed or deleted', tname, kept USING ERRCODE = '42501';
  END IF;
  IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END
$function$;
-- +goose StatementEnd
DROP FUNCTION taskiem_closing_done(uuid);
DROP FUNCTION taskiem_closing_remove(uuid, int);
DROP FUNCTION taskiem_closing_start(uuid);
DROP FUNCTION taskiem_closing_hold(uuid, text, interval);
DROP FUNCTION taskiem_closing_next();
DROP FUNCTION taskiem_ops_closings(uuid);
DROP FUNCTION taskiem_ops_closing_reopen(uuid, text, text);
DROP FUNCTION taskiem_ops_closing_open(uuid, text, text, interval);
DROP FUNCTION taskiem_closing_stands(uuid);
-- +goose StatementBegin
DO $$
DECLARE r record;
BEGIN
  FOR r IN SELECT p.polname, c.relname FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid WHERE p.polname IN ('closing', 'closing_change') LOOP
    EXECUTE format('DROP POLICY %I ON %I', r.polname, r.relname);
    EXECUTE format('REVOKE ALL ON %I FROM taskiem_closing', r.relname);
  END LOOP;
  REVOKE USAGE ON SCHEMA public FROM taskiem_closing;
END
$$;
-- +goose StatementEnd
DROP TABLE tenant_closings;
