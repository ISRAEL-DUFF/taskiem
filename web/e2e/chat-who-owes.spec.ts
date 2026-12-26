import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Who owes you in the web chat (docs/spec/app-finishing-touches.md, items 2
// and 3; ChatOwing.tsx): the Who owes you card (late first, merge
// suggested, Remind all asked first), a customer's sheet, Someone paid
// with what it pays, and the Payment recorded card with Undo. Each drawn
// on a phone and a computer, light and dark, nothing scrolling sideways.
// The answers are the server's (api/debtors_test.go); here they are given.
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

const debtor = (id: string, name: string, kobo: number, x: Record<string, unknown> = {}) => ({
  customer_id: id, name, owed_kobo: kobo, open: 1, days_late: 0, due_soon: false, credit_kobo: 0, ...x,
});
const DEBTORS = [
  debtor("key:book:1", "Suleiman", 650_000, { days_late: 38, oldest_due: "2026-11-09" }),
  debtor("key:book:2", "Xenos", 5_500_000),
  debtor("phone:x", "Xenos cloud technologies", 2_170_000, { open: 2 }),
  debtor("key:book:4", "Vedhub smart phones and accessories", 100_000, { open: 2 }),
];
const PAID = {
  entry_id: "e-9", customer_id: "email:i", name: "ispend", amount_kobo: 1_700_000, how: "transfer",
  parts: [{ invoice_id: "i12", number: "INV-0012", amount_kobo: 1_680_000, paid: true }], owed_kobo: 0, credit_kobo: 20_000,
};
const plan = (kobo: number) => ({
  customer_id: "phone:x", amount_kobo: kobo, owed_kobo: 2_170_000, left_kobo: Math.max(2_170_000 - kobo, 0), credit_kobo: 0, open: [],
  parts: [
    { invoice_id: "i1", number: "INV-0007", description: "Cloud hosting", due_on: "2026-12-04", days_late: 13, due_kobo: 1_200_000, pays_kobo: 1_200_000, full: true },
    { invoice_id: "i2", number: "INV-0009", description: "Domain renewal", due_on: "2026-12-22", days_late: 0, due_kobo: 970_000, pays_kobo: kobo - 1_200_000, full: false },
  ],
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`who owes you, in the chat, on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@owing.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const at = new Date().toISOString();
    await page.route("**/v1/taskiem-chat", (q) =>
      q.request().method() === "GET"
        ? q.fulfill(json({ messages: [
          { id: "m1", channel: "web", inbound: false, kind: "debtors", created_at: at, text: JSON.stringify({ total_kobo: 8_420_000, count: 4 }) },
          { id: "m2", channel: "web", inbound: false, kind: "debt_paid", created_at: at, text: JSON.stringify(PAID) },
        ] }))
        : q.fallback());
    await page.route("**/v1/debtors", (q) =>
      q.fulfill(json({ debtors: DEBTORS, total_kobo: 8_420_000, can_merge: true, revealed: false, merges: [{ a: DEBTORS[1], b: DEBTORS[2], why: "name" }] })));
    await page.route("**/v1/debtors/payment-plan", (q) => q.fulfill(json(plan((q.request().postDataJSON() as { amount_kobo: number }).amount_kobo))));
    const reminded: unknown[] = [];
    await page.route("**/v1/debtors/remind", (q) => {
      reminded.push(q.request().postDataJSON());
      return q.fulfill(json({ reminded: DEBTORS.map((d) => ({ customer_id: d.customer_id, name: d.name, due_kobo: d.owed_kobo, channels: ["sms"] })), sent: 4 }));
    });
    const paid: unknown[] = [];
    await page.route("**/v1/debtors/payments", (q) => {
      paid.push({ body: q.request().postDataJSON(), key: q.request().headers()["idempotency-key"] });
      return q.fulfill(json({ entry_id: "e-1", customer_id: "phone:x", name: "Xenos cloud technologies", amount_kobo: 1_700_000, parts: [], owed_kobo: 470_000, credit_kobo: 0, repeated: false }));
    });
    await page.route("**/v1/debtors/payments/e-9/undo", (q) => q.fulfill(json({ entry_id: "e-9", customer_id: "email:i", owed_kobo: 1_680_000, credit_kobo: 0 })));

    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const card = pane.getByTestId("debtors-card");
    await expect(card).toContainText("₦84,200");
    await expect(card).toContainText("4 customers · 1 late");
    await expect(card).toContainText("38 days late");
    await expect(card).toContainText("Xenos and Xenos cloud technologies may be the same customer.");
    const done = pane.getByTestId("debt-paid-card");
    await expect(done).toContainText("Payment recorded");
    await expect(done).toContainText("From ispend · Transfer");
    await expect(done).toContainText("ispend owes nothing now.");
    await axeBoth(page, "who owes you");
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(wide).toBeLessThanOrEqual(0);
    if (size === "a phone")
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await card.scrollIntoViewIfNeeded();
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/who-owes-1-${scheme}.png` });
        await done.scrollIntoViewIfNeeded();
        await page.screenshot({ path: `test-results/who-owes-2-${scheme}.png` });
      }
    await page.evaluate(() => delete document.documentElement.dataset.theme);

    // Remind all: asked first.
    await card.getByRole("button", { name: "Remind all" }).click();
    await expect(page.getByText("Send to 4 customers?")).toBeVisible();
    expect(reminded).toEqual([]);
    await page.getByTestId("confirm-ok").click();
    await expect(page.getByText("Sent to 4", { exact: true })).toBeVisible();
    expect(reminded).toEqual([{ all: true }]);

    // A row: that customer's sheet.
    await card.getByRole("button", { name: /^Xenos cloud technologies/ }).click();
    const sheet = page.getByTestId("customer-owing");
    await expect(sheet).toContainText("Owes ₦21,700");
    await expect(sheet).toContainText("Cloud hosting");
    await expect(sheet.getByRole("button", { name: "Send a reminder" })).toBeVisible();
    await axeBoth(page, "a customer's sheet");
    await page.waitForTimeout(600);
    if (size === "a phone") await page.screenshot({ path: "test-results/who-owes-3-customer.png" });

    // Record payment: what it pays, still owing, Record ₦17,000.
    await sheet.getByRole("button", { name: "Record payment" }).click();
    const pay = page.getByTestId("someone-paid");
    await pay.getByTestId("paid-amount").fill("17000");
    await expect(pay).toContainText("It pays, oldest first");
    await expect(pay).toContainText("Paid in full");
    await expect(pay).toContainText("₦5,000 of it");
    await expect(pay.getByTestId("still-owing")).toHaveText("Still owing after this: ₦4,700");
    await axeBoth(page, "someone paid");
    await page.waitForTimeout(600);
    if (size === "a phone") await page.screenshot({ path: "test-results/who-owes-4-paid.png" });
    await pay.getByRole("button", { name: "Record ₦17,000" }).click();
    await expect(pay).toHaveCount(0);
    expect(paid).toHaveLength(1);
    expect((paid[0] as { body: unknown }).body).toEqual({ customer_id: "phone:x", amount_kobo: 1_700_000, how: "cash", in_chat: true });
    expect((paid[0] as { key: string }).key).toMatch(/^paid-/);

    // Undo on the payment card: asked, then undone.
    await done.getByRole("button", { name: "Undo" }).click();
    await page.getByTestId("confirm-ok").click();
    await expect(done).toContainText("Payment undone");
    await expect(done).toContainText("ispend owes what it paid again.");
  });
}

