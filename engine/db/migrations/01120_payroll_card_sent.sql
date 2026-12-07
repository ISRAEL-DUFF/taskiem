-- Payroll cards that update in place (docs/spec/chat-pay-people.md, "As
-- built: cards updated in place"; decision 0074).
--
-- payroll_card_sent: where a payroll's card was sent on Telegram or Slack,
-- so it can be changed in place when the run moves on: the person, the
-- channel, the address by its keyed hash (as link_chat_sent keeps it, so
-- the address itself is not kept here), the channel's id of the message,
-- Payrolla's id of the run and the status the card last showed. No pay:
-- the words are read from Payrolla when the card is changed. Kept 14 days,
-- and dropped once the run is over (cancelled, paid in full).
--
-- payroll_run_changes: the last change of each run heard, wherever it was
-- decided (in Taskiem, on the web, in the app or a chat, or in Payrolla):
-- its status, who decided it and where when that is known (a name and
-- "Taskiem" or "Payrolla", for a stale button's answer), and when it
-- changed, which the chat's live stream reads to tell open cards to look
-- again. One row a run, so Taskiem's own decision and Payrolla's event
-- about it are handled once. No figures. Kept 60 days.
--
-- Both are swept with the chat history's retention, across businesses
-- (taskiem_payroll_cards_purge), reading only when each row was sent or
-- changed.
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

-- Across businesses, the dispatch role sees only rows past their keeping,
-- and only when they were sent or changed.
CREATE POLICY dispatch_purge_cards ON payroll_card_sent FOR DELETE TO taskiem_dispatch USING (sent_at < now() - interval '14 days');
CREATE POLICY dispatch_read_cards ON payroll_card_sent FOR SELECT TO taskiem_dispatch USING (sent_at < now() - interval '14 days');
GRANT SELECT (sent_at), DELETE ON payroll_card_sent TO taskiem_dispatch;
CREATE POLICY dispatch_purge_changes ON payroll_run_changes FOR DELETE TO taskiem_dispatch USING (changed_at < now() - interval '60 days');
CREATE POLICY dispatch_read_changes ON payroll_run_changes FOR SELECT TO taskiem_dispatch USING (changed_at < now() - interval '60 days');
GRANT SELECT (changed_at), DELETE ON payroll_run_changes TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_payroll_cards_purge()
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
  m bigint;
BEGIN
  DELETE FROM payroll_card_sent c WHERE c.sent_at < now() - interval '14 days';
  GET DIAGNOSTICS n = ROW_COUNT;
  DELETE FROM payroll_run_changes r WHERE r.changed_at < now() - interval '60 days';
  GET DIAGNOSTICS m = ROW_COUNT;
  RETURN n + m;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_payroll_cards_purge() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_payroll_cards_purge() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_payroll_cards_purge() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_payroll_cards_purge();
DROP TABLE payroll_run_changes;
DROP TABLE payroll_card_sent;
