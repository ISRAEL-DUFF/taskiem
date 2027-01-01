import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// The order queue on the web (docs/spec/busy-day.md, phase 2; the drawing's
// "10 · The queue on the web"): a desk's Orders page, its stages with their
// counts, the places, one stage's orders oldest first, ticks and the
// selection bar, the keys, Decline asking first, and Show more. The queue's
// server answers are stood in for (api/order_batch_test.go follows the
// orders themselves through a batch on the real server): placing real
// orders in this suite needs a published shop whose price check reads rows
// serve.sh has no service for (one-product.spec.ts). Set ORDER_QUEUE_SHOTS
// to a folder to keep screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const shots = process.env.ORDER_QUEUE_SHOTS;

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Iya Basira Kitchen", email: `q-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@queue.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } });
  expect(a.status(), await a.text()).toBe(200);
}

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

const minsAgo = (m: number) => new Date(Date.now() - m * 60_000).toISOString();

type Row = Record<string, unknown> & { reference: string };
const row = (reference: string, over: Partial<Row> = {}): Row => ({
  id: `0192e2e0-0000-7000-8000-00000000${reference.slice(-4)}`,
  reference,
  kind: "order",
  linked: false,
  stage: "to_accept",
  stage_name: "To accept",
  next: "working",
  next_name: "Preparing",
  who: "B•••",
  items: "2 × Jollof rice, 1 × Moi moi",
  total_kobo: 1_500_000,
  payment: "paid",
  fulfilment: "delivery",
  place_id: "p1",
  created_at: minsAgo(3),
  ...over,
});

const TO_ACCEPT = [
  row("OR-0001", { created_at: minsAgo(14), note: true }),
  row("OR-0002", { who: "T•••", payment: "on_delivery", created_at: minsAgo(9), taken: { user_id: "u2", name: "Tunde Bello", mine: false, since: minsAgo(2) } }),
  row("P-7QX4", { kind: "trade", linked: true, who: "Ada's Kitchen", payment: "credit", total_kobo: 4_425_000, created_at: minsAgo(3) }),
];
const MORE = [row("OR-0004", { who: "K•••", total_kobo: 800_050, created_at: minsAgo(1) })];
const PREPARING = [
  row("OR-0010", { stage: "working", stage_name: "Preparing", next: "ready", next_name: "Ready", accepted_by_itself: true, created_at: minsAgo(40), taken: { user_id: "u1", name: "Basira", mine: true, since: minsAgo(5) } }),
];

const tabs = (toAccept: number) => [
  { stage: "to_accept", name: "To accept", orders: toAccept, total_kobo: 12_000_000 },
  { stage: "working", name: "Preparing", orders: 38, total_kobo: 40_000_000 },
  { stage: "ready", name: "Ready", orders: 9, total_kobo: 9_000_000 },
  { stage: "on_the_way", name: "On the way", orders: 21, total_kobo: 21_000_000 },
  { stage: "done", name: "Done", orders: 143, total_kobo: 143_000_000 },
  { stage: "cancelled", name: "Cancelled", orders: 4, total_kobo: 400_000 },
];

const PLACES = [
  { id: "p1", name: "Yaba kitchen", address: "12 Herbert Macaulay Way", pickup: true, zones: [], main: true },
  { id: "p2", name: "Lekki branch", address: "3 Admiralty Way", pickup: true, zones: [], main: false },
];

/** The queue's server, stood in for: what was asked and sent. */
async function standIn(page: Page, opts: { toAccept?: number; places?: boolean; preparing?: Row[] } = {}) {
  const toAccept = opts.toAccept ?? 12;
  const asked: URL[] = [];
  const sent: Record<string, unknown>[] = [];
  let answer: (body: Record<string, unknown>) => unknown = (b) => ({ action: b.action, moved: b.references, not_moved: [] });
  await page.route(/\/v1\/orders\/(queue|today|batch)(\?.*)?$/, async (route: Route) => {
    const r = route.request();
    const url = new URL(r.url());
    if (url.pathname === "/v1/orders/batch") {
      const body = r.postDataJSON() as Record<string, unknown>;
      sent.push(body);
      return route.fulfill(json(answer(body)));
    }
    if (url.pathname === "/v1/orders/today")
      return route.fulfill(json({ day: "2026-12-16", day_end: "22:00", stages: tabs(toAccept), orders: 227, total_kobo: 225_400_000, need_you: toAccept, ...(opts.places ? { places: PLACES } : {}) }));
    asked.push(url);
    const stage = url.searchParams.get("stage") ?? "to_accept";
    const place = url.searchParams.get("place");
    const t = tabs(toAccept).map((x) => (place === "p2" ? { ...x, orders: Math.floor(x.orders / 3) } : x));
    let orders: Row[] = [];
    let next: string | undefined;
    if (stage === "to_accept" && toAccept > 0) {
      if (url.searchParams.get("cursor") === "c2") orders = MORE;
      else {
        orders = TO_ACCEPT;
        next = "c2";
      }
    }
    if (stage === "working") orders = opts.preparing ?? PREPARING;
    if (url.searchParams.get("kind") === "linked") orders = orders.filter((o) => o.linked);
    if (url.searchParams.get("limit") === "1") orders = orders.slice(0, 1);
    return route.fulfill(json({ stage, orders, tabs: t, ...(next ? { next_cursor: next } : {}) }));
  });
  return { asked, sent, answerWith: (f: typeof answer) => (answer = f) };
}

