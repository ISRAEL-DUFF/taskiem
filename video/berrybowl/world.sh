#!/usr/bin/env bash
# The demo server with the PUBLIC host reachable for a storefront, seeded
# with Berrybowl Kitchen, an invented business (video/berrybowl/README.md).
#
#   bash video/berrybowl/world.sh
#
# Starts: Postgres (if down), a stand-in for iswallet (fake-iswallet.mjs,
# port 12828), the demo server (web/e2e/demo/serve-demo.sh, port 18090, a
# fresh database taskiem_demo) with the public host on 127.0.0.1:18096
# answering *.demo.test, then seeds. Wants web/dist built (cd web && pnpm
# build) and Go. The browser reaches the page as
# http://berrybowl.demo.test:18096/ (public-order.mjs maps *.demo.test to
# 127.0.0.1 inside Chromium; nothing in /etc/hosts).
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root"
mkdir -p video/out/berrybowl
pkill -f "bin/taskiem-e2e" || true
pkill -f "bin/demo-fakexenibase" || true
pkill -f "video/berrybowl/fake-iswallet.mjs" || true
sleep 1
setsid nohup node video/berrybowl/fake-iswallet.mjs 12828 >video/out/berrybowl/iswallet.log 2>&1 </dev/null &
# Loopback addresses the egress proxy lets through, for the stand-in.
export DEMO_PASS=127.0.0.1:12828
export TASKIEM_ISWALLET_URL=http://127.0.0.1:12828
export TASKIEM_PUBLIC_ENABLED=true TASKIEM_PUBLIC_LISTEN=127.0.0.1:18096 TASKIEM_PUBLIC_DOMAINS=demo.test TASKIEM_PUBLIC_FORM_HOST=forms.demo.test
setsid nohup bash web/e2e/demo/serve-demo.sh >video/out/berrybowl/server.log 2>&1 </dev/null &
for _ in $(seq 150); do
  curl -sf localhost:18090/readyz >/dev/null && break
  sleep 2
done
curl -sf localhost:18090/readyz >/dev/null || { echo "the demo server did not start: video/out/berrybowl/server.log" >&2; exit 1; }
node video/berrybowl/seed.mjs | tee video/out/berrybowl/seed.log
