import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Orders settings (docs/spec/busy-day.md, phase 3; the drawing's "7 ·
// Orders settings"): auto-accept for one place and for several, the
// stages used and their names, the day, and the queue's empty To accept
// when some place accepts by itself. The server's answers are stood in for
// after a real sign-up (api/order_auto_accept_test.go and
// api/order_queue_test.go follow the settings on the real server). Set
// ORDER_SETTINGS_SHOTS to a folder to keep screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const shots = process.env.ORDER_SETTINGS_SHOTS;

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Iya Basira Kitchen", email: `os-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@settings.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const a = await page.request.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } });
  expect(a.status(), await a.text()).toBe(200);
}

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

const SETTINGS = {
  working_on: true,
  working_name: "Preparing",
  ready_on: true,
  ready_name: "Ready",
  on_the_way_on: true,
  on_the_way_name: "On the way",
  day_end: "22:00",
  take_idle_minutes: 30,
};
type Place = { id: string; name: string; address?: string; pickup: boolean; zones: unknown[]; main: boolean; auto_accept: boolean };
const ONE: Place[] = [{ id: "0192e2e0-0000-7000-8000-0000000000a1", name: "Main", pickup: true, zones: [], main: true, auto_accept: false }];
const TWO: Place[] = [
  { id: "0192e2e0-0000-7000-8000-0000000000b1", name: "Yaba kitchen", address: "12 Herbert Macaulay Way", pickup: true, zones: [], main: true, auto_accept: true },
  { id: "0192e2e0-0000-7000-8000-0000000000b2", name: "Lekki branch", address: "3 Admiralty Way", pickup: true, zones: [], main: false, auto_accept: false },
];

