import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The other ways to order from a business (docs/spec/business-links.md
// §16.13): the Taskiem chat's slips of orders typed or said (one, with Pay
// later, several, not connected, which of several, to pay), automatic
// reorders on their approval, an order the seller writes (its form, the
// buyer's card and page), Approve and send, and the page a chat app's Pay
// from wallet opens. The answers are fixtures of the API's shapes
// (api/taskiem_chat_buy_test.go and api/link_pay_how_test.go check the real
// ones). Every state passes axe in both themes.
test.use({ bypassCSP: true });
test.setTimeout(150_000);

const SHOTS = process.env.SHOTS;
const H = { "X-Taskiem-Request": "1" };
const BILL = "0192e2e0-0000-7000-8000-0000000b2111";
const uid = () => Math.random().toString(36).slice(2, 10);
const letters = () => uid().replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function page(browser: Browser, name: string, width = 1080, height = 860) {
  const p = await (await browser.newContext({ viewport: { width, height }, deviceScaleFactor: 2, reducedMotion: "reduce", serviceWorkers: "block", bypassCSP: true })).newPage();
  const r = await p.request.post("/v1/signup", { headers: H, data: { tenant: name, email: `${letters()}-${uid()}@buyslip.test`, name: "Ada Owner", password: "correct horse battery" } });
  expect(r.status(), await r.text()).toBe(201);
  await p.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  await p.route("**/v1/chat/stream", (x) => x.abort("connectionfailed"));
  await p.route("**/v1/chat-alerts", (x) => x.fulfill(json({ alerts: [] })));
  return p;
}

/** Axe in both themes, and pictures for a person when asked (SHOTS). */
async function look(p: Page, name: string, el?: string) {
  for (const s of ["light", "dark"] as const) {
    await p.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, s);
    await p.waitForTimeout(300);
    const vs = await axe(p);
    expect(vs, describe(`${name} (${s})`, vs)).toEqual([]);
    if (SHOTS) {
      const path = `${SHOTS}/${name}-${s}.png`;
      if (el) await p.locator(el).first().screenshot({ path });
      else await p.screenshot({ path });
    }
  }
  await p.evaluate(() => delete document.documentElement.dataset.theme);
  const w = p.viewportSize()?.width ?? 0;
  if (w < 500) expect(await p.evaluate(() => document.documentElement.scrollWidth), name).toBeLessThanOrEqual(w);
}

const at = (m: number) => new Date(Date.now() - (60 - m) * 60_000).toISOString();
const tomorrow = () => {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  d.setHours(10, 42, 0, 0);
  return d.toISOString();
};
type Json = Record<string, unknown>;
const NOW = { now: true, default: "now" };
const BOTH = { now: true, later: { terms_days: 14, limit_kobo: 100_000_000, left_kobo: 62_000_000 }, default: "now" };
const rice = { item_id: "r", item: "Rice, 25kg bag", unit: "bag", quantity: 10, cost_kobo: 3_950_000, received: 0 };
const tissue = { item_id: "t", item: "Toilet tissue, 48 rolls", quantity: 2, cost_kobo: 900_000, received: 0 };
const purchase = (reference: string, supplier: string, line: typeof tissue, more: Json = {}): Json => ({
  id: reference, reference, supplier_id: "s", supplier, lines: [line], total_kobo: line.quantity * line.cost_kobo, status: "drafted", drafted_by: "user:x", approved_by: null, sent_at: null, confirmed_at: null, confirmed_how: null,
  counter: null, counter_at: null, received_at: null, cancelled_at: null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: at(1), link_id: "l1", pay_ways: NOW, ...more,
});
const DANGOTE = (more: Json = {}) => purchase("P-7QX4KD", "Dangote Stores", rice, more);
const BRIGHT = (more: Json = {}) => purchase("P-9KD2LM", "BrightMart", tissue, more);
const item = (order: Json, more: Json = {}) => ({ order, state: "drafted", business_link: "l1", connected: true, may_pay: true, ...more });
const msg = (id: number, text: string, more: Json = {}): Json => ({ id: `0192e2e0-0000-7000-8000-${String(id).padStart(12, "0")}`, channel: "web", inbound: false, kind: "text", text, created_at: at(id), ...more });
const typed = msg(1, "order 10 bags of rice from Dangote", { inbound: true });
const BUTTONS = [{ id: "b1", title: "Send order" }, { id: "b2", title: "Cancel" }];
const bill = (more: Json = {}) => ({
  id: BILL, link: BILL, supplier: BILL, supplier_name: "Dangote Stores", reference: "INV-0008", lines: [{ description: "Rice, 25kg bag", quantity: 10, unit_kobo: 3_950_000 }], amount_kobo: 39_500_000, paid_kobo: 0, due_kobo: 39_500_000, status: "open",
  allow_part_payments: false, disputed: false, declared_paid_kobo: 0, paying_kobo: 0, sent_kobo: 0, uncounted_kobo: 0, ways_to_pay: ["transfer", "taskiem", "wallet_now"], transfer: null, pay_by: tomorrow(),
  pay_now: { route: "wallet", fee_kobo: 0, arrives: "now", note: "Taskiem wallet to Taskiem wallet · Free · Arrives at once", step_up: ["pin", "fingerprint", "passkey"] }, mirrored_at: at(1), created_at: at(1), ...more,
});
async function bills(p: Page) {
  await p.route(new RegExp(`/v1/bills/${BILL}`), (r) => r.fulfill(json(bill())));
  await p.route("**/v1/payments/balance", (r) => r.fulfill(json({ from: "wallet", available_kobo: 98_650_000, wallet: true, quotes_fee: true })));
}

