import { expect, test, type Browser, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// A bank account frozen, a lost owner replaced and a business closed
// (docs/operator-console.md), on the real server.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shopName = `Ngozi Fabrics ${stamp}`;
let shop = "";
let support: Page;
let owner: Page;

async function staff(browser: Browser, name: string, roles: string, width: number): Promise<Page> {
  const email = `${name}-${stamp}@taskiem.test`;
  const page = await enrol(browser, invite(email, roles), width);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = '${email}'`);
  return page;
}

async function approve(title: string, words: string, says: string | RegExp, shot: string) {
  await owner.goto(`${base}/ops/requests`);
  const q = owner.getByTestId("ops-request").filter({ hasText: title }).filter({ hasText: words });
  await expect(q).toContainText(says);
  await check(owner, shot, 1280);
  await q.getByRole("button", { name: "Approve" }).click();
  await expect(q).toHaveCount(0);
}

test.beforeAll(async ({ browser }) => {
  const ngozi = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'ngozi-${stamp}@people.test', now(), 'Ngozi Eze ${stamp}') RETURNING id`);
  sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'emeka-${stamp}@people.test', now(), 'Emeka Eze ${stamp}')`);
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shopName}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${ngozi}', 'owner')`);
  support = await staff(browser, "cls-sup", "support", 390);
  owner = await staff(browser, "cls-own", "owner", 1280);
});

test("Support freezes a bank account by its number", async () => {
  await support.goto(`${base}/ops/wallets`);
  await support.getByRole("button", { name: "Freeze a bank account" }).click();
  const form = support.getByRole("form", { name: "Freeze a bank account" });
  const last4 = String(Date.now()).slice(-4);
  await form.getByLabel("Account number (10 digits)").fill(`012345${last4}`);
  await form.getByLabel("Bank (optional)").fill("GTBank");
  await form.getByLabel(/^Why/).fill("Case 40: paid out by a thief");
  await check(support, "freeze-form", 390);
  await form.getByRole("button", { name: "Freeze it with passkey" }).click();
  await expect(support.getByText(`ending ${last4}`).first()).toBeVisible();
  await check(support, "frozen", 390);
  await owner.goto(`${base}/ops/wallets`);
  await expect(owner.getByText(`ending ${last4}`).first()).toBeVisible();
  await check(owner, "frozen", 1280);
});

test("Support asks for another owner, and staff stop it", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  const card = support.getByTestId("ops-owners");
  await expect(card).toContainText("has never used Taskiem");
  await card.getByRole("button", { name: "Its owner is lost: add another" }).click();
  const form = card.getByRole("form", { name: "Add another owner" });
  await form.getByLabel("The new owner’s phone number or email").fill(`emeka-${stamp}@people.test`);
  await form.getByLabel(/registration papers/).check();
  await form.getByLabel("What you saw and heard").fill("Case 41: her brother, with the death certificate");
  const send = form.getByRole("button", { name: /Ask an Owner|Start it with passkey/ });
  await expect(send).toBeDisabled(); // one proof is not two
  await form.getByLabel(/Paper that the owner died/).check();
  await check(support, "owner-form", 390);
  await send.click();
  await expect(card).toContainText("waits for a second person");
  await approve("Replace a lost owner", "Case 41", "after 72 hours, unless one of its owners uses Taskiem again", "owner-request");

  await support.reload();
  await expect(card).toContainText("Another owner is on the way");
  await check(support, "owner-coming", 390);
  await owner.goto(`${base}/ops/tenants/${shop}`);
  await expect(owner.getByTestId("ops-owners")).toContainText("Another owner is on the way");
  await check(owner, "owner-coming", 1280);
  await card.getByRole("button", { name: "Stop it" }).click();
  await card.getByLabel("Why").fill("Case 41: she called");
  await card.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(card).toContainText("she called");
  await expect(card.getByRole("button", { name: "Its owner is lost: add another" })).toBeVisible();
});

test("a business is closed, opened again, and closed for good", async () => {
  test.setTimeout(180_000); // the job looks once a minute
  const card = support.getByTestId("ops-closing");
  const ask = async (form: string, why: string) => {
    const f = card.getByRole("form", { name: form });
    await f.getByLabel(/^Why/).fill(why);
    await f.getByRole("button", { name: "Ask an Owner" }).click();
    await expect(card).toContainText("waits for an Owner");
  };
  await ask("Close it", "Case 42: she stopped trading");
  await approve("Close a business", "Case 42", "For 30 days it can be opened again", "close-request");
  await support.reload();
  await expect(card).toContainText("Until then it can be opened again");
  await expect(support.getByTestId("ops-suspend")).toHaveCount(0); // not just resumed
  await check(support, "closed", 390);
  await owner.goto(`${base}/ops/tenants?filter=closed`);
  await expect(owner.getByRole("link", { name: shopName })).toBeVisible();

  await ask("Open it again", "Case 43: she is back");
  await approve("Open a closed business again", "Case 43", "as they left it", "reopen-request");
  await support.reload();
  await expect(support.getByTestId("ops-suspend")).toBeVisible();
  await expect(card).toContainText("Case 43");

  await ask("Close it", "Case 44: truly done");
  await approve("Close a business", "Case 44", "removed for good", "close-request-2");
  sql(`UPDATE tenant_closings SET remove_at = now() - interval '1 minute', try_at = now() - interval '1 minute' WHERE tenant_id = '${shop}' AND reopened_at IS NULL`);
  await expect.poll(() => sql(`SELECT status FROM tenants WHERE id = '${shop}'`), { timeout: 100_000 }).toBe("deleted");
  await owner.goto(`${base}/ops/tenants/${shop}`);
  await expect(owner.getByTestId("ops-closing")).toContainText("Its data was removed");
  await expect(owner.getByTestId("ops-owners")).toHaveCount(0);
  await expect(owner.getByTestId("ops-look")).toHaveCount(0);
  await check(owner, "removed", 1280);
});
