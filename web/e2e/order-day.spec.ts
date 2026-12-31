import { execFileSync } from "node:child_process";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// A busy day of orders, phase 4 (docs/spec/busy-day.md; api/order_days.go):
// Order notifications under Settings > Notifications, saved on the real
// server and read back; the Taskiem chat's pinned bar, hidden on the real
// server when no order is open; then, with the day stood in for (placing
// real orders here needs a published shop whose price check reads rows
// serve.sh has no service for, as order-queue.spec.ts says), the bar's
// words, the day card open, closed and gone, today's card following the
// bar's newer counts in place, and both opening the Orders page. Set
// ORDER_DAY_SHOTS to a folder to keep screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const PASSWORD = "correct horse battery";
const shots = process.env.ORDER_DAY_SHOTS;
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const stamp = () => `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

async function signUp(page: Page) {
  const email = `od-${stamp()}@orderday.test`;
  const r = await page.request.post("/v1/signup", { headers: H, data: { tenant: "Iya Basira Kitchen", email, name: "Basira", password: PASSWORD } });
  expect(r.status(), await r.text()).toBe(201);
  // The e2e server sends no email: the address is marked confirmed (as
  // chat-staff.spec.ts), so the owner may add staff.
  sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('${email}')`);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } });
  expect(a.status(), await a.text()).toBe(200);
  const t = await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  expect(t.status(), await t.text()).toBe(200);
  return email;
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

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

test("order notifications: busy by default, a choice saved and read back", async ({ page }) => {
  await signUp(page);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/settings/notifications");
  const section = page.getByTestId("order-notices");
  await expect(section.getByRole("heading", { name: "Order notifications", level: 2 })).toBeVisible();
  await expect(section).toContainText("Just for you");
  const every = section.getByRole("radio", { name: /Every order/ });
  const busy = section.getByRole("radio", { name: /Summaries when busy/ });
  const needs = section.getByRole("radio", { name: /Only what needs me/ });
  await expect(busy).toBeChecked();
  await expect(section.getByTestId("order-notice-every")).toContainText("One message for each order");
  await expect(section.getByTestId("order-notice-busy")).toContainText("One message per order; every 5 minutes when more than 5 come in 5 minutes");
  await expect(section.getByTestId("order-notice-needs")).toContainText("No message for new orders. Money to send back and low stock still come");
  await axeBoth(page, "Order notifications", 1280, "notices");

  const put = page.waitForRequest((r) => r.url().endsWith("/v1/order-notices") && r.method() === "PUT");
  await needs.check();
  expect((await put).postDataJSON()).toEqual({ mode: "needs" });
  await expect(page.getByText("Order notifications: Only what needs me")).toBeVisible();
  await expect(needs).toBeChecked();
  expect(await (await page.request.get("/v1/order-notices")).json()).toEqual({ mode: "needs" });

  await page.reload();
  await expect(page.getByTestId("order-notices").getByRole("radio", { name: /Only what needs me/ })).toBeChecked();
  await expect(every).not.toBeChecked();
  await every.check();
  await expect(page.getByText("Order notifications: Every order")).toBeVisible();
  expect(await (await page.request.get("/v1/order-notices")).json()).toEqual({ mode: "every" });

  await page.setViewportSize({ width: 360, height: 800 });
  await axeBoth(page, "Order notifications on a small phone", 360, "notices");
});

test("not for those who do not work the orders", async ({ page }) => {
  await signUp(page);
  await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: false, orders: false } } });
  await page.goto("/settings/notifications");
  await expect(page.getByRole("heading", { name: "Notifications", exact: true })).toBeVisible();
  await expect(page.getByText("Chat on this computer", { exact: true }).first()).toBeVisible();
  await expect(page.getByTestId("order-notices")).toHaveCount(0);
  let asked = false;
  page.on("request", (r) => {
    if (r.url().includes("/v1/orders/today")) asked = true;
  });
  await page.goto("/chat?with=taskiem");
  await expect(page.getByTestId("taskiem-pane")).toBeVisible();
  await page.waitForTimeout(1000);
  await expect(page.getByTestId("orders-bar")).toHaveCount(0);
  expect(asked).toBe(false);
});

test("the pinned bar is hidden with no orders", async ({ page }) => {
  await signUp(page);
  const today = page.waitForResponse((r) => r.url().endsWith("/v1/orders/today") && r.request().method() === "GET");
  await page.goto("/chat?with=taskiem");
  const got = await today;
  expect(got.status()).toBe(200);
  const body = (await got.json()) as { orders: number; need_you: number };
  expect(body.orders).toBe(0);
  await expect(page.getByTestId("taskiem-pane")).toBeVisible();
  await expect(page.getByTestId("orders-bar")).toHaveCount(0);
});

const STAGES = (o: { accept: number; prep: number; ready: number; way: number; done: number; cancelled: number }) => [
  { stage: "to_accept", name: "To accept", orders: o.accept, total_kobo: 0 },
  { stage: "working", name: "Preparing", orders: o.prep, total_kobo: 0 },
  { stage: "ready", name: "Ready", orders: o.ready, total_kobo: 0 },
  { stage: "on_the_way", name: "On the way", orders: o.way, total_kobo: 0 },
  { stage: "done", name: "Done", orders: o.done, total_kobo: 0 },
  { stage: "cancelled", name: "Cancelled", orders: o.cancelled, total_kobo: 0 },
];

