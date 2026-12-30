import { expect, test, type Browser, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Locking someone's account (docs/operator-console.md#lock-an-account), on
// the real server: Support locks it at once, the person is signed out and
// cannot come back, and an Owner agrees to unlock it.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
let person = "";
let shop = "";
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
  await page.getByLabel("Your reason").fill("They say their phone was stolen");
  await page.getByRole("button", { name: "Open account" }).click();
  await expect(page.getByTestId("ops-safety")).toBeVisible();
}

test.beforeAll(async ({ browser }) => {
  person = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'ngozi-${stamp}@people.test', now(), 'Ngozi Eze ${stamp}') RETURNING id`);
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Ngozi Fabrics ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${person}', 'owner')`);
  sql(`INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES (sha256('a-${stamp}'), '${person}', '${shop}', now() + interval '1 day')`);
  support = await staff(browser, "lock-sup", "support", 390);
  owner = await staff(browser, "lock-own", "owner", 1280);
});

test("Support locks an account at once", async () => {
  await open(support);
  await support.getByRole("button", { name: "Lock this account" }).click();
  const form = support.getByRole("form", { name: "Lock the account" });
  await form.getByLabel(`Ngozi Fabrics ${stamp}`).check();
  await form.getByLabel("Why").fill("Case 12: their phone was stolen today");
  await check(support, "lock-form", 390);
  await form.getByRole("button", { name: "Lock it with passkey" }).click();
  const safety = support.getByTestId("ops-safety");
  await expect(safety.getByRole("heading", { name: "This account is locked" })).toBeVisible();
  await expect(safety).toContainText(`those of Ngozi Fabrics ${stamp}`);
  await expect(support.getByRole("heading", { name: "Help them in" })).toHaveCount(0);
  await check(support, "locked", 390);
  expect(sql(`SELECT count(*) FROM sessions WHERE user_id = '${person}' AND revoked_at IS NULL`)).toBe("0");
  await expect(() => sql(`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (sha256('b-${stamp}'), '${person}', now() + interval '1 day')`)).toThrow();
});

test("it is listed, and an Owner agrees to unlock it", async () => {
  await support.getByRole("button", { name: "Unlock it" }).click();
  await support.getByLabel("How you made sure of it").fill("They found the phone at home");
  await check(support, "unlock-form", 390);
  await support.getByRole("button", { name: /Ask a second person|Unlock with passkey/ }).click();
  await expect(support.getByTestId("ops-safety")).toContainText("waits for a second person");

  await owner.goto(`${base}/ops`);
  await allNeeds(owner);
  await expect(owner.getByRole("link", { name: /accounts? (is|are) locked/ })).toBeVisible();
  await owner.goto(`${base}/ops/accounts`);
  await expect(owner.getByTestId("ops-locked")).toContainText("Case 12: their phone was stolen today");
  await check(owner, "locked-list", 1280);

  await owner.goto(`${base}/ops/requests`);
  const q = owner.getByTestId("ops-request").filter({ hasText: "Unlock an account" }).filter({ hasText: "They found the phone at home" });
  await expect(q).toContainText("Case 12: their phone was stolen today");
  await check(owner, "unlock-request", 1280);
  await q.getByRole("button", { name: "Approve" }).click();
  await expect(q).toHaveCount(0);

  await open(owner);
  await expect(owner.getByTestId("ops-safety").getByRole("heading")).toHaveText("Keep the account safe");
  await owner.getByText("Locks that ended (1)").click();
  await expect(owner.getByTestId("ops-safety")).toContainText("They found the phone at home");
  await check(owner, "unlocked", 1280);
  expect(sql(`SELECT count(*) FROM payout_holds WHERE tenant_id = '${shop}' AND lifted_at IS NULL`)).toBe("0");
});
