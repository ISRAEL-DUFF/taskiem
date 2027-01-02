// The helper for a business app's own system (docs/contracts/app-v1.md).
// One file with nothing to install: copy it beside your server. Node 20 or
// newer. It checks the signature, gives one request one answer, opens your
// PIN, and sends messages and later answers.
import crypto from "node:crypto";

/**
 * Whether a request came from Taskiem: `header` is Taskiem-Signature, `body`
 * the exact bytes that came, `keys` your key, or both while it is changed.
 */
export function fromTaskiem(header, body, keys, now = Date.now() / 1000) {
  const parts = String(header ?? "").split(",").map((p) => p.trim().split("="));
  const t = parts.find(([k]) => k === "t")?.[1] ?? "";
  if (!/^\d+$/.test(t) || Math.abs(now - Number(t)) > 300) return false;
  return [keys].flat().filter(Boolean).some((key) => {
    const want = crypto.createHmac("sha256", key).update(`${t}.`).update(body).digest();
    return parts.some(([k, v]) => {
      const got = Buffer.from(v ?? "", "hex");
      return k === "v1" && got.length === want.length && crypto.timingSafeEqual(got, want);
    });
  });
}

/** Opens a PIN locked for one request. `priv` is your private key, as PEM or a KeyObject. */
export function openPin(jwe, priv, request) {
  const key = priv instanceof crypto.KeyObject ? priv : crypto.createPrivateKey(priv);
  const [head, , iv, body, tag] = jwe.split(".");
  const h = JSON.parse(Buffer.from(head, "base64url"));
  if (h.alg !== "ECDH-ES" || h.enc !== "A256GCM" || Buffer.from(h.apv ?? "", "base64url").toString() !== request) throw new Error("this PIN is not for this request");
  const z = crypto.diffieHellman({ privateKey: key, publicKey: crypto.createPublicKey({ key: h.epk, format: "jwk" }) });
  const n = (v) => { const b = Buffer.alloc(4); b.writeUInt32BE(v); return b; };
  const part = (s) => { const b = Buffer.from(s); return Buffer.concat([n(b.length), b]); };
  const secret = crypto.createHash("sha256").update(Buffer.concat([n(1), z, part("A256GCM"), n(0), part(request), n(256)])).digest();
  const d = crypto.createDecipheriv("aes-256-gcm", secret, Buffer.from(iv, "base64url"), { authTagLength: 16 });
  d.setAAD(Buffer.from(head));
  d.setAuthTag(Buffer.from(tag, "base64url"));
  const inside = JSON.parse(Buffer.concat([d.update(Buffer.from(body, "base64url")), d.final()]));
  if (inside.request !== request) throw new Error("this PIN is not for this request");
  return inside.pin;
}

/** A new pair for your PIN: keep `priv` in your system, paste `pub` under Your app, Connection. */
export function newPinKey() {
  const { privateKey, publicKey } = crypto.generateKeyPairSync("ec", { namedCurve: "P-256" });
  return { priv: privateKey.export({ type: "pkcs8", format: "pem" }), pub: publicKey.export({ format: "jwk" }) };
}

// What you can answer.
export const text = (words, more) => ({ answer: { type: "text", text: words, ...more } });
export const card = (title, more) => ({ answer: { type: "card", title, ...more } });
export const list = (title, rows, more) => ({ answer: { type: "list", title, rows, ...more } });
export const home = (title, tiles, more) => ({ answer: { type: "home", title, tiles, ...more } });
export const sorry = (words, buttons) => ({ sorry: { text: words, ...(buttons && { buttons }) } });
export const ask = (words, field) => ({ ask: { text: words, field } });
export const askPin = (what, more) => ({ pin: { for: what, ...more } });
export const wrongPin = (left) => ({ pin: { error: "wrong", tries_left: left } });
export const pay = (kobo, what, ref, more) => ({ pay: { amount_kobo: kobo, for: what, ref }, ...more });
/** Asks them to agree to a repeated payment: one of your document's plans, and your own number for what they join. */
export const agree = (plan, ref, more) => ({ agree: { plan, ref, ...more } });
export const wait = (words, more) => ({ wait: { text: words, ...more } });
/** Data for a workflow of yours that asks your system. */
export const data = (d) => ({ data: d });

/** Answers kept in memory: for trying only. Yours keeps them in your database, for 7 days. */
export function memory() {
  const kept = new Map();
  return { get: async (id) => kept.get(id), set: async (id, answer) => void kept.set(id, answer) };
}