/** The Taskiem chat with these messages: what is said, and what answers. */
async function taskiem(p: Page, first: Json[]) {
  const chat = { messages: first, said: [] as Json[], answer: (() => []) as (said: Json) => Json[] };
  await p.route(/\/v1\/taskiem-chat(\?.*)?$/, async (r) => {
    if (r.request().method() === "POST") {
      const body = r.request().postDataJSON() as Json;
      chat.said.push(body);
      return r.fulfill(json({ messages: chat.answer(body) }));
    }
    return r.fulfill(json({ messages: new URL(r.request().url()).searchParams.get("after") ? [] : chat.messages }));
  });
  await p.goto("/chat?with=taskiem");
  await expect(p.getByTestId("taskiem-pane")).toBeVisible();
  return chat;
}
const PANE = '[data-testid="taskiem-pane"]';

for (const width of [1080, 390])
  test(`an order typed is a slip: Send order, and it says it is sent (${width})`, async ({ browser }) => {
    const p = await page(browser, "Ada's Kitchen", width, 760);
    const asked = msg(2, "Order P-7QX4KD…", { buttons: BUTTONS, purchase: { kind: "confirm", answer: "yes:q1", orders: [item(DANGOTE(), { deliver_to: "14 Bode Thomas Street, Surulere" })] } });
    const chat = await taskiem(p, [typed, asked]);
    const slip = p.getByTestId("chat-buy");
    await expect(slip).toContainText("Order to Dangote Stores");
    await expect(slip.getByRole("heading")).toHaveText("₦395,000");
    await expect(slip).toContainText("10 × Rice, 25kg bag");
    await expect(slip).toContainText("You pay once they accept");
    await expect(slip).toContainText("To 14 Bode Thomas Street, Surulere");
    await expect(slip.getByRole("radio")).toHaveCount(0);
    await look(p, `slip-${width}`, PANE);
    chat.answer = () => [{ ...asked, buttons: undefined, purchase: { kind: "confirm", orders: [item(DANGOTE({ status: "sent", seller_status: "received", pay: { how: "now" } }), { state: "sent" })] } }];
    await slip.getByRole("button", { name: "Send order P-7QX4KD" }).click();
    await expect(slip.getByRole("status")).toHaveText("Sent");
    await expect(slip.getByRole("button")).toHaveCount(0);
    await expect(slip.getByRole("link", { name: "View order P-7QX4KD" })).toHaveAttribute("href", "/purchases/P-7QX4KD");
    expect(chat.said).toEqual([{ reply: "yes:q1", on: asked.id }]);
    // A press says nothing of the person's own.
    await expect(p.getByTestId("taskiem-message")).toHaveCount(1);
    await look(p, `slip-sent-${width}`, PANE);
  });

