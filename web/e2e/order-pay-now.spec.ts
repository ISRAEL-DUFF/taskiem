import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Paying for an order as soon as the seller accepts it (docs/spec/
// business-links.md, "Paying for an order now"): the choice on the review,
// the pay sheet that comes up when the order is accepted (wallet with a
// PIN, a transfer number, staff who ask), the cards on both sides through
// paid, not paid in time, cancelled and refunded, and the order's view.
// The two businesses are real and linked; serve.sh runs no Xenibase and no
// payments, so what the orders and bills say is served from fixtures of
// the API's shapes (api/link_pay_now_test.go checks the real ones). The
// chat, the review and the sheets pass axe in both themes.
test.use({ bypassCSP: true });
test.setTimeout(150_000);

const SHOTS = process.env.SHOTS;
const H = { "X-Taskiem-Request": "1" };
const BR = "Bayo Rice Mills";
const RF = "Rivers Foods";
const T = 5_600_000;
const BILL = "0192e2e0-0000-7000-8000-0000000b2110";
const uid = () => Math.random().toString(36).slice(2, 10);
const letters = () => uid().replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", { headers: H, data: { tenant, email: `${letters()}-${uid()}@paynow.test`, name: "Ada Owner", password: "correct horse battery" } });
  expect(r.status(), await r.text()).toBe(201);
}

async function theme(page: Page, s: "light" | "dark") {
  await page.evaluate((t) => {
    if (t === "dark") document.documentElement.dataset.theme = "dark";
    else delete document.documentElement.dataset.theme;
  }, s);
  await page.waitForTimeout(300);
}

/** Axe in both themes, and pictures for a person when asked (SHOTS). */
async function look(page: Page, name: string, el?: string) {
  for (const s of ["light", "dark"] as const) {
    await theme(page, s);
    const vs = await axe(page);
    expect(vs, describe(`${name} (${s})`, vs)).toEqual([]);
    if (SHOTS) {
      const path = `${SHOTS}/${name}-${s}.png`;
      if (el) await page.locator(el).first().screenshot({ path });
      else await page.screenshot({ path });
    }
  }
  await theme(page, "light");
  const w = page.viewportSize()?.width ?? 0;
  if (w < 500) expect(await page.evaluate(() => document.documentElement.scrollWidth), name).toBeLessThanOrEqual(w);
}

// The pages whose answers are changed on the way (linked, below). Their
// requests still under way when a test ends must not fail the next one.
const routed: Page[] = [];
test.afterEach(async () => {
  for (const p of routed.splice(0)) await p.unrouteAll({ behavior: "ignoreErrors" });
});

/** Our business and one linked with it, named on the page as drawn. */
async function linked(browser: Browser, side: "buyer" | "seller", width = 1080) {
  const them = side === "buyer" ? BR : RF;
  const stamp = letters();
  const other = await (await browser.newContext()).newPage();
  await signUp(other, `${them} ${stamp}`);
  const page = await (
    await browser.newContext({ viewport: { width, height: width < 500 ? 844 : 860 }, deviceScaleFactor: 2, reducedMotion: "reduce", serviceWorkers: "block", bypassCSP: true })
  ).newPage();
  await signUp(page, side === "buyer" ? RF : BR);
  await other.request.put("/v1/link-settings", { headers: H, data: { findable: true } });
  const found = await (await page.request.get(`/v1/links/search?q=${encodeURIComponent(`${them} ${stamp}`.toLowerCase())}`, { headers: H })).json();
  await page.request.post("/v1/links", { headers: H, data: { business: found.results[0].business, role: side === "buyer" ? "supplier" : "customer" } });
  const id = (await (await other.request.get("/v1/links", { headers: H })).json()).links[0].id as string;
  await other.request.post(`/v1/links/${id}/accept`, { headers: H });
  const conv = (await (await page.request.get("/v1/link-chats", { headers: H })).json()).conversations[0];
  await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  routed.push(page);
  for (const p of ["**/v1/link-chats", "**/v1/links", "**/v1/link-chats?*"])
    await page.route(p, async (r) => {
      if (r.request().method() !== "GET") return r.fallback();
      const x = await r.fetch();
      await r.fulfill({ response: x, body: (await x.text()).replaceAll(` ${stamp}`, "") });
    });
  await page.route("**/v1/chat/stream", (r) => r.abort("connectionfailed"));
  return { page, link: conv.link as string };
}

