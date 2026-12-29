-- What Taskiem itself uses and pays for (docs/operator-console.md#costs):
-- calls to AI models, voice notes put into words, texts and WhatsApp
-- templates from its own number, counted a day at a time where they are
-- made, and the prices that staff give. Never whose, nor what was in them.
-- +goose Up
CREATE TABLE platform_usage (
  day         date NOT NULL,                  -- in Lagos
  kind        text NOT NULL CHECK (kind IN ('ai', 'speech', 'sms', 'whatsapp', 'telegram')),
  item        text NOT NULL CHECK (length(item) BETWEEN 1 AND 200),   -- the model, the provider, or the kind of template
  use         text NOT NULL CHECK (use IN ('', 'code')),              -- a sign-in code of Taskiem's
  country     text NOT NULL CHECK (country ~ '^[0-9]{0,3}$'),         -- the calling code
  done        bigint NOT NULL DEFAULT 0,
  failed      bigint NOT NULL DEFAULT 0,
  units       bigint NOT NULL DEFAULT 0,      -- tokens in, seconds, parts of texts, or templates
  output      bigint NOT NULL DEFAULT 0,      -- tokens out
  cache_write bigint NOT NULL DEFAULT 0,
  cache_read  bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (day, kind, item, use, country)
);
ALTER TABLE platform_usage ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform_usage FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON platform_usage TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON platform_usage TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON platform_usage FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON platform_usage TO taskiem_dispatch;

-- What one of them costs from a day on. A part of an AI model's price is for
-- a million tokens, speech is by the minute, a text by the part, a template
-- each; the rate is naira for a dollar.
CREATE TABLE platform_prices (
  kind     text NOT NULL CHECK (kind IN ('rate', 'ai', 'speech', 'sms', 'whatsapp')),
  item     text NOT NULL CHECK (length(item) BETWEEN 1 AND 200),
  country  text NOT NULL DEFAULT '' CHECK (country ~ '^[0-9]{0,3}$'),  -- '': any
  part     text NOT NULL CHECK (part IN ('unit', 'input', 'output', 'cache_write', 'cache_read')),
  from_day date NOT NULL,
  currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
  price    numeric(16, 6) NOT NULL CHECK (price >= 0),
  set_by   text NOT NULL,
  set_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (kind, item, country, part, from_day),
  CHECK ((kind = 'ai') = (part <> 'unit')),
  CHECK (kind <> 'rate' OR (item = 'USD' AND currency = 'NGN' AND price > 0))
);
ALTER TABLE platform_prices ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform_prices FORCE ROW LEVEL SECURITY;
CREATE POLICY no_direct_access ON platform_prices TO taskiem_app USING (false) WITH CHECK (false);
CREATE POLICY dispatch ON platform_prices TO taskiem_dispatch USING (true) WITH CHECK (true);
REVOKE ALL ON platform_prices FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON platform_prices TO taskiem_dispatch;

-- What was used before today, as far as it was written down: AI calls, and
-- texts from businesses to their customers.
ALTER TABLE ai_interactions NO FORCE ROW LEVEL SECURITY;
ALTER TABLE platform_messages NO FORCE ROW LEVEL SECURITY;
ALTER TABLE platform_usage NO FORCE ROW LEVEL SECURITY;
INSERT INTO platform_usage (day, kind, item, use, country, done, failed, units, output, cache_write, cache_read)
  SELECT (created_at AT TIME ZONE 'Africa/Lagos')::date, 'ai', left(provider || '/' || model, 200), '', '',
         count(*) FILTER (WHERE outcome <> 'error'), count(*) FILTER (WHERE outcome = 'error'),
         sum(input_tokens), sum(output_tokens), sum(cache_creation_tokens), sum(cache_read_tokens)
    FROM ai_interactions GROUP BY 1, 3;
INSERT INTO platform_usage (day, kind, item, use, country, done, units)
  SELECT (finished_at AT TIME ZONE 'Africa/Lagos')::date, 'sms', provider, '', '', count(*), sum(COALESCE(segments, 1))
    FROM platform_messages WHERE channel = 'sms' AND status = 'sent' AND finished_at IS NOT NULL AND provider <> '' GROUP BY 1, 3;
ALTER TABLE platform_usage FORCE ROW LEVEL SECURITY;
ALTER TABLE platform_messages FORCE ROW LEVEL SECURITY;
ALTER TABLE ai_interactions FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
CREATE FUNCTION taskiem_used(p_kind text, p_item text, p_use text, p_country text, p_done bigint, p_failed bigint, p_units bigint, p_output bigint, p_cache_write bigint, p_cache_read bigint)
RETURNS void LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO platform_usage AS u (day, kind, item, use, country, done, failed, units, output, cache_write, cache_read)
    VALUES ((now() AT TIME ZONE 'Africa/Lagos')::date, p_kind, left(p_item, 200), p_use, p_country, p_done, p_failed, p_units, p_output, p_cache_write, p_cache_read)
  ON CONFLICT (day, kind, item, use, country) DO UPDATE SET done = u.done + EXCLUDED.done, failed = u.failed + EXCLUDED.failed, units = u.units + EXCLUDED.units,
    output = u.output + EXCLUDED.output, cache_write = u.cache_write + EXCLUDED.cache_write, cache_read = u.cache_read + EXCLUDED.cache_read
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_usage(p_from date)
RETURNS TABLE (day date, kind text, item text, use text, country text, done bigint, failed bigint, units bigint, output bigint, cache_write bigint, cache_read bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT u.day, u.kind, u.item, u.use, u.country, u.done, u.failed, u.units, u.output, u.cache_write, u.cache_read
                 FROM platform_usage u WHERE u.day >= p_from ORDER BY u.day, u.kind, u.item, u.use, u.country;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_prices()
RETURNS TABLE (kind text, item text, country text, part text, from_day date, currency text, price float8, set_by text, set_at timestamptz)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY SELECT p.kind, p.item, p.country, p.part, p.from_day, p.currency, p.price::float8, p.set_by, p.set_at
                 FROM platform_prices p ORDER BY p.kind, p.item, p.country, p.from_day DESC, p.part;
END $$;
-- +goose StatementEnd

-- One thing's price from a day on, in place of what was said for that day;
-- with no prices, that day's is taken away. How many there were.
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_price_set(p_kind text, p_item text, p_country text, p_from date, p_currency text, p_prices jsonb, p_by text)
RETURNS int LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE v int;
BEGIN
  PERFORM taskiem_platform_check();
  DELETE FROM platform_prices WHERE kind = p_kind AND item = p_item AND country = p_country AND from_day = p_from;
  GET DIAGNOSTICS v = ROW_COUNT;
  INSERT INTO platform_prices (kind, item, country, part, from_day, currency, price, set_by)
    SELECT p_kind, p_item, p_country, e.key, p_from, p_currency, e.value::numeric, p_by FROM jsonb_each_text(p_prices) e;
  RETURN v;
END $$;
-- +goose StatementEnd

-- Which businesses used AI from one day to before another, for what, and by
-- which model. A person's own space has no name here.
CREATE INDEX ai_interactions_at ON ai_interactions (created_at);
CREATE POLICY dispatch_read ON ai_interactions FOR SELECT TO taskiem_dispatch USING (true);
GRANT SELECT (tenant_id, kind, provider, model, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, created_at) ON ai_interactions TO taskiem_dispatch;
-- +goose StatementBegin
CREATE FUNCTION taskiem_ops_ai_use(p_from date, p_to date)
RETURNS TABLE (tenant_id uuid, business text, kind text, item text, calls bigint, input bigint, output bigint, cache_write bigint, cache_read bigint)
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
  PERFORM taskiem_platform_check();
  RETURN QUERY
    SELECT i.tenant_id, CASE WHEN t.kind <> 'personal' THEN t.name END, i.kind, left(i.provider || '/' || i.model, 200), count(*),
           sum(i.input_tokens)::bigint, sum(i.output_tokens)::bigint, sum(i.cache_creation_tokens)::bigint, sum(i.cache_read_tokens)::bigint
      FROM ai_interactions i JOIN tenants t ON t.id = i.tenant_id
     WHERE i.created_at >= p_from::timestamp AT TIME ZONE 'Africa/Lagos' AND i.created_at < p_to::timestamp AT TIME ZONE 'Africa/Lagos'
     GROUP BY i.tenant_id, t.kind, t.name, i.kind, 4;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE f text;
BEGIN
  FOREACH f IN ARRAY ARRAY['taskiem_used(text, text, text, text, bigint, bigint, bigint, bigint, bigint, bigint)', 'taskiem_ops_usage(date)', 'taskiem_ops_prices()',
    'taskiem_ops_price_set(text, text, text, date, text, jsonb, text)', 'taskiem_ops_ai_use(date, date)'] LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO taskiem_dispatch', f);
    EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO taskiem_app', f);
  END LOOP;
END $$;
-- +goose StatementEnd
-- A family page's question by voice is put into words on the public host.
GRANT EXECUTE ON FUNCTION taskiem_used(text, text, text, text, bigint, bigint, bigint, bigint, bigint, bigint) TO taskiem_public;

-- +goose Down
DROP FUNCTION taskiem_ops_ai_use(date, date);
REVOKE SELECT (tenant_id, kind, provider, model, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, created_at) ON ai_interactions FROM taskiem_dispatch;
DROP POLICY dispatch_read ON ai_interactions;
DROP INDEX ai_interactions_at;
DROP FUNCTION taskiem_ops_price_set(text, text, text, date, text, jsonb, text);
DROP FUNCTION taskiem_ops_prices();
DROP FUNCTION taskiem_ops_usage(date);
DROP FUNCTION taskiem_used(text, text, text, text, bigint, bigint, bigint, bigint, bigint, bigint);
DROP TABLE platform_prices;
DROP TABLE platform_usage;
