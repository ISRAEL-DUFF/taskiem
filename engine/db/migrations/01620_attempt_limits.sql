-- +goose Up
-- Attempt limits that every server shares. The limits on sign-in tries,
-- code guesses and messages that cost money were token buckets held in
-- each server's memory: with several servers each gave its own allowance,
-- and a restart gave it afresh. A bucket is now one row here, read and
-- written by every server.
--
-- A bucket is kept as the time it is full again (free_at). A row whose
-- time has passed says the same as no row, so old rows are pruned. The
-- key is a digest: no address, email or number is kept.
CREATE TABLE attempt_limits (
  key_hash  bytea PRIMARY KEY CHECK (length(key_hash) = 32),
  free_at   timestamptz NOT NULL
);
CREATE INDEX ON attempt_limits (free_at);
ALTER TABLE attempt_limits ENABLE ROW LEVEL SECURITY;
ALTER TABLE attempt_limits FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON attempt_limits TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON attempt_limits TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON attempt_limits FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON attempt_limits TO taskiem_dispatch;

-- Takes one attempt from a key's bucket: one every p_every_ms, up to
-- p_burst at once. Answers whether there was one to take. One statement
-- by the key; now and then it also prunes a few hundred spent rows.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_attempt_take(p_key_hash bytea, p_every_ms bigint, p_burst int)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_now   timestamptz := clock_timestamp();
  v_every interval;
  v_ok    boolean;
BEGIN
  -- A bucket takes at most a week to fill, so no row outlives a week.
  IF p_every_ms < 1 OR p_burst < 1 OR p_every_ms::numeric * p_burst > 604800000 THEN
    RAISE EXCEPTION 'an attempt limit of one every % ms, % at once, is out of range', p_every_ms, p_burst;
  END IF;
  v_every := make_interval(secs => p_every_ms / 1000.0);
  IF random() < 0.01 THEN
    DELETE FROM attempt_limits a WHERE a.key_hash IN (
      SELECT o.key_hash FROM attempt_limits o WHERE o.free_at < v_now ORDER BY o.free_at LIMIT 500 FOR UPDATE SKIP LOCKED);
  END IF;
  INSERT INTO attempt_limits AS a (key_hash, free_at) VALUES (p_key_hash, v_now + v_every)
  ON CONFLICT (key_hash) DO UPDATE SET free_at = greatest(a.free_at, v_now) + v_every
    WHERE greatest(a.free_at, v_now) - v_now <= v_every * (p_burst - 1)
  RETURNING true INTO v_ok;
  RETURN coalesce(v_ok, false);
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_attempt_take(bytea, bigint, int) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_attempt_take(bytea, bigint, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_attempt_take(bytea, bigint, int) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_attempt_take(bytea, bigint, int);
DROP TABLE attempt_limits;
