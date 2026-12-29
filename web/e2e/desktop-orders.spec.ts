import { randomUUID } from "node:crypto";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Home and Orders on a computer (docs/spec/web-desktop-redesign.md, phase
// 2): the board, a column for each stage, with the open order beside it; the
// two full lists with theirs; one order in two columns; Home's own columns.
// The orders are stood in for, as order-queue.spec.ts does (and why): here
// an answer to a press moves the order, as the server's does.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const minsAgo = (m: number) => new Date(Date.now() - m * 60_000).toISOString();

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Board Kitchen", email: `board-${randomUUID().slice(0, 8)}@board.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true, money: true } } });
  expect(a.status(), await a.text()).toBe(200);
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), where).toBeLessThanOrEqual(0);
}

interface Row {
  id: string;
  reference: string;
  stage: string;
  who: string;
  linked?: boolean;
  payment: string;
  place_id: string;
  created_at: string;
  total_kobo: number;
  fulfilment: string;
}

const NAMES: Record<string, string> = { to_accept: "To accept", awaiting: "Waiting for the customer", working: "Frying", ready: "Packed", on_the_way: "On the way", done: "Done", cancelled: "Cancelled" };
const NEXT: Record<string, string> = { to_accept: "working", working: "ready", ready: "on_the_way", on_the_way: "done" };
const LINKED = "0192e2e0-0000-7000-8000-0000000000c3";
const PLACES = [
  { id: "p1", name: "Yaba kitchen", main: true },
  { id: "p2", name: "Lekki branch", main: false },
];

const start = (): Row[] => [
  { id: "0192e2e0-0000-7000-8000-0000000000a1", reference: "OR-0001", stage: "to_accept", who: "B•••", payment: "paid", place_id: "p1", created_at: minsAgo(14), total_kobo: 1_500_000, fulfilment: "delivery" },
  { id: "0192e2e0-0000-7000-8000-0000000000a2", reference: "OR-0002", stage: "to_accept", who: "T•••", payment: "on_delivery", place_id: "p2", created_at: minsAgo(9), total_kobo: 640_000, fulfilment: "delivery" },
  { id: LINKED, reference: "P-7QX4", stage: "to_accept", who: "Ada's Kitchen", linked: true, payment: "credit", place_id: "p1", created_at: minsAgo(3), total_kobo: 4_425_000, fulfilment: "pickup" },
  { id: "0192e2e0-0000-7000-8000-0000000000b1", reference: "OR-0010", stage: "working", who: "K•••", payment: "paid", place_id: "p1", created_at: minsAgo(40), total_kobo: 300_000, fulfilment: "delivery" },
  { id: "0192e2e0-0000-7000-8000-0000000000d1", reference: "OR-0020", stage: "on_the_way", who: "Y•••", payment: "on_delivery", place_id: "p1", created_at: minsAgo(70), total_kobo: 900_000, fulfilment: "delivery" },
  { id: "0192e2e0-0000-7000-8000-0000000000e1", reference: "OR-0030", stage: "done", who: "D•••", payment: "paid", place_id: "p1", created_at: minsAgo(200), total_kobo: 500_000, fulfilment: "pickup" },
];

const trade = (r: Row) => ({
  id: r.id, order_reference: r.reference, reference: r.reference, order_status: "received", link: "0192e2e0-0000-7000-8000-0000000000f1", buyer: "t-ada", buyer_name: r.who,
  lines: [{ item: "Jollof rice", unit: "plate", quantity: 12, price_kobo: 368_750 }], total_kobo: r.total_kobo, status: r.stage === "to_accept" ? "received" : "accepted", invoice_at: "delivered", created_at: r.created_at,
});
const order = (r: Row) => ({
  id: r.id, reference: r.reference, stage: r.stage, kind: r.linked ? "trade" : "order", status: r.stage === "to_accept" ? "received" : "accepted", customer: { name: r.who }, fulfilment: r.fulfilment, total_kobo: r.total_kobo,
  basket: [{ id: "1", name: "Jollof rice", quantity: 2, price_kobo: r.total_kobo / 2, line_kobo: r.total_kobo }], payment: r.payment === "on_delivery" ? "on_delivery" : "at_order", ...(r.payment === "paid" ? { paid_at: r.created_at } : {}), created_at: r.created_at,
});

