// Seeds Berrybowl Kitchen, an INVENTED fresh-fruit parfait and grill shop in
// Lagos, into the demo server (video/berrybowl/world.sh starts it), through
// the real API as its owner would: signup, the page, the catalogue (stock,
// with sizes), photos, the order form with two delivery areas, and an
// iswallet connection to the stand-in. psql only for what the API cannot do:
// confirming the owner's email and the phone/business checks a first publish
// needs (as web/e2e/forms-that-sell.spec.ts does).
//
//   node video/berrybowl/seed.mjs
//
// Writes video/out/berrybowl/world.json (the page's address). Run on a
// fresh database; it stops if berry@demo.test already exists.
import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.join(here, "..", "..");
const require = createRequire(path.join(root, "web", "package.json"));
const BASE = process.env.DEMO_URL ?? "http://localhost:18090";
const SUPER = process.env.TASKIEM_TEST_DATABASE_URL ?? "postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable";
const DSN = SUPER.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_demo$1");
const PASSWORD = "correct horse battery";
const EMAIL = "berry@demo.test";
const SLUG = "berrybowl";
const naira = (n) => n * 100;
const sql = (t) => execFileSync("psql", [DSN, "-v", "ON_ERROR_STOP=1", "-tAqc", t], { encoding: "utf8" }).trim();

const cookies = new Map();
let seq = 0;
async function call(method, p, body, headers = {}, ok = true) {
  const h = { "X-Taskiem-Request": "1", ...headers };
  if (cookies.size) h.Cookie = [...cookies].map(([k, v]) => `${k}=${v}`).join("; ");
  let payload;
  if (body instanceof Uint8Array) { payload = body; h["Content-Type"] ??= "image/jpeg"; }
  else if (body !== undefined) { payload = JSON.stringify(body); h["Content-Type"] = "application/json"; }
  for (let attempt = 0; ; attempt++) {
    const r = await fetch(BASE + p, { method, headers: h, body: payload });
    for (const c of r.headers.getSetCookie()) { const [kv] = c.split(";"); const i = kv.indexOf("="); cookies.set(kv.slice(0, i), kv.slice(i + 1)); }
    const text = await r.text();
    if ((r.status === 429 || r.status === 503) && attempt < 5) { await new Promise((x) => setTimeout(x, 1500)); continue; }
    if (ok && r.status >= 300) throw new Error(`${method} ${p} -> ${r.status} ${text.slice(0, 400)}`);
    try { return text ? JSON.parse(text) : {}; } catch { return {}; }
  }
}
const idem = () => ({ "Idempotency-Key": `berry-${++seq}` });

// Pictures: invented, drawn here (emoji on a gradient), no real brand or photo.
async function pictures(want) {
  const { chromium } = require("@playwright/test");
  const b = await chromium.launch();
  const page = await b.newPage();
  const out = {};
  for (const [k, p] of Object.entries(want)) {
    await page.setViewportSize({ width: 800, height: 800 });
    await page.setContent(`<body style="margin:0"><div style="width:800px;height:800px;display:flex;align-items:center;justify-content:center;font-family:'Noto Color Emoji',sans-serif;
      background:radial-gradient(circle at 25% 20%,rgba(255,255,255,.5),transparent 45%),linear-gradient(135deg,${p.from},${p.to})">
      <div style="font-size:340px;line-height:1;filter:drop-shadow(0 18px 30px rgba(0,0,0,.3))">${p.emoji}</div></div></body>`);
    out[k] = await page.screenshot({ type: "jpeg", quality: 88 });
  }
  await b.close();
  return out;
}

