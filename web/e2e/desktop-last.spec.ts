import { randomUUID } from "node:crypto";
import { expect, test, type Locator, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// The last pass over the pages on a computer (docs/spec/web-desktop-redesign.md,
// phase 7): Things we have and a form's answers as tables with the open one
// beside; Orders settings and Your business in Explore in two columns; and the
// line that asks for a passkey, in one row; an order to a supplier and a list
// to pay with what to do at the right; Voice and the order desk with the open
// one beside, and the desk's profit in tables (these stood in for).
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };

async function send<T>(page: Page, url: string, data: unknown = {}): Promise<T> {
  const r = await page.request.post(url, { headers: H, data });
  expect(r.ok(), `${url}: ${await r.text()}`).toBe(true);
  return (await r.json().catch(() => ({}))) as T;
}

const signUp = (page: Page) => send(page, "/v1/signup", { tenant: "Last Kitchen", email: `last-${randomUUID().slice(0, 8)}@last.test`, name: "Lami", password: "correct horse battery" });

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), where).toBeLessThanOrEqual(0);
}

/** Asked again until it holds: after a change of width the page is laid out anew, and the two are measured one after the other. */
async function leftOf(a: Locator, b: Locator) {
  await expect(async () => {
    const [l, r] = [await a.boundingBox(), await b.boundingBox()];
    if (!l || !r) throw new Error("it is not on the page");
    expect(l.x + l.width, "one is to the left of the other").toBeLessThanOrEqual(r.x);
  }).toPass({ timeout: 10_000 });
}

const panel = (page: Page) => page.getByTestId("split-panel");

/** By keyboard alone: Enter opens it beside the list, Esc goes back to its row. */
async function byKeyboard(page: Page, link: Locator) {
  await link.focus();
  await page.keyboard.press("Enter");
  await expect(panel(page)).toBeFocused();
  await expect(link).toHaveAttribute("aria-current", "true");
  await leftOf(link, panel(page));
  await page.keyboard.press("Escape");
  await expect(panel(page)).toHaveCount(0);
  await expect(link).toBeFocused();
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
  await signUp(page);
});

test("Things we have: a table by label, the open one beside, and its row changed at once", async ({ page }) => {
  for (const [name, cost_kobo] of [["Generator", 45_000_000], ["Deep freezer", 31_000_000]]) await send(page, "/v1/things", { name, cost_kobo });
  await page.goto("/money/things?q=e");
  const row = page.getByRole("table", { name: "Things we have, by label" }).getByTestId("thing-row").filter({ hasText: "Generator" });
  await expect(row).toContainText("₦450,000");
  await axeBoth(page, "/money/things");
  await byKeyboard(page, row.getByRole("link"));
  await row.getByRole("link").click();
  await expect(panel(page).getByRole("heading", { name: "Generator" })).toBeVisible();
  await expect(page).toHaveURL(/\/money\/things\/[0-9a-f-]+\?q=e$/);
  await axeBoth(page, "/money/things/:id beside");
  await panel(page).getByRole("radio", { name: "Broken" }).check();
  await panel(page).getByRole("button", { name: "Save" }).click();
  // Out of what they still have, so out of the list; the open one says why.
  await expect(panel(page).getByTestId("thing-status")).toHaveText("Broken");
  await expect(page.getByTestId("things-hero")).toContainText("₦310,000");
  await expect(row).toHaveCount(0);
  // At 1,280 px it has a page of its own, in two columns.
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(page.getByRole("heading", { level: 1, name: "Generator" })).toBeVisible();
  await leftOf(page.getByTestId("thing-hero"), page.getByTestId("thing-change"));
  await axeBoth(page, "/money/things/:id");
  await page.getByRole("link", { name: "Back to Things we have" }).click();
  await expect(page).toHaveURL(/\/money\/things\?q=e$/);
});