test("the bar and the day card: open, closed and gone, live in place", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page);
  const day = "2026-12-17";
  let now = { day, day_end: "22:00", closed: false, stages: STAGES({ accept: 3, prep: 41, ready: 12, way: 15, done: 143, cancelled: 4 }), orders: 214, total_kobo: 128_400_000, need_you: 3, done: 143, cancelled: 4 };
  await page.route(/\/v1\/orders\/today(\?.*)?$/, (route: Route) => route.fulfill(json(now)));
  const at = (h: number) => new Date(Date.now() - h * 3_600_000).toISOString();
  const msg = (id: string, h: number, v: object) => ({ id, channel: "web", inbound: false, kind: "order_day", created_at: at(h), text: JSON.stringify(v) });
  const messages = [
    msg("d1", 80, { day: "2026-12-13", gone: true }),
    msg("d2", 60, { day: "2026-12-14", closed: true, stages: STAGES({ accept: 0, prep: 0, ready: 0, way: 0, done: 182, cancelled: 4 }), orders: 188, total_kobo: 102_150_000, need_you: 0, done: 182, cancelled: 4 }),
    { id: "t1", channel: "web", inbound: true, kind: "text", created_at: at(5), text: "status" },
    // As the history kept it before the bar's newer counts.
    msg("d3", 4, { day, stages: STAGES({ accept: 1, prep: 30, ready: 9, way: 10, done: 100, cancelled: 0 }), orders: 150, total_kobo: 90_000_000, need_you: 1, done: 100, cancelled: 0 }),
  ];
  await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages })) : q.fallback()));
  await page.route(/\/v1\/taskiem-chat\?after=.*/, (q) => q.fulfill(json({ messages: [] })));
  await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));

  for (const [width, height] of [[1280, 900], [390, 844], [360, 800]] as const) {
    await page.setViewportSize({ width, height });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const bar = pane.getByTestId("orders-bar");
    await expect(bar).toHaveText(/^214 orders today · 3 need you/);
    const cards = pane.getByTestId("order-day-card");
    await expect(cards).toHaveCount(3);

    await expect(cards.nth(0)).toHaveAttribute("data-state", "gone");
    await expect(cards.nth(0)).toHaveText("Orders of 13 December");

    const closed = cards.nth(1);
    await expect(closed).toHaveAttribute("data-state", "closed");
    await expect(closed).toContainText("Monday's orders");
    await expect(closed).toContainText("Closed");
    await expect(closed.getByTestId("order-day-figure")).toHaveText("188 orders · ₦1,021,500");
    await expect(closed.getByTestId("order-day-done")).toHaveText("182 done · 4 cancelled");
    await expect(closed.getByRole("link")).toHaveCount(0);

    // Today's: the bar's counts, not the history's.
    const open = cards.nth(2);
    await expect(open).toHaveAttribute("data-state", "open");
    await expect(open).toContainText("Today's orders · updates live");
    await expect(open.getByTestId("order-day-figure")).toHaveText("214 orders · ₦1,284,000");
    await expect(open.getByRole("listitem")).toHaveText(["3Need you", "41Preparing", "12Ready", "15On the way"]);
    await expect(open.getByTestId("order-day-tile-need_you")).toHaveClass("warn");
    await expect(open.getByTestId("order-day-done")).toHaveText("143 done · 4 cancelled");
    await open.scrollIntoViewIfNeeded();
    await axeBoth(page, "the bar and the day cards", width, "chat");
  }

  // Nobody needed: the bar says only the day, Need you is not tinted.
  now = { ...now, stages: STAGES({ accept: 0, prep: 40, ready: 13, way: 18, done: 147, cancelled: 4 }), orders: 218, need_you: 0, done: 147 };
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.reload();
  const pane = page.getByTestId("taskiem-pane");
  await expect(pane.getByTestId("orders-bar")).toHaveText("218 orders today: open orders");
  const open = pane.getByTestId("order-day-card").nth(2);
  await expect(open.getByTestId("order-day-tile-need_you")).not.toHaveClass("warn");
  await expect(open.getByTestId("order-day-done")).toHaveText("147 done · 4 cancelled");

  // Refreshed while open, every 15 seconds: the card follows in place.
  now = { ...now, stages: STAGES({ accept: 2, prep: 40, ready: 13, way: 18, done: 150, cancelled: 4 }), orders: 222, total_kobo: 130_000_000, need_you: 2, done: 150 };
  await expect(pane.getByTestId("orders-bar")).toHaveText(/^222 orders today · 2 need you/, { timeout: 25_000 });
  await expect(open.getByTestId("order-day-figure")).toHaveText("222 orders · ₦1,300,000");

  // The bar and the card open the Orders page.
  await pane.getByTestId("orders-bar").click();
  await expect(page).toHaveURL(/\/orders(\?stage=[a-z_0-9]+)?$/);
  await page.goto("/chat?with=taskiem");
  await page.getByTestId("order-day-open").click();
  await expect(page).toHaveURL(/\/orders(\?stage=[a-z_0-9]+)?$/);

  // Nothing open (all done or cancelled): no bar.
  now = { ...now, stages: STAGES({ accept: 0, prep: 0, ready: 0, way: 0, done: 218, cancelled: 4 }), orders: 218, need_you: 0, done: 218 };
  await page.goto("/chat?with=taskiem");
  await expect(page.getByTestId("order-day-card")).toHaveCount(3);
  await expect(page.getByTestId("orders-bar")).toHaveCount(0);
});