test("where the seller lets us, Pay later is chosen on the slip, and a yes typed sends it so", async ({ browser }) => {
  const p = await page(browser, "Ada's Kitchen", 360, 760);
  const asked = msg(2, "Order…", { buttons: BUTTONS, purchase: { kind: "confirm", answer: "yes:q1", orders: [item(DANGOTE({ pay_ways: BOTH }))] } });
  const chat = await taskiem(p, [typed, asked]);
  const slip = p.getByTestId("chat-buy");
  await expect(slip.getByRole("radio", { name: /Pay now/ })).toBeChecked();
  await expect(slip).toContainText("₦620,000 left to use · 14 days to pay");
  await look(p, "slip-later", PANE);
  await slip.getByRole("radio", { name: /Pay later/ }).check();
  chat.messages = [typed, { ...asked, buttons: undefined, purchase: { kind: "confirm", orders: [item(DANGOTE({ status: "sent", later: { terms_days: 14 } }), { state: "sent" })] } }];
  chat.answer = () => [msg(3, "yes", { inbound: true }), msg(4, "Sent to Dangote Stores.")];
  await p.getByRole("textbox", { name: "Message" }).fill("yes");
  await p.keyboard.press("Enter");
  await expect.poll(() => chat.said).toEqual([{ text: "yes", reply: "yes:q1:later" }]);
  // The slip before it follows.
  await expect(slip).toContainText("Sent");
  await expect(slip).toContainText("You pay later, in 14 days");
});

test("several orders on one slip, each with how it is paid; cancelled in one press", async ({ browser }) => {
  const p = await page(browser, "Ada's Kitchen", 390, 900);
  const orders = [item(DANGOTE({ pay_ways: BOTH })), item(BRIGHT(), { connected: false })];
  const asked = msg(2, "Two orders…", { heard: { words: "ten bags of rice from Dangote and two tissue from BrightMart", note: "Voice notes are in beta, so please check this." }, buttons: BUTTONS, purchase: { kind: "confirm", answer: "yes:q1", orders } });
  const chat = await taskiem(p, [asked]);
  const slip = p.getByTestId("chat-buy");
  await expect(slip).toContainText("2 orders, one for each business");
  await expect(slip.getByRole("heading")).toHaveText("₦413,000");
  await expect(slip.getByTestId("taskiem-heard")).toBeVisible();
  await expect(slip).toContainText("please check this");
  await expect(slip.getByTestId("buy-from").nth(1)).toContainText("Not connected yet");
  await slip.getByRole("radiogroup", { name: "How will you pay Dangote Stores?" }).getByRole("radio", { name: /Pay later/ }).check();
  await look(p, "slip-two", PANE);
  await expect(slip.getByRole("button", { name: /Send both/ })).toBeVisible();
  chat.answer = () => [{ ...asked, buttons: undefined, purchase: { kind: "confirm", orders: orders.map((o) => ({ ...o, state: "cancelled" })) } }];
  await slip.getByRole("button", { name: "Cancel these orders" }).click();
  await expect(slip.getByRole("status")).toHaveText("Cancelled");
  await expect(slip.getByRole("link", { name: "View P-9KD2LM" })).toBeVisible();
  expect(chat.said).toEqual([{ reply: "cancel", on: asked.id }]);
  await look(p, "slip-two-cancelled", PANE);
});

test("a business not connected yet, and which of several was meant", async ({ browser }) => {
  const p = await page(browser, "Ada's Kitchen", 1080, 900);
  const which = msg(2, "Which BrightMart?\nPick one.", { purchase: { kind: "which", shops: [{ id: "pick:1", name: "BrightMart", area: "Yaba, Lagos" }, { id: "pick:2", name: "BrightMart Express", area: "Ikeja, Lagos" }] } });
  const chat = await taskiem(p, [msg(1, "order 2 cartons of tissue from BrightMart", { inbound: true }), which]);
  const slip = p.getByTestId("chat-buy");
  await expect(slip.first().getByRole("heading")).toHaveText("Which BrightMart?");
  await look(p, "slip-which", PANE);
  chat.answer = () => [
    { ...which, purchase: { kind: "which", shops: [{ name: "BrightMart", area: "Yaba, Lagos" }, { name: "BrightMart Express", area: "Ikeja, Lagos" }] } },
    msg(3, "Order…", { buttons: BUTTONS, purchase: { kind: "confirm", answer: "yes:q2", orders: [item(BRIGHT(), { connected: false, category: "Supermarket", area: "Yaba, Lagos" })] } }),
  ];
  await slip.getByRole("button", { name: /BrightMart Yaba/ }).click();
  await expect(slip).toHaveCount(2);
  expect(chat.said).toEqual([{ reply: "pick:1", on: which.id }]);
  await expect(slip.first().getByRole("button", { name: /BrightMart Yaba/ })).toBeDisabled();
  await expect(slip.nth(1)).toContainText("You are not connected yet");
  await expect(slip.nth(1)).toContainText("Supermarket · Yaba, Lagos");
  await expect(slip.nth(1)).toContainText("Shop prices, paid once they accept. They see your business’s name and this order, and a chat with them opens.");
  await look(p, "slip-shop", PANE);
});

