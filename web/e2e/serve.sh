#!/usr/bin/env bash
# Starts Taskiem for the browser tests: a fresh database, the real binary,
# every role, serving the built web app. Needs TASKIEM_TEST_DATABASE_URL (a
# superuser DSN) and psql.
set -euo pipefail
: "${TASKIEM_TEST_DATABASE_URL:?set TASKIEM_TEST_DATABASE_URL to a superuser DSN}"
root=$(cd "$(dirname "$0")/../.." && pwd)
db=taskiem_e2e
psql "$TASKIEM_TEST_DATABASE_URL" -v ON_ERROR_STOP=1 -qc "DROP DATABASE IF EXISTS $db WITH (FORCE)" -c "CREATE DATABASE $db"
dsn=$(printf '%s' "$TASKIEM_TEST_DATABASE_URL" | sed -E "s#/[^/?]*(\?.*)?\$#/$db\1#")
cd "$root"
# -tags e2e builds in the test-only commands (the demo school below), into
# a binary of its own so that bin/taskiem stays what make build made.
taskiem=bin/taskiem-e2e
# CI builds it once for all the shards (.github/workflows/ci.yml, web-build).
if [ -z "${TASKIEM_E2E_PREBUILT:-}" ] || [ ! -x "$taskiem" ]; then
  go build -tags e2e -o "$taskiem" ./cmd/taskiem
fi
export TASKIEM_DATABASE_URL="$dsn"
export TASKIEM_LOCAL_KMS_KEY=MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=
# Chat push (docs/spec/chat-push.md): a key pair, so the notifications switch shows.
# The browsers' own push service is not reached: the tests stand in for it.
eval "$("$taskiem" push keys --subject mailto:e2e@taskiem.test | grep '^TASKIEM_VAPID' | sed 's/^/export /')"
"$taskiem" migrate >/dev/null
TASKIEM_BOOTSTRAP_PASSWORD='correct horse battery' "$taskiem" bootstrap --tenant "E2E" --email owner@e2e.test --name Owner >/dev/null
# The E2E tenant is also a partner (embed.spec.ts embeds the builder).
tenant=$(psql "$dsn" -tAc "SELECT id FROM tenants WHERE name = 'E2E'")
"$taskiem" tenants partner "$tenant" --capabilities white_label,custom_domains >/dev/null
# It builds by hand: the technical parts are shown (no-technical-steps N0-5).
psql "$dsn" -qc "UPDATE tenants SET advanced = true WHERE id = '$tenant'"
# It has the Schools area on (schools.spec.ts, accessibility.spec.ts).
psql "$dsn" -qc "INSERT INTO school_settings (tenant_id, enabled, updated_by) VALUES ('$tenant', true, 'e2e')"
# And the E-commerce area, so its pages are checked (accessibility.spec.ts).
psql "$dsn" -qc "INSERT INTO business_areas (tenant_id, area, enabled, updated_by) VALUES ('$tenant', 'ecommerce', true, 'e2e') ON CONFLICT (tenant_id, area) DO UPDATE SET enabled = true"
# It also publishes a connector in the public catalogue (catalogue.spec.ts).
bash "$root/web/e2e/seed-catalogue.sh" "$dsn" "$tenant" "$root/$taskiem"
# A table Taskiem keeps, as the money log makes it (tables.spec.ts): its
# record only, as the superuser may write it; no Xenibase serves its rows.
psql "$dsn" -v ON_ERROR_STOP=1 -q \
  -c "INSERT INTO data_tables (id, tenant_id, name, title, created_by, kept_by) VALUES ('0192e2e0-0000-7000-8000-000000000001', '$tenant', 'money_log', 'Money log', 'taskiem:money_log', 'money_log')" \
  -c "INSERT INTO data_table_columns (tenant_id, table_id, name, type, required, position) VALUES ('$tenant', '0192e2e0-0000-7000-8000-000000000001', 'entry_id', 'text', true, 0), ('$tenant', '0192e2e0-0000-7000-8000-000000000001', 'amount_kobo', 'integer', false, 1)"
# An operator for ops.spec.ts: on the reviewer list, with a one-time link
# to enrol a passkey (bin/ is not committed).
TASKIEM_PUBLIC_URL=http://localhost:18080 "$taskiem" operators add ops@taskiem.test --name Ops | grep -o 'http://.*/ops/enrol#.*' >"$root/bin/e2e-ops-enrol.txt"
"$taskiem" catalogue reviewers add ops@taskiem.test >/dev/null
# Two moderators for ops-people.spec.ts: a lawful request is approved by a
# second operator, never the one who recorded it.
for m in mod1 mod2; do
  TASKIEM_PUBLIC_URL=http://localhost:18080 "$taskiem" operators add "$m@taskiem.test" --role owner --name "$m" | grep -o 'http://.*/ops/enrol#.*' >"$root/bin/e2e-ops-$m-enrol.txt"
