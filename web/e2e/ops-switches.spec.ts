import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// The emergency switches (docs/operator-console.md#emergency-switches) on the
// real server. Everything is on again at the end: the specs share it.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
let eng: Page;
let boss: Page;
let sup: Page;
const clean = () => sql(`DELETE FROM platform_switches`);

test.beforeAll(async ({ browser }) => {
  clean();
  eng = await enrol(browser, invite(`s-eng-${stamp}@taskiem.test`, "engineer"), 390);
  boss = await enrol(browser, invite(`s-own-${stamp}@taskiem.test`, "owner"), 1280);
  sup = await enrol(browser, invite(`s-sup-${stamp}@taskiem.test`, "support"), 390);
  // New staff approve nothing in their first day.
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 's-own-${stamp}@taskiem.test'`);
});
test.afterAll(clean);

const card = (p: Page, what: string) => p.getByTestId(`ops-switch-${what}`);

test("new accounts are stopped at once, and two people let them in again", async () => {
  await eng.goto(`${base}/ops/switches`);
  await expect(eng.getByTestId("ops-switches-summary")).toHaveText("Everything is on.");
  await check(eng, "switches-on", 390);
  const signup = card(eng, "signup");
  await signup.getByRole("button", { name: "Switch new accounts off" }).click();
  await signup.getByLabel("Why").fill("A flood of false accounts");
  await signup.getByRole("button", { name: "Switch it off with passkey" }).click();
  await expect(eng.getByTestId("ops-switches-summary")).toHaveText("Off now: New accounts.");
  await expect(signup).toContainText("A flood of false accounts");

  const body = { tenant: `Late Stores ${stamp}`, email: `late-${stamp}@stores.test`, name: "Late Eze", password: "correct horse battery", accept_terms: true };
  const got = await eng.request.post(`${base}/v1/signup`, { data: body });
  expect(got.status()).toBe(403);
  expect(((await got.json()) as { error: string }).error).toContain("for now");

  await boss.goto(`${base}/ops/home`);
  await boss.getByRole("link", { name: /switched off for everyone/ }).click();
  await expect(card(boss, "signup")).toContainText("Off since");

  await signup.getByRole("button", { name: "Switch new accounts back on" }).click();
  await signup.getByLabel("Why").fill("The flood is over");
  await check(eng, "switches-back", 390);
  await signup.getByRole("button", { name: "Ask a second person" }).click();
  await expect(signup).toContainText("waits for a second person");
  await boss.goto(`${base}/ops/requests`);
  const q = boss.getByTestId("ops-request").filter({ hasText: "New accounts" });
  await expect(q).toContainText("A flood of false accounts");
  await check(boss, "switches-request", 1280);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(q).toHaveCount(0);
  await eng.reload();
  await expect(eng.getByTestId("ops-switches-summary")).toHaveText("Everything is on.");
});

test("a connected service is switched off by two, and Support only sees it", async () => {
  const conn = card(eng, "connector");
  await conn.getByLabel("Which service").selectOption({ label: "Paystack" });
  await conn.getByRole("button", { name: "Switch Paystack off" }).click();
  await conn.getByLabel("Why").fill("It charges twice");
  await conn.getByRole("button", { name: "Ask a second person" }).click();
  await expect(conn).toContainText("switching off Paystack");
  await expect(eng.getByTestId("ops-switches-summary")).toHaveText("Everything is on.");

  await boss.goto(`${base}/ops/requests`);
  const q = boss.getByTestId("ops-request").filter({ hasText: "Paystack" });
  await expect(q).toContainText("It charges twice");
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(q).toHaveCount(0);
  await boss.goto(`${base}/ops/switches`);
  await expect(card(boss, "connector")).toContainText("It charges twice");
  await check(boss, "switches-off", 1280);

  await sup.goto(`${base}/ops/switches`);
  await expect(sup.getByTestId("ops-switches-summary")).toHaveText("Off now: Paystack.");
  await expect(card(sup, "signup")).toBeVisible();
  await expect(sup.getByRole("button", { name: /^Switch/ })).toHaveCount(0);
  await check(sup, "switches-support", 390);
});
