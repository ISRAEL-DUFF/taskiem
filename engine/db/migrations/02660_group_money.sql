-- Pay together, phase 1: the group's money (docs/spec/pay-together.md §5.1,
-- §6, §7.1; the switch TASKIEM_TOGETHER, off).
--
-- * tenants.kind group: a money space of a people's group, as personal is a
--   person's. It has no members, is in no switcher, and no one can send from
--   it by hand. Everything that leaves out a person's money space (the
--   consoles, counts, billing, locking and closing accounts) leaves a group's
--   out too: the functions at the end, each as it was but for that.
-- * group_money_spaces: whose it is. The group gone (its last member left, or
--   Taskiem closed it), the money space stays, to give back what is in it.
-- * group_units, group_unit_people: a share belongs to a unit (a flat); in a
--   group that is no building, each member is a unit of one.
-- * togethers, together_shares: a bill the group pays together, and each
--   unit's part of it. What was asked never changes: taskiem_app may not
--   write it.
-- * together_moves: the ledger. Insert only. What came in for a bill less
--   what it paid out less what it gave back is never under nothing
--   (taskiem_together_move, with the bill locked), one in for a payment, one
--   back for a payment.
-- * together_backs: a payment on its way back to the wallet it came from,
--   sent once. Its move is written with it: from then on the money is not
--   the bill's.
-- * you_pays gains the kind together: kept (the share is paid) or going_back
--   (it came too late, and goes back).

-- +goose Up
ALTER TABLE tenants DROP CONSTRAINT tenants_kind_check,
  ADD CONSTRAINT tenants_kind_check CHECK (kind IN ('business', 'workflows', 'personal', 'group'));

CREATE TABLE group_money_spaces (
  tenant_id  uuid PRIMARY KEY REFERENCES tenants(id),
  -- NULL once the group is gone.
  group_id   uuid UNIQUE REFERENCES people_groups(id) ON DELETE SET NULL,
  opened_by  uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE group_units (
  id         uuid PRIMARY KEY,
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  -- "Flat 3"; NULL for a unit that is one member, shown by their name.
  label      text CHECK (char_length(label) BETWEEN 1 AND 40),
  position   int NOT NULL DEFAULT 0,
  removed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id)
);
CREATE TABLE group_unit_people (
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  unit_id   uuid NOT NULL,
  person_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (unit_id, person_id),
  FOREIGN KEY (tenant_id, unit_id) REFERENCES group_units (tenant_id, id)
);
CREATE INDEX group_unit_people_person ON group_unit_people (tenant_id, person_id);

CREATE TABLE togethers (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  asker_id    uuid REFERENCES users(id) ON DELETE SET NULL,
  title       text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 60),
  total_kobo  bigint NOT NULL CHECK (total_kobo >= 100),
  -- collecting, complete (every share is in), returning (giving it back),
  -- returned (all of it is back, or nothing ever came).
  state       text NOT NULL DEFAULT 'collecting' CHECK (state IN ('collecting', 'complete', 'returning', 'returned')),
  state_since timestamptz NOT NULL DEFAULT now(),
  -- Why it gives the money back: cancelled (by whom), the group is gone, or
  -- Taskiem closed it.
  why         text CHECK (why IN ('cancelled', 'group_gone', 'group_closed')),
  ended_by    uuid REFERENCES users(id) ON DELETE SET NULL,
  request_key text CHECK (char_length(request_key) BETWEEN 1 AND 80),
  request_sum text CHECK (request_sum ~ '^[0-9a-f]{64}$'),
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id),
  CHECK ((state IN ('returning', 'returned')) = (why IS NOT NULL))
);
CREATE UNIQUE INDEX togethers_request ON togethers (tenant_id, asker_id, request_key) WHERE request_key IS NOT NULL;
CREATE INDEX togethers_list ON togethers (tenant_id, created_at DESC);
CREATE INDEX togethers_open ON togethers (tenant_id) WHERE state IN ('collecting', 'complete');

CREATE TABLE together_shares (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL,
  unit_id     uuid NOT NULL,
  -- 1, or more when the units that paid share what another did not.
  round       smallint NOT NULL DEFAULT 1 CHECK (round BETWEEN 1 AND 10),
  amount_kobo bigint NOT NULL CHECK (amount_kobo >= 100),
  state       text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'paid', 'returning', 'returned')),
  -- The payment that paid it, in its payer's own money space.
  payment_id  uuid UNIQUE REFERENCES payments(id),
  paid_from   uuid REFERENCES tenants(id),
  paid_by     uuid REFERENCES users(id) ON DELETE SET NULL,
  paid_at     timestamptz,
  returned_at timestamptz,
  UNIQUE (together_id, unit_id, round),
  UNIQUE (tenant_id, id),
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id),
  FOREIGN KEY (tenant_id, unit_id) REFERENCES group_units (tenant_id, id),
  CHECK ((state = 'asked') = (payment_id IS NULL)),
  CHECK ((payment_id IS NULL) = (paid_at IS NULL)),
  CHECK ((payment_id IS NULL) = (paid_from IS NULL)),
  CHECK ((state = 'returned') = (returned_at IS NOT NULL))
);
CREATE INDEX together_shares_payer ON together_shares (paid_by) WHERE paid_by IS NOT NULL;

CREATE TABLE together_backs (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL,
  share_id    uuid NOT NULL,
  -- The payment that goes back, whole, once; its payer, and the money space
  -- it came from.
  payment_id  uuid NOT NULL UNIQUE REFERENCES payments(id),
  person_id   uuid REFERENCES users(id) ON DELETE SET NULL,
  to_tenant   uuid NOT NULL REFERENCES tenants(id),
  amount_kobo bigint NOT NULL CHECK (amount_kobo > 0),
  -- ended: the bill gives everyone's back. late: it came when the bill had
  -- ended. twice: the share was paid already.
  reason      text NOT NULL CHECK (reason IN ('ended', 'late', 'twice')),
  -- due, waiting (refused for now: a limit, too little in the wallet, a
  -- hold), sent, stuck (there is no wallet to send it to, or nobody can say
  -- whether it went: for a person at Taskiem).
  state       text NOT NULL DEFAULT 'due' CHECK (state IN ('due', 'waiting', 'sent', 'stuck')),
  why         text CHECK (char_length(why) <= 300),
  attempt     int NOT NULL DEFAULT 1,
  -- Asked of the wallet, and not yet known to have gone.
  asked_at    timestamptz,
  payout_ref  text,
  tries       int NOT NULL DEFAULT 0,
  next_at     timestamptz NOT NULL DEFAULT now(),
  created_at  timestamptz NOT NULL DEFAULT now(),
  sent_at     timestamptz,
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id),
  FOREIGN KEY (tenant_id, share_id) REFERENCES together_shares (tenant_id, id),
  CHECK ((state = 'sent') = (sent_at IS NOT NULL))
);
CREATE INDEX together_backs_due ON together_backs (next_at) WHERE state IN ('due', 'waiting');
CREATE INDEX together_backs_bill ON together_backs (together_id);

CREATE TABLE together_moves (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL,
  direction   text NOT NULL CHECK (direction IN ('in', 'out', 'back')),
  amount_kobo bigint NOT NULL CHECK (amount_kobo > 0),
  share_id    uuid,
  payment_id  uuid REFERENCES payments(id),
  -- Its line in the group's money log (in).
  entry_id    uuid,
  back_id     uuid REFERENCES together_backs(id),
  at          timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id),
  FOREIGN KEY (tenant_id, share_id) REFERENCES together_shares (tenant_id, id),
  CHECK (direction <> 'in' OR payment_id IS NOT NULL AND entry_id IS NOT NULL AND back_id IS NULL),
  CHECK (direction <> 'back' OR payment_id IS NOT NULL AND back_id IS NOT NULL),
  CHECK (direction <> 'out' OR back_id IS NULL)
);
CREATE UNIQUE INDEX together_moves_in ON together_moves (payment_id) WHERE direction = 'in';
CREATE UNIQUE INDEX together_moves_back ON together_moves (payment_id) WHERE direction = 'back';
CREATE INDEX together_moves_bill ON together_moves (together_id);

-- +goose StatementBegin
CREATE FUNCTION taskiem_together_move() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  v_left bigint;
BEGIN
  PERFORM 1 FROM togethers t WHERE t.id = NEW.together_id AND t.tenant_id = NEW.tenant_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such bill in scope' USING ERRCODE = '42501';
  END IF;
  IF NEW.direction <> 'in' THEN
    SELECT COALESCE(sum(CASE WHEN m.direction = 'in' THEN m.amount_kobo ELSE -m.amount_kobo END), 0) - NEW.amount_kobo INTO v_left
      FROM together_moves m WHERE m.together_id = NEW.together_id;
    IF v_left < 0 THEN
      RAISE EXCEPTION 'a bill pays no more than came in for it (% kobo short)', -v_left USING ERRCODE = '23514', CONSTRAINT = 'together_moves_covered';
    END IF;
  END IF;
  RETURN NEW;
END
$$;
CREATE FUNCTION taskiem_together_moves_fixed() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  RAISE EXCEPTION 'together_moves is append-only' USING ERRCODE = '42501';
END
$$;
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['group_money_spaces', 'group_units', 'group_unit_people', 'togethers', 'together_shares', 'together_backs', 'together_moves'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('CREATE POLICY dispatch ON %I FOR SELECT TO taskiem_dispatch USING (true)', t);
    EXECUTE format('CREATE POLICY tenant_isolation ON %I TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()))', t);
    EXECUTE format('GRANT SELECT, INSERT ON %I TO taskiem_app', t);
  END LOOP;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER covered BEFORE INSERT ON together_moves FOR EACH ROW EXECUTE FUNCTION taskiem_together_move();
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON together_moves FOR EACH ROW EXECUTE FUNCTION taskiem_together_moves_fixed();
CREATE TRIGGER append_only_truncate BEFORE TRUNCATE ON together_moves FOR EACH STATEMENT EXECUTE FUNCTION taskiem_together_moves_fixed();
REVOKE EXECUTE ON FUNCTION taskiem_together_move() FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION taskiem_together_moves_fixed() FROM PUBLIC;
-- What was asked (the title, the whole, each part) is never written again.
GRANT UPDATE (label, position, removed_at) ON group_units TO taskiem_app;
GRANT DELETE ON group_unit_people TO taskiem_app;
GRANT UPDATE (state, state_since, why, ended_by) ON togethers TO taskiem_app;
GRANT UPDATE (state, payment_id, paid_from, paid_by, paid_at, returned_at) ON together_shares TO taskiem_app;
GRANT UPDATE (state, why, attempt, asked_at, payout_ref, tries, next_at, sent_at) ON together_backs TO taskiem_app;
GRANT SELECT (tenant_id, group_id) ON group_money_spaces TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, state, state_since) ON togethers TO taskiem_dispatch;
GRANT SELECT (tenant_id, together_id, paid_by) ON together_shares TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, together_id, person_id, state, next_at) ON together_backs TO taskiem_dispatch;

ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ', 'app_untold', 'group_back'));
ALTER TABLE you_pays DROP CONSTRAINT you_pays_kind_check, DROP CONSTRAINT you_pays_outcome_check,
  ADD CONSTRAINT you_pays_kind_check CHECK (kind IN ('order', 'invoice', 'share', 'app', 'together')),
  ADD CONSTRAINT you_pays_outcome_check CHECK (outcome IN ('counted', 'by_bank', 'not_counted', 'marked', 'not_marked', 'credit', 'kept', 'going_back'));
