-- Your orders, outside the app (docs/spec/invoices-and-money-log.md §6.9):
-- a customer who only uses WhatsApp, Telegram or SMS opens their own
-- sales with one business on a page of the form host, /s/<token>, from a
-- link in the business's receipts and invoices, or from the answer to
-- "my orders".
--
-- orders_links is one link per customer (their phone's personal-data
-- subject) per business, made by the api role the first time one is
-- needed; the business never sees the token, and can turn the link off
-- (off_at) and on again, which makes a new token. The token is sealed
-- under the customer's subject (as an invoice page's is), only its hash
-- is looked up; the address its codes go to (a WhatsApp number, a
-- Telegram chat, a phone for SMS) and the customer's name are sealed under
-- the same subject (a link the business turned off before one was made
-- has neither until a message reaches the customer). face is what the page shows before the code (the
-- customer's first name and initial, the channel, the number's last four
-- digits) and view what it shows after (their sales, worked out by the
-- api role, engine/sales), both sealed under the public host's key.
--
-- The public host reads a link by its token's hash, asks for a code
-- (orders_link_codes: its hash, the code sealed for the api role, who
-- asked as a keyed hash of the client address) and checks one, asks for
-- the view to be worked out again and for a PDF (orders_link_pdfs), all
-- through the narrow functions below; the api role claims codes, views,
-- PDFs and the page's events (orders_link_events: opened, locked) to send
-- them, work them out and write the business's audit log.
--
-- Codes: one a minute per link, five an hour and ten a day; an address
-- asks for five in ten minutes and twenty a day across links. A code
-- works for ten minutes; five wrong codes lock the link for an hour and
-- drop the codes waiting.

-- +goose Up
CREATE TABLE orders_links (
  id                  uuid PRIMARY KEY,
  tenant_id           uuid NOT NULL REFERENCES tenants(id),
  subject             text NOT NULL,
  channel             text CHECK (channel IN ('whatsapp', 'telegram', 'sms')),
  address             jsonb,                          -- sealed under subject; none for a link turned off before any was made
  name                jsonb,                          -- sealed under subject
  token               jsonb NOT NULL,                 -- sealed under subject
  token_hash          bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  face                bytea CHECK (length(face) <= 4096),
  view                bytea CHECK (length(view) <= 8388608),
  view_at             timestamptz,
  view_asked_at       timestamptz,
  view_claimed_until  timestamptz,
  failed_tries        int NOT NULL DEFAULT 0,
  locked_until        timestamptz,
  off_at              timestamptz,
  off_by              text,
  created_by          text NOT NULL,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, subject)
);
CREATE INDEX orders_links_view_asked ON orders_links (view_asked_at) WHERE view_asked_at IS NOT NULL AND off_at IS NULL;

CREATE TABLE orders_link_codes (
  id             uuid PRIMARY KEY,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  link_id        uuid NOT NULL REFERENCES orders_links(id) ON DELETE CASCADE,
  code_hash      bytea NOT NULL CHECK (length(code_hash) = 32),
  payload        bytea NOT NULL CHECK (length(payload) <= 4096),
  asker_hash     bytea CHECK (length(asker_hash) = 32),
  created_at     timestamptz NOT NULL DEFAULT now(),
  expires_at     timestamptz NOT NULL,
  claimed_until  timestamptz,
  sent_at        timestamptz,
  sent_via       text,
  used_at        timestamptz,
  dropped_at     timestamptz
);
CREATE INDEX orders_link_codes_link ON orders_link_codes (link_id, created_at DESC);
CREATE INDEX orders_link_codes_asker ON orders_link_codes (asker_hash, created_at) WHERE asker_hash IS NOT NULL;
CREATE INDEX orders_link_codes_unsent ON orders_link_codes (created_at) WHERE sent_at IS NULL AND dropped_at IS NULL;

CREATE TABLE orders_link_pdfs (
  link_id        uuid NOT NULL REFERENCES orders_links(id) ON DELETE CASCADE,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  what           text NOT NULL CHECK (length(what) <= 160),
  asked_at       timestamptz NOT NULL DEFAULT now(),
  claimed_until  timestamptz,
  made_at        timestamptz,
  failed         boolean NOT NULL DEFAULT false,
  name           text,
  pdf            bytea CHECK (length(pdf) <= 16777216),
  PRIMARY KEY (link_id, what)
);
CREATE INDEX orders_link_pdfs_asked ON orders_link_pdfs (asked_at) WHERE made_at IS NULL AND NOT failed;

