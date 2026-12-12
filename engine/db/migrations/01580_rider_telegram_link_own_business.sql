-- A rider's Telegram link is the rider's own business's, live and recent
-- (security review SQLB-3). taskiem_rider_deliveries and taskiem_rider_say
-- took any reach link, in any business, stopped or not and of any age, as
-- proof that a Telegram account is a number's rider. A number changes
-- hands: the account that proved it to another business years ago, or that
-- said STOP, then saw and moved the new holder's deliveries everywhere.
-- Now, as taskiem_supplier_orders does (00263), the link must be in the
-- rider's own business and not stopped; and it must be at most 180 days
-- old, after which the account shares its contact again (tapping in again
-- sets linked_at, engine/reach LinkTx). A phone WhatsApp proves is
-- unchanged. Presence stays one per phone: a link that holds in one
-- business the person rides for speaks for the phone.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_rider_deliveries(p_phone_hash bytea, p_channel text, p_address_hash bytea)
RETURNS TABLE (tenant_id uuid, delivery_id uuid, status text, changed_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.id, d.status, greatest(d.offered_at, d.accepted_at, d.picked_up_at, d.arrived_at, d.delivered_at)
    FROM deliveries d JOIN riders r ON r.id = d.rider_id JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE r.retired_at IS NULL
     AND (r.phone_hash = p_phone_hash
          OR r.phone_hash IN (SELECT c.phone_hash FROM reach_channels ch JOIN reach_contacts c ON c.id = ch.contact_id
                               WHERE ch.channel = p_channel AND ch.address_hash = p_address_hash AND c.tenant_id = r.tenant_id
                                 AND ch.stopped_at IS NULL AND ch.linked_at > now() - interval '180 days'))
     AND (d.status IN ('offered', 'accepted', 'picked_up', 'arrived')
          OR (d.status = 'delivered' AND d.delivered_at > now() - interval '2 hours'))
   ORDER BY 4 DESC
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_rider_say(p_phone_hash bytea, p_channel text, p_address_hash bytea, p_said text, p_until timestamptz)
RETURNS int
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  h bytea;
  n int;
BEGIN
  IF p_said NOT IN ('on', 'off', 'busy') OR (p_said = 'busy' AND p_until IS NULL) THEN
    RAISE EXCEPTION 'taskiem_rider_say: on, off, or busy with a time';
  END IF;
  SELECT r.phone_hash, count(DISTINCT r.tenant_id) INTO h, n
    FROM riders r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'
   WHERE r.retired_at IS NULL
     AND (r.phone_hash = p_phone_hash
          OR r.phone_hash IN (SELECT c.phone_hash FROM reach_channels ch JOIN reach_contacts c ON c.id = ch.contact_id
                               WHERE ch.channel = p_channel AND ch.address_hash = p_address_hash AND c.tenant_id = r.tenant_id
                                 AND ch.stopped_at IS NULL AND ch.linked_at > now() - interval '180 days'))
   GROUP BY r.phone_hash ORDER BY 2 DESC LIMIT 1;
  IF h IS NULL THEN
    RETURN 0;
  END IF;
  IF p_said = 'on' THEN
    DELETE FROM rider_presence p WHERE p.phone_hash = h;
  ELSE
    INSERT INTO rider_presence (phone_hash, said, until) VALUES (h, p_said, CASE WHEN p_said = 'busy' THEN p_until END)
    ON CONFLICT (phone_hash) DO UPDATE SET said = EXCLUDED.said, until = EXCLUDED.until, said_at = now();
  END IF;
  RETURN n;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_rider_deliveries(p_phone_hash bytea, p_channel text, p_address_hash bytea)
RETURNS TABLE (tenant_id uuid, delivery_id uuid, status text, changed_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT d.tenant_id, d.id, d.status, greatest(d.offered_at, d.accepted_at, d.picked_up_at, d.arrived_at, d.delivered_at)
    FROM deliveries d JOIN riders r ON r.id = d.rider_id JOIN tenants t ON t.id = d.tenant_id AND t.status = 'active'
   WHERE r.retired_at IS NULL
     AND (r.phone_hash = p_phone_hash
          OR r.phone_hash IN (SELECT c.phone_hash FROM reach_channels ch JOIN reach_contacts c ON c.id = ch.contact_id
                               WHERE ch.channel = p_channel AND ch.address_hash = p_address_hash))
     AND (d.status IN ('offered', 'accepted', 'picked_up', 'arrived')
          OR (d.status = 'delivered' AND d.delivered_at > now() - interval '2 hours'))
   ORDER BY 4 DESC
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_rider_say(p_phone_hash bytea, p_channel text, p_address_hash bytea, p_said text, p_until timestamptz)
RETURNS int
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  h bytea;
  n int;
BEGIN
  IF p_said NOT IN ('on', 'off', 'busy') OR (p_said = 'busy' AND p_until IS NULL) THEN
    RAISE EXCEPTION 'taskiem_rider_say: on, off, or busy with a time';
  END IF;
  SELECT r.phone_hash, count(DISTINCT r.tenant_id) INTO h, n
    FROM riders r JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'
   WHERE r.retired_at IS NULL
     AND (r.phone_hash = p_phone_hash
          OR r.phone_hash IN (SELECT c.phone_hash FROM reach_channels ch JOIN reach_contacts c ON c.id = ch.contact_id
                               WHERE ch.channel = p_channel AND ch.address_hash = p_address_hash))
   GROUP BY r.phone_hash ORDER BY 2 DESC LIMIT 1;
  IF h IS NULL THEN
    RETURN 0;
  END IF;
  IF p_said = 'on' THEN
    DELETE FROM rider_presence p WHERE p.phone_hash = h;
  ELSE
    INSERT INTO rider_presence (phone_hash, said, until) VALUES (h, p_said, CASE WHEN p_said = 'busy' THEN p_until END)
    ON CONFLICT (phone_hash) DO UPDATE SET said = EXCLUDED.said, until = EXCLUDED.until, said_at = now();
  END IF;
  RETURN n;
END
$$;
-- +goose StatementEnd
