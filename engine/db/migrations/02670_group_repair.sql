-- Pay together, phase 2: a repair (docs/spec/pay-together.md §5.3 to §5.8,
-- §6; the switch TASKIEM_TOGETHER, off).
--
-- * group_money_spaces.building: whether a share belongs to a flat (a unit
--   with a label) or to a member; NULL until someone says.
-- * togethers: who it pays (a bank account, sealed, or a Taskiem wallet),
--   what they get and the bank's fee on top, the day, the quote's photo and
--   its card in the group. complete is waiting_yes now: every share is in,
--   and two people must agree before any money leaves.
-- * together_yeses: who agreed, or not. The ledger itself refuses money out
--   with fewer than two.
-- * together_outs: the payment to whoever the bill is for, sent once; its
--   money is out of the bill's ledger when the bank says it arrived.
-- * together_shares gains left_out (the others share its part) and who said
--   they cannot pay yet.
-- * together_backs gains change: what was left of the bank's fee.
-- * together_news: what is to be told, written with what it tells of.

-- +goose Up
ALTER TABLE group_money_spaces
  ADD COLUMN building        boolean,
  ADD COLUMN only_admins_ask boolean NOT NULL DEFAULT false;
GRANT UPDATE (building, only_admins_ask) ON group_money_spaces TO taskiem_app;

ALTER TABLE togethers DROP CONSTRAINT togethers_state_check;
ALTER TABLE togethers DROP CONSTRAINT togethers_why_check;
UPDATE togethers SET state = 'waiting_yes' WHERE state = 'complete';
ALTER TABLE togethers
  -- collecting, short (the day passed and it is not complete), waiting_yes
  -- (every share is in), sending, done, stuck (the bank did not pay it),
  -- returning (giving it back), returned.
  ADD CONSTRAINT togethers_state_check CHECK (state IN ('collecting', 'short', 'waiting_yes', 'sending', 'done', 'stuck', 'returning', 'returned')),
  -- given_back: who asked chose it; silence: nobody did anything for 7 days.
  ADD CONSTRAINT togethers_why_check CHECK (why IN ('cancelled', 'given_back', 'silence', 'group_gone', 'group_closed')),
  ADD COLUMN what          text NOT NULL DEFAULT 'other' CHECK (what IN ('light', 'water', 'repair', 'security', 'event', 'trip', 'gift', 'other')),
  -- What they get, and what the bank may take on top: the whole.
  ADD COLUMN pay_kobo      bigint CHECK (pay_kobo >= 100),
  ADD COLUMN fee_kobo      bigint NOT NULL DEFAULT 0 CHECK (fee_kobo >= 0),
  ADD COLUMN payee_kind    text CHECK (payee_kind IN ('bank', 'wallet')),
  -- The account as the bank names it; its number sealed.
  ADD COLUMN payee_name    text CHECK (char_length(payee_name) BETWEEN 1 AND 200),
  ADD COLUMN payee_bank    text CHECK (char_length(payee_bank) BETWEEN 1 AND 120),
  ADD COLUMN payee_code    text CHECK (char_length(payee_code) BETWEEN 1 AND 20),
  ADD COLUMN payee_last4   text CHECK (payee_last4 ~ '^[0-9]{4}$'),
  ADD COLUMN payee_sealed  jsonb CHECK (jsonb_typeof(payee_sealed) = 'object'),
  -- The member whose wallet it is, and that wallet's money space.
  ADD COLUMN payee_person  uuid REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN payee_tenant  uuid REFERENCES tenants(id),
  ADD COLUMN due_on        date NOT NULL DEFAULT ((now() AT TIME ZONE 'Africa/Lagos')::date + 7),
  -- How often it was given more days.
  ADD COLUMN extended      smallint NOT NULL DEFAULT 0 CHECK (extended BETWEEN 0 AND 3),
  -- The photo of the bill or the quote, and its card: messages of the group.
  ADD COLUMN photo_message uuid,
  ADD COLUMN message_id    uuid,
  -- The day it reminded by itself, and when someone last pressed Remind.
  ADD COLUMN reminded_on   date,
  ADD COLUMN reminded_at   timestamptz,
  -- An admin was told that nobody chose.
  ADD COLUMN admin_told    boolean NOT NULL DEFAULT false,
  ADD COLUMN changed_at    timestamptz NOT NULL DEFAULT clock_timestamp(),
  ADD CONSTRAINT togethers_payee_check CHECK (
    CASE payee_kind
      WHEN 'bank' THEN payee_name IS NOT NULL AND payee_bank IS NOT NULL AND payee_code IS NOT NULL AND payee_last4 IS NOT NULL AND payee_sealed IS NOT NULL AND payee_tenant IS NULL
      WHEN 'wallet' THEN payee_name IS NOT NULL AND payee_tenant IS NOT NULL AND payee_sealed IS NULL AND fee_kobo = 0
      ELSE true END),
  ADD CONSTRAINT togethers_whole_check CHECK (payee_kind IS NULL OR pay_kobo + fee_kobo = total_kobo),
  -- Nothing is sent, or asked to be agreed to, with nobody to send it to.
  ADD CONSTRAINT togethers_sent_check CHECK (state NOT IN ('sending', 'done', 'stuck') OR payee_kind IS NOT NULL);
