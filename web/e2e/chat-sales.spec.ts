import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";
import { K, salesStandIn } from "./salesfixture";

// A chat's sales (invoices-and-money-log.md §6.8, "A sale's words"): ⋯ ›
// Sales in a link both ways with its note, the list landing on the side
// with the newest activity behind the Sales | Purchases switch, and a
// purchase's page worded from the buyer's side. The server's sales
// answers are stood in for; the rest is the real server's.
test.use({ bypassCSP: true });

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

for (const width of [1280, 390]) {
  test(`a link both ways: ⋯ › Sales, the purchases first, a purchase worded from the buyer's side (${width} px)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await salesStandIn(page);
    await page.goto(`/chat?with=${K}`);
    await page.getByRole("button", { name: "More about this conversation" }).click();
    const sales = page.getByTestId("chat-sales");
    await expect(sales).toContainText("2 sales · 3 purchases");
    await sales.click();

    await expect(page.getByRole("heading", { level: 1 })).toHaveText("With ismarty");
    await expect(page.getByTestId("sales-sub")).toHaveText("2 sales · 3 purchases since November 2026");
    await expect(page.getByRole("button", { name: "Purchases" })).toHaveAttribute("aria-pressed", "true");
    await expect(page.getByTestId("sales-totals")).toContainText("You still owe");
    await expect(page.getByText("PO-0012 · their INV-0001 · 13 Dec")).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await axeBoth(page, "the purchases");
    await page.getByRole("button", { name: "Sales", exact: true }).click();
    await expect(page.getByTestId("sales-totals")).toContainText("Their credit with you");
    await expect(page.getByText("P-NT5A5Y · INV-0004 · 11 Nov")).toBeVisible();
    await page.getByRole("button", { name: "Purchases" }).click();

    await page.getByText("1 × Ear Cleaner").click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Purchase order PO-0012");
    const steps = page.getByTestId("sale-steps");
    for (const w of ["You ordered", "ismarty billed you", "You paid ₦8,000", "Their invoice", "INV-0001", "Their receipt", "RCT-2026-0005"]) {
      await expect(steps).toContainText(w);
    }
    await expect(page.getByTestId("sale-end")).toHaveText("You still owe ₦17,000");
    await expect(page.getByRole("link", { name: "View bill INV-0001" })).toHaveAttribute("href", "/bills/b1");
    await expect(page.getByTestId("sale-see-in-chat")).toHaveAttribute("href", `/chat?with=${K}&msg=m3`);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await axeBoth(page, "a purchase");
  });
}
