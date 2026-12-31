import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// What the customer sees (docs/spec/busy-day.md, phase 6): an order in a
// person's chat with a business is one card that moves through the
// business's stages. The Orders settings' Customers switch is saved on the
// real server and read back; the cards' states, the items taken off, the
// usual time and Rate your order are drawn from the messages answer, stood
// in for as the other chat specs do (api/order_card_test.go follows the
// order on the real server); the business's side shows the same card
// without Rate. Set ORDER_CARD_SHOTS to a folder to keep screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const shots = process.env.ORDER_CARD_SHOTS;
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const ago = (min: number) => new Date(Date.now() - min * 60_000).toISOString();

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `oc-${letters()}-${Math.random().toString(36).slice(2, 8)}@card.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } });
  expect(a.status(), await a.text()).toBe(200);
}

/** Axe in both themes at this width, nothing wider than it, and a
 * screenshot of each when asked. */
async function axeBoth(page: Page, where: string, width: number, shot?: string) {
  const found: string[] = [];
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.waitForTimeout(150);
    const vs = await axe(page);
    if (vs.length) found.push(describe(`${where} (${scheme}, ${width}px)`, vs));
    if (shots && shot) await page.screenshot({ path: `${shots}/${shot}-${width}-${scheme}.png` });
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

test("Customers in Orders settings: the usual time switched on, saved and read back", async ({ page }) => {
  await signUp(page, `Iya Basira ${letters()}`);
  const view = await (await page.request.get("/v1/order-settings")).json() as { places: { id: string; show_wait?: boolean }[] };
  expect(view.places.length, JSON.stringify(view)).toBeGreaterThanOrEqual(1);
  expect(view.places[0]?.show_wait ?? false).toBe(false);

  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders/settings");
  const section = page.getByTestId("os-customers");
  await expect(section.getByRole("heading", { name: "Customers", level: 2 })).toBeVisible();
  const row = section.getByTestId("os-wait-row");
  await expect(row).toHaveCount(view.places.length);
  // One place: no name, the switch's own words.
  await expect(section).not.toContainText("Main");
  const sw = page.getByRole("switch", { name: "Show how long orders usually take" });
  await expect(sw).not.toBeChecked();
  await expect(row).toContainText("Off: customers see the stage only");
  await section.scrollIntoViewIfNeeded();
  await axeBoth(page, "Orders settings, Customers off", 1280, "settings-customers-off");

  const saving = page.waitForRequest((r) => r.url().includes("/v1/order-places/") && r.method() === "PUT");
  await sw.check();
  expect((await saving).postDataJSON()).toEqual({ show_wait: true });
  await expect(page.getByTestId("os-notice")).toHaveText("Customers now see how long orders usually take");
  await expect(row).toContainText("On: customers see how long orders usually take to be ready");
  // Auto-accept is left as it was.
  await expect(page.getByRole("switch", { name: "Accept every order by itself" })).not.toBeChecked();

  // Read back, from the server.
  await page.reload();
  await expect(page.getByRole("switch", { name: "Show how long orders usually take" })).toBeChecked();
  const back = await (await page.request.get("/v1/order-settings")).json() as { places: { show_wait?: boolean; auto_accept?: boolean }[] };
  expect(back.places[0]?.show_wait).toBe(true);
  expect(back.places[0]?.auto_accept ?? false).toBe(false);
  await page.getByTestId("os-customers").scrollIntoViewIfNeeded();
  await axeBoth(page, "Orders settings, Customers on", 1280, "settings-customers-on");
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 844 });
    await page.getByTestId("os-customers").scrollIntoViewIfNeeded();
    await axeBoth(page, "Orders settings, Customers on a phone", width, "settings-customers-on");
  }

  // Off again.
  await page.getByRole("switch", { name: "Show how long orders usually take" }).uncheck();
  await expect(page.getByTestId("os-notice")).toHaveText("Customers now see the stage only");
  await expect.poll(async () => ((await (await page.request.get("/v1/order-settings")).json()) as { places: { show_wait?: boolean }[] }).places[0]?.show_wait ?? false).toBe(false);
});

// A person's side, as the phone signs in to it (accessibility.spec.ts).
const PERSON = {
  tenant_id: null,
  personal: true,
  roles: [],
  permissions: [],
  auth_method: "phone",
  user: { id: "0192e2e0-0000-7000-8000-00000000a001", email: "person+oc@phone.taskiem.invalid", email_placeholder: true, name: "Ada Obi", phone: "+2348031234567" },
  businesses: [],
};

const steps = (names: string[], at: number) =>
  names.map((name, i) => ({
    stage: ["awaiting", "working", "ready", "on_the_way", "done"][i] ?? "done",
    name,
    done: i <= at,
    ...(i === at ? { now: true } : {}),
    ...(i <= at ? { at: ago(30 - i * 5) } : {}),
  }));
const PICKUP = ["Accepted", "Preparing", "Ready", "Collected"];
const DELIVERY = ["Accepted", "Preparing", "Ready", "On the way", "Delivered"];

type Card = Record<string, unknown> & { order?: Record<string, unknown> };

/** The cards in the chat, each a state of the drawing. */
function cards(): Record<string, Card> {
  const card = (reference: string, line: string, total: number, extra: Record<string, unknown>, order: Record<string, unknown>): Card => ({
    type: "order",
    reference,
    title: `Order ${reference}`,
    line,
    status: "received",
    total_kobo: total,
    ...extra,
    order,
  });
  return {
    waiting: card("P-WAIT05", "1 × Jollof rice", 250_000, {}, { stage: "to_accept", name: "Waiting for them to accept", steps: steps(PICKUP, -1).map((s) => ({ ...s, done: false })) }),
    pay: card("P-PAY006", "2 × Chapman", 300_000, { due_kobo: 300_000, paid_kobo: 0 }, { stage: "awaiting", name: "Accepted", steps: steps(PICKUP, 0) }),
    preparing: card("P-NT5A5Y", "2 × Parfait, 1 × Jollof", 900_000, { paid_kobo: 900_000, due_kobo: 0 }, {
      stage: "working",
      name: "Preparing",
      steps: steps(PICKUP, 1),
      removed: [{ name: "Parfait", quantity: 1, refund_kobo: 300_000 }],
      usual_minutes: 40,
    }),
    ready: card("P-RDY001", "1 × Fried rice", 450_000, { paid_kobo: 450_000, due_kobo: 0 }, {
      stage: "ready",
      name: "Ready",
      line: "Ready. Waiting for a rider",
      steps: steps(DELIVERY, 2),
      removed: [{ name: "Coleslaw", quantity: 2, refund_kobo: 100_000, refunded: true }],
    }),
    delivered: card("P-DLV002", "1 × Jollof rice, 1 × Chapman", 400_000, { paid_kobo: 400_000, due_kobo: 0 }, { stage: "done", name: "Delivered", steps: steps(DELIVERY, 4), can_rate: true }),
    rated: card("P-RTD003", "3 × Puff-puff", 150_000, { paid_kobo: 150_000, due_kobo: 0 }, { stage: "done", name: "Collected", steps: steps(PICKUP, 3), rated: true, stars: 4 }),
    declined: card("P-DCL004", "1 × Small chops", 500_000, {}, { stage: "cancelled", name: "Declined" }),
  };
}

/** The person's chat with Mama's Kitchen, its messages from `world`. */
async function personChat(page: Page) {
  const world = cards();
  const posted: unknown[] = [];
  const order = (k: string, n: number) => ({ id: `m-${k}`, mine: n % 2 === 0, kind: "card", body: "Order", card: world[k], read_at: ago(1), created_at: ago(60 - n) });
  const chat = { id: "c1", business: "b1", name: "Mama's Kitchen", last: "Order", last_mine: true, last_at: ago(1), unread: 0, muted: false, archived: false, blocked: false, blocked_you: false, offers: "yes", ask_offers: false, hours: { open: true, line: "Open now" } };
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/chats(\?|$)/, (r) => r.fulfill(json({ chats: [chat], unread: 0 })));
  await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/chats/c1", (r) => r.fulfill(json(chat)));
  await page.route("**/v1/me/chats/c1/messages", (r) =>
    r.fulfill(json({ messages: Object.keys(world).map((k, i) => order(k, i)), more: false })),
  );
  await page.route("**/v1/me/chats/c1/read", (r) => r.fulfill({ status: 204 }));
  await page.route("**/v1/me/chats/c1/orders", (r) =>
    r.fulfill(json({ orders: [{ reference: "P-PAY006", kind: "order", status: "awaiting_payment", summary: "2 × Chapman", total_kobo: 300_000, due_kobo: 300_000, pay: true, created_at: ago(55) }] })),
  );
  const rating = {
    reference: "P-DLV002",
    business: "Mama's Kitchen",
    booking: false,
    shown_as: "Ada O.",
    can_rate: true,
    items: [
      { item_id: "i1", kind: "product", name: "Jollof rice" },
      { item_id: "i2", kind: "product", name: "Chapman" },
    ],
    words: "",
  };
  await page.route("**/v1/me/chats/c1/ratings/P-DLV002", async (r) => {
    if (r.request().method() === "GET") return r.fulfill(json(rating));
    const body = r.request().postDataJSON() as { business_stars: number };
    posted.push(body);
    const card = world.delivered;
    if (card?.order) card.order = { ...card.order, can_rate: false, rated: true, stars: body.business_stars };
    return r.fulfill(json({ ...rating, can_rate: true, rated_at: ago(0), business_stars: body.business_stars }));
  });
  return { world, posted };
}

test("the person's order cards: each state, what was taken off, the usual time, and Rate your order", async ({ page }) => {
  test.setTimeout(150_000);
  await page.setViewportSize({ width: 390, height: 844 });
  const { world, posted } = await personChat(page);
  await page.goto("/you/chats/c1");
  const card = (ref: string) => page.getByTestId("app-card").filter({ hasText: `Order · ${ref}` });
  await expect(page.getByTestId("app-card")).toHaveCount(7);

  // Being made: its pill, the figure, what is in it and paid, the bar to
  // where it is, the item taken off with what is coming back, the usual time.
  const prep = card("P-NT5A5Y");
  await expect(prep.getByTestId("order-card-pill")).toHaveText("Preparing");
  await expect(prep).toContainText("₦9,000");
  await expect(prep.getByTestId("order-card-what")).toHaveText("2 × Parfait, 1 × Jollof · paid");
  await expect(prep.getByRole("img", { name: "Preparing, step 2 of 4" })).toBeVisible();
  await expect(prep.locator(".oc-bar span.done")).toHaveCount(2);
  await expect(prep.getByRole("list", { name: "Steps" }).getByRole("listitem")).toHaveText([/^Accepted, done/, /^Preparing, now/, "Ready, to come", "Collected, to come"]);
  await expect(prep.locator('[aria-current="step"]')).toHaveCSS("font-weight", "700");
  await expect(prep.getByTestId("order-card-removed")).toHaveText("Parfait was sold out, ₦3,000 coming back");
  await expect(prep.getByTestId("order-card-usual")).toHaveText("Usually ready in about 40 minutes");
  await expect(prep.getByTestId("order-card-rate")).toHaveCount(0);

  // Ready, for delivery: where it is in words, an item refunded.
  const ready = card("P-RDY001");
  await expect(ready.getByTestId("order-card-pill")).toHaveText("Ready");
  await expect(ready.getByTestId("order-card-where")).toHaveText("Ready. Waiting for a rider");
  await expect(ready.getByTestId("order-card-removed")).toHaveText("2 × Coleslaw were sold out, ₦1,000 refunded");
  await expect(ready.getByRole("img", { name: "Ready, step 3 of 5" })).toBeVisible();
  await expect(ready.getByTestId("order-card-usual")).toHaveCount(0);

  // Waiting to be accepted: nothing done yet.
  const waiting = card("P-WAIT05");
  await expect(waiting.getByTestId("order-card-pill")).toHaveText("Waiting for them to accept");
  await expect(waiting.locator(".oc-bar span.done")).toHaveCount(0);
  // Accepted and to pay: the card keeps its Pay.
  await expect(card("P-PAY006").locator(".tk-ref-foot").getByRole("button", { name: /Pay/ }).first()).toBeVisible();

  // Declined: the pill, no bar.
  const declined = card("P-DCL004");
  await expect(declined.getByTestId("order-card-pill")).toHaveText("Declined");
  await expect(declined.getByTestId("order-card-steps")).toHaveCount(0);

  // Rated: "You rated it" with its stars.
  const rated = card("P-RTD003");
  await expect(rated.getByTestId("order-card-rated")).toContainText("You rated it");
  await expect(rated.getByRole("img", { name: "4 stars" })).toBeVisible();
  await expect(rated.getByTestId("order-card-rate")).toHaveCount(0);

  for (const ref of ["P-WAIT05", "P-NT5A5Y", "P-RDY001", "P-DLV002", "P-DCL004"]) {
    await card(ref).scrollIntoViewIfNeeded();
    await axeBoth(page, `the order card ${ref}`, 390, `card-${ref}`);
  }

  // The card follows the order as the chat is read again.
  if (world.preparing?.order) world.preparing.order = { ...world.preparing.order, stage: "ready", name: "Ready", line: "Ready for pickup", usual_minutes: undefined, steps: steps(PICKUP, 2) };
  await expect(prep.getByTestId("order-card-pill")).toHaveText("Ready", { timeout: 15_000 });
  await expect(prep.getByTestId("order-card-where")).toHaveText("Ready for pickup");
  await expect(prep.getByTestId("order-card-usual")).toHaveCount(0);
  await expect(prep.getByRole("img", { name: "Ready, step 3 of 4" })).toBeVisible();

  // Rate your order: a sheet; Escape gives it up and the focus goes back.
  const delivered = card("P-DLV002");
  await expect(delivered.getByTestId("order-card-pill")).toHaveText("Delivered");
  const rate = delivered.getByRole("button", { name: "Rate your order P-DLV002" });
  await rate.click();
  const sheet = page.getByRole("dialog", { name: "Rate your order" });
  await expect(sheet).toBeVisible();
  await expect(sheet.getByTestId("rate-item")).toHaveText([/^Jollof rice/, /^Chapman/]);
  await expect(sheet.getByTestId("rate-send")).toBeDisabled();
  await expect(sheet).toContainText("Your words show as Ada O. Stars without words show no name, not even to Mama's Kitchen.");
  await page.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
  await expect(rate).toBeFocused();
  expect(posted).toEqual([]);

  // Cancel too.
  await rate.click();
  await expect(sheet).toBeVisible();
  await sheet.getByTestId("rate-cancel").click();
  await expect(sheet).toHaveCount(0);

  await rate.click();
  await sheet.getByRole("group", { name: "Stars for Jollof rice" }).getByRole("button", { name: "4 stars" }).click();
  await expect(sheet.getByRole("group", { name: "Stars for Jollof rice" }).getByRole("button", { name: "4 stars" })).toHaveAttribute("aria-pressed", "true");
  await sheet.getByRole("group", { name: "Stars for Mama's Kitchen" }).getByRole("button", { name: "5 stars" }).click();
  await sheet.getByLabel("Your words (optional)").fill("  Hot and on time  ");
  await axeBoth(page, "Rate your order", 390, "rate-sheet");
  await page.setViewportSize({ width: 360, height: 800 });
  await axeBoth(page, "Rate your order", 360, "rate-sheet");
  await page.setViewportSize({ width: 1280, height: 900 });
  await axeBoth(page, "Rate your order", 1280, "rate-sheet");
  await sheet.getByTestId("rate-send").click();
  await expect(sheet).toHaveCount(0);
  expect(posted).toEqual([{ business_stars: 5, words: "Hot and on time", items: [{ item_id: "i1", stars: 4 }] }]);
  // Read again: rated, no Rate.
  await expect(delivered.getByTestId("order-card-rated")).toContainText("You rated it");
  await expect(delivered.getByRole("img", { name: "5 stars" })).toBeVisible();
  await expect(delivered.getByTestId("order-card-rate")).toHaveCount(0);

  // The whole chat at a computer's width and a small phone's.
  for (const ref of ["P-WAIT05", "P-NT5A5Y", "P-RDY001", "P-DLV002", "P-DCL004"]) {
    await card(ref).scrollIntoViewIfNeeded();
    await axeBoth(page, `the order card ${ref}`, 1280, `card-${ref}`);
  }
  // Five steps' names under their parts at a computer's width; on a small
  // phone, where a word would be broken, on one line under the bar.
  await expect(card("P-RDY001").getByRole("list", { name: "Steps" })).not.toHaveClass(/inline/);
  await page.setViewportSize({ width: 360, height: 800 });
  await expect(card("P-RDY001").getByRole("list", { name: "Steps" })).toHaveClass(/inline/);
  await expect(card("P-NT5A5Y").getByRole("list", { name: "Steps" })).not.toHaveClass(/inline/);
  for (const ref of ["P-WAIT05", "P-NT5A5Y", "P-RDY001", "P-DLV002", "P-DCL004"]) {
    await card(ref).scrollIntoViewIfNeeded();
    await axeBoth(page, `the order card ${ref}`, 360, `card-${ref}`);
  }
});

test("a rating that is closed says why, with nothing to send", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await personChat(page);
  await page.route("**/v1/me/chats/c1/ratings/P-DLV002", (r) =>
    r.fulfill(json({ reference: "P-DLV002", business: "Mama's Kitchen", booking: false, shown_as: "Ada O.", can_rate: false, closed: "This order can no longer be rated.", items: [], words: "" })),
  );
  await page.goto("/you/chats/c1");
  await page.getByRole("button", { name: "Rate your order P-DLV002" }).click();
  const sheet = page.getByRole("dialog", { name: "Rate your order" });
  await expect(sheet.getByTestId("rate-closed")).toHaveText("This order can no longer be rated.");
  await expect(sheet.getByTestId("rate-send")).toHaveCount(0);
  await sheet.getByRole("button", { name: "Close", exact: true }).first().click();
  await expect(sheet).toHaveCount(0);
});

test("the business's side: the same card, without Rate", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page, `Mama Put ${letters()}`);
  const world = cards();
  const thread = { id: "0192e2e0-0000-7000-8000-00000000f0c1", name: "Ngozi", phone: "+234 803 ••• 4567", last: "Order", last_mine: false, last_at: ago(1), unread: 0, window_open: true, window_until: null, stopped: false, archived: false, line: "app" };
  const base = `/v1/customer-chats/${thread.id}`;
  const messages = (["preparing", "delivered", "declined"] as const).map((k, i) => ({ id: `b-${k}`, mine: false, kind: "card", body: "Order", card: world[k], read_at: ago(1), created_at: ago(30 - i) }));
  await page.route(
    (u) => u.pathname.startsWith("/v1/customer-chats"),
    async (route: Route) => {
      const path = new URL(route.request().url()).pathname;
      if (path === "/v1/customer-chats") return route.fulfill(json({ chats: [thread] }));
      if (path === "/v1/customer-chats/unread") return route.fulfill(json({ chats: 0, messages: 0 }));
      if (path === base) return route.fulfill(json(thread));
      if (path === `${base}/messages`) return route.fulfill(json({ messages, more: false }));
      if (path === `${base}/read` || path === `${base}/typing`) return route.fulfill({ status: 204 });
      if (path === `${base}/orders`) return route.fulfill(json({ orders: [], zones: [], pay_page: false, items: [] }));
      return route.fallback();
    },
  );
  for (const width of [1280, 360]) {
    await page.setViewportSize({ width, height: width > 400 ? 900 : 800 });
    await page.goto(`/chat?with=c-${thread.id}`);
    const pane = page.getByTestId("customer-pane");
    const prep = pane.getByTestId("app-card").filter({ hasText: "Order · P-NT5A5Y" });
    await expect(prep.getByTestId("order-card-pill")).toHaveText("Preparing");
    await expect(prep.getByTestId("order-card-removed")).toHaveText("Parfait was sold out, ₦3,000 coming back");
    await expect(prep.getByRole("img", { name: "Preparing, step 2 of 4" })).toBeVisible();
    await expect(prep.getByRole("link", { name: "Open Order P-NT5A5Y" })).toBeVisible();
    const done = pane.getByTestId("app-card").filter({ hasText: "Order · P-DLV002" });
    await expect(done.getByTestId("order-card-pill")).toHaveText("Delivered");
    // Never Rate on the business's side, whatever the card says.
    await expect(pane.getByTestId("order-card-rate")).toHaveCount(0);
    await expect(pane.getByRole("button", { name: /Rate your order/ })).toHaveCount(0);
    await prep.scrollIntoViewIfNeeded();
    await axeBoth(page, "the business's order card", width, "business-card");
  }
});
