import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Messages that were not sent, a page's addresses, forms, and helping one
// person sign in, on the real server
// (docs/operator-console.md#messages-and-addresses).
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);
const form = `f${Date.now().toString(36)}000`.slice(0, 12);

let support: Page;
let shop = "";
let person = "";

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Reach ${stamp}', plan_id FROM tenants LIMIT 1 RETURNING id`);
  person = sql(`INSERT INTO users (id, email, status, password_hash) VALUES (gen_random_uuid(), 'ngozi-${stamp}@e2e.test', 'active', 'x') RETURNING id`);
  const number = `+23480${String(Date.now()).slice(-8)}`;
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${person}', 'owner')`);
  sql(`INSERT INTO user_phones (user_id, number, verified_at) VALUES ('${person}', '${number}', now())`);
  sql(`INSERT INTO phone_codes (number, purpose, user_id, code_hash, sent_via, expires_at, sends, failures, window_start, locked_until) VALUES ('${number}', 'sign_in', '${person}', sha256('x'), 'sms', now() + interval '9 minutes', 3, 0, now(), now() + interval '50 minutes')`);
  for (const [kind, said] of [["message", "http 401: hidden"], ["message", "http 503: hidden"]])
    sql(`INSERT INTO whatsapp_outbox (id, tenant_id, kind, channel, reach_reference, dedup_key, status, attempts, last_error, finished_at) VALUES (gen_random_uuid(), '${shop}', '${kind}', 'whatsapp', 'hidden', gen_random_uuid()::text, 'dead', 8, '${said}', now())`);
  sql(`INSERT INTO platform_messages (id, tenant_id, channel, purpose, dedup_key, subject_id, sender_name, status, last_error, finished_at, expires_at) SELECT gen_random_uuid(), '${shop}', 'sms', 'notice', 'e' || n, 's', 'Ada', CASE WHEN n < 4 THEN 'sent' ELSE 'dead' END, CASE WHEN n = 4 THEN 'http 400: hidden' END, now(), now() FROM generate_series(1, 4) n`);
  const sf = sql(`INSERT INTO storefronts (id, tenant_id, slug, draft, created_by) VALUES (gen_random_uuid(), '${shop}', 'reach-${stamp}', '{}', 'x') RETURNING id`);
  sql(`UPDATE storefronts SET updated_at = now() - interval '100 days' WHERE id = '${sf}'`);
  sql(`INSERT INTO storefront_domains (id, tenant_id, storefront_id, host, token, created_by, verified_at, checked_at, failing_since) VALUES (gen_random_uuid(), '${shop}', '${sf}', 'reach-${stamp}.invalid', 'taskiem-domain-verify=' || repeat('a', 32), 'x', now() - interval '9 days', now(), now() - interval '5 hours')`);
  const flow = sql(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES (gen_random_uuid(), '${shop}', 'Hidden', gen_random_uuid()) RETURNING id`);
  sql(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ('${flow}', '${shop}', 1, '{}', sha256('x'))`);
  sql(`INSERT INTO form_endpoints (id, tenant_id, workflow_id, environment, public_id, version, form, status, submissions, guarded_since, guarded_until) VALUES (gen_random_uuid(), '${shop}', '${flow}', 'prod', '${form}', 1, '{}', 'live', 612, now(), now() + interval '1 hour')`);
  support = await enrol(browser, invite(`remi-${stamp}@taskiem.test`, "support"), 1280);
});

test("Support sees what was not sent and why, and sends one again", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("link", { name: "Its messages, addresses and forms" }).click();
  await expect(support.getByRole("heading", { name: "Messages, addresses and forms", level: 1 })).toBeVisible();
  const unsent = support.getByTestId("ops-unsent");
  await expect(unsent.getByText(/refused the account it was sent from/)).toBeVisible();
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  await check(support, "reach", 1280);
  const one = unsent.getByRole("listitem").filter({ hasText: "did not answer" });
  await one.getByRole("button", { name: "Send it again" }).click();
  await one.getByLabel(/^Why/).fill("WhatsApp was down this morning.");
  await one.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(one).toHaveCount(0);
});

test("releases an address nobody uses, and finds a form and lifts its guard", async () => {
  await support.setViewportSize({ width: 390, height: 900 });
  const page = support.getByRole("region", { name: "Its page’s addresses" });
  await page.getByRole("button", { name: `Release the address reach-${stamp}` }).click();
  await page.getByLabel(/^Why/).fill("Someone else asked for it.");
  await check(support, "reach", 390);
  await page.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(page.getByRole("button", { name: /^Release the address/ })).toHaveCount(0);

  await support.goto(`${base}/ops/forms`);
  await support.getByLabel("The form’s address").fill(`https://forms.taskiem.com/f/${form}?from=x`);
  await support.getByRole("button", { name: "Find" }).click();
  const found = support.getByTestId("ops-form");
  await expect(found).toContainText("612 answers");
  await check(support, "find-form", 390);
  await found.getByRole("button", { name: "Lift the guard" }).click();
  await found.getByLabel(/^Why/).fill("Their sale is on the radio today.");
  await found.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(found.getByText(/Under guard/)).toHaveCount(0);
});

test("unlocks someone's codes, having made sure it is them", async () => {
  // Now, and not before: what the owner was told above goes to it too, and
  // a browser that is not there is forgotten.
  sql(`INSERT INTO push_subscriptions (id, tenant_id, user_id, kind, endpoint, endpoint_hash, p256dh, auth, label, last_ok_at) VALUES (gen_random_uuid(), '${shop}', '${person}', 'webpush', 'https://push.example/${stamp}', sha256('${stamp}'), 'k', 'a', 'Hidden', now())`);
  await support.goto(`${base}/ops/accounts/${person}`);
  await support.getByLabel("Your reason").fill("They wrote that no code comes");
  await support.getByRole("button", { name: "Open account" }).click();
  const card = support.getByRole("region", { name: "Help them in" });
  await expect(card.getByTestId("ops-devices")).toContainText(`A browser, for Reach ${stamp}: last reached`);
  await card.getByRole("button", { name: "Unlock their sign-in codes" }).click();
  await card.getByLabel("How you made sure it is them").fill("Knew the shop and its last order.");
  await check(support, "person-help", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "person-help", 1280);
  await card.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(card.getByRole("button", { name: "Unlock their sign-in codes" })).toHaveCount(0);
  expect(sql(`SELECT count(*) FROM phone_codes WHERE user_id = '${person}' AND locked_until IS NULL AND expires_at <= now()`)).toBe("1");
});
