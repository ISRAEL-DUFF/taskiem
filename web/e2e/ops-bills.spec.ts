import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Airtime and bills, and riders' pay, on the real server
// (docs/operator-console.md#airtime-and-bills): Support finds a purchase by
// its receipt and sends its token again without seeing it, and reminds a
// business of a payout that stopped.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);

let support: Page;
let shop = "";
let bought = "";

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Bisi Power ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  const buy = (category: string, biller: string, product: string, meter: string, status: string, reason: string, token: boolean) => {
    const id = sql(`INSERT INTO payments (id, tenant_id, kind, amount_kobo, purpose, bank_code, bank_name, account_sealed, last4, account_name, payee_title, status, reason, prepared_by, created_at, finished_at)
      VALUES (gen_random_uuid(), '${shop}', 'bill', 500000, 'utilities', 'x', '${biller}', '{"$pii": "x"}', '7788', 'Hidden Customer', 'Hidden payee', '${status}', ${reason ? `'${reason}'` : "NULL"}, 'x', now() - interval '2 hours', now()) RETURNING id`);
    sql(`INSERT INTO payment_bills (payment_id, tenant_id, category, biller_id, biller_name, customer_field, product_name, meter_type, token_sealed)
      VALUES ('${id}', '${shop}', '${category}', 'x', '${biller}', '${category === "electricity" ? "meter_number" : "phone"}', '${product}', ${meter ? `'${meter}'` : "NULL"}, ${token ? `'{"$pii": "x"}'` : "NULL"})`);
    return id;
  };
  bought = buy("electricity", "Ikeja Electric", "Prepaid", "prepaid", "paid", "", true);
  for (let i = 0; i < 5; i++) buy("data", "Glo", "1GB", "", "failed", "Hidden words of a biller", false);
  buy("airtime", "MTN", "", "", "failed", "There is not enough money in the wallet.", false);
  const rider = sql(`INSERT INTO riders (id, tenant_id, phone_hash, phone, name, created_by) VALUES (gen_random_uuid(), '${shop}', sha256('b${stamp}'), '{}', '{"name": "Hidden Rider"}', 'x') RETURNING id`);
  sql(`INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo, created_at) VALUES (gen_random_uuid(), '${shop}', gen_random_uuid(), '${rider}', 2, 350000, 0, 350000, now() - interval '400 days')`);
  support = await enrol(browser, invite(`amaka-${stamp}@taskiem.test`, "support"), 390);
});

test("a purchase is found by its receipt, and its token stays its buyer's", async () => {
  await support.goto(`${base}/ops`);
  await expect(support.getByRole("link", { name: /failing today/ })).toBeVisible();
  await support.getByRole("link", { name: /failing today/ }).click();
  await expect(support.getByRole("heading", { name: "Airtime and bills", level: 1 })).toBeVisible();
  const table = support.getByRole("table", { name: "Billers, over the last 7 days" });
  await expect(table.getByRole("row", { name: /Glo/ })).toContainText("Failing");
  // Other tests buy MTN data; this is the airtime no one paid for.
  await expect(table.getByRole("row", { name: /MTN/ }).filter({ hasText: "stopped by the buyer’s side" })).toHaveCount(1);
  await check(support, "bills", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "bills", 1280);
  await support.getByLabel("Number on the receipt").fill("BS-1");
  await support.getByRole("button", { name: "Find" }).click();
  await expect(support.getByText(/12 characters after Reference on its receipt/)).toBeVisible();
  await support.getByLabel("Number on the receipt").fill(bought.replaceAll("-", "").slice(0, 12).toUpperCase());
  await support.getByRole("button", { name: "Find" }).click();
  await support.getByTestId("ops-purchases").getByRole("link", { name: "Prepaid electricity, Ikeja Electric" }).click();
  await expect(support.getByRole("region", { name: "Purchase" })).toContainText("Kept for its buyer. It is not shown here.");
  await check(support, "purchase", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await support.getByRole("button", { name: "Send the token again" }).click();
  await check(support, "purchase-token", 390);
  await expect(support.getByText(/hidden|7788/i)).toHaveCount(0);
  await support.goto(`${base}/ops/tenants/${shop}/wallet`);
  await expect(support.getByRole("region", { name: "Airtime and bills" })).toContainText("Data, Glo 1GB, ₦5,000. Not delivered.");
  await check(support, "bills-of-business", 390);
});

test("a business whose rider's pay stopped is reminded, once a day", async () => {
  await support.goto(`${base}/ops`);
  await support.getByRole("link", { name: /riders’ pay has stopped/ }).click();
  await expect(support.getByRole("heading", { name: "Rider pay", level: 1 })).toBeVisible();
  const row = support.getByRole("region", { name: `Bisi Power ${stamp}` });
  await expect(row).toContainText("1 payout stopped, ₦3,500 in all.");
  await check(support, "rider-pay", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await row.getByRole("button", { name: "Remind the business" }).click();
  await row.getByRole("textbox").fill("It has been a long time");
  await check(support, "rider-pay-remind", 1280);
  await row.getByRole("button", { name: "Remind with passkey" }).click();
  await expect(row).toContainText(/Reminded/);
  await expect(row.getByRole("button", { name: "Remind the business" })).toHaveCount(0);
});
