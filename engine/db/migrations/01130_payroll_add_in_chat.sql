-- "Add Musa to payroll" as a form inside the chat (docs/spec/chat-pay-people.md,
-- "As built: adding someone from the chat"; decisions 0058 and 0074).
--
-- chat_history gains kind payroll_add: the Add someone card in the
-- Taskiem conversation on the web and in the app, its text (JSON) the
-- staff member's user id (or "new") and the name said; once they are
-- added, Payrolla's id for them as well. Never pay or an account: the
-- done card reads the employee from Payrolla when shown.
--
-- whatsapp_flows gains kind payroll_add: the taskiem_payroll_add Flow sent
-- in a WhatsApp thread. Its data holds the staff member's id and the name
-- said, and, between its screens, what was typed (the person, the pay,
-- the bank and the account number) sealed, until Save sends it to
-- Payrolla once; it is then only the outcome's words. A form left
-- unfinished is deleted once past its time (taskiem_payroll_add_flows_purge,
-- with the chat history's retention), so a sealed account number does not
-- outlive its half hour by more than the next sweep.
-- +goose Up
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready', 'payroll_add'));

ALTER TABLE whatsapp_flows DROP CONSTRAINT whatsapp_flows_kind_check;
ALTER TABLE whatsapp_flows ADD CONSTRAINT whatsapp_flows_kind_check CHECK (kind IN ('inputs', 'pin', 'public', 'pin_set', 'pin_wake', 'connect', 'pay_pin', 'payroll_add'));

-- Across businesses, the dispatch role sees only Add someone forms past
-- their time, and only their kind and expiry.
CREATE POLICY dispatch_purge_payroll_add ON whatsapp_flows FOR DELETE TO taskiem_dispatch USING (kind = 'payroll_add' AND expires_at <= now());
CREATE POLICY dispatch_read_payroll_add ON whatsapp_flows FOR SELECT TO taskiem_dispatch USING (kind = 'payroll_add' AND expires_at <= now());
GRANT SELECT (kind, expires_at), DELETE ON whatsapp_flows TO taskiem_dispatch;

-- +goose StatementBegin
CREATE FUNCTION taskiem_payroll_add_flows_purge()
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
BEGIN
  DELETE FROM whatsapp_flows f WHERE f.kind = 'payroll_add' AND f.expires_at <= now();
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_payroll_add_flows_purge() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_payroll_add_flows_purge() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_payroll_add_flows_purge() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_payroll_add_flows_purge();
REVOKE SELECT (kind, expires_at), DELETE ON whatsapp_flows FROM taskiem_dispatch;
DROP POLICY dispatch_read_payroll_add ON whatsapp_flows;
DROP POLICY dispatch_purge_payroll_add ON whatsapp_flows;
DELETE FROM whatsapp_flows WHERE kind = 'payroll_add';
ALTER TABLE whatsapp_flows DROP CONSTRAINT whatsapp_flows_kind_check;
ALTER TABLE whatsapp_flows ADD CONSTRAINT whatsapp_flows_kind_check CHECK (kind IN ('inputs', 'pin', 'public', 'pin_set', 'pin_wake', 'connect', 'pay_pin'));
DELETE FROM chat_history WHERE kind = 'payroll_add';
ALTER TABLE chat_history DROP CONSTRAINT chat_history_kind_check;
ALTER TABLE chat_history ADD CONSTRAINT chat_history_kind_check CHECK (kind IN ('text', 'button', 'voice', 'photo', 'form', 'location', 'diary', 'chart', 'menu', 'receipt', 'paid_you', 'payroll_run', 'payslip', 'pay_ready'));
