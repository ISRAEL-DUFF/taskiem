import { execFileSync } from "node:child_process";
import { expect, test, type Browser, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// A busy day of orders, phase 5: what is made daily (docs/spec/busy-day.md;
// api/order_made_daily.go). On the real server: an item set made daily
// with a daily limit and read back, marked out for today with no orders
// and put back on sale, and To make today showing it with +10 made. Then,
// with the server stood in for (placing real orders here needs a published
// shop whose price check reads rows serve.sh has no service for, as
// order-queue.spec.ts says), the out dialog with orders and Remove, and
// the money to send back with Sent. Set MADE_DAILY_SHOTS to a folder to
// keep screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const PASSWORD = "correct horse battery";
const shots = process.env.MADE_DAILY_SHOTS;
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const stamp = () => `${Date.now()}${Math.floor(Math.random() * 1e4)}`;

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

/** A kitchen with the Orders area on and a shop selling Parfait (its
 * catalogue's copy written here, as one-product.spec.ts does). */
async function kitchen(page: Page): Promise<string> {
  const n = stamp();
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Iya Basira Kitchen", email: `md-${n}@madedaily.test`, name: "Basira", password: PASSWORD },
  });
  expect(r.status(), await r.text()).toBe(201);
  // The e2e server sends no email: the address is marked confirmed (as
  // chat-staff.spec.ts), so the owner may add staff.
  sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('md-${n}@madedaily.test')`);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } });
  expect(a.status(), await a.text()).toBe(200);
  const s = await page.request.put("/v1/storefront", { headers: H, data: { slug: `basira-${n}`, draft: { name: "Iya Basira Kitchen" } } });
  expect(s.ok(), await s.text()).toBeTruthy();
  const tenant = ((await (await page.request.get("/v1/me", { headers: H })).json()) as { tenant_id: string }).tenant_id;
  const id = `parfait-${n}`;
  sql(
    `INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) SELECT id, 'products', '${id}', tenant_id, 0, ` +
      `'{"id":"${id}","name":"Parfait","price_kobo":350000,"available":true}'::jsonb FROM storefronts WHERE tenant_id = '${tenant}' ON CONFLICT DO NOTHING`,
  );
  return id;
}

/** A member of the owner's business with `role`, signed in on a page of
 * their own. */
async function member(browser: Browser, owner: Page, role: string): Promise<Page> {
  const email = `${role}-${stamp()}@madedaily.test`;
  const added = await owner.request.post("/v1/members", { headers: H, data: { email, password: PASSWORD, roles: [role] } });
  expect(added.status(), await added.text()).toBe(201);
  const page = await (await browser.newContext()).newPage();
  await page.addInitScript(() => {
    try {
      localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
  const login = await page.request.post("/v1/auth/login", { headers: H, data: { email, password: PASSWORD } });
  expect(login.status(), await login.text()).toBe(200);
  return page;
}

async function axeBoth(page: Page, where: string, width: number, shot?: string) {
  const found: string[] = [];
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.waitForTimeout(200);
    const vs = await axe(page);
    if (vs.length) found.push(describe(`${where} (${scheme}, ${width}px)`, vs));
    if (shots && shot) await page.screenshot({ path: `${shots}/${shot}-${width}-${scheme}.png`, fullPage: true });
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  expect(found, found.join("\n\n")).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

/** Checks at 1280 and 360, leaving the page at 1280. */
async function bothWidths(page: Page, where: string, shot: string) {
  await page.setViewportSize({ width: 1280, height: 900 });
  await axeBoth(page, where, 1280, shot);
  await page.setViewportSize({ width: 360, height: 800 });
  await axeBoth(page, `${where} on a small phone`, 360, shot);
  await page.setViewportSize({ width: 1280, height: 900 });
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

test("made daily with a limit, out for today and back, and To make today's +10 made", async ({ page }) => {
  const id = await kitchen(page);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(`/orders/items/${id}?name=Parfait`);
  await expect(page.getByRole("heading", { name: "Parfait", level: 1 })).toBeVisible();
  const how = page.getByTestId("md-how");
  await expect(how.getByRole("heading", { name: "How it is sold", level: 2 })).toBeVisible();
  for (const [kind, line] of [
    ["counted", "A count goes down with each sale"],
    ["daily", "Up to a number each day, back tomorrow"],
    ["to_order", "Up to a number of orders a day"],
  ] as const)
    await expect(page.getByTestId(`md-kind-${kind}`)).toContainText(line);
  await expect(how.getByRole("radio", { name: /Not limited/ })).toBeChecked();

  await how.getByRole("radio", { name: /Made daily/ }).check();
  await how.getByLabel("Daily limit").fill("200");
  const put = page.waitForRequest((r) => r.url().endsWith(`/v1/order-items/${id}/kind`) && r.method() === "PUT");
  await how.getByRole("button", { name: "Save how it is sold" }).click();
  const body = (await put).postDataJSON() as { kind: string; limits: Record<string, number> };
  expect(body.kind).toBe("daily");
  expect(Object.values(body.limits)).toEqual([200]);
  await expect(page.getByTestId("md-notice")).toHaveText("Saved: made daily");

  // Read back.
  await page.reload();
  await expect(page.getByTestId("md-how").getByRole("radio", { name: /Made daily/ })).toBeChecked();
  await expect(page.getByTestId("md-how").getByLabel("Daily limit")).toHaveValue("200");
  await expect(page.getByTestId("md-sold")).toHaveText("0 sold of 200 today");
  const kind = (await (await page.request.get(`/v1/order-items/${id}/kind`)).json()) as { kind: string; set: boolean; today: { limit: number; out: boolean }[] };
  expect(kind.kind).toBe("daily");
  expect(kind.set).toBe(true);
  expect(kind.today[0]?.limit).toBe(200);
  await bothWidths(page, "An item's page", "item");

  // Out for today with no orders: one button.
  await page.getByRole("button", { name: "We're out for today" }).click();
  const dialog = page.getByRole("dialog", { name: "Parfait is out for today" });
  await expect(dialog).toContainText("It shows sold out in your shop until tomorrow. No order waiting has it.");
  await expect(dialog.getByRole("button")).toHaveText(["Mark out for today", "Not now"]);
  await expect(dialog.getByRole("button", { name: "Not now" })).toBeFocused();
  await bothWidths(page, "Out for today, no orders", "out-none");
  await dialog.getByRole("button", { name: "Mark out for today" }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByTestId("md-notice")).toHaveText("Parfait is out for today.");
  await expect(page.getByTestId("md-sold")).toHaveText("0 sold of 200 today · out for today");
  expect(((await (await page.request.get(`/v1/order-items/${id}/kind`)).json()) as typeof kind).today[0]?.out).toBe(true);
  await page.getByRole("button", { name: "Back on sale today" }).click();
  await expect(page.getByTestId("md-notice")).toHaveText("Parfait is back on sale today.");
  await expect(page.getByRole("button", { name: "We're out for today" })).toBeVisible();
  await expect(page.getByTestId("md-sold")).toHaveText("0 sold of 200 today");

  // To make today, from the Orders page.
  await page.goto("/orders");
  await page.getByRole("link", { name: "To make today" }).click();
  await expect(page).toHaveURL(/\/orders\/to-make$/);
  await expect(page.getByRole("heading", { name: "To make today", level: 1 })).toBeVisible();
  const daily = page.getByTestId("tm-daily");
  await expect(daily.getByRole("heading", { name: "Made daily", level: 2 })).toBeVisible();
  const row = daily.locator(`[data-id="${id}"]`);
  await expect(row.getByRole("link", { name: "Parfait" })).toBeVisible();
  await expect(row.getByTestId("tm-line")).toHaveText("0 made · 0 to make · 0 of 200 sold");
  const made = page.waitForRequest((r) => r.url().endsWith(`/v1/order-items/${id}/made`) && r.method() === "POST");
  await row.getByRole("button", { name: "+10 made of Parfait" }).click();
  // The place it is for, as To make today shows it (phase 7).
  expect((await made).postDataJSON()).toEqual({ add: 10, place_id: expect.any(String) });
  await expect(row.getByTestId("tm-line")).toHaveText("10 made · 0 to make · 0 of 200 sold");
  await bothWidths(page, "To make today", "to-make");
  await row.getByRole("link", { name: "Parfait" }).click();
  await expect(page.getByRole("heading", { name: "Parfait", level: 1 })).toBeVisible();
  // Back where it came from.
  await page.getByTestId("md-back").click();
  await expect(page).toHaveURL(/\/orders\/to-make$/);
});

const ITEM = "parfait";
const PLACE = "0192e2e0-0000-7000-8000-0000000000a1";
const customers = ["M•••", "K•••", "A•••", "T•••", "B•••", "F•••", "C•••", "O•••", "D•••", "E•••", "G•••", "H•••", "I•••", "J•••"];
const ORDERS = customers.map((c, i) => ({
  reference: `P-${String(1000 + i)}`,
  customer: c,
  kind: "order",
  stage: i < 10 ? "to_accept" : "working",
  quantity: i === 0 ? 4 : 1,
  line_kobo: (i === 0 ? 4 : 1) * 700_000,
  // Six paid, the third not.
  paid: i < 7 && i !== 2,
  ...(i < 7 && i !== 2 ? { refund_kobo: 700_000 } : {}),
}));

type Order = (typeof ORDERS)[number];
const refunds = (list: Order[]) => list.reduce((n, o) => n + (o.refund_kobo ?? 0), 0);

/** The item's server, stood in for: its kind, the orders that have it, out.
 * `ordersDown` fails the orders' read; `conflict` answers that many POSTs
 * 409, the orders then being `next`; `hold` keeps a POST waiting. */
async function standIn(page: Page) {
  let out = false;
  const s = {
    sent: [] as { method: string; path: string; body?: unknown }[],
    orders: ORDERS as Order[],
    next: undefined as Order[] | undefined,
    ordersDown: false,
    conflict: 0,
    hold: undefined as Promise<void> | undefined,
    reads: 0,
  };
  await page.route(/\/v1\/order-items\/parfait\/(kind|orders|out)(\?.*)?$/, async (route: Route) => {
    const r = route.request();
    const path = new URL(r.url()).pathname;
    if (path.endsWith("/kind"))
      return route.fulfill(json({ kind: "daily", limits: { [PLACE]: 200 }, set: true, today: [{ place_id: PLACE, sold: 143, made: 120, limit: 200, out }] }));
    if (path.endsWith("/orders")) {
      s.reads++;
      if (s.ordersDown) return route.fulfill(json({ error: "The orders could not be read just now." }, 500));
      const list = out ? [] : s.orders;
      return route.fulfill(json({ orders: list, count: list.length, paid: list.filter((o) => o.paid).length, refund_kobo: refunds(list) }));
    }
    const body = r.postDataJSON() as { orders: "keep" | "remove" | "decline" };
    s.sent.push({ method: r.method(), path, body });
    if (s.hold) await s.hold;
    if (s.conflict > 0) {
      s.conflict--;
      s.orders = s.next ?? s.orders;
      return route.fulfill(json({ error: "The orders changed.", count: s.orders.length, refund_kobo: refunds(s.orders) }, 409));
    }
    out = true;
    if (body.orders === "keep") return route.fulfill(json({ out: true, orders: "keep", moved: [], not_moved: [], refund_card_kobo: 0, refund_hand_kobo: 0 }));
    if (body.orders === "decline")
      return route.fulfill(
        json({ out: true, orders: "decline", moved: s.orders.map((o) => o.reference), not_moved: [], refund_card_kobo: refunds(s.orders), refund_hand_kobo: 0 }),
      );
    return route.fulfill(
      json({
        out: true,
        orders: "remove",
        moved: s.orders.slice(0, -1).map((o) => o.reference),
        not_moved: [{ reference: s.orders.at(-1)?.reference ?? "", why: "The customer is paying for it now." }],
        refund_card_kobo: 3_850_000,
        refund_hand_kobo: 350_000,
      }),
    );
  });
  await page.route(/\/v1\/order-settings$/, (route) => route.fulfill(json({ settings: {}, stages: [], places: [{ id: PLACE, name: "Main", main: true, auto_accept: false }] })));
  return s;
}

/** A promise and its resolve, to hold a request. */
function gate() {
  let open: () => void = () => undefined;
  const shut = new Promise<void>((r) => {
    open = r;
  });
  return { shut, open: () => open() };
}

test("out for today with orders: Remove, what was done, and the money sent back by hand", async ({ page }) => {
  await kitchen(page);
  const { sent } = await standIn(page);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(`/orders/items/${ITEM}?name=Parfait`);
  await expect(page.getByTestId("md-sold")).toHaveText("143 sold of 200 today");
  await page.getByRole("button", { name: "We're out for today" }).click();
  const dialog = page.getByRole("dialog", { name: "Parfait is out for today" });
  await expect(dialog).toContainText("It shows sold out in your shop until tomorrow. 14 orders have it: 10 to accept and 4 being made.");
  const rows = dialog.getByTestId("md-order");
  await expect(rows).toHaveCount(3);
  await expect(rows.first()).toContainText("M••• · 4 × Parfait");
  await expect(rows.first()).toContainText("paid");
  await expect(rows.nth(2)).toContainText("not paid");
  await expect(dialog.getByTestId("md-remove-line")).toHaveText("The rest of each order stays · ₦42,000 back to 6 paid customers · each is told");
  await bothWidths(page, "Out for today with orders", "out-orders");
  await dialog.getByRole("button", { name: "See all 14" }).click();
  await expect(rows).toHaveCount(14);

  // Decline asks first.
  await dialog.getByRole("button", { name: "Decline all 14" }).click();
  await expect(dialog.getByRole("group", { name: "Decline them all?" })).toContainText("Decline all 14 orders?");
  await dialog.getByRole("button", { name: "Back" }).click();
  await expect(dialog.getByRole("button", { name: "Remove Parfait from all 14" })).toBeVisible();

  await dialog.getByRole("button", { name: "Remove Parfait from all 14" }).click();
  await expect(dialog).toBeHidden();
  expect(sent).toEqual([{ method: "POST", path: `/v1/order-items/${ITEM}/out`, body: { orders: "remove", place_id: PLACE, expect_count: 14, expect_refund_kobo: 4_200_000 } }]);
  const notice = page.getByTestId("md-notice");
  await expect(notice).toContainText("Parfait is out for today. Taken off 13 orders; each customer is told. ₦38,500 going back to cards.");
  await expect(notice.getByTestId("md-not-moved")).toHaveText("P-1013: The customer is paying for it now.");
  await expect(page.getByRole("button", { name: "Back on sale today" })).toBeVisible();
  await bothWidths(page, "Out for today, done", "out-done");

  // The money to send back, stood in for.
  let refunds = [
    { id: "0192e2e0-0000-7000-8000-00000000c001", reference: "P-1004", product_id: ITEM, name: "Parfait", amount_kobo: 350_000, how: "hand", status: "due", created_at: new Date().toISOString() },
    {
      id: "0192e2e0-0000-7000-8000-00000000c002",
      reference: "P-1005",
      product_id: ITEM,
      name: "Parfait",
      amount_kobo: 700_000,
      how: "card",
      status: "failed",
      note: "The card's bank refused it",
      created_at: new Date().toISOString(),
    },
  ];
  const marked: string[] = [];
  await page.route(/\/v1\/storefront\/part-refunds(\/[^/]+\/refunded)?$/, (route) => {
    const path = new URL(route.request().url()).pathname;
    if (route.request().method() === "GET") return route.fulfill(json({ part_refunds: refunds }));
    const rid = path.split("/").at(-2) ?? "";
    marked.push(rid);
    const x = refunds.find((p) => p.id === rid);
    refunds = refunds.filter((p) => p.id !== rid);
    return route.fulfill(json({ ...x, status: "refunded" }));
  });
  await notice.getByRole("link", { name: "₦3,500 to send back by hand" }).click();
  await expect(page).toHaveURL(/\/orders\/send-back$/);
  await expect(page.getByRole("heading", { name: "Money to send back", level: 1 })).toBeVisible();
  await expect(page.getByTestId("sb-hero")).toContainText("₦10,500");
  await expect(page.getByTestId("sb-hero")).toContainText("to 2 customers");
  const sb = page.getByTestId("sb-row");
  await expect(sb).toHaveCount(2);
  await expect(sb.nth(1)).toContainText("The card refund did not go: The card's bank refused it");
  await bothWidths(page, "Money to send back", "send-back");

  // The Orders page's callout.
  await page.goto("/orders");
  await expect(page.getByTestId("send-back-callout")).toHaveText("₦10,500 to send back to 2 customers");
  await expect(page.getByTestId("queue-main")).toBeVisible();
  await bothWidths(page, "Orders with money to send back", "orders-callout");
  await page.getByTestId("send-back-callout").getByRole("link").click();
  await expect(page).toHaveURL(/\/orders\/send-back$/);

  // Sent, asked first.
  await page.getByRole("button", { name: "Sent ₦3,500 for P-1004" }).click();
  const ask = page.getByRole("dialog", { name: "Sent ₦3,500 back?" });
  await expect(ask).toContainText("Only when you have sent ₦3,500 for Parfait on P-1004 to the customer.");
  await bothWidths(page, "Sent, asked", "sent-ask");
  await ask.getByRole("button", { name: "Yes, I sent it" }).click();
  await expect(ask).toBeHidden();
  expect(marked).toEqual(["0192e2e0-0000-7000-8000-00000000c001"]);
  await expect(page.getByTestId("sb-notice")).toHaveText("₦3,500 to P-1004: marked sent");
  await expect(sb).toHaveCount(1);
  await expect(page.getByTestId("sb-hero")).toContainText("₦7,000");
});

test("To make today, stood in for: made to order's next job and counted stock left", async ({ page }) => {
  await kitchen(page);
  await page.route(/\/v1\/orders\/to-make(\?.*)?$/, (route) =>
    route.fulfill(
      json({
        day: "2026-12-17",
        items: [
          { product_id: "parfait", name: "Parfait", kind: "daily", sold: 200, made: 177, limit: 200, to_make: 23, out: false, sold_out: true },
          { product_id: "chops", name: "Small chops", kind: "daily", sold: 40, made: 40, limit: 100, to_make: 0, out: true, sold_out: true },
          {
            product_id: "cake",
            name: "Birthday cake",
            kind: "to_order",
            sold: 4,
            made: 0,
            limit: 5,
            to_make: 4,
            out: false,
            sold_out: false,
            next: [{ reference: "P-ABC123", customer: "K•••", kind: "order", stage: "working", quantity: 1, line_kobo: 2_500_000, paid: true }],
          },
          { product_id: "water", name: "Bottled water", kind: "counted", sold: 12, made: 0, to_make: 12, out: false, sold_out: false, left: 212 },
        ],
      }),
    ),
  );
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders/to-make");
  const rows = page.getByTestId("tm-row");
  await expect(rows).toHaveCount(4);
  await expect(rows.nth(0)).toContainText("Sold out");
  await expect(rows.nth(0).getByTestId("tm-line")).toHaveText("177 made · 23 to make · 200 of 200 sold");
  await expect(rows.nth(0).getByRole("img", { name: "177 made, 23 sold and not made yet" })).toBeVisible();
  await expect(rows.nth(1)).toContainText("Out for today");
  await expect(page.getByTestId("tm-to_order").getByTestId("tm-line")).toHaveText("4 of 5 todayNext: K••• · P-ABC123");
  await expect(page.getByTestId("tm-counted").getByTestId("tm-line")).toHaveText("212 left");
  await bothWidths(page, "To make today, every kind", "to-make-all");
});

test("the out dialog: Not now first, nothing sent twice, Decline's body, and what is typed kept", async ({ page }) => {
  await kitchen(page);
  const s = await standIn(page);
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto(`/orders/items/${ITEM}?name=Parfait`);
  // A limit typed and not saved.
  const limit = page.getByTestId("md-how").getByLabel("Daily limit");
  await expect(limit).toHaveValue("200");
  await limit.fill("150");

  await page.getByRole("button", { name: "We're out for today" }).click();
  const dialog = page.getByRole("dialog", { name: "Parfait is out for today" });
  await expect(dialog.getByTestId("md-order")).toHaveCount(3);
  await expect(dialog.getByRole("button", { name: "Not now" })).toBeFocused();
  await bothWidths(page, "Out for today with Not now", "out-not-now");
  await page.setViewportSize({ width: 360, height: 800 });
  await dialog.getByRole("button", { name: "Not now" }).click();
  await expect(dialog).toBeHidden();
  expect(s.sent).toEqual([]);

  await page.getByRole("button", { name: "We're out for today" }).click();
  // See all: the list has the focus, not the page.
  await dialog.getByRole("button", { name: "See all 14" }).click();
  await expect(dialog.getByTestId("md-order")).toHaveCount(14);
  await expect(dialog.getByTestId("md-orders")).toBeFocused();
  // Decline all: its question's first button has it.
  await dialog.getByRole("button", { name: "Decline all 14" }).click();
  await expect(dialog.getByRole("group", { name: "Decline them all?" })).toContainText(
    "Decline all 14 orders? Each customer is told you cannot take their order, and those who paid get their money back.",
  );
  await expect(dialog.getByRole("button", { name: "Yes, decline all 14" })).toBeFocused();
  await dialog.getByRole("button", { name: "Back" }).click();
  await expect(dialog.getByRole("button", { name: "Decline all 14" })).toBeFocused();
  await dialog.getByRole("button", { name: "Decline all 14" }).click();

  // On its way: Esc and a tap outside do not close it.
  const held = gate();
  s.hold = held.shut;
  await dialog.getByRole("button", { name: "Yes, decline all 14" }).click();
  await expect.poll(() => s.sent.length).toBe(1);
  await page.keyboard.press("Escape");
  await page.mouse.click(5, 5);
  await page.waitForTimeout(400);
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Not now" })).toBeDisabled();
  held.open();
  await expect(dialog).toBeHidden();
  expect(s.sent).toEqual([{ method: "POST", path: `/v1/order-items/${ITEM}/out`, body: { orders: "decline", place_id: PLACE, expect_count: 14, expect_refund_kobo: 4_200_000 } }]);
  await expect(page.getByTestId("md-notice")).toHaveText("Parfait is out for today. 14 orders declined; each customer is told.");
  // Read again (it is out now), and the limit typed is still there.
  await expect(page.getByRole("button", { name: "Back on sale today" })).toBeVisible();
  await expect(page.getByTestId("md-sold")).toHaveText("143 sold of 200 today · out for today");
  await expect(limit).toHaveValue("150");
});

test("the orders changed while the dialog was open: read again, nothing done", async ({ page }) => {
  await kitchen(page);
  const s = await standIn(page);
  // One more paid order came in meanwhile.
  const late = { reference: "P-2000", customer: "Z•••", kind: "order", stage: "to_accept", quantity: 1, line_kobo: 700_000, paid: true, refund_kobo: 700_000 };
  s.next = [...ORDERS, late];
  s.conflict = 1;
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(`/orders/items/${ITEM}?name=Parfait`);
  await page.getByRole("button", { name: "We're out for today" }).click();
  const dialog = page.getByRole("dialog", { name: "Parfait is out for today" });
  await dialog.getByRole("button", { name: "Remove Parfait from all 14" }).click();
  await expect(dialog.getByTestId("md-changed")).toHaveText("The orders changed while you looked. Check them again.");
  await expect(dialog).toContainText("15 orders have it: 11 to accept and 4 being made.");
  await expect(dialog.getByTestId("md-remove-line")).toHaveText("The rest of each order stays · ₦49,000 back to 7 paid customers · each is told");
  await expect(page.getByTestId("md-notice")).toHaveCount(0);
  await bothWidths(page, "The orders changed", "out-changed");
  await dialog.getByRole("button", { name: "Remove Parfait from all 15" }).click();
  await expect(dialog).toBeHidden();
  expect(s.sent.map((x) => x.body)).toEqual([
    { orders: "remove", place_id: PLACE, expect_count: 14, expect_refund_kobo: 4_200_000 },
    { orders: "remove", place_id: PLACE, expect_count: 15, expect_refund_kobo: 4_900_000 },
  ]);
});

test("the orders could not be read: Try again, and Mark out for today still works", async ({ page }) => {
  await kitchen(page);
  const s = await standIn(page);
  s.ordersDown = true;
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(`/orders/items/${ITEM}?name=Parfait`);
  await page.getByRole("button", { name: "We're out for today" }).click();
  const dialog = page.getByRole("dialog", { name: "Parfait is out for today" });
  await expect(dialog).toContainText("The orders could not be read just now.");
  await expect(dialog.getByRole("button")).toHaveText(["Try again", "Mark out for today", "Not now"]);
  await bothWidths(page, "The orders could not be read", "out-failed");
  s.ordersDown = false;
  const reads = s.reads;
  await dialog.getByRole("button", { name: "Try again" }).click();
  await expect(dialog.getByTestId("md-order")).toHaveCount(3);
  expect(s.reads).toBe(reads + 1);
  await expect(dialog.getByRole("button", { name: "Try again" })).toHaveCount(0);
  await dialog.getByRole("button", { name: "Not now" }).click();

  s.ordersDown = true;
  await page.getByRole("button", { name: "We're out for today" }).click();
  await expect(dialog.getByRole("button", { name: "Try again" })).toBeVisible();
  await dialog.getByRole("button", { name: "Mark out for today" }).click();
  await expect(dialog).toBeHidden();
  expect(s.sent.map((x) => x.body)).toEqual([{ orders: "keep", place_id: PLACE }]);
  await expect(page.getByTestId("md-notice")).toHaveText("Parfait is out for today.");
});

test("staff who work the orders but do not run the shop: mark it out, the orders keep it", async ({ browser, page }) => {
  await kitchen(page);
  const cashier = await member(browser, page, "cashier");
  const s = await standIn(cashier);
  await cashier.setViewportSize({ width: 1280, height: 900 });
  await cashier.goto(`/orders/items/${ITEM}?name=Parfait`);
  await expect(cashier.getByRole("heading", { name: "Parfait", level: 1 })).toBeVisible();
  await expect(cashier.getByTestId("md-how")).toContainText("Only an owner or an admin can change how it is sold.");
  await expect(cashier.getByRole("button", { name: "Save how it is sold" })).toHaveCount(0);
  await cashier.getByRole("button", { name: "We're out for today" }).click();
  const dialog = cashier.getByRole("dialog", { name: "Parfait is out for today" });
  await expect(dialog.getByTestId("md-order")).toHaveCount(3);
  await expect(dialog).toContainText("The orders keep it. An owner or an admin can take it off them.");
  await expect(dialog.getByRole("button")).toHaveText(["See all 14", "Mark out for today", "Not now"]);
  await expect(dialog.getByTestId("md-remove-line")).toHaveCount(0);
  await bothWidths(cashier, "Out for today, staff", "out-staff");
  await dialog.getByRole("button", { name: "Mark out for today" }).click();
  await expect(dialog).toBeHidden();
  expect(s.sent.map((x) => x.body)).toEqual([{ orders: "keep", place_id: PLACE }]);
});

test("To make today: +10 on two at once, a count brought down elsewhere, the back link", async ({ page }) => {
  await kitchen(page);
  await standIn(page);
  const day = { parfait: { made: 10 }, chops: { made: 0 } };
  await page.route(/\/v1\/orders\/to-make(\?.*)?$/, (route) =>
    route.fulfill(
      json({
        day: "2026-12-17",
        items: [
          { product_id: "parfait", name: "Parfait", kind: "daily", sold: 30, made: day.parfait.made, limit: 200, to_make: Math.max(30 - day.parfait.made, 0), out: false, sold_out: false },
          { product_id: "chops", name: "Small chops", kind: "daily", sold: 12, made: day.chops.made, limit: 100, to_make: Math.max(12 - day.chops.made, 0), out: false, sold_out: false },
        ],
      }),
    ),
  );
  const held: Record<string, ReturnType<typeof gate>> = {};
  const answer: Record<string, number> = {};
  await page.route(/\/v1\/order-items\/(parfait|chops)\/made$/, async (route) => {
    const id = new URL(route.request().url()).pathname.split("/").at(-2) ?? "";
    held[id] = gate();
    await held[id].shut;
    return route.fulfill(json({ made: answer[id] }));
  });
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/orders/to-make");
  const parfait = page.locator('[data-id="parfait"]');
  const chops = page.locator('[data-id="chops"]');
  const plusP = parfait.getByRole("button", { name: "+10 made of Parfait" });
  const plusC = chops.getByRole("button", { name: "+10 made of Small chops" });
  await expect(parfait.getByTestId("tm-line")).toHaveText("10 made · 20 to make · 30 of 200 sold");
  // A thumb's size on a small phone.
  for (const b of [plusP, plusC]) expect((await b.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(40);
  await bothWidths(page, "To make today, two made daily", "to-make-two");
  await page.setViewportSize({ width: 360, height: 800 });

  await plusP.click();
  await plusC.click();
  await expect.poll(() => Object.keys(held).sort()).toEqual(["chops", "parfait"]);
  await expect(plusP).toBeDisabled();
  await expect(plusC).toBeDisabled();
  // Small chops' ends: Parfait's is still on its way.
  answer.chops = 10;
  day.chops.made = 10;
  held.chops?.open();
  await expect(plusC).toBeEnabled();
  await expect(chops.getByTestId("tm-line")).toHaveText("10 made · 2 to make · 12 of 100 sold");
  await expect(plusP).toBeDisabled();
  // Parfait's: the server said 20, but another phone brought it down to 15
  // before the list was read again. The list is the truth.
  answer.parfait = 20;
  day.parfait.made = 15;
  held.parfait?.open();
  await expect(plusP).toBeEnabled();
  await expect(parfait.getByTestId("tm-line")).toHaveText("15 made · 15 to make · 30 of 200 sold");
  await page.waitForTimeout(500);
  await expect(parfait.getByTestId("tm-line")).toHaveText("15 made · 15 to make · 30 of 200 sold");

  // An item's page goes back where it came from; opened on its own, to Orders.
  await parfait.getByRole("link", { name: "Parfait" }).click();
  await expect(page).toHaveURL(/\/orders\/items\/parfait\?name=Parfait$/);
  await expect(page.getByTestId("md-back")).toHaveText("Back");
  await page.getByTestId("md-back").click();
  await expect(page).toHaveURL(/\/orders\/to-make$/);
  await page.goto(`/orders/items/${ITEM}?name=Parfait`);
  await expect(page.getByTestId("md-back")).toHaveText("Orders");
  await page.getByTestId("md-back").click();
  await expect(page).toHaveURL(/\/orders(\?stage=[a-z_0-9]+)?$/);
});

test("Orders: To make today only with something made daily or to order, and the money to send back read again", async ({ page }) => {
  await kitchen(page);
  let toMake = false;
  await page.route(/\/v1\/orders\/today(\?.*)?$/, (route) =>
    route.fulfill(json({ day: "2026-12-17", day_end: "22:00", stages: [], orders: 0, total_kobo: 0, need_you: 0, need_rider: 0, to_make: toMake })),
  );
  let refunds: object[] = [];
  await page.route(/\/v1\/storefront\/part-refunds$/, (route) => route.fulfill(json({ part_refunds: refunds })));
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders");
  await expect(page.getByTestId("queue-main")).toBeVisible();
  await page.waitForTimeout(500);
  await expect(page.getByTestId("to-make-link")).toHaveCount(0);
  await expect(page.getByTestId("send-back-callout")).toHaveCount(0);

  // Money to send back since the page opened: shown on coming back to it.
  refunds = [{ id: "r1", reference: "P-1004", product_id: ITEM, name: "Parfait", amount_kobo: 350_000, how: "hand", status: "due", created_at: new Date().toISOString() }];
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(page.getByTestId("send-back-callout")).toHaveText("₦3,500 to send back to 1 customer");

  toMake = true;
  await page.reload();
  await expect(page.getByTestId("to-make-link")).toBeVisible();
});

test("How it is sold from the Stock page and from chat's product form, only while Orders is on", async ({ page }) => {
  await kitchen(page);
  await standIn(page);
  await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  await page.route(/\/v1\/stock$/, (route) =>
    route.fulfill(json({ keeps_stock: true, catalogue: "products", items: [{ id: ITEM, name: "Parfait", available: true, stock: 40, unit: "cup", price_kobo: 350_000 }] })),
  );
  const row = {
    id: "si-1",
    name: "Parfait cups",
    unit: "cup",
    category: "",
    count: 40,
    cost_kobo: null,
    low_level: null,
    target_level: null,
    supplier_id: null,
    supplier: "",
    group_of: "",
    group_name: "",
    low: false,
    suggest: null,
    value_kobo: 0,
    retired: false,
    sold_as: [{ product_id: ITEM, name: "Parfait", uses: 1, price_kobo: 350_000, variant: null, available: true }],
  };
  await page.route(/\/v1\/stock\/stock-items(\?.*)?$/, (route) => route.fulfill(json({ keeps_stock: true, items: [row], value_kobo: 0, low: 0 })));
  await page.route(/\/v1\/stock\/sales(\?.*)?$/, (route) => route.fulfill(json({ day: "2026-12-17", total_kobo: 0, by_how: {}, count: 0, waiting: 0, top: [], unsold: [], sales: [] })));
  await page.route(/\/v1\/stock\/movements(\?.*)?$/, (route) => route.fulfill(json({ movements: [] })));
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/storefront/stock");
  const stockRow = page.getByTestId("stock-row");
  // Its row opens it: how it is sold is on its own page at this width.
  await stockRow.getByRole("link", { name: "Parfait" }).click();
  const link = page.getByRole("link", { name: "How it is sold for Parfait" });
  await expect(link).toHaveAttribute("href", `/orders/items/${ITEM}?name=Parfait`);
  await link.click();
  await expect(page.getByRole("heading", { name: "Parfait", level: 1 })).toBeVisible();
  await expect(page.getByTestId("md-back")).toHaveText("Back");

  // From chat's product form.
  await page.goto("/chat?with=taskiem");
  const pane = page.getByTestId("taskiem-pane");
  const sheet = page.getByTestId("tool-sheet");
  const products = async () => {
    await pane.getByRole("button", { name: "Open tools" }).click();
    await page.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Products/ }).first().click();
    await sheet.getByRole("button", { name: /Parfait/ }).click();
    await expect(sheet.getByRole("heading", { name: "Parfait" })).toBeVisible();
  };
  await products();
  await expect(sheet.getByRole("link", { name: "Open how Parfait is sold" })).toHaveAttribute("href", `/orders/items/${ITEM}?name=Parfait`);

  // Orders off: neither offers it. (The server keeps Orders on while the
  // online shop is: the app's word for it is stood in for.)
  await page.route(/\/v1\/me$/, async (route) => {
    const res = await route.fetch();
    const me = (await res.json()) as { areas?: Record<string, boolean> };
    return route.fulfill({ response: res, json: { ...me, areas: { ...me.areas, orders: false } } });
  });
  await page.goto("/storefront/stock");
  await stockRow.getByRole("link", { name: "Parfait" }).click();
  await expect(page.getByRole("button", { name: "Record stock of Parfait" })).toBeVisible();
  await expect(page.getByTestId("stock-how-sold")).toHaveCount(0);
  await page.goto("/chat?with=taskiem");
  await products();
  await expect(sheet.getByText("How it is sold")).toHaveCount(0);
});
