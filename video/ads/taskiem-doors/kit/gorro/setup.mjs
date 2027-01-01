// Writes the app in Taskiem, as a draft only you see. Run it again whenever
// .env changes. It never publishes.
import crypto from "node:crypto";
import fs from "node:fs";
import { newPinKey } from "./taskiem.mjs";
import { document } from "./app.mjs";
import * as set from "./settings.mjs";

const stop = (words) => {
  console.error(words);
  process.exit(1);
};
const api = (process.env.TASKIEM_URL || "https://app.taskiem.ng").replace(/\/+$/, "");
const key = process.env.TASKIEM_API_KEY;
if (!key) stop("Fill in TASKIEM_API_KEY in .env first (GUIDE.md, step 2).");
if (!/^https:\/\/[^/]+\/taskiem$/.test(set.address) || set.address.includes("example.com")) stop("APP_ADDRESS in .env is where your server answers: https://…/taskiem");

// The PIN's key is made once. Another one would need checking again.
let priv = set.pinKey();
if (!priv) {
  priv = crypto.createPrivateKey(newPinKey().priv);
  const line = `TASKIEM_PIN_KEY=${priv.export({ type: "pkcs8", format: "der" }).toString("base64")}`;
  const file = set.here(".env");
  const was = fs.existsSync(file) ? fs.readFileSync(file, "utf8") : "";
  fs.writeFileSync(file, /^TASKIEM_PIN_KEY=.*$/m.test(was) ? was.replace(/^TASKIEM_PIN_KEY=.*$/m, line) : `${was}\n${line}\n`, { mode: 0o600 });
  console.log("Made the PIN's key and put it in .env. Give the server the same one.");
}
const { kty, crv, x, y } = crypto.createPublicKey(priv).export({ format: "jwk" });

async function call(method, path, body) {
  const r = await fetch(api + path, { method, headers: { Authorization: `Bearer ${key}`, "Content-Type": "application/json" }, body: body && JSON.stringify(body) });
  const got = await r.json().catch(() => ({}));
  if (!r.ok) stop(`Taskiem answered ${r.status}: ${got.error ?? "no reason given"}`);
  return got;
}

const now = await call("GET", "/v1/app");
// One business has one app. Never write over another one.
if (now.document?.commands?.length && now.document.handle !== set.word) stop(`This business has an app already, /${now.document.handle}. Use another business for the demo.`);
const doc = document({ word: set.word, name: set.name, address: set.address, helpPhone: set.helpPhone, pays: set.realPayments, pinPublic: { kty, crv, x, y } });
const made = await call("PUT", "/v1/app", { document: doc, rev: now.rev ?? 0 });
console.log(`/${set.word} is written, as a draft only you see.`);
for (const p of made.problems ?? []) console.log(`  Still to do: ${p.message}`);
console.log("Next: GUIDE.md, step 4. You can delete the API key in Taskiem now.");
