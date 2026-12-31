-- +goose Up
-- Two owners could never approve some withdrawals: the owner who saved the
-- bank account wrote the withdrawal workflow's version, so counted as its
-- maker, and the other had asked for the money. Such a version is written
-- by Taskiem from the setting, not by the owner: its maker is only who
-- asks (kept). A version a person writes over it is theirs, as any is.
ALTER TABLE workflow_versions ADD COLUMN kept boolean NOT NULL DEFAULT false;
ALTER TABLE workflow_versions DISABLE TRIGGER workflow_versions_immutable;
UPDATE workflow_versions v SET kept = true FROM receive_money m
 WHERE v.tenant_id = m.tenant_id AND v.workflow_id = m.withdraw_workflow_id
   AND v.template_id = 'withdraw-to-bank' AND v.definition::text LIKE '%"taskiem_withdrawals"%';
ALTER TABLE workflow_versions ENABLE TRIGGER workflow_versions_immutable;

-- Whether an approval of p_levels different people for p_role is out of
-- reach without p_user: fewer other active members hold the role or owner.
-- The owner who asked for a withdrawal two owners approve is then one of
-- the two.
-- +goose StatementBegin
CREATE FUNCTION taskiem_approvers_short(p_role text, p_user uuid, p_levels int)
RETURNS boolean LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  SELECT p_levels > 1 AND (SELECT count(DISTINCT m.user_id) FROM memberships m JOIN users u ON u.id = m.user_id
     WHERE m.user_id <> p_user AND u.status = 'active' AND m.role IN (p_role, 'owner')) < p_levels
$$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION taskiem_approvers_short(text, uuid, int) TO taskiem_app;

-- Who made a version does not change after it is written.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_workflow_versions_immutable() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.definition IS DISTINCT FROM OLD.definition
     OR NEW.digest IS DISTINCT FROM OLD.digest
     OR NEW.workflow_id IS DISTINCT FROM OLD.workflow_id
     OR NEW.version IS DISTINCT FROM OLD.version
     OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.makers IS DISTINCT FROM OLD.makers
     OR NEW.maker_unknown IS DISTINCT FROM OLD.maker_unknown
     OR NEW.kept IS DISTINCT FROM OLD.kept THEN
    RAISE EXCEPTION 'workflow version % of % is immutable; save a new version', OLD.version, OLD.workflow_id
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_workflow_versions_immutable() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.definition IS DISTINCT FROM OLD.definition
     OR NEW.digest IS DISTINCT FROM OLD.digest
     OR NEW.workflow_id IS DISTINCT FROM OLD.workflow_id
     OR NEW.version IS DISTINCT FROM OLD.version
     OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.makers IS DISTINCT FROM OLD.makers
     OR NEW.maker_unknown IS DISTINCT FROM OLD.maker_unknown THEN
    RAISE EXCEPTION 'workflow version % of % is immutable; save a new version', OLD.version, OLD.workflow_id
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_approvers_short(text, uuid, int);
ALTER TABLE workflow_versions DROP COLUMN kept;
