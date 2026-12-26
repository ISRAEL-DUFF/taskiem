import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16),
// against the real server: "/smarto" offered as it is typed, New Smarto
// with one thing known, its card with tiles, something added from a tile,
// a payment started from its Pay button, and "/smarto delete" after a Yes.
// At 360 px, axe in both themes.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

async function both(page: Page, where: string, width: number) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    // SCREENSHOT_DIR=... saves screenshots for review.
    if (process.env.SCREENSHOT_DIR) await page.screenshot({ path: `${process.env.SCREENSHOT_DIR}/smarto-${where.replaceAll(" ", "-")}-${scheme}.png` });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

test("a Smarto seen, made, added to, used and removed in the chat, at 360 px", async ({ page }) => {
  test.setTimeout(60_000);
  const width = 360;
  await page.setViewportSize({ width, height: 800 });
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@smarto.test`, name: "Ada Obi", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  await page.goto("/chat?with=taskiem");
  const box = page.locator("#taskiem-text");
  const list = page.getByTestId("mention-list");
  const cards = page.getByTestId("smarto-card");

  // Typed: all of them, and New Smarto. None yet.
  await box.fill("/smarto");
  await expect(list).toContainText("Your Smartos");
  await expect(list).toContainText("New Smarto");
  await both(page, "typed", width);
  await box.press("Enter");
  await expect(cards.last()).toContainText("No Smarto yet");

  // New Smarto: a name and one thing known.
  await cards.last().getByRole("button", { name: "New Smarto" }).click();
  const sheet = page.getByTestId("smarto-new");
  await sheet.getByTestId("smarto-name").fill("Tunde");
  await expect(sheet).toContainText("@tunde");
  await sheet.getByRole("button", { name: "Save Smarto" }).click();
  await expect(sheet).toContainText("Fill in one thing you know about them");
  await sheet.getByRole("button", { name: "Add phone" }).click();
  await sheet.getByTestId("smarto-detail").fill("0803");
  await sheet.getByRole("button", { name: "Done" }).click();
  await expect(sheet).toContainText("Type the whole phone number");
  await sheet.getByTestId("smarto-detail").fill("08031234567");
  await sheet.getByRole("button", { name: "Done" }).click();
  await expect(sheet.getByRole("button", { name: "••4567 Phone" })).toBeVisible();
  await both(page, "new", width);
  await sheet.getByRole("button", { name: "Save Smarto" }).click();
  await expect(sheet).toHaveCount(0);

  // Its card, said as "/smarto tunde".
  const one = cards.last();
  await expect(one).toHaveAttribute("data-view", "one");
  await expect(one).toContainText("@tunde");
  await expect(one.getByRole("button", { name: /4567 Phone$/ })).toBeVisible();

  // An account added from its dashed tile: the card says it.
  await one.getByRole("button", { name: "Add account" }).click();
  const add = page.getByTestId("smarto-add");
  await expect(add.getByTestId("smarto-bank")).toBeEnabled();
  await add.getByTestId("smarto-bank").selectOption({ label: "Guaranty Trust Bank" });
  await add.getByTestId("smarto-detail").fill("0123456789");
  await add.getByRole("button", { name: "Add to @tunde" }).click();
  await expect(add).toHaveCount(0);
  await expect(one.getByRole("button", { name: /6789 Account$/ })).toBeVisible();
  await both(page, "one", width);

  // Pay starts the sentence, the caret where the amount goes.
  await one.getByRole("button", { name: "Pay Tunde" }).click();
  await expect(box).toHaveValue("Send ₦ to @tunde");
  await expect(list).toHaveCount(0);
  await page.keyboard.type("5000");
  await expect(box).toHaveValue("Send ₦5000 to @tunde");

  // Its own sheet, from "/smarto edit tunde".
  await box.fill("/smarto edit tunde");
  await box.press("Enter");
  const smart = page.getByTestId("smart-sheet");
  await expect(smart.getByTestId("smart-part")).toHaveCount(2);
  await both(page, "edit", width);
  await smart.getByTestId("smart-add-new").click();
  await page.getByTestId("smarto-add").getByRole("button", { name: "Add email" }).click();
  await page.getByTestId("smarto-detail").fill("tunde@bello.test");
  await page.getByRole("button", { name: "Add to @tunde" }).click();
  await expect(smart.getByTestId("smart-part")).toHaveCount(3);
  // Called something else: its cards, those said before too, say so.
  await smart.getByTestId("smart-rename").click();
  const named = page.getByTestId("smart-name");
  await expect(named.getByLabel("Title")).toHaveValue("Tunde");
  await both(page, "rename", width);
  await named.getByLabel("Title").fill("Tunde Bello");
  await named.getByLabel("Name to call it up by").fill("tunde-bello");
  await named.getByRole("button", { name: "Save" }).click();
  await expect(named).toHaveCount(0);
  await smart.getByRole("button", { name: "Close" }).click();
  for (const x of await cards.filter({ hasText: "@tunde" }).all()) await expect(x).toContainText("@tunde-bello");

  // Listed, and opened from its row.
  await box.fill("/smarto");
  await box.press("Enter");
  await expect(cards.last().getByTestId("smarto-row")).toHaveCount(1);
  await both(page, "list", width);
  await cards.last().getByTestId("smarto-row").click();
  await expect(cards.last()).toHaveAttribute("data-view", "one");

  // Removed after a Yes; what it held stays saved.
  await box.fill("/smarto delete tunde bello");
  await box.press("Enter");
  await page.getByRole("button", { name: /^Yes/ }).last().click();
  // The cards already in the chat say it is gone.
  await expect(cards.last()).toContainText("The Smarto @tunde-bello has been removed.");
  await expect(async () => {
    const got = (await (await page.request.get("/v1/saved")).json()) as { saved: { kind: string }[] };
    expect(got.saved.filter((x) => x.kind === "smart")).toHaveLength(0);
    expect(got.saved.length).toBeGreaterThanOrEqual(3);
  }).toPass();
});