-- A group's wallet has no account number: a payment into it has no last four
-- digits.
ALTER TABLE payments DROP CONSTRAINT payments_last4_check,
  ADD CONSTRAINT payments_last4_check CHECK (last4 ~ '^[0-9]{4}$' OR last4 = '' AND route = 'wallet' AND to_wallet IS NOT NULL);

-- The managed workflow that pays a share into a group's wallet, in the
-- payer's own money space (as pay_settings and bill_settings keep theirs).
CREATE TABLE group_pay_settings (
  tenant_id       uuid PRIMARY KEY REFERENCES tenants(id),
  workflow_id     uuid NOT NULL REFERENCES workflows(id),
  connection      text NOT NULL,
  funding_account text NOT NULL,
  shape           int NOT NULL,
  updated_by      text NOT NULL,
  updated_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE group_pay_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE group_pay_settings FORCE ROW LEVEL SECURITY;
REVOKE ALL ON group_pay_settings FROM PUBLIC;
CREATE POLICY tenant_isolation ON group_pay_settings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON group_pay_settings TO taskiem_app;
CREATE POLICY closing ON group_pay_settings TO taskiem_closing USING (true);
GRANT SELECT, DELETE ON group_pay_settings TO taskiem_closing;

-- +goose StatementBegin
-- The money space of a group, for the person in scope: a member of it now;
-- or, of one bill, someone who paid a share of it and left since (member
-- false: that bill only).
CREATE FUNCTION taskiem_group_money_space(p_group uuid, p_together uuid) RETURNS TABLE (tenant_id uuid, member boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT g.tenant_id, x.member FROM group_money_spaces g
    CROSS JOIN LATERAL (SELECT EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = g.group_id
      AND m.person_id = taskiem_person_scope() AND m.left_at IS NULL) AS member) x
   WHERE g.group_id = p_group AND taskiem_person_scope() IS NOT NULL AND taskiem_person_business() IS NULL
     AND (x.member
       OR EXISTS (SELECT 1 FROM together_shares s WHERE s.together_id = p_together AND s.tenant_id = g.tenant_id AND s.paid_by = taskiem_person_scope())
       OR EXISTS (SELECT 1 FROM together_backs b WHERE b.together_id = p_together AND b.tenant_id = g.tenant_id AND b.person_id = taskiem_person_scope()))
$$;
-- Whether Taskiem's moderators closed a group: yes or no, for the function
-- below only (why, and by whom, stays with them).
CREATE FUNCTION taskiem_group_closed(p_group uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT EXISTS (SELECT 1 FROM group_standing s WHERE s.group_id = p_group AND s.closed_at IS NOT NULL)
$$;
ALTER FUNCTION taskiem_group_closed(uuid) OWNER TO taskiem_safety;
REVOKE EXECUTE ON FUNCTION taskiem_group_closed(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_group_closed(uuid) TO taskiem_dispatch;
-- What is due in any group's money space, for the server's own round, in no
-- one's scope: money to give back; and bills still open whose group is gone
-- or was closed by Taskiem's moderators, to end. Ids only.
CREATE FUNCTION taskiem_together_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  (SELECT CASE WHEN g.group_id IS NULL THEN 'gone' ELSE 'closed' END, t.tenant_id, t.id
     FROM togethers t JOIN group_money_spaces g ON g.tenant_id = t.tenant_id
    WHERE t.state IN ('collecting', 'complete')
      AND (g.group_id IS NULL OR taskiem_group_closed(g.group_id))
    ORDER BY t.state_since LIMIT least(greatest(p_limit, 1), 200))
  UNION ALL
  (SELECT 'back', b.tenant_id, b.id FROM together_backs b
    WHERE b.state IN ('due', 'waiting') AND b.next_at <= now()
    ORDER BY b.next_at LIMIT least(greatest(p_limit, 1), 200))
$$;
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_group_money_space(uuid, uuid)', 'taskiem_together_due(int)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- Every function that leaves a person's money space out leaves a group's out
-- too. Each is as it was, but for that.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_billing_tenants()
 RETURNS TABLE(tenant_id uuid, parent_id uuid, subscribed boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT t.id, t.parent_id, EXISTS (SELECT 1 FROM subscriptions s WHERE s.tenant_id = t.id)
    FROM tenants t WHERE t.status <> 'deleted' AND t.kind NOT IN ('personal', 'group') ORDER BY t.id
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_account_lock(p_user uuid, p_businesses uuid[], p_reason text, p_by text)
 RETURNS TABLE(id uuid, sessions integer, held uuid[])
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  v_id uuid;
  v_ended integer;
  v_held uuid[];
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the account is not in use' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_locks (user_id, reason, locked_by) VALUES (p_user, p_reason, p_by) RETURNING account_locks.id INTO v_id;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now();
  GET DIAGNOSTICS v_ended = ROW_COUNT;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL;
  DELETE FROM password_resets r WHERE r.user_id = p_user AND r.used_at IS NULL;
  DELETE FROM chat_signin_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM second_proof_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM whatsapp_otps c WHERE c.user_id = p_user;
  -- One on hold already stays as it is, whoever put it on.
  WITH h AS (INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
    SELECT x.tenant_id, 'all', 'The account of its owner is locked', p_by, v_id
      FROM (SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user UNION SELECT unnest(p_businesses)) x
    ON CONFLICT DO NOTHING RETURNING payout_holds.tenant_id)
  SELECT COALESCE(array_agg(h.tenant_id), '{}') INTO v_held FROM h;
  RETURN QUERY SELECT v_id, v_ended, v_held;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_account_locks(p_user uuid)
 RETURNS TABLE(id uuid, user_id uuid, number text, email text, reason text, locked_by text, locked_at timestamp with time zone, ended_by text, ended_why text, ended_at timestamp with time zone, businesses jsonb)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT l.id, l.user_id, (SELECT p.number FROM user_phones p WHERE p.user_id = l.user_id), u.email, l.reason, l.locked_by, l.locked_at, l.ended_by, l.ended_why, l.ended_at,
         (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name) ORDER BY t.name), '[]') FROM payout_holds h JOIN tenants t ON t.id = h.tenant_id AND t.kind NOT IN ('personal', 'group') WHERE h.lock_id = l.id AND h.lifted_at IS NULL)
    FROM account_locks l JOIN users u ON u.id = l.user_id
   WHERE CASE WHEN p_user IS NULL THEN l.ended_at IS NULL ELSE l.user_id = p_user END
   ORDER BY CASE WHEN p_user IS NULL THEN l.locked_at END, l.ended_at IS NOT NULL, l.locked_at DESC LIMIT CASE WHEN p_user IS NULL THEN 500 ELSE 5 END;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_ai_use(p_from date, p_to date)
 RETURNS TABLE(tenant_id uuid, business text, kind text, item text, calls bigint, input bigint, output bigint, cache_write bigint, cache_read bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT i.tenant_id, CASE WHEN t.kind NOT IN ('personal', 'group') THEN t.name END, i.kind, left(i.provider || '/' || i.model, 200), count(*),
           sum(i.input_tokens)::bigint, sum(i.output_tokens)::bigint, sum(i.cache_creation_tokens)::bigint, sum(i.cache_read_tokens)::bigint
      FROM ai_interactions i JOIN tenants t ON t.id = i.tenant_id
     WHERE i.created_at >= p_from::timestamp AT TIME ZONE 'Africa/Lagos' AND i.created_at < p_to::timestamp AT TIME ZONE 'Africa/Lagos'
     GROUP BY i.tenant_id, t.kind, t.name, i.kind, 4;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_closing_open(p_tenant uuid, p_reason text, p_by text, p_wait interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v_status text; v_held text; v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT t.status, CASE WHEN t.status = 'suspended' THEN COALESCE(t.suspended_by, 'operator') END INTO v_status, v_held FROM tenants t WHERE t.id = p_tenant AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted';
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
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_devices(p_person uuid)
 RETURNS TABLE(tenant_id uuid, business text, kind text, platform text, created_at timestamp with time zone, last_sent_at timestamp with time zone, last_ok_at timestamp with time zone, failed_since timestamp with time zone, signed_in boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, CASE WHEN t.kind NOT IN ('personal', 'group') THEN t.name END, s.kind, s.platform, s.created_at, s.last_sent_at, s.last_ok_at,
      LEAST(s.failed_since, s.unreached_since), s.device_id IS NULL OR taskiem_push_device_live(s.user_id, s.device_id)
    FROM push_subscriptions s LEFT JOIN tenants t ON t.id = s.tenant_id
   WHERE s.user_id = p_person AND (t.id IS NULL OR t.status = 'active')
   ORDER BY s.tenant_id IS NOT NULL, t.name, s.created_at LIMIT 50;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_find_businesses(p_query text, p_hosts text[], p_slugs text[], p_phone text, p_account text, p_filter text, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, name text, parent_id uuid, status text, created_at timestamp with time zone, plan_id text, subscription_status text, pool text, kind text, found text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
    WHERE t.kind NOT IN ('personal', 'group') OR exact.found = 'id')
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
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_find_people(p_number text, p_email text, p_id uuid)
 RETURNS TABLE(person_id uuid, found text, status text, number text, email text, created_at timestamp with time zone, businesses integer, owns integer)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH hit AS (
    SELECT DISTINCT ON (x.id) x.id, x.how FROM (
      SELECT u.id, 'id' AS how, 0 AS n FROM users u WHERE u.id = p_id
      UNION ALL SELECT p.user_id, 'phone', 1 FROM user_phones p WHERE p.number = p_number
      UNION ALL SELECT u.id, 'email', 1 FROM users u WHERE lower(u.email) = lower(p_email)
      UNION ALL SELECT b.user_id, 'whatsapp', 2 FROM whatsapp_bindings b WHERE b.number = p_number
      UNION ALL SELECT b.user_id, 'telegram', 3 FROM telegram_bindings b WHERE b.number = p_number
    ) x ORDER BY x.id, x.n)
  SELECT u.id, h.how, CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
         COALESCE((SELECT p.number FROM user_phones p WHERE p.user_id = u.id), (SELECT b.number FROM whatsapp_bindings b WHERE b.user_id = u.id), (SELECT b.number FROM telegram_bindings b WHERE b.user_id = u.id)), u.email, u.created_at,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted')::int,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND m.role = 'owner' AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted')::int
    FROM hit h JOIN users u ON u.id = h.id ORDER BY h.how, u.id;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_money_checks_wrong(p_day date, p_source text, p_tenant uuid)
 RETURNS TABLE(day date, source text, tenant_id uuid, tenant_name text, person uuid, wallet_id text, mode text, state text, found jsonb, kobo bigint, fault text, checked_at timestamp with time zone, again boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.day, c.source, c.tenant_id, CASE WHEN t.kind NOT IN ('personal', 'group') THEN t.name END, m.user_id, c.wallet_id, c.mode, c.state, c.found, c.kobo, c.fault, c.checked_at, c.next_at IS NOT NULL
    FROM money_checks c LEFT JOIN tenants t ON t.id = c.tenant_id LEFT JOIN money_spaces m ON m.tenant_id = c.tenant_id
   WHERE CASE WHEN p_day IS NULL THEN c.state IN ('differs', 'failed') AND c.day > current_date - 31
              ELSE c.day = p_day AND c.source = p_source AND c.tenant_id IS NOT DISTINCT FROM p_tenant END
   ORDER BY c.day DESC, c.kobo DESC, c.tenant_id LIMIT 200;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_note_add(p_id uuid, p_tenant uuid, p_person uuid, p_box uuid, p_body bytea, p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind NOT IN ('personal', 'group') UNION ALL SELECT 1 FROM users u WHERE u.id = p_person AND u.deleted_at IS NULL) THEN
    RAISE EXCEPTION 'nobody to write a note about has this id' USING ERRCODE = 'P0002';
  END IF;
  INSERT INTO staff_notes (id, tenant_id, person_id, box_id, sealed, written_by) VALUES (p_id, p_tenant, p_person, p_box, p_body, p_by);
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_number_release(p_user uuid, p_claim bytea)
 RETURNS TABLE(number text, email text, aside boolean, ended integer)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  v_number text;
  v_email text;
  v_in boolean;
  v_used boolean;
  v_ended integer;
  v_web timestamptz;
BEGIN
  PERFORM taskiem_platform_check();
  IF taskiem_account_locked(p_user) THEN
    RAISE EXCEPTION 'the account is locked: unlock or recover it first' USING ERRCODE = '55000';
  END IF;
  DELETE FROM user_phones p WHERE p.user_id = p_user RETURNING p.number INTO v_number;
  IF v_number IS NULL THEN
    RAISE EXCEPTION 'the account has no number' USING ERRCODE = '55000';
  END IF;
  -- The device of a phone app's session is known. A browser's is not kept
  -- with its session: it is the one signed in on at that moment, since a
  -- sign-in by code notes the device just before it makes the session.
  WITH gone AS (
    UPDATE sessions s SET revoked_at = now()
     WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.auth_method IN ('phone', 'phone_held', 'chat')
       AND NOT EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NOT NULL
             AND CASE WHEN s.device_id IS NOT NULL THEN d.device_hash = sha256(convert_to('app:' || s.device_id, 'UTF8'))
                      ELSE d.last_signin_at BETWEEN s.created_at - interval '1 minute' AND s.created_at + interval '1 minute' END)
    RETURNING s.device_id, s.created_at, s.expires_at)
  SELECT count(*) FILTER (WHERE g.expires_at > now()), min(g.created_at) FILTER (WHERE g.device_id IS NULL) INTO v_ended, v_web FROM gone g;
  DELETE FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NULL;
  DELETE FROM pay_keys k WHERE k.user_id = p_user AND NOT taskiem_push_device_live(p_user, k.device_id);
  DELETE FROM push_subscriptions n WHERE n.user_id = p_user
     AND CASE WHEN n.device_id IS NOT NULL THEN NOT taskiem_push_device_live(p_user, n.device_id) ELSE n.created_at >= v_web END;
  -- What was sent and not used yet, and what a signed-in stranger began.
  DELETE FROM phone_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_links l WHERE l.user_id = p_user;
  DELETE FROM second_proof_links l WHERE l.user_id = p_user;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM chat_link_requests l WHERE l.user_id = p_user AND l.used_at IS NULL;
  DELETE FROM email_verifications e WHERE e.user_id = p_user AND e.used_at IS NULL;
  SELECT u.email INTO v_email FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid';
  v_in := EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' AND t.kind NOT IN ('personal', 'group') WHERE m.user_id = p_user);
  -- Whoever is still signed in adds the number they have themselves.
  v_used := EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now());
  IF v_in AND NOT v_used AND v_email IS NULL AND NOT EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user) THEN
    RAISE EXCEPTION 'they are in a business and have no other way in: recover the account with the number they have now' USING ERRCODE = '55000';
  END IF;
  DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  DELETE FROM telegram_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  IF NOT v_in AND NOT v_used THEN
    INSERT INTO accounts_set_aside AS a (user_id, claim_hash) VALUES (p_user, CASE WHEN v_email IS NOT NULL THEN p_claim END)
    ON CONFLICT (user_id) DO UPDATE SET set_aside_at = now(), claim_hash = EXCLUDED.claim_hash, looked_at = NULL;
  END IF;
  RETURN QUERY SELECT v_number, v_email, NOT v_in AND NOT v_used, v_ended;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_owner_replace(p_tenant uuid, p_user uuid, p_proofs text[], p_note text, p_asked_by text, p_by text, p_wait interval, p_quiet interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v_id uuid; v_status text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT t.status INTO v_status FROM tenants t WHERE t.id = p_tenant AND t.kind NOT IN ('personal', 'group');
  IF v_status IS NULL OR v_status = 'deleted' THEN
    RAISE EXCEPTION 'no such organisation' USING ERRCODE = 'P0002';
  ELSIF v_status <> 'active' THEN
    RAISE EXCEPTION 'the business is suspended: resume it first' USING ERRCODE = '55000';
  ELSIF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the new owner needs an account that is open' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = p_user AND l.ended_at IS NULL) THEN
    RAISE EXCEPTION 'the new owner''s account is locked' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = p_tenant AND m.user_id = p_user AND m.role = 'owner') THEN
    RAISE EXCEPTION 'they are an owner of it already' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = p_tenant AND m.role = 'owner' AND u.status = 'active'
                 AND taskiem_last_used(u.id) > now() - p_quiet) THEN
    RAISE EXCEPTION 'an owner used Taskiem in the last % days: they can add an owner themselves, in Members', extract(day FROM p_quiet) USING ERRCODE = '55000';
  END IF;
  INSERT INTO owner_replacements (tenant_id, user_id, proofs, note, asked_by, started_by, ends_at)
    VALUES (p_tenant, p_user, p_proofs, p_note, p_asked_by, p_by, now() + p_wait) RETURNING id INTO v_id;
  RETURN v_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_partner_set(p_tenant uuid, p_max integer, p_day bigint, p_month bigint, p_caps text[], p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.parent_id IS NULL AND t.kind NOT IN ('personal', 'group') AND t.status = 'active') THEN
    RAISE EXCEPTION 'only an active business that is under no other can be a partner' USING ERRCODE = '55000';
  END IF;
  INSERT INTO partners AS p (tenant_id, max_subtenants, subtenant_runs_per_day, subtenant_runs_per_month, capabilities, updated_by)
  VALUES (p_tenant, p_max, p_day, p_month, COALESCE(p_caps, '{}'), p_by)
  ON CONFLICT (tenant_id) DO UPDATE SET max_subtenants = EXCLUDED.max_subtenants, subtenant_runs_per_day = EXCLUDED.subtenant_runs_per_day,
    subtenant_runs_per_month = EXCLUDED.subtenant_runs_per_month, capabilities = EXCLUDED.capabilities, updated_by = p_by, updated_at = now();
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_payout_holds(p_past boolean)
 RETURNS TABLE(id uuid, tenant_id uuid, name text, person uuid, scope text, reason text, held_by text, held_at timestamp with time zone, lifted_by text, lifted_why text, lifted_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT h.id, h.tenant_id, CASE WHEN t.kind NOT IN ('personal', 'group') THEN t.name END, s.user_id, h.scope, h.reason, h.held_by, h.held_at, h.lifted_by, h.lifted_why, h.lifted_at
    FROM payout_holds h LEFT JOIN tenants t ON t.id = h.tenant_id LEFT JOIN money_spaces s ON s.tenant_id = h.tenant_id AND t.kind = 'personal'
   WHERE (h.lifted_at IS NOT NULL) = p_past ORDER BY COALESCE(h.lifted_at, h.held_at) DESC LIMIT CASE WHEN p_past THEN 100 ELSE 1000 END;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_person(p_id uuid)
 RETURNS jsonb
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v jsonb;
  v_code_number text;
BEGIN
  PERFORM taskiem_platform_check();
  -- The number a sign-in code finds them by, as taskiem_auth_phone_user.
  SELECT x.number INTO v_code_number FROM (
    SELECT p.number, 1 AS n FROM user_phones p WHERE p.user_id = p_id
    UNION ALL SELECT b.number, 2 FROM whatsapp_bindings b WHERE b.user_id = p_id AND b.dormant_at IS NULL
    UNION ALL SELECT b.number, 3 FROM telegram_bindings b WHERE b.user_id = p_id AND b.dormant_at IS NULL AND b.number IS NOT NULL) x ORDER BY x.n LIMIT 1;
  SELECT jsonb_build_object(
    'id', u.id,
    'name', COALESCE((SELECT p.name FROM person_profiles p WHERE p.person_id = u.id), ''),
    'status', CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
    'chats_suspended', COALESCE((SELECT p.suspended FROM person_profiles p WHERE p.person_id = u.id), false),
    'email', u.email, 'email_confirmed', u.email_verified_at IS NOT NULL,
    'created_at', u.created_at, 'deleted_at', u.deleted_at,
    'last_used_at', taskiem_person_last_used(u.id),
    'phone', (SELECT jsonb_build_object('number', p.number, 'confirmed_at', p.verified_at, 'last_signin_at', p.last_signin_at) FROM user_phones p WHERE p.user_id = u.id),
    'phone_codes_to', COALESCE(v_code_number, ''), 'code_signin', u.chat_signin,
    'set_aside_at', (SELECT a.set_aside_at FROM accounts_set_aside a WHERE a.user_id = u.id),
    'password', u.password_hash IS NOT NULL AND u.password_hash <> '', 'passkey_only', u.passkey_only,
    'passkeys', (SELECT jsonb_build_object('count', count(*), 'last_used_at', max(c.last_used_at)) FROM webauthn_credentials c WHERE c.user_id = u.id),
    'authenticator', (SELECT jsonb_build_object('on', count(m.totp_confirmed_at) > 0, 'locked_until', max(m.totp_locked_until) FILTER (WHERE m.totp_locked_until > now())) FROM member_mfa m WHERE m.user_id = u.id),
    'pin', (SELECT jsonb_build_object('set_at', p.set_at, 'locked_until', CASE WHEN p.locked_until > now() THEN p.locked_until END) FROM whatsapp_pins p WHERE p.user_id = u.id),
    'whatsapp', (SELECT jsonb_build_object('number', b.number, 'since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM whatsapp_bindings b WHERE b.user_id = u.id),
    'telegram', (SELECT jsonb_build_object('since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM telegram_bindings b WHERE b.user_id = u.id),
    'sessions', (SELECT COALESCE(jsonb_agg(jsonb_build_object('how', x.auth_method, 'device', x.device_platform, 'since', x.created_at, 'last_at', x.last_used_at) ORDER BY COALESCE(x.last_used_at, x.created_at) DESC), '[]')
       FROM (SELECT s.* FROM (SELECT s.auth_method, s.device_platform, s.created_at, s.last_used_at FROM sessions s WHERE s.user_id = u.id AND u.status = 'active' AND s.revoked_at IS NULL AND s.expires_at > now()
              AND (s.tenant_id IS NULL OR EXISTS (SELECT 1 FROM tenants t WHERE t.id = s.tenant_id AND t.status = 'active'))
             ORDER BY COALESCE(s.last_used_at, s.created_at) DESC LIMIT 20) s) x),
    'codes', (SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY x.at DESC), '[]') FROM (
       SELECT c.* FROM (
         -- went: handed on (true), refused (false), or not known. A code
         -- someone else asked for, to this number, is theirs and not shown.
         SELECT c.purpose AS what, c.sent_via AS via, c.created_at AS at, c.expires_at, c.sends, c.failures, c.locked_until, c.proven_at IS NOT NULL AS used, false AS stopped,
                CASE WHEN c.send_failed_at >= c.created_at THEN false WHEN c.sent_at >= c.created_at THEN true END AS went FROM phone_codes c
          WHERE c.user_id = u.id OR c.user_id IS NULL AND c.number = v_code_number
         -- A chat or WhatsApp code that worked is kept as one that ran out
         -- with every try spent (taskiem_auth_chat_code_check: and no
         -- strikes; taskiem_wa_otp_verify: before its 10 minutes).
         UNION ALL SELECT 'chat_sign_in', c.channel, c.created_at, c.expires_at, c.sends, CASE WHEN c.strikes = 0 THEN 0 ELSE c.failures END, c.locked_until,
                c.failures >= 5 AND c.strikes = 0, c.failures >= 5 AND c.strikes > 0, NULL FROM chat_signin_codes c WHERE c.user_id = u.id
         UNION ALL SELECT 'whatsapp_link', 'whatsapp', c.created_at, c.expires_at, c.sends, CASE WHEN c.failures >= 5 AND c.expires_at < c.created_at + interval '10 minutes' THEN 0 ELSE c.failures END, NULL,
                c.failures >= 5 AND c.expires_at < c.created_at + interval '10 minutes', c.failures >= 5 AND c.expires_at >= c.created_at + interval '10 minutes', NULL FROM whatsapp_otps c WHERE c.user_id = u.id
         UNION ALL SELECT 'password_reset', c.origin, c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL, c.failures >= 5, NULL FROM password_resets c WHERE c.user_id = u.id
         UNION ALL SELECT 'email_confirm', 'email', c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL, c.failures >= 5, NULL FROM email_verifications c WHERE c.user_id = u.id
         UNION ALL SELECT 'chat_link', c.channel, c.created_at, c.expires_at, 1, 0, NULL, c.used_at IS NOT NULL, false, NULL FROM chat_signin_links c WHERE c.user_id = u.id
         UNION ALL SELECT 'second_proof', 'email', c.created_at, c.expires_at, 1, 0, NULL, c.used_at IS NOT NULL, false, NULL FROM second_proof_links c WHERE c.user_id = u.id
       ) c ORDER BY c.at DESC LIMIT 20) x),
    'businesses', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', x.id, 'name', x.name, 'status', x.status, 'roles', x.roles) ORDER BY ('owner' = ANY (x.roles)) DESC, x.name, x.id), '[]')
       FROM (SELECT t.id, t.name, t.status, array_agg(DISTINCT m.role ORDER BY m.role) AS roles FROM memberships m JOIN tenants t ON t.id = m.tenant_id
              WHERE m.user_id = u.id AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted' GROUP BY t.id, t.name, t.status) x),
    'money_space', (SELECT t.status FROM money_spaces s JOIN tenants t ON t.id = s.tenant_id WHERE s.user_id = u.id LIMIT 1),
    -- Only a request to delete is ever tied to an account, once its owner
    -- was told of it.
    'delete_asked', EXISTS (SELECT 1 FROM data_requests d WHERE d.person_id = u.id AND d.closed_at IS NULL))
  INTO v FROM users u WHERE u.id = p_id;
  RETURN v;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_photos(p_state text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, tenant_id uuid, business text, urls jsonb, moderation text, reason text, created_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT m.id, m.tenant_id, t.name, m.urls, m.moderation, m.moderation_reason, m.created_at
    FROM storefront_media m JOIN tenants t ON t.id = m.tenant_id
   WHERE (m.id = p_id OR p_id IS NULL AND m.moderation = p_state AND t.status = 'active' AND t.kind NOT IN ('personal', 'group'))
   ORDER BY CASE WHEN p_state = 'unreviewed' THEN m.created_at END, m.created_at DESC, m.id LIMIT p_limit OFFSET p_offset;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_plan_counts()
 RETURNS TABLE(status text, plan_id text, plan text, n bigint, monthly_kobo bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.status, s.plan_id, p.name, count(*), sum(CASE s.billing_interval WHEN 'annual' THEN p.annual_kobo / 12 ELSE p.monthly_kobo END)::bigint
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id
   WHERE t.status <> 'deleted' AND t.kind NOT IN ('personal', 'group') GROUP BY s.status, s.plan_id, p.name ORDER BY s.status, count(*) DESC, s.plan_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_quiet(p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, name text, plan_id text, subscription_status text, last_day date, active_days integer, used text[], case_open boolean, total bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT t.id, t.name, s.plan_id, s.status, a.last_day, a.active_days, a.used,
         EXISTS (SELECT 1 FROM support_cases c WHERE c.tenant_id = t.id AND c.state <> 'closed'), count(*) OVER ()
    FROM tenant_activity a JOIN tenants t ON t.id = a.tenant_id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE t.status = 'active' AND t.kind NOT IN ('personal', 'group') AND a.active_days >= 3
     AND a.last_day <= (now() AT TIME ZONE 'Africa/Lagos')::date - 14 AND a.last_day > (now() AT TIME ZONE 'Africa/Lagos')::date - 62
     AND NOT EXISTS (SELECT 1 FROM partners p JOIN embed_apps e ON e.tenant_id = p.tenant_id AND e.status = 'active' AND e.white_label
                      WHERE p.tenant_id = t.parent_id AND 'white_label' = ANY (p.capabilities))
   ORDER BY a.active_days DESC, a.last_day DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 200) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_recovery_start(p_user uuid, p_number text, p_keep_email boolean, p_email_only boolean, p_proofs text[], p_note text, p_businesses uuid[], p_asked_by text, p_by text, p_stop bytea, p_yes bytea, p_wait interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_lock uuid;
  v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT l.id INTO v_lock FROM account_locks l JOIN users u ON u.id = l.user_id AND u.status = 'active' WHERE l.user_id = p_user AND l.ended_at IS NULL FOR UPDATE OF l;
  IF v_lock IS NULL THEN
    RAISE EXCEPTION 'lock the account first' USING ERRCODE = '55000';
  END IF;
  IF taskiem_number_elsewhere(p_user, p_number) THEN
    RAISE EXCEPTION 'that number is on another account: release it there first' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM account_recoveries r WHERE r.user_id = p_user AND r.stopped_by = 'a contact') THEN
    RAISE EXCEPTION 'every contact can stop it, unless one stopped it before' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid') THEN
    RAISE EXCEPTION 'they have no confirmed email, so nobody could stop it' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_recoveries (user_id, lock_id, proofs, note, number, keep_email, email_only, asked_by, started_by, ends_at, stop_hashes, yes_hash)
  VALUES (p_user, v_lock, p_proofs, p_note, p_number, p_keep_email, p_email_only, p_asked_by, p_by, now() + p_wait, ARRAY[p_stop], p_yes)
  RETURNING account_recoveries.id INTO v_id;
  -- One recovered days ago, and locked again: its hold ends with this one,
  -- and not before.
  UPDATE account_recoveries r SET paid_at = now() WHERE r.user_id = p_user AND r.done_at IS NOT NULL AND r.paid_at IS NULL;
  UPDATE payout_holds h SET lock_id = v_lock WHERE h.lifted_at IS NULL AND h.lock_id IN (SELECT l.id FROM account_locks l WHERE l.user_id = p_user);
  INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
  SELECT x.t, 'all', 'The account of its owner is being recovered', p_by, v_lock
    FROM (SELECT unnest(p_businesses) AS t UNION SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user) x ON CONFLICT DO NOTHING;
  RETURN v_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_stuck(p_kind text)
 RETURNS TABLE(kind text, tenant_id uuid, business text, n bigint, oldest timestamp with time zone, whats text[], error text)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT s.kind, s.tenant_id, CASE WHEN t.kind NOT IN ('personal', 'group') THEN t.name END, count(*), min(s.since),
           COALESCE(array_agg(DISTINCT s.what) FILTER (WHERE s.what IS NOT NULL), '{}'),
           (array_agg(s.error ORDER BY s.since DESC) FILTER (WHERE s.error IS NOT NULL))[1]
      FROM taskiem_stuck_rows() s JOIN tenants t ON t.id = s.tenant_id
     WHERE p_kind = '' OR s.kind = p_kind
     GROUP BY s.kind, s.tenant_id, t.kind, t.name ORDER BY min(s.since), s.tenant_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_subscriptions(p_status text, p_limit integer, p_offset integer)
 RETURNS TABLE(tenant_id uuid, name text, suspended boolean, plan text, billing_interval text, status text, period_end timestamp with time zone, trial_end timestamp with time zone, comp_until timestamp with time zone, past_due_since timestamp with time zone, ends boolean, next_plan text, credit_kobo bigint, invoice_id uuid, invoice text, owed_kobo bigint, due_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, t.name, t.status = 'suspended', p.name, s.billing_interval, s.status, s.period_end, s.trial_end, s.comp_until,
         s.past_due_since, s.cancel_at_period_end, n.name, s.credit_kobo, i.id, i.number, i.total_kobo, i.due_at
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id LEFT JOIN plans n ON n.id = s.pending_plan_id
    LEFT JOIN LATERAL (SELECT x.id, x.number, x.total_kobo, x.due_at FROM invoices x
                        WHERE x.tenant_id = s.tenant_id AND x.status IN ('open', 'uncollectible') AND NOT x.meta ? 'credit_left_kobo' ORDER BY x.issued_at DESC LIMIT 1) i ON true
   WHERE t.status <> 'deleted' AND t.kind NOT IN ('personal', 'group')
     AND CASE p_status WHEN '' THEN true WHEN 'unpaid' THEN s.status IN ('past_due', 'degraded') ELSE s.status = p_status END
   ORDER BY CASE WHEN p_status = 'unpaid' THEN s.past_due_since WHEN p_status = 'trial' THEN s.trial_end WHEN p_status = 'comped' THEN s.comp_until
                 WHEN p_status = 'active' THEN s.period_end END NULLS LAST, s.created_at DESC, s.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_wallet_trouble()
 RETURNS TABLE(tenant_id uuid, name text, what text, since timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH w AS (
    SELECT m.tenant_id, t.name, m.account_number IS NOT NULL AS numbered, m.created_at, m.withdraw_workflow_id, m.sweep_workflow_id
      FROM receive_money m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind NOT IN ('personal', 'group')
  )
  SELECT * FROM (
    SELECT w.tenant_id, w.name, 'no_number'::text, w.created_at FROM w WHERE NOT w.numbered AND w.created_at < now() - interval '1 hour'
    UNION ALL
    SELECT w.tenant_id, w.name, 'not_read', COALESCE(l.last_ok_at, w.created_at) FROM w JOIN money_lookbacks l ON l.tenant_id = w.tenant_id AND l.channel = 'iswallet/taskiem' AND l.failures >= 3
    UNION ALL
    SELECT w.tenant_id, w.name, CASE WHEN r.status = 'failed' THEN 'failed' ELSE 'waiting' END, r.started_at
      FROM w CROSS JOIN LATERAL unnest(ARRAY[w.withdraw_workflow_id, w.sweep_workflow_id]) AS f(id)
      CROSS JOIN LATERAL (SELECT q.id, q.status, q.started_at FROM runs q WHERE q.tenant_id = w.tenant_id AND q.workflow_id = f.id AND q.started_at > now() - interval '14 days'
                           ORDER BY q.started_at DESC LIMIT 1) r
     WHERE f.id IS NOT NULL
       AND (r.status = 'failed' OR r.status IN ('running', 'waiting') AND r.started_at < now() - interval '1 day'
            AND EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id AND e.type = 'StepCompleted' AND e.step_id IN ('withdraw', 'sweep')))
  ) x(tenant_id, name, what, since) ORDER BY x.what = 'no_number', x.since LIMIT 500;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_recovery_finish(p_id uuid, p_pay_after interval)
 RETURNS TABLE(outcome text, user_id uuid, businesses uuid[], keys integer)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  r account_recoveries;
  l account_locks;
  v_keys integer;
BEGIN
  SELECT x.* INTO r FROM account_recoveries x WHERE x.id = p_id AND x.stopped_at IS NULL AND x.done_at IS NULL AND x.confirmed_at IS NOT NULL AND x.ends_at <= now() FOR UPDATE;
  IF r.id IS NULL OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = r.user_id AND u.status = 'active') THEN
    RETURN;
  END IF;
  IF taskiem_number_elsewhere(r.user_id, r.number) THEN
    IF r.problem IS NULL THEN
      UPDATE account_recoveries x SET problem = 'The new number is on another account now: release it there' WHERE x.id = p_id;
      RETURN QUERY SELECT 'taken', r.user_id, '{}'::uuid[], 0;
    END IF;
    RETURN;
  END IF;
  UPDATE account_recoveries x SET done_at = now(), pays_from = now() + p_pay_after, problem = NULL WHERE x.id = p_id;
  -- The triggers of a locked account let nothing change until it is not.
  UPDATE account_locks x SET ended_by = r.started_by, ended_why = 'Recovered: ' || r.note, ended_at = now() WHERE x.id = r.lock_id RETURNING x.* INTO l;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  DELETE FROM webauthn_credentials x WHERE x.user_id = r.user_id;
  DELETE FROM member_mfa x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_pins x WHERE x.user_id = r.user_id;
  DELETE FROM pay_keys x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM telegram_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM slack_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM user_devices x WHERE x.user_id = r.user_id;
  DELETE FROM push_subscriptions x WHERE x.user_id = r.user_id;
  DELETE FROM password_resets x WHERE x.user_id = r.user_id;
  DELETE FROM invitation_links x WHERE x.user_id = r.user_id; -- they sign in, for 7 days
  DELETE FROM second_proof_links x WHERE x.user_id = r.user_id;
  DELETE FROM accounts_set_aside x WHERE x.user_id = r.user_id;
  -- API keys someone else may have made while they had the account: older
  -- ones go on, since a business's programs use them.
  UPDATE api_keys k SET revoked_at = now() WHERE k.owner_id = r.user_id AND k.revoked_at IS NULL AND k.created_at > l.locked_at - interval '30 days';
  GET DIAGNOSTICS v_keys = ROW_COUNT;
  UPDATE users u SET password_hash = NULL, password_chosen_at = NULL, chat_signin = true, passkey_only = false, sign_in_way_due = true,
         email = CASE WHEN r.keep_email THEN u.email ELSE 'person+' || encode(substring(sha256(convert_to('taskiem-person:' || u.id, 'UTF8')) FOR 8), 'hex') || '@phone.taskiem.invalid' END,
         email_verified_at = CASE WHEN r.keep_email THEN u.email_verified_at END
   WHERE u.id = r.user_id;
  INSERT INTO user_phones AS p (user_id, number) VALUES (r.user_id, r.number)
  ON CONFLICT (user_id) DO UPDATE SET number = EXCLUDED.number, verified_at = now(), last_signin_at = NULL, last_used_at = now();
  RETURN QUERY SELECT 'done', r.user_id, COALESCE((SELECT array_agg(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind NOT IN ('personal', 'group')
     WHERE m.user_id = r.user_id), '{}'), v_keys;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_support_open(p_ref uuid, p_entry uuid, p_box uuid, p_sealed bytea, p_body bytea, p_about text, p_source text, p_person uuid, p_tenant uuid, p_due timestamp with time zone, p_by text, p_assignee uuid)
 RETURNS TABLE(number bigint, due timestamp with time zone, made boolean)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v support_cases;
BEGIN
  IF p_source = 'staff' THEN
    PERFORM taskiem_platform_check();
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_entry::text));
  ELSIF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a case is opened by its person' USING ERRCODE = '42501';
  ELSE
    -- One at a time, so that the count below holds.
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_person::text));
  END IF;
  SELECT c.* INTO v FROM support_entries e JOIN support_cases c ON c.id = e.case_id
   WHERE e.id = p_entry AND c.person_id IS NOT DISTINCT FROM p_person AND (c.source = 'staff') = (p_source = 'staff');
  IF v.id IS NOT NULL THEN
    RETURN QUERY SELECT v.id, v.reply_due_at, false;
    RETURN;
  END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry) THEN RAISE EXCEPTION 'this id was used for another message' USING ERRCODE = '55000'; END IF;
  -- Those that wait for us, not those we answered.
  IF p_source <> 'staff' AND (SELECT count(*) FROM support_cases c WHERE c.person_id = p_person AND c.state = 'open') >= 5 THEN
    RAISE EXCEPTION 'you have 5 questions open with us already: write in one of them' USING ERRCODE = '55000';
  END IF;
  IF p_tenant IS NOT NULL AND NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind NOT IN ('personal', 'group') AND t.status <> 'deleted'
      AND (p_source = 'staff' OR EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = t.id AND m.user_id = p_person))) THEN
    IF p_source = 'staff' THEN RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002'; END IF;
    p_tenant := NULL;  -- where they were signed in is not a business of theirs
  END IF;
  INSERT INTO support_cases (ref, box_id, sealed, about, source, person_id, tenant_id, reply_due_at, waiting_since, assignee)
    VALUES (p_ref, p_box, p_sealed, p_about, p_source, p_person, p_tenant, p_due, now(), p_assignee) RETURNING * INTO v;
  INSERT INTO support_entries (id, case_id, kind, written_by, box_id, sealed) VALUES (p_entry, v.id, 'message', p_by, p_box, p_body);
  RETURN QUERY SELECT v.id, v.reply_due_at, true;
