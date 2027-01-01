// node --test kit.test.mjs : the pretend company, asked as Taskiem asks.
import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { test } from "node:test";
import { document } from "./app.mjs";
import { keep, serve } from "./server.mjs";
import { readCast } from "./settings.mjs";
import { CODE, PIN, names } from "./story.mjs";
import { newPinKey } from "./taskiem.mjs";

const KEY = "tak_test";
const phones = { "Tolu Ade": "+2348030000001", "Risi Alabi": "0803 000 0002", "Ife Cole": "+2348030000003", "Emeka Obi": "+2348030000004", "Zainab Yusuf": "+2348030000005", "Dare Ojo": "+2348030000006", "Amina Bello": "+2348030000007" };
let n = 0;

/** Locks a PIN for one request, as a phone does. */
function lock(pin, pub, request) {
  const { privateKey, publicKey } = crypto.generateKeyPairSync("ec", { namedCurve: "P-256" });
  const b64 = (x) => Buffer.from(x).toString("base64url");
  const head = b64(JSON.stringify({ alg: "ECDH-ES", enc: "A256GCM", epk: publicKey.export({ format: "jwk" }), apv: b64(request) }));
  const z = crypto.diffieHellman({ privateKey, publicKey: crypto.createPublicKey({ key: pub, format: "jwk" }) });
  const num = (v) => { const b = Buffer.alloc(4); b.writeUInt32BE(v); return b; };
  const part = (s) => Buffer.concat([num(Buffer.byteLength(s)), Buffer.from(s)]);
  const secret = crypto.createHash("sha256").update(Buffer.concat([num(1), z, part("A256GCM"), num(0), part(request), num(256)])).digest();
  const iv = crypto.randomBytes(12);
  const c = crypto.createCipheriv("aes-256-gcm", secret, iv);
  c.setAAD(Buffer.from(head));
  const body = Buffer.concat([c.update(JSON.stringify({ pin, request })), c.final()]);
  return [head, "", b64(iv), b64(body), b64(c.getAuthTag())].join(".");
}

async function company(t, more = {}) {
  const pair = newPinKey();
  const file = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "kit-")), "state.json");
  let server;
  const up = async () => {
    server = serve({ keys: [KEY], pinKey: pair.priv, stageKey: "go", file, name: "Gorro Demo", word: "gorrodemo", cast: readCast(phones), real: false, most: 1_000_000, ...more }).listen(0, "127.0.0.1");
    await new Promise((ok) => server.once("listening", ok));
  };
  await up();
  t.after(() => server.close());
  const post = (p, body, headers) => fetch(`http://127.0.0.1:${server.address().port}${p}`, { method: "POST", body, headers });
  async function send(q, key = KEY) {
    const body = JSON.stringify({ v: 1, mode: "live", preview: false, channel: "app", ...q });
    const at = Math.floor(Date.now() / 1000);
    const sign = crypto.createHmac("sha256", key).update(`${at}.`).update(body).digest("hex");
    const r = await post("/taskiem", body, { "taskiem-signature": `t=${at},v1=${sign}` });
    return { status: r.status, body: r.status === 200 ? await r.json() : undefined };
  }
  const who = (part, account) => ({ id: `cus_${part}`, name: part, phone: readCast(phones).size && [...readCast(phones)].find(([, p]) => p === part)?.[0], ...(account && { account }) });
  const say = async (part, command, input = {}, extra = {}) => (await send({ request: `req_${++n}`, kind: "command", command, input, customer: who(part, part === "Tolu Ade" && "GR4471"), ...extra })).body;
  return { pair, send, say, who, post, stage: async (s, k = "go") => (await post("/stage", s, { authorization: `Bearer ${k}` })).status, restart: async () => { server.close(); await up(); } };
}

test("only Taskiem is answered", async (t) => {
  const c = await company(t);
  const q = { request: "req_x", kind: "command", command: "home", input: {}, customer: c.who("Tolu Ade") };
  assert.equal((await c.send(q, "tak_other")).status, 401);
  assert.equal((await c.post("/taskiem", "{}")).status, 401);
  assert.equal((await c.send({ ...q, kind: "something-new" })).status, 204);
});