async function standIn(page: Page, rows = start()) {
  const sent: Record<string, unknown>[] = [];
  let refuse = false;
  const tabs = (of: Row[]) => Object.entries(NAMES).map(([stage, name]) => {
    const in_ = of.filter((r) => r.stage === stage);
    return { stage, name, orders: in_.length, total_kobo: in_.reduce((n, r) => n + r.total_kobo, 0) };
  });
  await page.route(/\/v1\/orders\/(queue|today|batch)(\?.*)?$/, async (route: Route) => {
    const url = new URL(route.request().url());
    const place = url.searchParams.get("place");
    const here = rows.filter((r) => !place || r.place_id === place);
    if (url.pathname.endsWith("/today")) return route.fulfill(json({ day: "2026-12-16", day_end: "22:00", stages: tabs(here), orders: here.length, total_kobo: 0, need_you: 0, places: PLACES }));
    if (url.pathname.endsWith("/batch")) {
      const b = route.request().postDataJSON() as { action: string; references: string[] };
      sent.push(b);
      if (refuse) {
        refuse = false;
        return route.fulfill(json({ error: "The network dropped. Try again." }, 502));
      }
      for (const r of rows) if (b.references.includes(r.reference)) r.stage = b.action === "accept" ? "working" : b.action === "decline" ? "cancelled" : b.action;
      return route.fulfill(json({ action: b.action, moved: b.references, not_moved: [] }));
    }
    const stage = url.searchParams.get("stage") ?? "to_accept";
    const kind = url.searchParams.get("kind");
    const pay = url.searchParams.get("payment");
    const orders = here
      .filter((r) => r.stage === stage && (!kind || (kind === "linked") === !!r.linked) && (!pay || r.payment === pay))
      .map((r) => ({ ...r, linked: !!r.linked, kind: r.linked ? "trade" : "order", stage_name: NAMES[r.stage], items: "2 × Jollof rice, 1 × Moi moi", ...(NEXT[r.stage] ? { next: NEXT[r.stage], next_name: NAMES[NEXT[r.stage] ?? ""] } : {}) }));
    return route.fulfill(json({ stage, orders, tabs: tabs(here) }));
  });
  await page.route(/\/v1\/storefront\/orders(\/[^/?]+)?(\?.*)?$/, (route) => {
    const ref = /\/orders\/([^/?]+)/.exec(route.request().url())?.[1];
    if (!ref) return route.fulfill(json({ orders: rows.map(order), waiting: 0 }));
    const r = rows.find((x) => x.reference === ref);
    return route.fulfill(r ? json({ order: order(r), revealed: false }) : json({ error: "Not found." }, 404));
  });
  await page.route(/\/v1\/trade-orders(\/[^/?]+)?(\?.*)?$/, (route) => {
    const id = /\/trade-orders\/([^/?]+)/.exec(route.request().url())?.[1];
    const linked = rows.filter((r) => r.linked);
    if (!id) return route.fulfill(json({ orders: linked.map(trade) }));
    const r = linked.find((x) => x.id === id);
    return route.fulfill(r ? json({ order: trade(r) }) : json({ error: "Not found." }, 404));
  });
  return { sent, rows, refuseNext: () => (refuse = true) };
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
});

const column = (page: Page, stage: string) => page.locator(`[data-testid="board-col"][data-stage="${stage}"]`);
const card = (page: Page, ref: string) => page.locator(`[data-testid="board-card"][data-reference="${ref}"]`);

test("the board: a column a stage, and one press moves an order on", async ({ page }) => {
  await signUp(page);
  const s = await standIn(page);
  await page.goto("/home");
  await page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Orders", exact: true }).click();
  await expect(page).toHaveURL(/\/orders$/);

  // The open stages, by the business's own names; nothing waits for a
  // customer's payment, so that has no column.
  await expect(page.getByTestId("board-col").getByRole("heading")).toHaveText(["To accept 3", "Frying 1", "Packed 0", "On the way 1"]);
  await expect(column(page, "ready")).toContainText("Nothing here.");
  await expect(page.getByRole("link", { name: "Done 1" })).toHaveAttribute("href", "/orders?stage=done");
  const first = card(page, "OR-0001");
  await expect(first).toContainText("14 min");
  await expect(first).toContainText("₦15,000");
  await expect(first).toContainText("Paid");
  await expect(first).toContainText("Yaba kitchen");
  await axeBoth(page, "the board");

  await first.getByRole("button", { name: "Accept OR-0001" }).click();
  await expect(page.getByTestId("board-notice")).toHaveText("OR-0001: Accepted 1");
  await expect(column(page, "working").getByTestId("board-card")).toHaveCount(2);
  await expect(column(page, "to_accept").getByRole("heading")).toHaveText("To accept 2");
  await card(page, "OR-0010").getByRole("button", { name: "Mark packed OR-0010" }).click();
  await expect(column(page, "ready").getByTestId("board-card")).toHaveCount(1);
  expect(s.sent).toMatchObject([
    { action: "accept", references: ["OR-0001"] },
    { action: "ready", references: ["OR-0010"] },
  ]);

  // Refused, it stays where it is, and Try again sends the same press.
  s.refuseNext();
  await card(page, "OR-0002").getByRole("button", { name: "Accept" }).click();
  await expect(page.getByTestId("board-failed")).toContainText("The network dropped.");
  await expect(column(page, "to_accept").getByTestId("board-card")).toHaveCount(2);
  await page.getByTestId("board-failed").getByRole("button", { name: "Try again" }).click();
  await expect(column(page, "to_accept").getByTestId("board-card")).toHaveCount(1);
  expect(s.sent[3]).toEqual(s.sent[2]);

  // Narrowed by payment, and to one place.
  await page.getByRole("button", { name: "Linked businesses" }).click();
  await expect(page.getByTestId("board-card")).toHaveCount(1);
  await expect(column(page, "working")).toContainText("None of these.");
  await page.getByRole("button", { name: "Linked businesses" }).click();
  await page.getByRole("combobox", { name: "Place:" }).selectOption("p2");
  await expect(page).toHaveURL(/\/orders\?place=p2$/);
  await expect(page.getByTestId("board-card")).toHaveCount(1);
});