END
$function$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.taskiem_billing_tenants()
 RETURNS TABLE(tenant_id uuid, parent_id uuid, subscribed boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
  SELECT t.id, t.parent_id, EXISTS (SELECT 1 FROM subscriptions s WHERE s.tenant_id = t.id)
    FROM tenants t WHERE t.status <> 'deleted' AND t.kind <> 'personal' ORDER BY t.id
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_account_lock(p_user uuid, p_businesses uuid[], p_reason text, p_by text)
 RETURNS TABLE(id uuid, sessions integer, held uuid[])
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  v_id uuid;
  v_ended integer;
  v_held uuid[];
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the account is not in use' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind <> 'personal' AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_locks (user_id, reason, locked_by) VALUES (p_user, p_reason, p_by) RETURNING account_locks.id INTO v_id;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now();
  GET DIAGNOSTICS v_ended = ROW_COUNT;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = p_user AND s.revoked_at IS NULL;
  DELETE FROM password_resets r WHERE r.user_id = p_user AND r.used_at IS NULL;
  DELETE FROM chat_signin_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM second_proof_links c WHERE c.user_id = p_user AND c.used_at IS NULL;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM whatsapp_otps c WHERE c.user_id = p_user;
  -- One on hold already stays as it is, whoever put it on.
  WITH h AS (INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
    SELECT x.tenant_id, 'all', 'The account of its owner is locked', p_by, v_id
      FROM (SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user UNION SELECT unnest(p_businesses)) x
    ON CONFLICT DO NOTHING RETURNING payout_holds.tenant_id)
  SELECT COALESCE(array_agg(h.tenant_id), '{}') INTO v_held FROM h;
  RETURN QUERY SELECT v_id, v_ended, v_held;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_account_locks(p_user uuid)
 RETURNS TABLE(id uuid, user_id uuid, number text, email text, reason text, locked_by text, locked_at timestamp with time zone, ended_by text, ended_why text, ended_at timestamp with time zone, businesses jsonb)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT l.id, l.user_id, (SELECT p.number FROM user_phones p WHERE p.user_id = l.user_id), u.email, l.reason, l.locked_by, l.locked_at, l.ended_by, l.ended_why, l.ended_at,
         (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name) ORDER BY t.name), '[]') FROM payout_holds h JOIN tenants t ON t.id = h.tenant_id AND t.kind <> 'personal' WHERE h.lock_id = l.id AND h.lifted_at IS NULL)
    FROM account_locks l JOIN users u ON u.id = l.user_id
   WHERE CASE WHEN p_user IS NULL THEN l.ended_at IS NULL ELSE l.user_id = p_user END
   ORDER BY CASE WHEN p_user IS NULL THEN l.locked_at END, l.ended_at IS NOT NULL, l.locked_at DESC LIMIT CASE WHEN p_user IS NULL THEN 500 ELSE 5 END;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_ai_use(p_from date, p_to date)
 RETURNS TABLE(tenant_id uuid, business text, kind text, item text, calls bigint, input bigint, output bigint, cache_write bigint, cache_read bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT i.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, i.kind, left(i.provider || '/' || i.model, 200), count(*),
           sum(i.input_tokens)::bigint, sum(i.output_tokens)::bigint, sum(i.cache_creation_tokens)::bigint, sum(i.cache_read_tokens)::bigint
      FROM ai_interactions i JOIN tenants t ON t.id = i.tenant_id
     WHERE i.created_at >= p_from::timestamp AT TIME ZONE 'Africa/Lagos' AND i.created_at < p_to::timestamp AT TIME ZONE 'Africa/Lagos'
     GROUP BY i.tenant_id, t.kind, t.name, i.kind, 4;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_closing_open(p_tenant uuid, p_reason text, p_by text, p_wait interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_devices(p_person uuid)
 RETURNS TABLE(tenant_id uuid, business text, kind text, platform text, created_at timestamp with time zone, last_sent_at timestamp with time zone, last_ok_at timestamp with time zone, failed_since timestamp with time zone, signed_in boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, s.kind, s.platform, s.created_at, s.last_sent_at, s.last_ok_at,
      LEAST(s.failed_since, s.unreached_since), s.device_id IS NULL OR taskiem_push_device_live(s.user_id, s.device_id)
    FROM push_subscriptions s LEFT JOIN tenants t ON t.id = s.tenant_id
   WHERE s.user_id = p_person AND (t.id IS NULL OR t.status = 'active')
   ORDER BY s.tenant_id IS NOT NULL, t.name, s.created_at LIMIT 50;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_find_businesses(p_query text, p_hosts text[], p_slugs text[], p_phone text, p_account text, p_filter text, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, name text, parent_id uuid, status text, created_at timestamp with time zone, plan_id text, subscription_status text, pool text, kind text, found text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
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
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_find_people(p_number text, p_email text, p_id uuid)
 RETURNS TABLE(person_id uuid, found text, status text, number text, email text, created_at timestamp with time zone, businesses integer, owns integer)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH hit AS (
    SELECT DISTINCT ON (x.id) x.id, x.how FROM (
      SELECT u.id, 'id' AS how, 0 AS n FROM users u WHERE u.id = p_id
      UNION ALL SELECT p.user_id, 'phone', 1 FROM user_phones p WHERE p.number = p_number
      UNION ALL SELECT u.id, 'email', 1 FROM users u WHERE lower(u.email) = lower(p_email)
      UNION ALL SELECT b.user_id, 'whatsapp', 2 FROM whatsapp_bindings b WHERE b.number = p_number
      UNION ALL SELECT b.user_id, 'telegram', 3 FROM telegram_bindings b WHERE b.number = p_number
    ) x ORDER BY x.id, x.n)
  SELECT u.id, h.how, CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
         COALESCE((SELECT p.number FROM user_phones p WHERE p.user_id = u.id), (SELECT b.number FROM whatsapp_bindings b WHERE b.user_id = u.id), (SELECT b.number FROM telegram_bindings b WHERE b.user_id = u.id)), u.email, u.created_at,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND t.kind <> 'personal' AND t.status <> 'deleted')::int,
         (SELECT count(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id WHERE m.user_id = u.id AND m.role = 'owner' AND t.kind <> 'personal' AND t.status <> 'deleted')::int
    FROM hit h JOIN users u ON u.id = h.id ORDER BY h.how, u.id;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_money_checks_wrong(p_day date, p_source text, p_tenant uuid)
 RETURNS TABLE(day date, source text, tenant_id uuid, tenant_name text, person uuid, wallet_id text, mode text, state text, found jsonb, kobo bigint, fault text, checked_at timestamp with time zone, again boolean)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT c.day, c.source, c.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, m.user_id, c.wallet_id, c.mode, c.state, c.found, c.kobo, c.fault, c.checked_at, c.next_at IS NOT NULL
    FROM money_checks c LEFT JOIN tenants t ON t.id = c.tenant_id LEFT JOIN money_spaces m ON m.tenant_id = c.tenant_id
   WHERE CASE WHEN p_day IS NULL THEN c.state IN ('differs', 'failed') AND c.day > current_date - 31
              ELSE c.day = p_day AND c.source = p_source AND c.tenant_id IS NOT DISTINCT FROM p_tenant END
   ORDER BY c.day DESC, c.kobo DESC, c.tenant_id LIMIT 200;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_note_add(p_id uuid, p_tenant uuid, p_person uuid, p_box uuid, p_body bytea, p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal' UNION ALL SELECT 1 FROM users u WHERE u.id = p_person AND u.deleted_at IS NULL) THEN
    RAISE EXCEPTION 'nobody to write a note about has this id' USING ERRCODE = 'P0002';
  END IF;
  INSERT INTO staff_notes (id, tenant_id, person_id, box_id, sealed, written_by) VALUES (p_id, p_tenant, p_person, p_box, p_body, p_by);
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_number_release(p_user uuid, p_claim bytea)
 RETURNS TABLE(number text, email text, aside boolean, ended integer)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  v_number text;
  v_email text;
  v_in boolean;
  v_used boolean;
  v_ended integer;
  v_web timestamptz;
BEGIN
  PERFORM taskiem_platform_check();
  IF taskiem_account_locked(p_user) THEN
    RAISE EXCEPTION 'the account is locked: unlock or recover it first' USING ERRCODE = '55000';
  END IF;
  DELETE FROM user_phones p WHERE p.user_id = p_user RETURNING p.number INTO v_number;
  IF v_number IS NULL THEN
    RAISE EXCEPTION 'the account has no number' USING ERRCODE = '55000';
  END IF;
  -- The device of a phone app's session is known. A browser's is not kept
  -- with its session: it is the one signed in on at that moment, since a
  -- sign-in by code notes the device just before it makes the session.
  WITH gone AS (
    UPDATE sessions s SET revoked_at = now()
     WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.auth_method IN ('phone', 'phone_held', 'chat')
       AND NOT EXISTS (SELECT 1 FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NOT NULL
             AND CASE WHEN s.device_id IS NOT NULL THEN d.device_hash = sha256(convert_to('app:' || s.device_id, 'UTF8'))
                      ELSE d.last_signin_at BETWEEN s.created_at - interval '1 minute' AND s.created_at + interval '1 minute' END)
    RETURNING s.device_id, s.created_at, s.expires_at)
  SELECT count(*) FILTER (WHERE g.expires_at > now()), min(g.created_at) FILTER (WHERE g.device_id IS NULL) INTO v_ended, v_web FROM gone g;
  DELETE FROM user_devices d WHERE d.user_id = p_user AND d.proved_at IS NULL;
  DELETE FROM pay_keys k WHERE k.user_id = p_user AND NOT taskiem_push_device_live(p_user, k.device_id);
  DELETE FROM push_subscriptions n WHERE n.user_id = p_user
     AND CASE WHEN n.device_id IS NOT NULL THEN NOT taskiem_push_device_live(p_user, n.device_id) ELSE n.created_at >= v_web END;
  -- What was sent and not used yet, and what a signed-in stranger began.
  DELETE FROM phone_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_codes c WHERE c.number = v_number OR c.user_id = p_user;
  DELETE FROM chat_signin_links l WHERE l.user_id = p_user;
  DELETE FROM second_proof_links l WHERE l.user_id = p_user;
  DELETE FROM telegram_link_codes c WHERE c.user_id = p_user;
  DELETE FROM chat_link_requests l WHERE l.user_id = p_user AND l.used_at IS NULL;
  DELETE FROM email_verifications e WHERE e.user_id = p_user AND e.used_at IS NULL;
  SELECT u.email INTO v_email FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid';
  v_in := EXISTS (SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status <> 'deleted' AND t.kind <> 'personal' WHERE m.user_id = p_user);
  -- Whoever is still signed in adds the number they have themselves.
  v_used := EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = p_user AND s.revoked_at IS NULL AND s.expires_at > now());
  IF v_in AND NOT v_used AND v_email IS NULL AND NOT EXISTS (SELECT 1 FROM webauthn_credentials c WHERE c.user_id = p_user) THEN
    RAISE EXCEPTION 'they are in a business and have no other way in: recover the account with the number they have now' USING ERRCODE = '55000';
  END IF;
  DELETE FROM whatsapp_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  DELETE FROM telegram_bindings b WHERE b.user_id = p_user AND b.number = v_number;
  IF NOT v_in AND NOT v_used THEN
    INSERT INTO accounts_set_aside AS a (user_id, claim_hash) VALUES (p_user, CASE WHEN v_email IS NOT NULL THEN p_claim END)
    ON CONFLICT (user_id) DO UPDATE SET set_aside_at = now(), claim_hash = EXCLUDED.claim_hash, looked_at = NULL;
  END IF;
  RETURN QUERY SELECT v_number, v_email, NOT v_in AND NOT v_used, v_ended;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_owner_replace(p_tenant uuid, p_user uuid, p_proofs text[], p_note text, p_asked_by text, p_by text, p_wait interval, p_quiet interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v_id uuid; v_status text;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT t.status INTO v_status FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal';
  IF v_status IS NULL OR v_status = 'deleted' THEN
    RAISE EXCEPTION 'no such organisation' USING ERRCODE = 'P0002';
  ELSIF v_status <> 'active' THEN
    RAISE EXCEPTION 'the business is suspended: resume it first' USING ERRCODE = '55000';
  ELSIF NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.status = 'active') THEN
    RAISE EXCEPTION 'the new owner needs an account that is open' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM account_locks l WHERE l.user_id = p_user AND l.ended_at IS NULL) THEN
    RAISE EXCEPTION 'the new owner''s account is locked' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = p_tenant AND m.user_id = p_user AND m.role = 'owner') THEN
    RAISE EXCEPTION 'they are an owner of it already' USING ERRCODE = '55000';
  ELSIF EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = p_tenant AND m.role = 'owner' AND u.status = 'active'
                 AND taskiem_last_used(u.id) > now() - p_quiet) THEN
    RAISE EXCEPTION 'an owner used Taskiem in the last % days: they can add an owner themselves, in Members', extract(day FROM p_quiet) USING ERRCODE = '55000';
  END IF;
  INSERT INTO owner_replacements (tenant_id, user_id, proofs, note, asked_by, started_by, ends_at)
    VALUES (p_tenant, p_user, p_proofs, p_note, p_asked_by, p_by, now() + p_wait) RETURNING id INTO v_id;
  RETURN v_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_partner_set(p_tenant uuid, p_max integer, p_day bigint, p_month bigint, p_caps text[], p_by text)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  IF NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.parent_id IS NULL AND t.kind <> 'personal' AND t.status = 'active') THEN
    RAISE EXCEPTION 'only an active business that is under no other can be a partner' USING ERRCODE = '55000';
  END IF;
  INSERT INTO partners AS p (tenant_id, max_subtenants, subtenant_runs_per_day, subtenant_runs_per_month, capabilities, updated_by)
  VALUES (p_tenant, p_max, p_day, p_month, COALESCE(p_caps, '{}'), p_by)
  ON CONFLICT (tenant_id) DO UPDATE SET max_subtenants = EXCLUDED.max_subtenants, subtenant_runs_per_day = EXCLUDED.subtenant_runs_per_day,
    subtenant_runs_per_month = EXCLUDED.subtenant_runs_per_month, capabilities = EXCLUDED.capabilities, updated_by = p_by, updated_at = now();
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_payout_holds(p_past boolean)
 RETURNS TABLE(id uuid, tenant_id uuid, name text, person uuid, scope text, reason text, held_by text, held_at timestamp with time zone, lifted_by text, lifted_why text, lifted_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT h.id, h.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, s.user_id, h.scope, h.reason, h.held_by, h.held_at, h.lifted_by, h.lifted_why, h.lifted_at
    FROM payout_holds h LEFT JOIN tenants t ON t.id = h.tenant_id LEFT JOIN money_spaces s ON s.tenant_id = h.tenant_id AND t.kind = 'personal'
   WHERE (h.lifted_at IS NOT NULL) = p_past ORDER BY COALESCE(h.lifted_at, h.held_at) DESC LIMIT CASE WHEN p_past THEN 100 ELSE 1000 END;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_person(p_id uuid)
 RETURNS jsonb
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v jsonb;
  v_code_number text;
BEGIN
  PERFORM taskiem_platform_check();
  -- The number a sign-in code finds them by, as taskiem_auth_phone_user.
  SELECT x.number INTO v_code_number FROM (
    SELECT p.number, 1 AS n FROM user_phones p WHERE p.user_id = p_id
    UNION ALL SELECT b.number, 2 FROM whatsapp_bindings b WHERE b.user_id = p_id AND b.dormant_at IS NULL
    UNION ALL SELECT b.number, 3 FROM telegram_bindings b WHERE b.user_id = p_id AND b.dormant_at IS NULL AND b.number IS NOT NULL) x ORDER BY x.n LIMIT 1;
  SELECT jsonb_build_object(
    'id', u.id,
    'name', COALESCE((SELECT p.name FROM person_profiles p WHERE p.person_id = u.id), ''),
    'status', CASE WHEN u.deleted_at IS NOT NULL THEN 'deleted' ELSE u.status END,
    'chats_suspended', COALESCE((SELECT p.suspended FROM person_profiles p WHERE p.person_id = u.id), false),
    'email', u.email, 'email_confirmed', u.email_verified_at IS NOT NULL,
    'created_at', u.created_at, 'deleted_at', u.deleted_at,
    'last_used_at', taskiem_person_last_used(u.id),
    'phone', (SELECT jsonb_build_object('number', p.number, 'confirmed_at', p.verified_at, 'last_signin_at', p.last_signin_at) FROM user_phones p WHERE p.user_id = u.id),
    'phone_codes_to', COALESCE(v_code_number, ''), 'code_signin', u.chat_signin,
    'set_aside_at', (SELECT a.set_aside_at FROM accounts_set_aside a WHERE a.user_id = u.id),
    'password', u.password_hash IS NOT NULL AND u.password_hash <> '', 'passkey_only', u.passkey_only,
    'passkeys', (SELECT jsonb_build_object('count', count(*), 'last_used_at', max(c.last_used_at)) FROM webauthn_credentials c WHERE c.user_id = u.id),
    'authenticator', (SELECT jsonb_build_object('on', count(m.totp_confirmed_at) > 0, 'locked_until', max(m.totp_locked_until) FILTER (WHERE m.totp_locked_until > now())) FROM member_mfa m WHERE m.user_id = u.id),
    'pin', (SELECT jsonb_build_object('set_at', p.set_at, 'locked_until', CASE WHEN p.locked_until > now() THEN p.locked_until END) FROM whatsapp_pins p WHERE p.user_id = u.id),
    'whatsapp', (SELECT jsonb_build_object('number', b.number, 'since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM whatsapp_bindings b WHERE b.user_id = u.id),
    'telegram', (SELECT jsonb_build_object('since', b.verified_at, 'last_at', b.last_active_at, 'dormant', b.dormant_at IS NOT NULL) FROM telegram_bindings b WHERE b.user_id = u.id),
    'sessions', (SELECT COALESCE(jsonb_agg(jsonb_build_object('how', x.auth_method, 'device', x.device_platform, 'since', x.created_at, 'last_at', x.last_used_at) ORDER BY COALESCE(x.last_used_at, x.created_at) DESC), '[]')
       FROM (SELECT s.* FROM (SELECT s.auth_method, s.device_platform, s.created_at, s.last_used_at FROM sessions s WHERE s.user_id = u.id AND u.status = 'active' AND s.revoked_at IS NULL AND s.expires_at > now()
              AND (s.tenant_id IS NULL OR EXISTS (SELECT 1 FROM tenants t WHERE t.id = s.tenant_id AND t.status = 'active'))
             ORDER BY COALESCE(s.last_used_at, s.created_at) DESC LIMIT 20) s) x),
    'codes', (SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY x.at DESC), '[]') FROM (
       SELECT c.* FROM (
         -- went: handed on (true), refused (false), or not known. A code
         -- someone else asked for, to this number, is theirs and not shown.
         SELECT c.purpose AS what, c.sent_via AS via, c.created_at AS at, c.expires_at, c.sends, c.failures, c.locked_until, c.proven_at IS NOT NULL AS used, false AS stopped,
                CASE WHEN c.send_failed_at >= c.created_at THEN false WHEN c.sent_at >= c.created_at THEN true END AS went FROM phone_codes c
          WHERE c.user_id = u.id OR c.user_id IS NULL AND c.number = v_code_number
         -- A chat or WhatsApp code that worked is kept as one that ran out
         -- with every try spent (taskiem_auth_chat_code_check: and no
         -- strikes; taskiem_wa_otp_verify: before its 10 minutes).
         UNION ALL SELECT 'chat_sign_in', c.channel, c.created_at, c.expires_at, c.sends, CASE WHEN c.strikes = 0 THEN 0 ELSE c.failures END, c.locked_until,
                c.failures >= 5 AND c.strikes = 0, c.failures >= 5 AND c.strikes > 0, NULL FROM chat_signin_codes c WHERE c.user_id = u.id
         UNION ALL SELECT 'whatsapp_link', 'whatsapp', c.created_at, c.expires_at, c.sends, CASE WHEN c.failures >= 5 AND c.expires_at < c.created_at + interval '10 minutes' THEN 0 ELSE c.failures END, NULL,
                c.failures >= 5 AND c.expires_at < c.created_at + interval '10 minutes', c.failures >= 5 AND c.expires_at >= c.created_at + interval '10 minutes', NULL FROM whatsapp_otps c WHERE c.user_id = u.id
         UNION ALL SELECT 'password_reset', c.origin, c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL, c.failures >= 5, NULL FROM password_resets c WHERE c.user_id = u.id
         UNION ALL SELECT 'email_confirm', 'email', c.created_at, c.expires_at, 1, c.failures, NULL, c.used_at IS NOT NULL, c.failures >= 5, NULL FROM email_verifications c WHERE c.user_id = u.id
         UNION ALL SELECT 'chat_link', c.channel, c.created_at, c.expires_at, 1, 0, NULL, c.used_at IS NOT NULL, false, NULL FROM chat_signin_links c WHERE c.user_id = u.id
         UNION ALL SELECT 'second_proof', 'email', c.created_at, c.expires_at, 1, 0, NULL, c.used_at IS NOT NULL, false, NULL FROM second_proof_links c WHERE c.user_id = u.id
       ) c ORDER BY c.at DESC LIMIT 20) x),
    'businesses', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', x.id, 'name', x.name, 'status', x.status, 'roles', x.roles) ORDER BY ('owner' = ANY (x.roles)) DESC, x.name, x.id), '[]')
       FROM (SELECT t.id, t.name, t.status, array_agg(DISTINCT m.role ORDER BY m.role) AS roles FROM memberships m JOIN tenants t ON t.id = m.tenant_id
              WHERE m.user_id = u.id AND t.kind <> 'personal' AND t.status <> 'deleted' GROUP BY t.id, t.name, t.status) x),
    'money_space', (SELECT t.status FROM money_spaces s JOIN tenants t ON t.id = s.tenant_id WHERE s.user_id = u.id LIMIT 1),
    -- Only a request to delete is ever tied to an account, once its owner
    -- was told of it.
    'delete_asked', EXISTS (SELECT 1 FROM data_requests d WHERE d.person_id = u.id AND d.closed_at IS NULL))
  INTO v FROM users u WHERE u.id = p_id;
  RETURN v;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_photos(p_state text, p_id uuid, p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, tenant_id uuid, business text, urls jsonb, moderation text, reason text, created_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT m.id, m.tenant_id, t.name, m.urls, m.moderation, m.moderation_reason, m.created_at
    FROM storefront_media m JOIN tenants t ON t.id = m.tenant_id
   WHERE (m.id = p_id OR p_id IS NULL AND m.moderation = p_state AND t.status = 'active' AND t.kind <> 'personal')
   ORDER BY CASE WHEN p_state = 'unreviewed' THEN m.created_at END, m.created_at DESC, m.id LIMIT p_limit OFFSET p_offset;
END
$function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_plan_counts()
 RETURNS TABLE(status text, plan_id text, plan text, n bigint, monthly_kobo bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.status, s.plan_id, p.name, count(*), sum(CASE s.billing_interval WHEN 'annual' THEN p.annual_kobo / 12 ELSE p.monthly_kobo END)::bigint
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id
   WHERE t.status <> 'deleted' AND t.kind <> 'personal' GROUP BY s.status, s.plan_id, p.name ORDER BY s.status, count(*) DESC, s.plan_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_quiet(p_limit integer, p_offset integer)
 RETURNS TABLE(id uuid, name text, plan_id text, subscription_status text, last_day date, active_days integer, used text[], case_open boolean, total bigint)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  SELECT t.id, t.name, s.plan_id, s.status, a.last_day, a.active_days, a.used,
         EXISTS (SELECT 1 FROM support_cases c WHERE c.tenant_id = t.id AND c.state <> 'closed'), count(*) OVER ()
    FROM tenant_activity a JOIN tenants t ON t.id = a.tenant_id LEFT JOIN subscriptions s ON s.tenant_id = t.id
   WHERE t.status = 'active' AND t.kind <> 'personal' AND a.active_days >= 3
     AND a.last_day <= (now() AT TIME ZONE 'Africa/Lagos')::date - 14 AND a.last_day > (now() AT TIME ZONE 'Africa/Lagos')::date - 62
     AND NOT EXISTS (SELECT 1 FROM partners p JOIN embed_apps e ON e.tenant_id = p.tenant_id AND e.status = 'active' AND e.white_label
                      WHERE p.tenant_id = t.parent_id AND 'white_label' = ANY (p.capabilities))
   ORDER BY a.active_days DESC, a.last_day DESC, t.id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 200) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_recovery_start(p_user uuid, p_number text, p_keep_email boolean, p_email_only boolean, p_proofs text[], p_note text, p_businesses uuid[], p_asked_by text, p_by text, p_stop bytea, p_yes bytea, p_wait interval)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE
  v_lock uuid;
  v_id uuid;
BEGIN
  PERFORM taskiem_platform_check();
  SELECT l.id INTO v_lock FROM account_locks l JOIN users u ON u.id = l.user_id AND u.status = 'active' WHERE l.user_id = p_user AND l.ended_at IS NULL FOR UPDATE OF l;
  IF v_lock IS NULL THEN
    RAISE EXCEPTION 'lock the account first' USING ERRCODE = '55000';
  END IF;
  IF taskiem_number_elsewhere(p_user, p_number) THEN
    RAISE EXCEPTION 'that number is on another account: release it there first' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM account_recoveries r WHERE r.user_id = p_user AND r.stopped_by = 'a contact') THEN
    RAISE EXCEPTION 'every contact can stop it, unless one stopped it before' USING ERRCODE = '55000';
  END IF;
  IF p_email_only AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = p_user AND u.email_verified_at IS NOT NULL AND u.email NOT LIKE '%.taskiem.invalid') THEN
    RAISE EXCEPTION 'they have no confirmed email, so nobody could stop it' USING ERRCODE = '55000';
  END IF;
  IF EXISTS (SELECT 1 FROM unnest(p_businesses) b WHERE NOT EXISTS (
       SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.kind <> 'personal' AND t.status <> 'deleted'
        WHERE m.user_id = p_user AND m.tenant_id = b AND m.role = 'owner')) THEN
    RAISE EXCEPTION 'they do not own that business' USING ERRCODE = '55000';
  END IF;
  INSERT INTO account_recoveries (user_id, lock_id, proofs, note, number, keep_email, email_only, asked_by, started_by, ends_at, stop_hashes, yes_hash)
  VALUES (p_user, v_lock, p_proofs, p_note, p_number, p_keep_email, p_email_only, p_asked_by, p_by, now() + p_wait, ARRAY[p_stop], p_yes)
  RETURNING account_recoveries.id INTO v_id;
  -- One recovered days ago, and locked again: its hold ends with this one,
  -- and not before.
  UPDATE account_recoveries r SET paid_at = now() WHERE r.user_id = p_user AND r.done_at IS NOT NULL AND r.paid_at IS NULL;
  UPDATE payout_holds h SET lock_id = v_lock WHERE h.lifted_at IS NULL AND h.lock_id IN (SELECT l.id FROM account_locks l WHERE l.user_id = p_user);
  INSERT INTO payout_holds (tenant_id, scope, reason, held_by, lock_id)
  SELECT x.t, 'all', 'The account of its owner is being recovered', p_by, v_lock
    FROM (SELECT unnest(p_businesses) AS t UNION SELECT s.tenant_id FROM money_spaces s WHERE s.user_id = p_user) x ON CONFLICT DO NOTHING;
  RETURN v_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_stuck(p_kind text)
 RETURNS TABLE(kind text, tenant_id uuid, business text, n bigint, oldest timestamp with time zone, whats text[], error text)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT s.kind, s.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, count(*), min(s.since),
           COALESCE(array_agg(DISTINCT s.what) FILTER (WHERE s.what IS NOT NULL), '{}'),
           (array_agg(s.error ORDER BY s.since DESC) FILTER (WHERE s.error IS NOT NULL))[1]
      FROM taskiem_stuck_rows() s JOIN tenants t ON t.id = s.tenant_id
     WHERE p_kind = '' OR s.kind = p_kind
     GROUP BY s.kind, s.tenant_id, t.kind, t.name ORDER BY min(s.since), s.tenant_id;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_subscriptions(p_status text, p_limit integer, p_offset integer)
 RETURNS TABLE(tenant_id uuid, name text, suspended boolean, plan text, billing_interval text, status text, period_end timestamp with time zone, trial_end timestamp with time zone, comp_until timestamp with time zone, past_due_since timestamp with time zone, ends boolean, next_plan text, credit_kobo bigint, invoice_id uuid, invoice text, owed_kobo bigint, due_at timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT s.tenant_id, t.name, t.status = 'suspended', p.name, s.billing_interval, s.status, s.period_end, s.trial_end, s.comp_until,
         s.past_due_since, s.cancel_at_period_end, n.name, s.credit_kobo, i.id, i.number, i.total_kobo, i.due_at
    FROM subscriptions s JOIN tenants t ON t.id = s.tenant_id JOIN plans p ON p.id = s.plan_id LEFT JOIN plans n ON n.id = s.pending_plan_id
    LEFT JOIN LATERAL (SELECT x.id, x.number, x.total_kobo, x.due_at FROM invoices x
                        WHERE x.tenant_id = s.tenant_id AND x.status IN ('open', 'uncollectible') AND NOT x.meta ? 'credit_left_kobo' ORDER BY x.issued_at DESC LIMIT 1) i ON true
   WHERE t.status <> 'deleted' AND t.kind <> 'personal'
     AND CASE p_status WHEN '' THEN true WHEN 'unpaid' THEN s.status IN ('past_due', 'degraded') ELSE s.status = p_status END
   ORDER BY CASE WHEN p_status = 'unpaid' THEN s.past_due_since WHEN p_status = 'trial' THEN s.trial_end WHEN p_status = 'comped' THEN s.comp_until
                 WHEN p_status = 'active' THEN s.period_end END NULLS LAST, s.created_at DESC, s.tenant_id
   LIMIT LEAST(GREATEST(COALESCE(p_limit, 50), 1), 500) OFFSET GREATEST(COALESCE(p_offset, 0), 0);
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_ops_wallet_trouble()
 RETURNS TABLE(tenant_id uuid, name text, what text, since timestamp with time zone)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
  WITH w AS (
    SELECT m.tenant_id, t.name, m.account_number IS NOT NULL AS numbered, m.created_at, m.withdraw_workflow_id, m.sweep_workflow_id
      FROM receive_money m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind <> 'personal'
  )
  SELECT * FROM (
    SELECT w.tenant_id, w.name, 'no_number'::text, w.created_at FROM w WHERE NOT w.numbered AND w.created_at < now() - interval '1 hour'
    UNION ALL
    SELECT w.tenant_id, w.name, 'not_read', COALESCE(l.last_ok_at, w.created_at) FROM w JOIN money_lookbacks l ON l.tenant_id = w.tenant_id AND l.channel = 'iswallet/taskiem' AND l.failures >= 3
    UNION ALL
    SELECT w.tenant_id, w.name, CASE WHEN r.status = 'failed' THEN 'failed' ELSE 'waiting' END, r.started_at
      FROM w CROSS JOIN LATERAL unnest(ARRAY[w.withdraw_workflow_id, w.sweep_workflow_id]) AS f(id)
      CROSS JOIN LATERAL (SELECT q.id, q.status, q.started_at FROM runs q WHERE q.tenant_id = w.tenant_id AND q.workflow_id = f.id AND q.started_at > now() - interval '14 days'
                           ORDER BY q.started_at DESC LIMIT 1) r
     WHERE f.id IS NOT NULL
       AND (r.status = 'failed' OR r.status IN ('running', 'waiting') AND r.started_at < now() - interval '1 day'
            AND EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id AND e.type = 'StepCompleted' AND e.step_id IN ('withdraw', 'sweep')))
  ) x(tenant_id, name, what, since) ORDER BY x.what = 'no_number', x.since LIMIT 500;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_recovery_finish(p_id uuid, p_pay_after interval)
 RETURNS TABLE(outcome text, user_id uuid, businesses uuid[], keys integer)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