test("a form's answers: a table, with what was answered beside", async ({ page }) => {
  const wf = await send<{ id: string }>(page, "/v1/workflows", {
    name: "Ask for supplies",
    definition: {
      schema: "wd/v1", id: `wf_${randomUUID().replaceAll("-", "").slice(0, 16)}`, version: 1, name: "Ask for supplies",
      trigger: { type: "form", config: { title: "Ask for supplies", access: "members" } },
      inputs: { schema: { type: "object", required: ["item"], properties: { item: { type: "string", title: "What do you need?" } } } },
      steps: [{ id: "keep", type: "transform", config: { output: { ok: true } } }],
    },
  });
  await send(page, `/v1/workflows/${wf.id}/versions/1/publish`);
  const forms = (await (await page.request.get("/v1/forms")).json()) as { forms: { id: string; environment: string }[] };
  const form = forms.forms.find((f) => f.environment === "prod")?.id ?? "";
  for (const item of ["Serving spoons", "Gas refill"]) await send(page, `/v1/forms/${form}/submissions`, { answers: { item } });
  await page.goto(`/forms/${form}/submissions`);
  const rows = page.getByRole("table", { name: "Answers, newest first" }).getByTestId("submission");
  await expect(rows).toHaveCount(2);
  await axeBoth(page, "/forms/:id/submissions");
  await byKeyboard(page, rows.first().getByRole("link"));
  await rows.first().getByRole("link").click();
  await expect(panel(page)).toContainText("Gas refill");
  await expect(panel(page).getByRole("link", { name: "Open the run" })).toBeVisible();
  await axeBoth(page, "/forms/:id/submissions?answer=");
  // Narrower, the answers open over the list, as they did; the open one is
  // kept, and its address opens it.
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(panel(page)).toHaveCount(0);
  await expect(page.getByRole("dialog")).toContainText("Gas refill");
  await page.reload();
  await expect(page.getByRole("dialog")).toContainText("Gas refill");
  await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page).toHaveURL(/\/submissions$/);
  await page.getByRole("button", { name: /^See the answers/ }).first().click();
  await expect(page.getByRole("dialog")).toContainText("Gas refill");
  const asked: string[] = [];
  page.on("request", (q) => asked.push(q.url()));
  // An address made to show personal answers does not: that needs the tick.
  const url = new URL(page.url());
  await page.goto(`${url.pathname}?answer=${url.searchParams.get("answer")}%3Freveal%3Dtrue`);
  await expect(page.getByRole("dialog").getByRole("alert")).toBeVisible();
  expect(asked.filter((u) => u.includes("/v1/form-submissions/") && new URL(u).searchParams.has("reveal"))).toEqual([]);
});

test("Orders settings and Your business in Explore in two columns, and the passkey line in one row", async ({ page }) => {
  await page.goto("/orders/settings");
  await leftOf(page.getByRole("heading", { name: "Places" }), page.getByRole("heading", { name: "Stages you use" }));
  await axeBoth(page, "/orders/settings");
  const ask = page.getByTestId("passkey-nudge");
  await leftOf(ask.locator("span").first(), ask.getByRole("link", { name: "Set up a passkey" }));
  await page.goto("/settings/links/profile");
  await leftOf(page.getByTestId("profile-words"), page.getByText("How other businesses see you"));
  await axeBoth(page, "/settings/links/profile");
});

const now = new Date().toISOString();
const json = (route: Route, body: unknown) => route.fulfill({ json: body });

test("one place: what is saved at the left, how it runs at the right, its hours within their column", async ({ page }) => {
  await page.goto("/orders/settings");
  await page.getByTestId("order-settings").getByRole("link", { name: /Main/ }).first().click();
  await leftOf(page.getByTestId("place-save"), page.getByTestId("place-runs"));
  await page.getByTestId("place-own-hours").click();
  for (const width of [1440, 1100]) {
    await page.setViewportSize({ width, height: 900 });
    const [form, runs] = [await page.getByTestId("place-editor").locator("form").boundingBox(), await page.getByTestId("place-runs").boundingBox()];
    if (!form || !runs) throw new Error("the place is not on the page");
    const over = await page.getByTestId("place-editor").locator("form *").evaluateAll((els) => Math.max(...els.map((e) => e.getBoundingClientRect().right)));
    expect(over, `at ${width} px nothing sticks out of the form`).toBeLessThanOrEqual(form.x + form.width + 1);
    expect(form.x + form.width).toBeLessThanOrEqual(runs.x);
    expect((await page.getByTestId("place-name").boundingBox())?.width ?? 0).toBeGreaterThan(300);
  }
  await axeBoth(page, "/orders/settings/places/:id");
});

