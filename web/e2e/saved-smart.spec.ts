import { expect, test, type Locator, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Smartos on the Saved page (docs/spec/saved-smart-objects.md §5.1, §7,
// §12), against the real server: an account saved as @adeyemi, then a
// person with a phone saved under the same name is offered the group;
// on Group, @adeyemi is a Smarto holding GTB and MTN, each kept under a
// name of its own. Its sheet lists them; taking one out leaves one, and
// that one is offered the name back. For the business's saved things and
// for a person's own, at 360 px, axe in both themes.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

// SCREENSHOT_DIR=... saves screenshots for review.
const shot = async (page: Page, name: string) => {
  if (process.env.SCREENSHOT_DIR) await page.screenshot({ path: `${process.env.SCREENSHOT_DIR}/${name}.png` });
};

async function axeBoth(page: Page, where: string, width: number, name?: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (name) await shot(page, `${name}-${width}-${scheme}`);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

for (const mine of [false, true]) {
  const who = mine ? "a person's own" : "the business's";
  test(`a name taken is offered the group; a Smarto's sheet; the name back, ${who}, at 360 px`, async ({ page }) => {
    test.setTimeout(120_000);
    const width = 360;
    await page.setViewportSize({ width, height: 800 });
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@smart.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const base = mine ? "/v1/me/saved" : "/v1/saved";
    const acct = await page.request.post(base, {
      headers: H,
      data: { kind: "bank_account", name: "adeyemi", title: "Adeyemi", bank_name: "Guaranty Trust Bank", bank_code: "058", account_number: "0123456789" },
    });
    expect(acct.status(), await acct.text()).toBe(201);

    await page.goto("/settings/saved");
    const card = page.getByTestId(mine ? "my-saved" : "saved");
    await expect(card.getByTestId("saved-row")).toHaveCount(1);

    // A person with a phone, saved as @adeyemi too.
    await card.getByTestId("saved-add").click();
    await page.getByRole("button", { name: "Choose a person" }).click();
    const form = page.getByTestId("saved-thing-form");
    await form.getByLabel("Name to call it up by").fill("@adeyemi");
    await form.getByLabel("Title").fill("Adeyemi phone");
    await form.getByLabel("Phone").fill("08031234567");
    await form.getByTestId("saved-thing-save").click();

    // The group offer.
    const offer = page.getByRole("dialog", { name: "Group them under @adeyemi?" });
    await expect(offer).toContainText("@adeyemi is taken by Adeyemi");
    await expect(offer).toContainText("@adeyemi-gtb");
    await expect(offer).toContainText("@adeyemi-mtn");
    await axeBoth(page, "the group offer", width, `smart-${mine ? "mine" : "biz"}-offer`);
    // Choose another name goes back to the form, as it was.
    await offer.getByRole("button", { name: "Choose another name" }).click();
    await expect(form.getByLabel("Name to call it up by")).toHaveValue("@adeyemi");
    await form.getByTestId("saved-thing-save").click();
    await page.getByRole("dialog", { name: "Group them under @adeyemi?" }).getByRole("button", { name: "Group", exact: true }).click();
    await expect(form).toHaveCount(0);

    // @adeyemi is a Smarto now, holding GTB and MTN.
    const row = (name: string): Locator => card.locator(`[data-testid="saved-row"][data-name="${name}"]`);
    await expect(row("adeyemi")).toHaveAttribute("data-kind", "smart");
    await expect(row("adeyemi")).toContainText("@adeyemi · GTB · MTN");
    await expect(row("adeyemi-gtb")).toContainText("Adeyemi");
    await expect(row("adeyemi-mtn")).toContainText("Adeyemi phone");
    await card.getByRole("button", { name: "Smartos" }).click();
    // The notice saying so, let go (if it has not gone by itself), so the
    // screenshots show the page.
    const dismiss = page.locator(".toasts").getByRole("button", { name: "Dismiss" });
    if (await dismiss.count()) await dismiss.click({ timeout: 2000 }).catch(() => {});
    await expect(page.locator(".toast")).toHaveCount(0);
    await expect(card.getByTestId("saved-row")).toHaveCount(1);
    await axeBoth(page, "a Smarto's row", width, `smart-${mine ? "mine" : "biz"}-row`);

    // Its sheet: the parts, each the main one of its kind.
    await row("adeyemi").getByRole("button", { name: "Open @adeyemi" }).click();
    const sheet = page.getByRole("dialog", { name: "@adeyemi" });
    const parts = sheet.getByTestId("smart-part");
    await expect(parts).toHaveCount(2);
    await expect(parts.nth(0)).toContainText("GTB");
    await expect(parts.nth(0)).toContainText("@adeyemi-gtb");
    await expect(parts.nth(0)).toContainText("Main");
    await expect(parts.nth(1)).toContainText("MTN");
    await expect(parts.nth(1)).toContainText("@adeyemi-mtn");
    await axeBoth(page, "a Smarto's sheet", width, `smart-${mine ? "mine" : "biz"}-sheet`);

    // A label renamed.
    await parts.nth(1).getByRole("button", { name: "Rename label MTN" }).click();
    const rename = page.getByRole("dialog", { name: "Rename MTN" });
    await rename.getByLabel("Label").fill("MTN line");
    await rename.getByRole("button", { name: "Save label" }).click();
    await expect(parts.nth(1)).toContainText("MTN line");

    // Taken out: one is left, and offered the name back.
    await parts.nth(1).getByRole("button", { name: "Remove from @adeyemi MTN line" }).click();
    const back = page.getByRole("dialog", { name: "Only @adeyemi-gtb is left in @adeyemi. Give it the name @adeyemi back?" });
    await expect(back).toBeVisible();
    await axeBoth(page, "the name back", width, `smart-${mine ? "mine" : "biz"}-name-back`);
    await back.getByRole("button", { name: "Yes" }).click();
    await expect(sheet).toHaveCount(0);

    // @adeyemi is the account again; the phone kept its own name.
    await expect(card.getByRole("button", { name: "Smartos" })).toHaveCount(0);
    await expect(row("adeyemi")).not.toHaveAttribute("data-kind", "smart");
    await expect(row("adeyemi")).toContainText("@adeyemi · GTBank ••6789");
    await expect(row("adeyemi-mtn")).toContainText("Adeyemi phone");
    await expect(row("adeyemi-gtb")).toHaveCount(0);
    await axeBoth(page, "after the name back", width);
  });
}