test("one they accepted is paid from its slip; staff see who is asked", async ({ browser }) => {
  const p = await page(browser, "Ada's Kitchen", 390, 800);
  await bills(p);
  const accepted = DANGOTE({ status: "confirmed", seller_status: "accepted", pay_ways: undefined, pay: { how: "now", by: tomorrow(), bill: BILL } });
  await taskiem(p, [
    msg(1, "To pay", { purchase: { kind: "pay", orders: [item(accepted, { state: "to_pay", ordered_by: "Tunde" })] } }),
    msg(2, "To pay", { purchase: { kind: "pay", orders: [item(BRIGHT({ status: "confirmed", pay: { how: "now", by: tomorrow() } }), { state: "to_pay", may_pay: false, asked: ["Musa"] })] } }),
    msg(3, "Paid", { purchase: { kind: "pay", orders: [item(BRIGHT({ id: "p3", reference: "P-3", status: "confirmed", pay: { how: "now", paid_at: at(3), paid_how: "wallet" } }), { state: "paid" })] } }),
  ]);
  const slip = p.getByTestId("chat-buy");
  await expect(slip.first()).toContainText("Tunde ordered 10 × Rice, 25kg bag");
  await expect(slip.first()).toContainText("To pay");
  await expect(slip.first()).toContainText("Pay by 10:42 tomorrow, or it cancels itself");
  await expect(slip.nth(1)).toContainText("Musa is asked to pay, by 10:42 tomorrow");
  await expect(slip.nth(1).getByRole("button")).toHaveCount(0);
  await expect(slip.nth(2)).toContainText("Paid from your wallet. They are preparing it");
  await look(p, "slip-to-pay", PANE);
  await slip.first().getByRole("button", { name: /Pay by transfer/ }).click();
  const sheet = p.getByTestId("order-pay-sheet");
  await expect(sheet).toContainText("Dangote Stores accepted your order");
  await p.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
  await slip.first().getByRole("button", { name: /Pay from wallet/ }).click();
  await expect(sheet.getByTestId("pay-pin")).toBeVisible();
});

test("automatic reorders: each supplier's order and how it is paid, then what became of each", async ({ browser }) => {
  const p = await page(browser, "Ada's Kitchen", 390, 860);
  const reorder = (st?: string) => ({
    when: "Every morning", items: 3, total_kobo: 43_100_000, not_listed: "Tomato paste, carton",
    orders: [
      { business: "Dangote Stores", lines: [{ name: "Rice, 25kg bag", quantity: 10 }, { name: "Vegetable oil, 5L", quantity: 6 }], total_kobo: 41_300_000, pay: "later", terms_days: 14, left_kobo: 62_000_000, status: st },
      { business: "BrightMart", lines: [{ name: "Toilet tissue, 48 rolls", quantity: 2 }], total_kobo: 1_800_000, pay: "now", status: st },
    ],
  });
  const card = (state: string, st?: string) => msg(1, "Approve…", { approval: { run_id: "r1", step_id: "approve", step_name: "Approve the orders", workflow: "Reorder from linked suppliers", state, expires_at: tomorrow(), reorder: reorder(st) } });
  const chat = await taskiem(p, [card("open")]);
  await p.route("**/v1/approvals/r1/approve", (r) => r.fulfill(json({ status: "approved" })));
  const slip = p.getByTestId("chat-approval");
  await expect(slip).toContainText("Approve these orders?");
  await expect(slip).toContainText("Reorder from your suppliers · 3 low items");
  await expect(slip.getByTestId("reorder-from").first()).toContainText("Pay later: 14 days, ₦620,000 left");
  await expect(slip.getByTestId("reorder-from").nth(1)).toContainText("You pay once they accept");
  await expect(slip).toContainText("No supplier for Tomato paste, carton");
  await look(p, "reorder", PANE);
  chat.messages = [card("approved", "sent")];
  await slip.getByRole("button", { name: "Approve" }).click();
  await expect(slip.getByRole("status")).toHaveText("Approved");
  await expect(slip).toContainText("Dangote Stores: going now, paid in 14 days");
  await expect(slip).toContainText("Dangote Stores: sent, paid in 14 days", { timeout: 10_000 });
  await expect(slip).toContainText("BrightMart: sent, paid once they accept");
  await look(p, "reorder-approved", PANE);
});

