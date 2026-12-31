import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Sign-ups, why one did not work, and what a school's set-up lacks, on the
// real server (docs/operator-console.md#sign-ups, #a-school).
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);
const number = `+23481${String(Date.now()).slice(-8)}`;
const mail = `uche-${stamp}@e2e.test`;

let support: Page;
let school = "";

test.beforeAll(async ({ browser }) => {
  school = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Grace School ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO phone_codes (number, purpose, code_hash, sent_via, expires_at, sends, failures, window_start, send_failed_at) VALUES ('${number}', 'sign_in', sha256('x'), 'sms', now() + interval '9 minutes', 2, 0, now(), now())`);
  sql(`INSERT INTO school_settings (tenant_id, enabled, updated_by) VALUES ('${school}', true, 'x') ON CONFLICT (tenant_id) DO UPDATE SET enabled = true`);
  sql(`INSERT INTO school_classes (id, tenant_id, name, class_order, created_by) VALUES (gen_random_uuid(), '${school}', 'Primary 1', 1, 'x')`);
  sql(`INSERT INTO school_students (id, tenant_id, admission_number, subject_id, details, status, class_id, created_by) SELECT gen_random_uuid(), '${school}', 'H' || n, 'c' || n, '{}', 'active', (SELECT id FROM school_classes WHERE tenant_id = '${school}'), 'x' FROM generate_series(1, 3) n`);
  sql(`INSERT INTO school_student_accounts (tenant_id, student_id, channel, status, error, created_by) SELECT '${school}', id, 'bank/main', 'failed', 'http 401: hidden', 'x' FROM school_students WHERE tenant_id = '${school}'`);
  sql(`INSERT INTO school_daily_closes (id, tenant_id, day, reconciles, problems, report, ran_by) VALUES (gen_random_uuid(), '${school}', current_date - 1, false, 1, '{"unmatched": {"count": 4, "kobo": 1}}', 'x')`);
  support = await enrol(browser, invite(`tolu-${stamp}@taskiem.test`, "support"), 1280);
});

test("says why someone could not sign up", async ({ request }) => {
  const res = await request.post(`${base}/v1/signup`, { data: { tenant: "Uche Foods", email: mail, name: "Uche", password: "short" } });
  expect(res.status()).toBe(400);
  await support.goto(`${base}/ops/signups`);
  const look = support.getByLabel("Phone number or email");
  await look.fill(mail.toUpperCase());
  await support.getByRole("button", { name: "Search" }).click();
  await expect(support.getByTestId("ops-signup")).toContainText("The website, by email: a password that is too short");
  await expect(support.getByRole("table", { name: "Sign-ups by each way in" })).toContainText("The website, by email");
  await check(support, "signups", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await look.fill(number);
  await support.getByRole("button", { name: "Search" }).click();
  await expect(support.getByTestId("ops-signup")).toContainText("A code by SMS: It could not be sent.");
  await check(support, "signups", 390);
});

test("says what a school’s set-up lacks", async () => {
  await support.goto(`${base}/ops/tenants/${school}`);
  await support.getByRole("link", { name: "What is missing, and its payments" }).click();
  const setup = support.getByTestId("ops-school-setup");
  await expect(setup).toContainText("Missing: No term is current");
  await expect(setup).toContainText("Done: 1 class");
  await expect(support.getByRole("region", { name: "School payments" })).toContainText("4 payments on no invoice");
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  await check(support, "school", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "school", 1280);
});
