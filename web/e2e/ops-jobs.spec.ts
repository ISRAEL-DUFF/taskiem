import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// Background jobs (docs/operator-console.md#background-jobs) on the real
// server, whose own jobs run: the ones that stopped are put in beside them.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
let eng: Page;
let wide: Page;
let sup: Page;

test.beforeAll(async ({ browser }) => {
  sql(`INSERT INTO background_jobs (job, last_ok_at, last_error, error_at) VALUES ('read_replica', now() - interval '3 hours', 'connection refused', now())
    ON CONFLICT (job) DO UPDATE SET last_ok_at = EXCLUDED.last_ok_at, last_error = EXCLUDED.last_error, error_at = now(), off_at = NULL, off_by = NULL, off_why = NULL`);
  sql(`INSERT INTO background_jobs (job, last_ok_at) VALUES ('backup', now() - interval '20 hours') ON CONFLICT (job) DO UPDATE SET last_ok_at = EXCLUDED.last_ok_at`);
  sql(`INSERT INTO background_jobs (job, some_failed, some_error, some_at) VALUES ('push', 2, 'the push service did not answer', now())
    ON CONFLICT (job) DO UPDATE SET some_failed = 2, some_error = EXCLUDED.some_error, some_at = now()`);
  eng = await enrol(browser, invite(`j-eng-${stamp}@taskiem.test`, "engineer"), 390);
  wide = await enrol(browser, invite(`j-two-${stamp}@taskiem.test`, "engineer"), 1280);
  sup = await enrol(browser, invite(`j-sup-${stamp}@taskiem.test`, "support"), 390);
});

test.afterAll(() => {
  sql(`DELETE FROM background_jobs WHERE job IN ('read_replica', 'backup')`);
  sql(`UPDATE background_jobs SET some_failed = 0, some_error = NULL, some_at = NULL WHERE job = 'push'`);
});

test("an Engineer sees which job stopped and why, and says one was switched off", async () => {
  await eng.goto(`${base}/ops/home`);
  await allNeeds(eng);
  await eng.getByRole("link", { name: /background jobs? ha(s|ve) stopped/ }).click();
  const trouble = (p: Page) => p.getByTestId("ops-job-trouble");
  const replica = trouble(eng).filter({ hasText: "Asking the second database" });
  await expect(replica).toContainText("It last finished a round 3 hours ago");
  await expect(replica).toContainText("connection refused");
  await expect(trouble(eng).filter({ hasText: "Sending notifications" })).toContainText("failed for 2 businesses");
  await expect(eng.getByTestId("ops-kept")).toContainText("Last good backup");
  await expect(eng.getByRole("table", { name: "Queues" })).toContainText("Keeping up");
  await wide.goto(`${base}/ops/jobs`);
  await expect(trouble(wide).first()).toBeVisible();
  await check(eng, "jobs", 390);
  await wide.locator("details.ops-jobs-group").filter({ hasText: "Taskiem itself" }).locator("summary").click();
  await check(wide, "jobs", 1280);

  // Support sees that it stopped, not why.
  await sup.goto(`${base}/ops/jobs`);
  await expect(trouble(sup).filter({ hasText: "Asking the second database" })).toBeVisible();
  await expect(sup.getByText("connection refused")).toHaveCount(0);
  await expect(sup.getByRole("button", { name: "It was switched off on purpose" })).toHaveCount(0);

  await replica.getByRole("button", { name: "It was switched off on purpose" }).click();
  await replica.getByLabel("Why").fill("We gave the second database up");
  await replica.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(replica).toHaveCount(0);
  await eng.locator("details.ops-jobs-group").filter({ hasText: "Taskiem itself" }).locator("summary").click();
  await expect(eng.getByRole("row", { name: /Asking the second database/ })).toContainText("We gave the second database up");
  await check(eng, "jobs-off", 390);
  expect(sql(`SELECT off_why FROM background_jobs WHERE job = 'read_replica'`)).toBe("We gave the second database up");
});