CREATE TABLE orders_link_events (
  id             uuid PRIMARY KEY,
  tenant_id      uuid NOT NULL REFERENCES tenants(id),
  link_id        uuid NOT NULL REFERENCES orders_links(id) ON DELETE CASCADE,
  kind           text NOT NULL CHECK (kind IN ('opened', 'locked')),
  at             timestamptz NOT NULL DEFAULT now(),
  claimed_until  timestamptz,
  done_at        timestamptz
);
CREATE INDEX orders_link_events_waiting ON orders_link_events (at) WHERE done_at IS NULL;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['orders_links', 'orders_link_codes', 'orders_link_pdfs', 'orders_link_events'] LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format('CREATE POLICY tenant_isolation ON %I TO taskiem_app USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()))', t);
    EXECUTE format('CREATE POLICY dispatch ON %I TO taskiem_dispatch USING (true) WITH CHECK (true)', t);
  END LOOP;
END
$$;
-- +goose StatementEnd
GRANT SELECT, INSERT, UPDATE ON orders_links TO taskiem_app;
GRANT SELECT, UPDATE ON orders_link_codes TO taskiem_app;
GRANT SELECT, UPDATE, DELETE ON orders_link_pdfs TO taskiem_app;
GRANT SELECT, UPDATE ON orders_link_events TO taskiem_app;
-- What the functions below read and write as taskiem_dispatch: never the
-- sealed token, address or name.
GRANT SELECT (id, tenant_id, token_hash, face, view, view_at, view_asked_at, view_claimed_until, failed_tries, locked_until, off_at),
  UPDATE (view_asked_at, view_claimed_until, failed_tries, locked_until, updated_at) ON orders_links TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, link_id, code_hash, payload, asker_hash, created_at, expires_at, claimed_until, sent_at, used_at, dropped_at),
  INSERT (id, tenant_id, link_id, code_hash, payload, asker_hash, expires_at),
  UPDATE (claimed_until, used_at, dropped_at) ON orders_link_codes TO taskiem_dispatch;
GRANT SELECT (link_id, tenant_id, what, asked_at, claimed_until, made_at, failed, name, pdf),
  INSERT (link_id, tenant_id, what, asked_at), UPDATE (asked_at, claimed_until, made_at, failed, name, pdf), DELETE ON orders_link_pdfs TO taskiem_dispatch;
GRANT SELECT (id, tenant_id, link_id, kind, at, claimed_until, done_at), INSERT (id, tenant_id, link_id, kind),
  UPDATE (claimed_until) ON orders_link_events TO taskiem_dispatch;

-- --- the public host's (taskiem_public) ---

