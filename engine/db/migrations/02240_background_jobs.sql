-- Every background job is watched (docs/runbooks/background-jobs.md), as
-- those that move or count money were (01880): when each last finished a
-- round, and now also how many businesses' work failed in one, which stops
-- nothing. A job switched off on purpose is said so in the console, until
-- it runs again. And who works each queue.
-- +goose Up
ALTER TABLE money_jobs RENAME TO background_jobs;
ALTER TABLE background_jobs RENAME CONSTRAINT money_jobs_pkey TO background_jobs_pkey;
ALTER TABLE background_jobs
  ADD COLUMN some_failed int NOT NULL DEFAULT 0 CHECK (some_failed >= 0), -- in the last round in which any did
  ADD COLUMN some_error  text,
  ADD COLUMN some_at     timestamptz,
  ADD COLUMN off_at      timestamptz,
  ADD COLUMN off_by      text,
  ADD COLUMN off_why     text CHECK (length(off_why) <= 1000),
  ADD CHECK ((off_at IS NULL) = (off_by IS NULL) AND (off_at IS NULL) = (off_why IS NULL));

DROP FUNCTION taskiem_ops_money_jobs();
DROP FUNCTION taskiem_money_job_beat(text, boolean, text);

-- A job began (p_began: known from now on, if it was not), finished a
-- round, in which the work of p_some businesses failed, or could not finish
-- it (p_error, with p_some null). Whatever it says, it runs: it is no
-- longer switched off, and its time to be late starts now.
-- +goose StatementBegin
CREATE FUNCTION taskiem_job_beat(p_job text, p_began boolean, p_some int, p_error text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO background_jobs AS j (job, last_error, error_at, some_failed, some_error, some_at)
    VALUES (p_job, CASE WHEN p_some IS NULL THEN p_error END, CASE WHEN p_some IS NULL AND p_error IS NOT NULL THEN now() END,
            COALESCE(p_some, 0), CASE WHEN p_some > 0 THEN p_error END, CASE WHEN p_some > 0 THEN now() END)
  ON CONFLICT (job) DO UPDATE SET
    last_ok_at  = CASE WHEN j.off_at IS NOT NULL OR (NOT p_began AND EXCLUDED.error_at IS NULL) THEN now() ELSE j.last_ok_at END,
    last_error  = COALESCE(EXCLUDED.last_error, j.last_error),
    error_at    = COALESCE(EXCLUDED.error_at, j.error_at),
    some_failed = CASE WHEN EXCLUDED.some_at IS NOT NULL THEN EXCLUDED.some_failed ELSE j.some_failed END,
    some_error  = CASE WHEN EXCLUDED.some_at IS NOT NULL THEN EXCLUDED.some_error ELSE j.some_error END,
    some_at     = COALESCE(EXCLUDED.some_at, j.some_at),
    off_at = NULL, off_by = NULL, off_why = NULL
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_jobs()
RETURNS TABLE (job text, last_ok_at timestamptz, idle_seconds float8, last_error text, some_failed int, some_error text, some_at timestamptz,
               off_at timestamptz, off_by text, off_why text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT j.job, j.last_ok_at, GREATEST(extract(epoch FROM now() - j.last_ok_at), 0)::float8,
         CASE WHEN j.error_at > j.last_ok_at THEN j.last_error END,
         -- What failed a day ago and not since is over.
         CASE WHEN j.some_at > now() - interval '1 day' THEN j.some_failed ELSE 0 END,
         CASE WHEN j.some_at > now() - interval '1 day' THEN j.some_error END,
         CASE WHEN j.some_at > now() - interval '1 day' THEN j.some_at END,
         j.off_at, j.off_by, j.off_why
    FROM background_jobs j ORDER BY j.job
$$;
-- +goose StatementEnd

-- Staff say that a job was switched off on purpose: one that finished no
-- round for p_late. True when it was marked.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_job_off(p_job text, p_late interval, p_by text, p_why text)
RETURNS boolean LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  UPDATE background_jobs j SET off_at = now(), off_by = p_by, off_why = p_why
   WHERE j.job = p_job AND j.off_at IS NULL AND j.last_ok_at <= now() - p_late;
  RETURN FOUND;
END $$;
-- +goose StatementEnd

-- Each queue of each worker pool: what waits and what is worked on, how
-- long the oldest has waited, and the workers seen in the last two minutes
-- (each reports every 30 seconds). Counts only. A queue nobody works and
-- nothing waits in is there while a worker was seen in the last day.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_queues()
RETURNS TABLE (pool text, queue text, workers int, seen_at timestamptz, ready bigint, leased bigint, oldest_seconds float8)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH w AS (
    SELECT p.pool, p.queue, (count(*) FILTER (WHERE p.seen_at > now() - interval '2 minutes'))::int AS workers, max(p.seen_at) AS seen_at
      FROM worker_pool_workers p WHERE p.seen_at > now() - interval '1 day' GROUP BY 1, 2)
  SELECT COALESCE(w.pool, s.pool), COALESCE(w.queue, s.queue), COALESCE(w.workers, 0), w.seen_at,
         COALESCE(s.ready, 0), COALESCE(s.leased, 0), COALESCE(s.oldest_ready_seconds, 0)::float8
    FROM w FULL JOIN taskiem_pool_stats() s ON s.pool = w.pool AND s.queue = w.queue
   ORDER BY 1, 2
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_job_beat(text, boolean, int, text)', 'taskiem_ops_jobs()',
    'taskiem_ops_job_off(text, interval, text, text)', 'taskiem_ops_queues()'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION taskiem_ops_queues();
DROP FUNCTION taskiem_ops_job_off(text, interval, text, text);
DROP FUNCTION taskiem_ops_jobs();
DROP FUNCTION taskiem_job_beat(text, boolean, int, text);
ALTER TABLE background_jobs DROP COLUMN some_failed, DROP COLUMN some_error, DROP COLUMN some_at, DROP COLUMN off_at, DROP COLUMN off_by, DROP COLUMN off_why;
ALTER TABLE background_jobs RENAME CONSTRAINT background_jobs_pkey TO money_jobs_pkey;
ALTER TABLE background_jobs RENAME TO money_jobs;
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_job_beat(p_job text, p_began boolean, p_error text)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO money_jobs AS j (job, last_error, error_at) VALUES (p_job, p_error, CASE WHEN p_error IS NOT NULL THEN now() END)
  ON CONFLICT (job) DO UPDATE SET
    last_ok_at = CASE WHEN p_began OR p_error IS NOT NULL THEN j.last_ok_at ELSE now() END,
    last_error = COALESCE(p_error, j.last_error),
    error_at   = COALESCE(EXCLUDED.error_at, j.error_at)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_money_jobs()
RETURNS TABLE (job text, idle_seconds float8, last_error text, error_at timestamptz)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT j.job, GREATEST(extract(epoch FROM now() - j.last_ok_at), 0)::float8,
         CASE WHEN j.error_at > j.last_ok_at THEN j.last_error END, CASE WHEN j.error_at > j.last_ok_at THEN j.error_at END
    FROM money_jobs j ORDER BY j.job
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_money_job_beat(text, boolean, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_money_job_beat(text, boolean, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_money_job_beat(text, boolean, text) TO taskiem_app;
ALTER FUNCTION taskiem_ops_money_jobs() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_ops_money_jobs() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_ops_money_jobs() TO taskiem_app;
