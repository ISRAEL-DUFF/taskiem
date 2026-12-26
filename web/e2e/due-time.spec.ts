import { expect, test } from "@playwright/test";
import { axe, describe } from "./a11y";

// A time of day for when payment is due (docs/invoices.md): the credit
// terms' own card, an invoice due by a time, and what its page says.
test.use({ bypassCSP: true, viewport: { width: 390, height: 844 } });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

test("credit terms and an invoice, due by a time", async ({ page }) => {
  const stamp = letters();
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Musa Foods ${stamp}`, email: `${stamp}@due.test`, name: "Musa Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);

  await page.goto("/invoices/settings");
  const card = page.getByTestId("credit-terms");
  await card.getByLabel("Same day").check();
  await expect(card.getByTestId("credit-due")).toHaveText("Due the day it is recorded, by the end of the day.");
  await card.getByLabel("No fixed time").check();
  await expect(card.getByText("Due by")).toHaveCount(0);
  await card.getByLabel("Other").check();
  await card.getByLabel("Days", { exact: true }).fill("1");
  await card.getByLabel("A time").check();
  await expect(card.getByLabel("Time (Lagos)")).toHaveValue("17:00");
  await expect(card.getByTestId("credit-due")).toHaveText("Due the day after it is recorded, at 5:00 pm.");
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`credit terms (${scheme})`, vs)).toEqual([]);
    if (process.env["DUE_SHOTS"]) await card.screenshot({ path: `${process.env["DUE_SHOTS"]}/web-terms-${scheme}.png` });
  }
  await card.getByRole("button", { name: "Save credit terms" }).click();
  await expect(card.getByText("Now: 1 day from the day a debt is recorded, by 5:00 pm.")).toBeVisible();
  // Read again, it is as saved.
  await page.reload();
  await expect(card.getByLabel("Time (Lagos)")).toHaveValue("17:00");

  await page.goto("/invoices/new");
  await page.getByLabel("Name", { exact: true }).first().fill("Bisi Ade");
  await page.getByLabel(/^Phone/).first().fill("08031234567");
  await page.getByLabel(/^Amount/).first().fill("25000");
  await expect(page.getByLabel(/^Due by/)).toHaveCount(0);
  await page.getByLabel(/^Due date/).fill("2099-12-25");
  await page.getByLabel(/^Due by/).fill("17:00");
  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByText("Fri 25 December 2099, 5:00 pm")).toBeVisible();
  await expect(page.getByText("25 Dec 2099, 5:00 pm", { exact: true })).toBeVisible();
  if (process.env["DUE_SHOTS"]) await page.screenshot({ path: `${process.env["DUE_SHOTS"]}/web-invoice.png`, fullPage: true });
});
