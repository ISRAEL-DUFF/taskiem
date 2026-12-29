import { randomUUID } from "node:crypto";
import { expect, test, type Locator, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Build, Settings and You on a computer (docs/spec/web-desktop-redesign.md,
// phase 6): Settings with a menu of its own; the runs as a table with the
// open one beside; a table's rows with the open row beside; workflows and
// the audit log as tables; long pages with their parts at the left; and the
// person's own side in the same frame as a business's. All of it is the
// server's own, except a person's chats, orders and wallet, answered here.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const json = (r: Route, body: unknown, status = 200) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

async function send<T>(page: Page, url: string, data: unknown = {}): Promise<T> {
  const r = await page.request.post(url, { headers: H, data });
  expect(r.ok(), `${url}: ${await r.text()}`).toBe(true);
  return (await r.json().catch(() => ({}))) as T;
}

async function signUp(page: Page) {
  await send(page, "/v1/signup", { tenant: "Build Kitchen", email: `build-${randomUUID().slice(0, 8)}@build.test`, name: "Basira", password: "correct horse battery" });
}

/** A published workflow with one step, and its runs. */
async function workflow(page: Page, name: string, runs: number): Promise<{ id: string; runs: string[] }> {
  const wf = await send<{ id: string }>(page, "/v1/workflows", {
    name,
    definition: { schema: "wd/v1", id: `wf_${randomUUID().replaceAll("-", "").slice(0, 16)}`, version: 1, name, trigger: { type: "manual" }, steps: [{ id: "sum", type: "transform", config: { output: { sales: 14 } } }] },
  });
  await send(page, `/v1/workflows/${wf.id}/versions/1/publish`);
  const ids: string[] = [];
  for (let i = 0; i < runs; i++) ids.push((await send<{ run_id: string }>(page, `/v1/workflows/${wf.id}/runs`, { input: {} })).run_id);
  return { id: wf.id, runs: ids };
}

const sideways = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await sideways(page), where).toBeLessThanOrEqual(0);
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

/** The row's own panel, beside it: by a click, then by keyboard alone. */
async function opensBeside(page: Page, link: Locator, name: string | RegExp) {
  await link.click();
  await expect(panel(page).getByRole("heading", { name }).first()).toBeVisible();
  await expect(link).toHaveAttribute("aria-current", "true");
  await leftOf(link, panel(page));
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

test("Settings has a menu of its own, and each page opens beside it", async ({ page }) => {
  await signUp(page);
  await page.goto("/settings/areas");
  const menu = page.getByRole("navigation", { name: "Settings" });
  const main = page.getByRole("navigation", { name: "Main" });
  await expect(menu.getByRole("link", { name: "What your business uses" })).toHaveAttribute("aria-current", "page");
  await leftOf(menu, page.getByRole("heading", { level: 1 }));
  // The side menu keeps one row for all of it.
  await expect(main.getByRole("link", { name: "Settings", exact: true })).toBeVisible();
  await expect(main.getByRole("link", { name: "Billing" })).toHaveCount(0);
  await axeBoth(page, "/settings/areas");
  // By keyboard, to pages the side menu never had.
  await menu.getByRole("link", { name: "Voice" }).focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/settings\/voice$/);
  await expect(menu.getByRole("link", { name: "Voice" })).toHaveAttribute("aria-current", "page");
  await axeBoth(page, "/settings/voice");
  await menu.getByRole("link", { name: "Secrets & settings" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Secrets & settings" })).toBeVisible();
  await expect(menu.locator('[aria-current="page"]')).toHaveCount(1);
  await axeBoth(page, "/settings");
  // The audit log, a table.
  await menu.getByRole("link", { name: "Audit log" }).click();
  await expect(page.getByRole("table", { name: "Audit log" }).getByTestId("audit-entry").first()).toBeVisible();
  await axeBoth(page, "/audit");
  // Narrower than two columns, the page's own list and the side menu's group.
  await page.setViewportSize({ width: 1000, height: 800 });
  await expect(menu).toHaveCount(0);
  await expect(main.getByRole("button", { name: "Settings", exact: true })).toHaveAttribute("aria-expanded", "true");
  // Outside Settings the side menu is as it was.
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/workflows");
  await expect(menu).toHaveCount(0);
  // Into it by keyboard: the focus goes on from the same row in its own menu.
  const group = main.getByRole("button", { name: "Settings", exact: true });
  if ((await group.getAttribute("aria-expanded")) === "false") await group.click();
  await main.getByRole("link", { name: "Billing" }).focus();
  await page.keyboard.press("Enter");
  await expect(menu.getByRole("link", { name: "Billing" })).toBeFocused();
  await expect(main.getByRole("link", { name: "Settings", exact: true })).toHaveAttribute("aria-current", "page");
});

test("Activity: runs by day in a table, the open one beside, and its canvas on a page of its own", async ({ page }) => {
  await signUp(page);
  const wf = await workflow(page, "Daily tally", 2);
  const other = await workflow(page, "Weekly tally", 1);
  await expect.poll(async () => ((await (await page.request.get(`/v1/runs/${wf.runs[1]}`)).json()) as { run: { status: string } }).run.status).toBe("completed");
  await page.goto("/runs?q=Daily");
  const table = page.getByRole("table", { name: "Runs, newest first" });
  await expect(table.getByRole("rowheader", { name: "Today" })).toBeVisible();
  await expect(table.getByTestId("run")).toHaveCount(2);
  const row = table.getByTestId("run").first();
  await expect(row).toContainText("completed");
  await opensBeside(page, row.getByRole("link"), "Daily tally");
  // The filter stays in the address, with the run open or not.
  await expect(page).toHaveURL(/\/runs\?q=Daily$/);
  await row.getByRole("link").click();
  await expect(page).toHaveURL(new RegExp(`/runs/${wf.runs[1]}\\?q=Daily$`));
  await expect(panel(page)).toContainText("Steps: 1 done");
  await expect(panel(page).getByRole("heading", { name: "Steps" })).toBeVisible();
  await axeBoth(page, "/runs/:id beside");
  // The canvas has a page of its own.
  await panel(page).getByRole("link", { name: "See it on the canvas" }).click();
  await expect(page).toHaveURL(new RegExp(`/runs/${wf.runs[1]}\\?q=Daily&view=canvas$`));
  await expect(page.getByRole("heading", { level: 1, name: "Daily tally" })).toBeVisible();
  await expect(page.getByRole("tab", { name: "Canvas" })).toHaveAttribute("aria-selected", "true");
  const facts = page.getByRole("region", { name: "About this run" });
  await expect(facts).toContainText("Steps: 1 done");
  await leftOf(page.getByRole("heading", { name: "Steps" }), facts);
  await axeBoth(page, "/runs/:id on its own page");
  // Back keeps the filter.
  await expect(page.getByRole("link", { name: "Back to Activity" })).toHaveAttribute("href", "/runs?q=Daily");
  // Another run's address, opened as a link from elsewhere is.
  await page.goto(`/runs/${other.runs[0]}`);
  await expect(panel(page).getByRole("heading", { name: "Weekly tally" })).toBeVisible();
  // At 1,280 px a run has its own page.
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(page.getByRole("heading", { level: 1, name: "Weekly tally" })).toBeVisible();
  await expect(panel(page)).toHaveCount(0);
  expect(await sideways(page)).toBeLessThanOrEqual(0);
});

test("Workflows as a table: what starts each, and whether it runs", async ({ page }) => {
  await signUp(page);
  const wf = await workflow(page, "Daily tally", 1);
  await page.goto("/workflows");
  const row = page.getByRole("table", { name: "Workflows" }).getByTestId("workflow").filter({ hasText: "Daily tally" });
  await expect(row).toContainText("When someone starts it");
  await expect(row).toContainText("Running");
  await expect(row.getByRole("link")).toHaveAttribute("href", `/workflows/${wf.id}`);
  await axeBoth(page, "/workflows");
  await page.goto("/dashboard");
  await expect(page.getByRole("table", { name: "Workflows" }).getByTestId("dashboard-workflow")).toContainText("Daily tally");
  await axeBoth(page, "/dashboard");
});

test("a table: its rows, and the open one beside them with its values", async ({ page }) => {
  await signUp(page);
  const T = "0192e2e0-0000-7000-8000-00000000c001";
  const column = (name: string, title: string, type = "text") => ({ name, title, type, required: false, pii: false, unique: false });
  const table = { id: T, name: "customers_vip", title: "Best customers", columns: [column("name", "Name"), column("spent_kobo", "Spent (kobo)", "integer"), column("address", "Address"), column("note", "Note")], row_count: 2, created_at: new Date().toISOString(), updated_at: new Date().toISOString() };
  let rows = [{ id: "2", name: "Chidi Nwosu", spent_kobo: 1480000 }, { id: "1", name: "Ngozi Eze", spent_kobo: 8650000, address: "12 Allen Avenue, by the filling station, Ikeja, Lagos", note: "Calls first, pays on delivery, wants the big flask" }];
  await page.route(/\/v1\/tables(\/|\?|$)/, (r) => {
    const { pathname } = new URL(r.request().url());
    if (r.request().method() === "DELETE") {
      rows = rows.filter((x) => !pathname.endsWith(`/rows/${x.id}`));
      return r.fulfill({ status: 204 });
    }
    if (pathname === "/v1/tables") return json(r, { tables: [table] });
    if (pathname === "/v1/tables/status") return json(r, { available: true, configured: true, status: "ready", own: false, connection: "data_tables", tables: 1 });
    if (pathname === `/v1/tables/${T}`) return json(r, table);
    if (pathname === `/v1/tables/${T}/rows`) return json(r, { rows, next_cursor: null });
    return json(r, { error: "not here" }, 404);
  });
  await page.goto("/tables");
  const row = page.getByRole("table", { name: "Tables" }).getByTestId("data-table");
  await expect(row).toContainText("2 rows");
  await axeBoth(page, "/tables");
  await row.getByRole("link").click();
  // Until a row is open: what the table is made of.
  await expect(page.getByTestId("split-idle").getByRole("heading", { name: "Columns" })).toBeVisible();
  await axeBoth(page, "/tables/:id");
  // Wider than its place, the table scrolls inside itself, by keyboard too.
  const grid = page.locator(".rows-open");
  expect(await grid.evaluate((t) => t.scrollWidth > t.clientWidth)).toBe(true);
  await expect(grid).toHaveAttribute("tabindex", "0");
  await leftOf(grid, page.getByTestId("split-idle"));
  await opensBeside(page, page.getByRole("link", { name: "Open row 1" }), "Row 1");
  await page.getByRole("link", { name: "Open row 1" }).click();
  await expect(panel(page)).toContainText("Ngozi Eze");
  await expect(panel(page)).toContainText("8650000");
  await axeBoth(page, "/tables/:id?row=");
  await panel(page).getByRole("button", { name: "Edit" }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  // What is typed stays as the window grows and narrows.
  await page.getByRole("dialog").getByLabel("Note").fill("Pays at once");
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(page.getByRole("dialog").getByLabel("Note")).toHaveValue("Pays at once");
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(page.getByRole("dialog").getByLabel("Note")).toHaveValue("Pays at once");
  await page.keyboard.press("Escape");
  await expect(panel(page)).toBeVisible();
  // Deleted: it leaves the list, and nothing is left open.
  page.once("dialog", (d) => void d.accept());
  await panel(page).getByRole("button", { name: "Delete" }).click();
  await expect(page.getByRole("link", { name: "Open row 1" })).toHaveCount(0);
  await expect(page.getByTestId("split-idle")).toBeVisible();
  await expect(page.getByLabel("Search rows")).toBeFocused();
});

test("a template: the kinds at the left, then its steps beside what it asks for", async ({ page }) => {
  await signUp(page);
  await page.goto("/templates");
  const index = page.getByRole("navigation", { name: "On this page" });
  await expect(index.getByRole("link").first()).toHaveAttribute("aria-current", "true");
  await index.getByRole("link").nth(2).click();
  await expect(index.getByRole("link").nth(2)).toHaveAttribute("aria-current", "true");
  await axeBoth(page, "/templates");
  // One kind left: nothing to list at the left, so the kind has the width.
  await page.getByRole("button", { name: "Tools for the chat" }).click();
  await expect(index).toHaveCount(0);
  const wide = await page.locator(".main section").filter({ has: page.locator("h2[id]") }).first().boundingBox();
  expect(wide?.width ?? 0, "a template's row, with one kind shown").toBeGreaterThan(400);
  await page.goto("/templates?id=daily-reminder");
  await leftOf(page.getByRole("list", { name: "Steps" }), page.getByRole("heading", { name: "Details" }));
  await axeBoth(page, "/templates?id=");
  // The other long pages have their parts at the left too.
  for (const at of ["/account", "/catalogue"]) {
    await page.goto(at);
    await expect(index.getByRole("link").nth(1)).toBeVisible();
    await axeBoth(page, at);
  }
});

test.describe("the person's own side", () => {
  const now = new Date().toISOString();
  const B = "0192e2e0-0000-7000-8000-00000000b201";
  const chat = (id: string, name: string, last: string, unread = 0) => ({ kind: "business", id, business: B, name, last, last_mine: false, last_at: now, unread, muted: false, archived: false, blocked: false, blocked_you: false, offers: "on", ask_offers: false, hours: { open: true, line: "Open now" }, verified: { phone: true, business: false, payments: false, months: 2 }, lines: ["app"] });
  const order = { business_id: B, business: "Mama's Kitchen", reference: "MK-1", kind: "order", state: "awaiting_payment", summary: "2 × Jollof rice", total_kobo: 900_000, due_kobo: 900_000, pay: true, made_at: now, chat_id: "c1" };

  test.beforeEach(async ({ page }) => {
    await signUp(page);
    await send(page, "/v1/me/switch", { personal: true });
    const chats = [chat("c1", "Mama's Kitchen", "Your rice is packed", 1), chat("c2", "Akoka Print Hub", "Yes, we print on mugs")];
    await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => json(r, { chats, unread: 1, requests: 0, invites: 0, more: false }));
    for (const c of chats) {
      await page.route(`**/v1/me/chats/${c.id}`, (r) => json(r, c));
      await page.route(`**/v1/me/chats/${c.id}/messages`, (r) => json(r, { messages: [{ id: `m-${c.id}`, mine: false, kind: "text", body: `From ${c.name}`, read_at: null, created_at: now }], more: false }));
      await page.route(`**/v1/me/chats/${c.id}/read`, (r) => r.fulfill({ status: 204 }));
      await page.route(`**/v1/me/chats/${c.id}/orders`, (r) => json(r, { orders: [] }));
    }
    await page.route(/\/v1\/me\/orders(\?|$)/, (r) => json(r, { orders: [order], next: null, waiting_count: 0 }));
    await page.route(`**/v1/me/orders/${B}/MK-1`, (r) =>
      json(r, { ...order, lines: [{ name: "Jollof rice", quantity: 2, price_kobo: 450_000, line_kobo: 900_000 }], fulfilment: "delivery", zone: "Yaba", paid_kobo: 0, address: { address: "12 Allen Avenue, Ikeja", landmark: "" } }),
    );
  });

  test("its menu at the left, and the chats listed beside the open one", async ({ page }) => {
    await page.goto("/you");
    const menu = page.getByRole("navigation", { name: "You" });
    await leftOf(menu, page.getByRole("heading", { level: 1 }));
    await expect(menu.getByRole("link", { name: "Chats" })).toHaveClass(/active/);
    await leftOf(page.getByTestId("person-chats"), page.getByRole("heading", { name: "Your businesses" }));
    await axeBoth(page, "/you");
    await page.getByTestId("person-chats").getByRole("link", { name: /Mama's Kitchen/ }).click();
    await expect(page).toHaveURL(/\/you\/chats\/c1$/);
    const list = page.getByRole("complementary", { name: "Your chats" });
    const open = page.locator("#main");
    await expect(open.getByText("From Mama's Kitchen", { exact: true })).toBeVisible();
    await leftOf(list, open);
    await axeBoth(page, "/you/chats/:id");
    // The next one, by keyboard, with the list still there.
    await list.getByRole("link", { name: /Akoka Print Hub/ }).focus();
    await page.keyboard.press("Enter");
    await expect(open.getByText("From Akoka Print Hub", { exact: true })).toBeVisible();
    await expect(list).toBeVisible();
    // Narrower, the conversation has the window beside the menu.
    await page.setViewportSize({ width: 1280, height: 800 });
    await expect(list).toHaveCount(0);
    await expect(open.getByText("From Akoka Print Hub", { exact: true })).toBeVisible();
    expect(await sideways(page)).toBeLessThanOrEqual(0);
  });

  test("orders, Discover and settings use the width", async ({ page }) => {
    await page.goto("/you/orders");
    await expect(page.getByTestId("you-order")).toContainText("₦9,000");
    await axeBoth(page, "/you/orders");
    await page.getByRole("link", { name: "Mama's Kitchen" }).click();
    await leftOf(page.getByRole("heading", { name: "What you ordered" }), page.getByTestId("you-order-hero"));
    await axeBoth(page, "/you/orders/:business/:reference");
    await page.goto("/you/settings");
    const index = page.getByRole("navigation", { name: "On this page" });
    await index.getByRole("link", { name: "Appearance" }).click();
    await expect(page.getByRole("heading", { name: "Appearance" })).toBeFocused();
    await axeBoth(page, "/you/settings");
    await page.goto("/you/wallet");
    await expect(page.getByRole("heading", { level: 1, name: "Wallet" })).toBeVisible();
    await axeBoth(page, "/you/wallet");
  });
});