const at = (m: number) => new Date(Date.now() - (60 - m) * 60_000).toISOString();
const tomorrow = () => {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  d.setHours(10, 42, 0, 0);
  return d.toISOString();
};
let n = 0;
type Msg = Record<string, unknown>;
const card = (link: string, mine: boolean, m: number, doc: string, event: string, reference: string, pay: object): Msg => ({
  id: `0192e2e0-0000-7000-8000-${String(++n).padStart(12, "0")}`,
  link,
  mine,
  kind: "card",
  card: { doc, event, reference, id: reference, amount_kobo: T, pay: { how: "now", ...pay } },
  created_at: at(m),
  read_at: at(m),
});
const diary = (link: string, m: number, body: string): Msg => ({ id: `0192e2e0-0000-7000-8000-${String(++n).padStart(12, "0")}`, link, mine: true, kind: "diary", body, created_at: at(m), read_at: at(m) });

/** The conversation with these messages; `more` is what arrives next. */
async function chat(page: Page, link: string, msgs: Msg[], more: () => Msg[] = () => []) {
  await page.route(`**/v1/link-chats/${link}/messages**`, (r) =>
    r.request().method() === "GET" ? r.fulfill(json({ messages: new URL(r.request().url()).searchParams.get("after") ? more() : msgs })) : r.fallback(),
  );
  await page.goto(`/chat?with=${link}`);
  await expect(page.getByTestId("chat-pane")).toBeVisible();
}

const line = { id: "x1", item_id: "x1", item: "Ofada rice, 25kg", unit: "bag", quantity: 2, cost_kobo: 2_800_000, received: 0, seller_item_id: "rice" };
const purchase = (reference: string, pay: object, more: object = {}) => ({
  id: reference, reference, supplier_id: "sup", supplier: BR, lines: [line], total_kobo: T, status: "sent", drafted_by: "user:x", approved_by: null, sent_at: at(1), confirmed_at: null, confirmed_how: null, counter: null, counter_at: null,
  received_at: null, cancelled_at: null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: at(1), link_id: "l1", seller_status: "accepted", pay: { how: "now", ...pay }, ...more,
});
const bill = (more: object = {}) => ({
  id: BILL, link: BILL, supplier: BILL, supplier_name: BR, reference: "INV-0008", lines: [{ description: "Ofada rice, 25kg", quantity: 2, unit_kobo: 2_800_000 }], amount_kobo: T, paid_kobo: 0, due_kobo: T, status: "open",
  allow_part_payments: false, disputed: false, declared_paid_kobo: 0, paying_kobo: 0, sent_kobo: 0, uncounted_kobo: 0, ways_to_pay: ["transfer", "taskiem", "wallet_now"], transfer: null, pay_by: tomorrow(),
  pay_now: { route: "wallet", fee_kobo: 0, arrives: "now", note: "Taskiem wallet to Taskiem wallet · Free · Arrives at once", step_up: ["pin", "fingerprint", "passkey"] }, mirrored_at: at(1), created_at: at(1), ...more,
});

async function money(page: Page, b: () => object) {
  const sent: { path: string; body: unknown }[] = [];
  await page.route(new RegExp(`/v1/bills/${BILL}`), (r) => {
    const path = new URL(r.request().url()).pathname;
    if (r.request().method() === "POST") {
      sent.push({ path, body: r.request().postDataJSON() });
      if (path.endsWith("/pay-now")) return r.fulfill(json({ state: "paid", payment: { amount_kobo: T } }, 202));
      return r.fulfill(json({ ...b(), transfer: { state: "open", bank_name: "Wema Bank", account_number: "7712345678", account_name: "Bayo Rice Mills / Taskiem", amount_kobo: T, expires_at: new Date(Date.now() + 1_800_000).toISOString() } }));
    }
    return r.fulfill(json(b()));
  });
  await page.route("**/v1/payments/balance", (r) => r.fulfill(json({ from: "wallet", available_kobo: 18_650_000, wallet: true, quotes_fee: true })));
  return sent;
}

