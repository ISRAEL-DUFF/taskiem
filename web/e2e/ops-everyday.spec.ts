import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Public holidays, payouts that cannot be read, and the app's versions
// (docs/operator-console.md#public-holidays, #payouts-and-terminals,
// #app-versions) on the real server. All of it is put back.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const H = { "X-Taskiem-Request": "1" };
const clean = () =>
  sql(`DELETE FROM public_holidays; DELETE FROM app_minimums; DELETE FROM operator_requests WHERE kind = 'app.minimum'; DELETE FROM money_terminal_reads WHERE channel LIKE '%/e2e'; DELETE FROM money_settlement_reads WHERE channel LIKE '%/e2e'; DELETE FROM connections WHERE name = 'e2e' AND connector IN ('paystack', 'moniepoint_pos'); DELETE FROM sessions WHERE device_name = 'e2e-versions'`);
let fin: Page;
let eng: Page;
let two: Page;
let shop: Page;
let biz = "";

test.beforeAll(async ({ browser }) => {
  clean();
  fin = await enrol(browser, invite(`v-fin-${stamp}@taskiem.test`, "finance"), 390);
  eng = await enrol(browser, invite(`v-eng-${stamp}@taskiem.test`, "engineer"), 1280);
  two = await enrol(browser, invite(`v-two-${stamp}@taskiem.test`, "engineer"), 390);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'v-two-${stamp}@taskiem.test'`);
  shop = await (await browser.newContext({ bypassCSP: true, baseURL: base })).newPage();
  const up = await shop.request.post("/v1/signup", { headers: H, data: { tenant: `Ada Tills ${stamp}`, email: `tills-${stamp}@e2e.test`, name: "Ada", password: "correct horse battery" } });
  expect(up.status(), await up.text()).toBe(201);
  biz = sql(`SELECT id FROM tenants WHERE name = 'Ada Tills ${stamp}'`);
});
test.afterAll(clean);

const both = async (page: Page, name: string) => {
  for (const width of [390, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    await check(page, name, width);
  }
};

test("Finance adds a holiday the government declared, and takes it off", async () => {
  await fin.goto(`${base}/ops/holidays`);
  await expect(fin.getByTestId("holiday").filter({ hasText: "Good Friday" }).first()).toBeVisible();
  const year = new Date().getFullYear() + 1;
  const day = `${year}-02-17`;
  await fin.getByLabel("Day", { exact: true }).fill(day);
  await fin.getByLabel("Which holiday").fill("Eid al-Fitr");
  await fin.getByRole("button", { name: "Add it with passkey" }).click();
  const one = fin.getByTestId("holiday").filter({ hasText: "Eid al-Fitr" });
  await expect(one).toContainText(`17 February ${year}`);
  await expect(one).toContainText(`Added by v-fin-${stamp}@taskiem.test`);
  await fin.getByLabel("Day", { exact: true }).fill(day);
  await expect(fin.getByText("is on the list already: Eid al-Fitr.")).toBeVisible();
  await both(fin, "holidays");
  await one.getByRole("button", { name: "Take it off" }).click();
  await one.getByLabel("Why").fill("The moon was not seen");
  await one.getByRole("button", { name: "Take it off with passkey" }).click();
  await expect(one).toHaveCount(0);
});

test("payouts and terminals that cannot be read are shown, without what was answered", async () => {
  await fin.goto(`${base}/ops/payout-reads`);
  await expect(fin.getByRole("heading", { name: "Payouts and terminals", level: 1 })).toBeVisible();
  for (const [connector, failures, said] of [["paystack", 4, "'http 401: Invalid key, balance 5000'"], ["moniepoint_pos", 0, "NULL"]] as const) {
    sql(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), '${biz}', 'prod', '${connector}', 'e2e', 'api_key', 'active', 'live')`);
    sql(`INSERT INTO money_settlement_reads (tenant_id, channel, name, last_run_at, last_ok_at, failures, last_error) VALUES ('${biz}', '${connector}/e2e', '', now(), now() - interval '2 days', ${failures}, ${said})`);
  }
  sql(`INSERT INTO money_terminal_reads (tenant_id, channel, terminal, failures, last_error) VALUES ('${biz}', 'moniepoint_pos/e2e', '2070AAA', 5, 'http 404: terminal 2070AAA'), ('${biz}', 'moniepoint_pos/e2e', '2070BBB', 0, NULL)`);
  await fin.reload();
  const list = fin.getByTestId("payout-read").filter({ hasText: `Ada Tills ${stamp}` });
  await expect(list).toHaveCount(2);
  await expect(list.filter({ hasText: "Paystack" })).toContainText("could not be read 4 times in a row. Paystack refused the business’s connection");
  await expect(list.filter({ hasText: "Moniepoint" })).toContainText("The sales of 1 of its 2 terminals could not be read");
  await expect(fin.locator("main")).not.toContainText("2070AAA");
  await expect(fin.locator("main")).not.toContainText("5000");
  await both(fin, "payout-reads");
  await fin.goto(`${base}/ops`);
  await expect(fin.getByRole("link", { name: /payouts or terminals cannot be read/ })).toBeVisible();
});