test("an order to a supplier: what it is at the left, what to do at the right", async ({ page }) => {
  const line = { unit: "", received: 0, uses: 1, label_id: null };
  const purchase = {
    id: "p1", reference: "PO-0100", supplier_id: "s1", supplier: "Mama Nkechi Fabrics", total_kobo: 21_000_000, status: "sent",
    drafted_by: "user:ada", approved_by: "user:ada", sent_at: now, confirmed_at: null, confirmed_how: null, counter: null, counter_at: null,
    received_at: null, cancelled_at: null as string | null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: now,
    lines: [
      { ...line, id: "a", position: 0, item_id: "a", item: "Thread", quantity: 20, cost_kobo: 50_000, treatment: "record" },
      { ...line, id: "b", position: 1, item_id: "b", item: "Ankara fabric", quantity: 40, cost_kobo: 150_000, treatment: "record" },
    ],
  };
  await page.route("**/v1/stock/purchases/p1", (r) => json(r, { purchase }));
  await page.goto("/purchases/p1");
  await leftOf(page.getByTestId("purchase-hero"), page.getByRole("heading", { name: "How each is treated" }));
  await axeBoth(page, "/purchases/:id");
  // Cancelled, there is nothing to do: one column.
  purchase.status = "cancelled";
  purchase.cancelled_at = now;
  await page.reload();
  await expect(page.getByRole("heading", { name: "How each is treated" })).toHaveCount(0);
  const [hero, main] = [await page.getByTestId("purchase-hero").boundingBox(), await page.locator("main").boundingBox()];
  expect(hero?.width ?? 0).toBeGreaterThan((main?.width ?? 0) * 0.8);
});

test("a list to pay: the people at the left, the total and its button at the right", async ({ page }) => {
  await page.goto("/payments/several");
  await page.getByTestId("add-paste").click();
  const paste = page.getByRole("dialog");
  await paste.getByRole("textbox").first().fill("Chidi Okeke, GTBank, 0123456789, 45000\nBayo Ade, Access Bank, 0123456780, 50000");
  await paste.getByRole("button", { name: /^Add|^Read/ }).last().click();
  await expect(page.getByTestId("list-row")).toHaveCount(2);
  await leftOf(page.getByTestId("pay-list"), page.getByTestId("list-foot"));
  await expect(page.getByTestId("list-check")).toBeInViewport();
  await axeBoth(page, "/payments/several");
});

test("Voice: what was said, with the open one beside, and what is done with it shown in the list", async ({ page }) => {
  const said = (over: Record<string, unknown>) => ({ said_at: now, reason: "", line: "", where: "web", seconds: 2, by: { id: "u", name: "Lami" }, can_sort: true, has_recording: false, twice: false, twice_seen: false, ...over });
  const notes = [
    said({ id: "0192e2e0-0000-7000-8000-00000000e0e1", state: "note", words: "Ada said she will pay on Friday", links: [{ kind: "customer", id: "key:book:1", name: "Ada Obi" }] }),
    said({ id: "0192e2e0-0000-7000-8000-00000000e0e2", state: "waiting", words: "sold one cake 90 thousand", line: "Sale: 1 Cake, ₦90,000 cash", ask: "confirm", question: "₦90,000 for 1 cake: is that right?", choices: [{ label: "Yes", value: "yes" }, { label: "It was ₦9,000", value: "900000" }] }),
  ] as Record<string, unknown>[];
  let refuse = false;
  await page.route("**/v1/voice/today**", (r) => json(r, { back: [] }));
  await page.route("**/v1/voice/commands**", (r) => {
    const url = new URL(r.request().url());
    if (r.request().method() === "POST" && refuse) return r.fulfill({ status: 409, json: { error: "Someone else answered it first" } });
    if (r.request().method() === "POST") {
      Object.assign(notes[1] ?? {}, { state: "recorded", question: undefined, choices: undefined, line: "Sale recorded: 1 Cake, ₦90,000 cash", can_undo: true });
      return json(r, notes[1]);
    }
    const ids = url.searchParams.get("ids")?.split(",");
    const waits = notes.filter((n) => n.state === "waiting");
    const shown = ids ? notes.filter((n) => ids.includes(String(n.id))) : url.searchParams.get("from_note") ? [] : url.searchParams.get("tab") === "to_sort" ? waits : url.searchParams.get("tab") === "notes" ? notes.filter((n) => n.state === "note") : notes;
    return json(r, { commands: shown, to_sort: waits.length });
  });
  await page.goto("/voice");
  await page.getByRole("button", { name: "Everything", exact: true }).click();
  const rows = page.getByTestId("voice-row").getByRole("link");
  await expect(rows).toHaveCount(2);
  await axeBoth(page, "/voice");
  await byKeyboard(page, rows.first());
  await rows.nth(1).click();
  await expect(panel(page).getByTestId("voice-question")).toHaveText("₦90,000 for 1 cake: is that right?");
  await axeBoth(page, "/voice/:id beside");
  // Refused, its words stay with it: the next one opened does not say them.
  refuse = true;
  await panel(page).getByRole("button", { name: "Yes" }).click();
  await expect(panel(page).getByRole("alert")).toContainText("Someone else answered it first");
  await rows.first().click();
  await expect(panel(page).getByTestId("voice-about")).toContainText("Ada Obi");
  await expect(panel(page).getByRole("alert")).toHaveCount(0);
  refuse = false;
  await rows.nth(1).click();
  // The tab stays, and the list says what was done.
  await panel(page).getByRole("button", { name: "Yes" }).click();
  await expect(panel(page).getByRole("heading", { level: 1 })).toHaveText("Recorded");
  await expect(rows.nth(1)).toContainText("Sale recorded: 1 Cake");
  await rows.first().click();
  await expect(panel(page).getByTestId("voice-about")).toContainText("Ada Obi");
  // Narrower it has a page of its own, in two columns.
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(panel(page)).toHaveCount(0);
  await leftOf(page.getByTestId("voice-command"), page.getByRole("heading", { name: "Do something with it" }));
  await axeBoth(page, "/voice/:id");
});

