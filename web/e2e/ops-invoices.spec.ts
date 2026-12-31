import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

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
  sql(`DELETE FROM billing_month_closings`);
  for (const id of Object.values(ids)) {
    sql(`DELETE FROM billing_notices WHERE tenant_id = '${id}'`);
    sql(`DELETE FROM billing_credits WHERE tenant_id = '${id}'`);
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
  await allNeeds(fin);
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
  await fin.getByRole("checkbox", { name: /120 more WhatsApp messages/ }).uncheck();
  await check(fin, "invoice-cancel", 390);
  await fin.getByRole("combobox", { name: "What follows" }).selectOption("");
  await fin.getByRole("button", { name: "Cancel it with passkey" }).click();
  await expect(fin.getByText("Cancelled. Its plan has ended.")).toBeVisible();
  expect(sent).toMatchObject({ end: true, reason: "They closed the shop" });
  expect(sent.plan).toBeUndefined();
});

test("some of a paid invoice is given back, as credit or as money", async () => {
  const id = sql(`SELECT id FROM invoices WHERE number = '${numbers.paid}'`);
  sql(`INSERT INTO billing_credits (id, tenant_id, invoice_id, way, number, line, description, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, bill_to, reason, asked_by, approved_by, issued_at)
    SELECT gen_random_uuid(), tenant_id, id, 'note', 'TKM-CN-2026-9${stamp.replace(/\D/g, "").padEnd(5, "0").slice(0, 5)}', 0, 'Part of: Starter plan, 1 month', 200000, 750, 15000, 215000, bill_to, 'Two days without service', 'sup@taskiem.test', 'operator:fin@taskiem.test', now() FROM invoices WHERE id = '${id}'`);
  for (const page of [sup, fin, wide])
    await page.route(`**/v1/ops/invoices/${id}`, async (route) => {
      const r = await route.fetch();
      const d = (await r.json()) as { given: object };
      await route.fulfill({ response: r, json: { ...d, billing: true, given: { ...d.given, left_kobo: 1300000, lines: [1300000] } } });
    });
  let sent: Record<string, unknown> = {};
  await fin.route(`**/v1/ops/invoices/${id}/credit`, async (route) => {
    sent = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ json: { id } });
  });
  await fin.goto(`${base}/ops/invoices/${id}`);
  await expect(fin.getByTestId("ops-credit")).toContainText("₦2,150 as money, ₦150 of it VAT");
  const pdf = await fin.request.get(base + ((await fin.getByRole("link", { name: /^Open TKM-CN/ }).getAttribute("href")) ?? ""));
  expect(pdf.headers()["content-type"]).toBe("application/pdf");
  await fin.getByRole("button", { name: "Give some of it back" }).click();
  await fin.getByRole("combobox", { name: "For what" }).selectOption({ label: "Starter plan, 1 month" });
  await expect(fin.getByLabel("Amount in naira, before VAT")).toHaveValue("13000.00");
  await fin.getByLabel("Amount in naira, before VAT").fill("1000");
  await fin.getByLabel(/^Why/).fill("A day without service");
  await check(fin, "invoice-give", 390);
  await fin.getByRole("button", { name: "Give it with passkey" }).click();
  await expect(fin.getByRole("status").filter({ hasText: "It has the credit." }).first()).toBeVisible();
  expect(sent).toMatchObject({ line: 0, subtotal_kobo: 100000 });

  // Support may ask for money only.
  await sup.goto(`${base}/ops/invoices/${id}`);
  await sup.getByRole("button", { name: "Give some of it back" }).click();
  await expect(sup.getByRole("combobox", { name: "How" }).getByRole("option", { name: /^Credit/ })).toHaveCount(0);
  await wide.goto(`${base}/ops/invoices/${id}`);
  await wide.getByRole("button", { name: "Give some of it back" }).click();
  await wide.getByRole("combobox", { name: "How" }).selectOption("company");
  await wide.getByLabel("Amount in naira, before VAT").fill("1000");
  await expect(wide.getByText("₦1,075 goes back")).toBeVisible();
  await check(wide, "invoice-give", 1280);
  await wide.goto(`${base}/ops/invoices?state=credited`);
  await expect(wide.getByTestId("ops-invoice-row").filter({ hasText: numbers.paid })).toBeVisible();
});