test("Tolu brings the older account; a stranger has nothing", async (t) => {
  const c = await company(t);
  const ask = (who, link) => c.send({ request: `req_${++n}`, kind: link ? "link" : "command", command: "home", input: {}, customer: c.who(who), ...(link && { link }) }).then((r) => r.body);
  assert.deepEqual(await ask("Tolu Ade"), { link: true });
  assert.equal((await ask("Tolu Ade", { step: "start" })).link.sent_to, "0803 ••• ••01");
  assert.deepEqual(await ask("Tolu Ade", { step: "code", code: "111111" }), { link: { error: "wrong", tries_left: 2 } });
  assert.deepEqual(await ask("Tolu Ade", { step: "code", code: CODE }), { account: "GR4471" });
  assert.ok((await ask("Somebody Else", { step: "start" })).sorry);
  const home = (await ask("Somebody Else")).answer;
  assert.equal(home.title, "Hello Somebody");
  assert.equal(home.tiles[0].value, "₦0");
});

test("saving: a preview changes nothing, a repeat is done once, a restart forgets nothing", async (t) => {
  const c = await company(t);
  const rent = async () => (await c.say("Tolu Ade", "balance")).answer.progress.value;
  const look = await c.say("Tolu Ade", "save", { amount: 5000, plan: "rent" }, { preview: true });
  assert.deepEqual(look.answer.pairs, [{ label: "Into", value: "Rent" }, { label: "Rent will hold", value: "₦190,000" }]);
  assert.equal(await rent(), "₦185,000");
  const once = { request: "req_same", kind: "command", command: "save", input: { amount: 5000, plan: "Rent" }, customer: c.who("Tolu Ade", "GR4471") };
  const a = await c.send(once);
  await c.restart();
  assert.deepEqual(await c.send(once), a);
  assert.equal(a.body.answer.sub, "Saved for Rent");
  assert.equal(await rent(), "₦190,000");
  await c.say("Tolu Ade", "save", { amount: 5000, plan: "Rent" }, { mode: "test" });
  assert.equal(await rent(), "₦190,000");
  assert.ok((await c.say("Tolu Ade", "save", { amount: 1 })).sorry);
  const fresh = await c.say("Somebody Else", "save", { amount: 700, plan: "school fees" });
  assert.deepEqual(fresh.answer.pairs, [{ label: "School fees holds", value: "₦700" }]);
  assert.equal((await c.say("Somebody Else", "home")).answer.tiles[0].value, "₦700");
});

test("real payments: asked for, counted once, and never above the limit", async (t) => {
  const c = await company(t, { real: true, most: 5000 });
  assert.ok((await c.say("Tolu Ade", "save", { amount: 5001 })).sorry);
  const { pay } = await c.say("Tolu Ade", "save", { amount: 5000, plan: "Rent" });
  assert.equal(pay.amount_kobo, 500000);
  const rent = async () => (await c.say("Tolu Ade", "balance")).answer.progress.value;
  assert.equal(await rent(), "₦185,000");
  const paid = (request, ref = pay.ref) => c.send({ request, kind: "paid", command: "save", customer: { id: "cus_Tolu Ade", account: "GR4471" }, paid: { ref, payment: "pay_1", amount_kobo: 500000 } });
  const a = await paid("req_p");
  assert.equal(a.body.answer.progress.value, "₦190,000");
  assert.deepEqual(await paid("req_p"), a);
  await paid("req_p2");
  assert.equal(await rent(), "₦190,000");
  assert.ok((await paid("req_p3", "sv_unknown")).body.sorry);
  assert.equal((await c.send({ request: "req_no", kind: "stopped", command: "save", customer: { id: "cus_Tolu Ade" }, paid: { ref: pay.ref } })).status, 204);
});