test("Voice: what is done with an older one leaves the list where it is", async ({ page }) => {
  const at = (i: number) => new Date(Date.now() - i * 60_000).toISOString();
  const notes = Array.from({ length: 130 }, (_, i) => ({
    id: `0192e2e0-0000-7000-8000-000000000${String(i).padStart(3, "0")}`, said_at: at(i), state: "note", words: `Note ${i}`, reason: "", line: "", where: "web", seconds: 2,
    by: { id: "u", name: "Lami" }, can_sort: true, has_recording: false, twice: false, twice_seen: false, links: i === 120 ? [{ kind: "customer", id: "key:book:1", name: "Ada Obi" }] : [],
  }));
  await page.route("**/v1/voice/today**", (r) => json(r, { back: [] }));
  await page.route("**/v1/voice/commands**", (r) => {
    const url = new URL(r.request().url());
    const old = notes[120];
    if (r.request().method() === "POST" && old) {
      old.links = [];
      return json(r, old);
    }
    const ids = url.searchParams.get("ids")?.split(",");
    const before = url.searchParams.get("before");
    const shown = ids ? notes.filter((n) => ids.includes(n.id)) : url.searchParams.get("from_note") ? [] : before ? notes.filter((n) => n.said_at < before) : notes.slice(0, 100);
    return json(r, { commands: shown, to_sort: 0 });
  });
  await page.goto("/voice");
  await page.getByRole("button", { name: "Everything", exact: true }).click();
  const rows = page.getByTestId("voice-row").getByRole("link");
  await expect(rows).toHaveCount(100);
  await page.getByRole("button", { name: /older/i }).click();
  await expect(rows).toHaveCount(130);
  await rows.nth(120).click();
  await expect(rows.nth(120)).toContainText("Ada Obi");
  await panel(page).getByRole("button", { name: /Take off/ }).click();
  await expect(rows.nth(120)).not.toContainText("Ada Obi");
  await expect(rows).toHaveCount(130);
  await panel(page).getByRole("button", { name: "Close" }).click();
  await expect(rows.nth(120)).toBeFocused();
});

