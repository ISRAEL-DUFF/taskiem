import { expect, test } from "@playwright/test";
import { axe, describe } from "./a11y";

// Signing up with an email (EmailSignup, docs/onboarding.md#signup): the
// phone is the way in, and "Sign up your business with email" beside "Sign in with email"
// opens the email form when the server takes it. Both themes pass axe and
// fit a phone.

// axe is put into the page as a script (a11y.ts).
test.use({ bypassCSP: true });

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const terms = { url: "https://taskiem.test/terms", terms_version: "2026-11", privacy_version: "2026-10" };

for (const scheme of ["light", "dark"] as const)
  test(`the phone first, Sign up your business with email beside it, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    let sent: Record<string, unknown> | undefined;
    await page.route("**/v1/signup", (r) => {
      if (r.request().method() === "GET") return r.fulfill(json({ enabled: true, phone_codes: true, terms }));
      sent = r.request().postDataJSON();
      return r.fulfill(json({ tenant_id: "t", user_id: "u", verification_sent: true }, 201));
    });
    await page.goto("/signup");
    await expect(page.getByLabel("Your phone number")).toBeVisible();
    await page.getByRole("link", { name: "Sign up your business with email" }).click();
    await expect(page).toHaveURL(/\/signup\?with=email$/);
    const form = page.getByTestId("email-signup");
    await expect(form.getByRole("heading", { name: "Start your business" })).toBeVisible();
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
      terms_version: "2026-11", // what was on the screen
      privacy_version: "2026-10",
    });
  });

test("the email form goes back to the phone", async ({ page }) => {
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: true, phone_codes: true })));
  await page.goto("/login");
  await page.getByRole("link", { name: "Sign up your business with email" }).click();
  await expect(page.getByRole("heading", { name: "Start your business" })).toBeVisible();
  await page.getByRole("button", { name: "Use my phone number instead" }).click();
  await expect(page.getByLabel("Your phone number")).toBeVisible();
});

test("email sign-up off: no Sign up your business with email", async ({ page }) => {
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: false, phone_codes: true })));
  await page.goto("/signup");
  await expect(page.getByLabel("Your phone number")).toBeVisible();
  await expect(page.getByRole("link", { name: "Sign in with email" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Sign up your business with email" })).toHaveCount(0);
});

test("/signup?with=email opens the email form directly", async ({ page }) => {
  await page.route("**/v1/signup", (r) => r.fulfill(json({ enabled: true, phone_codes: true })));
  await page.goto("/signup?with=email");
  await expect(page.getByRole("heading", { name: "Start your business" })).toBeVisible();
});
