import { randomUUID } from "node:crypto";
import { expect, test, type Locator, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Selling on a computer (docs/spec/web-desktop-redesign.md, phase 4): stock
// as a table that is searched, with the open item beside it; bookings as a
// week; the storefront's editor with its preview and Publish always beside
// it; riders, deliveries, suppliers and price lists with the open one beside.
// The storefront, the price lists' page and its settings are the server's
// own; what needs companies the e2e server has not is answered here.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Selling Kitchen", email: `sell-${randomUUID().slice(0, 8)}@selling.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

const shop = async (page: Page) => {
  const r = await page.request.put("/v1/storefront", { headers: H, data: { slug: `sell-${randomUUID().slice(0, 8)}`, draft: { name: "Selling Kitchen", phone: "0803 123 4567" } } });
  expect(r.status(), await r.text()).toBe(200);
};

const sideways = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await sideways(page), where).toBeLessThanOrEqual(0);
}

async function box(at: Locator) {
  const b = await at.boundingBox();
  if (!b) throw new Error("it is not on the page");
  return b;
}

const panel = (page: Page) => page.getByTestId("split-panel");

/** The row's own panel, beside it: by a click, then by keyboard alone. */
async function opensBeside(page: Page, row: Locator, name: string) {
  const link = row.getByRole("link").first();
  await link.click();
  await expect(panel(page).getByRole("heading", { name, exact: true })).toBeVisible();
  await expect(link).toHaveAttribute("aria-current", "true");
  const [l, r] = [await box(row), await box(panel(page))];
  expect(l.x + l.width, "the open one is to the right").toBeLessThanOrEqual(r.x);
  await panel(page).getByRole("button", { name: "Close" }).click();
  await expect(panel(page)).toHaveCount(0);
  await link.focus();
  await page.keyboard.press("Enter");
  await expect(panel(page)).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(panel(page)).toHaveCount(0);
  await expect(link).toBeFocused();
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
});

const item = (id: string, name: string, more: object = {}) => ({
  id,
  name,
  unit: "bag",
  category: "",
  count: 30,
  cost_kobo: 4_000_000,
  low_level: 10,
  target_level: 40,
  supplier_id: null,
  supplier: "",
  group_of: "",
  group_name: "",
  low: false,
  suggest: null,
  value_kobo: 120_000_000,
  retired: false,
  sold_as: [],
  ...more,
});
const moved = (id: string, of: string, name: string, before: number, after: number, reason = "received") => ({
  id,
  item_id: of,
  item: name,
  reason,
  before,
  after,
  change: after - before,
  by: "user:x",
  created_at: "2026-10-28T09:00:00Z",
  done_at: "2026-10-28T09:00:00Z",
});

