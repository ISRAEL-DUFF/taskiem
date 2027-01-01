import { randomUUID } from "node:crypto";
import { expect, test, type Locator, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// People and work on a computer (docs/spec/web-desktop-redesign.md, phase
// 5): tasks in columns with the open one beside; an approval with its facts
// beside what is asked; staff with the open person beside the list; members
// as tables with the page's parts at the left; payroll's people beside what
// is next; and the school's students with the open one beside. Tasks,
// members and the school are the server's own; what needs other people's
// phones or Payrolla is answered here.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const json = (r: Route, body: unknown, status = 200) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

async function signUp(page: Page, tenant = "People Kitchen") {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `people-${randomUUID().slice(0, 8)}@people.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function send<T>(page: Page, method: "post" | "put", url: string, data: unknown = {}): Promise<T> {
  const r = await page.request[method](url, { headers: H, data });
  expect(r.ok(), `${url}: ${await r.text()}`).toBe(true);
  return (await r.json()) as T;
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
async function opensBeside(page: Page, row: Locator, name: string | RegExp) {
  const link = row.getByRole("link").first();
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

test("tasks stand in columns; a card opens beside them, and Done moves it", async ({ page }) => {
  await signUp(page);
  const me = (await (await page.request.get("/v1/staff")).json()) as { people: { user_id: string }[] };
  const to_user = me.people[0]?.user_id;
  await send(page, "post", "/v1/staff/tasks", { what: "Count the cash drawer", photo: false, to_user });
  await send(page, "post", "/v1/staff/tasks", { what: "Order the gas", photo: false, to_user, due_at: new Date(Date.now() + 3 * 86_400_000).toISOString() });
  await page.goto("/tasks");
  const later = page.getByTestId("tasks-later");
  await expect(later.getByTestId("task")).toHaveCount(2);
  await expect(page.getByTestId("tasks-late")).toHaveCount(0);
  await leftOf(page.getByTestId("tasks-today"), later);
  await leftOf(later, page.getByTestId("tasks-done"));
  await axeBoth(page, "tasks in columns");

  const cash = page.getByTestId("task").filter({ hasText: "Count the cash drawer" });
  await opensBeside(page, cash, "Count the cash drawer");
  await cash.getByRole("link").click();
  await expect(page).toHaveURL(/[?&]task=/);
  await axeBoth(page, "a task open beside the columns");
  await cash.getByRole("button", { name: /^Done/ }).click();
  await expect(page.getByTestId("tasks-done").getByTestId("task")).toHaveText(/Count the cash drawer/);
  await expect(panel(page)).toContainText("Done");

  // Narrower, every button is on the card and nothing opens beside.
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto("/tasks");
  await expect(page.getByTestId("tasks-later").getByRole("button", { name: /^Done/ })).toBeVisible();
  await expect(panel(page)).toHaveCount(0);
  expect(await sideways(page)).toBeLessThanOrEqual(0);
});

const approval = (n: number, name: string, naira: number) => ({
  run_id: `0192e2e0-0000-7000-8000-0000000000${n}`,
  step_id: "ok",
  step_name: `Pay ${name}`,
  workflow: "Pay a supplier",
  environment: "prod",
  role: "owner",
  required: 1,
  approvals: 0,
  level: 1,
  levels: 1,
  step_up: null,
  policy: null,
  requested_at: `2026-12-29T0${n - 10}:00:00Z`,
  timeout_at: null,
  subject: { account_name: name, account_number: "••6789", amount_kobo: naira * 100, bank_code: "058" },
});

test("several approvals: the list, and the one being decided beside it", async ({ page }) => {
  await signUp(page);
  const waiting = [approval(11, "Bayo Rice Mills", 450_000), approval(12, "Lagos Gas", 86_000), approval(13, "Eko Fish", 120_000)];
  const decided: string[] = [];
  await page.route(
    (u) => u.pathname === "/v1/approvals",
    (r) => json(r, { approvals: waiting.filter((a) => !decided.includes(a.run_id)) }),
  );
  await page.route(/\/v1\/runs\/[^/]+\/.*(approve|decide|decision|approvals)/, (r) => {
    const id = /\/v1\/runs\/([^/]+)\//.exec(r.request().url())?.[1] ?? "";
    decided.push(id);
    return json(r, { status: "approved", state: "approved" });
  });
  await page.goto("/approvals");
  const rows = page.getByTestId("approval-row");
  await expect(rows).toHaveCount(3);
  // One is always open, so it has no Close.
  await expect(page.getByTestId("approval")).toHaveCount(1);
  await expect(page.getByTestId("approval")).toContainText("Bayo Rice Mills");
  await expect(panel(page).getByRole("button", { name: "Close" })).toHaveCount(0);
  await leftOf(rows.first(), panel(page));
  await axeBoth(page, "approvals with the open one beside");
  await rows.nth(1).getByRole("link").focus();
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("approval")).toContainText("Lagos Gas");
  await expect(panel(page)).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(rows.nth(1).getByRole("link")).toBeFocused();
  await expect(page.getByTestId("approval")).toContainText("Lagos Gas");
});

test("one approval stands whole, with its facts beside what is asked", async ({ page }) => {
  await signUp(page);
  await page.route(
    (u) => u.pathname === "/v1/approvals",
    (r) => json(r, { approvals: [approval(11, "Bayo Rice Mills", 450_000)] }),
  );
  await page.goto("/approvals");
  const card = page.getByTestId("approval");
  await expect(card).toBeVisible();
  await expect(page.getByTestId("approval-row")).toHaveCount(0);
  await leftOf(card.locator(".approval-asked"), card.locator(".approval-fields"));
  await axeBoth(page, "one approval");
});

test("staff: who is in today in the table, and the open person beside it", async ({ page }) => {
  await signUp(page);
  const musa = "0192e2e0-0000-7000-8000-00000000a201";
  const kemi = "0192e2e0-0000-7000-8000-00000000a202";
  const person = (id: string, name: string) => ({ user_id: id, name, phone: "•••4567", roles: ["cashier"], chat: true, profile: { title: "", note: "", rota: [] }, pay_account: null });
  const people = [person(musa, "Musa Bello"), person(kemi, "Kemi Ade")];
  const removed: string[] = [];
  const shift = { id: "c1", user_id: musa, name: "Musa Bello", in_at: "2026-12-29T07:25:00Z" };
  await page.route(
    (u) => u.pathname.startsWith("/v1/staff"),
    (r) => {
      const path = new URL(r.request().url()).pathname;
      const id = path.split("/")[3] ?? "";
      if (path === "/v1/staff") return json(r, { people: people.filter((p) => !removed.includes(p.user_id)), invites: [] });
      if (path === "/v1/staff/clock") return json(r, { day: "2026-12-29", shifts: [shift], in: [shift], late: [{ user_id: kemi, name: "Kemi Ade", due: "08:00" }] });
      if (path.endsWith("/remove")) {
        removed.push(id);
        return json(r, { removed: true });
      }
      if (path.endsWith("/figures"))
        return json(r, { period: "week", from: "2026-12-28", to: "2027-01-03", minutes: 0, shifts: 0, late_days: [], missed_days: [], sales: { count: 0, total_kobo: 0, by_how: {} }, handovers: [], orders: 0, tasks: { done: 0, done_late: 0, cant: 0, open: 0, late: 0 } });
      const one = people.find((p) => p.user_id === id);
      return one ? json(r, one) : json(r, { error: "not found" }, 404);
    },
  );
  await page.goto("/staff");
  const rows = page.getByTestId("staff-person");
  await expect(rows.filter({ hasText: "Musa Bello" })).toContainText("In since 08:25");
  await expect(rows.filter({ hasText: "Kemi Ade" })).toContainText("Not in, due 08:00");
  await expect(page.getByTestId("split-idle")).toContainText("Today");
  await axeBoth(page, "staff");
  await opensBeside(page, rows.filter({ hasText: "Musa Bello" }), "Musa Bello");
  await rows.filter({ hasText: "Kemi Ade" }).getByRole("link").click();
  await expect(panel(page)).toContainText("Where we pay them");
  await axeBoth(page, "a person open beside the staff");
  page.once("dialog", (d) => void d.accept());
  await panel(page).getByRole("button", { name: "Remove Kemi Ade" }).click();
  await expect(rows).toHaveCount(1);
  await expect(panel(page)).toHaveCount(0);
  await expect(page).toHaveURL(/\/staff$/);
});

test("members: tables, with the page's parts listed at the left", async ({ page }) => {
  await signUp(page);
  await page.goto("/members");
  const parts = page.getByRole("navigation", { name: "On this page" });
  await expect(parts.getByRole("link")).toContainText(["People", "Field agents", "Roles", "API keys"]);
  await expect(page.getByTestId("member")).toContainText("Owner");
  const owner = page.getByTestId("role").first();
  await owner.getByText(/^\d+ permissions$/).click();
  await expect(owner.getByText("Manage members and API keys", { exact: true })).toBeVisible();
  await parts.getByRole("link", { name: "API keys" }).click();
  await expect(page.getByRole("heading", { name: "API keys" })).toBeInViewport();
  await axeBoth(page, "members");
});

const RUN = "0192e2e0-0000-7000-8000-00000000d301";
const N = ["Zainab Bello", "Musa Ali", "Ada Obi"];
const employee = (i: number) => `0192e2e0-0000-7000-8000-00000000e30${i}`;

async function payrolla(page: Page) {
  const summary = { run_id: RUN, period_start: "2026-12-01", period_end: "2026-12-31", pay_date: "2026-12-28", run_type: "REGULAR", status: "COMPUTED", employee_count: 3, total_gross_kobo: 100_000_000, total_net_kobo: 85_000_000, awaiting_approval: true };
  const lines = N.map((name, i) => ({ payslip_id: `p-${i}`, employee_id: employee(i), name, net_kobo: 25_000_000, status: "PENDING", state: "waiting", staff: null, gross_kobo: 30_000_000, total_earnings_kobo: 30_000_000, total_deductions_kobo: 5_000_000, items: [] }));
  const may = { prepare: true, approve: true, see_pay: true };
  const team = N.map((name, i) => ({
    id: employee(i),
    name,
    first_name: name.split(" ")[0],
    last_name: name.split(" ")[1],
    phone: `+234801111220${i}`,
    department: "Kitchen",
    status: "active",
    bank: { bank: "Access Bank", bank_code: "044", account_name: name.toUpperCase(), last4: "2222" },
    pay: { gross_kobo: 30_000_000, basic_kobo: 0, housing_kobo: 0, transport_kobo: 0, pensionable: true, from: "2026-01-01" },
    waiting_change: null,
    staff: null,
  }));
  await page.route(
    (u) => u.pathname.startsWith("/v1/payroll"),
    (r) => {
      const p = new URL(r.request().url()).pathname;
      if (p === "/v1/payroll")
        return json(r, { connected: true, connection: "payrolla", test: true, auth: "oauth", is_owner: true, may_prepare: true, company: { name: "Amara Foods Ltd", pay_frequency: "MONTHLY" }, runs: [summary], this_month: { period: "2026-12", label: "December 2026", month: "December", run: summary } });
      if (p === `/v1/payroll/runs/${RUN}`)
        return json(r, {
          connection: "payrolla",
          run: { summary, created_at: "2026-12-20T09:00:00Z", updated_at: "2026-12-20T09:00:00Z", approved_at: null, locked_at: null },
          lines,
          counts: { paid: 0, waiting: 3, failed: 0, returned: 0 },
          adjustments: [{ id: "a1", employee_id: employee(0), name: N[0], type: "bonus", amount_kobo: 5_000_000, reason: "Q4 target" }],
          exclusions: [],
          changes: { since: "November 2026", new: [N[2]], left: [], pay_changed: [] },
          may: { prepare: true, approve: true, linked: true, reconnect: false },
        });
      if (p === "/v1/payroll/team") return json(r, { team, staff: [{ user_id: "u9", name: "Bola Ade", phone: "+2348022223333" }], may, connection: "payrolla" });
      return json(r, { error: "not found", code: "not_found" }, 404);
    },
  );
}

test("payroll: each payroll as a table, a payroll's people beside what is next, and the team with the open one", async ({ page }) => {
  await signUp(page);
  await payrolla(page);
  await page.goto("/payroll");
  await expect(page.getByTestId("payroll-run")).toContainText("₦850,000");
  await leftOf(page.getByTestId("payroll-hero"), page.getByRole("heading", { name: "This month" }));
  await axeBoth(page, "payroll");
  await page.getByTestId("payroll-run").getByRole("link").click();
  await expect(page).toHaveURL(new RegExp(`/payroll/runs/${RUN}$`));
  await leftOf(page.getByTestId("payroll-line").first(), page.getByRole("heading", { name: "Bonuses and deductions" }));
  // The next step is on the first screen, not under everyone's pay.
  await expect(page.getByRole("button", { name: "Approve", exact: true })).toBeInViewport();
  await axeBoth(page, "a payroll");

  await page.goto("/payroll/team");
  await expect(page.getByTestId("split-idle")).toContainText("Bola Ade");
  const row = page.getByTestId("payroll-member").filter({ hasText: "Musa Ali" });
  await opensBeside(page, row, "Musa Ali");
  await row.getByRole("link").click();
  await expect(page.getByTestId("payroll-member-open")).toContainText("MUSA ALI, Access Bank ••2222");
  await axeBoth(page, "someone on the payroll, open beside the team");
});

const STUDENTS = ["Name,Admission number,Class,Guardian name,Phone", "Ada Obi,DSK/001,JSS 1 A,Uche Obi,08035553001", "Bayo Ade,DSK/002,JSS 1 A,Kemi Ade,08035553002", "Musa Bello,DSK/003,JSS 1 A,Aisha Bello,08035553003"].join("\n");

test("schools: tabs in groups, a student open beside the list, and the fees' pages", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page, "Desk Academy");
  await send(page, "put", "/v1/settings/schools", { enabled: true });
  const cl = await send<{ id: string }>(page, "post", "/v1/schools/classes", { name: "JSS 1", arm: "A", order: 7 });
  const plan = await send<{ hash: string }>(page, "post", "/v1/schools/students/import", { csv: STUDENTS });
  await send(page, "post", "/v1/schools/students/import", { csv: STUDENTS, confirm: plan.hash });
  const session = await send<{ id: string }>(page, "post", "/v1/schools/sessions", { label: "2026/2027" });
  const term = await send<{ id: string }>(page, "post", `/v1/schools/sessions/${session.id}/terms`, { name: "First term", starts_on: "2026-09-14", ends_on: "2099-12-11", fees_due_on: "2099-09-07" });
  await send(page, "post", `/v1/schools/terms/${term.id}/start`);
  // Fees charged, so that each student owes.
  await send(page, "put", `/v1/schools/terms/${term.id}/fees/${cl.id}`, { items: [{ name: "Tuition", amount_kobo: 10_000_000, kind: "required" }] });
  const bill = await send<{ plan: { hash: string } }>(page, "post", `/v1/schools/terms/${term.id}/invoice`);
  await send(page, "post", `/v1/schools/terms/${term.id}/invoice`, { confirm: bill.plan.hash });

  await page.goto("/schools");
  const tabs = page.getByRole("navigation", { name: "Schools" });
  await expect(tabs.getByRole("group", { name: "Fees" }).getByRole("link")).toHaveText(["Account numbers", "Payments", "Receipts", "Debtors", "Clearance"]);
  const rows = page.getByTestId("student");
  await expect(rows).toHaveCount(3);
  await axeBoth(page, "the students");
  await opensBeside(page, rows.filter({ hasText: "DSK/002" }), /DSK\/002/);
  // The list keeps its filter as its rows open and close.
  await page.goto(`/schools?class=${cl.id}`);
  await rows.first().getByRole("link").click();
  await expect(page).toHaveURL(new RegExp(`/schools/students/[^/?]+\\?class=${cl.id}$`));
  await expect(panel(page).getByRole("heading", { name: "Class history" })).toBeAttached();
  await axeBoth(page, "a student open beside the list");
  await panel(page).getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(new RegExp(`/schools\\?class=${cl.id}$`));

  for (const [path, title] of [
    ["overview", "Overview"],
    ["families", "Families"],
    ["classes", "Classes and terms"],
    ["accounts", "Account numbers"],
    ["payments", "Payments"],
    ["receipts", "Receipts"],
    ["debtors", "Debtors"],
    ["clearance", "Clearance"],
    ["results", "Results"],
    ["results/setup", "Results set-up"],
  ] as const) {
    await page.goto(`/schools/${path}`);
    await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
    await page.waitForLoadState("networkidle");
    await axeBoth(page, `/schools/${path}`);
  }

  // Clearing a student by hand is asked over the page, not in the table.
  await page.goto("/schools/clearance");
  await page.getByTestId("clearance-row").first().getByRole("button", { name: "Clear by override" }).click();
  const ask = page.getByRole("dialog", { name: /^Clear DSK\/00/ });
  await ask.getByLabel("Reason").fill("Bereavement in the family");
  await ask.getByRole("button", { name: "Clear the student" }).click();
  await expect(ask).toHaveCount(0);
  await expect(page.getByTestId("override-line")).toContainText("Bereavement in the family");
  await expect(page.getByTestId("override")).toHaveCount(1);
});