test("two raise the lowest app version, and one lowers it", async () => {
  const versions = [["android", "1.4.0", 5], ["ios", "1.4.0", 2], ["android", "1.3.2", 3], ["android", "1.0.0", 1], ["ios", "1.5.0", 1]] as const;
  for (const [os, v, n] of versions)
    sql(`INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, device_id, device_name, device_platform, last_used_at, app_version) SELECT sha256(gen_random_uuid()::text::bytea), m.user_id, m.tenant_id, now() + interval '1 day', gen_random_uuid(), 'e2e-versions', '${os}', now(), '${v}' FROM memberships m, generate_series(1, ${n}) WHERE m.tenant_id = '${biz}'`);
  await eng.goto(`${base}/ops/app-versions`);
  await expect(eng.getByTestId("app-version").filter({ hasText: "1.4.0" })).toContainText("5 Android, 2 iPhone.");
  await eng.getByRole("button", { name: "Raise it" }).click();
  // 1.5.0 is on no Android phone, so it is not offered.
  await expect(eng.getByLabel(/^The lowest version/).locator("option")).toHaveText(["Choose one", "1.4.0", "1.3.2", "1.0.0"]);
  await eng.getByLabel(/^The lowest version/).selectOption("1.4.0");
  await expect(eng.getByTestId("shut-out")).toContainText("phones would have to update");
  await eng.getByLabel(/^Why/).fill("Older ones lose drafts");
  await both(eng, "app-versions-raise");
  await eng.getByRole("button", { name: "Ask a second person" }).click();
  await expect(eng.getByText("Version 1.4.0 waits for a second person")).toBeVisible();

  await two.goto(`${base}/ops/requests`);
  const q = two.getByTestId("ops-request").filter({ hasText: "Version 1.4.0" });
  await expect(q).toContainText("to 1.4.0.");
  await check(two, "app-version-request", 390);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(q).toHaveCount(0);
  expect((await (await shop.request.get("/v1/app/config")).json()).min_version).toBe("1.4.0");

  await two.goto(`${base}/ops/app-versions`);
  await expect(two.getByTestId("app-minimum")).toHaveText("1.4.0");
  await expect(two.getByTestId("app-version").filter({ hasText: "1.3.2" })).toContainText("Has to update");
  await two.getByRole("button", { name: "Lower it" }).click();
  await two.getByLabel(/^Serve from version/).fill("1.3.0");
  await two.getByLabel("Why").fill("Many shops cannot update today");
  await both(two, "app-versions");
  await two.getByRole("button", { name: "Lower it with passkey" }).click();
  await expect(two.getByTestId("app-minimum")).toHaveText("1.3.0");
  expect((await (await shop.request.get("/v1/app/config")).json()).min_version).toBe("1.3.0");
});