test("an order opens beside the board, is answered there, and closes back to its card", async ({ page }) => {
  await signUp(page);
  const s = await standIn(page);
  await page.goto("/orders");
  await card(page, "OR-0002").getByRole("link").click();
  await expect(page).toHaveURL(/\/orders\?order=OR-0002$/);
  const panel = page.getByRole("region", { name: "The open order" });
  await expect(panel.getByRole("heading", { name: "Order OR-0002" })).toBeVisible();
  await expect(page.getByTestId("board")).toBeVisible();
  await expect(card(page, "OR-0002").getByRole("link")).toHaveAttribute("aria-current", "true");
  await axeBoth(page, "the board with an order open");

  // Decline asks first, with a reason, as the list's does.
  await panel.getByRole("button", { name: "Decline" }).click();
  const ask = page.getByRole("dialog", { name: "Decline this order?" });
  await ask.getByLabel("Why (if you want to say)").fill("Closing early");
  await ask.getByRole("button", { name: "Decline" }).click();
  await expect(card(page, "OR-0002")).toHaveCount(0);
  expect(s.sent[0]).toMatchObject({ action: "decline", references: ["OR-0002"], note: "Closing early" });
  await expect(panel.getByTestId("board-answer")).toHaveCount(0);

  // Another, accepted beside: its card moves, and it stays open.
  await card(page, "OR-0001").getByRole("link").click();
  await panel.getByRole("button", { name: "Accept" }).click();
  await expect(column(page, "working").getByTestId("board-card")).toHaveCount(2);
  await expect(panel.getByRole("heading", { name: "Order OR-0001" })).toBeVisible();
  await expect(panel.getByTestId("board-answer")).toHaveCount(0);

  // A linked business's order opens as its own page has it.
  await card(page, "P-7QX4").getByRole("link").click();
  await expect(page).toHaveURL(new RegExp(`/orders\\?linked=${LINKED}$`));
  await expect(panel.getByRole("heading", { name: "Answer Ada's Kitchen" })).toBeVisible();
  await axeBoth(page, "the board with a linked order open");
  // Back is the one before; Close gives the focus to its card.
  await page.goBack();
  await expect(panel.getByRole("heading", { name: "Order OR-0001" })).toBeVisible();
  await panel.getByRole("link", { name: "Close" }).or(panel.getByRole("button", { name: "Close" })).click();
  await expect(panel).toHaveCount(0);
  await expect(page).toHaveURL(/\/orders$/);
  await expect(card(page, "OR-0001").getByRole("link")).toBeFocused();

  // Narrower, the address opens the order's own page.
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto("/orders?order=OR-0001");
  await expect(page).toHaveURL(/\/storefront\/orders\/OR-0001$/);
  await expect(page.getByRole("heading", { name: "Order OR-0001" })).toBeVisible();
  await axeBoth(page, "one order in two columns");
});

