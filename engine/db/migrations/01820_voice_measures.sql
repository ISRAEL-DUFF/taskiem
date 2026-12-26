-- Voice VT11 (docs/spec/voice.md §50): how long a voice command takes, in
-- parts, and how it does in real use, as numbers only.
--
-- came_to: what the first reading came to, kept when the command goes on
-- (a question answered ends recorded: it was still asked). put_right: the
-- person changed it, by hand or by saying so. The times are in
-- milliseconds: sent (end of speaking to kept by Taskiem) and shown (end of
-- speaking to its line on the screen) as the app measured them on its own
-- clock, only when it went at the first try with the person still there;
-- wait (for the ones said before it), heard (the speech service) and read
-- (what the words mean) as the server did.
--
-- Across businesses, the operator console sees counts and middles, by the
-- area of the action and the language: never a word, a name, a figure or
-- whose they are.

-- +goose Up
ALTER TABLE voice_commands
  ADD COLUMN came_to   text CHECK (came_to IN ('recorded', 'to_check', 'answered', 'note', 'asked', 'not_heard', 'not_read')),
  ADD COLUMN put_right boolean NOT NULL DEFAULT false,
  ADD COLUMN sent_ms   int CHECK (sent_ms BETWEEN 0 AND 600000),
  ADD COLUMN wait_ms   int CHECK (wait_ms BETWEEN 0 AND 600000),
  ADD COLUMN heard_ms  int CHECK (heard_ms BETWEEN 0 AND 600000),
  ADD COLUMN read_ms   int CHECK (read_ms BETWEEN 0 AND 600000),
  ADD COLUMN shown_ms  int CHECK (shown_ms BETWEEN 0 AND 600000);
CREATE INDEX voice_commands_measured ON voice_commands (received_at) WHERE came_to IS NOT NULL;

GRANT SELECT (channel, language, action, came_to, put_right, sent_ms, wait_ms, heard_ms, read_ms, shown_ms)
  ON voice_commands TO taskiem_dispatch;
CREATE POLICY dispatch_measures ON voice_commands FOR SELECT TO taskiem_dispatch
  USING (came_to IS NOT NULL AND received_at > now() - interval '91 days');

-- +goose StatementBegin
CREATE FUNCTION taskiem_voice_use(p_days int)
RETURNS TABLE (area text, language text, came_to text, said bigint, undone bigint, put_right bigint)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT split_part(coalesce(v.action, ''), '.', 1), coalesce(v.language, ''), v.came_to, count(*),
         count(*) FILTER (WHERE v.state = 'undone' AND NOT v.put_right), count(*) FILTER (WHERE v.put_right)
  FROM voice_commands v
  WHERE v.came_to IS NOT NULL AND v.received_at > now() - make_interval(days => least(greatest(p_days, 1), 90))
  GROUP BY 1, 2, 3
$$;
-- A row for everything said (all), for what was said in 10 seconds or less
-- in the apps (short: what the target is about), and for each place. A
-- slowest in 20 needs 20.
CREATE FUNCTION taskiem_voice_speed(p_days int)
RETURNS TABLE (place text, businesses bigint, people bigint, said bigint, timed bigint,
  total_mid int, total_slow int, sent_mid int, sent_slow int, wait_mid int, wait_slow int,
  heard_mid int, heard_slow int, read_mid int, read_slow int, show_mid int, show_slow int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH v AS (
    SELECT c.tenant_id, c.user_id, c.shown_ms, c.sent_ms, c.wait_ms, c.heard_ms, c.read_ms,
           greatest(0, c.shown_ms - c.sent_ms - coalesce(c.wait_ms, 0) - coalesce(c.heard_ms, 0) - coalesce(c.read_ms, 0)) AS show_ms,
           ARRAY['all', CASE WHEN c.channel IN ('app', 'web') THEN c.channel ELSE 'chat' END,
                 CASE WHEN c.channel IN ('app', 'web') AND c.seconds <= 10 THEN 'short' END] AS places
    FROM voice_commands c
    WHERE c.came_to IS NOT NULL AND c.part_of IS NULL
      AND c.received_at > now() - make_interval(days => least(greatest(p_days, 1), 90))
  )
  SELECT p.place, count(DISTINCT v.tenant_id), count(DISTINCT v.user_id), count(*), count(v.shown_ms),
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.shown_ms),
    CASE WHEN count(v.shown_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.shown_ms) END,
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.sent_ms),
    CASE WHEN count(v.sent_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.sent_ms) END,
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.wait_ms),
    CASE WHEN count(v.wait_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.wait_ms) END,
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.heard_ms),
    CASE WHEN count(v.heard_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.heard_ms) END,
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.read_ms),
    CASE WHEN count(v.read_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.read_ms) END,
    percentile_disc(0.5) WITHIN GROUP (ORDER BY v.show_ms),
    CASE WHEN count(v.show_ms) >= 20 THEN percentile_disc(0.95) WITHIN GROUP (ORDER BY v.show_ms) END
  FROM v CROSS JOIN LATERAL unnest(v.places) AS p(place)
  WHERE p.place IS NOT NULL
  GROUP BY p.place
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_voice_use(int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_voice_speed(int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_voice_use(int) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION taskiem_voice_speed(int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_voice_use(int) TO taskiem_app;
GRANT EXECUTE ON FUNCTION taskiem_voice_speed(int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_voice_speed(int);
DROP FUNCTION taskiem_voice_use(int);
DROP POLICY dispatch_measures ON voice_commands;
REVOKE SELECT (channel, language, action) ON voice_commands FROM taskiem_dispatch;
DROP INDEX voice_commands_measured;
ALTER TABLE voice_commands DROP COLUMN shown_ms, DROP COLUMN read_ms, DROP COLUMN heard_ms, DROP COLUMN wait_ms, DROP COLUMN sent_ms, DROP COLUMN put_right, DROP COLUMN came_to;
