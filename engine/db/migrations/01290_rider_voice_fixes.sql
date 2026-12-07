-- Riders by voice, put right (docs/spec/voice.md §33; V6 review).
--
-- delivery_said.told: who was told of a step said by voice (the
-- customer's first name, or the business), "" when nobody was; the
-- business's order shows it.
--
-- A rider's "delivered" that waits for the photo (needs_photo) whose order
-- is no longer the rider's to deliver (released, taken back, or delivered
-- another way) waits for nothing: the voice sweep finds them
-- (taskiem_voice_photo_stale, ids only) and closes them (state nothing),
-- and the keeping sweep no longer keeps their recordings for them.

-- +goose Up
ALTER TABLE delivery_said ADD COLUMN told text NOT NULL DEFAULT '';

GRANT SELECT (made_kind, made_id) ON voice_commands TO taskiem_dispatch;
CREATE POLICY dispatch_photo ON voice_commands FOR SELECT TO taskiem_dispatch USING (state = 'needs_photo');

-- +goose StatementBegin
CREATE FUNCTION taskiem_voice_photo_stale()
RETURNS TABLE (tenant_id uuid, id uuid) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id FROM voice_commands v
  WHERE v.state = 'needs_photo'
    AND NOT EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = v.tenant_id AND o.id = v.made_id
      AND o.status IN ('accepted', 'dispatched', 'on_the_way', 'arrived'))
  ORDER BY v.received_at LIMIT 500
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_voice_photo_stale() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_voice_photo_stale() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_voice_photo_stale() TO taskiem_app;

-- A recording waits while its rider's delivered waits for the photo, and
-- only while the order is still the rider's.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending')
    AND NOT (v.state = 'needs_photo' AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = v.tenant_id AND o.id = v.made_id
      AND o.status IN ('accepted', 'dispatched', 'on_the_way', 'arrived')))
    AND NOT EXISTS (SELECT 1 FROM voice_commands p WHERE p.part_of = v.id
      AND (p.state IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending')
        OR p.state = 'needs_photo' AND EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = p.tenant_id AND o.id = p.made_id
          AND o.status IN ('accepted', 'dispatched', 'on_the_way', 'arrived'))))
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_voice_recordings_due()
RETURNS TABLE (tenant_id uuid, id uuid, audio_path text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT v.tenant_id, v.id, v.audio_path FROM voice_commands v
  WHERE v.audio_path IS NOT NULL AND v.audio_until <= now()
    AND v.state NOT IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending', 'needs_photo')
    AND NOT EXISTS (SELECT 1 FROM voice_commands p WHERE p.part_of = v.id
      AND p.state IN ('unsorted', 'waiting', 'held', 'ready_to_pay', 'received', 'heard', 'sending', 'needs_photo'))
  ORDER BY v.audio_until LIMIT 500
$$;
-- +goose StatementEnd
DROP FUNCTION taskiem_voice_photo_stale();
DROP POLICY dispatch_photo ON voice_commands;
REVOKE SELECT (made_kind, made_id) ON voice_commands FROM taskiem_dispatch;
ALTER TABLE delivery_said DROP COLUMN told;