DROP INDEX togethers_open;
CREATE INDEX togethers_open ON togethers (tenant_id) WHERE state IN ('collecting', 'short', 'waiting_yes', 'stuck');
CREATE INDEX togethers_changed ON togethers (changed_at);
GRANT UPDATE (due_on, extended, message_id, reminded_on, reminded_at, admin_told) ON togethers TO taskiem_app;
GRANT SELECT (due_on, reminded_on, admin_told, changed_at, created_at) ON togethers TO taskiem_dispatch;

ALTER TABLE together_shares DROP CONSTRAINT together_shares_state_check, DROP CONSTRAINT together_shares_check,
  ADD CONSTRAINT together_shares_state_check CHECK (state IN ('asked', 'left_out', 'paid', 'returning', 'returned')),
  ADD CONSTRAINT together_shares_check CHECK ((state IN ('asked', 'left_out')) = (payment_id IS NULL)),
  ADD COLUMN cant_at timestamptz,
  ADD COLUMN cant_by uuid REFERENCES users(id) ON DELETE SET NULL;
GRANT UPDATE (cant_at, cant_by) ON together_shares TO taskiem_app;

-- Since when a person lives in a unit: who moves into a flat after a bill was
-- asked does not speak for it.
ALTER TABLE group_unit_people ADD COLUMN since timestamptz NOT NULL DEFAULT now();

CREATE TABLE together_yeses (
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL,
  person_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  yes         boolean NOT NULL,
  -- How they proved it was them: pin, passkey; NULL for a no.
  proof       text CHECK (proof IN ('pin', 'passkey')),
  at          timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (together_id, person_id),
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id),
  CHECK (yes = (proof IS NOT NULL))
);

CREATE TABLE together_outs (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  -- One payment for a bill, however often it is tried.
  together_id uuid NOT NULL UNIQUE,
  amount_kobo bigint NOT NULL CHECK (amount_kobo > 0),
  -- due, waiting (refused for now: a limit, a hold), pending (the bank has
  -- it), sent, stuck (refused, or the bank sent it back).
  state       text NOT NULL DEFAULT 'due' CHECK (state IN ('due', 'waiting', 'pending', 'sent', 'stuck')),
  -- limit, hold, short, refused, reversed, unknown.
  why         text CHECK (why IN ('limit', 'hold', 'short', 'refused', 'reversed', 'unknown')),
  attempt     int NOT NULL DEFAULT 1,
  asked_at    timestamptz,
  payout_ref  text,
  fee_kobo    bigint CHECK (fee_kobo >= 0),
  tries       int NOT NULL DEFAULT 0,
  next_at     timestamptz NOT NULL DEFAULT now(),
  created_at  timestamptz NOT NULL DEFAULT now(),
  sent_at     timestamptz,
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id),
  CHECK ((state = 'sent') = (sent_at IS NOT NULL)),
  CHECK (state NOT IN ('pending', 'sent') OR payout_ref IS NOT NULL)
);
CREATE INDEX together_outs_due ON together_outs (next_at) WHERE state IN ('due', 'waiting', 'pending');

ALTER TABLE together_backs DROP CONSTRAINT together_backs_reason_check, DROP CONSTRAINT together_backs_payment_id_key,
  ADD CONSTRAINT together_backs_reason_check CHECK (reason IN ('ended', 'late', 'twice', 'change'));
