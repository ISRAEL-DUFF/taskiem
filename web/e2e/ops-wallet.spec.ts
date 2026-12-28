import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Wallets on the real server (docs/operator-console.md#wallets): how they
// are as a whole, and a business's with something wrong. iswallet does not
// answer here, and the page says so.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);
const name = `Balogun Phones ${stamp}`;

let support: Page;
let finance: Page;
let shop = "";

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${name}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  const conn = sql(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) VALUES (gen_random_uuid(), '${shop}', 'dev', 'iswallet', 'e2e-${stamp}', 'none', 'active') RETURNING id`);
  const flow = sql(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES (gen_random_uuid(), '${shop}', 'Hidden ${stamp}', gen_random_uuid()) RETURNING id`);
  sql(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ('${flow}', '${shop}', 1, '{}', sha256('x'))`);
  sql(`INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, account_problem, withdraw_workflow_id, sweep_mode, sweep_day, sweep_time, tier, created_by, created_at)
    VALUES ('${shop}', '${conn}', 'live', 'w_${stamp}', 'client_end_business', 'biz_${stamp}', 'iswallet needs the director''s BVN (KYC_REQUIRED: hidden words)', '${flow}', 'weekly', 'friday', '17:00', '1', 'user:x', now() - interval '3 days')`);
  sql(`INSERT INTO money_lookbacks (tenant_id, channel, account, last_run_at, last_ok_at, failures, last_error, found) VALUES ('${shop}', 'iswallet/taskiem', 'w_${stamp}', now(), now() - interval '5 hours', 4, 'http 503: hidden words', 2)`);
  const run = sql(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, ended_at) VALUES (gen_random_uuid(), '${shop}', '${flow}', 1, 'prod', now() - interval '1 hour', 'failed', now()) RETURNING id`);
  const event = (seq: number, type: string, payload: object) =>
    sql(`INSERT INTO run_events (tenant_id, run_id, run_started_at, seq, type, step_id, payload, recorded_at) SELECT tenant_id, id, started_at, ${seq}, '${type}', 'withdraw', '${JSON.stringify(payload)}', now() FROM runs WHERE id = '${run}'`);
  event(1, "StepScheduled", { kind: "connector", connector: "iswallet@1", action: "payout" });
  event(2, "StepFailed", { error: { kind: "fatal", message: "http 422: hidden words" } });
  for (const [ref, status, kobo] of [
    ["a", "settled", 5_000_000],
    ["b", "pending", 1_250_000],
  ] as const)
    sql(`INSERT INTO money_entries (id, tenant_id, entry_key, occurred_at, direction, kind, amount_kobo, status, channel, reference, source) VALUES (gen_random_uuid(), '${shop}', '${stamp}${ref}', now() - interval '2 hours', 'out', 'payout', ${kobo}, '${status}', 'iswallet/taskiem', '${stamp}${ref}', 'step')`);
  support = await enrol(browser, invite(`uche-${stamp}@taskiem.test`, "support"), 1280);
  finance = await enrol(browser, invite(`fin-${stamp}@taskiem.test`, "finance"), 1280);
});

test.afterAll(() => {
  sql(`DELETE FROM runs WHERE tenant_id = '${shop}'`);
  sql(`DELETE FROM payout_holds WHERE tenant_id = '${shop}'`);
  sql(`DELETE FROM money_lookbacks WHERE tenant_id = '${shop}'`);
  sql(`UPDATE tenants SET status = 'suspended' WHERE id = '${shop}'`);
});

test("support see whether money is recorded, and whose wallet has something wrong", async () => {
  await support.goto(`${base}/ops/wallets`);
  const health = support.getByTestId("ops-wallet-health");
  await expect(health.getByText("Money recorded")).toBeVisible();
  await expect(health.getByText(/cannot be read/)).toBeVisible();
  const mine = support.getByRole("row").filter({ hasText: name });
  await expect(mine).toHaveCount(3);
  await expect(mine.filter({ hasText: "has no account number" })).toHaveCount(1);
  for (const width of [1280, 390]) {
    await support.setViewportSize({ width, height: 900 });
    await check(support, "ops-wallets", width);
  }
  await support.setViewportSize({ width: 1280, height: 900 });
  await mine.filter({ hasText: "sweep failed" }).getByRole("link").click();
  await expect(support.getByRole("heading", { name: "Wallet", level: 1 })).toBeVisible();
});