for (const width of [1080, 390])
  test(`the pay sheet comes up when the order is accepted, and pays from the wallet (${width})`, async ({ browser }) => {
    const { page, link } = await linked(browser, "buyer", width);
    const sent = await money(page, () => bill());
    let accepted = false;
    const placed = card(link, true, 20, "purchase", "ordered", "PO-0007", {});
    const accept = { ...card(link, false, 59, "purchase", "accept", "PO-0007", { by: tomorrow(), bill: BILL, bill_number: "INV-0008" }), created_at: new Date(Date.now() + 1000).toISOString() };
    await chat(page, link, [placed], () => (accepted ? [accept] : []));
    const pane = page.getByTestId("chat-pane");
    await expect(pane).toContainText("You sent order PO-0007");
    await expect(pane).toContainText("₦56,000 · you pay once they accept");
    await expect(pane.getByRole("img", { name: "Placed: step 1 of 5" })).toBeVisible();

    accepted = true;
    const sheet = page.getByTestId("order-pay-sheet");
    await expect(sheet).toBeVisible({ timeout: 40_000 });
    await expect(sheet).toContainText("Pay ₦56,000");
    await expect(sheet).toContainText(`${BR} accepted your order`);
    await expect(sheet).toContainText("₦186,500 in it · Free");
    await expect(sheet).toContainText("An account number for this order");
    await expect(sheet).toContainText("Pay by 10:42 tomorrow, or the order cancels itself. It stays in the chat till then.");
    await look(page, `pay-sheet-${width}`);
    await sheet.getByTestId("order-pay-wallet").click();
    await expect(sheet.getByTestId("pay-pin")).toBeVisible();
    await look(page, `pay-pin-${width}`);
    await sheet.getByTestId("pay-pin").fill("1357".padEnd(await sheet.getByTestId("pay-pin").evaluate((e: HTMLInputElement) => e.maxLength), "9"));
    await sheet.getByTestId("pay-confirm").click();
    await expect(sheet).toBeHidden();
    expect(sent.filter((x) => x.path.endsWith("/pay-now"))).toHaveLength(1);
    expect(sent[0]?.body).toMatchObject({ route: "wallet" });
    // The ways stay on the card till the money is there.
    await expect(pane).toContainText("pay by 10:42 tomorrow, or it cancels itself");
  });

test("a transfer number from the card, and staff who ask", async ({ browser }) => {
  const { page, link } = await linked(browser, "buyer");
  let staff = false;
  const sent = await money(page, () => (staff ? bill({ ways_to_pay: ["transfer", "taskiem", "wallet_approval"], pay_now: { ...bill().pay_now, step_up: [], approvers: ["Tunde"] } }) : bill()));
  await chat(page, link, [card(link, false, 22, "purchase", "accept", "PO-0008", { by: tomorrow(), bill: BILL, bill_number: "INV-0008" })]);
  // Opened with the order already accepted: the card waits, nothing pops up.
  await expect(page.getByTestId("card-pay-wallet")).toHaveText(/Pay from wallet/);
  await expect(page.getByTestId("order-pay-sheet")).toHaveCount(0);
  await page.getByTestId("card-pay-transfer").click();
  const sheet = page.getByTestId("order-pay-sheet");
  await expect(sheet.getByTestId("transfer-card")).toContainText("Wema Bank");
  await look(page, "pay-transfer");
  expect(sent.filter((x) => x.path.endsWith("/transfer"))).toHaveLength(1);
  await sheet.getByRole("button", { name: "Done" }).click();

  staff = true;
  await page.reload();
  await expect(page.getByTestId("card-pay-wallet")).toHaveText(/Ask to pay from wallet/);
});

test("their change accepted: our card asks us to pay, its bill read off the order once it has come", async ({ browser }) => {
  const { page, link } = await linked(browser, "buyer");
  await money(page, () => bill());
  let reads = 0;
  await page.route("**/v1/stock/purchases/PO-0007", (r) => r.fulfill(json({ purchase: purchase("PO-0007", { by: tomorrow(), ...(++reads > 1 ? { bill: BILL } : {}) }, { link_id: link, seller_status: "awaiting_payment" }) })));
  await chat(page, link, [card(link, true, 22, "purchase", "change_accepted", "PO-0007", { by: tomorrow() })]);
  await page.getByTestId("card-pay-wallet").click();
  await expect(page.getByTestId("order-pay-sheet").getByTestId("pay-pin")).toBeVisible();
  expect(reads).toBeGreaterThan(1);
});

