-- E-commerce E2 (docs/spec/ecommerce.md §6): how an order ended, and the
-- orders held before a person's time is spent.
--
-- A delivery that could not be made is 'failed', with the rider's reason;
-- the order goes back to accepted (or paid), as when a rider is released,
-- and its sales person tries again or closes it. desk_orders keeps how
-- many tries failed, the last reason, and the day to try again.
--
-- An order is held with a mark: 'blocked' (the phone is on the business's
-- blocked list; not given to anyone until a manager releases it), 'again'
-- (the same phone ordered the same thing in the last day; hold_ref is the
-- other order), 'not_taken' (two or more of the phone's orders were not
-- taken before; hold_count says how many).
--
-- desk_blocked is the business's own list: the phone's keyed hash as the
-- phone index keeps it (customer_phone_index), never the number.

-- +goose Up
ALTER TABLE deliveries DROP CONSTRAINT deliveries_status_check;
ALTER TABLE deliveries ADD CONSTRAINT deliveries_status_check
  CHECK (status IN ('offered', 'declined', 'passed', 'withdrawn', 'accepted', 'picked_up', 'arrived', 'delivered', 'released', 'failed'));
ALTER TABLE deliveries
  ADD COLUMN failed_at timestamptz,
  ADD COLUMN failed_reason text NOT NULL DEFAULT ''
    CHECK (failed_reason IN ('', 'unreachable', 'not_home', 'no_money', 'refused', 'another_day', 'wrong_address'));

ALTER TABLE desk_orders
  ADD COLUMN delivery text NOT NULL DEFAULT '' CHECK (delivery IN ('', 'failed', 'retry', 'closed')),
  ADD COLUMN delivery_reason text NOT NULL DEFAULT '',
  ADD COLUMN delivery_tries integer NOT NULL DEFAULT 0 CHECK (delivery_tries >= 0),
  ADD COLUMN retry_at timestamptz,
  ADD COLUMN hold text NOT NULL DEFAULT '' CHECK (hold IN ('', 'blocked', 'again', 'not_taken')),
  ADD COLUMN hold_ref text NOT NULL DEFAULT '',
  ADD COLUMN hold_count integer NOT NULL DEFAULT 0,
  ADD COLUMN released_at timestamptz,
  ADD COLUMN released_by text NOT NULL DEFAULT '',
  -- When the order's workflow was told its answer: an answer kept while
  -- the telling failed is told again by the sweep.
  ADD COLUMN signalled_at timestamptz;
UPDATE desk_orders SET signalled_at = answered_at WHERE state <> 'new';
CREATE INDEX desk_orders_retry ON desk_orders (tenant_id, retry_at) WHERE delivery = 'retry';

ALTER TABLE desk_events DROP CONSTRAINT desk_events_kind_check;
ALTER TABLE desk_events ADD CONSTRAINT desk_events_kind_check
  CHECK (kind IN ('given', 'answered', 'opened', 'not_reached', 'not_now', 'due', 'passed', 'lapsed',
    'held', 'released', 'delivery_failed', 'try_again', 'closed', 'duplicate'));

CREATE TABLE desk_blocked (
  id         uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  phone_hash bytea NOT NULL CHECK (octet_length(phone_hash) = 32),
  -- The order it was blocked from, when it was: so the list can say
  -- something of each entry without keeping the number.
  reference  text NOT NULL DEFAULT '',
  note       text NOT NULL DEFAULT '' CHECK (length(note) <= 200),
  blocked_by text NOT NULL,
  blocked_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, phone_hash)
);
ALTER TABLE desk_blocked ENABLE ROW LEVEL SECURITY;
ALTER TABLE desk_blocked FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON desk_blocked TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, DELETE ON desk_blocked TO taskiem_app;

-- A business's earlier orders from one phone, for the desk's holds.
CREATE INDEX customer_phone_index_tenant_phone ON customer_phone_index (tenant_id, phone_hash);

-- The sweep visits a business with a delivery to try again or close, or an
-- answer its workflow has not been told, too.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE d.state = 'new' OR d.delivery IN ('retry', 'failed') OR d.signalled_at IS NULL
$$;
-- +goose StatementEnd
GRANT SELECT (delivery, signalled_at) ON desk_orders TO taskiem_dispatch;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active' WHERE d.state = 'new'
$$;
-- +goose StatementEnd
REVOKE SELECT (delivery, signalled_at) ON desk_orders FROM taskiem_dispatch;
DROP INDEX customer_phone_index_tenant_phone;
DROP TABLE desk_blocked;
DELETE FROM desk_events WHERE kind IN ('held', 'released', 'delivery_failed', 'try_again', 'closed', 'duplicate');
ALTER TABLE desk_events DROP CONSTRAINT desk_events_kind_check;
ALTER TABLE desk_events ADD CONSTRAINT desk_events_kind_check
  CHECK (kind IN ('given', 'answered', 'opened', 'not_reached', 'not_now', 'due', 'passed', 'lapsed'));
DROP INDEX desk_orders_retry;
ALTER TABLE desk_orders DROP COLUMN signalled_at, DROP COLUMN released_by, DROP COLUMN released_at, DROP COLUMN hold_count, DROP COLUMN hold_ref, DROP COLUMN hold,
  DROP COLUMN retry_at, DROP COLUMN delivery_tries, DROP COLUMN delivery_reason, DROP COLUMN delivery;
ALTER TABLE deliveries DROP COLUMN failed_reason, DROP COLUMN failed_at;
UPDATE deliveries SET status = 'released' WHERE status = 'failed';
ALTER TABLE deliveries DROP CONSTRAINT deliveries_status_check;
ALTER TABLE deliveries ADD CONSTRAINT deliveries_status_check
  CHECK (status IN ('offered', 'declined', 'passed', 'withdrawn', 'accepted', 'picked_up', 'arrived', 'delivered', 'released'));
