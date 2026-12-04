-- Results R8, from its review: a past term stays read-only, but for
-- whether it ends its session (ends_session, 00890), which a school may
-- mark after the term (a session of two terms, or a fourth).

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_school_term_guard() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    IF OLD.started_at IS NOT NULL THEN
      RAISE EXCEPTION 'term % has started and cannot be deleted', OLD.name USING ERRCODE = '23514';
    END IF;
    RETURN OLD;
  END IF;
  IF OLD.started_at IS NOT NULL AND NOT OLD.current
     AND (to_jsonb(NEW) - 'ends_session') IS DISTINCT FROM (to_jsonb(OLD) - 'ends_session') THEN
    RAISE EXCEPTION 'term % is past and read-only', OLD.name USING ERRCODE = '23514';
  END IF;
  IF OLD.started_at IS NOT NULL AND NEW.started_at IS DISTINCT FROM OLD.started_at THEN
    RAISE EXCEPTION 'term % has started', OLD.name USING ERRCODE = '23514';
  END IF;
  IF NEW.session_id IS DISTINCT FROM OLD.session_id THEN
    RAISE EXCEPTION 'a term stays in its session' USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_school_term_guard() RETURNS trigger
LANGUAGE plpgsql SET search_path = public, pg_temp AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    IF OLD.started_at IS NOT NULL THEN
      RAISE EXCEPTION 'term % has started and cannot be deleted', OLD.name USING ERRCODE = '23514';
    END IF;
    RETURN OLD;
  END IF;
  IF OLD.started_at IS NOT NULL AND NOT OLD.current THEN
    RAISE EXCEPTION 'term % is past and read-only', OLD.name USING ERRCODE = '23514';
  END IF;
  IF OLD.started_at IS NOT NULL AND NEW.started_at IS DISTINCT FROM OLD.started_at THEN
    RAISE EXCEPTION 'term % has started', OLD.name USING ERRCODE = '23514';
  END IF;
  IF NEW.session_id IS DISTINCT FROM OLD.session_id THEN
    RAISE EXCEPTION 'a term stays in its session' USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
