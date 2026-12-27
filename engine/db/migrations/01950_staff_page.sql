-- Owners manage Taskiem's staff in the console (decision 0078): an invited
-- person starts afresh, and one Owner turns someone off, never themselves,
-- so an Owner is always left. The CLI keeps its own functions (00142).
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_staff_invite(p_email text, p_name text, p_by text, p_roles text[])
RETURNS uuid LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
  v_id uuid;
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v FROM operators o WHERE o.email = lower(trim(p_email));
  IF v.status = 'active' THEN
    RAISE EXCEPTION '% is on the staff already', v.email USING ERRCODE = '55000';
  END IF;
  IF v.id IS NOT NULL THEN
    -- Someone back after being turned off: what signed them in then does not
    -- now. Passkeys stay for the record, as a reset leaves them.
    PERFORM taskiem_ops_operator_reset(v.email);
    UPDATE operators o SET oidc_issuer = NULL, oidc_subject = NULL WHERE o.id = v.id;
  END IF;
  SELECT a.id INTO v_id FROM taskiem_ops_operator_add(p_email, p_name, p_by, p_roles) a;
  RETURN v_id;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_staff_off(p_id uuid, p_by uuid)
RETURNS text LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v operators%ROWTYPE;
  v_by operators%ROWTYPE;
BEGIN
  -- Two Owners turning each other off at once: the second finds itself off.
  PERFORM pg_advisory_xact_lock(hashtext('taskiem_operators'));
  SELECT * INTO v_by FROM operators o WHERE o.id = p_by;
  IF v_by.status IS DISTINCT FROM 'active' OR NOT 'owner' = ANY (v_by.roles) THEN
    RAISE EXCEPTION 'only an Owner turns someone off' USING ERRCODE = '42501';
  END IF;
  IF p_id = p_by THEN
    RAISE EXCEPTION 'you cannot turn yourself off: another Owner does' USING ERRCODE = '42501';
  END IF;
  SELECT * INTO v FROM operators o WHERE o.id = p_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'no such person' USING ERRCODE = 'P0002';
  END IF;
  IF v.status <> 'active' THEN
    RAISE EXCEPTION '% is turned off already', v.email USING ERRCODE = '55000';
  END IF;
  PERFORM taskiem_ops_operator_disable(v.email, 'operator:' || v_by.email);
  RETURN v.email;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_ops_staff_invite(text, text, text, text[]) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_ops_staff_off(uuid, uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_staff_invite(text, text, text, text[]), taskiem_ops_staff_off(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_staff_invite(text, text, text, text[]), taskiem_ops_staff_off(uuid, uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_ops_staff_off(uuid, uuid);
DROP FUNCTION taskiem_ops_staff_invite(text, text, text, text[]);