CREATE UNIQUE INDEX together_backs_payment ON together_backs (payment_id) WHERE reason <> 'change';
CREATE INDEX together_backs_of_payment ON together_backs (payment_id);

-- undone: what was paid out, back in the group's wallet.
ALTER TABLE together_moves DROP CONSTRAINT together_moves_direction_check,
  ADD CONSTRAINT together_moves_direction_check CHECK (direction IN ('in', 'out', 'back', 'undone')),
  ADD COLUMN payout_ref text;
-- None before now, but for a database that went back to 02660.
ALTER TABLE together_moves DISABLE TRIGGER USER;
UPDATE together_moves SET payout_ref = 'before:' || id WHERE direction = 'out';
ALTER TABLE together_moves ENABLE TRIGGER USER;
ALTER TABLE together_moves
  ADD CONSTRAINT together_moves_payout_check CHECK ((direction IN ('out', 'undone')) = (payout_ref IS NOT NULL));
DROP INDEX together_moves_back;
CREATE UNIQUE INDEX together_moves_back ON together_moves (back_id) WHERE direction = 'back';
CREATE UNIQUE INDEX together_moves_out ON together_moves (tenant_id, payout_ref, direction) WHERE payout_ref IS NOT NULL;

CREATE TABLE together_news (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenants(id),
  together_id uuid NOT NULL,
  -- paid, needs_yes, no, done, short, admin, more_days, share_gap, ended,
  -- remind, cant, stuck.
  kind        text NOT NULL CHECK (kind IN ('paid', 'needs_yes', 'no', 'done', 'short', 'admin', 'more_days', 'share_gap', 'ended', 'remind', 'cant', 'stuck')),
  -- Who did it, and the share it is about.
  person_id   uuid REFERENCES users(id) ON DELETE SET NULL,
  share_id    uuid,
  at          timestamptz NOT NULL DEFAULT now(),
  told_at     timestamptz,
  FOREIGN KEY (tenant_id, together_id) REFERENCES togethers (tenant_id, id)
);
CREATE INDEX together_news_due ON together_news (at) WHERE told_at IS NULL;
-- What was told goes with a removed space; its bills, yeses and payments are
-- the books, and stay (closing_kept.tsv).
CREATE POLICY closing ON together_news TO taskiem_closing USING (true);
GRANT SELECT, DELETE ON together_news TO taskiem_closing;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['together_yeses', 'together_outs', 'together_news'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('REVOKE ALL ON %I FROM PUBLIC', t);
    EXECUTE format('CREATE POLICY dispatch ON %I FOR SELECT TO taskiem_dispatch USING (true)', t);
    EXECUTE format('CREATE POLICY tenant_isolation ON %I TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()))', t);
    EXECUTE format('GRANT SELECT, INSERT ON %I TO taskiem_app', t);
  END LOOP;
END
$$;

-- As it was, and: money goes out of a bill only while it is being sent, and
-- only when two different people said yes, whatever the server thinks.
CREATE OR REPLACE FUNCTION taskiem_together_move() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
DECLARE
  v_state text;
  v_left  bigint;
BEGIN
  SELECT t.state INTO v_state FROM togethers t WHERE t.id = NEW.together_id AND t.tenant_id = NEW.tenant_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such bill in scope' USING ERRCODE = '42501';
  END IF;
  IF NEW.direction = 'out' AND (v_state <> 'sending' OR (SELECT count(*) FROM together_yeses y WHERE y.together_id = NEW.together_id AND y.yes) < 2) THEN
    RAISE EXCEPTION 'a bill is paid once two people agreed' USING ERRCODE = '23514', CONSTRAINT = 'together_moves_agreed';
  END IF;
  IF NEW.direction = 'undone' AND NOT EXISTS (SELECT 1 FROM together_moves m WHERE m.tenant_id = NEW.tenant_id AND m.together_id = NEW.together_id
      AND m.payout_ref = NEW.payout_ref AND m.direction = 'out' AND m.amount_kobo >= NEW.amount_kobo) THEN
    RAISE EXCEPTION 'only what was paid comes back' USING ERRCODE = '23514', CONSTRAINT = 'together_moves_undone';
  END IF;
  IF NEW.direction IN ('out', 'back') THEN
    SELECT COALESCE(sum(CASE WHEN m.direction IN ('in', 'undone') THEN m.amount_kobo ELSE -m.amount_kobo END), 0) - NEW.amount_kobo INTO v_left
      FROM together_moves m WHERE m.together_id = NEW.together_id;
    IF v_left < 0 THEN
      RAISE EXCEPTION 'a bill pays no more than came in for it (% kobo short)', -v_left USING ERRCODE = '23514', CONSTRAINT = 'together_moves_covered';
    END IF;
  END IF;
  RETURN NEW;
END
$$;

-- A bill changed when it or anything of it did: its card moves live.
CREATE FUNCTION taskiem_together_touch() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  UPDATE togethers SET changed_at = clock_timestamp() WHERE id = NEW.together_id AND tenant_id = NEW.tenant_id;
  RETURN NULL;
END
$$;
CREATE FUNCTION taskiem_together_changed() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  NEW.changed_at := clock_timestamp();
  RETURN NEW;
END
$$;

-- The bills changed since, of the groups the person in scope is in now.
CREATE FUNCTION taskiem_togethers_changed(p_since timestamptz, p_limit int) RETURNS TABLE (id uuid, group_id uuid, changed_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT t.id, g.group_id, t.changed_at FROM togethers t JOIN group_money_spaces g ON g.tenant_id = t.tenant_id
   WHERE taskiem_person_scope() IS NOT NULL AND taskiem_person_business() IS NULL AND t.changed_at > p_since
     AND EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = g.group_id AND m.person_id = taskiem_person_scope() AND m.left_at IS NULL)
   ORDER BY t.changed_at, t.id LIMIT least(greatest(p_limit, 1), 500)
$$;

-- The money space and wallet of a member of a group, for another member of
-- it who asks the group to pay them. Nothing for anyone else.
CREATE FUNCTION taskiem_group_member_wallet(p_group uuid, p_person uuid) RETURNS TABLE (tenant_id uuid, mode text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT s.tenant_id, r.mode FROM money_spaces s
    JOIN receive_money r ON r.tenant_id = s.tenant_id AND r.environment = 'prod' AND r.wallet_id IS NOT NULL
    JOIN tenants t ON t.id = s.tenant_id AND t.status = 'active'
   WHERE s.user_id = p_person AND taskiem_person_scope() IS NOT NULL AND taskiem_person_business() IS NULL
     AND EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = p_group AND m.person_id = taskiem_person_scope() AND m.left_at IS NULL)
     AND EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = p_group AND m.person_id = p_person AND m.left_at IS NULL)
