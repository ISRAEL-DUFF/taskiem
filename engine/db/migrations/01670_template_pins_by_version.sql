-- A template step that names one of the business's own workflows runs
-- that workflow as one version of it, kept with the calling version
-- (decision 0048). Until now a calling version saved before the workflow
-- was first published kept nothing, and its runs read the workflow's
-- newest published version each time, so a new publication reached an
-- environment that takes versions by promotion without one.
--
--   source_version: the version of the workflow a pin keeps. Its authors
--     count among the calling version's for four-eyes publishing. A pin
--     written here keeps the version alone (template and digest null):
--     the version's definition never changes, so the copy is read from
--     it. A library template's pin has no source version.
--
-- Pins already written get their source version by their copy of the
-- definition. Then every version that is not a draft, and that lacks a
-- pin for a workflow its template steps use, at any depth, is pinned to
-- that workflow's published version as it is now: what it would have
-- run next, so nothing changes under a running business. A draft is
-- pinned when it is published. A step whose workflow is gone, has no
-- published version or declares no outputs cannot be pinned: its runs
-- were refused before and are refused now. Their number is a notice.
-- +goose Up
ALTER TABLE workflow_template_pins ADD COLUMN source_version int CHECK (source_version >= 1);
ALTER TABLE workflow_template_pins ALTER COLUMN digest DROP NOT NULL;
ALTER TABLE workflow_template_pins ALTER COLUMN template DROP NOT NULL;
ALTER TABLE workflow_template_pins ADD CONSTRAINT workflow_template_pins_copy_or_version
  CHECK ((template IS NOT NULL AND digest IS NOT NULL) OR source_version IS NOT NULL);

-- Row-level security is forced even on the schema owner, so it is lifted
-- for the owner for this copy only (the application role is unaffected),
-- and forced again after.
ALTER TABLE workflow_template_pins NO FORCE ROW LEVEL SECURITY;
ALTER TABLE workflow_versions NO FORCE ROW LEVEL SECURITY;
ALTER TABLE workflows NO FORCE ROW LEVEL SECURITY;

UPDATE workflow_template_pins p SET source_version = (
    SELECT max(v.version) FROM workflow_versions v
     WHERE v.workflow_id = p.template_id::uuid AND v.tenant_id = p.tenant_id
       AND v.definition = p.template->'definition' AND v.created_at <= p.created_at)
 WHERE p.template_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$';

-- +goose StatementBegin
DO $$
DECLARE
  workflow_id_pattern CONSTANT text := '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$';
  added int;
  pinned int := 0;
  left_out int;
BEGIN
  -- The workflows each version's template steps name: its own steps', and
  -- those of the workflows pinned with it, until a pass adds nothing.
  CREATE TEMP TABLE template_steps_used ON COMMIT DROP AS
    SELECT NULL::uuid AS tenant_id, NULL::uuid AS workflow_id, NULL::int AS version, NULL::uuid AS callable WHERE false;
  LOOP
    TRUNCATE template_steps_used;
    INSERT INTO template_steps_used
    SELECT DISTINCT u.tenant_id, u.workflow_id, u.version, CASE WHEN u.id ~ workflow_id_pattern THEN u.id::uuid END
      FROM (
        SELECT v.tenant_id, v.workflow_id, v.version, COALESCE(NULLIF(s.step->>'template', ''), s.step->>'workflow') AS id
          FROM workflow_versions v, jsonb_path_query(v.definition, 'strict $.** ? (@.type == "template")') AS s(step)
         WHERE v.state <> 'draft' AND v.definition @? 'strict $.** ? (@.type == "template")'
        UNION ALL
        SELECT p.tenant_id, p.workflow_id, p.version, COALESCE(NULLIF(s.step->>'template', ''), s.step->>'workflow')
          FROM workflow_template_pins p
          JOIN workflow_versions pv ON pv.workflow_id = p.workflow_id AND pv.version = p.version AND pv.state <> 'draft'
          LEFT JOIN workflow_versions c ON c.workflow_id = CASE WHEN p.template IS NULL THEN p.template_id::uuid END AND c.version = p.source_version,
          jsonb_path_query(COALESCE(p.template->'definition', c.definition), 'strict $.** ? (@.type == "template")') AS s(step)
      ) u
     WHERE u.id ~ workflow_id_pattern;
    INSERT INTO workflow_template_pins (tenant_id, workflow_id, version, template_id, source_version)
    SELECT u.tenant_id, u.workflow_id, u.version, u.callable::text, w.active_version
      FROM template_steps_used u
      JOIN workflows w ON w.id = u.callable AND w.tenant_id = u.tenant_id
      JOIN workflow_versions a ON a.workflow_id = w.id AND a.version = w.active_version
     WHERE jsonb_typeof(a.definition->'outputs') = 'array' AND jsonb_array_length(a.definition->'outputs') > 0
    ON CONFLICT DO NOTHING;
    GET DIAGNOSTICS added = ROW_COUNT;
    pinned := pinned + added;
    EXIT WHEN added = 0;
  END LOOP;
  SELECT count(*) INTO left_out FROM template_steps_used u
   WHERE NOT EXISTS (SELECT 1 FROM workflow_template_pins p
                      WHERE p.workflow_id = u.workflow_id AND p.version = u.version AND p.template_id = u.callable::text);
  RAISE NOTICE 'template steps pinned to the published version of their workflow: %; left without a pin (no workflow, no published version, or no outputs): %', pinned, left_out;
END
$$;
-- +goose StatementEnd

ALTER TABLE workflow_template_pins FORCE ROW LEVEL SECURITY;
ALTER TABLE workflow_versions FORCE ROW LEVEL SECURITY;
ALTER TABLE workflows FORCE ROW LEVEL SECURITY;

-- +goose Down
ALTER TABLE workflow_template_pins NO FORCE ROW LEVEL SECURITY;
DELETE FROM workflow_template_pins WHERE template IS NULL;
ALTER TABLE workflow_template_pins FORCE ROW LEVEL SECURITY;
ALTER TABLE workflow_template_pins DROP CONSTRAINT workflow_template_pins_copy_or_version;
ALTER TABLE workflow_template_pins ALTER COLUMN template SET NOT NULL;
ALTER TABLE workflow_template_pins ALTER COLUMN digest SET NOT NULL;
ALTER TABLE workflow_template_pins DROP COLUMN source_version;
