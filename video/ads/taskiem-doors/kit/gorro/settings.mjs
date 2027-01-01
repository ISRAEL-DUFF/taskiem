// What .env and cast.json say, read once for the server and setup.mjs.
import crypto from "node:crypto";
import fs from "node:fs";

export const here = (name) => new URL(name, import.meta.url);

// A hosting service gives these as its own variables; on your computer they
// are in .env. What is set already wins.
if (fs.existsSync(here(".env"))) process.loadEnvFile(here(".env"));

const e = process.env;
export const word = e.APP_WORD || "gorrodemo";
export const name = e.APP_NAME || "Gorro Demo";
export const address = e.APP_ADDRESS || "";
export const helpPhone = e.HELP_PHONE || "+2348030000000";
export const realPayments = e.REAL_PAYMENTS === "yes";
export const mostNaira = realPayments ? Number(e.MOST_NAIRA) || 5000 : 1_000_000;

/** The private half of the PIN's key, or nothing. It is kept on one line. */
export function pinKey(line = e.TASKIEM_PIN_KEY) {
  return line ? crypto.createPrivateKey({ key: Buffer.from(line, "base64"), format: "der", type: "pkcs8" }) : undefined;
}

/** Who plays whom: a phone number to a part. */
export function readCast(parts) {
  const cast = new Map();
  for (const [part, phone] of Object.entries(parts)) {
    const p = String(phone).replace(/[\s-]/g, "").replace(/^0(?=\d{10}$)/, "+234").replace(/^234/, "+234");
    if (!p) continue;
    if (!/^\+\d{10,15}$/.test(p)) throw new Error(`cast.json: ${part}'s phone number is not one: ${phone}`);
    if (cast.has(p)) throw new Error(`cast.json: ${part} and ${cast.get(p)} have the same phone number`);
    cast.set(p, part);
  }
  return cast;
}
export const castFile = () => readCast(JSON.parse(fs.readFileSync(here("cast.json"), "utf8")).parts);
