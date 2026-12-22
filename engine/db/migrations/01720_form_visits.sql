-- +goose Up
-- E-commerce phase 4 (docs/spec/ecommerce.md §10.5): visits to order
-- forms, counted on the public host, so Profit can show each form's way
-- from a visit to an order delivered. Only totals are kept: for a form, a
-- link's source word and a Lagos day, how many times its page was served.
-- No address, no browser, no visitor id, no cookie: nothing here can tell
-- one visitor from another.

CREATE TABLE form_visits (
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  action_id uuid NOT NULL REFERENCES storefront_actions(id) ON DELETE CASCADE,
  -- The link's ?src= word as an order keeps it; '' for none, '~' for
  -- the words past the most one form keeps in a day (other links).
  source    text NOT NULL DEFAULT '' CHECK (source IN ('', '~') OR source ~ '^[a-z0-9][a-z0-9_-]{0,39}$'),
  day       date NOT NULL,
  visits    bigint NOT NULL CHECK (visits >= 0),
  PRIMARY KEY (tenant_id, action_id, day, source)
);
ALTER TABLE form_visits ENABLE ROW LEVEL SECURITY;
ALTER TABLE form_visits FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON form_visits TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT ON form_visits TO taskiem_app;

-- The public host adds to the counts through the function below, which
-- runs as taskiem_dispatch.
CREATE POLICY dispatch ON form_visits TO taskiem_dispatch USING (true) WITH CHECK (true);
GRANT SELECT (tenant_id, action_id, day, source, visits), INSERT, UPDATE (visits) ON form_visits TO taskiem_dispatch;

-- taskiem_public_form_visits adds n visits on a Lagos day to an order
-- form of a published shop of an active business: the action named, or
-- the shop's own order form when it is NULL (a snapshot from before
-- fronts). A form that is not one, a day other than about today, or a
-- count out of bounds is not counted (false). A source word that is not
-- one counts as none; a form keeps at most 50 words a day, and more are
-- counted together as other links ('~'), so a link cannot fill the table.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_form_visits(p_storefront uuid, p_action uuid, p_source text, p_day date, p_n integer) RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  t uuid;
  a uuid;
  src text := COALESCE(p_source, '');
  today date := (now() AT TIME ZONE 'Africa/Lagos')::date;
BEGIN
  IF p_n IS NULL OR p_n < 1 OR p_n > 1000000 OR p_day IS NULL OR p_day < today - 2 OR p_day > today + 1 THEN
    RETURN false;
  END IF;
  IF src <> '' AND src !~ '^[a-z0-9][a-z0-9_-]{0,39}$' THEN
    src := '';
  END IF;
  SELECT s.tenant_id, x.id INTO t, a FROM storefront_actions x
    JOIN storefronts s ON s.id = x.storefront_id AND s.status = 'published'
    JOIN tenants tn ON tn.id = s.tenant_id AND tn.status = 'active'
   WHERE x.storefront_id = p_storefront AND x.kind = 'order' AND x.enabled
     AND ((p_action IS NOT NULL AND x.id = p_action) OR (p_action IS NULL AND x.builtin))
   LIMIT 1;
  IF t IS NULL THEN
    RETURN false;
  END IF;
  IF src <> '' AND NOT EXISTS (SELECT 1 FROM form_visits v WHERE v.tenant_id = t AND v.action_id = a AND v.day = p_day AND v.source = src)
     AND (SELECT count(*) FROM form_visits v WHERE v.tenant_id = t AND v.action_id = a AND v.day = p_day AND v.source NOT IN ('', '~')) >= 50 THEN
    src := '~';
  END IF;
  INSERT INTO form_visits (tenant_id, action_id, source, day, visits) VALUES (t, a, src, p_day, p_n)
    ON CONFLICT (tenant_id, action_id, day, source) DO UPDATE SET visits = form_visits.visits + EXCLUDED.visits;
  RETURN true;
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_public_form_visits(uuid, uuid, text, date, integer) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_form_visits(uuid, uuid, text, date, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_form_visits(uuid, uuid, text, date, integer) TO taskiem_public;

-- taskiem_form_visits_began is the Lagos day visits began to be counted:
-- the day this migration ran. Profit's funnel starts there, so orders from
-- before it are not set against visits nobody counted.
-- +goose StatementBegin
DO $$
BEGIN
  EXECUTE format('CREATE FUNCTION taskiem_form_visits_began() RETURNS date LANGUAGE sql STABLE SET search_path = public, pg_temp AS %L',
    format('SELECT DATE %L', (now() AT TIME ZONE 'Africa/Lagos')::date));
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_form_visits_began();
DROP FUNCTION taskiem_public_form_visits(uuid, uuid, text, date, integer);
DROP TABLE form_visits;
