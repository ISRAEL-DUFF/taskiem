-- How much of one hire item one address may hold unpaid (01665). A
-- number may hold a quarter of the item's count, never fewer than five,
-- or all there is when that is fewer; an address held twice that. With
-- six to ten of an item, twice five is all of them, so one address,
-- typing two numbers, could hold the whole stock until the owner
-- answered.
--
-- An address still holds twice a number's share, but never the whole of
-- a stock that is more than one number's share: one is always left for
-- someone else. A stock of five or fewer may be asked for whole by one
-- number, as before. Of a stock of 1 to 5 an address holds all; of 6,
-- five; of 7, six; of 8, seven; of 9, eight; of 10, nine; of 11 to 20,
-- ten. Nothing else of the function changes.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_claim_held(p_reference text, p_phone bytea, p_addr bytea, p_max_claims int, p_max_qty int)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  sf uuid;
  blk uuid;
  it text;
  s timestamptz;
  u timestamptz;
  k text;
  per int;
  have int;
  share int;
  ashare int;
  n int;
  q int;
  qa int;
  d interval;
  da interval;
BEGIN
  IF p_phone IS NULL OR p_addr IS NULL OR p_max_claims IS NULL OR p_max_claims < 1 THEN
    RAISE EXCEPTION 'who holds the claim is required' USING ERRCODE = '22023';
  END IF;
  SELECT c.storefront_id, c.block_id, c.item_id, c.starts_at, c.until_at INTO sf, blk, it, s, u FROM storefront_claims c
   WHERE c.reference = p_reference AND c.phone_hash IS NULL AND c.addr_hash IS NULL AND c.expires_at > now();
  IF sf IS NULL THEN
    RETURN;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('storefront-held:' || sf::text, 0));
  UPDATE storefront_claims SET phone_hash = p_phone, addr_hash = p_addr WHERE reference = p_reference;
  SELECT count(*), COALESCE(sum(c.qty) FILTER (WHERE c.block_id IS NOT DISTINCT FROM blk), 0) INTO n, q FROM storefront_claims c
   WHERE c.storefront_id = sf AND c.phone_hash = p_phone AND c.expires_at > now();
  IF n > p_max_claims OR (COALESCE(p_max_qty, 0) > 0 AND q > p_max_qty) THEN
    RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
  END IF;
  SELECT count(*), COALESCE(sum(c.qty) FILTER (WHERE c.block_id IS NOT DISTINCT FROM blk), 0) INTO n, q FROM storefront_claims c
   WHERE c.storefront_id = sf AND c.addr_hash = p_addr AND c.expires_at > now();
  IF n > p_max_claims * 3 OR (COALESCE(p_max_qty, 0) > 0 AND q > p_max_qty * 3) THEN
    RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
  END IF;
  -- What the claim is of: the kind of its action, and the owner's own
  -- limit for one order. A booking's slot has neither, and stops here.
  SELECT a.kind, NULLIF((a.options->>'max_per_order')::int, 0) INTO k, per FROM storefront_inbox i
    JOIN storefront_actions a ON a.id = i.action_id
   WHERE i.reference = p_reference;
  IF blk IS NULL OR k IS NULL THEN
    RETURN;
  END IF;
  IF k = 'hire' THEN
    SELECT COALESCE((c.item->>'capacity')::int, 0) INTO have FROM storefront_blocks b
      JOIN storefront_catalogue c ON c.storefront_id = sf AND c.table_name = b.config->>'table_name' AND c.row_id = it
     WHERE b.id = blk;
    have := COALESCE(have, 0);
    share := GREATEST((have + 3) / 4, LEAST(have, 5), 1);
    -- An address holds twice a number's share, and never the whole of a
    -- stock that is more than one number's share: one is left.
    ashare := share * 2;
    IF have > share THEN
      ashare := LEAST(ashare, have - 1);
    END IF;
    SELECT COALESCE(sum(c.qty) FILTER (WHERE c.phone_hash = p_phone), 0), COALESCE(sum(c.qty) FILTER (WHERE c.addr_hash = p_addr), 0) INTO q, qa
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND c.expires_at > now() AND c.starts_at < u AND s < c.until_at
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr);
    IF q > share OR qa > ashare THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  ELSIF k = 'space' THEN
    SELECT COALESCE(sum(c.until_at - c.starts_at) FILTER (WHERE c.phone_hash = p_phone), interval '0'),
           COALESCE(sum(c.until_at - c.starts_at) FILTER (WHERE c.addr_hash = p_addr), interval '0') INTO d, da
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND c.expires_at > now()
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr);
    IF d > interval '720 hours' OR da > interval '1440 hours' THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  ELSIF k IN ('tickets', 'class') THEN
    share := COALESCE(per, 10);
    SELECT COALESCE(sum(c.qty) FILTER (WHERE c.phone_hash = p_phone), 0), COALESCE(sum(c.qty) FILTER (WHERE c.addr_hash = p_addr), 0) INTO q, qa
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND (c.expires_at IS NULL OR c.expires_at > now())
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr)
       AND NOT EXISTS (SELECT 1 FROM storefront_orders o WHERE o.reference = c.reference AND o.payment <> 'none');
    IF q > share OR qa > share * 3 THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- 01665's body.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_claim_held(p_reference text, p_phone bytea, p_addr bytea, p_max_claims int, p_max_qty int)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  sf uuid;
  blk uuid;
  it text;
  s timestamptz;
  u timestamptz;
  k text;
  per int;
  have int;
  share int;
  n int;
  q int;
  qa int;
  d interval;
  da interval;
