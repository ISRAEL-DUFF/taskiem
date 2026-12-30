import { createHash } from "node:crypto";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Unwanted contact, blocked sign-ups, a field agent's visit and a leaked key
// (docs/operator-console.md#stop-unwanted-contact), on the real server.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shopName = `Kunle Phones ${stamp}`;
const domain = `fake-${stamp}.com`;
const key = `tsk_key_${stamp}madeup-for-this-test`;
let shop = "";
let AGENT = "";
let mod: Page;
let wide: Page;
let eng: Page;

const staff = (browser: Browser, name: string, role: string, width: number): Promise<Page> => enrol(browser, invite(`${name}-${stamp}@taskiem.test`, role), width);

test.beforeAll(async ({ browser }) => {
  const kunle = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'kunle-${stamp}@people.test', now(), 'Kunle Ojo') RETURNING id`);
  const agent = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'bayo-${stamp}@people.test', now(), 'Bayo Alli') RETURNING id`);
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shopName}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${kunle}', 'owner')`);
  sql(`INSERT INTO business_stops (tenant_id, what, reason, stopped_by) VALUES ('${shop}', 'offers', '6 of the 80 people who got its offers in 30 days blocked it within a week', 'system')`);
  sql(`INSERT INTO api_keys (id, tenant_id, name, prefix, key_hash, permissions, created_by, expires_at) VALUES (gen_random_uuid(), '${shop}', 'Website', '${key.slice(0, 14)}', '\\x${createHash("sha256").update(key).digest("hex")}', '{run.read}', '${kunle}', now() + interval '1 year')`);
  AGENT = `AG-${stamp.slice(-5).toUpperCase().replace(/[01]/g, "Z")}`;
  sql(`INSERT INTO agents (id, user_id, workspace_id, code, name, phone, region, status, checks, registered_by) VALUES (gen_random_uuid(), '${agent}', '${shop}', '${AGENT}', 'Bayo Alli ${stamp}', '+2348030000001', 'Ibadan', 'active', '{}', 'test')`);
  sql(`INSERT INTO tenant_verifications (id, tenant_id, level, method, actor, detail) VALUES (gen_random_uuid(), '${shop}', 'business', 'agent_visit', 'agent:${AGENT}', '{"note": "Shop 12, Dugbe market", "lat": 7.3878, "lng": 3.8963}')`);
  mod = await staff(browser, "u-mod", "moderator", 390);
  wide = await staff(browser, "u-two", "moderator", 1280);
  eng = await staff(browser, "u-eng", "engineer", 390);
});


test("offers people turned away are stopped, and let go on again", async () => {
  await mod.goto(`${base}/ops/home`);
  await allNeeds(mod);
  await expect(mod.getByText(/stopped by (itself|themselves) from contacting people/)).toBeVisible();
  await mod.goto(`${base}/ops/contact-stops`);
  await wide.goto(`${base}/ops/contact-stops`);
  const stop = (p: Page) => p.getByTestId("ops-contact-stop").filter({ hasText: shopName });
  await expect(stop(mod)).toContainText("Stopped by itself");
  await expect(stop(wide)).toContainText("6 of the 80 people");
  await check(mod, "unwanted", 390);
  await check(wide, "unwanted", 1280);
  await stop(mod).getByRole("button", { name: "Let it send offers again" }).click();
  await stop(mod).getByLabel(/^Why/).fill("They were asked to send fewer");
  await stop(mod).getByRole("button", { name: "Do it with passkey" }).click();
  await expect(stop(mod)).toHaveCount(0);

  await mod.goto(`${base}/ops/tenants/${shop}`);
  await wide.goto(`${base}/ops/tenants/${shop}`);
  const card = (p: Page) => p.getByTestId("ops-contact");
  await expect(card(mod)).toContainText("Customers who chat in the app");
  await card(mod).getByRole("button", { name: "Stop its requests to connect" }).click();
  await card(mod).getByLabel(/^Why/).fill("It asks strangers for transfers");
  await card(mod).getByRole("button", { name: "Do it with passkey" }).click();
  await expect(card(mod)).toContainText("It asks strangers for transfers");
  await wide.reload();
  await expect(card(wide)).toContainText("It asks strangers for transfers");
  await check(mod, "unwanted-business", 390);
  await check(wide, "unwanted-business", 1280);
});

