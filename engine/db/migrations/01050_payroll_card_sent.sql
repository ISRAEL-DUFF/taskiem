-- Payroll cards that update in place (docs/spec/chat-pay-people.md, "As
-- built: cards updated in place"; decision 0074).
--
-- payroll_card_sent: where a payroll's card was sent on Telegram or Slack,
-- so it can be changed in place when the run moves on: the person, the
-- channel, the address by its keyed hash (as link_chat_sent keeps it, so
-- the address itself is not kept here), the channel's id of the message,
-- Payrolla's id of the run and the status the card last showed. No pay:
-- the words are read from Payrolla when the card is changed. Kept 14 days,
-- and dropped once the run is over (cancelled, paid).
--
-- payroll_run_changes: the last change of each run heard, wherever it was
-- decided (in Taskiem, on the web, in the app or a chat, or in Payrolla):
-- its status, who decided it and where when that is known (a name and
-- "Taskiem" or "Payrolla", for a stale button's answer), and when it
-- changed, which the chat's live stream reads to tell open cards to look
-- again. One row a run, so Taskiem's own decision and Payrolla's event
-- about it are handled once. No figures. Kept 60 days.
-- +goose Up
CREATE TABLE payroll_card_sent (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  channel      text NOT NULL CHECK (channel IN ('telegram', 'slack')),
  address_hash bytea NOT NULL CHECK (length(address_hash) = 32),
  message_id   text NOT NULL CHECK (length(message_id) BETWEEN 1 AND 64),
  run_id       text NOT NULL CHECK (length(run_id) <= 64),
  status_shown text NOT NULL DEFAULT '' CHECK (length(status_shown) <= 32),
  sent_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, channel, message_id, user_id)
);
CREATE INDEX payroll_card_sent_run ON payroll_card_sent (tenant_id, run_id);
CREATE INDEX payroll_card_sent_at ON payroll_card_sent (sent_at);
ALTER TABLE payroll_card_sent ENABLE ROW LEVEL SECURITY;
ALTER TABLE payroll_card_sent FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payroll_card_sent TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON payroll_card_sent TO taskiem_app;

CREATE TABLE payroll_run_changes (
  tenant_id  uuid NOT NULL REFERENCES tenants(id),
  run_id     text NOT NULL CHECK (length(run_id) <= 64),
  status     text NOT NULL CHECK (length(status) <= 32),
  by_name    text NOT NULL DEFAULT '' CHECK (length(by_name) <= 120),
  via        text NOT NULL DEFAULT '' CHECK (length(via) <= 60),
  changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
  PRIMARY KEY (tenant_id, run_id)
);
CREATE INDEX payroll_run_changes_at ON payroll_run_changes (tenant_id, changed_at);
ALTER TABLE payroll_run_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE payroll_run_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payroll_run_changes TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE, DELETE ON payroll_run_changes TO taskiem_app;

-- +goose Down
DROP TABLE payroll_run_changes;
DROP TABLE payroll_card_sent;
