-- Invoices are numbered by the year in Lagos, as they are dated: one issued
-- between midnight and 1am on 1 January had the year before in its number.
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_next_invoice_number(p_prefix text, p_at timestamptz)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_year int := extract(year FROM p_at AT TIME ZONE 'Africa/Lagos')::int;
  v_n bigint;
BEGIN
  IF p_prefix !~ '^[A-Z][A-Z0-9]{1,9}$' THEN
    RAISE EXCEPTION 'invoice prefix %: 2-10 capital letters or digits', p_prefix USING ERRCODE = '22023';
  END IF;
  INSERT INTO billing_invoice_counters (year, last) VALUES (v_year, 1)
    ON CONFLICT (year) DO UPDATE SET last = billing_invoice_counters.last + 1
    RETURNING last INTO v_n;
  RETURN p_prefix || '-' || v_year || '-' || lpad(v_n::text, 6, '0');
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION taskiem_next_invoice_number(p_prefix text, p_at timestamptz)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  v_year int := extract(year FROM p_at AT TIME ZONE 'UTC')::int;
  v_n bigint;
BEGIN
  IF p_prefix !~ '^[A-Z][A-Z0-9]{1,9}$' THEN
    RAISE EXCEPTION 'invoice prefix %: 2-10 capital letters or digits', p_prefix USING ERRCODE = '22023';
  END IF;
  INSERT INTO billing_invoice_counters (year, last) VALUES (v_year, 1)
    ON CONFLICT (year) DO UPDATE SET last = billing_invoice_counters.last + 1
    RETURNING last INTO v_n;
  RETURN p_prefix || '-' || v_year || '-' || lpad(v_n::text, 6, '0');
END
$$;
-- +goose StatementEnd