$$;

-- Who is in the group of a money space in scope now.
CREATE FUNCTION taskiem_group_people(p_space uuid) RETURNS TABLE (group_id uuid, person_id uuid, role text, joined_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT g.group_id, m.person_id, m.role, m.joined_at FROM group_money_spaces g JOIN group_members m ON m.group_id = g.group_id AND m.left_at IS NULL
   WHERE g.tenant_id = p_space AND p_space = ANY (taskiem_tenant_scope()) ORDER BY m.joined_at, m.person_id
$$;

-- As it was, and: days passed (short), seven days of silence, an admin to
-- tell after two, reminders in the morning in Lagos, payments to send or to
-- ask after, ones the bank sent back, and news to tell.
CREATE OR REPLACE FUNCTION taskiem_together_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH d AS (SELECT (now() AT TIME ZONE 'Africa/Lagos') AS lagos, least(greatest(p_limit, 1), 200) AS n)
  (SELECT CASE WHEN g.group_id IS NULL THEN 'gone' ELSE 'closed' END, t.tenant_id, t.id
     FROM togethers t JOIN group_money_spaces g ON g.tenant_id = t.tenant_id
    WHERE t.state IN ('collecting', 'short', 'waiting_yes', 'stuck')
      AND (g.group_id IS NULL OR taskiem_group_closed(g.group_id))
    ORDER BY t.state_since LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'back', b.tenant_id, b.id FROM together_backs b
    WHERE b.state IN ('due', 'waiting') AND b.next_at <= now() ORDER BY b.next_at LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'out', o.tenant_id, o.id FROM together_outs o
    WHERE o.state IN ('due', 'waiting', 'pending') AND o.next_at <= now() ORDER BY o.next_at LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'undone', o.tenant_id, o.id FROM together_outs o
    WHERE o.state = 'sent' AND o.sent_at > now() - interval '30 days'
      AND EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = o.tenant_id AND e.reference = o.payout_ref AND e.status IN ('failed', 'reversed'))
    ORDER BY o.sent_at LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'short', t.tenant_id, t.id FROM togethers t, d
    WHERE t.state = 'collecting' AND t.due_on < d.lagos::date ORDER BY t.due_on LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'silence', t.tenant_id, t.id FROM togethers t
    WHERE t.state IN ('short', 'waiting_yes', 'stuck') AND t.state_since <= now() - interval '7 days' ORDER BY t.state_since LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'admin', t.tenant_id, t.id FROM togethers t
    WHERE t.state = 'short' AND NOT t.admin_told AND t.state_since <= now() - interval '2 days' ORDER BY t.state_since LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'remind', t.tenant_id, t.id FROM togethers t, d
    WHERE t.state = 'collecting' AND extract(hour FROM d.lagos) >= 8 AND t.due_on - d.lagos::date IN (0, 1)
      AND (t.reminded_on IS NULL OR t.reminded_on < d.lagos::date)
      AND (t.created_at AT TIME ZONE 'Africa/Lagos')::date < d.lagos::date
    ORDER BY t.due_on LIMIT (SELECT n FROM d))
  UNION ALL
  (SELECT 'news', w.tenant_id, w.id FROM together_news w
    WHERE w.told_at IS NULL AND w.at > now() - interval '2 days' ORDER BY w.at LIMIT (SELECT n FROM d))