test("stock is a table that is searched, and an item opens beside it with its history", async ({ page }) => {
  await signUp(page);
  const items = [
    item("i-rice", "Rice", { supplier: "Bayo Rice Mills", sold_as: [{ product_id: "p1", name: "Rice, 50 kg", uses: 1, price_kobo: 4_500_000, variant: null, available: true }] }),
    item("i-oil", "Palm oil", { unit: "keg", count: 2, low: true, suggest: 38 }),
    item("i-s", "Polo – Small", { unit: "", group_of: "g1", group_name: "Polo", category: "Clothes", count: 4 }),
    item("i-l", "Polo – Large", { unit: "", group_of: "g1", group_name: "Polo", category: "Clothes", count: 6 }),
  ];
  const all = [moved("m2", "i-oil", "Palm oil", 5, 2, "adjustment"), moved("m1", "i-rice", "Rice", 0, 30)];
  const asked: string[] = [];
  await page.route(/\/v1\/stock$/, (r) => r.fulfill(json({ keeps_stock: true, items: [{ id: "p1", name: "Rice, 50 kg", available: true, stock: 30, unit: "bag" }] })));
  await page.route(/\/v1\/stock\/stock-items\?/, (r) => r.fulfill(json({ keeps_stock: true, items, value_kobo: 120_000_000, low: 1 })));
  await page.route(/\/v1\/stock\/sales$/, (r) => r.fulfill(json({ day: "2026-10-29", total_kobo: 9_000_000, by_how: { cash: 9_000_000 }, count: 1, waiting: 0, top: [], unsold: [], sales: [] })));
  await page.route(/\/v1\/stock\/movements\?/, (r) => {
    const of = new URL(r.request().url()).searchParams.get("item") ?? "";
    if (of) asked.push(of);
    return r.fulfill(json({ movements: all.filter((m) => !of || m.item_id === of) }));
  });
  await page.goto("/storefront/stock");
  const tabs = page.getByRole("navigation", { name: "Storefront" });
  await expect(tabs.getByRole("group", { name: "Your page" }).getByRole("link")).toHaveText(["Page", "Look", "Fronts"]);
  await expect(tabs.getByRole("group", { name: "Goods" }).getByRole("link")).toHaveText(["Stock", "Suppliers", "Price lists"]);
  // Today's sales, and what is low beside them.
  const [hero, low] = [await box(page.getByTestId("sales-hero")), await box(page.getByRole("region", { name: "Low on stock" }))];
  expect(hero.x + hero.width).toBeLessThanOrEqual(low.x);
  expect(Math.abs(hero.y - low.y)).toBeLessThan(24);
  const rows = page.getByTestId("stock-row");
  await expect(rows).toHaveCount(4);
  await expect(page.getByRole("table", { name: "What you count" }).getByRole("columnheader")).toHaveText(["Item", "Sold as", "Cost", "Reorder at", "Left"]);
  await expect(page.getByTestId("stock-group")).toContainText("Polo");
  await expect(page.getByTestId("movement")).toHaveCount(2);
  await axeBoth(page, "stock as a table");

  // Searched by its supplier, a product's name (all its sizes) and a size.
  const search = page.getByRole("searchbox", { name: "Search what you count" });
  await search.fill("bayo");
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("Rice");
  await search.fill("polo");
  await expect(rows).toHaveCount(2);
  await search.fill("large");
  await expect(rows).toHaveCount(1);
  await expect(page.getByTestId("stock-group")).toHaveCount(1);
  await search.fill("nothing like it");
  await expect(page.getByText("Nothing you count matches “nothing like it”.")).toBeVisible();
  await search.fill("");

  await opensBeside(page, rows.filter({ hasText: "Palm oil" }), "Palm oil");
  await rows.filter({ hasText: "Palm oil" }).getByRole("link").click();
  const open = page.getByTestId("stock-open");
  await expect(open).toContainText("2 kegs");
  await expect(open.getByTestId("item-movement")).toHaveText(/Adjusted -3/);
  expect(asked).toContain("i-oil");
  await axeBoth(page, "an item beside the table");
  await open.getByRole("button", { name: "Record stock of Palm oil" }).click();
  await expect(page.getByRole("dialog")).toContainText("Now: 2 kegs.");
  // Esc closes the form over the page, not the item under it.
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(open).toBeVisible();

  // Narrower, the item is a page of its own that leads back; so on a phone.
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 844 });
    await expect(page.getByRole("heading", { level: 1, name: "Palm oil" })).toBeVisible();
    expect(await sideways(page)).toBeLessThanOrEqual(0);
  }
  await axeBoth(page, "an item on a phone");
  await page.getByRole("link", { name: "Stock", exact: true }).first().click();
  await expect(page.getByRole("heading", { level: 1, name: "Stock" })).toBeVisible();
  await expect(page.getByRole("button", { name: "History of Rice" })).toBeVisible();
});

