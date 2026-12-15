// A rider's side of the Berrybowl order, through the demo's stand-in for
// WhatsApp (video/howto/fakes.mjs), as video/howto/08 does it: the rider
// taps the tap-in link the Riders page gives, then answers each message
// Taskiem sends him with its buttons.
import { URL } from "node:url";
import { says, sentTo, taps } from "../howto/whatsapp.mjs";
import { chromium } from "./lib-bb.mjs";

export const BASE = process.env.DEMO_URL ?? "http://localhost:18090";
const H = { "X-Taskiem-Request": "1" };
export const RIDERS = {
  Ibrahim: { from: "2348125550202", name: "Ibrahim" },
  Kunle: { from: "2348025550201", name: "Kunle" },
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

/** An API session for a person (off camera). */
export async function session(who) {
  const b = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined });
  const ctx = await b.newContext();
  const login = await ctx.request.post(BASE + "/v1/auth/login", { headers: H, data: { email: `${who}@demo.test`, password: "correct horse battery" } });
  if (!login.ok()) throw new Error(`login ${who}: ${login.status()}`);
  return { rq: ctx.request, close: () => b.close() };
}

/** The rider taps in: the link the Riders page gives opens WhatsApp with a message to Taskiem's number. */
export async function tapIn(rq, rider) {
  const r = await rq.get(BASE + "/v1/riders", { headers: H });
  const tap = (await r.json()).tap_in_url;
  const at = new URL(tap);
  const go = await rq.get(`http://127.0.0.1:${process.env.PUBLIC_PORT ?? "18096"}${at.pathname}/whatsapp`, { headers: { Host: at.host }, maxRedirects: 0 });
  const loc = go.headers()["location"];
  const text = loc && new URL(loc).searchParams.get("text");
  if (!text) throw new Error(`tap in: ${go.status()} ${await go.text()}`);
  await says(rq, BASE, { ...rider, text });
  await sleep(1500);
}

/** What Taskiem has sent the rider so far. */
export const sent = (rq, rider) => sentTo(rq, rider.from);

/** The rider taps the newest message's button called `want` (an offer's Accept can be a template's quick reply). */
export async function riderTaps(rq, rider, want, { wait = 25 } = {}) {
  for (let i = 0; i < wait; i++) {
    const list = await sent(rq, rider);
    const offer = want === "Accept" && list.findLast((m) => m.template === "taskiem_delivery_offer" && m.payloads?.length);
    if (offer) {
      await taps(rq, BASE, { ...rider, payload: offer.payloads[0], title: "Accept", on: offer.from });
      return;
    }
    const last = list.findLast((m) => m.buttons?.some((b) => b.title === want));
    if (last) {
      const b = last.buttons.find((x) => x.title === want);
      await taps(rq, BASE, { ...rider, id: b.id, title: b.title, on: last.from });
      return;
    }
    await sleep(1000);
  }
  throw new Error(`${rider.name} never had ${want}`);
}

// The rider sends a photo (a WhatsApp image message, signed as WhatsApp's webhook is).
import { createHmac } from "node:crypto";
import { PLATFORM, APP_SECRET, ADA } from "../howto/whatsapp.mjs";
export async function riderSendsPhoto(rq, rider, { on = ADA } = {}) {
  const body = JSON.stringify({
    object: "whatsapp_business_account",
    entry: [{ id: on.waba, changes: [{ field: "messages", value: {
      messaging_product: "whatsapp",
      metadata: { display_phone_number: on.display.replace(/\D/g, ""), phone_number_id: on.pnid },
      contacts: [{ profile: { name: rider.name }, wa_id: rider.from }],
      messages: [{ from: rider.from, id: `wamid.in${Date.now()}`, timestamp: String(Math.floor(Date.now() / 1000)), type: "image", image: { id: `proof${Date.now().toString(36)}`, mime_type: "image/jpeg" } }],
    } }] }],
  });
  const sig = "sha256=" + createHmac("sha256", APP_SECRET).update(body).digest("hex");
  const r = await rq.post(BASE + "/channels/whatsapp", { headers: { "Content-Type": "application/json", "X-Hub-Signature-256": sig }, data: body });
  if (r.status() !== 200) throw new Error(`photo webhook: ${r.status()} ${await r.text()}`);
}
