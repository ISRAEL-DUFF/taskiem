// After seed.mjs: Berrybowl's people, through the real API as the owner would.
// The owner is Bisi Adeyemi; Tunde (cashier) and Sam (shift manager) are
// staff; Kunle and Ibrahim are riders (Ibrahim covers Lekki).
//   node video/berrybowl/seed-staff.mjs
import { execFileSync } from "node:child_process";
const BASE = process.env.DEMO_URL ?? "http://localhost:18090";
const SUPER = process.env.TASKIEM_TEST_DATABASE_URL ?? "postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable";
const DSN = SUPER.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_demo$1");
const PASSWORD = "correct horse battery";
const naira = (n) => n * 100;
const cookies = new Map();
async function call(method, p, body) {
  const h = { "X-Taskiem-Request": "1", "Content-Type": "application/json" };
  if (cookies.size) h.Cookie = [...cookies].map(([k, v]) => `${k}=${v}`).join("; ");
  const r = await fetch(BASE + p, { method, headers: h, body: body ? JSON.stringify(body) : undefined });
  for (const c of r.headers.getSetCookie()) { const [kv] = c.split(";"); const i = kv.indexOf("="); cookies.set(kv.slice(0, i), kv.slice(i + 1)); }
  const t = await r.text();
  if (r.status >= 300) throw new Error(`${method} ${p} -> ${r.status} ${t.slice(0, 300)}`);
  return t ? JSON.parse(t) : {};
}
execFileSync("psql", [DSN, "-v", "ON_ERROR_STOP=1", "-qc", "UPDATE users SET name = 'Bisi Adeyemi' WHERE lower(email) = 'berry@demo.test'"]);
await call("POST", "/v1/auth/login", { email: "berry@demo.test", password: PASSWORD });
await call("POST", "/v1/members", { email: "tunde@demo.test", name: "Tunde", password: PASSWORD, roles: ["cashier"] }).catch((e) => console.log("(already)", String(e).slice(0, 80)));
await call("POST", "/v1/members", { email: "sam@demo.test", name: "Sam", password: PASSWORD, roles: ["shift_manager"] }).catch((e) => console.log("(already)", String(e).slice(0, 80)));
for (const r of [
  { name: "Kunle", phone: "0802 555 0201", zones: ["Yaba"], fee_kobo: naira(1500) },
  { name: "Ibrahim", phone: "0812 555 0202", zones: ["Lekki Phase 1"], fee_kobo: naira(2500) },
]) console.log("rider", JSON.stringify(await call("POST", "/v1/riders", r)).slice(0, 120));
console.log("staff and riders ready");
// The business's WhatsApp number (the demo's stand-in answers for it), so riders can tap in.
const { ADA } = await import("../howto/whatsapp.mjs");
await call("PUT", "/v1/whatsapp/number", { phone_number_id: ADA.pnid, waba_id: ADA.waba, access_token: ADA.token, own_app: false });
// The iswallet connection hears credits at its own address (a hand-made subscription's signing secret).
const conns = await call("GET", "/v1/connections");
const isw = conns.connections.find((c) => c.name === "berrybowl");
await call("PUT", `/v1/connections/${isw.id}/credentials`, { credentials: { webhook_secret: "berrybowl-hook-secret" } });
console.log("whatsapp number and webhook secret set");