async function axeBoth(page: Page, where: string, width: number, shot?: string) {
  const found: string[] = [];
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.waitForTimeout(150);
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

test("the queue: stages, rows, ticks, Accept, the keys, Decline and Show more", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page);
  const q = await standIn(page, { places: true });
  // A desk: the stages and places at the side.
  await page.setViewportSize({ width: 1440, height: 900 });

  // Orders in the menu opens the board on a window this wide
  // (desktop-orders.spec.ts); List is the queue, on To accept.
  await page.goto("/home");
  await page.getByRole("navigation").getByRole("link", { name: "Orders", exact: true }).first().click();
  await page.getByRole("group", { name: "Show orders as" }).getByRole("button", { name: "List" }).click();
  await expect(page).toHaveURL(/\/orders\?stage=to_accept$/);
  await expect(page.getByTestId("queue-head")).toHaveText("To accept · 12");
  const stages = page.getByRole("navigation", { name: "Stages" });
  for (const [name, n] of [["To accept", 12], ["Preparing", 38], ["Ready", 9], ["On the way", 21], ["Done", 143], ["Cancelled", 4]] as const)
    await expect(stages.getByRole("button", { name: `${name} ${n}` })).toBeVisible();
  await expect(stages.getByRole("button", { name: "To accept 12" })).toHaveAttribute("aria-pressed", "true");

  // The place picker over the list: All places, and each place with what
  // this stage holds there (no list of places at the side), and the full
  // lists.
  await expect(page.getByRole("navigation", { name: "Places" })).toHaveCount(0);
  const placePick = page.getByRole("combobox", { name: "Place:" });
  await expect(placePick).toHaveValue("");
  await expect(placePick.locator("option")).toHaveText(["All places", "Yaba kitchen · 12", "Lekki branch · 4"]);
  await expect(page.getByRole("link", { name: "All customer orders" })).toHaveAttribute("href", "/storefront/orders");
  await expect(page.getByRole("link", { name: "All linked orders" })).toHaveAttribute("href", "/trade-orders");

  // The rows, oldest first: who, items, payment, whole naira, waiting, tags.
  const rows = page.getByTestId("queue-row");
  await expect(rows).toHaveCount(3);
  await expect(rows.nth(0)).toContainText("OR-0001");
  await expect(rows.nth(0)).toContainText("2 × Jollof rice, 1 × Moi moi");
  await expect(rows.nth(0)).toContainText("Paid");
  await expect(rows.nth(0)).toContainText("₦15,000");
  await expect(rows.nth(0)).toContainText("14 min");
  await expect(rows.nth(0)).toContainText("Note");
  await expect(rows.nth(1)).toContainText("Pay on delivery");
  await expect(rows.nth(1)).toContainText("Tunde is on it");
  await expect(rows.nth(2)).toContainText("Ada's Kitchen");
  await expect(rows.nth(2)).toContainText("₦44,250");
  await expect(page.getByTestId("queue-keys")).toContainText("I'm on it");
  // The first row is the current one.
  await expect(rows.nth(0)).toHaveAttribute("aria-current", "true");
  await axeBoth(page, "the queue", 1440, "queue");

  // Ticked: the bar counts and adds up; Accept sends the ticked ones.
  await page.getByRole("checkbox", { name: "Select OR-0001" }).check();
  await page.getByRole("checkbox", { name: "Select OR-0002" }).check();
  await page.getByRole("checkbox", { name: "Select P-7QX4" }).check();
  await expect(page.getByTestId("queue-selected")).toHaveText("3 selected · ₦74,250");
  const bar = page.getByTestId("queue-bar");
  await expect(bar.getByRole("button", { name: "Decline" })).toBeVisible();
  await axeBoth(page, "the queue with three ticked", 1440, "queue-ticked");
  q.answerWith((b) => ({ action: b.action, moved: ["OR-0001", "P-7QX4"], not_moved: [{ reference: "OR-0002", why: "Cas is on it." }] }));
  await bar.getByRole("button", { name: "Accept 3" }).click();
  await expect(page.getByTestId("queue-notice")).toHaveText("Accepted 2. 1 not: Cas is on it.");
  expect(q.sent).toHaveLength(1);
  expect(q.sent[0]).toMatchObject({ action: "accept", references: ["OR-0001", "OR-0002", "P-7QX4"] });
  expect(String(q.sent[0]?.key).length).toBeGreaterThanOrEqual(8);
  // The one not moved stays ticked (the stand-in still lists all three).
  await expect(page.getByTestId("queue-selected")).toHaveText("1 selected · ₦15,000");
  await bar.getByRole("button", { name: "Clear" }).click();
  await expect(bar).toHaveCount(0);

  // Keys: ↓ moves the cursor, X ticks, A accepts the ticked; with none
  // ticked, A takes the cursor's row; each press has its own key.
  q.answerWith((b) => ({ action: b.action, moved: b.references, not_moved: [] }));
  // A click on a row makes it the current one.
  await rows.nth(0).getByRole("cell", { name: "2 × Jollof rice, 1 × Moi moi" }).click();
  await expect(rows.nth(0)).toHaveAttribute("aria-current", "true");
  await page.keyboard.press("ArrowDown");
  await expect(rows.nth(1)).toHaveAttribute("aria-current", "true");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowUp");
  await expect(rows.nth(1)).toHaveAttribute("aria-current", "true");
  await page.keyboard.press("x");
  await expect(page.getByRole("checkbox", { name: "Select OR-0002" })).toBeChecked();
  await page.keyboard.press("a");
  await expect(page.getByTestId("queue-notice")).toHaveText("Accepted 1");
  expect(q.sent[1]).toMatchObject({ action: "accept", references: ["OR-0002"] });
  // The notice comes before the batch has ended: a key pressed until then does nothing.
  await expect(page.getByTestId("queue-main")).toHaveAttribute("aria-busy", "false");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("a");
  await expect.poll(() => q.sent.length).toBe(3);
  expect(q.sent[2]).toMatchObject({ action: "accept", references: ["P-7QX4"] });
  expect(q.sent[2]?.key).not.toBe(q.sent[1]?.key);
  // A key pressed while a batch is sent waits for none: wait for it to end.
  await expect(page.getByTestId("queue-main")).toHaveAttribute("aria-busy", "false");

  // T: I'm on it, for the cursor's row.
  await page.keyboard.press("t");
  await expect.poll(() => q.sent.length).toBe(4);
  expect(q.sent[3]).toMatchObject({ action: "take", references: ["P-7QX4"] });
  await expect(page.getByTestId("queue-main")).toHaveAttribute("aria-busy", "false");

  // D asks first, with a reason, then declines.
  await page.keyboard.press("ArrowUp");
  await page.keyboard.press("d");
  const ask = page.getByRole("dialog", { name: "Decline this order?" });
  await expect(ask).toBeVisible();
  expect(q.sent).toHaveLength(4);
  await axeBoth(page, "Decline asks first", 1440, "queue-decline");
  await ask.getByLabel("Why (if you want to say)").fill("Out of moi moi today");
  // Keys stay out of the box while typing.
  await expect.poll(() => q.sent.length).toBe(4);
  await ask.getByRole("button", { name: "Decline" }).click();
  await expect.poll(() => q.sent.length).toBe(5);
  expect(q.sent[4]).toMatchObject({ action: "decline", references: ["OR-0002"], note: "Out of moi moi today" });
  await expect(page.getByTestId("queue-notice")).toHaveText("Declined 1");

  // Show more: the next page, after the first.
  await page.getByRole("button", { name: "Show more" }).click();
  await expect(rows).toHaveCount(4);
  await expect(rows.nth(3)).toContainText("OR-0004");
  await expect(rows.nth(3)).toContainText("₦8,001");
  expect(q.asked.some((u) => u.searchParams.get("cursor") === "c2")).toBe(true);
  await expect(page.getByRole("button", { name: "Show more" })).toHaveCount(0);

  // A chip narrows the list.
  await page.getByRole("button", { name: "Linked businesses" }).click();
  await expect(rows).toHaveCount(1);
  await expect(page.getByRole("button", { name: "Linked businesses" })).toHaveAttribute("aria-pressed", "true");
  expect(q.asked.some((u) => u.searchParams.get("kind") === "linked" && !u.searchParams.get("place"))).toBe(true);

  // A place chosen: the list is that place's, and the address says so.
  await placePick.selectOption("p2");
  await expect(page).toHaveURL(/[?&]place=p2(&|$)/);
  await expect(placePick).toHaveValue("p2");
  await expect.poll(() => q.asked.some((u) => u.searchParams.get("place") === "p2" && u.searchParams.get("limit") !== "1")).toBe(true);
  // All places again.
  await placePick.selectOption("");
  await expect(page).not.toHaveURL(/[?&]place=/);
  await expect(placePick).toHaveValue("");

  // Enter opens the cursor's order: a linked one on its own page.
  await page.getByTestId("queue-head").click();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(`/trade-orders/${String(TO_ACCEPT[2]?.id)}`);
});

