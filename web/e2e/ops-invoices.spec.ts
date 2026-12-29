import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Who pays Taskiem, and its invoices (docs/operator-console.md#who-pays). The
// test's server does not charge for plans, so cancelling, which it refuses
// then, is answered here; api/ops_invoices_test.go does it for real.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const names = { owes: `Bola Stores ${stamp}`, pays: `Chidi Foods ${stamp}`, trial: `Dayo Prints ${stamp}` };
const n = (k: number) => `TKM-2026-9${String(Date.now()).slice(-4)}${k}`;
const numbers = { owed: n(1), paid: n(2), begun: n(3) };
let fin: Page;
let wide: Page;
let sup: Page;
const ids: Record<string, string> = {};
const clean = () => {
  sql(`DELETE FROM invoice_issuer`);
  for (const id of Object.values(ids)) {
    sql(`DELETE FROM billing_payments WHERE tenant_id = '${id}'`);
    sql(`SET session_replication_role = replica; DELETE FROM invoices WHERE tenant_id = '${id}'`); // never deleted, but here
    sql(`DELETE FROM subscriptions WHERE tenant_id = '${id}'`);
  }
};

test.beforeAll(async ({ browser }) => {
  clean();
  sql(`INSERT INTO plans (id, name, tier, monthly_kobo, annual_kobo, active, updated_by) VALUES ('e2e_shop', 'Growth', 'shop', 4500000, 45000000, false, 'e2e'), ('e2e_small', 'Starter', 'shop', 1500000, 15000000, false, 'e2e') ON CONFLICT DO NOTHING`);
  for (const [k, name] of Object.entries(names)) ids[k] = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${name}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO subscriptions (tenant_id, plan_id, status, period_start, period_end, trial_end, past_due_since, updated_by) VALUES
    ('${ids.owes}', 'e2e_shop', 'past_due', now() - interval '3 days', now() + interval '27 days', NULL, now() - interval '3 days', 'e2e'),
    ('${ids.pays}', 'e2e_small', 'active', now() - interval '9 days', now() + interval '21 days', NULL, NULL, 'e2e'),
    ('${ids.trial}', 'e2e_shop', 'trial', now(), now() + interval '9 days', now() + interval '9 days', NULL, 'e2e')`);
  const line = (d: string, k: number) => `[{"kind":"plan","description":"${d}","quantity":1,"unit_kobo":${k},"amount_kobo":${k}}]`;
  const extra = `[{"kind":"plan","description":"Growth plan, 1 month","quantity":1,"unit_kobo":4500000,"amount_kobo":4500000},{"kind":"whatsapp_overage","description":"120 more WhatsApp messages than the plan has","quantity":120,"unit_kobo":1100,"amount_kobo":132000}]`;
  sql(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, period_start, period_end, bill_to, lines, meta, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at) VALUES
    (gen_random_uuid(), '${ids.owes}', '${numbers.owed}', 'renewal', 'e2e_shop', 'monthly', now() - interval '3 days', now() + interval '27 days', '{"name":"${names.owes}","email":"bola@shop.test"}', '${extra}', '{}', 4632000, 750, 347400, 4979400, 'open', now() - interval '3 days', now() + interval '4 days', NULL),
    (gen_random_uuid(), '${ids.pays}', '${numbers.paid}', 'subscription', 'e2e_small', 'monthly', now() - interval '9 days', now() + interval '21 days', '{"name":"${names.pays}"}', '${line("Starter plan, 1 month", 1500000)}', '{"credit_left_kobo":0}', 1500000, 750, 112500, 1612500, 'paid', now() - interval '9 days', now() - interval '2 days', now() - interval '9 days'),
    (gen_random_uuid(), '${ids.trial}', '${numbers.begun}', 'subscription', 'e2e_small', 'monthly', now(), now() + interval '30 days', '{"name":"${names.trial}"}', '${line("Starter plan, 1 month", 1500000)}', '{"credit_left_kobo":0}', 1500000, 750, 112500, 1612500, 'open', now(), now() + interval '7 days', NULL)`);
  sql(`INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, failure, created_by, verified_at)
    SELECT gen_random_uuid(), tenant_id, id, 'paystack', 'tkm-' || tenant_id || '-1', 'authorization', total_kobo, 'failed', 'Insufficient funds', 'billing', now() - interval '3 days' FROM invoices WHERE number = '${numbers.owed}'`);
  fin = await enrol(browser, invite(`i-fin-${stamp}@taskiem.test`, "finance"), 390);
  wide = await enrol(browser, invite(`i-two-${stamp}@taskiem.test`, "finance"), 1280);
  sup = await enrol(browser, invite(`i-sup-${stamp}@taskiem.test`, "support"), 390);
});
test.afterAll(clean);