test("a member who does not work the orders: no bar, and today's orders never asked for", async ({ browser, page }) => {
  await signUp(page);
  // A viewer: neither storefront.manage nor order.handle, with Orders on.
  const email = `viewer-${stamp()}@orderday.test`;
  const added = await page.request.post("/v1/members", { headers: H, data: { email, password: PASSWORD, roles: ["viewer"] } });
  expect(added.status(), await added.text()).toBe(201);
  const viewer = await (await browser.newContext()).newPage();
  const login = await viewer.request.post("/v1/auth/login", { headers: H, data: { email, password: PASSWORD } });
  expect(login.status(), await login.text()).toBe(200);
  const me = (await (await viewer.request.get("/v1/me", { headers: H })).json()) as { permissions?: string[]; areas?: Record<string, boolean> };
  expect(me.areas?.orders).not.toBe(false);
  let asked = 0;
  viewer.on("request", (r) => {
    if (r.url().includes("/v1/orders/today")) asked++;
  });
  await viewer.goto("/chat?with=taskiem");
  await expect(viewer.getByTestId("taskiem-pane")).toBeVisible();
  await viewer.evaluate(() => window.dispatchEvent(new Event("focus")));
  await viewer.waitForTimeout(1500);
  await expect(viewer.getByTestId("orders-bar")).toHaveCount(0);
  expect(asked).toBe(0);
});

test("the bar: 1 needs you, orders waiting for a rider, read again on coming back; yesterday's open card no longer live", async ({ page }) => {
  await signUp(page);
  const done = STAGES({ accept: 0, prep: 0, ready: 0, way: 0, done: 20, cancelled: 0 });
  let now = { day: "2026-12-18", day_end: "22:00", closed: false, stages: STAGES({ accept: 1, prep: 2, ready: 0, way: 0, done: 20, cancelled: 0 }), orders: 23, total_kobo: 1_000_000, need_you: 1, done: 20, cancelled: 0, need_rider: 1, to_make: false };
  let reads = 0;
  await page.route(/\/v1\/orders\/today(\?.*)?$/, (route: Route) => {
    reads++;
    return route.fulfill(json(now));
  });
  const at = (h: number) => new Date(Date.now() - h * 3_600_000).toISOString();
  // Yesterday's card, its day over but not closed yet.
  const messages = [
    {
      id: "d1",
      channel: "web",
      inbound: false,
      kind: "order_day",
      created_at: at(20),
      text: JSON.stringify({ day: "2026-12-17", stages: STAGES({ accept: 0, prep: 3, ready: 1, way: 0, done: 40, cancelled: 2 }), orders: 46, total_kobo: 9_000_000, need_you: 0, done: 40, cancelled: 2 }),
    },
  ];
  await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages })) : q.fallback()));
  await page.route(/\/v1\/taskiem-chat\?after=.*/, (q) => q.fulfill(json({ messages: [] })));
  await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
  for (const [width, height] of [[1280, 900], [360, 800]] as const) {
    await page.setViewportSize({ width, height });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    await expect(pane.getByTestId("orders-bar")).toHaveText("23 orders today · 1 needs you · 1 needs a rider: open orders");
    const card = pane.getByTestId("order-day-card");
    await expect(card).toHaveAttribute("data-state", "past");
    await expect(card).toContainText("Thursday's orders");
    await expect(card).not.toContainText("updates live");
    await expect(card).not.toContainText("Closed");
    await expect(card.getByTestId("order-day-figure")).toHaveText("46 orders · ₦90,000");
    await expect(card.getByTestId("order-day-done")).toHaveText("40 done · 2 cancelled");
    await expect(card.getByRole("link")).toHaveCount(0);
    await card.scrollIntoViewIfNeeded();
    await axeBoth(page, "the bar with a rider, and yesterday's card", width, "chat-rider");
  }

  // Nothing open but an order waiting for a rider: the bar stays.
  now = { ...now, stages: done, need_you: 0, need_rider: 2 };
  const before = reads;
  // Coming back to the page reads again at once.
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(page.getByTestId("orders-bar")).toHaveText("23 orders today · 2 need a rider: give to a rider");
  expect(reads).toBeGreaterThan(before);

  // Nothing open and no rider wanted: hidden.
  now = { ...now, need_rider: 0 };
  await page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
  await expect(page.getByTestId("orders-bar")).toHaveCount(0);
});
