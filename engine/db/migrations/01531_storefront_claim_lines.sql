-- Several items in one hire, ticket or class order (shopping plan P6b).
-- An order's claims are one row per item, so a claim is keyed by its
-- order's reference and its item; a booking's hold and a space's claim
-- stay one row. taskiem_public_claim_lines takes every line of an order
-- for one set of times under the list's lock, all or nothing: a line
-- short of what is free refuses the whole order and takes nothing,
-- naming that line's item (DETAIL) and how many of it are free (HINT).
-- A ticket knows the event it is for, its order's line.

-- +goose Up
ALTER TABLE storefront_claims DROP CONSTRAINT storefront_holds_pkey;
ALTER TABLE storefront_claims ADD CONSTRAINT storefront_claims_pkey PRIMARY KEY (reference, item_id);
ALTER TABLE storefront_tickets ADD COLUMN item_id text;

-- taskiem_claims_peak is how many of an item are claimed at once at the
-- busiest moment between two times, the list's setup time kept clear
-- either side of each claim, an order's own claims left out when it is
-- moved: two hires that never meet do not add up (a hire of days 3 to 5
-- while one is out on day 3 and another on day 5 has one of two free).
-- +goose StatementBegin
CREATE FUNCTION taskiem_claims_peak(p_block uuid, p_item text, p_start timestamptz, p_until timestamptz, p_setup interval, p_except text)
RETURNS int
LANGUAGE sql STABLE SET search_path = public, pg_temp AS $$
  WITH c AS (
    SELECT h.qty, h.starts_at - p_setup AS s, h.until_at + p_setup AS u FROM storefront_claims h
     WHERE h.block_id = p_block AND h.item_id = p_item AND (h.expires_at IS NULL OR h.expires_at > now())
       AND h.reference IS DISTINCT FROM p_except
       AND h.starts_at < p_until + p_setup AND p_start - p_setup < h.until_at)
  SELECT COALESCE(max(x.n), 0)::int FROM (
    SELECT (SELECT COALESCE(sum(c.qty), 0) FROM c WHERE c.s <= t.at AND t.at < c.u) AS n
      FROM (SELECT p_start AS at UNION SELECT c.s FROM c WHERE c.s > p_start AND c.s < p_until) t) x
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION taskiem_claims_peak(uuid, text, timestamptz, timestamptz, interval, text) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION taskiem_public_claim_lines(p_action uuid, p_reference text, p_idem bytea, p_status_hash bytea, p_payload bytea,
  p_items text[], p_qtys int[], p_start timestamptz, p_until timestamptz)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  t uuid;
  sf uuid;
  blk uuid;
  tbl text;
  k text;
  it jsonb;
  have int;
  used int;
  ref text;
  setup interval;
  n int;
  i int;