test("bookings are a week, moved through, with the open one beside", async ({ page }) => {
  await signUp(page);
  await shop(page);
  // Tuesday, 10 November 2026, 10:00 in Lagos.
  await page.clock.setFixedTime(new Date("2026-11-10T09:00:00Z"));
  const booking = (reference: string, service_name: string, starts_at: string, ends_at: string, status = "accepted") => ({
    id: reference,
    reference,
    kind: "booking",
    status,
    customer: { name: "N•••", phone: "•••0142" },
    basket: [],
    total_kobo: 500_000,
    payment: "after_accept",
    created_at: "2026-11-09T09:00:00Z",
    service_name,
    starts_at,
    ends_at,
  });
  const list = [
    booking("B-ONE", "Cake tasting", "2026-11-10T10:00:00Z", "2026-11-10T11:00:00Z"),
    booking("B-TWO", "Party menu talk", "2026-11-10T10:30:00Z", "2026-11-10T11:30:00Z", "received"),
    booking("B-THREE", "Cake tasting", "2026-11-18T08:00:00Z", "2026-11-18T09:00:00Z"),
  ];
  const asked: string[] = [];
  await page.route(/\/v1\/storefront\/bookings\?/, (r) => {
    const q = new URL(r.request().url()).searchParams;
    const [from, to] = [q.get("from") ?? "", q.get("to") ?? ""];
    asked.push(from);
    return r.fulfill(json({ bookings: list.filter((b) => b.starts_at >= from && b.starts_at < to) }));
  });
  await page.route(/\/v1\/storefront\/orders\/B-/, (r) => r.fulfill(json({ order: list.find((b) => r.request().url().includes(`${b.reference}`)), revealed: false })));
  await page.goto("/storefront/bookings");
  await expect(page.getByRole("heading", { name: "9 Nov to 15 Nov" })).toBeVisible();
  const blocks = page.getByTestId("week-booking");
  await expect(page.getByRole("region", { name: "Today, Tue 10 Nov" }).getByRole("link")).toHaveCount(2);
  // Two at the same time stand side by side, the later one lower.
  const [a, b] = [await box(blocks.nth(0)), await box(blocks.nth(1))];
  expect(a.x + a.width).toBeLessThanOrEqual(b.x);
  expect(b.y - a.y).toBeGreaterThan(20);
  await axeBoth(page, "the bookings week");

  await opensBeside(page, blocks.filter({ hasText: "Party menu talk" }), "Booking B-TWO");
  await blocks.filter({ hasText: "Party menu talk" }).getByRole("link").click();
  await expect(panel(page).getByRole("button", { name: /^Move/ })).toBeVisible();
  await expect(panel(page).getByRole("button", { name: /^Cancel/ })).toBeVisible();
  await axeBoth(page, "a booking beside the week");

  // The week after, from the server; this week is one press back.
  await page.getByRole("button", { name: "The week after" }).click();
  await expect(page).toHaveURL(/\?week=2026-11-16$/);
  await expect(panel(page)).toHaveCount(0);
  await expect(blocks).toHaveCount(1);
  expect(asked).toContain("2026-11-16");
  await page.getByRole("button", { name: "This week" }).click();
  await expect(page).toHaveURL(/\/storefront\/bookings$/);
  await expect(blocks).toHaveCount(2);

  // As a list, remembered; a phone has the list alone.
  await page.getByRole("group", { name: "Show bookings as" }).getByRole("button", { name: "List" }).click();
  await expect(page.getByTestId("booking")).toHaveCount(3);
  await page.reload();
  await expect(page.getByTestId("booking")).toHaveCount(3);
  await axeBoth(page, "the bookings as a list");
  await page.getByRole("group", { name: "Show bookings as" }).getByRole("button", { name: "Week" }).click();
  await expect(blocks).toHaveCount(2);
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.getByTestId("booking")).toHaveCount(3);
  await expect(page.getByRole("group", { name: "Show bookings as" })).toHaveCount(0);
});

test("the storefront's editor keeps its preview and Publish beside every part", async ({ page }) => {
  await signUp(page);
  await shop(page);
  await page.goto("/storefront");
  const preview = page.getByRole("complementary", { name: "Preview of your page" });
  const publish = page.getByRole("button", { name: "Publish", exact: true });
  await expect(preview).toContainText("Selling Kitchen");
  await axeBoth(page, "the storefront's editor");
  const parts = page.getByRole("navigation", { name: "On this page" });
  await expect(parts.getByRole("link", { name: "Status" })).toHaveAttribute("aria-current", "true");
  await parts.getByRole("link", { name: "Your own domain" }).click();
  await expect(page.getByRole("heading", { name: "Your own domain" })).toBeInViewport();
  await expect(parts.getByRole("link", { name: "Your own domain" })).toHaveAttribute("aria-current", "true");
  await expect(preview).toBeInViewport();
  await expect(publish).toBeInViewport();
  // The last part is as far down as the first is up, with the preview still there.
  await parts.getByRole("link", { name: "Business card" }).click();
  await expect(page.getByRole("heading", { name: "Business card" })).toBeInViewport();
  await page.getByLabel("Business name").fill("Basira's Table");
  await expect(preview).toContainText("Basira's Table");
  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Draft saved." })).toBeInViewport();
  await expect(page.getByRole("button", { name: "Save draft" })).toBeDisabled();

  // A phone keeps its one column, with the buttons at the top.
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(parts).toHaveCount(0);
  await expect(publish).toHaveCount(1);
  expect(await sideways(page)).toBeLessThanOrEqual(0);
});

