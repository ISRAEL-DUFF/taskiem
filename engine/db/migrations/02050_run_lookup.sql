-- Whose run an id is, for staff who are given one
-- (docs/operator-console.md#automation-of-a-business): the rest is read in
-- that business's scope (api/ops_work.go).
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_run_of(p_run uuid) RETURNS uuid
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN (SELECT r.tenant_id FROM runs r WHERE r.id = p_run);
END
$$;
-- +goose StatementEnd

-- When staff last asked a business each of these; those never asked are
-- left out.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_nudges(p_tenant uuid) RETURNS TABLE (what text, at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT n.what, n.at FROM staff_nudges n WHERE n.tenant_id = p_tenant;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_ops_run_of(uuid) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_nudges(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_run_of(uuid), taskiem_ops_nudges(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_run_of(uuid), taskiem_ops_nudges(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_nudges(uuid), taskiem_ops_run_of(uuid);