done
# Visits to order forms are written every second, so desk.spec.ts sees one on Profit.
export TASKIEM_PUBLIC_VISIT_FLUSH=1s
export TASKIEM_LISTEN=127.0.0.1:18080 TASKIEM_METRICS_LISTEN=127.0.0.1:19090 TASKIEM_WEB_DIR="$root/web/dist" TASKIEM_SECURE_COOKIES=false
# Passkeys need a host name: the passkey test browses http://localhost:18080.
export TASKIEM_PUBLIC_URL=http://localhost:18080 TASKIEM_REQUIRE_ADMIN_PASSKEYS=false
# Email goes to the SMTP sink password.spec.ts listens on.
export TASKIEM_SMTP_URL=smtp://127.0.0.1:12525 TASKIEM_ALERT_FROM=taskiem@e2e.test TASKIEM_ALERT_INTERVAL=2s
# The platform WhatsApp number talks to the fake Graph API whatsapp.spec.ts
# runs (loopback is allowed only because the URL names it).
export TASKIEM_WHATSAPP_PHONE_NUMBER_ID=106540352242922 TASKIEM_WHATSAPP_ACCESS_TOKEN=EAAe2e TASKIEM_WHATSAPP_APP_SECRET=e2e-app-secret \
  TASKIEM_WHATSAPP_VERIFY_TOKEN=e2e-verify TASKIEM_WHATSAPP_TOKEN_KEY=MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY= \
  TASKIEM_WHATSAPP_GRAPH_URL=http://127.0.0.1:12626/v25.0 TASKIEM_WHATSAPP_DISPLAY_NUMBER="+1 555 000 1111"
# Messages to people outside a business (customers, riders): their hash
# key turns them on; riders.spec.ts adds riders, who get a link by SMS.
export TASKIEM_MESSAGE_HASH_KEY=cnJycnJycnJycnJycnJycnJycnJycnJycnJycnJycnI=
# The platform number's templates count as approved against the fake
# (docs/whatsapp.md#the-template-registry: development and tests only).
export TASKIEM_WHATSAPP_TEMPLATES_ASSUME_APPROVED=true
# Every spec signs in (or signs up, which counts the same) from the same
# address: the whole run is more than a burst of 100 plus one every six seconds.
export TASKIEM_LOGIN_BURST=1000
# Self-serve signup, and Termii pointed at the fake onboarding.spec.ts runs
# (loopback is allowed only because the URL names it).
export TASKIEM_ALLOW_SIGNUP=true TASKIEM_TERMII_URL=http://127.0.0.1:12727
# Taskiem's own texts, for the links of an account being recovered: the same
# stand-in, when a spec starts it.
export TASKIEM_SMS_TERMII_API_KEY=madeup-key-e2e TASKIEM_SMS_TERMII_SENDER_ID=Taskiem TASKIEM_SMS_TERMII_URL=http://127.0.0.1:12727
# Every spec that wants a business of its own signs one up from this
# address (cash, family, accessibility, the chat specs, two each): more than the daily limit allows.
export TASKIEM_SIGNUP_PER_ADDRESS=1000
# Students' account numbers (accounts.spec.ts) are issued by a fake iswallet
# (loopback is allowed only because the URL names it).
export TASKIEM_ISWALLET_URL=http://127.0.0.1:12828
# Receive money with Taskiem (receive-money.spec.ts): Taskiem's own iswallet
# client in test mode, at a second fake.
export TASKIEM_ISWALLET_TEST_CLIENT_KEY=isw_platform_e2e TASKIEM_ISWALLET_TEST_URL=http://127.0.0.1:12829
# Follow-ups on WhatsApp (forms-left.spec.ts, forms-that-sell L4) need no
# setting here: the spec gives the test business an own number whose
# account holds the built-in template approved, as Meta's check records it.
# Storefront orders (storefront.spec.ts): the public host's key turns on the inbox.
export TASKIEM_PUBLIC_KEY=ZTJlLXB1YmxpYy1rZXktMzItYnl0ZXMtbG9uZy0hISE=
# The public host itself (family.spec.ts): school families' pages on the
# form host, which answers as 127.0.0.1 on 18082 (links say https://127.0.0.1).
export TASKIEM_PUBLIC_ENABLED=true TASKIEM_PUBLIC_LISTEN=127.0.0.1:18082 TASKIEM_PUBLIC_DOMAINS=e2e.test TASKIEM_PUBLIC_FORM_HOST=127.0.0.1
# Email triggers (email.spec.ts): the mail role takes mail for in.e2e.test
# on a local port instead of 25.
export TASKIEM_MAIL_ENABLED=true TASKIEM_MAIL_DOMAIN=in.e2e.test TASKIEM_MAIL_LISTEN=127.0.0.1:12825
# The demo school (pilot.spec.ts): a business of its own, seeded through the
# engine on the demo rail by a command only this e2e build has, its people's
# passwords kept beside the operator's link (bin/ is not committed).
"$taskiem" demo school --create-tenant --name "Pilot Demo School" >"$root/bin/e2e-demo.txt"
exec "$taskiem" serve --role all