test("before the storefront is made, Fronts says how to make it", async ({ page }) => {
  await signUp(page);
  await page.goto("/storefront/fronts");
  await expect(page.getByText("You have no storefront yet.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Create your storefront" })).toHaveAttribute("href", "/storefront");
  await expect(page.getByRole("alert")).toHaveCount(0);
  await axeBoth(page, "fronts with no storefront");
});

test("riders and deliveries open beside their lists", async ({ page }) => {
  await signUp(page);
  const rider = (id: string, name: string, more: object = {}) => ({
    id,
    name,
    phone: "+2348025550201",
    zones: ["Yaba", "Surulere"],
    fee_kobo: 150_000,
    active: true,
    reached: "sms",
    presence: { state: "free" },
    created_at: "2026-10-01T09:00:00Z",
    today: 2,
    ...more,
  });
  await page.route(/\/v1\/riders(\?.*)?$/, (r) =>
    r.fulfill(json({ riders: [rider("r1", "Kunle"), rider("r2", "Ibrahim", { bank: "GTBank •••6789", reached: "whatsapp", not_answering: true })], zones: [], tap_in_url: "https://wa.me/234?text=RIDE" })),
  );
  await page.goto("/storefront/riders");
  const rows = page.getByTestId("rider");
  await expect(rows).toHaveCount(2);
  // The riders' link stands beside them while none is open.
  await expect(page.getByTestId("split-idle")).toContainText("The link for riders");
  await axeBoth(page, "riders");
  await opensBeside(page, rows.filter({ hasText: "Kunle" }), "Kunle");
  await rows.filter({ hasText: "Kunle" }).getByRole("link").click();
  await expect(panel(page).getByRole("button", { name: "Send the link again to Kunle" })).toBeVisible();
  await expect(panel(page)).toContainText("Yaba, Surulere");
  await panel(page).getByRole("button", { name: "Change Kunle" }).click();
  await expect(page.getByRole("dialog", { name: "Change Kunle" })).toBeVisible();
  await page.keyboard.press("Escape");
  await rows.filter({ hasText: "Ibrahim" }).getByRole("link").click();
  await expect(panel(page)).toContainText("Not answering offers today");
  await axeBoth(page, "a rider beside the list");
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(rows.first().getByRole("button", { name: "Retire Kunle" })).toBeVisible();
  await page.setViewportSize({ width: 1440, height: 900 });

  const asked: string[] = [];
  await page.route(/\/v1\/deliveries(\?.*)?$/, (r) => {
    asked.push(new URL(r.request().url()).search);
    return r.fulfill(
      json({
        deliveries: [
          { id: "d1", order_id: "o1", reference: "P-ONE", rider_id: "r1", rider: "Kunle", status: "picked_up", offered_at: "2026-11-10T08:00:00Z", fee_kobo: 150_000, zone: "Yaba", late: "arrival" },
          { id: "d2", order_id: "o2", reference: "P-TWO", rider_id: "r2", rider: "Ibrahim", status: "delivered", offered_at: "2026-11-10T08:00:00Z", delivered_at: "2026-11-10T09:00:00Z", fee_kobo: 0 },
        ],
      }),
    );
  });
  await page.route(/\/v1\/dispatch\/workflow$/, (r) => r.fulfill(json({ on: true, workflow_id: "w1" })));
  await page.route(/\/v1\/storefront\/orders\/P-(ONE|TWO)$/, (r) =>
    r.fulfill(
      json({
        order: { id: "o1", reference: r.request().url().split("/").pop(), kind: "order", status: "accepted", customer: { name: "F•••" }, basket: [], total_kobo: 1_160_000, payment: "after_accept", created_at: "2026-11-10T08:00:00Z" },
        revealed: false,
      }),
    ),
  );
  await page.goto("/storefront/deliveries?open=true");
  const deliveries = page.getByTestId("delivery");
  await expect(deliveries).toHaveCount(2);
  await expect(deliveries.first()).toContainText("Not arrived in time");
  await axeBoth(page, "deliveries");
  await opensBeside(page, deliveries.first(), "Order P-ONE");
  // Opened and closed, it is still those under way.
  await expect(page).toHaveURL(/\/storefront\/deliveries\?open=true$/);
  expect(new Set(asked)).toEqual(new Set(["?open=true"]));
});

