-- Business apps in WhatsApp (docs/spec/business-apps.md §6.7).
--
-- whatsapp_flows gains kind app: a business app's form sent in a WhatsApp
-- thread (what a command needs filling in, a company's PIN, or a payment to
-- say yes to with the Taskiem PIN), in the person's money space. Its data
-- holds what the form is for and, between its pages, what was typed,
-- sealed. A PIN is never in it. A form left open is deleted once past its
-- time (taskiem_app_flows_purge, with the chat history's sweep).
-- +goose Up
ALTER TABLE whatsapp_flows DROP CONSTRAINT whatsapp_flows_kind_check;
ALTER TABLE whatsapp_flows ADD CONSTRAINT whatsapp_flows_kind_check CHECK (kind IN ('inputs', 'pin', 'public', 'pin_set', 'pin_wake', 'connect', 'pay_pin', 'payroll_add', 'app'));

-- Across businesses, the dispatch role sees only those past their time, and
-- only their kind and expiry (granted in 01130).
CREATE POLICY dispatch_purge_app ON whatsapp_flows FOR DELETE TO taskiem_dispatch USING (kind = 'app' AND expires_at <= now());
CREATE POLICY dispatch_read_app ON whatsapp_flows FOR SELECT TO taskiem_dispatch USING (kind = 'app' AND expires_at <= now());

-- +goose StatementBegin
CREATE FUNCTION taskiem_app_flows_purge()
RETURNS bigint LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  n bigint;
BEGIN
  DELETE FROM whatsapp_flows f WHERE f.kind = 'app' AND f.expires_at <= now();
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN n;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_app_flows_purge() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_app_flows_purge() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_app_flows_purge() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_app_flows_purge();
DROP POLICY dispatch_read_app ON whatsapp_flows;
DROP POLICY dispatch_purge_app ON whatsapp_flows;
DELETE FROM whatsapp_flows WHERE kind = 'app';
ALTER TABLE whatsapp_flows DROP CONSTRAINT whatsapp_flows_kind_check;
ALTER TABLE whatsapp_flows ADD CONSTRAINT whatsapp_flows_kind_check CHECK (kind IN ('inputs', 'pin', 'public', 'pin_set', 'pin_wake', 'connect', 'pay_pin', 'payroll_add'));