test("Enter opens a customer's order, and a stage's own actions show", async ({ page }) => {
  await signUp(page);
  const q = await standIn(page);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders?stage=working");
  await expect(page.getByTestId("queue-head")).toHaveText("Preparing · 38");
  const rows = page.getByTestId("queue-row");
  await expect(rows).toHaveCount(1);
  await expect(rows.nth(0)).toContainText("I'm on it");
  await expect(rows.nth(0)).toContainText("Accepted by itself");
  await expect(rows.nth(0)).toContainText("40 min");
  // A laptop: the stages above the table, which still fits.
  await axeBoth(page, "Preparing", 1280, "queue-preparing");
  await page.getByRole("checkbox", { name: "Select OR-0010" }).check();
  const bar = page.getByTestId("queue-bar");
  await expect(bar.getByRole("button", { name: "Take 1" })).toBeVisible();
  await bar.getByRole("button", { name: "Mark ready" }).click();
  await expect(page.getByTestId("queue-notice")).toHaveText("Moved 1 to ready");
  expect(q.sent[0]).toMatchObject({ action: "ready", references: ["OR-0010"] });
  // Moved, it is unticked. T on an order already mine lets it go.
  await expect(bar).toHaveCount(0);
  await expect(page.getByTestId("queue-main")).toHaveAttribute("aria-busy", "false");
  await page.getByTestId("queue-head").click();
  await page.keyboard.press("t");
  await expect.poll(() => q.sent.length).toBe(2);
  expect(q.sent[1]).toMatchObject({ action: "let_go", references: ["OR-0010"] });
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/storefront\/orders\/OR-0010$/);
});