BEGIN
  IF p_phone IS NULL OR p_addr IS NULL OR p_max_claims IS NULL OR p_max_claims < 1 THEN
    RAISE EXCEPTION 'who holds the claim is required' USING ERRCODE = '22023';
  END IF;
  SELECT c.storefront_id, c.block_id, c.item_id, c.starts_at, c.until_at INTO sf, blk, it, s, u FROM storefront_claims c
   WHERE c.reference = p_reference AND c.phone_hash IS NULL AND c.addr_hash IS NULL AND c.expires_at > now();
  IF sf IS NULL THEN
    RETURN;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended('storefront-held:' || sf::text, 0));
  UPDATE storefront_claims SET phone_hash = p_phone, addr_hash = p_addr WHERE reference = p_reference;
  SELECT count(*), COALESCE(sum(c.qty) FILTER (WHERE c.block_id IS NOT DISTINCT FROM blk), 0) INTO n, q FROM storefront_claims c
   WHERE c.storefront_id = sf AND c.phone_hash = p_phone AND c.expires_at > now();
  IF n > p_max_claims OR (COALESCE(p_max_qty, 0) > 0 AND q > p_max_qty) THEN
    RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
  END IF;
  SELECT count(*), COALESCE(sum(c.qty) FILTER (WHERE c.block_id IS NOT DISTINCT FROM blk), 0) INTO n, q FROM storefront_claims c
   WHERE c.storefront_id = sf AND c.addr_hash = p_addr AND c.expires_at > now();
  IF n > p_max_claims * 3 OR (COALESCE(p_max_qty, 0) > 0 AND q > p_max_qty * 3) THEN
    RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
  END IF;
  -- What the claim is of: the kind of its action, and the owner's own
  -- limit for one order. A booking's slot has neither, and stops here.
  SELECT a.kind, NULLIF((a.options->>'max_per_order')::int, 0) INTO k, per FROM storefront_inbox i
    JOIN storefront_actions a ON a.id = i.action_id
   WHERE i.reference = p_reference;
  IF blk IS NULL OR k IS NULL THEN
    RETURN;
  END IF;
  IF k = 'hire' THEN
    SELECT COALESCE((c.item->>'capacity')::int, 0) INTO have FROM storefront_blocks b
      JOIN storefront_catalogue c ON c.storefront_id = sf AND c.table_name = b.config->>'table_name' AND c.row_id = it
     WHERE b.id = blk;
    have := COALESCE(have, 0);
    share := GREATEST((have + 3) / 4, LEAST(have, 5), 1);
    SELECT COALESCE(sum(c.qty) FILTER (WHERE c.phone_hash = p_phone), 0), COALESCE(sum(c.qty) FILTER (WHERE c.addr_hash = p_addr), 0) INTO q, qa
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND c.expires_at > now() AND c.starts_at < u AND s < c.until_at
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr);
    IF q > share OR qa > share * 2 THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  ELSIF k = 'space' THEN
    SELECT COALESCE(sum(c.until_at - c.starts_at) FILTER (WHERE c.phone_hash = p_phone), interval '0'),
           COALESCE(sum(c.until_at - c.starts_at) FILTER (WHERE c.addr_hash = p_addr), interval '0') INTO d, da
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND c.expires_at > now()
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr);
    IF d > interval '720 hours' OR da > interval '1440 hours' THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  ELSIF k IN ('tickets', 'class') THEN
    share := COALESCE(per, 10);
    SELECT COALESCE(sum(c.qty) FILTER (WHERE c.phone_hash = p_phone), 0), COALESCE(sum(c.qty) FILTER (WHERE c.addr_hash = p_addr), 0) INTO q, qa
      FROM storefront_claims c
     WHERE c.block_id = blk AND c.item_id = it AND (c.expires_at IS NULL OR c.expires_at > now())
       AND (c.phone_hash = p_phone OR c.addr_hash = p_addr)
       AND NOT EXISTS (SELECT 1 FROM storefront_orders o WHERE o.reference = c.reference AND o.payment <> 'none');
    IF q > share OR qa > share * 3 THEN
      RAISE EXCEPTION 'too much held' USING ERRCODE = '23P01', CONSTRAINT = 'storefront_claims_held';
    END IF;
  END IF;
END
$$;
-- +goose StatementEnd
