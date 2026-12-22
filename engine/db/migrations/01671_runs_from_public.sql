-- How a run was started, for what it may spend. A run started by someone
-- who is not one of the business's people and proved nothing (a
-- customer starting a customers' tool, a public form, a storefront
-- action, a webhook with no proof) is from the public. Its ai steps are
-- held to the business's daily ceiling for its customers
-- (customer_ai_daily_tokens, 01640) as well as to the month: such a run
-- costs its starter nothing, and the business pays for the model.
--
--   runs.from_public: set when the run starts and never changed. A run a
--     subflow step starts, and one that continues a failed run, take
--     their parent's.
--
-- customer_ai_daily_tokens, 0 or unset: the platform default, as 01640
-- says. The server read 0 as no limit; it now reads it as the default,
-- so no value takes the ceiling away. A business that needs more is
-- given a larger number.
-- +goose Up
ALTER TABLE runs ADD COLUMN from_public boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE runs DROP COLUMN from_public;