-- A link by its token's hash, an active business's only: whether it is
-- off or locked, its tries, the sealed face and view, and its latest code
-- (when it was asked for, whether one is still waiting to be used).
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_orders_link(p_token_hash bytea)
RETURNS TABLE (link_id uuid, tenant_id uuid, off boolean, locked_until timestamptz, failed_tries int, face bytea, view bytea, view_at timestamptz,
  view_asked_at timestamptz, code_at timestamptz, code_live boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  SELECT l.id, l.tenant_id, l.off_at IS NOT NULL, l.locked_until, l.failed_tries, l.face, l.view, l.view_at, l.view_asked_at,
         (SELECT max(c.created_at) FROM orders_link_codes c WHERE c.link_id = l.id AND c.dropped_at IS NULL),
         EXISTS (SELECT 1 FROM orders_link_codes c WHERE c.link_id = l.id AND c.used_at IS NULL AND c.dropped_at IS NULL AND c.expires_at > now())
    FROM orders_links l
    JOIN tenants t ON t.id = l.tenant_id AND t.status = 'active'
   WHERE l.token_hash = p_token_hash
$$;
-- +goose StatementEnd

-- Asks for a code: ok; or why not: gone (no such link, or an inactive
-- business's), off, locked, wait (one asked in the last minute), link
-- (five this hour or ten today for this link), asker (five in ten minutes
-- or twenty today from this client address). The view is asked for too,
-- so it is ready when the code is.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_orders_link_code_ask(p_token_hash bytea, p_code_hash bytea, p_payload bytea, p_asker bytea)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l record;
BEGIN
  IF length(p_code_hash) <> 32 OR p_payload IS NULL OR length(p_payload) > 4096 OR (p_asker IS NOT NULL AND length(p_asker) <> 32) THEN
    RETURN 'gone';
  END IF;
  SELECT x.id, x.tenant_id, x.off_at, x.locked_until INTO l FROM orders_links x JOIN tenants t ON t.id = x.tenant_id AND t.status = 'active'
   WHERE x.token_hash = p_token_hash FOR UPDATE OF x;
  IF NOT FOUND THEN
    RETURN 'gone';
  END IF;
  IF l.off_at IS NOT NULL THEN
    RETURN 'off';
  END IF;
  IF l.locked_until > now() THEN
    RETURN 'locked';
  END IF;
  IF EXISTS (SELECT 1 FROM orders_link_codes c WHERE c.link_id = l.id AND c.created_at > now() - interval '1 minute') THEN
    RETURN 'wait';
  END IF;
  IF (SELECT count(*) FROM orders_link_codes c WHERE c.link_id = l.id AND c.created_at > now() - interval '1 hour') >= 5
     OR (SELECT count(*) FROM orders_link_codes c WHERE c.link_id = l.id AND c.created_at > now() - interval '1 day') >= 10 THEN
    RETURN 'link';
  END IF;
  IF p_asker IS NOT NULL AND (
       (SELECT count(*) FROM orders_link_codes c WHERE c.asker_hash = p_asker AND c.created_at > now() - interval '10 minutes') >= 5
       OR (SELECT count(*) FROM orders_link_codes c WHERE c.asker_hash = p_asker AND c.created_at > now() - interval '1 day') >= 20) THEN
    RETURN 'asker';
  END IF;
  INSERT INTO orders_link_codes (id, tenant_id, link_id, code_hash, payload, asker_hash, expires_at)
    VALUES (gen_random_uuid(), l.tenant_id, l.id, p_code_hash, p_payload, p_asker, now() + interval '10 minutes');
  UPDATE orders_links SET view_asked_at = now(), updated_at = now() WHERE id = l.id;
  RETURN 'ok';
END
$$;
-- +goose StatementEnd

-- Checks a code: ok (it is used, the tries start again, the page's
-- opening is recorded); expired (no code is waiting: nothing counted);
-- wrong (one more try); locked (the fifth wrong try locks the link for an
-- hour and drops the codes waiting, or it was locked); off; gone.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_orders_link_code_check(p_token_hash bytea, p_code_hash bytea)
RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l record;
  used uuid;
BEGIN
  SELECT x.id, x.tenant_id, x.off_at, x.locked_until, x.failed_tries INTO l FROM orders_links x JOIN tenants t ON t.id = x.tenant_id AND t.status = 'active'
   WHERE x.token_hash = p_token_hash FOR UPDATE OF x;
  IF NOT FOUND THEN
    RETURN 'gone';
  END IF;
  IF l.off_at IS NOT NULL THEN
    RETURN 'off';
  END IF;
  IF l.locked_until > now() THEN
    RETURN 'locked';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM orders_link_codes c WHERE c.link_id = l.id AND c.used_at IS NULL AND c.dropped_at IS NULL AND c.expires_at > now()) THEN
    RETURN 'expired';
  END IF;
  UPDATE orders_link_codes c SET used_at = now()
   WHERE c.id = (SELECT x.id FROM orders_link_codes x WHERE x.link_id = l.id AND x.code_hash = p_code_hash AND x.used_at IS NULL
                   AND x.dropped_at IS NULL AND x.expires_at > now() ORDER BY x.created_at DESC LIMIT 1)
  RETURNING c.id INTO used;
  IF used IS NOT NULL THEN
    UPDATE orders_link_codes c SET dropped_at = now() WHERE c.link_id = l.id AND c.used_at IS NULL AND c.dropped_at IS NULL;
    UPDATE orders_links SET failed_tries = 0, view_asked_at = now(), updated_at = now() WHERE id = l.id;
    INSERT INTO orders_link_events (id, tenant_id, link_id, kind) VALUES (gen_random_uuid(), l.tenant_id, l.id, 'opened');
    RETURN 'ok';
  END IF;
  IF l.failed_tries + 1 >= 5 THEN
    UPDATE orders_links SET failed_tries = 0, locked_until = now() + interval '1 hour', updated_at = now() WHERE id = l.id;
    UPDATE orders_link_codes c SET dropped_at = now() WHERE c.link_id = l.id AND c.used_at IS NULL AND c.dropped_at IS NULL;
    INSERT INTO orders_link_events (id, tenant_id, link_id, kind) VALUES (gen_random_uuid(), l.tenant_id, l.id, 'locked');
    RETURN 'locked';
  END IF;
  UPDATE orders_links SET failed_tries = l.failed_tries + 1, updated_at = now() WHERE id = l.id;
  RETURN 'wrong';
END
$$;
-- +goose StatementEnd

-- Asks for the view to be worked out again (a page opened in a browser
-- that passed the code): at most once in ten seconds; nothing for a link
-- that is off. A lock stops codes only: a browser that passed one before
-- still opens the page.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_orders_link_refresh(p_token_hash bytea)
RETURNS void
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE orders_links l SET view_asked_at = now()
   WHERE l.token_hash = p_token_hash AND l.off_at IS NULL
     AND (l.view_asked_at IS NULL OR l.view_asked_at < now() - interval '10 seconds')
     AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = l.tenant_id AND t.status = 'active')