test("an order they wrote for us: confirmed and paid on its page, or paid later", async ({ browser }) => {
  const p = await page(browser, "Rivers Foods", 390, 900);
  await bills(p);
  let pay_ways: Json = NOW;
  const sent: Json[] = [];
  const line = { ...tissue, id: "x1", item_id: "x1", treatment: "record", uses: 1, unconfirmed: true };
  const proposed = () => purchase("PO-0007", "Bayo Rice Mills", line, { id: "p1", seller_status: "proposed", pay_ways });
  let done = false;
  const confirmed = () => ({ ...proposed(), status: "confirmed", seller_status: "accepted", pay_ways: undefined, ...(pay_ways === NOW ? { pay: { how: "now", by: tomorrow(), bill: BILL } } : { later: { terms_days: 14 } }) });
  await p.route(/\/v1\/stock\/purchases\/p1(\/.*)?$/, (r) => {
    const path = new URL(r.request().url()).pathname;
    if (r.request().method() === "POST") {
      sent.push({ path, body: r.request().postDataJSON() });
      done = true;
    }
    if (path.endsWith("/deliver-to")) return r.fulfill(json({ address: "14 Bode Thomas Street, Surulere", phone: "", own: false }));
    return r.fulfill(json({ purchase: done ? confirmed() : proposed() }));
  });
  await p.goto("/purchases/p1");
  const card = p.getByTestId("purchase-confirm");
  await expect(card).toContainText("You pay as you confirm, by wallet or transfer. An order not paid in a day cancels itself, and nobody owes anything.");
  await expect(card.getByRole("button", { name: "Confirm and pay ₦18,000" })).toBeVisible();
  await look(p, "confirm-pay", '[data-testid="purchase-confirm"]');
  await card.getByRole("button", { name: "Confirm and pay ₦18,000" }).click();
  const sheet = p.getByTestId("order-pay-sheet");
  await expect(sheet).toContainText("You confirmed PO-0007 with Bayo Rice Mills");
  expect(sent[0]).toMatchObject({ path: "/v1/stock/purchases/p1/confirm-proposed", body: { pay: "now" } });
  await p.keyboard.press("Escape");

  // They let us pay later: chosen on the page.
  done = false;
  pay_ways = BOTH;
  await p.goto("/purchases/p1");
  await expect(card.getByRole("radio", { name: /Pay now/ })).toBeChecked();
  await expect(card).toContainText("As you confirm, by wallet or transfer");
  await look(p, "confirm-how", '[data-testid="purchase-confirm"]');
  await card.getByRole("radio", { name: /Pay later/ }).check();
  await expect(card).toContainText("The bill arrives here.");
  await card.getByRole("button", { name: "Confirm the order" }).click();
  await expect.poll(() => sent[1]).toMatchObject({ body: { pay: "later" } });
  await expect(p.getByText("Confirmed, and Bayo Rice Mills is told")).toBeVisible();
  await expect(sheet).toHaveCount(0);
});