/**
 * Your app's system. `commands` answers each command, `calls` what your
 * workflows ask, `choices` each list a form names, and `on` the other
 * kinds: added, removed, link, unlinked, stopped, event, paid, agreement.
 *
 * Each is given one thing, `q`: the request, with `q.customer` (who is
 * asking: decide whose data to show by it, and never by `q.input`),
 * `q.input`, `q.preview` (say what would happen and change nothing),
 * `q.test` (Taskiem is trying your app: answer from made-up data, and never
 * with a real person's or a real change), and `q.openPin()`. It returns an answer, or nothing.
 */
export function app({ keys, pinKey, store = memory(), commands = {}, calls = {}, choices = {}, on = {} }) {
  const doing = new Map();
  const does = (q) =>
    q.kind === "command" ? own(commands, q.command) : q.kind === "call" ? own(calls, q.command) : q.kind === "choices" ? own(choices, q.choices?.name) : own(on, q.kind);

  async function answer(q) {
    const kept = await store.get(q.request);
    if (kept !== undefined) return kept;
    const fn = does(q);
    if (!fn && (q.kind === "command" || q.kind === "call")) return sorry("We do not do that here.");
    const out = (await fn?.({ ...q, test: q.mode === "test", openPin: () => openPin(q.pin, pinKey, q.request) })) ?? null;
    await store.set(q.request, out);
    return out;
  }

  /** One request: its headers in small letters, and its body as a Buffer. For any server. */
  async function handle(headers, body) {
    // First the signature: anyone can send a request that names a customer.
    if (!fromTaskiem(headers["taskiem-signature"], body, typeof keys === "function" ? await keys() : keys)) return { status: 401, body: "" };
    const q = JSON.parse(body);
    // The same request again, even while the first is being answered, is
    // one piece of work and one answer.
    let going = doing.get(q.request);
    if (!going) {
      going = answer(q).finally(() => doing.delete(q.request));
      doing.set(q.request, going);
    }
    const out = await going;
    return out === null ? { status: 204, body: "" } : { status: 200, body: JSON.stringify(out) };
  }

  /** For node:http, and for Express before any body parser. */
  async function listener(req, res) {
    try {
      const chunks = [];
      let size = 0;
      for await (const c of req) {
        if ((size += c.length) > 1 << 20) return void res.writeHead(413).end();
        chunks.push(c);
      }
      const { status, body } = await handle(req.headers, Buffer.concat(chunks));
      res.writeHead(status, body ? { "Content-Type": "application/json" } : {}).end(body);
    } catch (e) {
      console.error("your app:", e);
      if (!res.headersSent) res.writeHead(500);
      res.end();
    }
  }
  return { handle, listener };
}

const own = (o, k) => (k !== undefined && Object.hasOwn(o, k) ? o[k] : undefined);

/** Writes to Taskiem with an API key that holds only "Business app: send answers". */
export function taskiem({ apiKey, url = "https://app.taskiem.ng" }) {
  async function call(method, path, body) {
    const r = await fetch(url + path, { method, headers: { Authorization: `Bearer ${apiKey}`, "Content-Type": "application/json" }, body: body && JSON.stringify(body) });
    const words = await r.text();
    if (!r.ok) throw Object.assign(new Error(`Taskiem answered ${r.status}: ${words}`), { status: r.status, retryAfter: Number(r.headers.get("retry-after")) || undefined });
    return words ? JSON.parse(words) : undefined;
  }
  return {
    /** The answer to a request you answered with wait(). */
    answerLater: (request, answer) => call("POST", `/v1/app/answers/${encodeURIComponent(request)}`, answer),
    /** A message: {customer, id, kind, answer}. The same id again is shown once. */
    tell: (message) => call("POST", "/v1/app/tell", message),
    payment: (payment) => call("GET", `/v1/app/payments/${encodeURIComponent(payment)}`),
    /** Sends money back; ref is your own number for it. */
    refund: (payment, ref, kobo) => call("POST", `/v1/app/payments/${encodeURIComponent(payment)}/refund`, { ref, ...(kobo && { amount_kobo: kobo }) }),
    /** Asks for one payment of an agreement whose payments you start: {agreement, amount_kobo, ref, for, on}. */
    collect: (payment) => call("POST", "/v1/app/collect", payment),
    agreement: (agreement) => call("GET", `/v1/app/agreements/${encodeURIComponent(agreement)}`),
    endAgreement: (agreement) => call("POST", `/v1/app/agreements/${encodeURIComponent(agreement)}/end`),
  };
}
