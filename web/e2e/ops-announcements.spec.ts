import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// What everyone is told in the app (docs/operator-console.md#announcements)
// on the real server: Content writes, an Owner agrees, a business sees it
// and closes it, and one person takes it down. None is left: the specs
// share the server, and it would show on every page.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const H = { "X-Taskiem-Request": "1" };
const clean = () => sql(`DELETE FROM announcements; DELETE FROM operator_requests WHERE kind = 'announcement.post'`);
// Pages an earlier spec left open look for one now and then, and see it
// too (Announcement.tsx, AGAIN): only its own person's view is
// counted here, and the exact counts are in api/announcements_test.go.
const mine = (and: string) => sql(`SELECT count(*) FROM announcement_views v JOIN users u ON u.id = v.user_id WHERE u.email = 'ada-${stamp}@e2e.test' ${and}`);
let con: Page;
let boss: Page;
let owner: Page;

test.beforeAll(async ({ browser }) => {
  clean();
  con = await enrol(browser, invite(`a-con-${stamp}@taskiem.test`, "content"), 390);
  boss = await enrol(browser, invite(`a-own-${stamp}@taskiem.test`, "owner"), 1280);
  // New staff approve nothing in their first day.
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'a-own-${stamp}@taskiem.test'`);
  owner = await (await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, bypassCSP: true, baseURL: base })).newPage();
  const up = await owner.request.post("/v1/signup", { headers: H, data: { tenant: `Ada Stores ${stamp}`, email: `ada-${stamp}@e2e.test`, name: "Ada", password: "correct horse battery" } });
  expect(up.status(), await up.text()).toBe(201);
});
test.afterAll(clean);

test("Content writes it, sees how it will look, and an Owner agrees", async () => {
  await con.goto(`${base}/ops/announcements`);
  await expect(con.getByText("Nothing is showing.")).toBeVisible();
  await con.getByRole("button", { name: "Write an announcement" }).click();
  await con.getByLabel("Title").fill("New prices from 1 February");
  await con.getByLabel("What to say").fill("Plans cost a little more from 1 February. Yours stays as it is until it renews.");
  await con.getByLabel("Link (optional)").fill("https://taskiem.test/prices");
  await con.getByRole("combobox", { name: "Who sees it" }).selectOption({ label: "Owners and admins of businesses" });
  await con.getByLabel("Why").fill("The new price list");
  await expect(con.getByTestId("announcement")).toContainText("Yours stays as it is");
  await check(con, "announcement-write", 390);
  await con.setViewportSize({ width: 1280, height: 900 });
  await check(con, "announcement-write", 1280);
  await con.setViewportSize({ width: 390, height: 900 });
  await con.getByRole("button", { name: "Ask a second person" }).click();
  await expect(con.getByText("One waits for a second person")).toBeVisible();

  await owner.goto("/home");
  await expect(owner.getByRole("navigation", { includeHidden: true }).first()).toBeAttached();
  await expect(owner.getByTestId("announcement")).toHaveCount(0);

  await boss.goto(`${base}/ops/requests`);
  const q = boss.getByTestId("ops-request").filter({ hasText: "New prices" });
  await expect(q).toContainText("owners and admins of businesses");
  await expect(q).toContainText("https://taskiem.test/prices");
  await check(boss, "announcement-request", 1280);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(q).toHaveCount(0);
});

test("a business sees it at the top until it closes it, and it is counted", async () => {
  await owner.goto("/home");
  const a = owner.getByTestId("announcement");
  await expect(a).toContainText("New prices from 1 February");
  await expect(a.getByRole("link", { name: "Read more" })).toHaveAttribute("href", "https://taskiem.test/prices");
  await check(owner, "announcement-business", 390);
  await owner.setViewportSize({ width: 1280, height: 900 });
  await check(owner, "announcement-business", 1280);
  await expect.poll(() => mine("")).toBe("1");
  const closed = owner.waitForResponse((r) => r.url().includes("/v1/me/announcement/") && r.request().method() === "POST");
  await a.getByRole("button", { name: "Close" }).click();
  expect((await closed).status()).toBe(204);
  await expect.poll(() => mine("AND v.closed_at IS NOT NULL")).toBe("1");
  await expect(a).toHaveCount(0);
  await owner.goto("/workflows");
  await expect(owner.getByRole("heading", { level: 1 }).first()).toBeVisible();
  await expect(a).toHaveCount(0);

  await con.reload();
  const one = con.getByTestId("ops-announcement");
  await expect(one).toContainText(/Reached [1-9]\d* of/);
  await expect(one).toContainText(/[1-9]\d* (person has|people have) seen it, and [1-9]\d* closed it\./);
  await check(con, "announcements", 390);
  await boss.goto(`${base}/ops/announcements`);
  await expect(boss.getByTestId("ops-announcement")).toBeVisible();
  await check(boss, "announcements", 1280);
});

test("one person takes it down at once", async () => {
  const one = con.getByTestId("ops-announcement");
  await one.getByRole("button", { name: "Take it down" }).click();
  await one.getByLabel("Why").fill("The date is wrong");
  await one.getByRole("button", { name: "Take it down with passkey" }).click();
  await expect(con.getByText("Nothing is showing.")).toBeVisible();
  await con.getByText("Shown before (1)").click();
  await expect(one).toContainText("The date is wrong");
  await check(con, "announcements-past", 390);
});
