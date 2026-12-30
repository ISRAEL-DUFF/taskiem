// The daily check of Taskiem's records (docs/operator-console.md#records-check):
// Finance sees what does not agree, and the day's alarm leads there.

import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

test.describe.configure({ mode: "serial" });
test.use({ bypassCSP: true });

const stamp = Date.now().toString(36);
const business = `Bisi Stores ${stamp}`;
let finance: Page;
let support: Page;

test.beforeAll(async ({ browser }) => {
  finance = await enrol(browser, invite(`fin-${stamp}@taskiem.test`, "finance"), 390);
  support = await enrol(browser, invite(`sup-${stamp}@taskiem.test`, "support"), 1280);
  sql(`WITH t AS (INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${business}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id)
    INSERT INTO money_checks (day, source, tenant_id, wallet_id, state, looks, next_at, sums, found, kobo, checked_at)
    SELECT current_date - 1, 'iswallet', id, 'w_1', 'differs', 2, NULL, '{"their_in":3,"their_in_kobo":1250000,"our_in":2,"our_in_kobo":750000,"their_out":1,"their_out_kobo":200000,"our_out":1,"our_out_kobo":200000}',
      jsonb_build_array(jsonb_build_object('what', 'not_here', 'in', true, 'kobo', 500000, 'at', now() - interval '1 day', 'ref', '000013261227101500000123456789')), 500000, now() FROM t`);
  sql(`INSERT INTO money_checks (day, source, state, looks, next_at, fault, checked_at) VALUES
    (current_date - 1, 'paystack', 'failed', 3, now() + interval '1 hour', 'down', now())`);
  sql(`INSERT INTO money_checks (day, source, state, looks, next_at, sums, checked_at) VALUES
    (current_date - 2, 'paystack', 'agrees', 1, NULL, '{"their_in":4,"their_in_kobo":6000000,"our_in":4,"our_in_kobo":6000000}', now())`);
  sql(`INSERT INTO money_alarms (kind, ref, amount_kobo, detail) VALUES ('records_differ', 'iswallet:${stamp}', 500000, jsonb_build_object('day', (current_date - 1)::text, 'source', 'iswallet', 'differ', '1'))`);
});

test("the day's alarm leads to what does not agree", async () => {
  await finance.goto(`${base}/ops/money`);
  const alarm = finance.getByTestId("ops-money-alarm").filter({ hasText: "A day of records does not agree" }).filter({ hasText: stamp });
  await expect(alarm).toContainText("₦5,000");
  await expect(alarm.getByRole("button", { name: /Look it up/ })).toHaveCount(0);
  await alarm.getByRole("link", { name: "Open Records check" }).click();
  await expect(finance.getByRole("heading", { name: "Records check", level: 1 })).toBeVisible();
  const wrong = finance.getByTestId("ops-records-wrong").filter({ hasText: business });
  await expect(wrong).toContainText("₦5,000 in, which iswallet has and Taskiem does not.");
  await expect(wrong).toContainText("missed payments back first");
  await expect(finance.getByTestId("ops-records-wrong").filter({ hasText: "Plans paid through Paystack" })).toContainText("Paystack did not answer.");
  await expect(finance.getByRole("table", { name: "Days checked" })).toContainText("Agrees");
  await check(finance, "records", 390);
  await finance.setViewportSize({ width: 1280, height: 900 });
  await check(finance, "records", 1280);
});

test("looking again asks for the passkey and says how it stands", async () => {
  const wrong = finance.getByTestId("ops-records-wrong").filter({ hasText: business });
  await wrong.getByRole("button", { name: "Look again with passkey" }).click();
  await expect(finance.getByText("It could not be looked at.").first()).toBeVisible(); // no iswallet here
});

test("Support has no Records check", async () => {
  await support.goto(`${base}/ops`);
  await expect(support.getByRole("link", { name: "Wallets", exact: true, includeHidden: true })).toBeAttached();
  await expect(support.getByRole("link", { name: "Records check", includeHidden: true })).toHaveCount(0);
});