test("Finance sees who has not paid, from Home to the invoice", async () => {
  await fin.goto(`${base}/ops/home`);
  await fin.getByRole("link", { name: /not paid for/ }).click();
  await expect(fin.getByRole("heading", { name: "Who pays Taskiem", level: 1 })).toBeVisible();
  const row = fin.getByTestId("ops-plan-row").filter({ hasText: names.owes });
  await expect(row).toContainText("Not paid");
  await expect(row).toContainText("customers’ orders stop");
  await expect(fin.getByTestId("ops-plan-row").filter({ hasText: names.pays })).toHaveCount(0);
  await check(fin, "who-pays-unpaid", 390);
  await wide.goto(`${base}/ops/subscriptions`);
  await expect(wide.getByTestId("ops-paying")).toContainText("before VAT");
  await expect(wide.getByTestId("ops-plan-row").filter({ hasText: names.pays })).toContainText("Pays again");
  await check(wide, "who-pays", 1280);

  await row.getByRole("link", { name: "₦49,794" }).click();
  await expect(fin.getByRole("heading", { name: `${numbers.owed} Owed` })).toBeVisible();
  await expect(fin.getByTestId("ops-invoice-payment")).toContainText("Failed, by its saved card at Paystack");
  await check(fin, "invoice", 390);
  const pdf = await fin.request.get(base + ((await fin.getByRole("link", { name: "Open as a PDF" }).getAttribute("href")) ?? ""));
  expect(pdf.headers()["content-type"]).toBe("application/pdf");
});

test("invoices are found by state, month and number, and Finance says who they are from", async () => {
  await wide.goto(`${base}/ops/invoices`);
  const rows = wide.getByTestId("ops-invoice-row");
  await expect(rows.filter({ hasText: numbers.begun })).toContainText("Not finished");
  await wide.getByRole("button", { name: "Owed", exact: true }).click();
  await expect(rows.filter({ hasText: numbers.owed })).toBeVisible();
  await expect(rows.filter({ hasText: numbers.begun })).toHaveCount(0);
  await wide.getByRole("button", { name: "All", exact: true }).click();
  await wide.getByRole("combobox", { name: "Issued in" }).selectOption({ index: 5 });
  await expect(wide.getByText("None.", { exact: true })).toBeVisible();
  await wide.getByLabel("Invoice number").fill(numbers.paid.toLowerCase());
  await wide.getByRole("button", { name: "Find", exact: true }).click();
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("₦16,125");
  await wide.getByRole("button", { name: "Show all" }).click();
  await expect(rows.filter({ hasText: numbers.begun })).toBeVisible();

  const from = wide.getByTestId("ops-issuer");
  await expect(from).toContainText("Nobody has given");
  await from.getByRole("button", { name: "Give them" }).click();
  await from.getByLabel("Registered name").fill("Taskiem Technologies Limited");
  await from.getByLabel("Address").fill("1 Marina Road\nLagos");
  await from.getByLabel("Tax number").fill("?");
  await from.getByLabel("Why").fill("From the certificate");
  await from.getByRole("button", { name: "Save with passkey" }).click();
  await expect(from.getByRole("alert")).toContainText("tax number");
  await check(wide, "invoices-from", 1280);
  await from.getByLabel("Tax number").fill("12345678-0001");
  await from.getByRole("button", { name: "Save with passkey" }).click();
  await expect(from).toContainText("Tax number 12345678-0001");
  await check(wide, "invoices", 1280);
  await sup.goto(`${base}/ops/invoices`);
  await expect(sup.getByTestId("ops-issuer")).toContainText("Taskiem Technologies Limited");
  await expect(sup.getByRole("button", { name: "Change it" })).toHaveCount(0);
  await check(sup, "invoices", 390);
});

test("cancelling one that is owed says what follows", async () => {
  const id = sql(`SELECT id FROM invoices WHERE number = '${numbers.owed}'`);
  const charging = async (page: Page) =>
    page.route(`**/v1/ops/invoices/${id}`, async (route) => {
      const r = await route.fetch();
      await route.fulfill({ response: r, json: { ...(await r.json()), billing: true } });
    });
  await charging(sup);
  await sup.goto(`${base}/ops/invoices/${id}`);
  await expect(sup.getByRole("button", { name: "Email it again" })).toBeVisible();
  await expect(sup.getByRole("button", { name: "Cancel this invoice" })).toHaveCount(0);

  await charging(fin);
  let sent: Record<string, unknown> = {};
  await fin.route(`**/v1/ops/invoices/${id}/cancel`, async (route) => {
    sent = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ json: { id } });
  });
  await fin.goto(`${base}/ops/invoices/${id}`);
  await fin.getByRole("button", { name: "Cancel this invoice" }).click();
  await expect(fin.getByRole("combobox", { name: "What follows" })).toContainText("A new invoice for Growth, ₦45,000 before VAT");
  await fin.getByLabel(/^Why/).fill("They closed the shop");
  await check(fin, "invoice-cancel", 390);
  await fin.getByRole("combobox", { name: "What follows" }).selectOption("");
  await fin.getByRole("button", { name: "Cancel it with passkey" }).click();
  await expect(fin.getByText("Cancelled. Its plan has ended.")).toBeVisible();
  expect(sent).toMatchObject({ end: true, reason: "They closed the shop" });
  expect(sent.plan).toBeUndefined();
});