$$;
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_togethers_changed(timestamptz, int)', 'taskiem_group_member_wallet(uuid, uuid)', 'taskiem_group_people(uuid)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_together_touch() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_together_touch() FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION taskiem_together_changed() FROM PUBLIC;
GRANT UPDATE (changed_at) ON togethers TO taskiem_dispatch;
GRANT SELECT (environment) ON receive_money TO taskiem_dispatch;
CREATE POLICY dispatch_touch ON togethers FOR UPDATE TO taskiem_dispatch USING (true) WITH CHECK (true);
CREATE TRIGGER touch AFTER INSERT OR UPDATE ON together_shares FOR EACH ROW EXECUTE FUNCTION taskiem_together_touch();
CREATE TRIGGER touch AFTER INSERT OR UPDATE ON together_yeses FOR EACH ROW EXECUTE FUNCTION taskiem_together_touch();
CREATE TRIGGER touch AFTER INSERT OR UPDATE OF state, why ON together_outs FOR EACH ROW EXECUTE FUNCTION taskiem_together_touch();
CREATE TRIGGER changed BEFORE UPDATE ON togethers FOR EACH ROW EXECUTE FUNCTION taskiem_together_changed();

GRANT UPDATE (yes, proof, at) ON together_yeses TO taskiem_app;
GRANT UPDATE (state, why, attempt, asked_at, payout_ref, fee_kobo, tries, next_at, sent_at) ON together_outs TO taskiem_app;
GRANT UPDATE (told_at) ON together_news TO taskiem_app;
GRANT SELECT (id, tenant_id, state, next_at, sent_at, payout_ref) ON together_outs TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, at, told_at) ON together_news TO taskiem_dispatch;

-- The bill's card in its group, and the card that asks which flat is yours.
ALTER TABLE group_messages DROP CONSTRAINT group_messages_card_type_check,
  ADD CONSTRAINT group_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved', 'app', 'together', 'units'));
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ', 'app_untold', 'group_back', 'group_out'));

-- +goose Down
DELETE FROM money_alarms WHERE kind = 'group_out';
ALTER TABLE money_alarms DROP CONSTRAINT money_alarms_kind_check,
  ADD CONSTRAINT money_alarms_kind_check CHECK (kind IN ('charged_twice', 'no_owner', 'closed_wallet', 'records_differ', 'app_untold', 'group_back'));
DELETE FROM group_messages WHERE card_type IN ('together', 'units');
ALTER TABLE group_messages DROP CONSTRAINT group_messages_card_type_check,
  ADD CONSTRAINT group_messages_card_type_check CHECK (card_type IN ('product', 'business', 'order', 'delivery', 'split', 'basket', 'saved', 'app'));
