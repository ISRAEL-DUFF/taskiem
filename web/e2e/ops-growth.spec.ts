import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// How trials, parts of Taskiem and businesses go (docs/operator-console.md#growth)
// on the real server, over figures as the hourly count saves them.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const names = ["Kemi Stores", "Danjuma Rice", "Uju Fabrics"].map((n) => `${n} ${stamp}`);
const day = (ago: number) => `(now() AT TIME ZONE 'Africa/Lagos')::date - ${ago}`;
let kept = "";
let support: Page;
let content: Page;

test.beforeAll(async ({ browser }) => {
  // What the count of this shared server had for the two days, put back after.
  kept = sql(`SELECT COALESCE(jsonb_agg(to_jsonb(p)), '[]') FROM platform_totals p WHERE day IN (${day(0)}, ${day(30)})`);
  const levels = (n: number) => `{"businesses": 90, "area.storefront": 80, "used.storefront": ${n}, "area.orders": 85, "used.orders": ${n + 9}, "area.stock": 85, "used.stock": 21, "area.money": 90, "used.money": 60, "area.links": 90, "used.links": 4, "area.schools": 6, "used.schools": 6}`;
  sql(`INSERT INTO platform_totals (day, levels, counted, missed) VALUES (${day(0)}, '${levels(40)}', 90, 0), (${day(30)}, '${levels(32)}', 80, 0)
    ON CONFLICT (day) DO UPDATE SET levels = EXCLUDED.levels, counted_at = now()`);
  sql(`INSERT INTO plans (id, name, tier, monthly_kobo, annual_kobo, updated_by) SELECT 'starter', 'Starter', 'starter', 100, 1000, 'e2e' WHERE NOT EXISTS (SELECT 1 FROM plans WHERE id = 'starter')`);
  names.forEach((n, i) => {
    const id = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${n}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`).split("\n")[0];
    sql(`INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, updated_by) VALUES ('${id}', 'starter', '${i === 0 ? "active" : "past_due"}', now(), now() + interval '9 days', 'e2e');
      INSERT INTO tenant_activity (tenant_id, active_days, last_day, used, trial_started, first_paid) VALUES ('${id}', ${40 - i * 9}, ${day(16 + i * 9)}, '{storefront,orders}', ${day(45)}, ${i === 0 ? day(30) : "NULL"})`);
  });
  support = await enrol(browser, invite(`g-sup-${stamp}@taskiem.test`, "support"), 1280);
  content = await enrol(browser, invite(`g-con-${stamp}@taskiem.test`, "content"), 390);
});
test.afterAll(() => {
  const ids = `(SELECT id FROM tenants WHERE name LIKE '% ${stamp}' AND name IN (${names.map((n) => `'${n}'`).join(", ")}))`;
  sql(`DELETE FROM tenant_activity WHERE tenant_id IN ${ids}; DELETE FROM subscriptions WHERE tenant_id IN ${ids}; DELETE FROM platform_totals WHERE day IN (${day(0)}, ${day(30)})`);
  sql(`INSERT INTO platform_totals SELECT * FROM jsonb_populate_recordset(NULL::platform_totals, '${kept.replaceAll("'", "''")}')`);
});

test("Support sees how trials go, and which businesses went quiet", async () => {
  await support.goto(`${base}/ops/growth`);
  await expect(support.getByTestId("ops-trial-month").filter({ hasText: "33% of 3 whose trial is over" })).toBeVisible();
  const shop = support.getByTestId("ops-use").filter({ hasText: "Online shop" });
  await expect(shop).toContainText("50% of 80 with it on. Up 25% from 32.");
  const quiet = support.getByTestId("ops-quiet-row").filter({ hasText: stamp });
  await expect(quiet).toHaveCount(3);
  await expect(quiet.first()).toContainText("after 40 days of use");
  await expect(quiet.first()).toContainText("Online shop, Orders");
  await check(support, "growth", 1280);
  await quiet.first().getByRole("link").click();
  await expect(support.getByRole("heading", { name: names[0], level: 1 })).toBeVisible();
});

test("Content sees how many, not which", async () => {
  await content.goto(`${base}/ops/growth`);
  await expect(content.getByText("Support sees which ones.")).toBeVisible();
  await expect(content.getByText(names[0] ?? "")).toHaveCount(0);
  await expect(content.getByRole("link", { name: /Trials ending/ })).toHaveCount(0);
  await check(content, "growth", 390);
});