test("the buyer's cards: placed, to pay, paid, not paid in time, cancelled and refunded", async ({ browser }) => {
  const { page, link } = await linked(browser, "buyer");
  await money(page, () => bill());
  const items = [{ item_id: "rice", name: "Ofada rice, 25kg", unit: "bag", category: "Grains", price_kobo: 2_800_000, min_quantity: 1, available: true }];
  await page.route(`**/v1/link-chats/${link}/items`, (r) => r.fulfill(json({ items, whose: "theirs" })));
  await page.route("**/v1/supplier-prices?*", (r) => r.fulfill(json({ suppliers: [{ link, business: "sup", name: BR, items, updated_at: at(1) }] })));
  await page.route("**/v1/stock/purchases/PO-0010", (r) => r.fulfill(json({ purchase: purchase("PO-0010", { unpaid: true }, { link_id: link, status: "cancelled", seller_status: "cancelled" }) })));
  await page.route("**/v1/stock/purchases/PO-0009", (r) => r.fulfill(json({ purchase: purchase("PO-0009", { by: tomorrow(), paid_at: at(30), paid_how: "wallet", bill: BILL, bill_number: "INV-0008" }, { link_id: link }) })));
  await page.route("**/v1/stock/purchases", (r) => r.fulfill(json({ purchases: [purchase("PO-0009", { by: tomorrow(), paid_at: at(30), paid_how: "wallet", bill: BILL, bill_number: "INV-0008" }, { link_id: link })] })));
  const paid = { paid_at: at(20), paid_how: "wallet", bill: BILL };
  const list = [
    card(link, true, 5, "purchase", "ordered", "PO-0007", {}),
    card(link, false, 8, "purchase", "accept", "PO-0008", { by: tomorrow(), bill: BILL }),
    diary(link, 20, "You paid ₦56,000 for PO-0009 from your wallet"),
    card(link, false, 20, "purchase", "paid", "PO-0009", paid),
    card(link, false, 24, "purchase", "unpaid", "PO-0010", { unpaid: true }),
    card(link, true, 30, "purchase", "cancel_asked", "PO-0011", paid),
    card(link, false, 32, "purchase", "cancel_agreed", "PO-0011", { ...paid, refund: { status: "due", amount_kobo: T } }),
    card(link, false, 40, "purchase", "refunded", "PO-0012", { ...paid, refund: { status: "sent", amount_kobo: T, sent_at: at(40) } }),
  ];
  await chat(page, link, list);
  const pane = page.getByTestId("chat-pane");
  for (const w of [
    `${BR} is preparing order PO-0009`,
    "₦56,000 · paid from your wallet",
    "Order PO-0010 was not paid in time",
    "₦56,000 · nobody owes anything",
    "You asked to cancel PO-0011. If they agree, ₦56,000 comes back to your wallet",
    `${BR} agreed to cancel order PO-0011`,
    "₦56,000 is on its way to your wallet",
    "₦56,000 is back in your wallet",
  ])
    await expect(pane).toContainText(w);
  await expect(pane.getByRole("button", { name: "View refund PO-0012" })).toBeVisible();
  await expect(pane.getByRole("img", { name: "On its way: step 2 of 3" })).toBeVisible();
  await look(page, "buyer-cards", '[data-testid="chat-pane"]');
  // The whole run, for a person to look at.
  if (SHOTS) {
    await page.setViewportSize({ width: 1080, height: 2300 });
    for (const s of ["light", "dark"] as const) {
      await theme(page, s);
      await pane.screenshot({ path: `${SHOTS}/buyer-all-${s}.png` });
    }
    await theme(page, "light");
    await page.setViewportSize({ width: 1080, height: 860 });
  }
  // The order, once paid: how it was paid, its bill, Cancel and Reorder.
  await pane.getByRole("button", { name: "View order PO-0009" }).click();
  const order = page.getByRole("dialog");
  await expect(order).toContainText("Paid from your wallet");
  await expect(order).toContainText("Bill INV-0008");
  await expect(order).toContainText("Paid · kept in Bills");
  await expect(order.getByRole("img", { name: "Paid: step 3 of 5" })).toBeVisible();
  await look(page, "buyer-order");
  await order.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.getByText(`You paid ₦56,000 for it. If ${BR} agrees, the money comes back to your wallet.`)).toBeVisible();
  await look(page, "buyer-cancel");
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();
  await expect(order.getByRole("button", { name: "Reorder" })).toBeVisible();
  await order.getByRole("button", { name: "Close" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  // Not paid in time: the same order again, in a new one.
  await pane.getByRole("button", { name: "Order again PO-0010" }).click();
  await expect(page.getByTestId("order-sheet")).toContainText("Ofada rice, 25kg");
});

test("the seller's cards: new, waiting for payment, paid, not paid in time, cancel and refund", async ({ browser }) => {
  const { page, link } = await linked(browser, "seller");
  const did: string[] = [];
  await page.route("**/v1/trade-orders/**", (r) => (did.push(`${r.request().method()} ${new URL(r.request().url()).pathname}`), r.fulfill(json({ order: { id: "PO-0012", order_reference: "P-7QX4KD" }, short: [] }))));
  await page.route("**/v1/storefront/orders/*/refunded", (r) => (did.push(new URL(r.request().url()).pathname), r.fulfill(json({}))));
  const paid = { paid_at: at(20), paid_how: "wallet" };
  await chat(page, link, [
    card(link, false, 5, "order", "ordered", "PO-0007", {}),
    card(link, false, 8, "order", "auto_accepted", "PO-0008", { by: tomorrow() }),
    card(link, false, 20, "order", "paid", "PO-0009", paid),
    card(link, false, 24, "order", "unpaid", "PO-0010", { unpaid: true }),
    card(link, false, 30, "order", "cancel_asked", "PO-0011", paid),
    card(link, true, 34, "order", "refund_short", "PO-0013", { ...paid, refund: { status: "short", amount_kobo: T, short_kobo: 4_400_000 } }),
    card(link, true, 36, "order", "refund_to_send", "PO-0012", { ...paid, refund: { status: "by_hand", by_hand: true, amount_kobo: T } }),
    card(link, false, 40, "order", "refunded", "PO-0014", { ...paid, refund: { status: "sent", amount_kobo: T, sent_at: at(40) } }),
  ]);
  const pane = page.getByTestId("chat-pane");
  for (const w of [
    "₦56,000 · they pay once you accept",
    "₦56,000 · prepare it once they pay. They have until 10:42 tomorrow",
    `${RF} paid for order PO-0009`,
    "₦56,000 · you can prepare it now",
    "₦56,000 · what you kept for it is back in your stock",
    `${RF} asked to cancel order PO-0011`,
    "₦56,000 · your wallet has ₦12,000. Add ₦44,000 and the refund goes by itself",
    `Send ₦56,000 back to ${RF}, then mark it sent`,
    `₦56,000 went back to ${RF}`,
  ])
    await expect(pane).toContainText(w);
  await look(page, "seller-cards", '[data-testid="chat-pane"]');
  if (SHOTS) {
    await page.setViewportSize({ width: 1080, height: 2400 });
    for (const s of ["light", "dark"] as const) {
      await theme(page, s);
      await pane.screenshot({ path: `${SHOTS}/seller-all-${s}.png` });
    }
    await theme(page, "light");
    await page.setViewportSize({ width: 1080, height: 860 });
  }
  await expect(pane.getByRole("link", { name: "Add money PO-0013" })).toHaveAttribute("href", "/money/wallet?add=1");
  await pane.getByRole("button", { name: "Mark it sent PO-0012" }).click();
  await page.getByTestId("confirm-ok").click();
  await expect.poll(() => did).toContain("/v1/storefront/orders/P-7QX4KD/refunded");
  await pane.getByRole("button", { name: "Cancel and refund PO-0011" }).click();
  await expect(page.getByText(`${RF} paid ₦56,000 for it. The money goes back to them from your wallet.`)).toBeVisible();
  await look(page, "seller-cancel");
  await page.getByTestId("confirm-ok").click();
  await expect.poll(() => did).toContain("POST /v1/trade-orders/PO-0011/cancel");
});

test("why orders wait, and money back for what did not come; All came stays on the delivery", async ({ browser }) => {
  const { page, link } = await linked(browser, "seller");
  const did: string[] = [];
  await page.route("**/v1/stock/purchases/*/all-came", (r) => (did.push(new URL(r.request().url()).pathname), r.fulfill(json({ purchase: purchase("PO-0014", {}, { status: "received", seller_status: "delivered" }) }))));
  const paid = { paid_at: at(20), paid_how: "wallet" };
  const back = (status: string, more = {}) => ({ ...paid, refund: { status, amount_kobo: 560_000, missing: true, ...more } });
  const waits = (m: ReturnType<typeof card>, why: object) => ({ ...m, card: { ...(m.card as object), waits: why } });
  await chat(page, link, [
    waits(card(link, false, 5, "order", "ordered", "PO-0008", {}), { why: "stock", item: "Ofada rice, 25kg", unit: "bag", left: 1 }),
    waits(card(link, false, 8, "order", "ordered", "PO-0009", {}), { why: "price" }),
    card(link, true, 20, "order", "refund_short", "PO-0013", back("short", { short_kobo: 440_000 })),
    card(link, false, 30, "purchase", "delivered", "PO-0014", back("due")),
    card(link, false, 31, "purchase", "refunded", "PO-0014", back("sent", { sent_at: at(31) })),
  ]);
  const pane = page.getByTestId("chat-pane");
  for (const w of [
    "₦56,000 · they pay once you accept. It waits for you: you have only 1 bag left",
    "It waits for you: they suggested another price",
    "Not all of order PO-0013 came",
    "₦5,600 · your wallet has ₦1,200. Add ₦4,400 and the refund goes by itself",
    "₦5,600 is back in your wallet",
    "For what did not come of order PO-0014",
  ])
    await expect(pane).toContainText(w);
  await look(page, "waits-cards", '[data-testid="chat-pane"]');
  if (SHOTS) {
    await page.setViewportSize({ width: 1080, height: 1700 });
    for (const s of ["light", "dark"] as const) {
      await theme(page, s);
      await pane.screenshot({ path: `${SHOTS}/waits-all-${s}.png` });
    }
    await theme(page, "light");
    await page.setViewportSize({ width: 1080, height: 860 });
  }
  await pane.getByRole("button", { name: "All came PO-0014" }).click();
  await expect.poll(() => did).toEqual(["/v1/stock/purchases/PO-0014/all-came"]);

  // The order's own page: why it waits, and what is accepted by itself.
  const order = {
    id: "T8", order_reference: "P-7QX4KE", order_status: "received", link, buyer: "b1", buyer_name: RF, reference: "PO-0008", status: "received", total_kobo: T,
    lines: [{ item: "Ofada rice, 25kg", unit: "bag", quantity: 2, price_kobo: 2_800_000, priced_by: "list" }],
    invoice_at: "accepted", auto_accept: false, place_accepts: true, placed_by_seller: false, created_at: at(5), updated_at: at(5), pay: { how: "now" },
    waits: { why: "stock", item: "Ofada rice, 25kg", unit: "bag", left: 1 },
  };
  await page.route("**/v1/trade-orders/T8", (r) => r.fulfill(json({ order })));
  await page.goto("/trade-orders/T8");
  await expect(page.getByTestId("trade-ask")).toHaveText("It waits for you: you have only 1 bag of Ofada rice, 25kg left. Accept it, change it, or decline it.");
  // Real: linked now, so it pays as soon as it is accepted.
  await expect(page.getByRole("switch", { name: "Can pay later" })).not.toBeChecked();
  await look(page, "waits-page");
});

for (const width of [1080, 390])
  test(`How will you pay? on the review (${width})`, async ({ browser }) => {
    const { page, link } = await linked(browser, "buyer", width);
    const now = new Date().toISOString();
    const items = [{ item_id: "rice", name: "Ofada rice, 25kg", unit: "bag", category: "Grains", price_kobo: 2_800_000, min_quantity: 1, available: true }];
    let pay: object = { now: true, later: { terms_days: 30, limit_kobo: 50_000_000, left_kobo: 32_000_000 } };
    const bodies: Record<string, unknown>[] = [];
    await page.route(`**/v1/link-chats/${link}/items`, (r) => r.fulfill(json({ items, whose: "theirs" })));
    await page.route("**/v1/supplier-prices?*", (r) => r.fulfill(json({ suppliers: [{ link, business: "sup", name: BR, items, updated_at: now }] })));
    await page.route(`**/v1/supplier-prices/${link}/checkout`, (r) => r.fulfill(json({ pickup: false, delivery: false, zones: [], pickup_places: [], deliver_to: { address: "", phone: "" }, pay })));
    await page.route(`**/v1/supplier-prices/${link}/order`, (r) => (bodies.push(r.request().postDataJSON()), r.fulfill(json({ purchase: purchase("PO-0007", {}, { status: "drafted", seller_status: null }) }, 201))));
    await page.route("**/v1/stock/purchases/PO-0007/**", (r) => r.fulfill(json({ purchase: purchase("PO-0007", {}, { seller_status: "received" }) })));
    await page.route(`**/v1/item-links/${link}`, (r) => r.fulfill(json({ item_links: [] })));
    await page.route("**/v1/stock/stock-items", (r) => r.fulfill(json({ keeps_stock: true, value_kobo: 0, low: 0, items: [] })));
    await page.route("**/v1/money/labels**", (r) => (r.request().method() === "GET" ? r.fulfill(json({ labels: [], suggestions: [] })) : r.fallback()));
    await page.route("**/v1/things**", (r) => r.fulfill(json({ things: [] })));
    await page.route("**/v1/stock", (r) => r.fulfill(json({ keeps_stock: true, catalogue: "products", items: [] })));
    await page.route("**/v1/stock/suppliers", (r) => r.fulfill(json({ suppliers: [{ id: "sup", name: BR, phone: "", reached: "link", link_id: link, owed_kobo: 0, open: 0, invited_at: null, created_at: now, retired_at: null }] })));
    await page.route("**/v1/stock/purchases", (r) => r.fulfill(json({ purchases: [] })));
    const review = async () => {
      await page.goto(`/chat?with=${link}`);
      if (width > 860) await page.getByTestId("chat-order").click();
      else {
        await page.getByTestId("chat-pane").getByRole("button", { name: "Open tools" }).click();
        await page.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Their shop/ }).first().click();
      }
      const shop = page.getByTestId("shop");
      await shop.getByRole("button", { name: "Add Ofada rice, 25kg to the bag" }).click();
      await shop.getByRole("button", { name: /One more Ofada/ }).first().click();
      await shop.getByTestId("shop-bag-bar").click();
      await shop.getByRole("button", { name: /Review order/ }).click();
      const sheet = page.getByTestId("order-sheet");
      await expect(sheet.getByTestId("pay-words")).toBeVisible();
      await sheet.getByTestId("pay-words").scrollIntoViewIfNeeded();
      return sheet;
    };
    let sheet = await review();
    await expect(sheet.getByRole("radio", { name: /Pay now/ })).toBeChecked();
    await expect(sheet.getByTestId("pay-how")).toContainText("You have ₦320,000 left to use · 30 days to pay");
    await expect(sheet.getByTestId("pay-words")).toHaveText("An order not paid in a day cancels itself, and nobody owes anything. Delivery as you agree in the chat.");
    await look(page, `review-${width}`);
    await sheet.getByRole("radio", { name: /Pay later/ }).check();
    await expect(sheet.getByTestId("pay-words")).toHaveText("Delivery as you agree in the chat. The bill arrives here.");

    pay = { now: true, later: { left_kobo: 4_000_000, limit_kobo: 50_000_000 } };
    sheet = await review();
    await expect(sheet.getByTestId("pay-how")).toContainText(`You have ₦40,000 left. This order is over that, so it waits for ${BR}`);

    pay = { now: true };
    sheet = await review();
    await expect(sheet.getByTestId("pay-how")).toHaveCount(0);
    await expect(sheet.getByTestId("pay-words")).toContainText("You pay once they accept, by wallet or transfer.");
    await look(page, `review-only-${width}`);
    await sheet.getByRole("button", { name: /^Place order/ }).click();
    await expect.poll(() => bodies.length).toBe(1);
    expect(bodies[0]?.pay).toBe("now");

    // Refused, it says why; above the limit, someone else sends it.
    for (const [body, words] of [
      [{ error: "They are not taking orders right now." }, "They are not taking orders right now."],
      [{ error: "PO-0007 is above your limit of ₦50,000, and you drafted it", code: "second_approval" }, "PO-0007 is drafted: it is above your limit, so someone else sends it"],
    ] as const) {
      await page.route("**/v1/stock/purchases/PO-0007/send", (r) => r.fulfill(json(body, 409)));
      sheet = await review();
      await sheet.getByRole("button", { name: /^Place order/ }).click();
      await expect(sheet.getByText(words)).toBeVisible();
    }
  });

