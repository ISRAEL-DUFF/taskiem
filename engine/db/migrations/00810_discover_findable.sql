-- Discover lists every business people can find (the founder's rule,
-- November 2026; docs/spec/taskiem-for-everyone.md §10, "As built:
-- Discover lists findable businesses").
--
-- * A business is listed in Discover when it is findable in Explore
--   (taskiem_link_findable: its own "findable" choice, else a published
--   storefront) or listed in Discover (its own choice there, else a
--   published storefront), unless it turned Discover off
--   (discover_settings.listed = false, its explicit choice; NULL is the
--   default and never counts as off). Workflows workspaces, businesses
--   that are not active, listings taken out by the moderators, hidden for
--   reports or with a suspended page stay out, as before. engine/discover
--   (SettingsTx) works this out; the index's own state (00466) is as it
--   was.
-- * A listing no longer needs a category, an area, a photo and opening
--   hours: it is shown with what it has. The index keeps '' for a
--   category or an area it lacks, '{}' for no photo (the apps draw the
--   business's initials) and empty hours (no open-now line).
-- * Explore's "findable" choice (link_settings.findable) now marks the
--   sweep when it changes (discover_touch), as the other sources of a
--   listing do; a published storefront, the business's areas (the Links
--   area turns Explore off) and its tenant row already did.
-- * Every business that qualifies and is not in the index yet is marked,
--   so the sweep (200 a minute) writes its listing within minutes of
--   the deploy.
-- * The one-off notice ("Your shop is in Discover", 00466) goes, as
--   before, only to a business whose storefront was published when
--   Discover shipped and that chose nothing. Those of them the old rule
--   kept out of the index (a listing missing a photo, hours, a category
--   or an area) would all be told on the deploy, so they are recorded as
--   told now (updated_by 'system:discover-findable'): no mass notice. A
--   business findable only through Explore is never due it (no
--   storefront), so none goes out for the backfill.

-- +goose Up
-- Whether the business in scope is findable in Explore, by Explore's own
-- rule (taskiem_link_findable, a helper of the link definers that the
-- application may not call): for its Discover default.
-- +goose StatementBegin
CREATE FUNCTION taskiem_discover_findable(p_business uuid) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_business IS NULL OR NOT p_business = ANY (taskiem_tenant_scope()) THEN
    RAISE EXCEPTION 'only the business''s own findability' USING ERRCODE = '42501';
  END IF;
  RETURN taskiem_link_findable(p_business);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_discover_findable(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_discover_findable(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_discover_findable(uuid) TO taskiem_app;

CREATE TRIGGER discover_touch AFTER INSERT OR DELETE OR UPDATE OF findable ON link_settings
  FOR EACH ROW EXECUTE FUNCTION taskiem_discover_touch();

-- No notice for the backfill.
INSERT INTO discover_settings (tenant_id, told_at, updated_by)
  SELECT t.id, now(), 'system:discover-findable' FROM tenants t
   WHERE t.kind = 'business' AND t.status = 'active'
     AND NOT EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = t.id)
     AND EXISTS (SELECT 1 FROM storefronts s JOIN storefront_snapshots n ON n.storefront_id = s.id
                  WHERE s.tenant_id = t.id AND s.status = 'published'
                    AND n.created_at <= (SELECT l.shipped_at FROM discover_launch l))
  ON CONFLICT (tenant_id) DO UPDATE SET told_at = now(), updated_by = 'system:discover-findable', updated_at = now()
   WHERE discover_settings.told_at IS NULL AND discover_settings.listed IS NULL;

-- Every business that qualifies under the new rule and is not indexed:
-- the sweep writes it.
INSERT INTO discover_dirty (tenant_id)
  SELECT t.id FROM tenants t
   WHERE t.kind = 'business' AND t.status = 'active'
     AND NOT EXISTS (SELECT 1 FROM discover_index d WHERE d.tenant_id = t.id)
     AND NOT EXISTS (SELECT 1 FROM discover_settings ds WHERE ds.tenant_id = t.id AND ds.listed = false)
     AND (EXISTS (SELECT 1 FROM discover_settings ds WHERE ds.tenant_id = t.id AND ds.listed)
          OR EXISTS (SELECT 1 FROM storefronts s WHERE s.tenant_id = t.id AND s.status = 'published')
          OR taskiem_link_findable(t.id))
  ON CONFLICT (tenant_id) DO UPDATE SET at = clock_timestamp();

-- +goose Down
DROP TRIGGER discover_touch ON link_settings;
DROP FUNCTION taskiem_discover_findable(uuid);
UPDATE discover_settings SET told_at = NULL WHERE updated_by = 'system:discover-findable' AND listed IS NULL;
-- The listings the old rule keeps out go at once where it is plain
-- (no category, area or photo); every other is written again by the
-- sweep, under the old rule (hours).
DELETE FROM discover_index WHERE category = '' OR btrim(area) = '' OR photo = '{}'::jsonb;
INSERT INTO discover_dirty (tenant_id) SELECT tenant_id FROM discover_index ON CONFLICT (tenant_id) DO UPDATE SET at = clock_timestamp();