test("suppliers and price lists open beside their lists", async ({ page }) => {
  await signUp(page);
  const supplier = (id: string, name: string, more: object = {}) => ({ id, name, phone: "+2348035550101", reached: "whatsapp", owed_kobo: 0, open: 0, invited_at: null, created_at: "2026-10-01T09:00:00Z", retired_at: null, ...more });
  await page.route(/\/v1\/stock\/suppliers(\?.*)?$/, (r) =>
    r.fulfill(json({ suppliers: [supplier("s1", "Bayo Rice Mills", { owed_kobo: 82_000_000, open: 1 }), supplier("s2", "Mama Tunde", { reached: "sms" })], settings: { purchase_limit_kobo: null } })),
  );
  const order = (id: string, reference: string, supplier_id: string, name: string) => ({ id, reference, supplier_id, supplier: name, lines: [{ item_id: "x", item: "Rice", unit: "bag", quantity: 20, received: 0, price_kobo: 4_100_000 }], total_kobo: 82_000_000, status: "sent", drafted_by: "user:x", approved_by: null, sent_at: "2026-11-01T09:00:00Z", confirmed_at: null, confirmed_how: null, counter: null, counter_at: null, received_at: null, cancelled_at: null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: "2026-11-01T09:00:00Z" });
  await page.route(/\/v1\/stock\/purchases$/, (r) => r.fulfill(json({ purchases: [order("u1", "P-7U32UY", "s1", "Bayo Rice Mills"), order("u2", "P-OTHER", "s2", "Mama Tunde")] })));
  await page.route(/\/v1\/stock\/suppliers\/s[12]\/items$/, (r) => r.fulfill(json({ items: [] })));
  await page.goto("/storefront/suppliers");
  const rows = page.getByTestId("supplier");
  await expect(rows).toHaveCount(2);
  await expect(rows.first()).toContainText("₦820,000");
  await axeBoth(page, "suppliers");
  await opensBeside(page, rows.first(), "Bayo Rice Mills");
  await rows.first().getByRole("link").click();
  await expect(panel(page).getByTestId("supplier-order")).toHaveCount(1);
  await expect(panel(page).getByTestId("supplier-order")).toContainText("P-7U32UY");
  await expect(panel(page)).toContainText("Nothing yet. The first order of each item asks how to treat it.");
  await expect(panel(page).getByRole("button", { name: "Change Bayo Rice Mills" })).toBeVisible();
  await axeBoth(page, "a supplier beside the list");

  await page.route(/\/v1\/links$/, (r) => r.fulfill(json({ links: [{ id: "l1", name: "Eko Events", state: "active", role: "buyer" }], sent: [] })));
  await page.route(/\/v1\/price-lists$/, (r) =>
    r.fulfill(json({ lists: [{ id: "t1", name: "Trade prices", links: ["l1"], updated_at: "2026-11-01T09:00:00Z", items: [{ item_id: "i1", name: "Jollof rice", unit: "plate", price_kobo: 360_000, min_quantity: 20, available: true }] }] })),
  );
  await page.goto("/storefront/price-lists");
  const lists = page.getByTestId("price-list");
  await expect(lists).toContainText("Eko Events");
  await opensBeside(page, lists.first(), "Trade prices");
  await lists.first().getByRole("link").click();
  await expect(panel(page).getByTestId("price-list-item")).toContainText("₦3,600 a plate · at least 20");
  await expect(panel(page).getByRole("button", { name: "Their prices for Eko Events" })).toBeVisible();
  await axeBoth(page, "a price list beside the others");
});
