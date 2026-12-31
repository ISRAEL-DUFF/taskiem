-- One document changing alone asks people again: asked means asked for both
-- versions in force. As it was, a person who had answered for the terms was
-- counted as asked for a new privacy notice, and never was.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_terms_state(p_user uuid, p_terms text, p_privacy text)
RETURNS TABLE (accepted boolean, asked boolean) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FILTER (WHERE a.accepted_at IS NOT NULL) = 2, count(*) = 2
    FROM terms_acceptances a
   WHERE a.user_id = p_user AND ((a.document = 'terms' AND a.version = p_terms) OR (a.document = 'privacy' AND a.version = p_privacy))
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_terms_state(p_user uuid, p_terms text, p_privacy text)
RETURNS TABLE (accepted boolean, asked boolean) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT count(*) FILTER (WHERE a.accepted_at IS NOT NULL) = 2, count(*) > 0
    FROM terms_acceptances a
   WHERE a.user_id = p_user AND ((a.document = 'terms' AND a.version = p_terms) OR (a.document = 'privacy' AND a.version = p_privacy))
$$;
-- +goose StatementEnd