test("the board by keyboard alone", async ({ page }) => {
  await signUp(page);
  await standIn(page);
  await page.goto("/orders");
  const link = (ref: string) => card(page, ref).getByRole("link");
  await link("OR-0001").focus();
  await page.keyboard.press("ArrowDown");
  await expect(link("OR-0002")).toBeFocused();
  // Packed is empty: → goes past it.
  await page.keyboard.press("ArrowRight");
  await expect(link("OR-0010")).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(link("OR-0020")).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(link("OR-0010")).toBeFocused();
  // Tab is its button; the focus goes with the order it moved.
  await page.keyboard.press("Tab");
  await expect(card(page, "OR-0010").getByRole("button")).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(column(page, "ready").getByTestId("board-card")).toHaveCount(1);
  await expect(link("OR-0010")).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("region", { name: "The open order" }).getByRole("heading", { name: "Order OR-0010" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("region", { name: "The open order" })).toHaveCount(0);
  await expect(link("OR-0010")).toBeFocused();
});

test("Board or List, whichever was chosen last", async ({ page }) => {
  await signUp(page);
  await standIn(page);
  await page.goto("/orders");
  const views = page.getByRole("group", { name: "Show orders as" });
  await expect(views.getByRole("button", { name: "Board" })).toHaveAttribute("aria-pressed", "true");
  await views.getByRole("button", { name: "List" }).click();
  await expect(page).toHaveURL(/\/orders\?stage=to_accept$/);
  await expect(page.getByTestId("queue-row")).toHaveCount(3);
  await axeBoth(page, "the list, with the switch");
  await page.goto("/orders");
  await expect(page.getByTestId("queue-head")).toHaveText("To accept · 3");
  await views.getByRole("button", { name: "Board" }).click();
  await expect(page.getByTestId("board")).toBeVisible();
  await page.goto("/orders");
  await expect(page.getByTestId("board")).toBeVisible();
  // A stage's own address is the list, whatever was chosen; narrower there is no switch.
  await page.goto("/orders?stage=done");
  await expect(page.getByTestId("queue-head")).toHaveText("Done · 1");
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders");
  await expect(page.getByTestId("queue-head")).toBeVisible();
  await expect(views).toHaveCount(0);
});

test("an empty board says so", async ({ page }) => {
  await signUp(page);
  await standIn(page, []);
  await page.goto("/orders");
  await expect(column(page, "to_accept")).toContainText("Nothing to accept.");
  await expect(page.getByTestId("board-card")).toHaveCount(0);
  await axeBoth(page, "an empty board");
});

test("the full lists keep their place, with the open order beside", async ({ page }) => {
  await signUp(page);
  await standIn(page);
  await page.goto("/storefront/orders?status=all");
  await page.getByTestId("order").first().getByRole("link").first().click();
  await expect(page).toHaveURL(/\/storefront\/orders\/OR-0001\?status=all$/);
  const panel = page.getByRole("region", { name: "The open order" });
  await expect(panel.getByRole("heading", { name: "Order OR-0001" })).toBeVisible();
  await expect(page.getByTestId("order").first()).toBeVisible();
  await axeBoth(page, "customers' orders with one open");
  // Close keeps what the list shows.
  await panel.getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(/\/storefront\/orders\?status=all$/);

  await page.goto("/trade-orders");
  await page.getByTestId("trade-order").getByRole("link").first().click();
  await expect(page).toHaveURL(new RegExp(`/trade-orders/${LINKED}$`));
  await expect(panel.getByRole("heading", { name: "Answer Ada's Kitchen" })).toBeVisible();
  await axeBoth(page, "linked orders with one open");
});

test("Home: orders now, the week's money, who owes, and what needs you beside", async ({ page }) => {
  await signUp(page);
  await standIn(page);
  await page.route(/\/v1\/debtors$/, (r) =>
    r.fulfill(json({ debtors: [{ customer_id: "c1", name: "Lagos Business Hub", owed_kobo: 6_850_000, open: 1, late: true, days_late: 9, due_soon: false, credit_kobo: 0 }], total_kobo: 6_850_000, merges: [], can_merge: false })),
  );
  await page.goto("/home");
  const now = page.getByTestId("orders-now");
  await expect(now.getByRole("listitem")).toHaveText(["To accept 3", "Frying 1", "Packed 0", "On the way 1"]);
  await expect(page.getByTestId("home-owed")).toContainText("9 days late");
  await expect(page.getByTestId("home-week")).toBeVisible();
  const needs = page.getByRole("region", { name: /^Needs you/ });
  const at = async () => (await needs.boundingBox()) ?? { x: 0, y: 0 };
  expect((await at()).x).toBeGreaterThan(900);
  await axeBoth(page, "Home on a computer");
  // In view all the way down.
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await expect(needs).toBeInViewport();
  await now.getByRole("link", { name: "To accept 3" }).click();
  await expect(page).toHaveURL(/\/orders\?stage=to_accept$/);

  // A laptop has the same in two columns; a phone keeps its own.
  await page.setViewportSize({ width: 1100, height: 800 });
  await page.goto("/home");
  await expect(now).toBeVisible();
  await axeBoth(page, "Home on a laptop");
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(now).toHaveCount(0);
  await expect(page.getByTestId("home-owed")).toHaveCount(0);
  await expect(needs).toBeVisible();
});
