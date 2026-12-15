#!/usr/bin/env bash
# Berrybowl's world (world.sh) plus the stand-ins for WhatsApp and the model
# (video/berrybowl/fakes-bb.mjs), so a rider can tap in and the customer is messaged.
#   bash video/berrybowl/world-full.sh
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root"
mkdir -p video/out/berrybowl video/out/howto
pkill -f "bin/taskiem-e2e" || true
pkill -f "bin/demo-fakexenibase" || true
pkill -f "video/berrybowl/fake-iswallet2.mjs" || true
pkill -f "video/berrybowl/fakes-bb.mjs" || true
sleep 1
setsid nohup node video/berrybowl/fake-iswallet2.mjs 12828 >video/out/berrybowl/iswallet.log 2>&1 </dev/null &
setsid nohup node video/berrybowl/fakes-bb.mjs >video/out/berrybowl/fakes.out 2>&1 </dev/null &
eval "$(node video/howto/whatsapp.mjs env)"
export DEMO_PASS=127.0.0.1:12828,127.0.0.1:12626,127.0.0.1:12930
export TASKIEM_ISWALLET_URL=http://127.0.0.1:12828
export TASKIEM_PUBLIC_ENABLED=true TASKIEM_PUBLIC_LISTEN=127.0.0.1:18096 TASKIEM_PUBLIC_DOMAINS=demo.test TASKIEM_PUBLIC_FORM_HOST=forms.demo.test
setsid nohup bash web/e2e/demo/serve-demo.sh >video/out/berrybowl/server.log 2>&1 </dev/null &
for _ in $(seq 150); do
  curl -sf localhost:18090/readyz >/dev/null && break
  sleep 2
done
curl -sf localhost:18090/readyz >/dev/null || { echo "the demo server did not start: video/out/berrybowl/server.log" >&2; exit 1; }
node video/berrybowl/seed.mjs | tee video/out/berrybowl/seed.log
node video/berrybowl/make-proof.mjs
node video/berrybowl/seed-staff.mjs
node video/berrybowl/prepare.mjs