#variable_conflict use_column
DECLARE
  r account_recoveries;
  l account_locks;
  v_keys integer;
BEGIN
  SELECT x.* INTO r FROM account_recoveries x WHERE x.id = p_id AND x.stopped_at IS NULL AND x.done_at IS NULL AND x.confirmed_at IS NOT NULL AND x.ends_at <= now() FOR UPDATE;
  IF r.id IS NULL OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = r.user_id AND u.status = 'active') THEN
    RETURN;
  END IF;
  IF taskiem_number_elsewhere(r.user_id, r.number) THEN
    IF r.problem IS NULL THEN
      UPDATE account_recoveries x SET problem = 'The new number is on another account now: release it there' WHERE x.id = p_id;
      RETURN QUERY SELECT 'taken', r.user_id, '{}'::uuid[], 0;
    END IF;
    RETURN;
  END IF;
  UPDATE account_recoveries x SET done_at = now(), pays_from = now() + p_pay_after, problem = NULL WHERE x.id = p_id;
  -- The triggers of a locked account let nothing change until it is not.
  UPDATE account_locks x SET ended_by = r.started_by, ended_why = 'Recovered: ' || r.note, ended_at = now() WHERE x.id = r.lock_id RETURNING x.* INTO l;
  UPDATE sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  UPDATE invitee_sessions s SET revoked_at = now() WHERE s.user_id = r.user_id AND s.revoked_at IS NULL;
  DELETE FROM webauthn_credentials x WHERE x.user_id = r.user_id;
  DELETE FROM member_mfa x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_pins x WHERE x.user_id = r.user_id;
  DELETE FROM pay_keys x WHERE x.user_id = r.user_id;
  DELETE FROM whatsapp_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM telegram_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM slack_bindings x WHERE x.user_id = r.user_id;
  DELETE FROM user_devices x WHERE x.user_id = r.user_id;
  DELETE FROM push_subscriptions x WHERE x.user_id = r.user_id;
  DELETE FROM password_resets x WHERE x.user_id = r.user_id;
  DELETE FROM invitation_links x WHERE x.user_id = r.user_id; -- they sign in, for 7 days
  DELETE FROM second_proof_links x WHERE x.user_id = r.user_id;
  DELETE FROM accounts_set_aside x WHERE x.user_id = r.user_id;
  -- API keys someone else may have made while they had the account: older
  -- ones go on, since a business's programs use them.
  UPDATE api_keys k SET revoked_at = now() WHERE k.owner_id = r.user_id AND k.revoked_at IS NULL AND k.created_at > l.locked_at - interval '30 days';
  GET DIAGNOSTICS v_keys = ROW_COUNT;
  UPDATE users u SET password_hash = NULL, password_chosen_at = NULL, chat_signin = true, passkey_only = false, sign_in_way_due = true,
         email = CASE WHEN r.keep_email THEN u.email ELSE 'person+' || encode(substring(sha256(convert_to('taskiem-person:' || u.id, 'UTF8')) FOR 8), 'hex') || '@phone.taskiem.invalid' END,
         email_verified_at = CASE WHEN r.keep_email THEN u.email_verified_at END
   WHERE u.id = r.user_id;
  INSERT INTO user_phones AS p (user_id, number) VALUES (r.user_id, r.number)
  ON CONFLICT (user_id) DO UPDATE SET number = EXCLUDED.number, verified_at = now(), last_signin_at = NULL, last_used_at = now();
  RETURN QUERY SELECT 'done', r.user_id, COALESCE((SELECT array_agg(DISTINCT m.tenant_id) FROM memberships m JOIN tenants t ON t.id = m.tenant_id AND t.status = 'active' AND t.kind <> 'personal'
     WHERE m.user_id = r.user_id), '{}'), v_keys;
