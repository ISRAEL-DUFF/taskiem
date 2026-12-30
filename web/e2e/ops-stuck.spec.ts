import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Stuck work and Connected services (docs/operator-console.md#stuck-work) on
// the real server, from rows put in: real ones take hours to be late.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shop = `Bola Stores ${stamp}`;
let eng: Page;
let wide: Page;
let sup: Page;
let id = "";

test.beforeAll(async ({ browser }) => {
  id = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shop}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO link_mirrors_due (tenant_id, invoice_id, due_at, tries, last_error, failing_since) VALUES ('${id}', gen_random_uuid(), now() + interval '50 minutes', 7, 'links: http 503 from the invoice of Ada', now() - interval '3 hours')`);
  sql(`INSERT INTO form_file_deletions (tenant_id, storage_key, queued_at, claimed_until) VALUES ('${id}', 'forms/${stamp}/a.jpg', now() - interval '3 days', now() + interval '1 hour')`);
  sql(`INSERT INTO inbox_drops (tenant_id, kind) VALUES ('${id}', 'orders')`);
  sql(`INSERT INTO connector_calls (connector, at, ok, refused, failed, failed_for, fault, last_ok, last_failed) VALUES
      ('paystack', date_bin('10 minutes', now(), 'epoch'), 2, 1, 9, '{1,2,3}', 'http 503', now() - interval '10 minutes', now()), ('gmail', date_bin('10 minutes', now(), 'epoch'), 41, 2, 0, '{}', NULL, now(), NULL)
    ON CONFLICT (connector, at) DO UPDATE SET ok = EXCLUDED.ok, refused = EXCLUDED.refused, failed = EXCLUDED.failed, failed_for = EXCLUDED.failed_for, fault = EXCLUDED.fault`);
  sql(`INSERT INTO platform_keys (name, ok_at, ends_at) VALUES ('data_tables', now(), now() + interval '20 days') ON CONFLICT (name) DO UPDATE SET ends_at = EXCLUDED.ends_at, fails = 0, error = NULL, bad_since = NULL`);
  eng = await enrol(browser, invite(`s-eng-${stamp}@taskiem.test`, "engineer"), 390);
  wide = await enrol(browser, invite(`s-two-${stamp}@taskiem.test`, "engineer"), 1280);
  sup = await enrol(browser, invite(`s-sup-${stamp}@taskiem.test`, "support"), 390);
});

test.afterAll(() => {
  for (const t of ["link_mirrors_due", "form_file_deletions", "inbox_drops"]) sql(`DELETE FROM ${t} WHERE tenant_id = '${id}'`);
  sql(`DELETE FROM connector_calls WHERE connector IN ('paystack', 'gmail')`);
  sql(`DELETE FROM platform_keys WHERE name = 'data_tables'`);
});

test("an Engineer sees what waits, and has it tried again", async () => {
  await eng.goto(`${base}/ops/home`);
  await allNeeds(eng);
  await eng.getByRole("link", { name: /waited too long/ }).click();
  const bills = eng.getByTestId("ops-stuck-bill_copies").getByTestId("ops-stuck-business").filter({ hasText: shop });
  await expect(bills).toBeVisible();
  await expect(eng.getByText("invoice of Ada")).toHaveCount(0);
  await expect(eng.getByTestId("ops-stuck-unread").getByRole("button")).toHaveCount(0);
  await check(eng, "stuck", 390);
  await wide.goto(`${base}/ops/stuck`);
  await expect(wide.getByTestId("ops-stuck-form_files")).toContainText(shop);
  await check(wide, "stuck", 1280);

  await sup.goto(`${base}/ops/stuck`);
  await expect(sup.getByTestId("ops-stuck-bill_copies")).toContainText(shop);
  await expect(sup.getByRole("button", { name: "Try again now" })).toHaveCount(0);

  await bills.getByRole("button", { name: "Try again now" }).click();
  await bills.getByLabel(/^Why/).fill("The other side is put right");
  await check(eng, "stuck-again", 390);
  await bills.getByRole("button", { name: "Do it with passkey" }).click();
  // An invoice that is not there any more is taken off the list.
  await expect.poll(() => sql(`SELECT count(*) FROM link_mirrors_due WHERE tenant_id = '${id}' AND due_at > now() + interval '40 minutes'`), { timeout: 20_000 }).toBe("0");
});

test("connected services and our own keys", async () => {
  await wide.goto(`${base}/ops/services`);
  await expect(wide.getByTestId("ops-service-trouble").filter({ hasText: "Paystack" })).toContainText("for 3 businesses: it answered with error 503");
  await expect(wide.getByTestId("ops-server-key").filter({ hasText: "Xenibase" })).toContainText("Ends soon");
  await check(wide, "services", 1280);
  await eng.goto(`${base}/ops/services`);
  await expect(eng.getByRole("row", { name: /Gmail/ })).toContainText("41");
  await check(eng, "services", 390);
  await wide.goto(`${base}/ops/voice`);
  await expect(wide.getByTestId("ops-voice-now")).toContainText("Languages on");
  await check(wide, "voice-now", 1280);
});
