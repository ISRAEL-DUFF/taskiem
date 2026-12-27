import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Taskiem's own staff in the console, on the real server
// (docs/operator-console.md): a Support person sees what their role gives
// and asks for a business to be suspended; an Owner approves it. WebAuthn
// needs a host name, so this browses localhost.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const base = "http://localhost:18080";
const stamp = Date.now().toString(36);

function database(): string {
  const db = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!db) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return db.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}

function sql(text: string): string {
  return execFileSync("psql", [database(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

/** A one-time enrolment link, as the CLI prints it. */
function invite(email: string, roles: string): string {
  const out = execFileSync(fileURLToPath(new URL("../../bin/taskiem-e2e", import.meta.url)), ["operators", "add", email, "--role", roles], {
    encoding: "utf8",
    env: { ...process.env, TASKIEM_DATABASE_URL: database(), TASKIEM_PUBLIC_URL: base },
  });
  const link = out.match(/https?:\/\/\S+#\S+/)?.[0];
  if (!link) throw new Error(out);
  return link;
}

async function enrol(browser: Browser, link: string, width: number): Promise<Page> {
  const ctx = await browser.newContext({ viewport: { width, height: 900 } });
  const page = await ctx.newPage();
  const cdp = await ctx.newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: { protocol: "ctap2", transport: "internal", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  await page.goto(link);
  await page.getByLabel("Name for this passkey").fill("Virtual key");
  await page.getByRole("button", { name: "Create passkey" }).click();
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  return page;
}

async function check(page: Page, where: string, width: number) {
  const found: string[] = [];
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

let shop = "";
let support: Page;
let owner: Page;

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Balogun Phones ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  support = await enrol(browser, invite(`bola-${stamp}@taskiem.test`, "support"), 390);
  owner = await enrol(browser, invite(`ada-${stamp}@taskiem.test`, "owner"), 1280);
});

test("Support asks for a business to be suspended, and an Owner approves", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  const card = support.getByTestId("ops-suspend");
  await expect(card.getByRole("heading", { name: "Ask to suspend this business" })).toBeVisible();
  await expect(card.getByRole("button", { name: "Ask with passkey" })).toBeDisabled();
  await card.getByLabel(/^Why/).fill("Three buyers paid and got nothing");
  await check(support, "ask", 390);
  await card.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(support.getByText("Asked. A Moderator or an Owner decides.")).toBeVisible();
  expect(sql(`SELECT status FROM tenants WHERE id = '${shop}'`)).toBe("active");

  // Theirs to take back, never to approve.
  await support.goto(`${base}/ops/requests`);
  const mine = support.getByTestId("ops-request").filter({ hasText: stamp });
  await expect(mine.getByText("Asked by you")).toBeVisible();
  await expect(mine.getByRole("button", { name: "Take it back with passkey" })).toBeVisible();
  await expect(mine.getByRole("button", { name: "Approve with passkey" })).toHaveCount(0);
  await check(support, "requests-mine", 390);

  await owner.goto(`${base}/ops/requests`);
  const theirs = owner.getByTestId("ops-request").filter({ hasText: stamp });
  await expect(theirs.getByText("Three buyers paid and got nothing")).toBeVisible();
  await expect(theirs.getByRole("button", { name: "Refuse with passkey" })).toBeDisabled();
  await check(owner, "requests", 1280);
  await theirs.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(owner.getByText("Approved and done.")).toBeVisible();
  expect(sql(`SELECT status FROM tenants WHERE id = '${shop}'`)).toBe("suspended");
  await owner.getByRole("button", { name: "Decided" }).click();
  await expect(owner.getByTestId("ops-request").filter({ hasText: stamp }).getByText(/^Approved by ada-/)).toBeVisible();

  // An Owner resumes it themselves.
  await owner.goto(`${base}/ops/tenants/${shop}`);
  await owner.getByTestId("ops-suspend").getByLabel(/^Reason/).fill("They refunded everyone");
  owner.once("dialog", (d) => void d.accept());
  await owner.getByRole("button", { name: "Resume with passkey" }).click();
  await expect(owner.getByTestId("ops-tenant-status")).toHaveText("active");
});