test("the order desk: the orders in a table with the open one beside, its agents, and its profit in tables", async ({ page }) => {
  test.setTimeout(120_000);
  const on = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { ecommerce: true }, confirm: true } });
  expect(on.ok(), await on.text()).toBe(true);
  const order = (i: number, over: Record<string, unknown> = {}) => ({
    order_id: `0192e2e0-0000-7000-8000-00000000d00${i}`, reference: `DE-TEST0${i}`, state: "new", holder_id: "h1", holder_name: "Bisi", given_at: now, answered_at: null, attempts: 0, call_at: null, call_why: "", delivery_tries: 0,
    created_at: now, summary: `${i} × Smart Ear Cleaner`, total_kobo: 2_650_000 * i, fulfilment: "delivery", zone: "Lekki", payment: "on_delivery", source: "facebook", status: "pending", ordered_at: now, ...over,
  });
  let orders = [order(1), order(2, { attempts: 1 }), order(3)];
  let answers: Promise<void> = Promise.resolve();
  await page.route("**/v1/desk/orders?*", (r) => json(r, { orders: new URL(r.request().url()).searchParams.get("waiting") === "false" ? orders : [], manages: true, reasons: ["price"] }));
  await page.route(/\/v1\/desk\/orders\/DE-TEST0\d$/, (r) => {
    const ref = new URL(r.request().url()).pathname.split("/").pop();
    const found = orders.find((o) => o.reference === ref) ?? order(3, { state: "confirmed", answered_at: now });
    return json(r, { order: found, buyer: { name: ref === "DE-TEST01" ? "Bola Ade" : ref === "DE-TEST02" ? "Chidi Okeke" : "Ngozi Eze", phone: "+2348035551234", address: "12 Admiralty Way" } });
  });
  await page.route("**/v1/desk/orders/*/answer", async (r) => {
    await answers;
    orders = orders.filter((o) => !r.request().url().includes(o.reference));
    return json(r, { lapsed: false });
  });
  await page.route("**/v1/desk/people", (r) => json(r, { people: [{ id: "h1", name: "Bisi", open: 2, away: false }] }));
  const f = { orders: 4, confirmed: 3, delivered: 2, sales_kobo: 650_000, goods_kobo: 400_000, delivery_kobo: 200_000, adverts_kobo: 0, commission_kobo: 32_500, made_kobo: 17_500, came: { answered: 4, confirmed: 3, delivered: 2, sent_out: 3, refused: 1, failed: 1 }, rates: { confirmation: 0.75, delivery: 2 / 3, success: 0.5, refusal: 1 / 3 } };
  const profit = {
    from: now, to: now, total: f, no_cost: 0, products: [{ key: "1", name: "Smart Ear Cleaner", units: 4, ...f }], people: [{ key: "u", name: "Bisi", ...f }], states: [{ key: "Lekki", name: "Lekki", ...f }],
    agents: [{ key: "r1", name: "Musa Bello", ...f, fail_reasons: [{ reason: "refused", count: 1, share: 1 }] }], sources: [{ key: "", name: "", ...f, made_kobo: -300_000 }], codes: [{ key: "SAVE10", name: "SAVE10", ...f, discount_kobo: 130_000 }],
    cancel_reasons: [{ reason: "changed_mind", count: 1, share: 1 }], fail_reasons: [{ reason: "refused", count: 1, share: 1 }],
  };
  await page.route("**/v1/desk/profit?days=*", (r) => json(r, { costs: true, profit }));
  const holding = { stock_item_id: "s1", item: "Smart Ear Cleaner", unit: "pack", count: 18, on_way: 0, lost: 0 };
  await page.route("**/v1/desk/agents", (r) =>
    json(r, {
      agents: [{ id: "r1", name: "Musa Bello", active: true, zones: ["Lekki"], holdings: [holding], owed_kobo: 650_000, keeps_fee: false }],
      items: [{ id: "s1", name: "Smart Ear Cleaner", unit: "pack", count: 30 }], sendings: [],
      cash: { late_days: 3, in_today_kobo: 650_000, riders: [{ rider_id: "r1", under_day_kobo: 650_000, days_kobo: 0, over_days_kobo: 0, oldest: now, late: false }] },
    }),
  );

  await page.goto("/desk");
  const rows = page.getByRole("table", { name: "Orders" }).getByTestId(/^desk-order-DE/);
  await expect(rows).toHaveCount(3);
  await axeBoth(page, "/desk");
  await byKeyboard(page, rows.first().getByRole("link"));
  await rows.nth(1).getByRole("link").click();
  await expect(panel(page)).toContainText("Chidi Okeke");
  await rows.first().getByRole("link").click();
  await expect(panel(page)).toContainText("Bola Ade");
  await expect(page).toHaveURL(/\/desk\?order=DE-TEST01$/);
  await axeBoth(page, "/desk?order= beside");
  // Answered by someone else, it says so, and there is nothing left to press.
  await rows.nth(2).getByRole("link").click();
  await expect(panel(page)).toContainText("Ngozi Eze");
  orders = orders.slice(0, 2);
  await expect(rows).toHaveCount(2);
  await expect(panel(page).getByRole("status")).toContainText("Confirmed");
  await expect(panel(page).getByRole("button", { name: "Cancelled" })).toHaveCount(0);
  // The next one opened while an answer is on its way stays open, and what was
  // half chosen for it is kept when the window is made narrow.
  await rows.first().getByRole("link").click();
  let arrive = () => {};
  answers = new Promise((done) => (arrive = done));
  await panel(page).getByRole("button", { name: "Confirmed" }).click();
  await rows.nth(1).getByRole("link").click();
  await panel(page).getByRole("button", { name: "Cancelled" }).click();
  await panel(page).getByLabel("Why was it cancelled?").selectOption("price");
  arrive();
  await expect(rows).toHaveCount(1);
  await expect(panel(page)).toContainText("Chidi Okeke");
  await page.setViewportSize({ width: 1280, height: 900 });
  await expect(page.getByRole("dialog").getByLabel("Why was it cancelled?")).toHaveValue("price");
  await page.setViewportSize({ width: 1440, height: 900 });
  await panel(page).getByRole("button", { name: "Back" }).click();
  // Answered, it leaves the list, and the keyboard is still on the page.
  await panel(page).getByRole("button", { name: "Not reached" }).click();
  await expect(rows).toHaveCount(0);
  await expect(panel(page)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "To call", exact: true })).toBeFocused();
  orders = [order(2)];
  // One row of the menu is lit, not the desk's too.
  await page.goto("/desk/agents");
  await expect(page.locator("#main-nav a.active")).toHaveText("Agents");
  await leftOf(page.getByRole("heading", { name: "Your riders" }), page.getByRole("heading", { name: "Cash with riders" }));
  await axeBoth(page, "/desk/agents");
  await page.goto("/desk/profit");
  const people = page.getByRole("table", { name: "By sales person" });
  await expect(people.getByRole("row", { name: /^Bisi/ })).toContainText("75% of answered");
  await expect(people.getByRole("row", { name: /^Bisi/ })).toContainText("₦6,325");
  await expect(page.getByRole("table", { name: "By source" })).toContainText("Lost ₦3,000");
  // A code's costs and what it made, as on a phone.
  await expect(page.getByRole("table", { name: "By discount code" }).getByRole("row", { name: /^SAVE10/ })).toContainText("₦6,325₦175");
  await leftOf(page.getByTestId("profit-rates"), page.getByTestId("profit-total"));
  // With less room the units go under the name.
  await page.setViewportSize({ width: 1120, height: 900 });
  await expect(page.getByRole("table", { name: "By product" }).getByText("4 sold")).toBeVisible();
  await page.setViewportSize({ width: 1440, height: 900 });
  await axeBoth(page, "/desk/profit");
  // Narrower, an order opens over the list, as it did.
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/desk");
  await page.getByRole("button", { name: "Open and call" }).click();
  await expect(page.getByRole("dialog")).toContainText("Chidi Okeke");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page).toHaveURL(/\/desk$/);
});

test("Home on a phone: the day's line and its dot stay on the screen, early and near midnight", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const day = new Intl.DateTimeFormat("en-CA", { timeZone: "Africa/Lagos" }).format(new Date());
  for (const time of ["06:01", "13:00", "23:58"]) {
    await page.clock.setFixedTime(new Date(`${day}T${time}:00+01:00`));
    await page.goto("/home");
    const dot = page.getByTestId("day-line-now");
    await expect(dot).toBeVisible();
    const at = await dot.boundingBox();
    if (!at) throw new Error("the dot is not on the page");
    expect(at.x, `${time}: its left`).toBeGreaterThanOrEqual(0);
    expect(at.x + at.width, `${time}: its right`).toBeLessThanOrEqual(360);
    expect(await page.evaluate(() => document.documentElement.scrollWidth), time).toBeLessThanOrEqual(360);
  }
});
