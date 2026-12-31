-- +goose Up
-- Paying a linked supplier's bill could get stuck with two owners, as
-- withdrawals did (02440): the workflow's version is written by Taskiem
-- from the setting, so its maker is only who asks (kept).
ALTER TABLE workflow_versions DISABLE TRIGGER workflow_versions_immutable;
UPDATE workflow_versions v SET kept = true FROM bill_pay_settings b
 WHERE v.tenant_id = b.tenant_id AND v.workflow_id = b.workflow_id AND v.template_id = 'pay-linked-bill';
ALTER TABLE workflow_versions ENABLE TRIGGER workflow_versions_immutable;

-- Things we have: the day it came is put right like the rest of it, and a
-- thing added by mistake is taken off.
GRANT UPDATE (received_at) ON kept_things TO taskiem_app;
GRANT DELETE ON kept_things TO taskiem_app;

-- What a thing we had was sold for is known: it is not money to match.
UPDATE money_match_state s SET state = 'matched' FROM money_entries e
 WHERE e.id = s.entry_id AND s.state = 'unmatched' AND e.source = 'entered' AND starts_with(e.reference, 'thing-sale:');
INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at)
SELECT e.id, e.tenant_id, 'matched', now() FROM money_entries e
 WHERE e.source = 'entered' AND starts_with(e.reference, 'thing-sale:') AND NOT EXISTS (SELECT 1 FROM money_match_state s WHERE s.entry_id = e.id);

-- +goose Down
REVOKE DELETE ON kept_things FROM taskiem_app;
REVOKE UPDATE (received_at) ON kept_things FROM taskiem_app;