$$;
-- +goose StatementEnd

-- A PDF of the link's (what: <sale>/<document>): the sealed PDF and its
-- file name when it was made in the last ten minutes, failed when it
-- could not be; otherwise it is asked for (no row: wait). At most 60
-- kept per link.
-- +goose StatementBegin
CREATE FUNCTION taskiem_public_orders_link_pdf(p_token_hash bytea, p_what text)
RETURNS TABLE (pdf bytea, name text, failed boolean)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  l record;
  p record;
BEGIN
  IF p_what IS NULL OR length(p_what) > 160 THEN
    RETURN;
  END IF;
  SELECT x.id, x.tenant_id INTO l FROM orders_links x JOIN tenants t ON t.id = x.tenant_id AND t.status = 'active'
   WHERE x.token_hash = p_token_hash AND x.off_at IS NULL;
  IF NOT FOUND THEN
    RETURN;
  END IF;
  SELECT f.made_at, f.failed, f.asked_at, f.pdf, f.name INTO p FROM orders_link_pdfs f WHERE f.link_id = l.id AND f.what = p_what;
  IF FOUND AND p.failed AND p.asked_at > now() - interval '1 minute' THEN
    RETURN QUERY SELECT NULL::bytea, NULL::text, true;
    RETURN;
  END IF;
  IF FOUND AND p.made_at > now() - interval '10 minutes' AND p.pdf IS NOT NULL THEN
    RETURN QUERY SELECT p.pdf, p.name, false;
    RETURN;
  END IF;
  IF FOUND AND p.made_at IS NULL AND NOT p.failed THEN
    RETURN; -- asked for already
  END IF;
  IF NOT FOUND AND (SELECT count(*) FROM orders_link_pdfs f WHERE f.link_id = l.id) >= 60 THEN
    DELETE FROM orders_link_pdfs f WHERE f.link_id = l.id AND f.what = (SELECT g.what FROM orders_link_pdfs g WHERE g.link_id = l.id ORDER BY g.asked_at LIMIT 1);
  END IF;
  INSERT INTO orders_link_pdfs (link_id, tenant_id, what, asked_at) VALUES (l.id, l.tenant_id, p_what, now())
    ON CONFLICT (link_id, what) DO UPDATE SET asked_at = now(), made_at = NULL, failed = false, pdf = NULL, name = NULL, claimed_until = NULL;
  RETURN;