test("an email domain is blocked, and a way in paused and opened again", async () => {
  for (const p of [mod, wide]) await p.goto(`${base}/ops/signups`);
  const part = (p: Page) => p.getByTestId("ops-signup-stops");
  const more = part(mod).getByRole("form", { name: "Block sign-ups" });
  await more.getByRole("textbox", { name: "Domain" }).fill(domain);
  await more.getByLabel("Why").fill("Forty fake shops in an hour");
  await more.getByRole("button", { name: "Block it with passkey" }).click();
  await expect(part(mod).getByRole("listitem").filter({ hasText: domain })).toContainText("Forty fake shops");
  mod.once("dialog", (d) => void d.accept());
  await more.getByLabel("What").selectOption("way");
  await more.getByLabel("Way in").selectOption("slack");
  await more.getByLabel("Why").fill("Abused today");
  await more.getByRole("button", { name: "Pause it with passkey" }).click();
  const slack = part(mod).getByRole("listitem").filter({ hasText: "Slack: paused" });
  await expect(slack).toBeVisible();
  await wide.reload();
  await expect(part(wide).getByRole("listitem")).toHaveCount(2);
  await check(mod, "signups-blocked", 390);
  await check(wide, "signups-blocked", 1280);
  await slack.getByRole("button", { name: "Open it again" }).click();
  await slack.getByLabel("Why").fill("Over");
  await slack.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(slack).toHaveCount(0);

  const told = await mod.request.post(`${base}/v1/signup`, { data: { tenant: "New", email: `a@mail.${domain}`, name: "A", password: "a long enough password", accept_terms: true } });
  expect(told.status()).toBe(400);
});

test("a visit that was not true is taken back", async () => {
  for (const p of [mod, wide]) {
    await p.goto(`${base}/ops/agents`);
    await p.getByRole("row").filter({ hasText: AGENT }).getByRole("button", { name: "Businesses and visits" }).click();
    await expect(p.getByTestId("ops-agent-visits")).toContainText("Shop 12, Dugbe market");
  }
  const visits = mod.getByTestId("ops-agent-visits");
  await visits.getByLabel(shopName).check();
  await visits.getByLabel(/^Why/).fill("There is no shop 12");
  await wide.getByTestId("ops-agent-visits").getByLabel(shopName).check();
  await check(wide, "agent-visits", 1280);
  await check(mod, "agent-visits", 390);
  await visits.getByRole("button", { name: "Take back 1 visit with passkey" }).click();
  await expect(visits).toContainText("There is no shop 12");
  await expect(visits.getByRole("checkbox")).toHaveCount(0);
  expect(sql(`SELECT count(*) FROM tenant_verifications WHERE tenant_id = '${shop}'`)).toBe("0");
});

test("a leaked key is found and turned off", async () => {
  await mod.goto(`${base}/ops/keys`);
  await expect(mod.getByLabel(/^The key/)).toHaveCount(0);
  await eng.goto(`${base}/ops/keys`);
  await eng.getByLabel(/^The key/).fill(key);
  await eng.getByRole("button", { name: "Find it" }).click();
  const found = eng.getByTestId("ops-key");
  await expect(found).toContainText(shopName);
  await expect(eng.getByLabel(/^The key/)).toHaveValue("");
  await check(eng, "leaked-key", 390);
  await eng.setViewportSize({ width: 1280, height: 900 });
  await check(eng, "leaked-key", 1280);
  await found.getByRole("button", { name: "Turn it off now" }).click();
  await found.getByLabel(/^Why/).fill("It is in public code");
  await found.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(found).toContainText("Turned off");
  expect(sql(`SELECT revoked_at IS NOT NULL FROM api_keys WHERE tenant_id = '${shop}'`)).toBe("t");
});