test("an order they wrote for us is confirmed and paid from its card, or cancelled", async ({ browser }) => {
  const { page, link } = await linked(browser, "buyer", 390);
  await money(page, () => bill());
  let answered = false;
  const sent: { path: string; body: unknown }[] = [];
  const proposed = () => purchase("PO-0009", {}, { status: "drafted", seller_status: "proposed", pay: undefined, pay_ways: { now: true, default: "now" } });
  await page.route(/\/v1\/stock\/purchases\/PO-0009/, (r) => {
    if (r.request().method() === "POST") {
      sent.push({ path: new URL(r.request().url()).pathname, body: r.request().postDataJSON() });
      answered = true;
      return r.fulfill(json({ purchase: purchase("PO-0009", { by: tomorrow(), bill: BILL }, { status: "confirmed" }) }));
    }
    return r.fulfill(json({ purchase: proposed() }));
  });
  const wrote = card(link, false, 50, "purchase", "proposed", "PO-0009", {});
  const confirmed = { ...card(link, true, 59, "purchase", "confirmed", "PO-0009", { by: tomorrow(), bill: BILL }), created_at: new Date(Date.now() + 1000).toISOString() };
  await chat(page, link, [wrote], () => (answered ? [confirmed] : []));
  const pane = page.getByTestId("chat-pane");
  await expect(pane).toContainText(`${BR} wrote order PO-0009 for you`);
  await expect(pane).toContainText("₦56,000 · you pay as you confirm");
  await expect(pane).toContainText("To confirm");
  await expect(pane.getByRole("button", { name: "Cancel PO-0009" })).toBeVisible();
  await look(page, "wrote", '[data-testid="chat-pane"]');
  await pane.getByRole("button", { name: "Confirm and pay PO-0009" }).click();
  const sheet = page.getByTestId("order-pay-sheet");
  await expect(sheet).toContainText(`You confirmed PO-0009 with ${BR}`);
  expect(sent).toEqual([{ path: "/v1/stock/purchases/PO-0009/confirm-proposed", body: { pay: "now" } }]);
  // The card after it arrives; the sheet stays, and closing it leaves the ways on the card.
  await expect(pane).toContainText("You confirmed order PO-0009", { timeout: 40_000 });
  await expect(sheet).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
  await expect(pane.getByTestId("card-pay-wallet")).toBeVisible();
  await expect(pane.getByRole("button", { name: "Confirm and pay PO-0009" })).toHaveCount(0);
});

test("the seller's side of an order it wrote", async ({ browser }) => {
  const { page, link } = await linked(browser, "seller");
  await chat(page, link, [card(link, true, 50, "order", "proposed", "PO-0009", {}), card(link, false, 55, "order", "confirmed", "PO-0010", { by: tomorrow() })]);
  const pane = page.getByTestId("chat-pane");
  await expect(pane).toContainText(`You wrote order PO-0009 for ${RF}`);
  await expect(pane).toContainText("₦56,000 · they pay as they confirm");
  await expect(pane).toContainText("Waiting");
  await expect(pane).toContainText(`${RF} confirmed order PO-0010`);
  await expect(pane).toContainText("prepare it once they pay. They have until 10:42 tomorrow");
  await expect(pane).toContainText("Not paid yet");
  await look(page, "wrote-seller", '[data-testid="chat-pane"]');
});