// ---- the business
const exists = await fetch(BASE + "/v1/auth/login", { method: "POST", headers: { "X-Taskiem-Request": "1", "Content-Type": "application/json" }, body: JSON.stringify({ email: EMAIL, password: PASSWORD }) });
if (exists.status === 200) { console.log("Berrybowl already seeded"); process.exit(0); }
const me = await call("POST", "/v1/signup", { tenant: "Berrybowl Kitchen", email: EMAIL, name: "Tola Berry", password: PASSWORD, accept_terms: true });
const tenant = me.tenant_id;
sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('${EMAIL}')`);
await call("POST", "/v1/auth/login", { email: EMAIL, password: PASSWORD });
sql(`INSERT INTO tenant_verifications (id, tenant_id, level, method, actor) VALUES (gen_random_uuid(), '${tenant}', 'phone', 'test', 'test'), (gen_random_uuid(), '${tenant}', 'business', 'test', 'test')`);

const open = { open: "08:00", close: "21:00" };
await call("PUT", "/v1/storefront", {
  slug: SLUG,
  draft: {
    name: "Berrybowl Kitchen",
    tagline: "Fresh fruit parfaits and charcoal grill",
    about: "Layered parfaits made each morning with fresh fruit, honey granola and thick yoghurt, and guinea fowl grilled over charcoal. Lekki and Yaba.",
    area: "Lekki, Lagos",
    address: "12 Admiralty Close, Lekki Phase 1, Lagos",
    phone: "0803 555 0147",
    hours: { days: [[open], [open], [open], [open], [open], [open], [{ open: "12:00", close: "20:00" }]], note: "Orders close an hour before we do." },
    template: "classic",
    accent: "pink",
  },
});
await call("PUT", "/v1/settings/brand", { theme: "clean", color: "#a3265c" });

// ---- the catalogue: stock, with sizes
await call("POST", "/v1/stock/setup");
const item = async (name, price, category, quantity, unit = "piece") =>
  (await call("POST", "/v1/stock/items", { name, quantity, unit, price_kobo: naira(price), cost_kobo: naira(Math.round(price * 0.5)), category, reorder_level: 3 }, idem())).item;
const sizes = async (id, prices, counts = [30, 30, 20]) => {
  const names = ["Small", "Medium", "Large"];
  await call("PUT", `/v1/stock/items/${id}/variants`, {
    choices: [{ name: "Size", values: names }],
    cells: names.map((n, i) => ({ variant: { Size: n }, count: counts[i], price_kobo: naira(prices[i]) })),
  }, idem());
};
const berry = await item("Berry Layer Parfait Set", 3500, "Parfaits", 0, "set");
await sizes(berry.id, [3500, 5500, 8000]);
const mango = await item("Tropical Mango Parfait Set", 3800, "Parfaits", 0, "set");
await sizes(mango.id, [3800, 5900, 8500]);
const fowl = await item("Charcoal Grilled Guinea Fowl", 9500, "From the grill", 25);
const yog = await item("Vanilla Greek Yoghurt, 250 ml", 1800, "Drinks and sides", 40, "cup");
const pics = await pictures({
  berry: { emoji: "🍓", from: "#ff9ec4", to: "#a3265c" },
  mango: { emoji: "🥭", from: "#ffd166", to: "#ef8354" },
  fowl: { emoji: "🍗", from: "#e07a3f", to: "#7a2e12" },
  yog: { emoji: "🥛", from: "#f3e9ff", to: "#b79ced" },
});
for (const [k, it] of Object.entries({ berry, mango, fowl, yog })) await call("POST", `/v1/storefront/catalogue/rows/${it.id}/photo`, pics[k], { "Content-Type": "image/jpeg" });
await call("POST", "/v1/storefront/catalogue/refresh");

// ---- the order form: delivery to two areas, pay now or on arrival, by transfer
const conn = await call("POST", "/v1/connections", { environment: "prod", connector: "iswallet@1", name: "berrybowl", credentials: { api_key: "isw_berrybowl_demo", wallet_ids: "wal_berrybowl" } }, {}, false);
console.log("connection:", JSON.stringify(conn).slice(0, 160));
const tpl = await call("POST", "/v1/templates/storefront-order/instantiate", { params: {}, name: "Storefront orders" });
const pub = await call("POST", `/v1/workflows/${tpl.id}/versions/1/publish`);
console.log("workflow:", pub.state);
await call("PUT", "/v1/storefront/actions/order", {
  enabled: true,
  label: "Send order",
  payment: "at_order",
  options: {
    connection: "iswallet/berrybowl",
    pickup: true,
    delivery: true,
    delivery_note: "Lekki and Yaba",
    pay_on_delivery: true,
    zones: [{ name: "Lekki Phase 1", fee_kobo: naira(1500) }, { name: "Yaba", fee_kobo: 0 }],
  },
});
const published = await call("POST", "/v1/storefront/publish");
mkdirSync(path.join(root, "video", "out", "berrybowl"), { recursive: true });
writeFileSync(path.join(root, "video", "out", "berrybowl", "world.json"), JSON.stringify({ slug: SLUG, tenant, host: `${SLUG}.demo.test`, url: `http://${SLUG}.demo.test:18096/`, items: { berry, mango, fowl, yog } }, null, 2));
console.log("published:", JSON.stringify(published).slice(0, 200));
console.log(`Berrybowl Kitchen ready: http://${SLUG}.demo.test:18096/`);
