-- A form may be deleted (docs/forms.md, In the web app): its link stops
-- working and it leaves the lists, and its answers stay. deleted_at is a
-- published form's; form_deleted_at is the workflow's, so one never
-- published leaves the lists too. Publishing the workflow again with a form
-- brings the form back, at the same address.
--
-- And who is on an order form now (docs/spec/forms-that-sell.md §6.6): the
-- owner's list holds a buyer as soon as they are kept, not only once the
-- wait has passed.
--
-- No default and nullable: adding them takes the tables' locks only
-- briefly (CONTRIBUTING.md, Migrations).

-- +goose Up
ALTER TABLE form_endpoints ADD COLUMN deleted_at timestamptz;
ALTER TABLE workflows ADD COLUMN form_deleted_at timestamptz;

-- +goose StatementBegin
-- The owner's list for a form: the records kept, newest first, with the
-- contact masked and never opened. left_at is NULL within the wait.
CREATE OR REPLACE FUNCTION taskiem_form_left_list(p_tenant uuid, p_scope uuid)
RETURNS TABLE (id uuid, contact_kind text, contact_mask text, choice jsonb, last_keep_at timestamptz, left_at timestamptz,
  followed_up_at timestamptz, came_back_at timestamptz, channel text, outcome text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT p_tenant = ANY (taskiem_tenant_scope()) THEN
    RAISE EXCEPTION 'tenant not in scope' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY SELECT l.id, l.contact_kind, l.contact_mask, l.choice, l.last_keep_at, l.left_at, l.followed_up_at, l.came_back_at, l.channel, l.outcome
    FROM form_left l WHERE l.tenant_id = p_tenant AND COALESCE(l.endpoint_id, l.action_id) = p_scope
   ORDER BY l.last_keep_at DESC LIMIT 100;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_form_left_list(p_tenant uuid, p_scope uuid)
RETURNS TABLE (id uuid, contact_kind text, contact_mask text, choice jsonb, last_keep_at timestamptz, left_at timestamptz,
  followed_up_at timestamptz, came_back_at timestamptz, channel text, outcome text)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF NOT p_tenant = ANY (taskiem_tenant_scope()) THEN
    RAISE EXCEPTION 'tenant not in scope' USING ERRCODE = '42501';
  END IF;
  RETURN QUERY SELECT l.id, l.contact_kind, l.contact_mask, l.choice, l.last_keep_at, l.left_at, l.followed_up_at, l.came_back_at, l.channel, l.outcome
    FROM form_left l WHERE l.tenant_id = p_tenant AND COALESCE(l.endpoint_id, l.action_id) = p_scope AND l.left_at IS NOT NULL
   ORDER BY l.last_keep_at DESC LIMIT 100;
END
$$;
-- +goose StatementEnd
ALTER TABLE workflows DROP COLUMN form_deleted_at;
ALTER TABLE form_endpoints DROP COLUMN deleted_at;