test("the link a chat app gives opens the wallet once, on the order's page", async ({ browser }) => {
  const p = await page(browser, "Rivers Foods", 390, 860);
  await bills(p);
  await p.route("**/v1/stock/purchases/p1", (r) => r.fulfill(json({ purchase: DANGOTE({ id: "p1", status: "confirmed", seller_status: "accepted", pay_ways: undefined, pay: { how: "now", by: tomorrow(), bill: BILL } }) })));
  await p.goto("/purchases/p1?pay=wallet");
  const sheet = p.getByTestId("order-pay-sheet");
  await expect(sheet.getByTestId("pay-pin")).toBeVisible();
  await expect(p).toHaveURL(/\/purchases\/p1$/);
  await p.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
  await p.reload();
  await expect(p.getByTestId("purchase-pay")).toBeVisible();
  await expect(sheet).toHaveCount(0);
});

test("the seller's form says how they pay", async ({ browser }) => {
  const p = await page(browser, "Bayo Rice Mills", 1080, 900);
  await p.route("**/v1/stock", (r) => r.fulfill(json({ keeps_stock: true, catalogue: "products", items: [{ id: "i1", name: "Ofada rice, 25kg", unit: "bag" }] })));
  await p.route("**/v1/links", (r) => r.fulfill(json({ links: [{ id: "l1", name: "Rivers Foods", state: "active", role: "customer" }, { id: "l2", name: "Zaria Stores", state: "active", role: "customer" }], sent: [] })));
  await p.route("**/v1/trade-orders**", (r) => r.fulfill(json({ orders: [] })));
  await p.route("**/v1/pay-later", (r) => r.fulfill(json({ later: [{ link: "l1", business: "b", name: "Rivers Foods", no_limit: false, needs_limit: false, terms_days: 14, limit_kobo: 100_000_000, owed_kobo: 38_000_000, left_kobo: 62_000_000 }], now: [] })));
  await p.goto("/trade-orders");
  await p.getByRole("button", { name: /Draft an order/ }).first().click();
  const pays = p.getByTestId("written-pays");
  await expect(pays).toHaveText("Rivers Foods pays as they confirm, or in 14 days: they have ₦620,000 left to use.");
  await look(p, "draft-later", '[role="dialog"]');
  await p.getByLabel("Which business").selectOption("l2");
  await expect(pays).toHaveText("Zaria Stores pays as they confirm. If they have not paid in a day, the order cancels itself.");
});

test("Approve and send asks how, only where they let us pay later", async ({ browser }) => {
  const p = await page(browser, "Rivers Foods", 390, 860);
  const sent: Json[] = [];
  const list = [DANGOTE({ id: "a", reference: "PO-0012" }), BRIGHT({ id: "b", reference: "PO-0013", pay_ways: BOTH })];
  await p.route("**/v1/stock/purchases", (r) => r.fulfill(json({ purchases: list, more: false })));
  await p.route("**/v1/stock/purchases/*/send", (r) => {
    sent.push({ path: new URL(r.request().url()).pathname, body: r.request().postDataJSON() });
    return r.fulfill(json({ purchase: list[0] }));
  });
  await p.route("**/v1/stock", (r) => r.fulfill(json({ keeps_stock: true, catalogue: "products", items: [{ id: "i1", name: "Ofada rice, 25kg", unit: "bag" }] })));
  await p.goto("/storefront/stock");
  const row = p.getByTestId("purchase");
  await expect(row.first()).toContainText("You pay once they accept.");
  await expect(row.first()).not.toContainText("On its way");
  await expect(row.nth(1)).toContainText("Pay once they accept, or in 14 days.");
  await row.first().scrollIntoViewIfNeeded();
  await look(p, "supplies", '[data-testid="purchase"]');
  await row.first().getByRole("button", { name: /Approve and send/ }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]).toEqual({ path: "/v1/stock/purchases/a/send", body: {} });
  await row.nth(1).getByRole("button", { name: /Approve and send/ }).click();
  const sheet = p.getByTestId("ask-how-sheet");
  await expect(sheet).toContainText("Send PO-0013");
  await expect(sheet).toContainText("₦18,000 to BrightMart");
  await sheet.getByRole("radio", { name: /Pay later/ }).check();
  await look(p, "ask-how");
  await sheet.getByRole("button", { name: "Approve and send" }).click();
  await expect.poll(() => sent[1]).toEqual({ path: "/v1/stock/purchases/b/send", body: { pay: "later" } });
});
