-- How much of one thing one holder may keep unpaid (docs/spec/fronts.md
-- §5.4).
--
-- taskiem_public_claim_held counted requests, not what a request takes:
-- one request could ask for every chair a hire business owns, for ninety
-- days, and hold them all until the owner answered. And places that cost
-- nothing are confirmed at once, so they were never counted, and one
-- person could take every place at a free event. The function now also
-- looks at what the claim is of, from the storefront's own records:
--
--   a hire: of one item, for the days asked, a number may hold unpaid
--     and unconfirmed a quarter of the item's count (never fewer than
--     five, or all there is when that is fewer), an address twice that;
--   a space: a number may hold thirty days of one space unpaid and
--     unconfirmed, an address sixty;
--   tickets and class places: of one event or class, a number may hold
--     one order's worth (the action's max_per_order, 10 when unset) that
--     no payment is taken for, an address three orders' worth. A claim
--     whose order takes a payment is not counted here.
--
-- The arguments are as before, so the public host calls it as it did.

-- +goose Up
CREATE INDEX storefront_claims_holder_phone ON storefront_claims (block_id, item_id, phone_hash) WHERE phone_hash IS NOT NULL AND block_id IS NOT NULL;
CREATE INDEX storefront_claims_holder_addr ON storefront_claims (block_id, item_id, addr_hash) WHERE addr_hash IS NOT NULL AND block_id IS NOT NULL;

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

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_public_claim_held(p_reference text, p_phone bytea, p_addr bytea, p_max_claims int, p_max_qty int)
RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  sf uuid;
  blk uuid;
  n int;
  q int;
BEGIN
  IF p_phone IS NULL OR p_addr IS NULL OR p_max_claims IS NULL OR p_max_claims < 1 THEN
    RAISE EXCEPTION 'who holds the claim is required' USING ERRCODE = '22023';
  END IF;
  SELECT c.storefront_id, c.block_id INTO sf, blk FROM storefront_claims c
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
END
$$;
-- +goose StatementEnd
DROP INDEX storefront_claims_holder_addr;
DROP INDEX storefront_claims_holder_phone;
