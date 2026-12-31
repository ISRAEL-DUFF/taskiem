import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Finding an order and the refunds businesses owe, on the real server
// (docs/operator-console.md#find-an-order): Support says why an order was
// not sent from one page, and reminds a business of a refund.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);
const tail = stamp.slice(-6).toUpperCase();

let support: Page;
let shop = "";

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Bisi Shoes ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  const order = (ref: string, status: string, paid: number) =>
    sql(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, paid_kobo, paid_at, payment, fulfilment, decided_at)
      VALUES (gen_random_uuid(), '${shop}', 'chat', '${ref}', sha256('${ref}'), '${status}', '{"name": "Hidden Buyer"}', '${ref}', 1250000, ${paid}, now(), 'at_order', 'delivery', now()) RETURNING id`);
  const id = order(`BS-${tail}`, "accepted", 0);
  const rider = sql(`INSERT INTO riders (id, tenant_id, phone_hash, phone, name, created_by) VALUES (gen_random_uuid(), '${shop}', sha256('${stamp}'), '{}', '{"name": "Hidden Rider"}', 'x') RETURNING id`);
  sql(`INSERT INTO deliveries (id, tenant_id, order_id, rider_id, status, offered_by, expires_at, offered_at, accepted_at, failed_at, finished_at, failed_reason)
    VALUES (gen_random_uuid(), '${shop}', '${id}', '${rider}', 'failed', 'x', now() - interval '3 hours', now() - interval '3 hours', now() - interval '2 hours', now() - interval '1 hour', now() - interval '1 hour', 'not_home')`);
  sql(`INSERT INTO platform_messages (id, tenant_id, channel, purpose, dedup_key, sender_name, status, attempts, last_error, subject_id, created_at, finished_at)
    VALUES (gen_random_uuid(), '${shop}', 'sms', 'confirmation', '${stamp}', 'Bisi', 'dead', 3, 'http 503: hidden', 'BS-${tail}', now() + interval '1 second', now())`);
  order(`BR-${tail}`, "refund_due", 1250000);
  sql(`UPDATE storefront_order_steps SET at = now() - interval '5 days' WHERE status = 'refund_due' AND tenant_id = '${shop}'`);
  support = await enrol(browser, invite(`ngozi-${stamp}@taskiem.test`, "support"), 390);
});

test("why was my order not sent? One page says", async () => {
  await support.goto(`${base}/ops/orders`);
  await expect(support.getByRole("heading", { name: "Find an order", level: 1 })).toBeVisible();
  await check(support, "order-find", 390);
  await support.getByLabel("Order number").fill(`bs${tail.toLowerCase()}`);
  await support.getByRole("button", { name: "Find" }).click();
  await expect(support.getByRole("heading", { name: `BS-${tail}`, level: 1 })).toBeVisible();
  await expect(support.getByTestId("ops-order-holds")).toContainText(/Not delivered .*: nobody was there\. No rider in Taskiem has it now\./);
  await expect(support.getByRole("region", { name: "Money" })).toContainText("₦12,500");
  await expect(support.getByRole("region", { name: "Workflow and messages" })).toContainText("SMS: Failed");
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  await check(support, "order", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "order", 1280);

  await support.goto(`${base}/ops/orders/BS-NOPE22`);
  await expect(support.getByText("No order has the number BS-NOPE22.")).toBeVisible();
  await check(support, "order-none", 1280);
});

test("a business that owes a refund is reminded, once a day", async () => {
  await support.goto(`${base}/ops`);
  await support.getByRole("link", { name: /owed (a customer|customers) for 3 days/ }).click();
  await expect(support.getByRole("heading", { name: "Refunds owed", level: 1 })).toBeVisible();
  const row = support.getByRole("region", { name: `Bisi Shoes ${stamp}` });
  await expect(row).toContainText("1 refund, ₦12,500 in all.");
  await check(support, "refunds", 1280);
  await row.getByRole("link", { name: `BR-${tail}` }).click();
  await expect(support.getByTestId("ops-order-holds")).toContainText("the business owes the customer ₦12,500");
  await support.getByRole("button", { name: "Remind the business" }).click();
  await support.getByLabel(/^Why/).fill("The customer called twice.");
  await support.setViewportSize({ width: 390, height: 900 });
  await check(support, "refund-remind", 390);
  await support.getByRole("button", { name: "Remind with passkey" }).click();
  await expect(support.getByText(/It can be reminded again a day later/)).toBeVisible();
  await support.goto(`${base}/ops/refunds`);
  await expect(row).toContainText("It can be reminded again a day later");
  await check(support, "refunds", 390);
});