test("Support sees the emails about plans, and what a reminder would say", async () => {
  sql(`INSERT INTO billing_notices (tenant_id, kind, ref, subject, sent_n, sent_at) VALUES
    ('${ids.owes}', 'past_due', '${numbers.owed}/0', 'Taskiem: payment due for invoice ${numbers.owed}', 2, now() - interval '3 days'),
    ('${ids.trial}', 'staff_change', 'e2e-${stamp}', 'Your trial is longer', 0, now() - interval '1 day')`);
  await sup.goto(`${base}/ops/billing-emails`);
  const rows = sup.getByTestId("ops-billing-email");
  await expect(rows.filter({ hasText: names.owes })).toContainText("2 addresses");
  await check(sup, "plan-emails", 390);
  await sup.getByRole("button", { name: "Reached nobody" }).click();
  await expect(rows.filter({ hasText: names.trial })).toContainText("Nobody");
  await expect(rows.filter({ hasText: names.owes })).toHaveCount(0);

  await wide.route(`**/v1/ops/tenants/${ids.owes}/reminder`, (route) =>
    route.fulfill({ json: { name: names.owes, reminder: { subject: `Reminder: invoice ${numbers.owed} is not paid`, body: `Invoice ${numbers.owed} for ₦49,794.00 is not paid yet. Pay it on the Billing page by 2 January 2027 to keep everything working.` } } }),
  );
  await wide.goto(`${base}/ops/tenants/${ids.owes}`);
  await wide.getByRole("link", { name: "Emails about its plan, and reminding it" }).click();
  await expect(wide.getByTestId("ops-reminder")).toContainText("is not paid yet");
  await expect(wide.getByTestId("ops-billing-email")).toHaveCount(1);
  await wide.getByRole("button", { name: "Send this reminder" }).click();
  await check(wide, "plan-reminder", 1280);
  // The test's server does not charge for plans, so it has nothing to say.
  await sup.goto(`${base}/ops/billing-emails?tenant=${ids.owes}`);
  await expect(sup.getByTestId("ops-reminder")).toContainText("nothing to remind it of");
});

test("Finance checks last month, takes it to the accountant, and closes it", async () => {
  // Of two months ago, in Lagos, where nothing else of these tests is.
  const day = (d: number) => `((date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') - interval '2 months' + interval '${d} days') AT TIME ZONE 'Africa/Lagos')`;
  const line = `[{"kind":"plan","description":"Starter plan, 1 month","quantity":1,"unit_kobo":1300000,"amount_kobo":1300000}]`;
  const later = [n(5), n(6)];
  const row = (k: number, status: string, paid: string) =>
    `(gen_random_uuid(), '${later[k - 5]}', '${ids.pays}', 'renewal', 'e2e_small', 'monthly', now(), now(), '{}', '${line}', 1300000, 750, 97500, 1397500, '${status}', ${day(k)}, ${day(k + 7)}, ${paid})`;
  sql(`INSERT INTO invoices (id, number, tenant_id, kind, plan_id, billing_interval, period_start, period_end, bill_to, lines, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at) VALUES ${row(5, "paid", day(6))}, ${row(6, "open", "NULL")}`);
  sql(`INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, channel, created_by, created_at, verified_at)
    SELECT gen_random_uuid(), tenant_id, id, 'paystack', 'tkm-e2e-m-${stamp}', 'checkout', total_kobo, 'success', 'card', 'e2e', paid_at, paid_at FROM invoices WHERE number = '${later[0]}'`);
  await fin.goto(`${base}/ops/home`);
  await allNeeds(fin);
  await fin.getByRole("link", { name: /to check and close/ }).click();
  await expect(fin.getByRole("heading", { name: "Month end and VAT", level: 1 })).toBeVisible();
  await expect(fin.getByTestId("ops-month-status")).toContainText("Not closed");
  await fin.getByTestId("ops-month-open").getByRole("link").first().click();
  await expect(fin.getByTestId("ops-month-issued")).toContainText("₦1,950");
  await expect(fin.getByTestId("ops-month-paid")).toContainText("₦975");
  await expect(fin.getByTestId("ops-month-taking").first()).toContainText("Paystack");
  await check(fin, "month-end", 390);
  const file = await fin.request.get(base + ((await fin.getByRole("link", { name: "Invoices and VAT", exact: true }).getAttribute("href")) ?? ""));
  expect(file.headers()["content-type"]).toContain("text/csv");
  expect(await file.text()).toContain(later[1]);
  await fin.getByRole("button", { name: "Close this month" }).click();
  await fin.getByLabel(/^What you checked/).fill("Agrees with Paystack");
  await fin.getByRole("button", { name: "Close it with passkey" }).click();
  await expect(fin.getByTestId("ops-month-status")).toContainText("“Agrees with Paystack”");

  // A figure that changed after is said.
  sql(`UPDATE invoices SET status = 'paid', paid_at = ${day(9)}, paid_reference = 'x' WHERE number = '${later[1]}'`);
  await wide.goto(fin.url());
  await expect(wide.getByTestId("ops-month-status")).toContainText("Changed since");
  await expect(wide.getByTestId("ops-month-closing")).toContainText("Agrees with Paystack");
  await wide.getByRole("button", { name: "Close it again" }).click();
  await check(wide, "month-end", 1280);
  // Support sees invoices, and does not close months.
  await sup.goto(`${base}/ops/months`);
  await expect(sup.getByRole("heading", { name: "Not in your role" })).toBeVisible();
});
