-- +goose Up
-- A workflow's answer may be steps, people, progress or a home card
-- (decision 0102).
ALTER TABLE workflow_tools DROP CONSTRAINT workflow_tools_answer_type_check;
ALTER TABLE workflow_tools ADD CONSTRAINT workflow_tools_answer_type_check CHECK (answer_type IN ('', 'text', 'card', 'list', 'steps', 'people', 'progress', 'home'));

-- +goose Down
UPDATE workflow_tools SET answer_type = 'card' WHERE answer_type IN ('steps', 'people', 'progress', 'home');
ALTER TABLE workflow_tools DROP CONSTRAINT workflow_tools_answer_type_check;
ALTER TABLE workflow_tools ADD CONSTRAINT workflow_tools_answer_type_check CHECK (answer_type IN ('', 'text', 'card', 'list'));
