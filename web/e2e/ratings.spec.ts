import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Ratings (docs/spec/mobile-app-look.md, "Ratings"): a business's own page
// of them, opened from Settings and from a new rating's notification. The
// empty page is the real server's; the ratings are stood in for
// (api/ratings_test.go gives real ones and reports them). Set RATINGS_SHOTS
// to a folder to keep screenshots.
test.use({ bypassCSP: true, reducedMotion: "reduce" });

const shots = process.env.RATINGS_SHOTS;
const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });

const RATINGS = [
  { id: "0192e2e0-0000-7000-8000-0000000000c1", stars: 5, words: "The rice came hot and they packed it well. I will order again for my mother's birthday.", name: "Chidi O.", items: [{ name: "Jollof rice", stars: 5 }, { name: "Chapman", stars: 4 }], date: "2026-12-30" },
  { id: "0192e2e0-0000-7000-8000-0000000000c2", stars: 4, items: [], date: "2026-12-29" },
  { id: "0192e2e0-0000-7000-8000-0000000000c3", stars: 1, words: "Very rude words.", name: "Tola", items: [], date: "2026-12-27", review: "pending" },
];

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: { "X-Taskiem-Request": "1" },
    data: { tenant: "Iya Basira Kitchen", email: `rt-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@ratings.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function looks(page: Page, where: string) {
  const found: string[] = [];
  for (const width of [390, 360, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    for (const scheme of ["light", "dark"] as const) {
      await page.evaluate((t) => {
        if (t === "dark") document.documentElement.dataset.theme = "dark";
        else delete document.documentElement.dataset.theme;
      }, scheme);
      await page.waitForTimeout(150);
      const vs = await axe(page);
      if (vs.length) found.push(describe(`${where} (${scheme}, ${width}px)`, vs));
      if (shots) await page.screenshot({ path: `${shots}/${where}-${width}-${scheme}.png`, fullPage: true });
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
  }
  await page.setViewportSize({ width: 390, height: 900 });
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(found, found.join("\n\n")).toEqual([]);
}

test("Settings opens the ratings: none yet, then the average and each one; stars alone name no one; one is reported and hidden", async ({ page }) => {
  await signUp(page);
  await page.goto("/settings");
  await page.getByRole("link", { name: /^Ratings/ }).first().click();
  await expect(page).toHaveURL(/\/ratings$/);
  await expect(page.getByText("No ratings yet. People are asked a day after their order arrives.")).toBeVisible();
  await looks(page, "ratings-none");

  let reported: unknown;
  let list: unknown[] = RATINGS;
  await page.route(/\/v1\/ratings$/, (route) => route.fulfill(json({ rating_avg: 4.52, rating_count: 12, ratings: list })));
  await page.route(/\/v1\/ratings\/[^/]+\/report$/, (route) => {
    reported = route.request().postDataJSON();
    list = RATINGS.map((x, i) => (i === 0 ? { ...x, review: "pending" } : x));
    return route.fulfill(json({ words: "Thank you. It's hidden while Taskiem looks at it." }));
  });
  await page.reload();
  await expect(page.getByTestId("ratings-hero")).toContainText("4.5");
  await expect(page.getByTestId("ratings-hero")).toContainText("12 ratings");
  const rows = page.getByTestId("rating");
  await expect(rows).toHaveCount(3);
  await expect(rows.nth(0)).toContainText("Chidi O.");
  await expect(rows.nth(0)).toContainText("Jollof rice 5 stars · Chapman 4 stars");
  await expect(rows.nth(1)).toContainText("Stars only, no name");
  await expect(rows.nth(2)).toContainText("Hidden while Taskiem looks at it");
  await expect(rows.nth(2).getByRole("button", { name: /Report/ })).toHaveCount(0);
  await looks(page, "ratings");

  await rows.nth(0).getByRole("button", { name: /Report/ }).click();
  const sheet = page.getByTestId("rating-report-sheet");
  await expect(page.getByTestId("rating-report-send")).toBeDisabled();
  await sheet.getByText("Personal details in it").click();
  await looks(page, "ratings-report");
  await page.getByTestId("rating-report-send").click();
  await expect(sheet).toHaveCount(0);
  await expect(rows.nth(0)).toContainText("Hidden while Taskiem looks at it");
  expect(reported).toEqual({ reason: "Personal details in it" });
});
