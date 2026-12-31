import { randomUUID } from "node:crypto";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The desktop's frame (docs/spec/web-desktop-redesign.md, phase 1): the bar
// over every page (search with Ctrl K, New, the bell), and a list that keeps
// its place while one of its rows is open beside it, from 1360 px wide.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } }); // axe is injected into the page

const H = { "X-Taskiem-Request": "1" };

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Frame Stores", email: `frame-${randomUUID().slice(0, 8)}@frame.test`, name: "Adaeze", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function signIn(page: Page) {
  const r = await page.request.post("/v1/auth/login", { headers: H, data: { email: "owner@e2e.test", password: "correct horse battery" } });
  expect(r.status(), await r.text()).toBe(200);
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
}

const sideways = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);

test("search opens over the page with Ctrl K, by keyboard alone", async ({ page }) => {
  await signUp(page);
  await page.goto("/home");
  const bar = page.getByTestId("deskbar");
  await expect(bar).toBeVisible();
  await axeBoth(page, "the bar over Home");
  expect(await sideways(page)).toBeLessThanOrEqual(0);

  await page.keyboard.press("Control+k");
  const sheet = page.getByRole("dialog", { name: "Search" });
  const box = sheet.getByRole("searchbox", { name: "Search everything" });
  await expect(box).toBeFocused();
  await box.fill("task");
  const first = sheet.getByTestId("search-action").getByRole("button", { name: /Give someone a task/ });
  await expect(first).toBeVisible();
  await axeBoth(page, "search over a page");
  // Down to the first found, and back up to the box.
  await page.keyboard.press("ArrowDown");
  await expect(sheet.locator(".search-group .item").first()).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(box).toBeFocused();
  // An action is done over the page: search gives way to it.
  await sheet.getByTestId("search-action").getByRole("button", { name: /Your tasks/ }).click();
  await expect(sheet).toHaveCount(0);
  await expect(page.getByTestId("action-answer")).toBeVisible();
  await page.getByTestId("action-answer").getByRole("button", { name: "Done" }).click();

  // From the bar, and Esc gives the focus back to it.
  await bar.getByRole("button", { name: "Search everything" }).click();
  await expect(box).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
  await expect(bar.getByRole("button", { name: "Search everything" })).toBeFocused();
});

test("New opens a page with its form, once", async ({ page }) => {
  await signUp(page);
  await page.goto("/home");
  const make = page.getByTestId("deskbar").getByRole("button", { name: "New", exact: true });
  const menu = page.getByRole("list", { name: "Make something new" });
  await expect(menu).toBeHidden();
  await make.focus();
  await page.keyboard.press("Enter");
  await expect(menu).toBeVisible();
  await axeBoth(page, "New, open");
  await page.keyboard.press("Escape");
  await expect(menu).toBeHidden();
  await expect(make).toBeFocused();

  await make.click();
  await menu.getByRole("link", { name: /^Task/ }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  // The address lets go of it, so a reload does not ask again.
  await expect(page).toHaveURL(/\/tasks$/);
  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Tasks" })).toBeVisible();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  // From the page it opens, it opens there.
  await make.click();
  await menu.getByRole("link", { name: /^Task/ }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");

  await make.click();
  await menu.getByRole("link", { name: /^Invoice/ }).click();
  await expect(page).toHaveURL(/\/invoices\/new$/);
});

test("the bar gives way to the chat, and to a phone's own bars", async ({ page }) => {
  await signUp(page);
  await page.goto("/chat");
  await expect(page.getByRole("navigation", { name: "Main" })).toBeVisible();
  await expect(page.getByTestId("deskbar")).toHaveCount(0);
  await page.goto("/home");
  await page.getByTestId("deskbar").getByRole("button", { name: /^Notifications/ }).click();
  await expect(page.getByRole("dialog", { name: "Notifications" })).toBeVisible();
  await page.keyboard.press("Escape");
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.getByTestId("deskbar")).toBeHidden();
  await expect(page.getByRole("link", { name: "Search everything" })).toBeVisible();
});

test("a transaction opens beside the list, which keeps its place and its filters", async ({ page }) => {
  await signIn(page);
  const till = `till-${randomUUID().slice(0, 8)}`;
  for (const [n, kobo] of [["one", 1100000], ["two", 2200000]] as const) {
    const r = await page.request.post("/v1/money/entries", {
      headers: { ...H, "Idempotency-Key": randomUUID() },
      data: { kind: "cash", direction: "in", amount_kobo: kobo, description: `Beside ${n}`, channel: till },
    });
    expect(r.status(), await r.text()).toBe(201);
  }
  await page.goto(`/money/transactions?channel=${till}`);
  const rows = page.getByTestId("tx-row");
  await expect(rows).toHaveCount(2);
  const panel = page.getByRole("region", { name: "The open transaction" });
  await expect(panel).toHaveCount(0);

  // A click: beside the list, whose filter stays, on an address of its own.
  await rows.filter({ hasText: "Beside one" }).getByRole("link").click();
  await expect(panel.getByRole("heading", { level: 1, name: "Beside one" })).toBeVisible();
  await expect(page).toHaveURL(new RegExp(`/money/transactions/[^/?]+\\?channel=${till}$`));
  await expect(rows).toHaveCount(2);
  await expect(rows.filter({ hasText: "Beside one" }).getByRole("link")).toHaveAttribute("aria-current", "true");
  expect(await sideways(page)).toBeLessThanOrEqual(0);
  await axeBoth(page, "a transaction beside the list");

  // Another takes its place; Back is the one before, then the list alone.
  await rows.filter({ hasText: "Beside two" }).getByRole("link").click();
  await expect(panel.getByTestId("tx-hero")).toContainText("+₦22,000");
  await page.goBack();
  await expect(panel.getByTestId("tx-hero")).toContainText("+₦11,000");
  await page.goBack();
  await expect(panel).toHaveCount(0);
  await expect(rows).toHaveCount(2);

  // By keyboard: Enter goes to it, Esc closes it and comes back to the row.
  const two = rows.filter({ hasText: "Beside two" }).getByRole("link");
  await two.focus();
  await page.keyboard.press("Enter");
  await expect(panel).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(panel).toHaveCount(0);
  await expect(two).toBeFocused();
  await expect(page).toHaveURL(new RegExp(`/money/transactions\\?channel=${till}$`));

  // A link to one opens it beside the list too; a smaller window has its page.
  await two.click();
  await expect(panel).toBeVisible();
  await page.reload();
  await expect(panel.getByTestId("tx-hero")).toContainText("+₦22,000");
  await page.setViewportSize({ width: 1280, height: 900 });
  await expect(panel).toHaveCount(0);
  await expect(page.getByRole("heading", { level: 1, name: "Beside two" })).toBeVisible();
  await expect(rows).toHaveCount(0);
  await page.getByRole("link", { name: "Back to Transactions" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Transactions" })).toBeVisible();
});
