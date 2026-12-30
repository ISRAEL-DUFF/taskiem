import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Message channels and templates (docs/operator-console.md#message-channels)
// on the real server. How each channel is comes from rows put in: the
// server's own checks are far apart, and reach fakes that may not be there.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shop = `Ada Fabrics ${stamp}`;
let eng: Page;
let two: Page;
let sup: Page;
let id = "";

const put = () => {
  sql(`INSERT INTO channel_health (channel, checked_at, check_ok_at, check_fails, check_bad_since, check_error) VALUES
      ('whatsapp', now(), now() - interval '14 minutes', 6, now() - interval '12 minutes', 'whatsapp: Meta answered 190: the access token is no longer valid')
    ON CONFLICT (channel) DO UPDATE SET checked_at = now(), check_ok_at = EXCLUDED.check_ok_at, check_fails = 6, check_bad_since = EXCLUDED.check_bad_since, check_error = EXCLUDED.check_error, off_at = NULL, off_by = NULL, off_why = NULL`);
  sql(`INSERT INTO channel_health (channel, checked_at, check_ok_at, balance, currency, balance_low, sent_ok_at) VALUES ('sms_termii', now(), now(), 1840.5, 'NGN', true, now())
    ON CONFLICT (channel) DO UPDATE SET checked_at = now(), check_ok_at = now(), check_fails = 0, check_bad_since = NULL, check_error = NULL, balance = 1840.5, currency = 'NGN', balance_low = true, sent_ok_at = now(), send_fails = 0, send_bad_since = NULL`);
  sql(`INSERT INTO channel_health (channel, checked_at, check_ok_at, sent_ok_at) VALUES ('email', now(), now(), now())
    ON CONFLICT (channel) DO UPDATE SET checked_at = now(), check_ok_at = now(), check_fails = 0, check_bad_since = NULL, check_error = NULL, sent_ok_at = now(), send_fails = 0, send_bad_since = NULL`);
  sql(`INSERT INTO channel_health (channel, checked_at, check_ok_at) VALUES ('telegram', now() - interval '2 hours', now() - interval '2 hours')
    ON CONFLICT (channel) DO UPDATE SET checked_at = EXCLUDED.checked_at, check_ok_at = EXCLUDED.check_ok_at, check_fails = 0, off_at = NULL, off_by = NULL, off_why = NULL`);
};

test.beforeAll(async ({ browser }) => {
  id = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shop}', plan_id FROM tenants LIMIT 1 RETURNING id`);
  sql(`INSERT INTO whatsapp_numbers (tenant_id, phone_number_id, waba_id, display_number, own_app, created_by, checked_at, check_ok_at, quality, meta_status)
    VALUES ('${id}', '88${Date.now()}', '99${Date.now()}', '+2348030000042', false, 'e2e', now(), now(), 'yellow', 'connected')`);
  eng = await enrol(browser, invite(`c-eng-${stamp}@taskiem.test`, "engineer"), 390);
  two = await enrol(browser, invite(`c-two-${stamp}@taskiem.test`, "engineer"), 1280);
  sup = await enrol(browser, invite(`c-sup-${stamp}@taskiem.test`, "support"), 390);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email LIKE 'c-%-${stamp}@taskiem.test'`);
});

test.afterAll(() => {
  sql(`DELETE FROM channel_health WHERE channel = 'telegram'`);
  sql(`UPDATE channel_health SET balance_low = false`);
  sql(`DELETE FROM whatsapp_number_stops WHERE tenant_id = '${id}'`);
  sql(`DELETE FROM whatsapp_numbers WHERE tenant_id = '${id}'`);
});

const trouble = (p: Page, name: string) => p.getByTestId("ops-channel-trouble").filter({ hasText: name });

test("an Engineer sees that WhatsApp is down, and what it answered", async () => {
  put();
  await eng.goto(`${base}/ops/home`);
  await allNeeds(eng);
  await eng.getByRole("link", { name: /message channels? to look at/ }).click();
  await expect(trouble(eng, "WhatsApp")).toContainText("It has not answered since");
  await expect(trouble(eng, "WhatsApp")).toContainText("the access token is no longer valid");
  await expect(trouble(eng, "Termii")).toContainText("running out");
  await expect(eng.getByRole("row", { name: /Termii/ })).toContainText("₦1,840.50");
  put();
  await two.goto(`${base}/ops/channels`);
  await expect(two.getByTestId("ops-wa-number").filter({ hasText: shop })).toContainText("Medium");
  await check(eng, "channels", 390);
  await check(two, "channels", 1280);

  put();
  await sup.goto(`${base}/ops/channels`);
  await expect(trouble(sup, "WhatsApp")).toBeVisible();
  await expect(sup.getByText("access token")).toHaveCount(0);
  await expect(sup.getByRole("button", { name: /off on purpose|Switch this number off/ })).toHaveCount(0);

  const tg = trouble(eng, "Telegram");
  await expect(tg).toContainText("no longer set up on the server");
  await tg.getByRole("button", { name: "It was taken off on purpose" }).click();
  await tg.getByLabel("Why").fill("Nobody used it");
  await tg.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(tg).toHaveCount(0);
  await expect(eng.getByRole("row", { name: /Telegram/ })).toContainText("Nobody used it");
});

test("a business's own number is switched off by one, and on again by two", async () => {
  const card = (p: Page) => p.getByTestId("ops-wa-number").filter({ hasText: shop });
  await card(eng).getByRole("button", { name: "Switch this number off" }).click();
  await card(eng).getByLabel(/^Why/).fill("It sends people messages they did not ask for");
  await check(eng, "channels-stop", 390);
  await card(eng).getByRole("button", { name: "Do it with passkey" }).click();
  await expect(card(eng)).toContainText("Switched off");
  expect(sql(`SELECT status FROM whatsapp_numbers WHERE tenant_id = '${id}'`)).toBe("disabled");
  await card(eng).getByRole("button", { name: "Switch it on again" }).click();
  await card(eng).getByLabel(/^Why/).fill("They stopped, and said how");
  await card(eng).getByRole("button", { name: "Ask with passkey" }).click();
  await expect(card(eng)).toContainText("waits for a second person");
  await check(eng, "channels-asked", 390);

  await two.goto(`${base}/ops/requests`);
  const q = two.getByRole("article").filter({ hasText: shop });
  await expect(q).toContainText("It sends people messages they did not ask for");
  await check(two, "channels-request", 1280);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect.poll(() => sql(`SELECT status FROM whatsapp_numbers WHERE tenant_id = '${id}'`)).toBe("active");
});

test("message templates, with what Meta says of each", async () => {
  const names = ["taskiem_invoice", "taskiem_otp", "taskiem_alert"];
  const list = {
    tracked: true,
    whatsapp: true,
    templates: [
      { name: names[0], category: "utility", language: "en", status: "rejected", reason: "INVALID_FORMAT", purpose: "Sends a customer an invoice", submitted_at: "2026-12-01T09:00:00Z" },
      { name: names[1], category: "authentication", language: "en", status: "approved", purpose: "A sign-in code", submitted_at: "2026-11-01T09:00:00Z" },
      { name: names[2], category: "utility", language: "en", status: "not_submitted", purpose: "Tells staff that a workflow failed" },
      { name: "taskiem_reminder", category: "utility", language: "en", status: "not_submitted", purpose: "Reminds a customer of a bill" },
    ],
  };
  for (const p of [eng, two]) await p.route("**/v1/ops/health/templates", (r) => r.fulfill({ json: list }));
  await eng.goto(`${base}/ops/templates`);
  await two.goto(`${base}/ops/templates`);
  for (const p of [eng, two]) await expect(p.getByTestId("ops-templates-summary")).toContainText("1 of 4 templates are approved, 1 refused or stopped by Meta, 2 not submitted.");
  await check(eng, "templates", 390);
  await check(two, "templates", 1280);
  // The server itself knows no account at Meta here, and says so.
  for (const p of [eng, two]) await p.unrouteAll();
  await eng.reload();
  await expect(eng.getByRole("note")).toContainText("TASKIEM_WHATSAPP_WABA_ID");
});
