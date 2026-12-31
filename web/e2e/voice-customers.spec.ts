import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Customers and parents by voice on the web (docs/spec/voice.md §35, V7;
// drawings v7-1 and v7-2): the business's customer chat with each voice
// note's Play, its words and how long it is kept, "Answered at once: …",
// the card An order in their words (Make the order, Change it) and, at a
// school, A promise to pay, in their words (Record the promise); the person's
// own chat with the business, with the notice said once, their note with
// Play and the quiet line "Sent to …: they answer this one themselves.";
// and Settings › Voice › Customers' voice notes. The business is the
// server's own; the e2e server has no speech service and no customer on
// WhatsApp, so the threads are stood in for here (the API's tests read
// customers' words for real: api/voice_customers_test.go).
// The threads' messages are minutes old. A time zone where it is between 6:00
// and 18:00 now keeps them on one day: just after midnight the older ones were
// "Yesterday", and the second day's line moved the note being hovered away.
const timezoneId = new Date().getUTCHours() < 12 ? "Etc/GMT-6" : "Etc/GMT+6";
test.use({ bypassCSP: true, viewport: { width: 390, height: 844 }, timezoneId });

const H = { "X-Taskiem-Request": "1" };
const SHOTS = process.env.V7_SHOTS;
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (route: Route, body: unknown, status = 200) => route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

/** A second of quiet, as a WAV the browser can play. */
function wav(): Buffer {
  const rate = 8000;
  const n = rate;
  const b = Buffer.alloc(44 + n);
  b.write("RIFF", 0);
  b.writeUInt32LE(36 + n, 4);
  b.write("WAVEfmt ", 8);
  b.writeUInt32LE(16, 16);
  b.writeUInt16LE(1, 20);
  b.writeUInt16LE(1, 22);
  b.writeUInt32LE(rate, 24);
  b.writeUInt32LE(rate, 28);
  b.writeUInt16LE(1, 32);
  b.writeUInt16LE(8, 34);
  b.write("data", 36);
  b.writeUInt32LE(n, 40);
  b.fill(128, 44);
  return b;
}

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@customers.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function axeBoth(page: Page, where: string, shot?: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (SHOTS && shot) await page.screenshot({ path: `${SHOTS}/${shot}-${scheme}.png` });
  }
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 844 });
    const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(over, `${where} at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

const ago = (min: number) => new Date(Date.now() - min * 60_000).toISOString();
const KEPT = "2027-01-06T10:00:00Z";
const DRAFT = "0192e2e0-0000-7000-8000-00000000d001";

/** A customer's thread and a parent's, as the server answers them. */
function staffWorld() {
  const ngozi = { id: "0192e2e0-0000-7000-8000-00000000f001", name: "Ngozi", phone: "+234 803 ••• 4567", last: "Is my order ready?", last_mine: false, last_at: ago(1), unread: 0, window_open: true, window_until: null, stopped: false, archived: false, line: "whatsapp" };
  const okafor = { ...ngozi, id: "0192e2e0-0000-7000-8000-00000000f002", name: "Mrs Okafor", phone: "+234 803 ••• 9911", last: "I go pay half Friday" };
  const messages: Record<string, Record<string, unknown>[]> = {
    [ngozi.id]: [
      // The once notice and answers on WhatsApp: the business's own messages.
      { id: "n0", mine: true, kind: "text", body: "Voice notes you send are kept 30 days so Mama Put can play them back.", sender_name: "Mama Put", sender: "system:voice", read_at: ago(9), created_at: ago(9) },
      {
        id: "n1", mine: false, kind: "media", body: "Voice note: Send me two jollof and one chapman to Akoka", read_at: ago(8), created_at: ago(8),
        voice: { seconds: 6, words: "Send me two jollof and one chapman to Akoka", state: "to_business", kept_until: KEPT, playable: true, answered: "" },
        suggested_order: { draft_id: DRAFT, lines: [{ name: "Jollof rice", qty: 2, price_kobo: 250_000, product_id: "p1" }, { name: "Chapman", qty: 1, price_kobo: 150_000, product_id: "p2" }], delivery: "Akoka", total_kobo: 650_000, ready: true },
      },
      { id: "n2", mine: false, kind: "media", body: "Voice note: Is my order ready?", read_at: ago(3), created_at: ago(3), voice: { seconds: 3, words: "Is my order ready?", state: "answered", kept_until: KEPT, playable: true, answered: "on its way with Bayo" } },
      { id: "n2a", mine: true, kind: "text", body: "OR-5K2Q is on its way with Bayo.", sender_name: "Mama Put", sender: "system:voice", read_at: null, created_at: ago(2.9) },
      // A typed question answered at once.
      { id: "n2b", mine: false, kind: "text", body: "how much I owe una", answered: "₦12,500 on 2 invoices", read_at: ago(2), created_at: ago(2) },
      // Over the month's voice minutes: kept, not put in words.
      { id: "n3", mine: false, kind: "media", body: "Voice note", read_at: ago(1), created_at: ago(1), voice: { seconds: 4, words: "", state: "not_worded", kept_until: KEPT, playable: true, answered: "" } },
    ],
    [okafor.id]: [
      { id: "k1", mine: false, kind: "media", body: "Voice note: Good morning, how much I still owe for Ada?", read_at: ago(9), created_at: ago(9), voice: { seconds: 4, words: "Good morning, how much I still owe for Ada?", state: "answered", kept_until: KEPT, playable: true, answered: "₦45,000, due 15 Dec" } },
      {
        id: "k2", mine: false, kind: "media", body: "Voice note: I go pay half Friday, the rest next week", read_at: ago(2), created_at: ago(2),
        voice: { seconds: 6, words: "I go pay half Friday, the rest next week", state: "to_business", kept_until: KEPT, playable: true, answered: "" },
        suggested_plan: { student_id: "s1", student_name: "Ada", owed_kobo: 4_500_000, parts: [{ amount_kobo: 2_250_000, on: "2026-12-11" }, { amount_kobo: 2_250_000, on: "2026-12-18" }] },
      },
    ],
  };
  const calls: { method: string; path: string; body: unknown }[] = [];
  // The order read from their words is an order draft of the thread's own.
  const draft = {
    id: DRAFT, chat_id: ngozi.id, message_id: "n1", status: "open", fulfilment: "delivery", address: "Akoka", delivery_kobo: 0, items_kobo: 650_000, total_kobo: 650_000, questions: 0, ready: true, version: 1, by_reader: true, created_at: ago(8), updated_at: ago(8),
    lines: [{ id: "l1", said: "two jollof", item_id: "p1", name: "Jollof rice", quantity: 2, price_kobo: 250_000 }, { id: "l2", said: "one chapman", item_id: "p2", name: "Chapman", quantity: 1, price_kobo: 150_000 }],
  };
  const handle = async (route: Route) => {
    const r = route.request();
    const path = new URL(r.url()).pathname;
    const method = r.method();
    const body = r.postData() ? r.postDataJSON() : undefined;
    if (method !== "GET") calls.push({ method, path, body });
    if (path === "/v1/customer-chats") return json(route, { chats: [ngozi, okafor] });
    if (path === "/v1/customer-chats/unread") return json(route, { chats: 0, messages: 0 });
    for (const c of [ngozi, okafor]) {
      const base = `/v1/customer-chats/${c.id}`;
      if (path === base) return json(route, c);
      if (path === `${base}/messages` && method === "GET") return json(route, { messages: messages[c.id], more: false });
      if (path === `${base}/read` || path === `${base}/typing`) return route.fulfill({ status: 204 });
      if (path === `${base}/orders` && method === "GET") return json(route, { orders: c.id === ngozi.id ? [draft] : [], zones: [], pay_page: false, items: [] });
      if (/\/messages\/[^/]+\/voice$/.test(path) && method === "DELETE") {
        const m = messages[c.id]?.find((x) => path.includes(`/messages/${x.id}/`));
        if (m) m.voice = { ...(m.voice as object), playable: false, kept_until: null };
        return route.fulfill({ status: 204 });
      }
      if (/\/messages\/[^/]+\/voice$/.test(path)) return route.fulfill({ status: 200, contentType: "audio/wav", body: wav() });
      if (path === `${base}/messages/n1/make_order`) {
        const m = messages[c.id]?.find((x) => x.id === "n1");
        if (m) m.suggested_order = { ...(m.suggested_order as object), made: { reference: "TK-7Q2R", order_status: "pending" } };
        return json(route, { order: { ...draft, status: "confirmed", reference: "TK-7Q2R", order_status: "pending" }, told: true });
      }
      if (path === `${base}/messages/k2/record_plan`) {
        const m = messages[c.id]?.find((x) => x.id === "k2");
        if (m) m.suggested_plan = { ...(m.suggested_plan as object), made: { plan_id: "pl1" } };
        return json(route, { plan: { id: "pl1" }, sent: {} });
      }
    }
    return route.fallback();
  };
  return { ngozi, okafor, calls, handle };
}

test("the business: each voice note with Play and its words, an order in their words, a promise to pay", async ({ page }) => {
  test.setTimeout(150_000);
  await signUp(page, `Mama Put ${letters()}`);
  const w = staffWorld();
  await page.route((u) => u.pathname.startsWith("/v1/customer-chats") || u.pathname.startsWith("/v1/order-drafts"), w.handle);

  await page.goto(`/chat?with=c-${w.ngozi.id}`);
  const pane = page.getByTestId("customer-pane");
  // The notice said once on WhatsApp: the business's own message.
  await expect(pane.getByTestId("customer-message").filter({ hasText: "Voice notes you send are kept 30 days so Mama Put can play them back." })).toBeVisible();
  const notes = pane.getByTestId("customer-voice");
  await expect(notes).toHaveCount(3);
  await expect(notes.nth(0)).toContainText("“Send me two jollof and one chapman to Akoka”");
  await expect(notes.nth(0).getByTestId("customer-voice-sub")).toHaveText("Voice note · kept to 6 Jan");
  // The words are not said twice ("Voice note: …" is the WhatsApp body).
  await expect(pane.getByText("Voice note: Send me two jollof")).toHaveCount(0);
  await expect(notes.nth(1).getByTestId("customer-voice-sub")).toHaveText("Answered at once: on its way with Bayo");
  await expect(notes.nth(2).getByTestId("customer-voice-sub")).toHaveText("Voice note · kept to 6 Jan · not put in words: this month's voice minutes are used up");
  await expect(pane.getByTestId("customer-answered")).toHaveText("Answered at once: ₦12,500 on 2 invoices");

  // Play: the kept recording, from the business's own route.
  const heard = page.waitForRequest((q) => q.url().endsWith(`/v1/customer-chats/${w.ngozi.id}/messages/n2/voice`));
  await notes.nth(1).getByRole("button", { name: "Play the voice note from Ngozi" }).click();
  await heard;

  const card = pane.getByTestId("voice-order");
  await expect(card.getByRole("heading", { name: "An order in their words" })).toBeVisible();
  await expect(card).toContainText("2 × Jollof rice · 1 × Chapman · delivery to Akoka · ₦6,500");
  await axeBoth(page, "the business's customer thread", "the-business-an-order-in-their-words");

  // Change it: its own order draft, in the order form above the box; nothing
  // ordered. Until then the form is folded, so it does not cover the thread.
  const fold = page.getByTestId("customer-order").locator(".customer-order-fold");
  await expect(fold).toHaveAttribute("aria-expanded", "false");
  await card.getByTestId("voice-change-order").click();
  await expect(fold).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByTestId("customer-orders")).toContainText("Jollof rice");
  await expect(page.getByTestId("customer-orders")).toBeInViewport();
  expect(w.calls).toEqual([]);

  // A customer asks for it to be deleted: the recording goes, the words stay.
  const first = pane.getByTestId("customer-message").filter({ hasText: "Send me two jollof" });
  // Its menu, whatever lies over the bubble (the passkey line makes the
  // thread short enough for the orders and the day to cover it).
  await first.locator(".bubble-chevron").dispatchEvent("click");
  await page.getByTestId("chat-more").getByRole("button", { name: "Delete the recording" }).click();
  await page.getByTestId("confirm-ok").click();
  await expect(notes.nth(0).getByTestId("customer-voice-sub")).toHaveText("Voice note · not kept");
  await expect(notes.nth(0)).toContainText("“Send me two jollof and one chapman to Akoka”");
  expect(w.calls.filter((c) => c.method === "DELETE").map((c) => c.path)).toEqual([`/v1/customer-chats/${w.ngozi.id}/messages/n1/voice`]);

  // Make the order: once staff tap it.
  await card.getByTestId("voice-make-order").click();
  await page.getByTestId("confirm-ok").click();
  await expect(card.getByRole("status")).toHaveText("Order TK-7Q2R made");
  await expect(card.getByTestId("voice-make-order")).toHaveCount(0);
  expect(w.calls.filter((c) => c.path.endsWith("/n1/make_order"))).toHaveLength(1);

  // A school's parent: answered at once, and a promise to pay for the bursar.
  await page.goto(`/chat?with=c-${w.okafor.id}`);
  const promise = page.getByTestId("voice-promise");
  await expect(promise.getByRole("heading", { name: "A promise to pay, in their words" })).toBeVisible();
  await expect(promise).toContainText("₦22,500 on Fri 11 Dec · ₦22,500 the week after");
  await expect(page.getByTestId("customer-voice-sub").first()).toHaveText("Answered at once: ₦45,000, due 15 Dec");
  await axeBoth(page, "a parent's thread with a promise", "the-bursar-a-promise-in-their-words");
  // Reply goes to the box; Record the promise makes the plan.
  await promise.getByRole("button", { name: "Reply" }).click();
  await expect(page.locator("#customer-text")).toBeFocused();
  await promise.getByTestId("voice-record-promise").click();
  await expect(promise.getByRole("status")).toHaveText("Recorded as a payment plan");
  expect(w.calls.filter((c) => c.path.endsWith("/k2/record_plan"))).toHaveLength(1);
});

test("Make the order sends the version shown; a changed draft is said and read again; a recording the customer deleted; a reply's time clear of its words", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page, `Mama Put ${letters()}`);
  const w = staffWorld();
  const id = w.ngozi.id;
  let version = 1;
  const sent: unknown[] = [];
  await page.route(
    (u) => u.pathname.startsWith("/v1/customer-chats") || u.pathname.startsWith("/v1/order-drafts"),
    async (route) => {
      const r = route.request();
      const path = new URL(r.url()).pathname;
      if (path === `/v1/customer-chats/${id}/messages/n1/make_order`) {
        const body = r.postDataJSON() as { version?: number };
        sent.push(body);
        // The customer said more after the card was drawn: version 2 now.
        if (body.version !== version) return json(route, { error: "draft_changed", message: "The order changed since you saw it: look at it again." }, 409);
        return json(route, { order: { reference: "TK-7Q2R" }, told: true });
      }
      if (path === `/v1/customer-chats/${id}/messages` && r.method() === "GET") {
        const messages = [
          { id: "n1", mine: false, kind: "media", body: "Voice note", read_at: ago(8), created_at: ago(8),
            voice: { seconds: 6, words: "Send me two jollof", state: "to_business", kept_until: KEPT, playable: true, answered: "" },
            suggested_order: { draft_id: DRAFT, version, lines: [{ name: "Jollof rice", qty: version === 1 ? 2 : 3, price_kobo: 250_000, product_id: "p1" }], total_kobo: (version === 1 ? 2 : 3) * 250_000, ready: true } },
          // The customer replied DELETE on WhatsApp: the recording is gone, the words stay.
          { id: "n5", mine: false, kind: "media", body: "Voice note", read_at: ago(6), created_at: ago(6),
            voice: { seconds: 4, words: "Bring am quick", state: "to_business", kept_until: null, playable: false, answered: "", deleted_by: "customer" } },
          { id: "n6", mine: true, kind: "text", body: "Okay", sender_name: "Mama Put", sender: "u1", delivery: "read", read_at: ago(1), created_at: ago(1) },
        ];
        return json(route, { messages, more: false });
      }
      return w.handle(route);
    },
  );
  await page.goto(`/chat?with=c-${id}`);
  const pane = page.getByTestId("customer-pane");
  const card = pane.getByTestId("voice-order");
  await expect(card).toContainText("2 × Jollof rice");
  // Drawn at version 1; the customer adds one before staff tap it.
  version = 2;
  await card.getByTestId("voice-make-order").click();
  await page.getByTestId("confirm-ok").click();
  await expect(card.getByTestId("voice-order-changed")).toHaveText("The order changed since you saw it: look at it again.");
  // Read again: the card shows what the draft is now, and nothing was made.
  await expect(card).toContainText("3 × Jollof rice");
  await expect(card.getByTestId("voice-make-order")).toBeVisible();
  await card.getByTestId("voice-make-order").click();
  await page.getByTestId("confirm-ok").click();
  await expect(card.getByRole("status")).toHaveText("Order TK-7Q2R made");
  expect(sent).toEqual([{ version: 1 }, { version: 2 }]);

  const deleted = pane.getByTestId("customer-voice").filter({ hasText: "Bring am quick" });
  await expect(deleted.getByTestId("customer-voice-sub")).toHaveText("Voice note · recording deleted by the customer");
  await expect(deleted.getByRole("button", { name: /^Play/ })).toHaveCount(0);

  // A one-line reply: its time and ticks sit beside the words, never on them.
  const reply = pane.getByTestId("customer-message").filter({ hasText: "Okay" });
  const clear = async () =>
    reply.evaluate((b) => {
      const text = b.querySelector(".text");
      const stamp = b.querySelector(".stamp");
      if (!text || !stamp) return "missing";
      // The words' own boxes (not the gap left for the time).
      const words: DOMRect[] = [];
      const walk = document.createTreeWalker(text, NodeFilter.SHOW_TEXT);
      for (let n = walk.nextNode(); n; n = walk.nextNode()) {
        const range = document.createRange();
        range.selectNodeContents(n);
        words.push(...[...range.getClientRects()].filter((r) => r.width > 0));
      }
      if (words.length === 0) return "no words";
      const s = stamp.getBoundingClientRect();
      const hit = words.find((r) => r.right > s.left + 0.5 && r.left < s.right - 0.5 && r.bottom > s.top + 0.5 && r.top < s.bottom - 0.5);
      return hit ? `words ${Math.round(hit.left)}–${Math.round(hit.right)} under the time ${Math.round(s.left)}–${Math.round(s.right)}` : "clear";
    });
  await expect.poll(clear).toBe("clear");
  await axeBoth(page, "a changed order, a deleted recording, a short reply", "fix-the-business-thread");
});

// The person's side drawn from stand-ins, as customer-chat.spec.ts does.
const PERSON = {
  tenant_id: null,
  personal: true,
  roles: [],
  permissions: [],
  auth_method: "phone",
  user: { id: "0192e2e0-0000-7000-8000-00000000c001", email: "p@phone.taskiem.invalid", email_placeholder: true, name: "Ngozi Eze", phone: "+2348031234567" },
  businesses: [],
};

test("the person's own chat: the notice once, their note with Play, answered at once, or sent to the business", async ({ page }) => {
  test.setTimeout(120_000);
  const chat = {
    id: "c1", business: "b1", name: "Ada Stores", last: "Abeg I go pay Friday", last_mine: true, last_at: ago(1), unread: 0, muted: false, archived: false, blocked: false, blocked_you: false,
    offers: "no", ask_offers: false, typing: false, hours: { open: true, line: "Usually answers in a day" }, lines: ["app"],
    voice_notice: "Voice notes you send are kept 30 days so Ada Stores can play them back.",
  };
  const messages = [
    { id: "m0", mine: false, kind: "text", body: "Hello, what can we get you?", sender_name: "Ada", read_at: ago(10), created_at: ago(10) },
    { id: "m1", mine: true, kind: "media", body: "Voice note", attachment: { kind: "voice", type: "audio/ogg", size: 9000 }, read_at: ago(7), created_at: ago(8), voice: { seconds: 2, words: "How much I owe una?", state: "answered", kept_until: KEPT, playable: true, answered: "You owe Ada Stores ₦12,500", quiet: "" } },
    {
      id: "m2", mine: false, kind: "card", body: "You owe Ada Stores ₦12,500", read_at: null, created_at: ago(7),
      card: { type: "answer", title: "You owe Ada Stores ₦12,500", lines: ["INV-0042 · 2 Dec · ₦8,000", "INV-0047 · 5 Dec · ₦4,500"], status: "owed", total_kobo: 1_250_000, url: "https://pay.example.test/ada", label: "Pay ₦12,500" },
    },
    { id: "m3", mine: true, kind: "media", body: "Voice note", attachment: { kind: "voice", type: "audio/ogg", size: 9000 }, read_at: null, created_at: ago(1), voice: { seconds: 5, words: "Abeg I go pay Friday", state: "to_business", kept_until: KEPT, playable: true, answered: "", quiet: "Sent to Ada Stores: they answer this one themselves." } },
  ];
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", (r) => json(r, PERSON));
  await page.route("**/v1/me/invitations", (r) => json(r, { invitations: [] }));
  await page.route("**/v1/me/addresses", (r) => json(r, { addresses: [] }));
  await page.route(/\/v1\/me\/orders(\?|$)/, (r) => json(r, { orders: [], next: null, waiting_count: 0 }));
  await page.route("**/v1/me/push/key", (r) => json(r, { public_key: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U" }));
  await page.route(/\/v1\/me\/(chats|conversations)(\/|$|\?)/, async (route) => {
    const r = route.request();
    const path = new URL(r.url()).pathname;
    if (path === "/v1/me/chats") return json(route, { chats: [chat], unread: 0 });
    if (path === "/v1/me/conversations") return json(route, { chats: [{ ...chat, kind: "business", business_id: chat.business }], unread: 0, requests: 0 });
    if (path === "/v1/me/chats/c1") return json(route, chat);
    if (path === "/v1/me/chats/c1/messages") return json(route, { messages, more: false });
    if (path.endsWith("/read") || path.endsWith("/typing")) return route.fulfill({ status: 204 });
    if (path === "/v1/me/chats/c1/orders") return json(route, { orders: [] });
    if (path === "/v1/me/chats/c1/tools") return json(route, { tools: [] });
    if (/\/messages\/[^/]+\/voice$/.test(path)) return route.fulfill({ status: 200, contentType: "audio/wav", body: wav() });
    return route.fallback();
  });

  await page.goto("/you");
  await page.getByTestId("person-chat").click();
  await expect(page.getByTestId("voice-notice")).toHaveText("Voice notes you send are kept 30 days so Ada Stores can play them back.");
  const mine = page.getByTestId("customer-voice");
  await expect(mine).toHaveCount(2);
  await expect(mine.nth(0)).toContainText("“How much I owe una?”");
  await expect(mine.nth(0).getByTestId("customer-voice-sub")).toHaveText("Answered at once");
  await expect(mine.nth(1).getByTestId("customer-voice-sub")).toHaveText("Kept to 6 Jan");
  // Their own copy, from their own route; no second player for the file.
  await expect(page.locator("audio.chat-voice")).toHaveCount(0);
  const heard = page.waitForRequest((q) => q.url().endsWith("/v1/me/chats/c1/messages/m3/voice"));
  await mine.nth(1).getByRole("button", { name: "Play your voice note" }).click();
  await heard;
  // The answer from the business: a card, with Pay.
  const answer = page.getByTestId("answer-card");
  await expect(answer).toContainText("You owe Ada Stores ₦12,500");
  await expect(answer).toContainText("INV-0047 · 5 Dec · ₦4,500");
  await expect(answer.getByRole("link", { name: /^Pay ₦12,500/ })).toHaveAttribute("href", "https://pay.example.test/ada");
  await expect(answer).toContainText("Answered at once, from your invoices");
  // The notice, once, above their first voice note.
  await expect(page.getByTestId("voice-notice")).toHaveCount(1);
  // A note that is not their own question: the quiet line, once.
  const quiet = page.getByTestId("voice-to-staff");
  await expect(quiet).toHaveCount(1);
  await expect(quiet).toContainText("Sent to Ada Stores: they answer this one themselves.");
  await expect(quiet).toContainText("Not a question about your orders or invoices");
  await axeBoth(page, "the person's own chat", "the-person-s-own-chat");
});

test("Settings › Voice › Customers' voice notes: kept, told, their own questions on or off, counted", async ({ page }) => {
  test.setTimeout(90_000);
  await signUp(page, `Ada Stores ${letters()}`);
  const puts: Record<string, unknown>[] = [];
  let customers = { answer_at_once: true, keep_days: 30 };
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() === "PUT") {
      const b = route.request().postDataJSON() as { customers?: { answer_at_once: boolean; keep_days: number } };
      puts.push(b);
      if (b.customers) customers = { ...customers, ...b.customers };
      return json(route, {});
    }
    return json(route, { on: true, available: true, at_once: true, keep_days: 30, big_figure_kobo: null, big_figure_learnt_kobo: 5_000_000, remind_evening: true, bring_back: true, customers });
  });
  await page.goto("/settings/voice");
  const sec = page.getByTestId("voice-customers");
  await expect(sec.getByRole("heading", { name: "Customers’ voice notes" })).toBeVisible();
  await sec.scrollIntoViewIfNeeded();
  await expect(sec.getByLabel("Keep customers’ voice notes for")).toHaveValue("30");
  await expect(sec.getByTestId("voice-customers-told")).toContainText("“Voice notes you send are kept 30 days so we can play them back.”");
  const answer = sec.getByRole("checkbox", { name: "Answer their own questions at once" });
  await expect(answer).toBeChecked();
  await axeBoth(page, "Settings › Voice with customers", "settings-customers-voice-notes");
  // Saved, then shown off: the box follows the answer.
  await answer.click();
  await expect(answer).not.toBeChecked();
  expect(puts.at(-1)?.customers).toEqual({ answer_at_once: false, keep_days: 30 });
  // Kept longer: the business's own choice of 30, 90 days or a year.
  await sec.getByLabel("Keep customers’ voice notes for").selectOption("90");
  await expect.poll(() => puts.at(-1)?.customers).toEqual({ answer_at_once: false, keep_days: 90 });
  await expect(sec.getByTestId("voice-customers-told")).toContainText("kept 90 days");
});
