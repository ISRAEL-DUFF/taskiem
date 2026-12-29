import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Who can pay later (docs/spec/business-links.md §16.11, the third step):
// a seller lets a linked business pay later from Orders settings, with a
// limit or none, and stops it, all against the real server; then how each
// row, an order over the limit, its cards, a bill's money back and the note
// that one switch does it for everyone read, from fixtures of the API's
// shapes (api/link_pay_later_test.go checks the real ones). Axe in both
// themes, wide and on a phone.
test.use({ bypassCSP: true });
test.setTimeout(150_000);

const SHOTS = process.env.SHOTS;
const H = { "X-Taskiem-Request": "1" };
const RF = "Rivers Foods";
const uid = () => Math.random().toString(36).slice(2, 10);
const letters = () => uid().replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const at = (m: number) => new Date(Date.now() - (60 - m) * 60_000).toISOString();

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", { headers: H, data: { tenant, email: `${letters()}-${uid()}@paylater.test`, name: "Ada Owner", password: "correct horse battery" } });
  expect(r.status(), await r.text()).toBe(201);
}

async function look(page: Page, name: string, width: number, el?: string) {
  for (const s of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, s);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${name} (${s}, ${width}px)`, vs)).toEqual([]);
    if (SHOTS) {
      const path = `${SHOTS}/${name}-${width}-${s}.png`;
      if (el) await page.locator(el).first().screenshot({ path });
      else await page.screenshot({ path, fullPage: true });
    }
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), name).toBeLessThanOrEqual(width);
}

/** A seller's page, and a business linked to buy from it. */
async function seller(browser: Browser, width: number) {
  const page = await (
    await browser.newContext({ viewport: { width, height: width < 500 ? 844 : 900 }, deviceScaleFactor: 2, reducedMotion: "reduce", serviceWorkers: "block", bypassCSP: true })
  ).newPage();
  const stamp = letters();
  await signUp(page, `Bayo Mills ${stamp}`);
  const buyer = await (await browser.newContext()).newPage();
  const name = `${RF} ${stamp}`;
  await signUp(buyer, name);
  await page.request.put("/v1/link-settings", { headers: H, data: { findable: true } });
  const found = await (await buyer.request.get(`/v1/links/search?q=${encodeURIComponent(`bayo mills ${stamp}`)}`, { headers: H })).json();
  await buyer.request.post("/v1/links", { headers: H, data: { business: found.results[0].business, role: "supplier" } });
  const link = (await (await page.request.get("/v1/links", { headers: H })).json()).links[0].id as string;
  expect((await page.request.post(`/v1/links/${link}/accept`, { headers: H })).status()).toBe(200);
  await page.route("**/v1/chat/stream", (r) => r.abort("connectionfailed"));
  return { page, buyer, link, name };
}

for (const width of [1280, 390])
  test(`letting a business pay later, and stopping it (${width})`, async ({ browser }) => {
    const { page, buyer, link, name } = await seller(browser, width);
    const given = async () => (await (await buyer.request.get(`/v1/supplier-prices/${link}/checkout`, { headers: H })).json()).pay;
    expect(await given()).toEqual({ now: true });

    await page.goto("/orders/settings");
    const list = page.getByTestId("os-later");
    await expect(list).toContainText("Everyone pays now");
    await list.getByRole("button", { name: "Let a business pay later" }).click();
    await expect(page.getByRole("dialog", { name: "Which business?" })).toContainText("No orders yet");
    await look(page, "which", width);
    await page.getByRole("dialog").getByRole("link", { name }).click();

    // A limit, or No limit, chosen before it can be saved.
    await expect(page.getByRole("heading", { level: 1, name: `${name}'s orders` })).toBeVisible();
    const terms = page.getByTestId("buyer-terms");
    const save = terms.getByRole("button", { name: "Save" });
    await expect(terms.getByRole("switch", { name: "Can pay later" })).toBeChecked();
    await expect(terms).toContainText("Choose a limit or No limit to save.");
    await expect(save).toBeDisabled();
    await look(page, "choose", width);
    await terms.getByRole("radio", { name: /^A limit/ }).check();
    await terms.getByLabel("Limit (₦)").fill("0");
    await expect(terms).toContainText("A limit in naira, like 500,000.");
    await expect(save).toBeDisabled();
    await terms.getByLabel("Limit (₦)").fill("500,000");
    await terms.getByLabel("Days to pay").fill("30");
    // Saved at once, and what is typed stays.
    await terms.getByLabel("Raise the invoice").selectOption("accepted");
    await expect(terms.getByLabel("Raise the invoice")).toHaveValue("accepted");
    await expect(page).toHaveURL(/pay-later/);
    await expect(terms.getByLabel("Limit (₦)")).toHaveValue("500,000");
    await save.click();
    await expect(page).toHaveURL(/\/orders\/settings$/);
    await expect(list.getByTestId("os-later-row")).toContainText("₦500,000 limit · 30 days");
    await expect(list.getByTestId("os-later-row")).toContainText("₦500,000 left");
    expect(await given()).toEqual({ now: true, later: { terms_days: 30, limit_kobo: 50_000_000, left_kobo: 50_000_000 } });

    await list.getByRole("link", { name }).click();
    await terms.getByRole("radio", { name: /^No limit/ }).check();
    await save.click();
    await expect.poll(given).toEqual({ now: true, later: { terms_days: 30 } });
    await terms.getByRole("switch", { name: "Can pay later" }).click();
    await expect(page.getByRole("dialog", { name: `Stop ${name} paying later?` })).toBeVisible();
    await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
    await expect(terms.getByRole("switch", { name: "Can pay later" })).toBeChecked();
    await terms.getByRole("switch", { name: "Can pay later" }).click();
    await page.getByTestId("confirm-ok").click();
    await expect(terms).toContainText("They pay as soon as you accept");
    await expect(terms.getByRole("radio")).toHaveCount(0);
    await expect(terms.getByRole("link", { name: "Their statement" })).toBeVisible();
    expect(await given()).toEqual({ now: true });
    await look(page, "off", width);
  });