// Many who owe (the founder's drawing of 19 December 2026): the card shows
// four and See all opens the page; ✕ folds it into one line, kept after a
// reload, and Show opens it again. The page: the total on pine, a search
// by name or number, chips, 20 rows then Show more, a row opens the
// customer. At 390 px, light and dark, nothing scrolling sideways.
test("who owes you, with many: four on the card, folded, and the page", async ({ browser }) => {
  test.setTimeout(150_000);
  const shots = process.env.WHO_OWES_SHOTS;
  const page = await (await browser.newContext({ viewport: { width: 390, height: 844 } })).newPage();
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@owing.test`, name: "Ada Obi", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const MANY = [
    debtor("k:1", "Sule Bello", 6_500_000, { days_late: 38, oldest_due: "2026-11-09", phone: "+2348031234567" }),
    debtor("k:2", "Xenos cloud technologies", 2_170_000, { open: 2, days_late: 12, oldest_due: "2026-12-05" }),
    debtor("k:3", "ismarty", 940_000, { open: 2, due_soon: true, oldest_due: "2026-12-20" }),
    debtor("k:4", "Vedhub smart phones", 50_000),
    ...Array.from({ length: 44 }, (_, i) => debtor(`k:${i + 5}`, `Customer ${i + 5}`, 100_000 * (i + 1), { days_late: i < 11 ? 3 : 0, due_soon: i >= 11 && i < 15, oldest_due: "2026-12-16" })),
  ];
  const total = MANY.reduce((n, d) => n + d.owed_kobo, 0);
  const at = new Date().toISOString();
  await page.route("**/v1/taskiem-chat", (q) =>
    q.request().method() === "GET"
      ? q.fulfill(json({ messages: [{ id: "m-many", channel: "web", inbound: false, kind: "debtors", created_at: at, text: JSON.stringify({ total_kobo: total, count: 48 }) }] }))
      : q.fallback());
  await page.route("**/v1/debtors", (q) => q.fulfill(json({ debtors: MANY, total_kobo: total, can_merge: true, revealed: false, merges: [] })));
  await page.route("**/v1/debtors/payment-plan", (q) => q.fulfill(json({ ...plan(0), parts: [] })));
  const shoot = async (name: string) => {
    if (!shots) return;
    for (const scheme of ["light", "dark"] as const) {
      await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
      await page.waitForTimeout(250);
      await page.screenshot({ path: `${shots}/${name}-${scheme}.png` });
    }
    await page.evaluate(() => delete document.documentElement.dataset.theme);
  };

  await page.goto("/chat?with=taskiem");
  const pane = page.getByTestId("taskiem-pane");
  const card = pane.getByTestId("debtors-card");
  await expect(card).toContainText("48 customers · 13 late");
  await expect(card.getByRole("list", { name: "Who owes you" }).getByRole("listitem")).toHaveCount(4);
  await expect(card).toContainText("Sule Bello");
  await expect(card).not.toContainText("Customer 5");
  await expect(card.getByText(/Show all/)).toHaveCount(0);
  await card.scrollIntoViewIfNeeded();
  await shoot("card-open");
  await axeBoth(page, "who owes you, with many");

  // ✕ folds it into one line, kept after a reload; Show opens it.
  await card.getByRole("button", { name: "Close Who owes you" }).click();
  const folded = pane.getByTestId("debtors-folded");
  await expect(folded).toContainText(`Who owes you · ₦${(total / 100).toLocaleString("en-NG")} · 48 customers`);
  await expect(card).toHaveCount(0);
  await shoot("card-folded");
  await axeBoth(page, "who owes you, folded");
  await page.reload();
  await expect(pane.getByTestId("debtors-folded")).toBeVisible();
  await expect(pane.getByTestId("debtors-card")).toHaveCount(0);
  await pane.getByTestId("debtors-folded").getByRole("button", { name: "Show Who owes you" }).click();
  await expect(card).toBeVisible();

  // See all 48: the page.
  await card.getByRole("link", { name: "See all 48" }).click();
  await expect(page).toHaveURL(/\/money\/owed$/);
  await expect(page.getByRole("heading", { level: 1, name: "Who owes you" })).toBeVisible();
  const hero = page.getByTestId("owed-hero");
  await expect(hero).toContainText("Owed to you");
  await expect(hero).toContainText("48 customers · 13 late");
  const rows = page.getByTestId("owed-rows").getByRole("listitem");
  await expect(rows).toHaveCount(20);
  await shoot("page");
  await axeBoth(page, "the who owes you page");
  expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
  await page.getByRole("button", { name: /^Show more/ }).click();
  await expect(rows).toHaveCount(40);
  await page.getByRole("button", { name: /^Show more/ }).click();
  await expect(rows).toHaveCount(48);
  await expect(page.getByRole("button", { name: /^Show more/ })).toHaveCount(0);

  // Chips and the search.
  await page.getByRole("button", { name: "Late 13" }).click();
  await expect(rows).toHaveCount(13);
  await page.getByRole("button", { name: "Due soon 5" }).click();
  await expect(rows).toHaveCount(5);
  await page.getByRole("button", { name: "Biggest first" }).click();
  await expect(rows.first()).toContainText("Sule Bello");
  await expect(rows.nth(1)).toContainText("Customer 48");
  await page.getByRole("button", { name: "All 48" }).click();
  const search = page.getByRole("searchbox", { name: "Search a name or number" });
  await search.fill("0803 123");
  await expect(rows).toHaveCount(1);
  await expect(rows.first()).toContainText("Sule Bello");
  await search.fill("ismar");
  await expect(rows).toHaveCount(1);
  await search.fill("nobody like this");
  await expect(page.getByText("No one who owes matches “nobody like this”.")).toBeVisible();
  await search.fill("ismarty");

  // A row opens the customer, as on the card.
  await rows.first().getByRole("button").click();
  await expect(page.getByTestId("customer-owing")).toContainText("Owes ₦9,400");
});
