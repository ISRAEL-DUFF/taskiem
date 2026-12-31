import { expect, test, type Browser, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Getting someone back in (docs/operator-console.md#recover-an-account), on
// the real server: Support asks with two proofs, an Owner agrees, and one of
// their contacts stops it. The links' pages, and a number released.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const digits = String(Date.now()).slice(-7);
let person = "";
let support: Page;
let owner: Page;

async function staff(browser: Browser, name: string, roles: string, width: number): Promise<Page> {
  const email = `${name}-${stamp}@taskiem.test`;
  const page = await enrol(browser, invite(email, roles), width);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = '${email}'`);
  return page;
}

async function open(page: Page) {
  await page.goto(`${base}/ops/accounts/${person}`);
  await page.getByLabel("Your reason").fill("They lost their phone");
  await page.getByRole("button", { name: "Open account" }).click();
  await expect(page.getByTestId("ops-safety")).toBeVisible();
}

test.beforeAll(async ({ browser }) => {
  person = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'bola-${stamp}@people.test', now(), 'Bola Ade ${stamp}') RETURNING id`);
  sql(`INSERT INTO user_phones (user_id, number) VALUES ('${person}', '+234803${digits}')`);
  sql(`INSERT INTO telegram_bindings (user_id, telegram_id) VALUES ('${person}', ${Date.now()})`);
  const shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Bola Foods ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${person}', 'owner')`);
  support = await staff(browser, "rec-sup", "support", 390);
  owner = await staff(browser, "rec-own", "owner", 1280);
});

test("Support disconnects a lost chat app with an Owner", async () => {
  await open(support);
  const form = support.getByRole("form", { name: "A contact that is not theirs any more" });
  await form.getByLabel("What").selectOption("telegram");
  await form.getByLabel("How you made sure of it").fill("Case 30: that phone was stolen");
  await check(support, "lost-form", 390);
  await form.getByRole("button", { name: /Ask an Owner|Do it with passkey/ }).click();
  await expect(form.getByLabel("How you made sure of it")).toHaveCount(0);
  await owner.goto(`${base}/ops/requests`);
  const q = owner.getByTestId("ops-request").filter({ hasText: "Disconnect a chat app" }).filter({ hasText: "Case 30" });
  await q.getByRole("button", { name: "Approve" }).click();
  await expect(q).toHaveCount(0);
  expect(sql(`SELECT count(*) FROM telegram_bindings WHERE user_id = '${person}'`)).toBe("0");
});

test("Support asks to recover it, and an Owner agrees", async () => {
  await support.getByRole("button", { name: "Lock this account" }).click();
  await support.getByRole("form", { name: "Lock the account" }).getByLabel("Why").fill("Case 31: phone stolen");
  await support.getByRole("button", { name: "Lock it with passkey" }).click();
  await support.getByRole("button", { name: "They lost every way in: recover it" }).click();
  const form = support.getByRole("form", { name: "Recover the account" });
  const send = form.getByRole("button", { name: /Ask an Owner|Start it with passkey/ });
  await form.getByLabel("The number they have now").fill(`0805${digits}`);
  await form.getByLabel(/^Their email/).selectOption("keep");
  await form.getByLabel(/A government ID/).check();
  await form.getByLabel("What you saw and heard").fill("Case 31: NIN slip on video, knew the shop");
  await expect(send).toBeDisabled(); // one proof is not two
  await form.getByLabel(/What only they would know/).check();
  await expect(form.getByLabel(`Bola Foods ${stamp}`)).toBeChecked();
  await check(support, "recover-form", 390);
  await send.click();
  await expect(support.getByTestId("ops-recovery")).toContainText("waits for a second person");

  await owner.goto(`${base}/ops/requests`);
  const q = owner.getByTestId("ops-request").filter({ hasText: "Recover an account" }).filter({ hasText: "Case 31" });
  await expect(q).toContainText("after 72 hours, unless any contact of theirs stops it");
  await check(owner, "recover-request", 1280);
  await q.getByRole("button", { name: "Approve" }).click();
  await expect(q).toHaveCount(0);

  await open(support);
  await expect(support.getByTestId("ops-recovery")).toContainText("Waiting for the new number to say yes");
  await check(support, "recovering", 390);
  await open(owner);
  await check(owner, "recovering-wide", 1280);
  expect(sql(`SELECT count(*) FROM payout_holds h JOIN tenants t ON t.id = h.tenant_id WHERE t.name = 'Bola Foods ${stamp}' AND h.lifted_at IS NULL`)).toBe("1");
});

test("the new number says yes, and a contact stops it", async ({ browser }) => {
  sql(`UPDATE account_recoveries SET yes_hash = sha256('yes-${stamp}'), stop_hashes = ARRAY[sha256('stop-${stamp}')] WHERE user_id = '${person}'`);
  const page = await (await browser.newContext({ bypassCSP: true, viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 })).newPage();
  await page.goto(`${base}/account-recovery#token=yes-${stamp}`);
  await expect(page.getByRole("heading", { name: "Is it you?" })).toBeVisible();
  expect(page.url()).not.toContain("token");
  await check(page, "link-yes", 390);
  await page.getByRole("button", { name: "Yes, I asked for this" }).click();
  await expect(page.getByRole("heading", { name: "Thank you" })).toBeVisible();
  await check(page, "link-thanks", 390);

  await page.goto("about:blank");
  await page.goto(`${base}/account-recovery#token=stop-${stamp}`);
  await expect(page.getByRole("heading", { name: "Did you lose your phone?" })).toBeVisible();
  await check(page, "link-stop", 390);
  await page.getByRole("button", { name: "It was not me, stop it" }).click();
  await expect(page.getByRole("heading", { name: "It is stopped" })).toBeVisible();
  await page.goto("about:blank");
  await page.goto(`${base}/account-recovery#token=nothing`);
  await expect(page.getByText("This link does not work any more")).toBeVisible();

  await open(support);
  await expect(support.getByTestId("ops-recovery")).toContainText("Stopped by someone with a contact of the account");
  await support.getByRole("button", { name: "They lost every way in: recover it" }).click();
  await expect(support.getByLabel(/only their email can stop this one/)).toBeVisible();
  await check(support, "recover-again", 390);
});