END $function$;
CREATE OR REPLACE FUNCTION public.taskiem_support_open(p_ref uuid, p_entry uuid, p_box uuid, p_sealed bytea, p_body bytea, p_about text, p_source text, p_person uuid, p_tenant uuid, p_due timestamp with time zone, p_by text, p_assignee uuid)
 RETURNS TABLE(number bigint, due timestamp with time zone, made boolean)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
DECLARE v support_cases;
BEGIN
  IF p_source = 'staff' THEN
    PERFORM taskiem_platform_check();
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_entry::text));
  ELSIF p_person IS NULL OR p_person IS DISTINCT FROM taskiem_person_scope() THEN
    RAISE EXCEPTION 'a case is opened by its person' USING ERRCODE = '42501';
  ELSE
    -- One at a time, so that the count below holds.
    PERFORM pg_advisory_xact_lock(hashtext('support:' || p_person::text));
  END IF;
  SELECT c.* INTO v FROM support_entries e JOIN support_cases c ON c.id = e.case_id
   WHERE e.id = p_entry AND c.person_id IS NOT DISTINCT FROM p_person AND (c.source = 'staff') = (p_source = 'staff');
  IF v.id IS NOT NULL THEN
    RETURN QUERY SELECT v.id, v.reply_due_at, false;
    RETURN;
  END IF;
  IF EXISTS (SELECT 1 FROM support_entries e WHERE e.id = p_entry) THEN RAISE EXCEPTION 'this id was used for another message' USING ERRCODE = '55000'; END IF;
  -- Those that wait for us, not those we answered.
  IF p_source <> 'staff' AND (SELECT count(*) FROM support_cases c WHERE c.person_id = p_person AND c.state = 'open') >= 5 THEN
    RAISE EXCEPTION 'you have 5 questions open with us already: write in one of them' USING ERRCODE = '55000';
  END IF;
  IF p_tenant IS NOT NULL AND NOT EXISTS (SELECT 1 FROM tenants t WHERE t.id = p_tenant AND t.kind <> 'personal' AND t.status <> 'deleted'
      AND (p_source = 'staff' OR EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = t.id AND m.user_id = p_person))) THEN
    IF p_source = 'staff' THEN RAISE EXCEPTION 'no such business' USING ERRCODE = 'P0002'; END IF;
    p_tenant := NULL;  -- where they were signed in is not a business of theirs
  END IF;
  INSERT INTO support_cases (ref, box_id, sealed, about, source, person_id, tenant_id, reply_due_at, waiting_since, assignee)
    VALUES (p_ref, p_box, p_sealed, p_about, p_source, p_person, p_tenant, p_due, now(), p_assignee) RETURNING * INTO v;
  INSERT INTO support_entries (id, case_id, kind, written_by, box_id, sealed) VALUES (p_entry, v.id, 'message', p_by, p_box, p_body);
  RETURN QUERY SELECT v.id, v.reply_due_at, true;
