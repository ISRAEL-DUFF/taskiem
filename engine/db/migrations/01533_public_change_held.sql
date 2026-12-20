-- +goose Up
-- A customer's change to a hire or a space booking from its status link
-- (shopping plan P6d), by the reference and its key only, as a booking's
-- (taskiem_public_change). Until it starts, it may be cancelled: its
-- claims go, and one paid is owed a refund. While the business has not
-- yet answered it, it may be moved to other days, or for a space by the
-- hour the same hours another day: the same length, so the same price;
-- every line is claimed again for the new times under the list's lock,
-- all or none ('taken' when one is not free). The change is queued for
-- the owner's run (storefront_changes), as a booking's.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_change_held(p_reference text, p_status_hash bytea, p_action text, p_start timestamptz, p_until timestamptz)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  o record;
  h record;
  it jsonb;
  tbl text;
  have int;
  used int;
  setup interval := interval '0';
BEGIN
  SELECT x.id, x.tenant_id, x.storefront_id, x.kind, x.status, x.starts_at, x.ends_at, x.paid_at INTO o
    FROM storefront_orders x WHERE x.reference = p_reference AND x.status_hash = p_status_hash FOR UPDATE;
  IF o.id IS NULL OR o.kind NOT IN ('hire', 'space') OR o.status NOT IN ('received', 'accepted', 'awaiting_payment', 'paid') OR o.starts_at IS NULL THEN
    RETURN 'not_allowed';
  END IF;
  IF now() >= o.starts_at THEN
    RETURN 'too_late';
  END IF;
  IF p_action = 'cancel' THEN
    UPDATE storefront_orders SET status = CASE WHEN o.paid_at IS NOT NULL THEN 'refund_due' ELSE 'cancelled' END, updated_at = now() WHERE id = o.id;
    DELETE FROM storefront_claims WHERE reference = p_reference;
  ELSIF p_action = 'move' THEN
    IF o.status <> 'received' THEN
      RETURN 'not_allowed';
    END IF;
    IF p_start IS NULL OR p_until IS NULL OR p_until - p_start <> o.ends_at - o.starts_at OR p_start < now() - interval '1 day' OR p_until <= now()
       OR p_start = o.starts_at THEN
      RETURN 'taken';
    END IF;
    FOR h IN SELECT c.item_id, c.qty, c.block_id FROM storefront_claims c WHERE c.reference = p_reference AND c.block_id IS NOT NULL ORDER BY c.item_id LOOP
      PERFORM pg_advisory_xact_lock(hashtextextended('storefront-claims:' || h.block_id::text, 0));
      SELECT b.config->>'table_name' INTO tbl FROM storefront_blocks b WHERE b.id = h.block_id;
      SELECT c.item INTO it FROM storefront_catalogue c WHERE c.storefront_id = o.storefront_id AND c.table_name = tbl AND c.row_id = h.item_id;
      IF it IS NULL OR NOT COALESCE((it->>'available')::boolean, false) THEN
        RETURN 'taken';
      END IF;
      IF o.kind = 'space' THEN
        have := 1;
        SELECT make_interval(mins => LEAST(GREATEST(COALESCE((b.config->'calendar'->>'setup_minutes')::int, 0), 0), 1440)) INTO setup
          FROM storefront_blocks b WHERE b.id = h.block_id;
      ELSE
        have := COALESCE((it->>'capacity')::int, 0);
      END IF;
      SELECT COALESCE(sum(c.qty), 0) INTO used FROM storefront_claims c
       WHERE c.block_id = h.block_id AND c.item_id = h.item_id AND c.reference <> p_reference AND (c.expires_at IS NULL OR c.expires_at > now())
         AND c.starts_at < p_until + setup AND p_start - setup < c.until_at;
      IF have - used < h.qty THEN
        RETURN 'taken';
      END IF;
    END LOOP;
    UPDATE storefront_claims SET starts_at = p_start, until_at = p_until WHERE reference = p_reference;
    UPDATE storefront_orders SET starts_at = p_start, ends_at = p_until, version = version + 1, updated_at = now() WHERE id = o.id;
  ELSE
    RETURN 'not_allowed';
  END IF;
  INSERT INTO storefront_changes (id, tenant_id, order_id, action, by_whom, detail)
    VALUES (gen_random_uuid(), o.tenant_id, o.id, p_action, 'customer', jsonb_build_object('from', o.starts_at, 'to', p_start, 'status', o.status));
  RETURN 'ok';
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION taskiem_public_change_held(text, bytea, text, timestamptz, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_change_held(text, bytea, text, timestamptz, timestamptz) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_change_held(text, bytea, text, timestamptz, timestamptz);
