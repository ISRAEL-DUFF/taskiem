-- Claims that are neither paid for nor confirmed (docs/spec/fronts.md
-- §5.4): who holds them, and for how long.
--
-- A claim waiting for a payment or for the owner's answer has an
-- expires_at; a confirmed or paid one has none. Two things were missing.
-- A request the owner had not answered kept its claim with no end, so
-- stock could be held for ever by someone who never meant to pay:
-- storefront_orders.hold_until now says when such a request lapses, and
-- its claim ends then too. And nothing said how much one person could
-- hold at once: a claim now carries keyed hashes of the phone number and
-- the client address it was made with, and taskiem_public_claim_held,
-- called by the public host in the claim's own transaction, refuses one
-- that takes a number or an address past what it may hold at a
-- storefront. Raw numbers and addresses are never stored.

-- +goose Up
ALTER TABLE storefront_claims ADD COLUMN phone_hash bytea, ADD COLUMN addr_hash bytea;
CREATE INDEX storefront_claims_held_phone ON storefront_claims (storefront_id, phone_hash) WHERE phone_hash IS NOT NULL AND expires_at IS NOT NULL;
CREATE INDEX storefront_claims_held_addr ON storefront_claims (storefront_id, addr_hash) WHERE addr_hash IS NOT NULL AND expires_at IS NOT NULL;
ALTER TABLE storefront_orders ADD COLUMN hold_until timestamptz;
CREATE INDEX storefront_orders_hold ON storefront_orders (tenant_id, hold_until) WHERE hold_until IS NOT NULL;

-- Marks the claim just taken for p_reference with who took it, and
-- refuses it (23P01, storefront_claims_held) when that number or that
-- address would then hold more unpaid, unconfirmed claims at the
-- storefront than p_max_claims (three times that for an address, which
-- many people may share), or, when p_max_qty is above 0, more of the
-- same list's items than p_max_qty (three times for an address). The
-- refusal undoes the claim with the caller's transaction. A claim marked
-- before (the same submission sent again) is left as it is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_claim_held(p_reference text, p_phone bytea, p_addr bytea, p_max_claims int, p_max_qty int)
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
ALTER FUNCTION taskiem_public_claim_held(text, bytea, bytea, int, int) OWNER TO taskiem_dispatch;
REVOKE ALL ON FUNCTION taskiem_public_claim_held(text, bytea, bytea, int, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_claim_held(text, bytea, bytea, int, int) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_public_claim_held(text, bytea, bytea, int, int);
DROP INDEX storefront_orders_hold;
ALTER TABLE storefront_orders DROP COLUMN hold_until;
DROP INDEX storefront_claims_held_addr;
DROP INDEX storefront_claims_held_phone;
ALTER TABLE storefront_claims DROP COLUMN phone_hash, DROP COLUMN addr_hash;