test("with none to accept it lands on the first open stage with orders, and fits a phone", async ({ page }) => {
  await signUp(page);
  await standIn(page, { toAccept: 0 });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/orders");
  await expect(page).toHaveURL(/\/orders\?stage=working$/);
  await expect(page.getByTestId("queue-head")).toHaveText("Preparing · 38");
  // One place: no place picker.
  await expect(page.getByTestId("queue-place-pick")).toHaveCount(0);
  await axeBoth(page, "the queue on a phone", 390, "queue-phone");
  await page.setViewportSize({ width: 360, height: 800 });
  await axeBoth(page, "the queue on a small phone", 360);
  // To accept, empty, says so.
  await page.getByRole("navigation", { name: "Stages" }).getByRole("button", { name: "To accept 0" }).click();
  await expect(page.getByText("Nothing in To accept right now.")).toBeVisible();
});

test("R on ticked orders going to different stages sends each stage's in turn", async ({ page }) => {
  await signUp(page);
  const q = await standIn(page, {
    preparing: [
      row("OR-0020", { stage: "working", stage_name: "Cutting", next: "working2", next_name: "Sewing", created_at: minsAgo(30) }),
      row("OR-0021", { stage: "working", stage_name: "Cutting", next: "ready", next_name: "Ready", created_at: minsAgo(20) }),
    ],
  });
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders?stage=working");
  await expect(page.getByTestId("queue-row")).toHaveCount(2);
  await page.getByRole("checkbox", { name: "Select OR-0020" }).check();
  await page.getByRole("checkbox", { name: "Select OR-0021" }).check();
  await page.getByTestId("queue-head").click();
  await page.keyboard.press("r");
  await expect.poll(() => q.sent.length).toBe(2);
  expect(q.sent.map((b) => [b.action, b.references])).toEqual(
    expect.arrayContaining([
      ["working2", ["OR-0020"]],
      ["ready", ["OR-0021"]],
    ]),
  );
});
