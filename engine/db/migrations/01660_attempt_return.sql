-- +goose Up
-- Gives one attempt back to a key's shared bucket (01620). A limit that
-- must refuse before a secret is compared takes its attempt first, so
-- every server counts it, and gives it back when the secret was right:
-- only wrong tries are kept. p_every_ms is the bucket's pace, as it was
-- taken with. A bucket with no row is full already, and stays so.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_attempt_return(p_key_hash bytea, p_every_ms bigint)
RETURNS void LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  IF p_every_ms < 1 OR p_every_ms > 604800000 THEN
    RAISE EXCEPTION 'an attempt limit of one every % ms is out of range', p_every_ms;
  END IF;
  UPDATE attempt_limits SET free_at = free_at - make_interval(secs => p_every_ms / 1000.0) WHERE key_hash = p_key_hash;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_attempt_return(bytea, bigint) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_attempt_return(bytea, bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_attempt_return(bytea, bigint) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_attempt_return(bytea, bigint);
