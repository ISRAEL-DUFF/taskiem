import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Staff find a business and read its page, on the real server
// (docs/operator-console.md#one-business). WebAuthn needs a host name,
// so this browses localhost.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const base = "http://localhost:18080";
const stamp = Date.now().toString(36);

function database(): string {
  const db = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!db) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return db.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}
const sql = (text: string) => execFileSync("psql", [database(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();

function invite(email: string, roles: string): string {
  const out = execFileSync(fileURLToPath(new URL("../../bin/taskiem-e2e", import.meta.url)), ["operators", "add", email, "--role", roles], {
    encoding: "utf8",
    env: { ...process.env, TASKIEM_DATABASE_URL: database(), TASKIEM_PUBLIC_URL: base },
  });
  const link = out.match(/https?:\/\/\S+#\S+/)?.[0];
  if (!link) throw new Error(out);
  return link;
}

async function enrol(browser: Browser, link: string, width: number): Promise<Page> {
  const ctx = await browser.newContext({ viewport: { width, height: 900 }, deviceScaleFactor: 2 });
  const page = await ctx.newPage();
  const cdp = await ctx.newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: { protocol: "ctap2", transport: "internal", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  await page.goto(link);
  await page.getByLabel("Name for this passkey").fill("Virtual key");
  await page.getByRole("button", { name: "Create passkey" }).click();
  await expect(page.getByRole("navigation", { name: "Operator console", includeHidden: true })).toBeAttached();
  return page;
}

async function check(page: Page, where: string, width: number) {
  const found: string[] = [];
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((s) => document.documentElement.setAttribute("data-theme", s), scheme);
    const vs = await axe(page);
    if (vs.length) found.push(describe(`${where} (${scheme})`, vs));
    if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/${where}-${width}-${scheme}.png`, fullPage: true });
  }
  await page.evaluate(() => document.documentElement.setAttribute("data-theme", "light"));
  expect(found, found.join("\n\n")).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

const name = `Balogun Phones ${stamp}`;
let shop = "";
let support: Page;
let finance: Page;

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${name}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`WITH u AS (INSERT INTO users (id, email, name, status) VALUES (gen_random_uuid(), 'tunde-${stamp}@shop.test', 'Tunde Balogun', 'active') RETURNING id)
    INSERT INTO memberships (tenant_id, user_id, role) SELECT '${shop}', id, 'owner' FROM u`);
  sql(`INSERT INTO storefronts (id, tenant_id, slug, published_slug, status, draft, published_at, orders_paused, created_by)
    VALUES (gen_random_uuid(), '${shop}', 'balogun-${stamp}', 'balogun-${stamp}', 'published', '{}', now() - interval '80 days', 'this month''s 100 orders, the plan''s limit', 'x')`);
  sql(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, decided_at, created_at)
    SELECT gen_random_uuid(), '${shop}', 'chat', '${stamp}-' || n, sha256(convert_to('${stamp}-' || n, 'UTF8')), CASE WHEN n < 4 THEN 'received' ELSE 'accepted' END, '{}', 'x', 1500000, 'none',
      CASE WHEN n < 4 THEN NULL ELSE now() - n * interval '1 day' END, now() - n * interval '1 day' FROM generate_series(1, 50) n`);
  support = await enrol(browser, invite(`uche-${stamp}@taskiem.test`, "support"), 390);
  finance = await enrol(browser, invite(`fola-${stamp}@taskiem.test`, "finance"), 1280);
});

test("Support finds a business by its page's address, and reads its page", async () => {
  await support.goto(`${base}/ops/tenants`);
  await expect(support.getByRole("link", { name })).toBeVisible();
  await support.getByLabel("Find a business").fill(`balogun-${stamp}`);
  await support.getByRole("button", { name: "Search" }).click();
  const row = support.getByRole("row").filter({ hasText: name });
  await expect(row.getByText("This is its page’s address")).toBeVisible();
  await check(support, "businesses", 390);
  await row.getByRole("link", { name }).click();
  await expect(support.getByTestId("ops-look")).toContainText("Its page takes no orders or bookings: this month's 100 orders, the plan's limit.");
  await expect(support.getByRole("region", { name: "Team" })).toContainText("Tunde Balogun");
  await expect(support.getByRole("region", { name: "Selling" })).toContainText(/To accept\s*3, the oldest from/);
  await expect(support.getByText(`tunde-${stamp}@shop.test`)).toHaveCount(0);
  await check(support, "business", 390);

  // Going back finds the same search.
  await support.goBack();
  await expect(support.getByLabel("Find a business")).toHaveValue(`balogun-${stamp}`);
  await expect(support.getByRole("link", { name })).toBeVisible();
  await support.getByRole("button", { name: "Suspended" }).click();
  await expect(support.getByText(`No business found for “balogun-${stamp}”.`)).toBeVisible();
});

test("the page on a computer", async () => {
  await finance.goto(`${base}/ops/tenants`);
  await expect(finance.getByRole("link", { name })).toBeVisible();
  await check(finance, "businesses", 1280);
  await finance.goto(`${base}/ops/tenants/${shop}`);
  await expect(finance.getByRole("region", { name: "Taskiem’s invoices to it" })).toBeVisible();
  await check(finance, "business", 1280);
  await finance.getByText("Every limit").click();
  await expect(finance.getByRole("table", { name: "Limits" }).getByRole("row").filter({ hasText: "Runs per day" })).toBeVisible();
  await check(finance, "business-limits", 1280);
});

test("Support raises a limit until a date, asks for more, and ends it early", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("button", { name: "Raise a limit" }).click();
  const form = support.getByRole("form", { name: "Raise a limit" });
  await form.getByLabel(/^Limit/).selectOption("max_queued_runs");
  await form.getByLabel(/^Raise it to/).fill("15,000");
  await form.getByLabel(/^Why/).fill("A sale on Friday");
  await check(support, "limit-raise", 390);
  await form.getByRole("button", { name: "Raise it with passkey" }).click();
  const raised = support.getByRole("list", { name: "Raised until a date" });
  await expect(raised).toContainText("raised from 10,000 to 15,000, until the end of");
  await expect(form).toHaveCount(0);

  // Much more is asked for.
  await support.getByRole("button", { name: "Raise a limit" }).click();
  await form.getByLabel(/^Limit/).selectOption("max_queued_runs");
  await form.getByLabel(/^Raise it to/).fill("90000");
  await form.getByLabel(/^Why/).fill("A sale all month");
  await form.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(form).toHaveCount(0);
  await support.goto(`${base}/ops/requests`);
  await expect(support.getByText(/from 10,000 to 90,000, until the end of/)).toBeVisible();
  await check(support, "limit-request", 390);

  await support.goto(`${base}/ops/tenants/${shop}`);
  await raised.getByRole("button", { name: "End it now" }).click();
  await raised.getByLabel(/^Why/).fill("The sale is off");
  await check(support, "limit-end", 390);
  await raised.getByRole("button", { name: "End it with passkey" }).click();
  await expect(raised).toHaveCount(0);
});

// This server has billing off, so what the page is told is changed here;
// the changes themselves are tested in api/ops_plans_test.go.
test("Finance is offered a business's trial and plan", async () => {
  let sent: unknown;
  await finance.route(`**/v1/ops/tenants/${shop}`, async (route) => {
    const res = await route.fetch();
    const body = await res.json();
    Object.assign(body.plans, {
      billing: true,
      trial_days: 9,
      plans: [
        { id: "growth", name: "Growth", monthly_kobo: 4_500_000, public: true },
        { id: "partner", name: "Partner", monthly_kobo: 0, public: false },
      ],
    });
    await route.fulfill({ response: res, json: body });
  });
  await finance.route(`**/v1/ops/tenants/${shop}/plan/free`, async (route) => {
    sent = route.request().postDataJSON();
    await route.fulfill({ json: {} });
  });
  await finance.goto(`${base}/ops/tenants/${shop}`);
  const card = finance.getByRole("region", { name: "Change its plan or limits" });
  await expect(card.getByRole("button", { name: "Raise a limit" })).toHaveCount(0);
  await card.getByRole("button", { name: "Extend its trial" }).click();
  await expect(card.getByText(/^Up to 9 more days/)).toBeVisible();
  await check(finance, "trial-extend", 1280);
  await card.getByRole("button", { name: "Change its plan" }).click();
  await check(finance, "plan-change", 1280);
  await card.getByRole("button", { name: "Give it a plan free" }).click();
  await card.getByLabel(/^Plan/).selectOption("growth");
  await card.getByLabel(/^Why/).fill("A design partner");
  await check(finance, "plan-free", 1280);
  await card.getByRole("button", { name: "Give it with passkey" }).click();
  await expect.poll(() => sent).toMatchObject({ plan: "growth", reason: "A design partner" });
});
