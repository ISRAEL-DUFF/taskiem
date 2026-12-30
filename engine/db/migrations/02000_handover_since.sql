-- A handover counts what was sold since the one before it (api/chat_briefing.go
-- lastHandoverTx): the business's last handover is looked up each time.

-- +goose Up
CREATE INDEX audit_log_handovers ON audit_log (tenant_id, at DESC) WHERE action = 'chat.handover';

-- +goose Down
DROP INDEX audit_log_handovers;