END
$function$;
-- +goose StatementEnd
DROP FUNCTION taskiem_together_due(int);
DROP FUNCTION taskiem_group_closed(uuid);
DROP FUNCTION taskiem_group_money_space(uuid, uuid);
DROP TABLE group_pay_settings;
DROP TABLE together_moves;
DROP TABLE together_backs;
DROP TABLE together_shares;
DROP TABLE togethers;
DROP TABLE group_unit_people;
DROP TABLE group_units;
DROP TABLE group_money_spaces;
DROP FUNCTION taskiem_together_move();
DROP FUNCTION taskiem_together_moves_fixed();
DELETE FROM you_pays WHERE kind = 'together';
DELETE FROM money_alarms WHERE kind = 'group_back';
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ', 'app_untold'));
ALTER TABLE you_pays DROP CONSTRAINT you_pays_kind_check, DROP CONSTRAINT you_pays_outcome_check,
  ADD CONSTRAINT you_pays_kind_check CHECK (kind IN ('order', 'invoice', 'share', 'app')),
  ADD CONSTRAINT you_pays_outcome_check CHECK (outcome IN ('counted', 'by_bank', 'not_counted', 'marked', 'not_marked', 'credit'));
UPDATE payments SET last4 = '0000' WHERE last4 = '';
ALTER TABLE payments DROP CONSTRAINT payments_last4_check,
  ADD CONSTRAINT payments_last4_check CHECK (last4 ~ '^[0-9]{4}$');
-- A group's money space stays as a closed one: its money log is kept.
UPDATE tenants SET kind = 'personal', status = 'deleted', suspended_by = NULL WHERE kind = 'group';
ALTER TABLE tenants DROP CONSTRAINT tenants_kind_check,
  ADD CONSTRAINT tenants_kind_check CHECK (kind IN ('business', 'workflows', 'personal'));
