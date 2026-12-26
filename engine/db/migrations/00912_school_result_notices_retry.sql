-- Results R7, from its review: a family nobody could reach when a result
-- was published (no guardian with a phone, or messages over the school's
-- allowance) is tried again by the hourly check once one can be reached,
-- up to three times, a day apart.

-- +goose Up
ALTER TABLE school_result_notices ADD COLUMN tries int NOT NULL DEFAULT 0, ADD COLUMN retried_at timestamptz;

-- +goose Down
ALTER TABLE school_result_notices DROP COLUMN tries, DROP COLUMN retried_at;
