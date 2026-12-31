import { expect, test, type Browser, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// The review queues (docs/operator-console.md#review-queues), on the real
// server: an item taken and noted on, more than one page of them, a photo
// taken down, one rating of two removed, and an account closed by two.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shopName = `Zainab Wigs ${stamp}`;
let shop = "";
let bola = "";
let mod: Page;
let wide: Page;

async function staff(browser: Browser, name: string, width: number): Promise<Page> {
  const email = `${name}-${stamp}@taskiem.test`;
  const page = await enrol(browser, invite(email, "moderator"), width);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = '${email}'`);
  return page;
}

test.beforeAll(async ({ browser }) => {
  const zainab = sql(`INSERT INTO users (id, email, email_verified_at, name) VALUES (gen_random_uuid(), 'zainab-${stamp}@people.test', now(), 'Zainab Musa ${stamp}') RETURNING id`);
  bola = sql(`INSERT INTO users (id, email, name, created_at) VALUES (gen_random_uuid(), 'bola-${stamp}@people.test', 'Bola Ade ${stamp}', now() - interval '40 days') RETURNING id`);
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shopName}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  sql(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ('${shop}', '${zainab}', 'owner')`);
  sql(`INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash, created_at)
    SELECT gen_random_uuid(), '${shop}', 'discover', '${shop}', 'other', sha256(('${stamp}' || n)::bytea), now() - interval '30 days' - n * interval '1 minute' FROM generate_series(1, 55) n`);
  sql(`INSERT INTO customer_reports (id, person_id, tenant_id, reason, note, consent, messages) VALUES (gen_random_uuid(), '${bola}', '${shop}', 'scam', '', true, '[]')`);
  sql(`INSERT INTO storefront_media (id, tenant_id, hash, width, height, type, urls, paths, created_by, created_at) VALUES (gen_random_uuid(), '${shop}', '${stamp}', 320, 320, 'image/jpeg', '{"320": "https://files.example.test/${stamp}.jpg"}', '{}', 'test', now() - interval '9 years')`);
  mod = await staff(browser, "q-mod", 390);
  wide = await staff(browser, "q-two", 1280);
});

// Fifty-five old reports would push those of later specs off the first page.
test.afterAll(() => sql(`DELETE FROM page_reports WHERE tenant_id = '${shop}'`));

test("a report is taken, noted on and found again among one's own", async () => {
  await mod.goto(`${base}/ops/reports`);
  const mine = mod.getByTestId("ops-report").filter({ hasText: shopName });
  await expect(mine.first()).toContainText("1 open report from chats too");
  await expect(mine.first()).toContainText("late");
  await mod.getByRole("button", { name: "Next" }).click();
  await expect(mod.getByText("Page 2")).toBeVisible();
  await expect(mine.first()).toBeVisible();
  await mod.getByRole("navigation", { name: "Pages" }).getByRole("button", { name: "Back" }).click();
  await mine.first().getByRole("button", { name: "Who has it, and notes" }).click();
  const work = mod.getByTestId("ops-review-work");
  await expect(work).toContainText("Nobody yet.");
  await work.getByLabel("A new note").fill("Asked the seller for the receipt");
  await work.getByRole("button", { name: "Keep the note with passkey" }).click();
  await expect(work.getByRole("listitem")).toContainText("Asked the seller for the receipt");
  await work.getByRole("button", { name: "Take it with passkey" }).click();
  await expect(work).toContainText("You, since");
  await check(mod, "queue-report", 390);
  await mod.getByRole("group", { name: "Whose" }).getByRole("button", { name: "Mine" }).click();
  await expect(mod.getByTestId("ops-report")).toHaveCount(1);

  await wide.goto(`${base}/ops/reports`);
  const theirs = wide.getByTestId("ops-report").filter({ hasText: "With q-mod" });
  await expect(theirs).toHaveCount(1);
  await theirs.getByRole("button", { name: "Who has it, and notes" }).click();
  await expect(wide.getByTestId("ops-review-work")).toContainText("Asked the seller for the receipt");
  await expect(wide.getByRole("button", { name: /Take away the note/ })).toHaveCount(0);
  await check(wide, "queue-report", 1280);

  await wide.goto(`${base}/ops/people/reports?kind=business`);
  await expect(wide.getByTestId("ops-customer-report").filter({ hasText: shopName })).toContainText("55 open public reports too");
  await check(wide, "queue-business", 1280);
});

test("a photo is taken down with a reason, and allowed again", async () => {
  await mod.goto(`${base}/ops/photos`);
  const photo = mod.getByTestId("ops-photo").filter({ hasText: shopName });
  await photo.getByRole("button", { name: "Take it down" }).click();
  await check(mod, "photos-reason", 390);
  await photo.getByLabel(/^Why/).fill("It shows another shop's work.");
  await photo.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(photo).toHaveCount(0);
  await wide.goto(`${base}/ops/photos`);
  await expect(wide.getByRole("heading", { name: "Photos", exact: true })).toBeVisible();
  await expect(wide.getByTestId("ops-photo").first().or(wide.locator(".empty"))).toBeVisible();
  await check(wide, "photos-new", 1280);
  await wide.getByRole("button", { name: "Taken down" }).click();
  const down = wide.getByTestId("ops-photo").filter({ hasText: shopName });
  await expect(down).toContainText("It shows another shop's work.");
  await check(wide, "photos-down", 1280);
  await down.getByRole("button", { name: "Allow it again" }).click();
  await down.getByLabel(/^Why/).fill("It is theirs after all.");
  await down.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(down).toHaveCount(0);
  expect(sql(`SELECT moderation FROM storefront_media WHERE tenant_id = '${shop}'`)).toBe("approved");
});

test("a business's page says why customers do not find it in Discover", async () => {
  await mod.goto(`${base}/ops/tenants/${shop}`);
  const card = mod.getByTestId("ops-discover");
  await expect(card).toContainText("Not listed yet");
  await card.getByRole("button", { name: "Remove or restore" }).click();
  await check(mod, "discover-card", 390);
});

test("one moderator asks to close an account, another approves", async () => {
  await mod.goto(`${base}/ops/people/persons/${bola}`);
  await mod.getByRole("combobox", { name: /^Action/ }).selectOption("close");
  await mod.getByLabel(/Reason \(they are told it/).fill("You sold things you did not have.");
  await expect(mod.getByText("takes a second person")).toBeVisible();
  await check(mod, "close-ask", 390);
  mod.on("dialog", (d) => void d.accept());
  await mod.getByRole("button", { name: "Ask to close it with passkey" }).click();
  await expect(mod.getByRole("status").filter({ hasText: "Another Moderator or an Owner approves it" })).toBeVisible();
  await wide.goto(`${base}/ops/requests`);
  const q = wide.getByTestId("ops-request").filter({ hasText: `Bola Ade ${stamp}` });
  await expect(q).toContainText("deleted 30 days later");
  await check(wide, "close-approve", 1280);
  await q.getByRole("button", { name: "Approve" }).click();
  await expect(q).toHaveCount(0);
  await wide.goto(`${base}/ops/people/persons/${bola}`);
  await expect(wide.getByTestId("ops-person-action")).toContainText("You sold things you did not have.");
});