test("a business's wallet says what is wrong, and no more", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("link", { name: "Its wallet, and its withdrawals" }).click();
  await expect(support.getByText(/None\. iswallet needs more about its owner first/)).toBeVisible();
  await expect(support.getByText("Every Friday at 17:00")).toBeVisible();
  await expect(support.getByText(/Failed 4 times\. iswallet answered 503/)).toBeVisible();
  await expect(support.getByText("₦50,000")).toBeVisible();
  await expect(support.getByTestId("ops-wallet-trouble")).toContainText("iswallet refused it (it answered 422)");
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  for (const width of [1280, 390]) {
    await support.setViewportSize({ width, height: 900 });
    await check(support, "ops-wallet", width);
  }
  await support.setViewportSize({ width: 1280, height: 900 });
  await support.getByRole("button", { name: "Ask iswallet for the number again" }).click();
  await support.getByRole("form", { name: "Ask iswallet for the number again" }).getByLabel(/^Why/).fill("Case 12");
  await support.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(support.getByText(/iswallet did not answer/).first()).toBeVisible();
  const back = support.getByRole("form", { name: "Read back further" });
  await back.getByLabel("Read back", { exact: false }).selectOption("30");
  await back.getByLabel(/^Why/).fill("Case 12");
  await back.getByRole("button", { name: "Read back with passkey" }).click();
  await expect(back.getByRole("alert")).toBeVisible();
});

// Everyone's are not stopped here, other tests pay meanwhile: the server's
// own tests do it (api/ops_holds_test.go).
test("Finance stop a business's payments out at once, and turning them back on takes a second person", async ({ browser }) => {
  await finance.goto(`${base}/ops/tenants/${shop}/wallet`);
  const box = finance.getByTestId("ops-holds");
  await box.getByRole("button", { name: "Stop payments out" }).click();
  const form = box.getByRole("form", { name: "Stop payments out" });
  await form.getByLabel(/^Why/).fill("Case 14: its owner says a stranger is in");
  for (const width of [1280, 390]) {
    await finance.setViewportSize({ width, height: 900 });
    await check(finance, "ops-hold-form", width);
  }
  await finance.setViewportSize({ width: 1280, height: 900 });
  await form.getByRole("button", { name: "Stop them with passkey" }).click();
  await expect(box.getByTestId("ops-hold")).toContainText("Payments out from Taskiem wallets stopped");

  // Support see it, and cannot put one on or take it off.
  await support.goto(`${base}/ops/wallets`);
  const all = support.getByTestId("ops-holds");
  await expect(all.getByTestId("ops-hold").filter({ hasText: name })).toBeVisible();
  await expect(all.getByRole("button")).toHaveCount(0);

  await box.getByRole("button", { name: "Turn them back on" }).click();
  await box.getByLabel(/^Why/).fill("Case 14: the owner has a new passkey");
  await box.getByRole("button", { name: "Ask a second person" }).click();
  await expect(box.getByText(/waits for a second person/)).toBeVisible();
  await finance.goto(`${base}/ops/wallets`);
  await expect(finance.getByRole("button", { name: "Stop everyone’s payments out" })).toBeVisible();
  for (const width of [1280, 390]) {
    await finance.setViewportSize({ width, height: 900 });
    await check(finance, "ops-holds", width);
  }

  const other = await enrol(browser, invite(`fin2-${stamp}@taskiem.test`, "finance"), 1280);
  // Past their first day, in which nobody approves anything.
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'fin2-${stamp}@taskiem.test'`);
  await other.goto(`${base}/ops/requests`);
  const card = other.getByTestId("ops-request").filter({ hasText: name });
  await expect(card).toContainText("Payments out from Taskiem wallets, stopped");
  await check(other, "ops-hold-request", 1280);
  await card.getByRole("button", { name: /Approve/ }).click();
  await expect(card).toHaveCount(0);
  await other.goto(`${base}/ops/tenants/${shop}/wallet`);
  await expect(other.getByTestId("ops-holds")).toContainText("Not on hold.");
  await other.getByText("Holds that ended (1)").click();
  await expect(other.getByTestId("ops-holds-past")).toContainText("the owner has a new passkey");
});
