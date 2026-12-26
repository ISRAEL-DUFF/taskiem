import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The Taskiem chat's selling and stock cards (decided with the founder on
// 10 December 2026): a sale, "stock" answered as one card, Reorder under a
// stock answer, a spend to check and save, and spending by label. Each is
// drawn from its chat history row, on a phone and a computer, in light and
// dark, with nothing scrolling sideways. The rows' contents are the
// server's (api/stock_sale_card_test.go, chat_stock_cards_test.go,
// chat_expense_test.go); here they are answered.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

const RICE = { link: "l1", supplier: "Dangote Stores", seller_item_id: "p1", quantity: 10, price_kobo: 3_950_000 };
const low = (id: string, name: string, left: number, unit: string, level: number, target: number, extra: object = {}) => ({
  key: `low_stock:${id}`, kind: "low_stock", at: new Date().toISOString(), id, name, unit, left, reorder_level: level, target_level: target,
  title: `${name} is running low`, line: `${left} ${unit}s left · you reorder at ${level}`, ...extra,
});

function messages(at: string) {
  return [
    { id: "m1", channel: "web", inbound: false, kind: "sale", created_at: at, text: JSON.stringify({
      sale_id: "s-1", reference: "S-7QX4KD", amount_kobo: 14_400_000, paid_how: "cash",
      lines: [{ name: "Rice, 25kg bag", quantity: 3, unit: "bag", price_kobo: 4_800_000, line_kobo: 14_400_000 }],
      left: [{ name: "Rice, 25kg bag", unit: "bag", left: 3, reorder_level: 5 }] }) },
    { id: "m2", channel: "web", inbound: true, kind: "text", text: "stock", created_at: at },
    { id: "m3", channel: "web", inbound: false, kind: "low_stock", created_at: at, text: JSON.stringify({ items: [
      low("i1", "Rice, 25kg bag", 3, "bag", 5, 13, { reorder: RICE }),
      low("i2", "Vegetable oil, 25L", 1, "keg", 2, 7, { reorder: { ...RICE, seller_item_id: "p2", quantity: 6, price_kobo: 5_200_000 } }),
      low("i3", "Tomato paste, carton", 2, "carton", 4, 8),
      low("i4", "Garri, Ijebu", 1, "bag", 5, 10, { on_order: "P-K2M9PA" }),
    ] }) },
    { id: "m4", channel: "web", inbound: true, kind: "text", text: "how many bags of rice?", created_at: at },
    { id: "m5", channel: "web", inbound: false, kind: "text", text: "Rice, 25kg bag: 3 bags. Low: you reorder at 5.\nLast: sold 3, 10:14.", created_at: at },
    { id: "m6", channel: "web", inbound: false, kind: "reorder", created_at: at, text: JSON.stringify({ name: "Rice, 25kg bag", reorder: RICE }) },
    { id: "m7", channel: "web", inbound: true, kind: "text", text: "spent 12,000 on diesel at Total", created_at: at },
    { id: "m8", channel: "web", inbound: false, kind: "expense", created_at: at, text: JSON.stringify({
      amount_kobo: 1_200_000, what: "diesel", vendor: "Total", label: "Diesel", channel: "cash", occurred_at: at, state: "draft" }) },
    { id: "m9", channel: "web", inbound: true, kind: "text", text: "what did I spend this month?", created_at: at },
    { id: "m10", channel: "web", inbound: false, kind: "spending", created_at: at, text: JSON.stringify({
      title: "Spent this month", period: "this month", from: "2026-12-01", to: "2026-12-10",
      total_kobo: 128_400_000, bought_to_sell_kobo: 70_200_000, bought_to_keep_kobo: 0, running_costs_kobo: 58_200_000,
      labels: [
        { name: "Rice and grains", kobo: 70_200_000, bought_to_sell_kobo: 70_200_000, bought_to_keep_kobo: 0, running_costs_kobo: 0 },
        { name: "Salaries", kobo: 32_000_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 32_000_000 },
        { name: "Fuel", kobo: 9_600_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 9_600_000 },
        { name: "Rent", kobo: 9_000_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 9_000_000 },
        { name: "Gas", kobo: 7_600_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 7_600_000 },
      ] }) },
  ];
}

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`the selling and stock cards on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@cards.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    const at = new Date().toISOString();
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: messages(at) })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    await expect(pane).toContainText("S-7QX4KD");
    await expect(pane).toContainText("4 items are running low");
    await expect(pane.getByRole("button", { name: /Reorder from Dangote Stores/ }).first()).toBeVisible();
    await expect(pane).toContainText("On order");
    await expect(pane).toContainText("10 × ₦39,500 = ₦395,000");
    await expect(pane).toContainText("Not saved");
    await expect(pane).toContainText("Rice and grains");
    await axeBoth(page, "the selling and stock cards");
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(wide).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        for (const [n, text] of [[1, "S-7QX4KD"], [2, "items are running low"], [3, "10 × ₦39,500"], [4, "Not saved"], [5, "Rice and grains"]] as const) {
          await pane.getByText(text).first().scrollIntoViewIfNeeded();
          await page.waitForTimeout(250);
          await page.screenshot({ path: `test-results/sell-stock-${n}-${scheme}.png` });
        }
      }
    }
  });
}
