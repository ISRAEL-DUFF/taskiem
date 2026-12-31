import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The side menu in groups by business area (lib/navGroups.ts): each heading
// folds its group, the choice is kept in this browser, and the group of the
// page on screen is open.

// axe is injected into the page; the browser starts with no folds kept
// (playwright.config.ts unfolds Build for the other specs).
test.use({ bypassCSP: true, storageState: { cookies: [], origins: [] } });

const H = { "X-Taskiem-Request": "1" };

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: {
      tenant: "Glow Naija Store",
      email: `menu-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@menu.test`,
      name: "Adaeze",
      password: "correct horse battery",
    },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function noAxe(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
}

test("the menu is in groups that fold, remembered, with the current page's group open", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await signUp(page);
  await page.goto("/home");
  const nav = page.getByRole("navigation", { name: "Main" });
  // At the top, with no heading.
  for (const name of ["Home", "Chat", "Tasks", "Approvals"]) await expect(nav.getByRole("link", { name, exact: true })).toBeVisible();
  await expect(nav.getByRole("button", { name: "More" })).toHaveCount(0);
  const heading = (name: string) => nav.getByRole("button", { name, exact: true });
  // Areas open; Build and Settings folded at first.
  await expect(heading("Money")).toHaveAttribute("aria-expanded", "true");
  await expect(nav.getByRole("link", { name: "Invoices" })).toBeVisible();
  await expect(heading("Build")).toHaveAttribute("aria-expanded", "false");
  await expect(nav.getByRole("link", { name: "Workflows" })).toBeHidden();
  // Forms is under Build, not Selling.
  await expect(nav.getByRole("link", { name: "Forms", exact: true })).toBeHidden();
  await expect(heading("Settings")).toHaveAttribute("aria-expanded", "false");
  // E-commerce is off for a new business: no heading at all.
  await expect(heading("E-commerce")).toHaveCount(0);

  // By keyboard: Build opens, Money folds.
  await heading("Build").focus();
  await page.keyboard.press("Enter");
  await expect(heading("Build")).toHaveAttribute("aria-expanded", "true");
  await expect(nav.getByRole("link", { name: "Workflows" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Forms", exact: true })).toBeVisible();
  await heading("Money").click();
  await expect(nav.getByRole("link", { name: "Invoices" })).toBeHidden();
  await noAxe(page, "the menu with Build open and Money folded");

  // Kept in this browser.
  await page.reload();
  await expect(heading("Build")).toHaveAttribute("aria-expanded", "true");
  await expect(heading("Money")).toHaveAttribute("aria-expanded", "false");

  // The group of the page on screen is open, though folded before.
  await page.goto("/settings/areas");
  // Settings has a menu of its own beside the page: one lit row here says so.
  await expect(heading("Settings")).toHaveCount(0);
  await expect(nav.getByRole("link", { name: "Settings", exact: true })).toHaveClass(/active/);
  await expect(page.getByRole("navigation", { name: "Settings" }).getByRole("link", { name: "What your business uses" })).toHaveAttribute("aria-current", "page");
  await page.goto("/invoices");
  await expect(heading("Money")).toHaveAttribute("aria-expanded", "true");
  // It still folds while there.
  await heading("Money").click();
  await expect(nav.getByRole("link", { name: "Invoices" })).toBeHidden();
});

test("a group with nothing to show has no heading", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await signUp(page);
  const r = await page.request.put("/v1/settings/areas", {
    headers: H,
    data: { areas: { storefront: false, orders: false, stock: false, links: false, money: false }, confirm: true },
  });
  expect(r.status(), await r.text()).toBe(200);
  await page.goto("/home");
  const nav = page.getByRole("navigation", { name: "Main" });
  await expect(nav.getByRole("link", { name: "Orders" })).toHaveCount(0);
  await expect(nav.getByRole("link", { name: "Invoices" })).toHaveCount(0);
  await expect(nav.getByRole("button", { name: "E-commerce", exact: true })).toHaveCount(0);
  // Pay people and Payroll keep Money's heading: they need no area.
  await expect(nav.getByRole("button", { name: "Money", exact: true })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Pay people" })).toBeVisible();
});

test("on a phone the drawer has the same groups, with headings big enough to tap", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signUp(page);
  await page.goto("/home");
  await page.getByRole("button", { name: "Open menu" }).click();
  const nav = page.getByRole("navigation", { name: "Main" });
  const build = nav.getByRole("button", { name: "Build", exact: true });
  await expect(build).toBeVisible();
  expect((await build.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(44);
  await build.click();
  await expect(nav.getByRole("link", { name: "Workflows" })).toBeVisible();
  await noAxe(page, "the drawer with Build open");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

test("in the rail of icons a heading is its icon and still folds its group", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await signUp(page);
  // The chat shrinks the menu to the builder's rail.
  await page.goto("/chat");
  const nav = page.getByRole("navigation", { name: "Main" });
  const build = nav.getByRole("button", { name: "Build", exact: true });
  await expect(build).toBeVisible();
  expect((await build.boundingBox())?.width ?? 0).toBeLessThanOrEqual(48);
  await build.click();
  await expect(build).toHaveAttribute("aria-expanded", "true");
  await expect(nav.getByRole("link", { name: "Workflows" })).toBeVisible();
});