const T = 5_600_000;
for (const width of [1280, 390])
  test(`how each reads (${width})`, async ({ browser }) => {
    const { page, link } = await seller(browser, width);
    const g = (l: string, name: string, more: object) => ({ link: l, business: l, name, limit_kobo: null, no_limit: false, needs_limit: false, terms_days: null, owed_kobo: 0, left_kobo: null, ...more });
    await page.route("**/v1/pay-later", (r) =>
      r.fulfill(
        json({
          later: [
            g("l4", "Kofo Stores", { needs_limit: true }),
            g(link, RF, { limit_kobo: 50_000_000, terms_days: 30, owed_kobo: 18_000_000, left_kobo: 32_000_000 }),
            g("l2", "Tolu Bakery", { limit_kobo: 20_000_000, terms_days: 7, owed_kobo: 21_000_000, left_kobo: 0 }),
            g("l3", "Ada's Kitchen", { no_limit: true, terms_days: 14, owed_kobo: 6_400_000 }),
          ],
          now: [],
        }),
      ),
    );
    await page.route("**/v1/order-settings", async (r) => {
      const x = await r.fetch();
      const b = await x.json();
      await r.fulfill({ response: x, json: { ...b, places: (b.places as object[]).map((p) => ({ ...p, auto_accept: true })) } });
    });
    await page.goto("/orders/settings");
    const list = page.getByTestId("os-later");
    for (const w of ["No limit set. Their orders wait for you.", "Set a limit", "₦320,000 left", "₦0 left", "No limit · 14 days", "₦64,000 owed"]) await expect(list).toContainText(w);
    await expect(page.getByTestId("os-auto").getByText("when it goes over its limit, suggests another price")).toHaveCount(await page.getByTestId("os-auto-row").count() ? 1 : 0);
    await look(page, "settings", width);
    await list.getByRole("button", { name: "Let another business pay later" }).click();
    await expect(page.getByRole("dialog")).toContainText("Every business linked to you can pay later already.");
    await page.keyboard.press("Escape");

    // Its own switch, until its day; an order over the limit, on its page.
    const trade = { invoice_at: "delivered", auto_accept: true, auto_accept_until: "2027-01-04T09:00:00Z", pay_later: true, no_limit: false, needs_limit: false, terms_days: 30, credit_limit_kobo: 50_000_000, owed_kobo: 48_000_000, left_kobo: 2_000_000 };
    const put: unknown[] = [];
    await page.route(`**/v1/links/${link}/trade`, (r) => (r.request().method() === "PUT" && put.push(r.request().postDataJSON()), r.fulfill(json({ ...trade, auto_accept: put.length === 0 }))));
    const order = {
      id: "T8", order_reference: "P-7QX4KE", order_status: "received", link, buyer: "b1", buyer_name: RF, reference: "PO-0008", status: "received", total_kobo: T,
      lines: [{ item: "Ofada rice, 25kg", unit: "bag", quantity: 2, price_kobo: 2_800_000, priced_by: "list" }],
      invoice_at: "delivered", auto_accept: false, placed_by_seller: false, created_at: at(5), updated_at: at(5), over_limit_at: at(5),
      later: { terms_days: 30, limit_kobo: 50_000_000, left_kobo: 2_000_000, over_kobo: 3_600_000 },
    };
    await page.route("**/v1/trade-orders/T8", (r) => r.fulfill(json({ order })));
    await page.goto("/trade-orders/T8");
    await expect(page.getByTestId("trade-over-limit")).toHaveText(`This order is ₦36,000 over ${RF}'s limit, so it waits for you. They have ₦20,000 left of ₦500,000. Accept it and they pay within 30 days. Their statement`);
    const terms = page.getByTestId("buyer-terms");
    await expect(terms).toContainText("They owe ₦480,000 now, so ₦20,000 is left.");
    await expect(terms).toContainText("Until 4 January. Then the switch in Orders settings does it for everyone.");
    await look(page, "over", width);
    await terms.getByRole("switch", { name: "Accept their orders by themselves" }).click();
    await page.getByTestId("confirm-ok").click();
    await expect.poll(() => put).toEqual([{ auto_accept: false }]);
    await expect(terms.getByRole("switch", { name: "Accept their orders by themselves" })).toHaveCount(0);

    // The cards of orders paid later, and money back once the bill was paid.
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    let n = 0;
    const card = (mine: boolean, m: number, doc: string, event: string, reference: string, later: object) => ({
      id: `0192e2e0-0000-7000-8000-${String(++n).padStart(12, "0")}`, link, mine, kind: "card", created_at: at(m), read_at: at(m),
      card: { doc, event, reference, id: reference, amount_kobo: T, later: { terms_days: 30, ...later } },
    });
    const back = (status: string, more = {}) => ({ refund: { status, amount_kobo: 560_000, missing: true, ...more } });
    const messages = [
      card(false, 4, "order", "auto_accepted", "PO-0006", {}),
      card(false, 5, "order", "ordered", "PO-0008", { limit_kobo: 50_000_000, left_kobo: 2_000_000, over_kobo: 3_600_000 }),
      card(true, 8, "order", "refund_short", "PO-0005", back("short", { short_kobo: 440_000 })),
      card(false, 9, "purchase", "refunded", "PO-0004", back("sent", { sent_at: at(9) })),
    ];
    await page.route(`**/v1/link-chats/${link}/messages**`, (r) => (r.request().method() === "GET" ? r.fulfill(json({ messages: new URL(r.request().url()).searchParams.get("after") ? [] : messages })) : r.fallback()));
    await page.goto(`/chat?with=${link}`);
    const pane = page.getByTestId("chat-pane");
    for (const w of [
      "Order PO-0006 was accepted by itself",
      "₦56,000 · they pay later, within 30 days",
      "₦56,000 · to pay later. It waits for you: it is ₦36,000 over their limit",
      "₦5,600 · your wallet has ₦1,200. Add ₦4,400 and the refund goes by itself",
      "₦5,600 is back in your wallet",
    ])
      await expect(pane).toContainText(w);
    await expect(pane.getByRole("link", { name: "Add money PO-0005" })).toBeVisible();
    await look(page, "cards", width, '[data-testid="chat-pane"]');

    // The order's own page, on the buyer's side.
    await page.route("**/v1/stock/purchases/P4", (r) =>
      r.fulfill(
        json({
          purchase: {
            id: "P4", reference: "PO-0004", supplier_id: "s1", supplier: "Bayo Rice Mills", total_kobo: T, status: "sent", drafted_by: "user:x", approved_by: null, sent_at: at(1), confirmed_at: null, confirmed_how: null, counter: null, counter_at: null,
            received_at: null, cancelled_at: null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: at(1), link_id: link, seller_status: "delivered", later: { terms_days: 30, ...back("sent", { sent_at: at(9) }) },
            lines: [{ id: "x1", item_id: "x1", item: "Ofada rice, 25kg", unit: "bag", quantity: 2, cost_kobo: 2_800_000, received: 0, seller_item_id: "rice" }],
          },
        }),
      ),
    );
    await page.goto("/purchases/P4");
    await expect(page.getByTestId("order-refund")).toContainText("₦5,600");
    await look(page, "order-back", width);

    // The bill: what was taken off it, and what came back.
    const bill = {
      id: "B8", link, supplier: "s1", supplier_name: "Bayo Rice Mills", reference: "INV-0008", lines: [{ description: "Ofada rice, 25kg", quantity: 2, unit_kobo: 2_800_000 }], amount_kobo: T - 560_000, paid_kobo: T - 560_000, due_kobo: 0, status: "paid",
      allow_part_payments: false, disputed: false, declared_paid_kobo: 0, paying_kobo: 0, sent_kobo: 0, uncounted_kobo: 0, mirrored_at: at(1), created_at: at(1), back_kobo: 560_000, back_at: at(50),
    };
    let b: object = bill;
    await page.route("**/v1/bills/B8", (r) => r.fulfill(json(b)));
    await page.goto("/bills/B8");
    await expect(page.getByTestId("bill-back")).toContainText("Back in your wallet · ");
    await look(page, "bill", width);
    b = { ...bill, status: "part_paid", due_kobo: 1_000_000, back_by_hand: true, off_kobo: 200_000, off_at: at(50) };
    await page.reload();
    await expect(page.getByTestId("bill-back")).toContainText("Sent back to you by Bayo Rice Mills");
    await expect(page.getByTestId("bill-off")).toContainText("Off what you still owe");

    // The note, a week before their own switches stop.
    await page.route("**/v1/chat-alerts", (r) =>
      r.fulfill(json({ alerts: [{ key: "one_switch", kind: "one_switch", at: at(50), title: "One switch for every order", line: `You accept orders from ${RF} by themselves today. From 4 January, one switch in Orders settings does it for every business. Turn it on to keep it that way.` }] })),
    );
    await page.goto("/chat?with=taskiem");
    const note = page.getByTestId("chat-alert");
    await expect(note).toContainText("From 4 January");
    await look(page, "note", width);
    await note.getByRole("button", { name: /Open Orders settings/ }).click();
    await expect(page).toHaveURL(/\/orders\/settings$/);
  });