DROP FUNCTION taskiem_group_people(uuid);
DROP FUNCTION taskiem_group_member_wallet(uuid, uuid);
DROP FUNCTION taskiem_togethers_changed(timestamptz, int);
DROP TRIGGER changed ON togethers;
DROP TRIGGER touch ON together_shares;
DROP TABLE together_news;
DROP TABLE together_outs;
DROP TABLE together_yeses;
DROP FUNCTION taskiem_together_changed();
DROP FUNCTION taskiem_together_touch();
DROP POLICY dispatch_touch ON togethers;
REVOKE UPDATE (changed_at) ON togethers FROM taskiem_dispatch;
REVOKE SELECT (environment) ON receive_money FROM taskiem_dispatch;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_together_move() RETURNS trigger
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
CREATE OR REPLACE FUNCTION taskiem_together_due(p_limit int) RETURNS TABLE (what text, tenant_id uuid, id uuid)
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
-- +goose StatementEnd
-- The ledger only grows, by its own rule: what the rules before did not know
-- of (the change of a fee, what the bank sent back) goes with them.
ALTER TABLE together_moves DISABLE TRIGGER USER;
DELETE FROM together_moves m WHERE m.direction = 'undone' OR m.back_id IN (SELECT b.id FROM together_backs b WHERE b.reason = 'change');
ALTER TABLE together_moves ENABLE TRIGGER USER;
DELETE FROM together_backs WHERE reason = 'change';
DROP INDEX together_moves_out;
DROP INDEX together_moves_back;
CREATE UNIQUE INDEX together_moves_back ON together_moves (payment_id) WHERE direction = 'back';
ALTER TABLE together_moves DROP CONSTRAINT together_moves_payout_check, DROP COLUMN payout_ref, DROP CONSTRAINT together_moves_direction_check,
  ADD CONSTRAINT together_moves_direction_check CHECK (direction IN ('in', 'out', 'back'));
DROP INDEX together_backs_of_payment;
DROP INDEX together_backs_payment;
ALTER TABLE together_backs ADD CONSTRAINT together_backs_payment_id_key UNIQUE (payment_id), DROP CONSTRAINT together_backs_reason_check,
  ADD CONSTRAINT together_backs_reason_check CHECK (reason IN ('ended', 'late', 'twice'));
ALTER TABLE group_unit_people DROP COLUMN since;
ALTER TABLE together_shares DROP COLUMN cant_by, DROP COLUMN cant_at, DROP CONSTRAINT together_shares_check, DROP CONSTRAINT together_shares_state_check;
UPDATE together_shares SET state = 'asked' WHERE state = 'left_out';
ALTER TABLE together_shares
  ADD CONSTRAINT together_shares_state_check CHECK (state IN ('asked', 'paid', 'returning', 'returned')),
  ADD CONSTRAINT together_shares_check CHECK ((state = 'asked') = (payment_id IS NULL));
DROP INDEX togethers_changed;
DROP INDEX togethers_open;
ALTER TABLE togethers DROP CONSTRAINT togethers_sent_check, DROP CONSTRAINT togethers_whole_check, DROP CONSTRAINT togethers_payee_check,
  DROP COLUMN changed_at, DROP COLUMN admin_told, DROP COLUMN reminded_at, DROP COLUMN reminded_on, DROP COLUMN message_id, DROP COLUMN photo_message, DROP COLUMN extended,
  DROP COLUMN due_on, DROP COLUMN payee_tenant, DROP COLUMN payee_person, DROP COLUMN payee_sealed, DROP COLUMN payee_last4, DROP COLUMN payee_code, DROP COLUMN payee_bank,
  DROP COLUMN payee_name, DROP COLUMN payee_kind, DROP COLUMN fee_kobo, DROP COLUMN pay_kobo, DROP COLUMN what,
  DROP CONSTRAINT togethers_why_check, DROP CONSTRAINT togethers_state_check;
UPDATE togethers SET state = 'complete' WHERE state IN ('waiting_yes', 'sending', 'done', 'stuck');
UPDATE togethers SET state = 'collecting' WHERE state = 'short';
UPDATE togethers SET why = 'cancelled' WHERE why IN ('given_back', 'silence');
ALTER TABLE togethers
  ADD CONSTRAINT togethers_state_check CHECK (state IN ('collecting', 'complete', 'returning', 'returned')),
  ADD CONSTRAINT togethers_why_check CHECK (why IN ('cancelled', 'group_gone', 'group_closed'));
CREATE INDEX togethers_open ON togethers (tenant_id) WHERE state IN ('collecting', 'complete');
ALTER TABLE group_money_spaces DROP COLUMN only_admins_ask, DROP COLUMN building;