BEGIN
  SELECT reference INTO ref FROM storefront_inbox WHERE idem = p_idem;
  IF ref IS NOT NULL THEN
    RETURN ref;
  END IF;
  IF EXISTS (SELECT 1 FROM storefront_orders o WHERE o.reference = p_reference) THEN
    RAISE EXCEPTION 'reference taken' USING ERRCODE = '23505', CONSTRAINT = 'storefront_inbox_reference_key';
  END IF;
  SELECT s.tenant_id, s.id, b.id, b.config->>'table_name', a.kind INTO t, sf, blk, tbl, k FROM storefront_actions a
    JOIN storefront_fronts f ON f.id = a.front_id AND f.enabled
    JOIN storefronts s ON s.id = a.storefront_id AND s.status = 'published'
    JOIN tenants tn ON tn.id = s.tenant_id AND tn.status = 'active'
    JOIN LATERAL (SELECT x.id, x.config FROM storefront_blocks x WHERE x.front_id = f.id AND x.kind = 'list' ORDER BY x.position LIMIT 1) b ON true
   WHERE a.id = p_action AND a.enabled AND a.kind IN ('hire', 'space', 'tickets', 'class');
  IF t IS NULL THEN
    RETURN NULL;
  END IF;
  n := COALESCE(cardinality(p_items), 0);
  -- One to 30 lines, each item once, each a count; a space is one line
  -- of one.
  IF n < 1 OR n > 30 OR n <> COALESCE(cardinality(p_qtys), 0) OR (SELECT count(DISTINCT x) FROM unnest(p_items) x) <> n
     OR (k = 'space' AND (n <> 1 OR p_qtys[1] <> 1))
     OR (k NOT IN ('tickets', 'class') AND (p_until IS NULL OR p_start IS NULL OR p_until <= p_start OR p_start < now() - interval '1 day')) THEN
    RAISE EXCEPTION 'not free' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_free';
  END IF;
  -- Tickets and places are counted, not timed: a claim on one holds for
  -- as long as its order lives, whatever the times passed.
  IF k IN ('tickets', 'class') THEN
    p_start := '-infinity';
    p_until := 'infinity';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('storefront-claims:' || blk::text, 0));
  -- A space is booked by one party at a time, with the list's setup time
  -- kept clear either side.
  setup := interval '0';
  IF k = 'space' THEN
    SELECT make_interval(mins => LEAST(GREATEST(COALESCE((x.config->'calendar'->>'setup_minutes')::int, 0), 0), 1440)) INTO setup
      FROM storefront_blocks x WHERE x.id = blk;
  END IF;
  FOR i IN 1..n LOOP
    IF p_qtys[i] IS NULL OR p_qtys[i] < 1 THEN
      RAISE EXCEPTION 'not free' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_free', DETAIL = p_items[i], HINT = '0';
    END IF;
    SELECT c.item INTO it FROM storefront_catalogue c WHERE c.storefront_id = sf AND c.table_name = tbl AND c.row_id = p_items[i];
    -- An event or a class that has started sells no more.
    IF it IS NULL OR NOT COALESCE((it->>'available')::boolean, false)
       OR (k IN ('tickets', 'class') AND it->>'starts' IS NOT NULL AND (it->>'starts')::timestamptz <= now()) THEN
      RAISE EXCEPTION 'not free' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_free', DETAIL = p_items[i], HINT = '0';
    END IF;
    IF k = 'space' THEN
      have := 1;
    ELSE
      have := COALESCE((it->>'capacity')::int, 0);
    END IF;
    used := taskiem_claims_peak(blk, p_items[i], p_start, p_until, setup, NULL);
    IF have - used < p_qtys[i] THEN
      RAISE EXCEPTION 'not free' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_free', DETAIL = p_items[i], HINT = GREATEST(have - used, 0)::text;
    END IF;
    INSERT INTO storefront_claims (reference, storefront_id, tenant_id, item_id, qty, block_id, starts_at, until_at, expires_at)
      VALUES (p_reference, sf, t, p_items[i], p_qtys[i], blk, p_start, p_until, now() + interval '10 minutes');
  END LOOP;
  INSERT INTO storefront_inbox (id, storefront_id, tenant_id, kind, reference, idem, status_hash, payload, action_id)
    VALUES (gen_random_uuid(), sf, t, k, p_reference, p_idem, p_status_hash, p_payload, p_action);
  RETURN p_reference;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION taskiem_public_claim_lines(uuid, text, bytea, bytea, bytea, text[], int[], timestamptz, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_claim_lines(uuid, text, bytea, bytea, bytea, text[], int[], timestamptz, timestamptz) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_claim_lines(uuid, text, bytea, bytea, bytea, text[], int[], timestamptz, timestamptz);
DROP FUNCTION taskiem_claims_peak(uuid, text, timestamptz, timestamptz, interval, text);
ALTER TABLE storefront_tickets DROP COLUMN item_id;
-- An order of several lines keeps its first line's claim alone.
DELETE FROM storefront_claims h USING storefront_claims o
 WHERE h.reference = o.reference AND h.item_id > o.item_id;
ALTER TABLE storefront_claims DROP CONSTRAINT storefront_claims_pkey;
ALTER TABLE storefront_claims ADD CONSTRAINT storefront_holds_pkey PRIMARY KEY (reference);
