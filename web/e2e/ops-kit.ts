import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { expect, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// What the operator console's specs share: the database, a member of staff
// with a passkey, and a look at a page in light and dark.
// WebAuthn needs a host name, so they browse localhost.
export const base = "http://localhost:18080";
function database(): string {
  const db = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!db) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return db.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}
export const sql = (text: string) => execFileSync("psql", [database(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();

export function invite(email: string, roles: string): string {
  const out = execFileSync(fileURLToPath(new URL("../../bin/taskiem-e2e", import.meta.url)), ["operators", "add", email, "--role", roles], {
    encoding: "utf8",
    env: { ...process.env, TASKIEM_DATABASE_URL: database(), TASKIEM_PUBLIC_URL: base },
  });
  const link = out.match(/https?:\/\/\S+#\S+/)?.[0];
  if (!link) throw new Error(out);
  return link;
}

export async function enrol(browser: Browser, link: string, width: number): Promise<Page> {
  const ctx = await browser.newContext({ viewport: { width, height: 900 }, deviceScaleFactor: 2 });
  const page = await ctx.newPage();
  const cdp = await ctx.newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: { protocol: "ctap2", transport: "internal", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  await page.goto(link);
  await page.getByLabel("Name for this passkey").fill("Virtual key");
  await page.getByRole("button", { name: "Create passkey" }).click();
  await expect(page.getByRole("navigation", { name: "Operator console", includeHidden: true })).toBeAttached();
  return page;
}

/** Home, with everything that waits shown, not only the first few. */
export async function allNeeds(page: Page) {
  await expect(page.locator(".ops-needs").locator("li, .empty-state").first()).toBeVisible();
  const more = page.getByRole("button", { name: /^Show \d+ more$/ });
  if (await more.isVisible()) await more.click();
}

export async function check(page: Page, where: string, width: number) {
  const found: string[] = [];
  await page.evaluate(() => window.scrollTo(0, 0));
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((s) => document.documentElement.setAttribute("data-theme", s), scheme);
    const vs = await axe(page);
    if (vs.length) found.push(describe(`${where} (${scheme})`, vs));
    if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/${where}-${width}-${scheme}.png`, fullPage: true });
  }
  await page.evaluate(() => document.documentElement.setAttribute("data-theme", "light"));
  expect(found, found.join("\n\n")).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

