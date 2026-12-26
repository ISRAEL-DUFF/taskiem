import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The page order card of the Taskiem chat: an order from the business's
// page, followed from New to Delivered, with Decline and Accept while new,
// what it needs next once accepted (a rider, or the business itself; a
// pickup ready), the rider and the customer's rating.
// Each state is drawn from its chat history row, on a phone and a computer,
// in light and dark, with nothing scrolling sideways; then the rider sheet,
// free riders first and the ones off or elsewhere last, greyed. The rows'
// contents are the server's (api/chat_page_order_test.go); here they are
// answered.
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

const ORDER = {
  customer: "Chiamaka",
  items: "2 Jollof rice, 1 Chicken",
  fulfilment: "delivery",
  zone: "Yaba",
  total_kobo: 1_250_000,
  delivery_kobo: 150_000,
  payment: "online",
  paid_by: "transfer",
  paid: true,
};

function approval(at: string) {
  return {
    run_id: "0192e2e0-0000-7000-8000-0000000000a1", step_id: "decide", workflow: "storefront-order", environment: "prod",
    role: null, required: 1, approvals: 0, level: 1, levels: 1, step_up: null, policy: null, step_name: "Accept the order",
    sole_approver: false, requested_at: at, timeout_at: null, subject: { reference: "AK-7QX4KD", total_kobo: 1_250_000 },
  };
}

function messages(at: string) {
  const card = (id: string, v: object) => ({ id, channel: "web", inbound: false, kind: "page_order", created_at: at, text: JSON.stringify(v) });
  return [
    card("p1", { reference: "AK-7QX4KD", status: "received", ...ORDER, approval: approval(at) }),
    card("p2", { reference: "AK-3MPA9R", status: "accepted", ...ORDER, customer: "Bola", next: "give_rider", also: ["deliver_self"] }),
    card("p3", { reference: "AK-9TRW2C", status: "dispatched", ...ORDER, customer: "Emeka", also: ["delivered_for_rider"], rider: { name: "Musa", status: "arrived", phone: "+2348030000002" } }),
    card("p4", { reference: "AK-5HJK8D", status: "completed", ...ORDER, also: ["pay_fee"], rider: { name: "Musa", status: "delivered", rating: 5, fee_kobo: 150_000 } }),
    card("p5", { reference: "AK-4SLF2A", status: "accepted", ...ORDER, stage: "on_the_way", self: true, next: "delivered", also: ["give_rider"] }),
    card("p6", { reference: "AK-2PCK7B", status: "accepted", ...ORDER, fulfilment: "pickup", zone: "", delivery_kobo: 0, next: "ready" }),
    card("p7", { reference: "AK-8NRD5C", status: "accepted", ...ORDER, next: "deliver_self", also: ["add_rider"] }),
  ];
}

