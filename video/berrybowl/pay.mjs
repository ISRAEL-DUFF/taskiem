// A customer's bank transfer arrives in a one-time account number: the
// stand-in for iswallet (fake-iswallet2.mjs) lists it as a credit, and iswallet's
// own "wallet.credit.posted" notice, signed with the connection's secret, is
// delivered to Taskiem as iswallet delivers it. For exactly the amount asked.
//   node video/berrybowl/pay.mjs <account number> <amount in kobo>
import { createHmac } from "node:crypto";
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
const here = path.dirname(fileURLToPath(import.meta.url));
const FAKE = process.env.FAKE_ISWALLET ?? "http://127.0.0.1:12828";
const BASE = process.env.DEMO_URL ?? "http://localhost:18090";
export const SECRET = "berrybowl-hook-secret";

export async function transferArrives({ account_number, amount_kobo, payer = "CHIAMAKA EZE" }) {
  const tenant = JSON.parse(readFileSync(path.join(here, "..", "out", "berrybowl", "world.json"), "utf8")).tenant;
  const acc = await (await fetch(`${FAKE}/demo/account/${account_number}`)).json();
  if (!acc.reference) throw new Error(`no such one-time number ${account_number}`);
  const credit = await fetch(`${FAKE}/demo/credit`, { method: "POST", body: JSON.stringify({ account_number, amount_kobo, payer }) });
  if (!credit.ok) throw new Error(`credit: ${credit.status}`);
  const ts = String(Math.floor(Date.now() / 1000));
  const id = Date.now();
  const body = JSON.stringify({
    id: `evt_${id}`, event_type: "wallet.credit.posted", wallet_id: "wal_berrybowl",
    data: { txn_id: `t-${id}`, provider_reference: `PRV${id}`, amount: amount_kobo, amount_credited: amount_kobo, currency: "NGN", narration: "Berrybowl order", occurred_at: new Date().toISOString(),
      counterparty: { name: payer, account_number: "0123456789", bank_name: "GTBank" },
      virtual_account: { reference: acc.reference, account_number, status: "active" } },
  });
  const sig = "sha256=" + createHmac("sha256", SECRET).update(`${ts}.${body}`).digest("hex");
  const r = await fetch(`${BASE}/hooks/${tenant}/connectors/iswallet@1/credit_event?env=prod&connection=berrybowl`, { method: "POST", headers: { "Content-Type": "application/json", "X-iSpend-Timestamp": ts, "X-iSpend-Signature": sig }, body });
  if (r.status !== 202) throw new Error(`webhook: ${r.status} ${await r.text()}`);
}
if (process.argv[1] === fileURLToPath(import.meta.url)) {
  await transferArrives({ account_number: process.argv[2], amount_kobo: Number(process.argv[3]) });
  console.log("delivered");
}
