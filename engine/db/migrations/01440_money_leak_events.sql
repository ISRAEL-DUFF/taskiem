-- A leak's history (the Taskiem chat's leak card, decided with the founder
-- on 10 December 2026): each time a person closes a leak (recovered, with
-- the amount, written off or not a leak) and each time one is reopened
-- (Undo, within 24 hours of the close) is a row here, kept: a reopen is a
-- new action, never the close taken away. money_leaks keeps the leak as it
-- stands now.
-- +goose Up
CREATE TABLE money_leak_events (
  id              uuid PRIMARY KEY,
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  leak_id         uuid NOT NULL REFERENCES money_leaks(id),
  action          text NOT NULL CHECK (action IN ('closed', 'reopened')),
  -- What a close said: its outcome, the amount recovered and the note.
  status          text CHECK (status IN ('recovered', 'written_off', 'not_a_leak')),
  recovered_kobo  bigint CHECK (recovered_kobo >= 0),
  note            text CHECK (length(note) <= 500),
  by              text NOT NULL CHECK (length(by) <= 200),
  at              timestamptz NOT NULL DEFAULT now(),
  CHECK ((action = 'closed') = (status IS NOT NULL))
);
CREATE INDEX money_leak_events_leak ON money_leak_events (leak_id, at);
CREATE INDEX money_leak_events_tenant ON money_leak_events (tenant_id);
ALTER TABLE money_leak_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_leak_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_leak_events TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_leak_events TO taskiem_app;

-- +goose Down
DROP TABLE money_leak_events;