const RIDERS = [
  { id: "r1", name: "Tunde", phone: "+2348030000001", zones: ["Surulere"], fee_kobo: 150_000, active: true, reached: "whatsapp", presence: { state: "free" }, rating: 4.5, ratings: 8, today: 1, created_at: "2026-11-01T09:00:00Z" },
  { id: "r2", name: "Musa", phone: "+2348030000002", zones: ["Yaba", "Ikeja"], fee_kobo: 150_000, active: true, reached: "whatsapp", presence: { state: "free" }, rating: 4.8, ratings: 21, today: 3, created_at: "2026-11-01T09:00:00Z" },
  { id: "r3", name: "Sade", phone: "+2348030000003", zones: [], fee_kobo: 120_000, active: true, reached: "telegram", presence: { state: "busy" }, today: 2, created_at: "2026-11-01T09:00:00Z" },
  { id: "r4", name: "Ibrahim", phone: "+2348030000004", zones: ["Yaba"], fee_kobo: 150_000, active: true, reached: "whatsapp", presence: { state: "off" }, rating: 4.2, ratings: 5, today: 0, created_at: "2026-11-01T09:00:00Z" },
];

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`the page order card on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@pageorder.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    const at = new Date().toISOString();
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: messages(at) })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    await page.route("**/v1/riders", (q) => q.fulfill(json({ riders: RIDERS })));
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const cards = pane.getByTestId("page-order-card");
    await expect(cards).toHaveCount(7);

    const fresh = cards.nth(0);
    await expect(fresh).toContainText("Order · AK-7QX4KD");
    await expect(fresh.getByTestId("page-order-pill")).toHaveText("Paid");
    await expect(fresh).toContainText("₦12,500");
    await expect(fresh).toContainText("Chiamaka · 2 Jollof rice, 1 Chicken · Paid by transfer · delivery to Yaba, ₦1,500 inside");
    await expect(fresh.getByRole("button", { name: /Accept/ })).toBeVisible();
    await expect(fresh.getByRole("button", { name: /Decline/ })).toBeVisible();

    const accepted = cards.nth(1);
    await expect(accepted.getByTestId("page-order-pill")).toHaveText("Needs a rider");
    await expect(accepted.getByRole("button", { name: /Give to a rider/ })).toBeVisible();
    await expect(accepted.getByRole("button", { name: /deliver it myself/ })).toBeVisible();
    await expect(accepted.getByRole("button", { name: /elivered/ })).toHaveCount(0);
    await expect(accepted.getByRole("button", { name: /Accept/ })).toHaveCount(0);

    const out = cards.nth(2);
    await expect(out.getByTestId("page-order-pill")).toHaveText("At the door");
    await expect(out.getByTestId("page-order-rider")).toContainText("Musa");
    await expect(out.getByTestId("page-order-rider-state")).toHaveText("At the door");

    const done = cards.nth(3);
    await expect(done.getByTestId("page-order-pill")).toHaveText("Delivered");
    await expect(done.getByTestId("page-order-rating")).toContainText("Chiamaka rated the delivery 5 of 5");
    await expect(done.getByRole("button", { name: /Pay Musa's fee, ₦1,500/ })).toBeVisible();

    const mine = cards.nth(4);
    await expect(mine.getByTestId("page-order-pill")).toHaveText("You have it");
    await expect(mine.getByRole("button", { name: /I've delivered it/ })).toBeVisible();
    const collect = cards.nth(5);
    await expect(collect.getByRole("button", { name: /It's ready/ })).toBeVisible();
    await expect(collect).not.toContainText("rider");
    const alone = cards.nth(6);
    await expect(alone.getByRole("button", { name: /I'll deliver it myself/ })).toBeVisible();
    await expect(alone.getByRole("link", { name: "Add a rider" })).toHaveAttribute("href", "/storefront/riders");

    await axeBoth(page, "the page order cards");
    const wide = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        for (const [n, c] of [[1, fresh], [2, out], [3, done], [4, mine], [5, alone]] as const) {
          await c.scrollIntoViewIfNeeded();
          await page.waitForTimeout(250);
          await page.screenshot({ path: `test-results/page-order-${n}-${scheme}.png` });
        }
      }
      await page.evaluate(() => delete document.documentElement.dataset.theme);
    }

    // Give to a rider: the riders who cover Yaba and are free first, then the
    // busy, then the ones off or elsewhere, greyed; fee and rating at the end.
    await accepted.getByRole("button", { name: /Give to a rider/ }).click();
    const sheet = page.getByTestId("rider-sheet");
    await expect(sheet).toBeVisible();
    const rows = sheet.getByTestId("rider-row");
    await expect(rows).toHaveCount(4);
    await expect(rows.nth(0)).toContainText("Musa");
    await expect(rows.nth(0)).toContainText("Free · 3 deliveries today · covers Yaba, Ikeja");
    await expect(rows.nth(0)).toContainText("★ 4.8");
    await expect(rows.nth(0)).toContainText("₦1,500");
    await expect(rows.nth(1)).toContainText("Sade");
    for (const i of [0, 1]) await expect(rows.nth(i)).not.toHaveClass(/aside/);
    for (const i of [2, 3]) await expect(rows.nth(i)).toHaveClass(/aside/);
    await expect(sheet).not.toContainText(/\bkm\b/);
    await axeBoth(page, "the rider sheet");
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/page-order-riders-${scheme}.png` });
      }
    }
  });
}