END
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_public_orders_link(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_public_orders_link_code_ask(bytea, bytea, bytea, bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_public_orders_link_code_check(bytea, bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_public_orders_link_refresh(bytea) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_public_orders_link_pdf(bytea, text) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_public_orders_link(bytea), taskiem_public_orders_link_code_ask(bytea, bytea, bytea, bytea),
  taskiem_public_orders_link_code_check(bytea, bytea), taskiem_public_orders_link_refresh(bytea), taskiem_public_orders_link_pdf(bytea, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_public_orders_link(bytea), taskiem_public_orders_link_code_ask(bytea, bytea, bytea, bytea),
  taskiem_public_orders_link_code_check(bytea, bytea), taskiem_public_orders_link_refresh(bytea), taskiem_public_orders_link_pdf(bytea, text) TO taskiem_public;

-- --- the api role's (taskiem_app): what to do next, across businesses ---

-- Codes to send (ids, the business, the link and the sealed code only),
-- claimed for a minute; a code older than its ten minutes is not sent.
-- +goose StatementBegin
CREATE FUNCTION taskiem_orders_link_codes_claim(p_limit int)
RETURNS TABLE (id uuid, tenant_id uuid, link_id uuid, payload bytea)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE orders_link_codes c SET claimed_until = now() + interval '1 minute'
   WHERE c.id IN (SELECT x.id FROM orders_link_codes x WHERE x.sent_at IS NULL AND x.dropped_at IS NULL AND x.used_at IS NULL AND x.expires_at > now()
                    AND (x.claimed_until IS NULL OR x.claimed_until < now()) ORDER BY x.created_at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING c.id, c.tenant_id, c.link_id, c.payload
$$;
-- +goose StatementEnd

-- Links whose view was asked for since it was last worked out (ids and the
-- business only), claimed for a minute.
-- +goose StatementBegin
CREATE FUNCTION taskiem_orders_link_views_claim(p_limit int)
RETURNS TABLE (id uuid, tenant_id uuid)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE orders_links l SET view_claimed_until = now() + interval '1 minute'
   WHERE l.id IN (SELECT x.id FROM orders_links x WHERE x.view_asked_at IS NOT NULL AND x.off_at IS NULL AND (x.view_at IS NULL OR x.view_at < x.view_asked_at)
                    AND (x.view_claimed_until IS NULL OR x.view_claimed_until < now()) ORDER BY x.view_asked_at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING l.id, l.tenant_id
$$;
-- +goose StatementEnd

-- PDFs asked for (the link, the business and what), claimed for a minute.
-- +goose StatementBegin
CREATE FUNCTION taskiem_orders_link_pdfs_claim(p_limit int)
RETURNS TABLE (link_id uuid, tenant_id uuid, what text)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE orders_link_pdfs f SET claimed_until = now() + interval '1 minute'
   WHERE (f.link_id, f.what) IN (SELECT x.link_id, x.what FROM orders_link_pdfs x WHERE x.made_at IS NULL AND NOT x.failed
                    AND (x.claimed_until IS NULL OR x.claimed_until < now()) ORDER BY x.asked_at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING f.link_id, f.tenant_id, f.what
$$;
-- +goose StatementEnd

-- The page's events to write to the businesses' audit logs (opened,
-- locked), claimed for a minute.
-- +goose StatementBegin
CREATE FUNCTION taskiem_orders_link_events_claim(p_limit int)
RETURNS TABLE (id uuid, tenant_id uuid, link_id uuid, kind text, at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  UPDATE orders_link_events e SET claimed_until = now() + interval '1 minute'
   WHERE e.id IN (SELECT x.id FROM orders_link_events x WHERE x.done_at IS NULL AND (x.claimed_until IS NULL OR x.claimed_until < now())
                    ORDER BY x.at LIMIT p_limit FOR UPDATE SKIP LOCKED)
  RETURNING e.id, e.tenant_id, e.link_id, e.kind, e.at
$$;
-- +goose StatementEnd

-- PDFs older than an hour go (they are made again when asked for).
-- +goose StatementBegin
CREATE FUNCTION taskiem_orders_link_pdfs_sweep()
RETURNS int
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH gone AS (DELETE FROM orders_link_pdfs f WHERE f.asked_at < now() - interval '1 hour' RETURNING 1)
  SELECT count(*)::int FROM gone
$$;
-- +goose StatementEnd

ALTER FUNCTION taskiem_orders_link_codes_claim(int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_orders_link_views_claim(int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_orders_link_pdfs_claim(int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_orders_link_events_claim(int) OWNER TO taskiem_dispatch;
ALTER FUNCTION taskiem_orders_link_pdfs_sweep() OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_orders_link_codes_claim(int), taskiem_orders_link_views_claim(int), taskiem_orders_link_pdfs_claim(int),
  taskiem_orders_link_events_claim(int), taskiem_orders_link_pdfs_sweep() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_orders_link_codes_claim(int), taskiem_orders_link_views_claim(int), taskiem_orders_link_pdfs_claim(int),
  taskiem_orders_link_events_claim(int), taskiem_orders_link_pdfs_sweep() TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_orders_link_pdfs_sweep();
DROP FUNCTION taskiem_orders_link_events_claim(int);
DROP FUNCTION taskiem_orders_link_pdfs_claim(int);
DROP FUNCTION taskiem_orders_link_views_claim(int);
DROP FUNCTION taskiem_orders_link_codes_claim(int);
DROP FUNCTION taskiem_public_orders_link_pdf(bytea, text);
DROP FUNCTION taskiem_public_orders_link_refresh(bytea);
DROP FUNCTION taskiem_public_orders_link_code_check(bytea, bytea);
DROP FUNCTION taskiem_public_orders_link_code_ask(bytea, bytea, bytea, bytea);
DROP FUNCTION taskiem_public_orders_link(bytea);
DROP TABLE orders_link_events;
DROP TABLE orders_link_pdfs;
DROP TABLE orders_link_codes;
DROP TABLE orders_links;
