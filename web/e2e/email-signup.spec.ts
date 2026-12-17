import { expect, test } from "@playwright/test";
import { axe, describe } from "./a11y";

// Signing up with an email (EmailSignup, docs/onboarding.md#signup): first
// on /signup and wherever the server cannot send codes to phones, and
// offered when a code did not go. Both themes pass axe and fit a phone.

// axe is put into the page as a script (a11y.ts).
test.use({ bypassCSP: true });

const json = (body: unknown, status = 200) => ({
  status,
  contentType: "application/json",
  body: JSON.stringify(body),
});
const terms = {
  url: "https://taskiem.test/terms",
  terms_version: "2026-10",
  privacy_version: "2026-10",
};

for (const scheme of ["light", "dark"] as const)
  test(`no phone codes: the email form first, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.route("**/v1/signup", (r) => {
      if (r.request().method() === "GET") return r.fulfill(json({ enabled: true, phone_codes: false, terms }));
      return r.fallback();
    });
    let sent: Record<string, unknown> | undefined;
    await page.route("**/v1/signup", (r) => {
      if (r.request().method() !== "POST") return r.fallback();
      sent = r.request().postDataJSON();
      return r.fulfill(json({ tenant_id: "t", user_id: "u", verification_sent: true }, 201));
    });
    await page.goto("/signup");
    const form = page.getByTestId("email-signup");
    await expect(form.getByRole("heading", { name: "Start your business" })).toBeVisible();
    await expect(form).toContainText("We can't send codes to phones yet");
    await expect(page.getByRole("button", { name: "Use my phone number instead" })).toHaveCount(0);
    const vs = await axe(page);
    expect(vs, describe(`the email sign-up (${scheme})`, vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);

    await page.getByLabel("Business name").fill("Ada Provisions");
    await page.getByLabel("Your name").fill("Ada Obi");
    await page.getByLabel("Your email").fill("ada@provisions.test");
    await page.getByLabel("Password", { exact: true }).fill("correct horse battery");
    await page.getByLabel("I sell things").check();
    await page.getByLabel(/I agree to Taskiem's/).check();
    await page.getByRole("button", { name: "Start my business" }).click();
    await page.waitForURL(/\/start$/);
    expect(sent).toEqual({
      tenant: "Ada Provisions",
      name: "Ada Obi",
      email: "ada@provisions.test",
      password: "correct horse battery",
      kinds: ["shop"],
      accept_terms: true,
    });
  });

test("a code that did not go offers the email form, and it goes back to the phone", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: true, phone_codes: true })));
  await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ error: "this server cannot send codes to phones" }, 503)));
  await page.goto("/login");
  // Codes work: the phone screen as ever, no email sign-up until a code fails.
  await expect(page.getByTestId("email-instead")).toHaveCount(0);
  await page.getByLabel("Your phone number").fill("0803 123 4567");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByTestId("email-instead").getByRole("button", { name: "Sign up with your email instead" }).click();
  await expect(page.getByRole("heading", { name: "Start your business" })).toBeVisible();
  await page.getByRole("button", { name: "Use my phone number instead" }).click();
  await expect(page.getByLabel("Your phone number")).toBeVisible();
});

test("email sign-up off: only the phone", async ({ page }) => {
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: false, phone_codes: false })));
  await page.goto("/signup");
  await expect(page.getByLabel("Your phone number")).toBeVisible();
  await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ error: "this server cannot send codes to phones" }, 503)));
  await page.getByLabel("Your phone number").fill("0803 123 4567");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(page.getByTestId("email-instead")).toHaveCount(0);
});

test("/signup opens the email form even when codes reach phones; /login stays the phone", async ({ page }) => {
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: true, phone_codes: true })));
  await page.goto("/signup?start=business");
  await expect(page.getByRole("heading", { name: "Start your business" })).toBeVisible();
  await expect(page.getByTestId("email-signup")).not.toContainText("We can't send codes to phones yet");
  await expect(page.getByRole("link", { name: "Sign in", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Use my phone number instead" }).click();
  await expect(page.getByLabel("Your phone number")).toBeVisible();
  await page.goto("/login");
  await expect(page.getByRole("heading", { name: "Welcome to Taskiem" })).toBeVisible();
});
