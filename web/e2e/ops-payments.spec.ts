import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Businesses' payments to Taskiem, and sending one back
// (docs/operator-console.md#payments-to-taskiem). The test's server has no
// payment company, so what goes back here goes by hand; a refund it makes
// itself is in api/ops_refunds_test.go and engine/billing/refund_test.go.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const name = `Efe Stores ${stamp}`;
const number = `TKM-2026-8${String(Date.now()).slice(-5)}`;
let id = "";
let twice = "";
let sup: Page;
let fin: Page;
const ref = (k: string) => `tkm-${id}-${k}${stamp}`;
const clean = () => {
  if (!id) return;
  sql(`DELETE FROM money_alarms WHERE tenant_id = '${id}'`);
  sql(`DELETE FROM billing_refunds WHERE tenant_id = '${id}'`);
  sql(`DELETE FROM billing_payments WHERE tenant_id = '${id}'`);
  sql(`SET session_replication_role = replica; DELETE FROM invoices WHERE tenant_id = '${id}'`); // never deleted, but here
};

test.beforeAll(async ({ browser }) => {
  sql(`INSERT INTO plans (id, name, tier, monthly_kobo, annual_kobo, active, updated_by) VALUES ('e2e_small', 'Starter', 'shop', 1500000, 15000000, false, 'e2e') ON CONFLICT DO NOTHING`);
  id = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${name}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, period_start, period_end, bill_to, lines, meta, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at, paid_reference) VALUES
    (gen_random_uuid(), '${id}', '${number}', 'subscription', 'e2e_small', 'monthly', now(), now() + interval '30 days', '{"name":"${name}"}', '[{"kind":"plan","description":"Starter plan, 1 month","quantity":1,"unit_kobo":1500000,"amount_kobo":1500000}]', '{}', 1500000, 750, 112500, 1612500, 'paid', now(), now() + interval '7 days', now(), '${ref("a")}')`);
  const pay = (k: string, status: string, paid: string) =>
    sql(`INSERT INTO billing_payments (id, tenant_id, invoice_id, provider, reference, method, amount_kobo, status, channel, paid_kobo, created_by, verified_at)
      SELECT gen_random_uuid(), tenant_id, id, 'paystack', '${ref(k)}', 'checkout', total_kobo, '${status}', 'bank_transfer', ${paid}, 'e2e', now() FROM invoices WHERE number = '${number}' RETURNING id`);
  pay("a", "success", "NULL");
  twice = pay("b", "success", "NULL");
  pay("c", "mismatch", "1000000");
  sql(`INSERT INTO money_alarms (id, kind, ref, tenant_id, amount_kobo, detail) VALUES (gen_random_uuid(), 'charged_twice', '${ref("b")}', '${id}', 1612500, '{"why": "already_paid", "invoice": "${number}", "paid_reference": "${ref("a")}"}')`);
  sup = await enrol(browser, invite(`p-sup-${stamp}@taskiem.test`, "support"), 390);
  fin = await enrol(browser, invite(`p-fin-${stamp}@taskiem.test`, "finance"), 1280);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'p-fin-${stamp}@taskiem.test'`);
});
test.afterAll(clean);

test("Support finds a payment taken twice and asks for it to go back", async () => {
  await sup.goto(`${base}/ops/home`);
  await allNeeds(sup);
  await sup.getByRole("link", { name: /payments? to Taskiem (is|are) to be sent back/ }).click();
  await expect(sup.getByRole("heading", { name: "Payments to Taskiem", level: 1 })).toBeVisible();
  const rows = sup.getByTestId("ops-payment-row").filter({ hasText: name });
  await expect(rows).toHaveCount(2);
  await check(sup, "payments", 390);
  await sup.getByLabel("Payment reference").fill(ref("b"));
  await sup.getByRole("button", { name: "Find", exact: true }).click();
  await expect(rows).toHaveCount(1);
  await rows.getByRole("link", { name }).click();
  await expect(sup.getByText("₦16,125 is to be sent back.")).toBeVisible();
  await sup.getByRole("button", { name: "Send it back" }).click();
  await expect(sup.getByText(/^Taskiem cannot send it by itself/)).toBeVisible();
  await sup.getByLabel(/^Amount in naira/).fill("16,125.01");
  await sup.getByLabel(/^Why/).fill("Paid twice; GTBank transfer 88121");
  await expect(sup.getByRole("button", { name: "Ask with passkey" })).toBeDisabled();
  await sup.getByLabel(/^Amount in naira/).fill("16,125");
  await check(sup, "payment-send-back", 390);
  await sup.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(sup.getByRole("status").filter({ hasText: "Asked. Someone in Finance" }).first()).toBeVisible();
  await expect(sup.getByText("Sending it back waits in Requests.")).toBeVisible();
});

test("Finance reaches it from the alarm, approves it, and the alarm closes", async () => {
  await fin.goto(`${base}/ops/money`);
  const alarm = fin.getByTestId("ops-money-alarm").filter({ hasText: number });
  await expect(alarm).toBeVisible();
  await check(fin, "payment-alarm", 1280);
  await alarm.getByRole("link", { name: "Open the payment" }).click();
  await expect(fin.getByTestId("ops-payment-row")).toHaveCount(1);
  await fin.goto(`${base}/ops/requests`);
  const asked = fin.getByTestId("ops-request").filter({ hasText: name });
  await expect(asked).toContainText(`What it paid for invoice ${number}`);
  await expect(asked).toContainText("₦16,125");
  await check(fin, "payment-request", 1280);
  await asked.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(asked).toHaveCount(0);
  await fin.goto(`${base}/ops/payments/${twice}`);
  await expect(fin.getByTestId("ops-refund")).toContainText("Sent by hand.");
  await expect(fin.getByRole("button", { name: "Send it back" })).toHaveCount(0);
  await check(fin, "payment-sent-back", 1280);
  await fin.goto(`${base}/ops/payments?state=`);
  await expect(fin.getByTestId("ops-payment-row").filter({ hasText: name })).toHaveCount(3);
  await check(fin, "payments", 1280);
  await fin.goto(`${base}/ops/money`);
  await expect(fin.getByRole("heading", { name: "Money alarms", level: 1 })).toBeVisible();
  await expect(alarm).toHaveCount(0);
});

test("a refund nobody can find is for a person to say", async () => {
  const lost = sql(`INSERT INTO billing_refunds (id, tenant_id, payment_id, amount_kobo, way, state, reason, asked_by, approved_by, begun_at)
    SELECT gen_random_uuid(), tenant_id, id, 1000000, 'provider', 'unknown', 'A wrong amount', 'ada@taskiem.test', 'operator:uche@taskiem.test', now() FROM billing_payments WHERE reference = '${ref("c")}' RETURNING payment_id`);
  await fin.goto(`${base}/ops/payments/${lost}`);
  const refund = fin.getByTestId("ops-refund");
  await expect(refund).toContainText("Not found");
  await check(fin, "payment-not-found", 1280);
  await refund.getByRole("button", { name: "It did not go" }).click();
  await refund.getByLabel(/^Why/).fill("Not on Paystack’s dashboard");
  await refund.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(refund).toContainText("Did not go");
  await expect(fin.getByText("₦10,000 is to be sent back.")).toBeVisible();
});