/** The settings' server, stood in for: what was sent, and how to answer. */
async function standIn(page: Page, start: Place[]) {
  let settings: Record<string, unknown> = { ...SETTINGS };
  let places = start.map((p) => ({ ...p }));
  const sent: { path: string; body: Record<string, unknown> }[] = [];
  let refuse: { status: number; error: string } | null = null;
  const stages = () =>
    [
      settings.working_on && { stage: "working", name: settings.working_name },
      settings.ready_on && { stage: "ready", name: settings.ready_name },
      settings.on_the_way_on && { stage: "on_the_way", name: settings.on_the_way_name },
    ].filter(Boolean);
  await page.route(/\/v1\/(order-settings|order-places\/[^/?]+)$/, async (route: Route) => {
    const r = route.request();
    const path = new URL(r.url()).pathname;
    if (r.method() === "GET") return route.fulfill(json({ settings, stages: stages(), places }));
    const body = r.postDataJSON() as Record<string, unknown>;
    sent.push({ path, body });
    if (refuse) return route.fulfill(json({ error: refuse.error }, refuse.status));
    if (path === "/v1/order-settings") {
      const next = { ...settings, ...body };
      if (!next.working_on && !next.ready_on && !next.on_the_way_on) return route.fulfill(json({ error: "Use at least one stage between accepting and done." }, 400));
      settings = next;
      return route.fulfill(json({ settings, stages: stages() }));
    }
    const id = path.split("/").pop();
    places = places.map((p) => (p.id === id ? { ...p, ...body } : p));
    return route.fulfill(json({ places }));
  });
  return { sent, refuseWith: (x: typeof refuse) => (refuse = x) };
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

test("an orders list that answers after the page is left does not bring the person back", async ({ page }) => {
  await signUp(page);
  await standIn(page, ONE);
  let answer = () => {};
  const held = new Promise<void>((resolve) => (answer = resolve));
  await page.route(/\/v1\/orders\/queue/, async (route) => {
    await held;
    await route.continue();
  });
  await page.goto("/orders");
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Orders settings", level: 1 })).toBeVisible();
  const late = page.waitForResponse(/\/v1\/orders\/queue/);
  answer();
  await (await late).finished();
  await page.waitForTimeout(500);
  await expect(page).toHaveURL(/\/orders\/settings$/);
});

test("an orders list that answers while the next page is being drawn leaves the address alone", async ({ page }) => {
  await signUp(page);
  await standIn(page, ONE);
  let answer = () => {};
  const held = new Promise<void>((resolve) => (answer = resolve));
  await page.route(/\/v1\/orders\/queue/, async (route) => {
    await held;
    await route.continue();
  });
  await page.goto("/orders");
  await expect(page.getByRole("link", { name: "Settings", exact: true })).toBeVisible();
  // The address is the next page's as soon as it is asked for, and this page
  // stays until that one is drawn: the moment between the two, held still.
  await page.evaluate(() => history.pushState(null, "", "/orders/settings"));
  const late = page.waitForResponse(/\/v1\/orders\/queue/);
  answer();
  await (await late).finished();
  await page.waitForTimeout(500);
  await expect(page).toHaveURL(/\/orders\/settings$/);
});

test("one place: reached from the queue, auto-accept saved at once, a refusal put back", async ({ page }) => {
  await signUp(page);
  const s = await standIn(page, ONE);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders");
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveURL(/\/orders\/settings$/);
  await expect(page.getByRole("heading", { name: "Orders settings", level: 1 })).toBeVisible();
  for (const h of ["Auto-accept", "Stages you use", "Your day"]) await expect(page.getByRole("heading", { name: h, level: 2 })).toBeVisible();

  // One place: one row, never "Main".
  const rows = page.getByTestId("os-auto-row");
  await expect(rows).toHaveCount(1);
  await expect(page.getByTestId("os-auto")).not.toContainText("Main");
  const sw = page.getByRole("switch", { name: "Accept every order by itself" });
  await expect(sw).not.toBeChecked();
  await expect(rows).toContainText("Every order waits for someone");
  await axeBoth(page, "Orders settings", 1280, "settings");

  await sw.check();
  await expect(page.getByTestId("os-notice")).toHaveText("Auto-accept on");
  expect(s.sent[0]).toEqual({ path: `/v1/order-places/${String(ONE[0]?.id)}`, body: { auto_accept: true } });
  await expect(rows).toContainText("Customers and businesses");
  await expect(page.getByTestId("os-auto")).toContainText("A business's order still waits for you when it goes over its limit, suggests another price, has an item with no price, or asks for more than you have left.");
  await axeBoth(page, "Orders settings, auto-accept on", 1280, "settings-on");

  // Refused: put back, with the server's words.
  s.refuseWith({ status: 403, error: "Only an owner or a manager can change this." });
  // Clicked, not unchecked: the refusal can put it back before Playwright looks.
  await sw.click();
  await expect(page.getByTestId("os-auto").getByRole("alert")).toHaveText("Only an owner or a manager can change this.");
  await expect(sw).toBeChecked();
  await expect(rows).toContainText("Customers and businesses");
  expect(s.sent[1]?.body).toEqual({ auto_accept: false });
  s.refuseWith(null);
  await sw.uncheck();
  await expect(page.getByTestId("os-notice")).toHaveText("Auto-accept off");
  await expect(sw).not.toBeChecked();
});

test("two places, the stages, their names and the day", async ({ page }) => {
  await signUp(page);
  const s = await standIn(page, TWO);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/orders/settings");
  const rows = page.getByTestId("os-auto-row");
  await expect(rows).toHaveCount(2);
  await expect(page.getByRole("switch", { name: "Yaba kitchen", exact: true })).toBeChecked();
  await expect(page.getByRole("switch", { name: "Lekki branch", exact: true })).not.toBeChecked();
  await expect(rows.nth(0)).toContainText("Customers and businesses");
  await expect(rows.nth(1)).toContainText("Every order waits for someone");
  await page.getByRole("switch", { name: "Lekki branch", exact: true }).check();
  await expect(page.getByTestId("os-notice")).toHaveText("Auto-accept on for Lekki branch");
  expect(s.sent.at(-1)).toEqual({ path: `/v1/order-places/${String(TWO[1]?.id)}`, body: { auto_accept: true } });

  // Customers (phase 6): a switch for each place, named for it, apart
  // from its Auto-accept one.
  const waits = page.getByTestId("os-wait-row");
  await expect(waits).toHaveCount(2);
  await expect(waits.nth(0)).toContainText("Yaba kitchen");
  await expect(waits.nth(1)).toContainText("Off: customers see the stage only");
  await page.getByRole("switch", { name: "Show how long orders usually take at Yaba kitchen" }).check();
  await expect(page.getByTestId("os-notice")).toHaveText("Customers now see how long orders usually take at Yaba kitchen");
  expect(s.sent.at(-1)).toEqual({ path: `/v1/order-places/${String(TWO[0]?.id)}`, body: { show_wait: true } });
  await expect(page.getByRole("switch", { name: "Yaba kitchen", exact: true })).toBeChecked();

  // The stages: each with its switch, the working stage renamed.
  for (const n of ["Preparing", "Ready", "On the way"]) await expect(page.getByRole("switch", { name: n, exact: true })).toBeChecked();
  const name = page.getByLabel("What you call Preparing");
  await name.fill("Cooking");
  await page.getByRole("button", { name: "Save the name of Preparing" }).click();
  await expect(page.getByTestId("os-notice")).toHaveText("Name saved");
  expect(s.sent.at(-1)).toEqual({ path: "/v1/order-settings", body: { working_name: "Cooking" } });
  await expect(page.getByRole("switch", { name: "Cooking", exact: true })).toBeChecked();

  // A second step.
  await page.getByLabel("Second step's name").fill("Packing");
  await page.getByRole("button", { name: "Save the second step" }).click();
  await expect(page.getByTestId("os-notice")).toHaveText("Second step: Packing");
  expect(s.sent.at(-1)?.body).toEqual({ working2_name: "Packing" });

  // All three off: the server's words, and the last one put back.
  await page.getByRole("switch", { name: "On the way", exact: true }).uncheck();
  await expect(page.getByTestId("os-notice")).toHaveText("On the way is not used");
  expect(s.sent.at(-1)?.body).toEqual({ on_the_way_on: false });
  await page.getByRole("switch", { name: "Ready", exact: true }).uncheck();
  await expect(page.getByTestId("os-notice")).toHaveText("Ready is not used");
  // Clicked: the refusal puts it back at once.
  await page.getByRole("switch", { name: "Cooking", exact: true }).click();
  await expect(page.getByTestId("os-stages").getByRole("alert")).toHaveText("Use at least one stage between accepting and done.");
  expect(s.sent.at(-1)?.body).toEqual({ working_on: false });
  await expect(page.getByRole("switch", { name: "Cooking", exact: true })).toBeChecked();

  // The day.
  const end = page.getByLabel("The day ends at");
  await expect(end).toHaveValue("22:00");
  await expect(end.locator("option")).toHaveText(["6pm", "7pm", "8pm", "9pm", "10pm", "11pm", "Midnight", "1am", "2am", "3am"]);
  await end.selectOption({ label: "Midnight" });
  await expect(page.getByTestId("os-notice")).toHaveText("The day ends at Midnight");
  expect(s.sent.at(-1)).toEqual({ path: "/v1/order-settings", body: { day_end: "00:00" } });
  const idle = page.getByLabel("Let go of an order after");
  await expect(idle).toHaveValue("30");
  await idle.selectOption({ label: "1 hour 30 minutes" });
  await expect(page.getByTestId("os-notice")).toHaveText("Orders are let go after 1 hour 30 minutes");
  expect(s.sent.at(-1)?.body).toEqual({ take_idle_minutes: 90 });
  await axeBoth(page, "Orders settings, two places", 1280, "settings-two");

  // A phone.
  await page.setViewportSize({ width: 390, height: 844 });
  await axeBoth(page, "Orders settings on a phone", 390, "settings-two");
  await page.setViewportSize({ width: 360, height: 800 });
  await axeBoth(page, "Orders settings on a small phone", 360);
});

test("the queue's empty To accept says auto-accept is on", async ({ page }) => {
  await signUp(page);
  await standIn(page, TWO);
  const tabs = [
    { stage: "to_accept", name: "To accept", orders: 0, total_kobo: 0 },
    { stage: "working", name: "Preparing", orders: 0, total_kobo: 0 },
    { stage: "done", name: "Done", orders: 0, total_kobo: 0 },
  ];
  await page.route(/\/v1\/orders\/(queue|today)(\?.*)?$/, (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === "/v1/orders/today")
      return route.fulfill(json({ day: "2026-12-16", day_end: "22:00", stages: tabs, orders: 0, total_kobo: 0, need_you: 0 }));
    return route.fulfill(json({ stage: url.searchParams.get("stage") ?? "to_accept", orders: [], tabs }));
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/orders?stage=to_accept");
  await expect(page.getByText("Nothing to accept. Auto-accept is on.")).toBeVisible();
  await axeBoth(page, "the queue with auto-accept on", 390, "queue-auto");
  await page.getByRole("navigation", { name: "Stages" }).getByRole("button", { name: "Preparing 0" }).click();
  await expect(page.getByText("Nothing in Preparing right now.")).toBeVisible();
});
