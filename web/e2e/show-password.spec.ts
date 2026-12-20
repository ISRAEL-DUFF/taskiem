import { expect, test } from "@playwright/test";
import { axe, describe } from "./a11y";

// The eye on a password box (sign-in), on a phone's width and a desk's, in
// both themes. The eye switches the box's
// type only: the value and the autocomplete stay. The box keeps its name,
// the field's label alone, so "Password" still finds one thing.
test.use({ bypassCSP: true });

for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360, 1280])
    test(`the eye shows and hides the password at ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      // The theme is the reader's choice, kept in the browser (theme.ts).
      if (scheme === "dark") await page.addInitScript(() => localStorage.setItem("taskiem-theme", "dark"));
      for (const path of ["/login?with=email"]) {
        await page.goto(path);
        const box = page.getByLabel("Password", { exact: true }).first();
        await expect(box).toHaveAttribute("type", "password");
        const complete = await box.getAttribute("autocomplete");
        await box.fill("correct horse battery");
        const show = page.getByRole("button", { name: "Show password", exact: true }).first();
        await expect(show).toHaveAttribute("aria-pressed", "false");
        // Inside the box's end.
        const b = (await box.boundingBox()) ?? { x: 0, width: 0 };
        const e = (await show.boundingBox()) ?? { x: -1, width: 0 };
        expect(e.x + e.width).toBeLessThanOrEqual(b.x + b.width + 1);
        expect(e.x).toBeGreaterThan(b.x + b.width / 2);
        await show.click();
        await expect(box).toHaveAttribute("type", "text");
        await expect(box).toHaveValue("correct horse battery");
        expect(await box.getAttribute("autocomplete")).toBe(complete);
        // The press stays on the button, not the box.
        const hide = page.getByRole("button", { name: "Hide password", exact: true }).first();
        await expect(hide).toBeFocused();
        await expect(hide).toHaveAttribute("aria-pressed", "true");
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
        const vs = await axe(page);
        expect(vs, describe(path, vs)).toEqual([]);
        await hide.click();
        await expect(box).toHaveAttribute("type", "password");
        await expect(box).toHaveValue("correct horse battery");
      }
    });

test("a shown password is hidden again when the form is sent", async ({ page }) => {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("nobody@e2e.test");
  await page.getByLabel("Password", { exact: true }).fill("not the password at all");
  await page.getByRole("button", { name: "Show password", exact: true }).click();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByLabel("Password", { exact: true })).toHaveAttribute("type", "password");
});

test("signing in still signs in, after the eye", async ({ page }) => {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Show password", exact: true }).click();
  await page.getByRole("button", { name: "Hide password", exact: true }).click();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).not.toHaveURL(/\/login/);
});