test("the Ajo: a seat each, joined once, paid once a week", async (t) => {
  const c = await company(t);
  assert.equal((await c.say("Risi Alabi", "save", { amount: 10000, plan: "Market women" })).sorry.text, "You are not in Market women yet. Join it from its card.");
  assert.equal((await c.say("Risi Alabi", "join", { code: "K7Q2" })).answer.pairs[0].value, "Week 8");
  assert.ok((await c.say("Risi Alabi", "join", { code: "K7Q2" })).sorry);
  assert.ok((await c.say("Somebody Else", "join", { code: "K7Q2" })).sorry);
  assert.ok((await c.say("Risi Alabi", "join", { code: "nope" })).sorry);
  assert.ok((await c.say("Risi Alabi", "save", { amount: 9000, plan: "Ajo" })).sorry);
  assert.equal((await c.say("Risi Alabi", "save", { amount: 10000, plan: "Ajo" })).answer.progress.value, "₦60,000");
  assert.ok((await c.say("Risi Alabi", "save", { amount: 10000, plan: "Ajo" })).sorry);
  const ajo = (await c.say("Amina Bello", "ajo")).answer;
  assert.deepEqual(ajo.people.filter((p) => p.state === "waiting").map((p) => p.name), ["Chioma Udo", "Halima Sani"]);
  assert.equal(ajo.people.find((p) => p.turn).name, "Amina Bello");
});

test("the Circle moves with what people put in, and with the stage", async (t) => {
  const c = await company(t);
  assert.ok((await c.say("Somebody Else", "save", { amount: 500, plan: "December trip" })).sorry);
  await c.say("Somebody Else", "join", { code: "T5R9" });
  await c.say("Somebody Else", "save", { amount: 5000, plan: "December trip" });
  const circle = async () => (await c.say("Ife Cole", "circle")).answer;
  assert.equal((await circle()).progress.value, "₦150,000");
  assert.equal((await circle()).pairs[0].value, "Somebody, ₦5,000");
  assert.equal((await circle()).sub, "A Circle of 6, with Gorro Demo");
  assert.equal(await c.stage("circle-3"), 200);
  assert.equal((await circle()).progress.value, "₦355,000");
  assert.equal(await c.stage("circle-3", "wrong"), 401);
  assert.equal(await c.stage("constructor"), 404);
  assert.equal(await c.stage("start"), 200);
  assert.equal((await circle()).sub, "A Circle of 5, with Gorro Demo");
});

test("the Cluster: three guards, their own PIN, and the money goes once", async (t) => {
  const c = await company(t);
  const agree = async (who, pin) => {
    const request = `req_${++n}`;
    const first = await c.say(who, "approve", { what: "Hall" }, { request });
    if (!first.pin) return first;
    const next = `${request}_2`;
    return c.say(who, "approve", { what: "Hall" }, { request: next, pin: lock(pin, c.pair.pub, next) });
  };
  assert.ok((await agree("Tolu Ade", PIN)).sorry);
  assert.deepEqual((await agree("Emeka Obi", "0000")).pin, { error: "wrong", tries_left: 2 });
  assert.equal((await agree("Emeka Obi", PIN)).answer.state.text, "1 of 3 agreed");
  assert.ok((await agree("Emeka Obi", PIN)).sorry);
  for (let i = 0; i < 3; i++) await agree("Zainab Yusuf", "0000");
  assert.match((await agree("Zainab Yusuf", PIN)).sorry.text, /locked/);
  await c.stage("cluster-fresh");
  // A PIN locked for another request opens nothing.
  assert.ok((await c.say("Dare Ojo", "approve", { what: "Hall" }, { pin: lock(PIN, c.pair.pub, "req_other") })).sorry);
  await agree("Emeka Obi", PIN);
  await agree("Zainab Yusuf", PIN);
  assert.equal((await agree("Dare Ojo", PIN)).answer.state.text, "Sent");
  const purse = (await c.say("Dare Ojo", "cluster")).answer;
  assert.equal(purse.pairs[0].value, "₦890,000");
  assert.equal(purse.buttons, undefined);
  assert.ok((await agree("Dare Ojo", PIN)).sorry);
});

test("the document, the cast and the store fit together", () => {
  const d = document({ word: "gorrodemo", name: "Gorro Demo", address: "https://a.example/taskiem", helpPhone: "+2348030000000", pays: false, pinPublic: {} });
  assert.deepEqual(d.commands.map((c) => c.name).sort(), [...names.commands].sort());
  assert.equal("pays" in d, false);
  assert.throws(() => readCast({ A: "+2348030000001", B: "08030000001" }), /same phone/);
  assert.throws(() => readCast({ A: "hello" }), /not one/);
  assert.equal(keep().story.trip.have, 145_000);
});
