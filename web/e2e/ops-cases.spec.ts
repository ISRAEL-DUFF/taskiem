import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Support cases on the real server (docs/operator-console.md#support-cases):
// someone asks in Help, Support answers, they read it and write again, and
// staff keep notes and write down a case for someone with no account.
// WebAuthn needs a host name, so this browses localhost.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const base = "http://localhost:18080";
const stamp = Date.now().toString(36);

function database(): string {
  const db = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!db) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return db.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}
const sql = (text: string) => execFileSync("psql", [database(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();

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

async function check(page: Page, where: string, width: number) {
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

let support: Page;
let engineer: Page;
let person: Page;
let shop = "";

test.beforeAll(async ({ browser }) => {
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Kemi Fabrics ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  support = await enrol(browser, invite(`tola-${stamp}@taskiem.test`, "support"), 390);
  engineer = await enrol(browser, invite(`emeka-${stamp}@taskiem.test`, "engineer"), 1280);
  person = await (await browser.newContext({ viewport: { width: 390, height: 800 }, deviceScaleFactor: 2, bypassCSP: true })).newPage();
});

const asked = `Order K-${stamp} was never sent`;

test("someone asks for help and sees when it is answered", async () => {
  await person.goto(`${base}/login?with=email`);
  await person.getByLabel("Email").fill("owner@e2e.test");
  await person.getByLabel("Password").fill("correct horse battery");
  await person.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(person.getByRole("heading", { level: 1, name: /^Good / })).toBeVisible();
  await person.goto(`${base}/you/help`);
  await expect(person.getByRole("heading", { name: "Help", level: 1 })).toBeVisible();
  await person.getByTestId("help-text").fill(`${asked}\nThe customer paid on Monday.`);
  await check(person, "help", 390);
  await person.getByTestId("help-send").click();
  await expect(person.getByRole("heading", { name: asked })).toBeVisible();
  await expect(person.getByTestId("help-stands")).toContainText("We answer by");
});

test("Support answers it, keeps a note and looks after it", async () => {
  await support.goto(`${base}/ops`);
  await support.getByRole("link", { name: /waiting for an answer from support/ }).click();
  await expect(support.getByRole("heading", { name: "Support cases", level: 1 })).toBeVisible();
  await check(support, "cases", 390);
  await support.getByRole("link", { name: new RegExp(asked) }).click();
  await expect(support.getByRole("heading", { name: asked })).toBeVisible();
  await expect(support.getByTestId("ops-case-stands")).toContainText("To answer by");

  const note = support.getByTestId("ops-case-write-note");
  await note.getByLabel("Your note").fill("The rider never came for it.");
  await note.getByRole("button", { name: "Keep the note with passkey" }).click();
  await expect(support.getByTestId("ops-case-note")).toContainText("The rider never came for it.");

  const assign = support.getByTestId("ops-case-assign");
  await assign.getByLabel("Person").selectOption({ label: await assign.locator("option", { hasText: `tola-${stamp}` }).innerText() });
  await assign.getByRole("button").click();
  await expect(support.getByRole("region", { name: "The case" })).toContainText(`tola-${stamp}@taskiem.test`);

  const write = support.getByTestId("ops-case-write-reply");
  await write.getByLabel("Your answer").fill("Book a rider again from the order, and it goes today.");
  await write.getByRole("button", { name: "Send with passkey" }).click();
  await expect(support.getByTestId("ops-case-reply")).toContainText("Book a rider again");
  await expect(support.getByTestId("ops-case-stands")).toContainText("waiting for them");
  await check(support, "case", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "case", 1280);
  await support.goto(`${base}/ops/cases?state=waiting`);
  await expect(support.getByRole("link", { name: new RegExp(asked) })).toBeVisible();
  await check(support, "cases", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
});

test("they read the answer, never the note, and write again", async () => {
  await person.reload();
  await expect(person.getByTestId("help-answer")).toContainText("Book a rider again");
  await expect(person.getByText("The rider never came")).toHaveCount(0);
  await expect(person.getByText(`tola-${stamp}`)).toHaveCount(0);
  await person.getByTestId("help-text").fill("It went. Thank you!");
  await person.getByTestId("help-send").click();
  await expect(person.getByTestId("help-mine")).toHaveCount(2);
  await check(person, "help-case", 390);
  await person.setViewportSize({ width: 1280, height: 900 });
  await check(person, "help-case", 1280);
  await person.goto(`${base}/you/help`);
  await expect(person.getByTestId("help-case").first()).toContainText("It went. Thank you!");
  await check(person, "help", 1280);
});

test("Support closes it, and writes one down for someone with no account", async () => {
  await support.goto(`${base}/ops/cases?state=mine`);
  await support.getByRole("link", { name: new RegExp(asked) }).click();
  await expect(support.getByTestId("ops-case-stands")).toHaveText("They wrote again");
  await support.getByRole("button", { name: "Close with passkey" }).click();
  await expect(support.getByTestId("ops-case-stands")).toHaveText("Closed");
  await expect(support.getByTestId("ops-case-write-reply")).toHaveCount(0);

  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("region", { name: "Support cases" }).getByRole("link", { name: "Write one down" }).click();
  await expect(support.getByRole("link", { name: `Kemi Fabrics ${stamp}` })).toBeVisible();
  await support.getByLabel("Where they wrote from").fill("0803 555 0142");
  await support.getByLabel("What they asked").fill("She called: her shop's page does not open.");
  await check(support, "case-new", 390);
  await support.getByRole("button", { name: "Write it down with passkey" }).click();
  await expect(support.getByTestId("ops-case-message")).toContainText("her shop's page does not open");
  const write = support.getByTestId("ops-case-write-reply");
  await write.getByLabel("Your answer").fill("Called her back: it opens now.");
  await write.getByLabel(/Nothing more is needed/).check();
  await write.getByRole("button", { name: "Send with passkey" }).click();
  await expect(support.getByTestId("ops-case-reply")).toContainText("Not sent: call or write to them yourself.");
  await expect(support.getByTestId("ops-case-stands")).toHaveText("Closed");
});

test("staff keep notes on a business; an engineer reads and changes nothing", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  const notes = support.getByTestId("ops-notes");
  await notes.getByLabel("A new note").fill("Call after 2pm only.");
  await notes.getByRole("button", { name: "Keep the note with passkey" }).click();
  await expect(notes.getByRole("listitem")).toContainText("Call after 2pm only.");
  await check(support, "business-notes", 390);

  await engineer.goto(`${base}/ops/tenants/${shop}`);
  await expect(engineer.getByTestId("ops-notes").getByRole("listitem")).toContainText("Call after 2pm only.");
  await expect(engineer.getByTestId("ops-notes").getByRole("button")).toHaveCount(0);
  await check(engineer, "business-notes", 1280);
  await engineer.getByTestId("ops-case-row").click();
  await expect(engineer.getByTestId("ops-case-stands")).toHaveText("Closed");
  await expect(engineer.getByRole("button", { name: /passkey/ })).toHaveCount(0);

  support.once("dialog", (d) => void d.accept());
  await notes.getByRole("button", { name: /Take away the note/ }).click();
  await expect(notes.getByRole("listitem")).toHaveCount(0);
});
