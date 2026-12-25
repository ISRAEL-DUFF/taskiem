// fake-iswallet.mjs plus one thing: a customer's transfer can be delivered into a
// one-time number (POST /demo/credit {account_number, amount_kobo, payer}); the
// wallet's transaction list then carries it, as iswallet's does.
// A stand-in for iswallet's API, for the Berrybowl recording only (video/berrybowl/README.md):
// opens one-time ("dynamic") account numbers on a wallet, as the real
// provider does, and answers the connection's key check. Not a real bank:
// every number it gives is invented.
//
//   node video/berrybowl/fake-iswallet.mjs [port]      (default 12828)
import { createServer } from "node:http";

const port = Number(process.argv[2] ?? 12828);
const opened = new Map();
const credits = [];
let n = 0;

createServer((req, res) => {
  let body = "";
  req.on("data", (c) => (body += c));
  req.on("end", () => {
    const json = (status, v) => {
      res.writeHead(status, { "Content-Type": "application/json", "X-Request-ID": "req_berrybowl" });
      res.end(JSON.stringify(v));
    };
    const url = req.url ?? "";
    console.log(req.method, url, body.slice(0, 200));
    const acct = url.match(/^\/demo\/account\/(\d+)$/);
    if (req.method === "GET" && acct) {
      const found = [...opened].find(([, x]) => x.account_number === acct[1]);
      return found ? json(200, { reference: found[0], ...found[1] }) : json(404, { error: "no such number" });
    }
    if (req.method === "POST" && url === "/demo/credit") {
      const a = JSON.parse(body || "{}");
      const found = [...opened].find(([, x]) => x.account_number === a.account_number);
      if (!found) return json(404, { error: "no such number" });
      credits.push({
        provider_reference: `PRV-${Date.now()}-${credits.length}`,
        amount_credited: a.amount_kobo, fee_charged: 0, currency: "NGN", narration: a.narration ?? "Berrybowl order",
        occurred_at: new Date().toISOString(),
        counterparty: { name: a.payer ?? "CHIAMAKA EZE", account_number: "0123456789", bank_name: "GTBank" },
        virtual_account: { reference: found[0], account_number: a.account_number },
      });
      return json(200, { ok: true });
    }
    const m = url.match(/^\/v1\/wallets\/([^/]+)\/virtual-account$/);
    if (req.method === "POST" && m) {
      const a = JSON.parse(body || "{}");
      let x = opened.get(a.reference);
      if (!x) {
        n++;
        // An invented ten-digit number; the Wema Bank name is a plain bank name, no real account.
        x = { account_number: `99${String(40000000 + n * 7919).padStart(8, "0")}`, bank_name: "Wema Bank", account_name: a.account_name ?? "BERRYBOWL KITCHEN" };
        opened.set(a.reference, x);
      }
      const expires = new Date(Date.now() + 60 * 60_000).toISOString();
      return json(201, { reference: a.reference, is_permanent: false, status: "active", amount: a.amount, expires_at: expires, ...x });
    }
    if (url.startsWith("/v1/providers")) return json(200, { providers: [{ code: "wema", name: "Wema Bank" }] });
    if (req.method === "GET" && url.includes("/transactions")) return json(200, { transactions: credits, pagination: { has_more: false } });
    json(200, {});
  });
}).listen(port, "127.0.0.1", () => console.log("fake iswallet on", port));
