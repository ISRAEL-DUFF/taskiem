-- E-commerce E1 (docs/spec/ecommerce.md §5): the desk's other two answers
-- and what follows from them.
--
-- An order answered Not reached or Not now stays new and is put aside
-- until call_at, when it is brought back to its holder. attempts counts
-- the Not reached answers: after the last the order lapses as never
-- reached. opened_at is when the present holder first opened the order
-- (cleared each time it is given): an order nobody opens passes to the
-- next person. told_at is when the holder was last told in their chat.
--
-- The sweep's definer reads desk_orders and tenants as taskiem_dispatch.

-- +goose Up
ALTER TABLE desk_orders
  ADD COLUMN attempts  integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  ADD COLUMN call_at   timestamptz,
  ADD COLUMN call_why  text NOT NULL DEFAULT '' CHECK (call_why IN ('', 'not_reached', 'not_now')),
  ADD COLUMN opened_at timestamptz,
  ADD COLUMN passes    integer NOT NULL DEFAULT 0 CHECK (passes >= 0),
  ADD COLUMN told_at   timestamptz,
  ADD COLUMN buyer_told boolean NOT NULL DEFAULT false,
  -- Since when it has waited for an answer: made, or brought back. An
  -- order nobody answers for three days from then lapses.
  ADD COLUMN waiting_since timestamptz NOT NULL DEFAULT now();
-- What the sweep looks for: orders put aside and due, and orders given and
-- not opened.
CREATE INDEX desk_orders_waiting ON desk_orders (tenant_id, call_at) WHERE state = 'new' AND call_at IS NOT NULL;
CREATE INDEX desk_orders_unopened ON desk_orders (tenant_id, given_at) WHERE state = 'new' AND opened_at IS NULL AND holder IS NOT NULL;

ALTER TABLE desk_events DROP CONSTRAINT desk_events_kind_check;
ALTER TABLE desk_events ADD CONSTRAINT desk_events_kind_check
  CHECK (kind IN ('given', 'answered', 'opened', 'not_reached', 'not_now', 'due', 'passed', 'lapsed'));

GRANT SELECT (tenant_id, state) ON desk_orders TO taskiem_dispatch;
CREATE POLICY dispatch ON desk_orders FOR SELECT TO taskiem_dispatch USING (true);

-- The businesses the desk's sweep visits: those with an order waiting.
-- +goose StatementBegin
CREATE FUNCTION taskiem_desk_waiting_tenants() RETURNS SETOF uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT DISTINCT d.tenant_id FROM desk_orders d JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active' WHERE d.state = 'new'
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_desk_waiting_tenants() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_desk_waiting_tenants() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_desk_waiting_tenants() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_desk_waiting_tenants();
DROP POLICY dispatch ON desk_orders;
REVOKE SELECT (tenant_id, state) ON desk_orders FROM taskiem_dispatch;
DELETE FROM desk_events WHERE kind IN ('not_reached', 'not_now', 'due', 'passed', 'lapsed');
ALTER TABLE desk_events DROP CONSTRAINT desk_events_kind_check;
ALTER TABLE desk_events ADD CONSTRAINT desk_events_kind_check CHECK (kind IN ('given', 'answered', 'opened'));
DROP INDEX desk_orders_unopened;
DROP INDEX desk_orders_waiting;
ALTER TABLE desk_orders DROP COLUMN waiting_since, DROP COLUMN buyer_told, DROP COLUMN told_at, DROP COLUMN passes, DROP COLUMN opened_at, DROP COLUMN call_why, DROP COLUMN call_at, DROP COLUMN attempts;
