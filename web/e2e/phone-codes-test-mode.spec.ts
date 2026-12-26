import { expect, test } from "@playwright/test";
import { axe, describe } from "./a11y";

// Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
// docs/messages.md): the way in shows a code the server answered in a
// "Test mode" note with Fill in, and says when it went to the Taskiem chat;
// no "Send by SMS instead". Both themes pass axe and fit a phone.

// axe is put into the page as a script (a11y.ts).
test.use({ bypassCSP: true });

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

for (const scheme of ["light", "dark"] as const)
  test(`the way in, test mode: the code shown and filled in, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    let verified: unknown;
    await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ sent_via: "test", test_code: "482913", expires_in: 600 }, 202)));
    await page.route("**/v1/auth/phone/verify", (r) => {
      verified = r.request().postDataJSON();
      return r.fulfill(json({ status: "new", ticket: "t", expires_in: 900 }));
    });
    await page.goto("/login");
    await page.getByLabel("Your phone number").fill("0803 123 4567");
    await page.getByRole("button", { name: "Continue" }).click();
    await expect(page.getByRole("heading", { name: "Enter the code" })).toBeVisible();
    await expect(page.getByRole("status")).toHaveText("We didn’t text +234 803 123 4567: this is a test server.");
    const note = page.getByTestId("test-code");
    await expect(note).toHaveText(/Test mode: your code is 482913/);
    await expect(page.getByRole("button", { name: "Send by SMS instead" })).toHaveCount(0);
    const vs = await axe(page);
    expect(vs, describe(`the test mode code (${scheme})`, vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
    await note.getByRole("button", { name: "Fill in the code" }).click();
    await expect(page.getByLabel("6-digit code")).toHaveValue("482913");
    await page.getByRole("button", { name: "Continue" }).click();
    await expect(page.getByRole("heading", { name: "Make your account" })).toBeVisible();
    expect(verified).toMatchObject({ code: "482913" });
  });

for (const scheme of ["light", "dark"] as const)
  test(`the way in, test mode: sent to the Taskiem chat, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ sent_via: "taskiem_chat", expires_in: 600 }, 202)));
    await page.goto("/login");
    await page.getByLabel("Your phone number").fill("0803 123 4567");
    await page.getByRole("button", { name: "Continue" }).click();
    await expect(page.getByRole("status")).toHaveText("We sent your code to your Taskiem chat. Open it on a phone or computer where you’re signed in.");
    await expect(page.getByTestId("test-code")).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Send by SMS instead" })).toHaveCount(0);
    const vs = await axe(page);
    expect(vs, describe(`sent to the Taskiem chat (${scheme})`, vs)).toEqual([]);
  });
