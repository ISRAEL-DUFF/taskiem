import { execFileSync } from "node:child_process";
import { createServer, type Server } from "node:net";
import { fileURLToPath } from "node:url";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";
import { allNeeds } from "./ops-kit";

// Taskiem's own staff in the console, on the real server
// (docs/operator-console.md): a Support person sees what their role gives
// and asks for a business to be suspended; an Owner approves it. Two Owners
// invite someone, who signs in from the email and is turned off. WebAuthn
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
  // Past their first day, in which nobody approves anything.
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = '${email}'`);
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
  await expect(page.getByRole("navigation", { name: "Operator console", includeHidden: true })).toBeAttached();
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

// Mail goes to a small SMTP sink on the port serve.sh points Taskiem at.
const inbox: string[] = [];
let smtp: Server;

let shop = "";
let support: Page;
let owner: Page;

test.beforeAll(async ({ browser }) => {
  smtp = createServer((sock) => {
    let data = false;
    let buf = "";
    let msg = "";
    sock.write("220 sink ESMTP\r\n");
    sock.on("data", (chunk) => {
      buf += chunk.toString("utf8");
      for (let i = buf.indexOf("\r\n"); i >= 0; i = buf.indexOf("\r\n")) {
        const line = buf.slice(0, i);
        buf = buf.slice(i + 2);
        if (data) {
          if (line === ".") {
            data = false;
            inbox.push(msg);
            msg = "";
            sock.write("250 queued\r\n");
          } else msg += line + "\n";
          continue;
        }
        const verb = line.slice(0, 4).toUpperCase();
        if (verb === "EHLO" || verb === "HELO") sock.write("250 sink\r\n");
        else if (verb === "DATA") {
          data = true;
          sock.write("354 go ahead\r\n");
        } else if (verb === "QUIT") sock.end("221 bye\r\n");
        else sock.write("250 ok\r\n");
      }
    });
  });
  await new Promise<void>((resolve) => smtp.listen(12525, "127.0.0.1", resolve));
  shop = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Balogun Phones ${stamp}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  support = await enrol(browser, invite(`bola-${stamp}@taskiem.test`, "support"), 390);
  owner = await enrol(browser, invite(`ada-${stamp}@taskiem.test`, "owner"), 1280);
});

test.afterAll(() => new Promise<void>((resolve) => smtp.close(() => resolve())));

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

test("two Owners invite someone, who signs in from the email; one turns them off", async ({ browser }) => {
  const second = await enrol(browser, invite(`efe-${stamp}@taskiem.test`, "owner"), 390);
  const email = `chidi-${stamp}@taskiem.test`;
  await owner.goto(`${base}/ops/staff`);
  const me = owner.getByTestId("ops-staff").filter({ hasText: "(you)" });
  await expect(me.getByText("Owner", { exact: true })).toBeVisible();
  await expect(me.getByRole("button")).toHaveCount(0);
  await owner.getByRole("button", { name: "Invite someone" }).click();
  await owner.getByLabel("Name", { exact: true }).fill("Chidi Eze");
  await owner.getByLabel("Work email").fill(email);
  await owner.getByRole("checkbox", { name: /^Support/ }).check();
  await owner.getByLabel(/^Why/).fill("Our first support hire");
  await check(owner, "staff-invite", 1280);
  await owner.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(owner.getByText("Asked. Another Owner approves it in Requests.")).toBeVisible();
  await expect(owner.getByTestId("ops-staff").filter({ hasText: email })).toHaveCount(0);

  await second.goto(`${base}/ops/requests`);
  const q = second.getByTestId("ops-request").filter({ hasText: email });
  await expect(q.getByText("Support", { exact: true })).toBeVisible();
  await check(second, "requests-staff", 390);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(second.getByText(`${email} has been sent a link to make their passkey.`, { exact: false })).toBeVisible();
  const link = inbox
    .map((m) => m.replace(/=\n/g, "").replace(/=3D/g, "="))
    .find((m) => m.includes(`To: ${email}`) || m.includes(email))
    ?.match(/http:\/\/localhost:18080\/ops\/enrol#[\w-]+/)?.[0];
  expect(link, inbox.join("\n---\n")).toBeTruthy();
  const chidi = await enrol(browser, link ?? "", 390);

  await second.goto(`${base}/ops/staff`);
  const row = second.getByTestId("ops-staff").filter({ hasText: email });
  await expect(row.getByText(/^Last sign-in/)).toBeVisible();
  await row.getByRole("button", { name: "Change roles" }).click();
  await expect(row.getByRole("button", { name: "Ask with passkey" })).toBeDisabled();
  await row.getByRole("button", { name: "Cancel" }).click();
  await row.getByRole("button", { name: "Turn off" }).click();
  await row.getByLabel(/^Why/).fill("Left on Friday");
  await check(second, "staff", 390);
  await row.getByRole("button", { name: "Turn off with passkey" }).click();
  await expect(second.getByText("Chidi Eze is turned off and signed out.")).toBeVisible();

  // What they had open ends with their next click.
  await chidi.goto(`${base}/ops/tenants`);
  await expect(chidi.getByRole("button", { name: /Sign in with a passkey|passkey/i }).first()).toBeVisible();
  await expect(chidi.getByRole("button", { name: "Open menu" })).toHaveCount(0);
});

test("the record says who did what, by person and by business", async () => {
  await owner.goto(`${base}/ops/tenants/${shop}`);
  await owner.getByRole("link", { name: "What staff did and looked at here" }).click();
  const rows = owner.getByRole("table", { name: "Entries" }).getByRole("row");
  await expect(rows.filter({ hasText: "ops.tenant.suspend" }).filter({ hasText: "Three buyers paid and got nothing" })).toHaveCount(1);
  await expect(rows.filter({ hasText: "ops.request.ask" }).filter({ hasText: `bola-${stamp}` })).toHaveCount(1);
  await owner.getByLabel("What was done").selectOption({ label: "Businesses suspended or closed, owners replaced" });
  await owner.getByRole("button", { name: "Search" }).click();
  await expect(rows.filter({ hasText: "ops.request.ask" })).toHaveCount(0);
  await expect(rows.filter({ hasText: "ops.tenant.resume" })).toHaveCount(1);
  await check(owner, "audit", 1280);
  // Typed straight after clearing, before the page has caught up: it stays.
  await owner.getByRole("button", { name: "Clear" }).evaluate((clear: HTMLElement, who) => {
    const by = clear.closest("form")?.querySelector("input");
    clear.click();
    if (!by) return;
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set?.call(by, who);
    by.dispatchEvent(new Event("input", { bubbles: true }));
  }, `bola-${stamp}`);
  await expect(owner.getByRole("button", { name: "Clear" })).toHaveCount(0);
  await expect(owner.getByLabel("Who did it")).toHaveValue(`bola-${stamp}`);
  await owner.getByRole("button", { name: "Search" }).click();
  await expect(rows.filter({ hasText: "ops.tenant.resume" })).toHaveCount(0);
  await expect(rows.filter({ hasText: "operator.sign_in" }).first()).toBeVisible();
  await owner.setViewportSize({ width: 390, height: 900 });
  await check(owner, "audit", 390);
  await owner.setViewportSize({ width: 1280, height: 900 });
});

test("the menu shows what a role may use, in groups, and nothing else opens", async ({ browser }) => {
  const menu = (page: Page) => page.getByRole("navigation", { name: "Operator console" });
  const unfold = async (page: Page) => {
    const folded = menu(page).locator(".ops-heading[aria-expanded=false]");
    while (await folded.count()) await folded.first().click();
  };
  await support.goto(`${base}/ops`);
  await expect(support.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
  await support.getByRole("button", { name: "Open menu" }).click();
  // Folded, but for the group of the page on screen.
  await expect(menu(support).getByRole("link")).toHaveText(["Home", "Your account"]);
  await check(support, "menu-folded", 390);
  await unfold(support);
  await expect(menu(support).getByRole("link")).toHaveText(["Home", "Cases", "Find an order", "Find a run", "Find a form", "Refunds owed", "All businesses", "Find a person", "Sign-ups", "Data requests", "Who pays Taskiem", "Taskiem’s invoices", "Emails about plans", "Payments to Taskiem", "Wallets", "Airtime and bills", "Rider pay", "Message channels", "Message templates", "Stuck work", "Connected services", "Background jobs", "Emergency switches", "Status page", "Voice", "Growth", "Requests", "Your account"]);
  await check(support, "menu-support", 390);
  await support.keyboard.press("Escape");
  await expect(support.getByRole("button", { name: "Open menu" })).toBeVisible();
  for (const closed of ["staff", "audit", "lawful", "reports", "people/held", "publishers"]) {
    await support.goto(`${base}/ops/${closed}`);
    await expect(support.getByRole("heading", { name: "Not in your role" })).toBeVisible();
  }

  await owner.goto(`${base}/ops`);
  await expect(menu(owner).getByRole("group")).toHaveCount(8);
  await check(owner, "menu-owner-folded", 1280);
  await menu(owner).getByRole("button", { name: "Staff and audit" }).click();
  await expect(menu(owner).getByRole("group", { name: "Staff and audit" }).getByRole("link")).toHaveText(["Requests", "Staff", "Platform audit"]);
  await unfold(owner);
  await check(owner, "menu-owner", 1280);

  // Jump to a page by its name, or to a business.
  await owner.keyboard.press("Control+k");
  const jump = owner.getByRole("dialog", { name: "Jump to a page" });
  await jump.getByRole("combobox").fill("platform au");
  await expect(jump.getByRole("option").first()).toContainText("Platform audit");
  await check(owner, "jump", 1280);
  await owner.keyboard.press("Enter");
  await expect(owner).toHaveURL(/\/ops\/audit$/);
  await expect(jump).toHaveCount(0);
  await owner.getByRole("button", { name: /^Jump to/ }).click();
  await jump.getByRole("combobox").fill("No Such Shop");
  await jump.getByRole("option", { name: /No Such Shop/ }).click();
  await expect(owner).toHaveURL(/\/ops\/tenants\?q=No%20Such%20Shop$/);

  // Read-only has Home and nothing else; given another role, its next click shows it.
  const email = `gozie-${stamp}@taskiem.test`;
  const gozie = await enrol(browser, invite(email, "read_only"), 1280);
  await expect(gozie.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
  await expect(menu(gozie).getByRole("link")).toHaveText(["Home", "Your account"]);
  await check(gozie, "menu-read-only", 1280);
  sql(`UPDATE operators SET roles = '{content}' WHERE email = '${email}'`);
  await gozie.goto(`${base}/ops/featured`);
  await expect(gozie.getByRole("heading", { name: "Featured in Explore" }).first()).toBeVisible();
});

test("signing in opens the page an email linked to, and a server that does not answer is said", async () => {
  await support.context().clearCookies();
  await support.goto(`${base}/ops/requests?state=waiting`);
  await expect(support.getByRole("button", { name: "Sign in with your passkey" })).toBeVisible();
  await check(support, "sign-in", 390);
  await support.getByRole("button", { name: "Sign in with your passkey" }).click();
  await expect(support.getByRole("heading", { name: "Requests", level: 1 })).toBeVisible();
  // A page their role has not is not where they land.
  await support.context().clearCookies();
  await support.goto(`${base}/ops/staff`);
  await support.getByRole("button", { name: "Sign in with your passkey" }).click();
  await expect(support.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();

  await support.route("**/v1/ops/me", (r) => r.fulfill({ status: 503, contentType: "application/json", body: '{"error":"not now"}' }));
  await support.goto(`${base}/ops/requests`);
  await expect(support.getByRole("heading", { name: "The console did not open" })).toBeVisible();
  await check(support, "did-not-open", 390);
  await support.unroute("**/v1/ops/me");
  await support.getByRole("button", { name: "Try again" }).click();
  await expect(support.getByRole("heading", { name: "Requests", level: 1 })).toBeVisible();
});

test("an Owner who is the only one invites someone alone, and what cannot be undone waits a day", async ({ browser }) => {
  const alone = await enrol(browser, invite(`uche-${stamp}@taskiem.test`, "owner"), 390);
  const uche = `uche-${stamp}@taskiem.test`;
  // Every other Owner is too new to approve anything.
  const others = `status = 'active' AND 'owner' = ANY (roles) AND email <> '${uche}'`;
  sql(`UPDATE operators SET approves_from = now() + interval '20 hours' WHERE ${others}`);
  try {
    await alone.goto(`${base}/ops/staff`);
    await expect(alone.getByText("You are the only Owner, so what you do here happens at once.", { exact: false })).toBeVisible();
    await alone.getByRole("button", { name: "Invite someone" }).click();
    const email = `ngozi-${stamp}@taskiem.test`;
    await alone.getByLabel("Name", { exact: true }).fill("Ngozi Obi");
    await alone.getByLabel("Work email").fill(email);
    await alone.getByRole("checkbox", { name: /^Finance/ }).check();
    await alone.getByLabel(/^Why/).fill("Our first finance hire");
    await check(alone, "alone-invite", 390);
    await alone.getByRole("button", { name: "Invite with passkey" }).click();
    await expect(alone.getByText(`${email} has been sent a link to make their passkey.`, { exact: false })).toBeVisible();
    await expect(alone.getByTestId("ops-staff").filter({ hasText: email })).toHaveCount(1);
    await alone.goto(`${base}/ops/requests`);
    await alone.getByRole("button", { name: "Decided" }).click();
    await expect(alone.getByTestId("ops-request").filter({ hasText: email }).getByText(/^Done alone by uche-/)).toBeVisible();

    // One that cannot be undone, as the wait shows it.
    sql(`INSERT INTO operator_requests (kind, target, target_name, reason, asked_by, expires_at, goes_at)
      SELECT 'business.suspend', '${shop}', 'Balogun Phones ${stamp}', 'As the owner asked', id, now() + interval '7 days', now() + interval '24 hours' FROM operators WHERE email = '${uche}'`);
    await alone.getByRole("button", { name: "Waiting" }).click();
    const q = alone.getByTestId("ops-request").filter({ hasText: "As the owner asked" });
    await expect(q.getByText(/^Goes through by itself/)).toBeVisible();
    await expect(q.getByRole("button", { name: "Approve with passkey" })).toHaveCount(0);
    await check(alone, "alone-waits", 390);
    await alone.setViewportSize({ width: 1280, height: 900 });
    await check(alone, "alone-waits", 1280);
    await q.getByRole("button", { name: "Take it back with passkey" }).click();
    await expect(q).toHaveCount(0);
  } finally {
    sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE ${others}`);
  }
});

test("someone looks after their own way in: a spare passkey, recovery codes, and the lock", async ({ browser }) => {
  const email = `dayo-${stamp}@taskiem.test`;
  const dayo = await enrol(browser, invite(email, "owner"), 390);
  // The first page shows five things to do: this one may be behind Show more.
  const spare = dayo.getByRole("link", { name: "1 way to sign in, and no spare" });
  const more = dayo.getByRole("button", { name: /^Show \d+ more$/ });
  await expect(spare.or(more).first()).toBeVisible();
  if (!(await spare.isVisible())) await more.click();
  await spare.click();
  await expect(dayo.getByRole("heading", { name: "Your account", level: 1 })).toBeVisible();
  await check(dayo, "account", 390);

  await dayo.getByRole("button", { name: "Make recovery codes" }).click();
  const codes = dayo.getByTestId("ops-codes").getByRole("listitem");
  await expect(codes).toHaveCount(10);
  const code = (await codes.first().textContent()) ?? "";
  await check(dayo, "account-codes", 390);
  await dayo.setViewportSize({ width: 1280, height: 900 });
  await check(dayo, "account-codes", 1280);
  await dayo.getByRole("button", { name: "I have saved them" }).click();
  await expect(dayo.getByText(/^10 codes left/)).toBeVisible();
  expect(await dayo.content()).not.toContain(code);
  await check(dayo, "account", 1280);

  // A device makes one passkey an account: another holds the spare.
  const cdp = await dayo.context().newCDPSession(dayo);
  await cdp.send("WebAuthn.enable");
  const device = () =>
    cdp.send("WebAuthn.addVirtualAuthenticator", {
      options: { protocol: "ctap2", transport: "usb", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
    });
  // There once the passkey they have is proved: before, it would answer too.
  let laptop = "";
  await dayo.route("**/v1/ops/account/passkeys/options", async (route) => {
    laptop = (await device()).authenticatorId;
    await route.continue();
  });
  await dayo.getByRole("button", { name: "Add a passkey" }).click();
  await dayo.getByLabel("Name for the new passkey").fill("Office laptop");
  await check(dayo, "account-add", 1280);
  await dayo.getByRole("button", { name: "Add with passkey" }).click();
  await dayo.getByRole("button", { name: "Remove Office laptop" }).click();
  await check(dayo, "account-remove", 1280);
  await dayo.getByRole("button", { name: "Remove with passkey" }).click();
  await expect(dayo.getByRole("button", { name: /^Remove / })).toHaveCount(0);
  await cdp.send("WebAuthn.removeVirtualAuthenticator", { authenticatorId: laptop });
  await dayo.getByRole("button", { name: "Sign out everywhere else" }).click();
  await expect(dayo.getByText("You were not signed in anywhere else.")).toBeVisible();

  // Half an hour without use: what was being written waits behind the lock.
  await dayo.goto(`${base}/ops/staff`);
  await dayo.getByRole("button", { name: "Invite someone" }).click();
  await dayo.getByLabel("Name", { exact: true }).fill("Kemi Ola");
  await dayo.getByLabel("Work email").fill(`kemi-${stamp}@taskiem.test`);
  await dayo.getByRole("checkbox", { name: /^Support/ }).check();
  await dayo.getByLabel(/^Why/).fill("Written before the lock");
  const unused = () => sql(`UPDATE operator_sessions SET last_used_at = now() - interval '31 minutes' WHERE operator_id = (SELECT id FROM operators WHERE email = '${email}')`);
  unused();
  await dayo.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(dayo.getByRole("heading", { name: "Locked" })).toBeVisible();
  await expect(dayo.getByText(`You are signed in as ${email}.`, { exact: false })).toBeVisible();
  await expect(dayo.getByRole("navigation", { name: "Operator console" })).toHaveCount(0);
  await check(dayo, "locked", 1280);
  await dayo.setViewportSize({ width: 390, height: 900 });
  await check(dayo, "locked", 390);
  await dayo.getByRole("button", { name: "Open with your passkey" }).click();
  await expect(dayo.getByText("Asked. Another Owner approves it in Requests.")).toBeVisible();
  // Opened again from nothing, it is still locked.
  unused();
  await dayo.goto(`${base}/ops/requests`);
  await expect(dayo.getByRole("heading", { name: "Locked" })).toBeVisible();
  await dayo.getByRole("button", { name: "Open with your passkey" }).click();
  await dayo.getByTestId("ops-request").filter({ hasText: "Written before the lock" }).getByRole("button", { name: "Take it back with passkey" }).click();
  await expect(dayo.getByText("Written before the lock")).toHaveCount(0);

  // Every passkey lost: a code makes a new one.
  await dayo.context().clearCookies();
  await dayo.goto(`${base}/ops/login`);
  await dayo.getByRole("link", { name: "use a recovery code" }).click();
  await dayo.getByLabel("Work email").fill(email);
  await dayo.getByLabel("Recovery code").fill("ABCD-EFGH-IJKL-MNOP");
  await dayo.getByRole("button", { name: "Continue" }).click();
  await expect(dayo.getByText("That email and code do not go together", { exact: false })).toBeVisible();
  await check(dayo, "recover", 390);
  await dayo.getByLabel("Recovery code").fill(code.toLowerCase());
  await dayo.getByRole("button", { name: "Continue" }).click();
  await expect(dayo.getByRole("heading", { name: "Enrol your passkey" })).toBeVisible();
  await device();
  await dayo.getByLabel("Name for this passkey").fill("New phone");
  await dayo.getByRole("button", { name: "Create passkey" }).click();
  await expect(dayo.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
  await dayo.goto(`${base}/ops/account`);
  await expect(dayo.getByText(/^9 codes left/)).toBeVisible();
  await dayo.getByRole("button", { name: "Remove Virtual key" }).click();
  await check(dayo, "account-remove", 390);
  await dayo.getByRole("button", { name: "Remove with passkey" }).click();
  await expect(dayo.getByRole("button", { name: /^Remove / })).toHaveCount(0);
});

test("an Owner replaces a lost passkey, and keeps the list of reviewers", async ({ browser }) => {
  const email = `femi-${stamp}@taskiem.test`;
  const femi = await enrol(browser, invite(email, "content"), 390);
  await owner.goto(`${base}/ops/reviewers`);
  await owner.getByLabel("Who").selectOption({ label: email });
  await owner.getByLabel(/^Why/).fill("Knows connectors");
  await check(owner, "reviewers", 1280);
  await owner.getByRole("button", { name: "Add with passkey" }).click();
  const row = owner.getByTestId("ops-reviewer").filter({ hasText: email });
  await expect(row).toBeVisible();
  await femi.goto(`${base}/ops/catalogue`);
  await expect(femi.getByRole("heading", { name: "Not in your role" })).toHaveCount(0);
  await row.getByRole("button", { name: "Take off the list" }).click();
  await row.getByLabel(/^Why/).fill("Moved to other work");
  await owner.setViewportSize({ width: 390, height: 900 });
  await check(owner, "reviewers", 390);
  await owner.setViewportSize({ width: 1280, height: 900 });
  await row.getByRole("button", { name: "Take off with passkey" }).click();
  await expect(row).toHaveCount(0);

  await owner.goto(`${base}/ops/staff`);
  const p = owner.getByTestId("ops-staff").filter({ hasText: email });
  await p.getByRole("button", { name: "Replace a lost passkey" }).click();
  await p.getByLabel(/^Why/).fill("Lost their phone on Friday");
  await check(owner, "staff-reset", 1280);
  await p.getByRole("button", { name: "Replace with passkey" }).click();
  await expect(owner.getByText(`A new link is on its way to ${email}.`)).toBeVisible();
  await femi.goto(`${base}/ops`);
  await expect(femi.getByRole("button", { name: "Sign in with your passkey" })).toBeVisible();
});

test("Support answers a data request: the owner is written to, and two people delete the account", async () => {
  const email = `chi-${stamp}@people.test`;
  const chi = sql(`INSERT INTO users (id, email, name, created_at, email_verified_at) VALUES (gen_random_uuid(), '${email}', 'Chi Eze', now() - interval '40 days', now() - interval '40 days') RETURNING id`);
  await support.setViewportSize({ width: 390, height: 900 });
  await support.goto(`${base}/ops/data-requests`);
  await support.getByRole("button", { name: "Write one down" }).click();
  await support.getByLabel(/^Where they wrote from/).fill(email);
  await support.getByLabel(/^What they wrote/).fill("Wants the account gone. Lost the phone.");
  await check(support, "data-add", 390);
  await support.getByRole("button", { name: "Write it down with passkey" }).click();
  await expect(support.getByText("Written down.")).toBeVisible();
  const row = support.getByTestId("ops-data-request").filter({ hasText: email });
  await expect(row).toContainText("To answer");
  await check(support, "data-requests", 390);
  await row.getByRole("link").click();

  await support.getByRole("button", { name: "Find the account" }).click();
  const account = support.getByTestId("ops-data-account");
  await expect(account.getByRole("link", { name: "c•••@people.test" })).toBeVisible();
  await check(support, "data-found", 390);
  const before = inbox.length;
  await account.getByRole("button", { name: "Write to its owner with passkey" }).click();
  await expect(support.getByText(/^Written to c•••@people\.test\. If the account is not used/)).toBeVisible();
  await expect.poll(() => inbox.slice(before).some((m) => m.includes(email))).toBe(true);
  await check(support, "data-waiting", 390);
  sql(`UPDATE data_requests SET warned_at = now() - interval '73 hours' WHERE person_id = '${chi}'`);

  await support.reload();
  await support.getByRole("button", { name: "Find the account" }).click();
  await account.getByLabel(/^How you made sure/).fill("Wrote from the email, knew the shop");
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "data-delete", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await check(support, "data-delete", 390);
  support.once("dialog", (d) => void d.accept());
  await account.getByRole("button", { name: "Ask to delete with passkey" }).click();
  await expect(support.getByText(/^Asked\. Someone else in Support/)).toBeVisible();
  await expect(support.getByText("Deleting it waits in Requests")).toBeVisible();

  await owner.goto(`${base}/ops/requests`);
  const q = owner.getByTestId("ops-request").filter({ hasText: "Delete an account" });
  await expect(q.getByText("Wrote from the email, knew the shop")).toBeVisible();
  await check(owner, "data-approve", 1280);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(owner.getByText("Approved and done.")).toBeVisible();
  expect(sql(`SELECT deleted_at IS NOT NULL FROM users WHERE id = '${chi}'`)).toBe("t");
  await expect.poll(() => inbox.some((m) => m.includes(email) && m.includes("is deleted"))).toBe(true);
  await owner.goto(`${base}/ops/data-requests`);
  await expect(owner.getByRole("button", { name: "Write one down" })).toBeVisible();
  await check(owner, "data-requests", 1280);
  await owner.getByRole("button", { name: "Closed", exact: true }).click();
  await owner.getByTestId("ops-data-request").filter({ hasText: "c•••@people.test" }).getByRole("link").click();
  await expect(owner.getByText("Wrote from the email, knew the shop")).toBeVisible();
  await check(owner, "data-closed", 1280);
});

test("Support answers someone who asks for a copy of their data", async () => {
  const email = `ngozi-${stamp}@people.test`;
  await support.goto(`${base}/ops/data-requests`);
  await support.getByRole("button", { name: "Write one down" }).click();
  await support.getByLabel(/^What they ask for/).selectOption("copy");
  await support.getByLabel(/^Where they wrote from/).fill(email);
  await support.getByLabel(/^What they wrote/).fill("Wants a copy of everything.");
  await support.getByRole("button", { name: "Write it down with passkey" }).click();
  await support.getByTestId("ops-data-request").filter({ hasText: email }).getByRole("link").click();
  const answer = support.getByRole("region", { name: "Answer them" });
  await expect(answer).toContainText("Nobody at Taskiem sees it");
  await check(support, "data-answer", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "data-answer", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await answer.getByRole("button", { name: "Send it with passkey" }).click();
  await expect(support.getByText("Sent, and closed.")).toBeVisible();
  await expect.poll(() => inbox.some((m) => m.includes(email) && m.includes("/you/settings/copy"))).toBe(true);
  await expect(support.getByText("Taskiem wrote to them how to download their copy.")).toBeVisible();
});

test("Finance closes a money alarm, and two people settle a stuck withdrawal", async ({ browser }) => {
  sql(
    `INSERT INTO money_alarms (id, kind, ref, tenant_id, amount_kobo, detail) VALUES (gen_random_uuid(), 'charged_twice', 'ps_${stamp}', '${shop}', 1500000, '{"why": "already_paid", "invoice": "TSK-0042", "paid_reference": "ps_first"}')`,
  );
  const finance = await enrol(browser, invite(`uche-${stamp}@taskiem.test`, "finance"), 390);
  // No iswallet here (TestTwoPeopleSettleAStuckWithdrawal has one): its part is stood in.
  const run = "0190a000-0000-7000-8000-000000000001";
  const stuck = { run, kind: "withdrawal", state: "unknown", amount_kobo: 500000, to: "GTBank ••6789", at: new Date(Date.now() - 86_400_000).toISOString(), settling: false };
  const theirs = { ...stuck, run: "0190a000-0000-7000-8000-000000000002", kind: "payment", state: "parked", amount_kobo: 4500000, to: "Access Bank ••6780", business: shop, business_name: "Ada Obi Stores" };
  for (const p of [finance, owner]) await p.route("**/v1/ops/money/stuck", (r) => r.fulfill({ json: { payments: [stuck, theirs] } }));
  await finance.route(`**/v1/ops/money/stuck/${run}/check`, (r) =>
    r.fulfill({ json: { verdict: "on_its_way", says: "iswallet took it (po_81) and does not know how it ended yet", provider: "iswallet", settles: false, needs_told: true } }),
  );
  await finance.goto(`${base}/ops/home`);
  await allNeeds(finance);
  await finance.getByRole("link", { name: /money alarms? open/ }).click();
  const alarm = finance.getByTestId("ops-money-alarm").filter({ hasText: `ps_${stamp}` });
  await expect(alarm.getByText("₦15,000")).toBeVisible();
  const two = finance.getByTestId("ops-stuck").filter({ hasText: "Ada Obi Stores" });
  await expect(two.getByText("The business can settle it too")).toBeVisible();
  await finance.route(`**/v1/ops/money/stuck/${theirs.run}/check`, (r) =>
    r.fulfill({ json: { verdict: "paid", says: "Paystack paid it (TRF_9)", provider: "Paystack", settles: true, needs_told: false } }),
  );
  await two.getByRole("button", { name: "Ask the payment company" }).click();
  await expect(two.getByText(/^Paystack is asked again when it is settled, and the business’s owners are told/)).toBeVisible();
  const one = finance.getByTestId("ops-stuck").filter({ hasText: "From a person’s own wallet" });
  await one.getByRole("button", { name: "Ask iswallet" }).click();
  await expect(one.getByText(/^iswallet took it \(po_81\)/)).toBeVisible();
  await expect(one.getByRole("button", { name: "Ask to settle with passkey" })).toBeDisabled();
  await one.getByLabel(/^What someone at iswallet told you/).selectOption("not_paid");
  await one.getByLabel(/^Why/).fill("Ada at iswallet, email of 3 January");
  await check(finance, "money", 390);
  await alarm.getByLabel(/^How it was dealt with/).fill("Refunded on Paystack");
  await alarm.getByRole("button", { name: "Close with passkey" }).click();
  await expect(alarm).toHaveCount(0);
  expect(sql(`SELECT count(*) FROM money_alarms WHERE ref = 'ps_${stamp}' AND closed_at IS NOT NULL`)).toBe("1");

  await owner.setViewportSize({ width: 1280, height: 900 });
  await owner.goto(`${base}/ops/money`);
  await expect(owner.getByTestId("ops-stuck")).toHaveCount(2);
  await check(owner, "money", 1280);
});

test("Finance looks up money nobody owns, records it or sends it back", async ({ browser }) => {
  const alarmID = (n: number) => `0190b000-0000-7000-8000-00000000000${n}`;
  const [nobody, closed, theirs] = [alarmID(1), alarmID(2), alarmID(3)];
  sql(
    `INSERT INTO money_alarms (id, kind, ref, amount_kobo, detail) VALUES ('${nobody}', 'no_owner', 'iswallet:cr_${stamp}', 500000, '{"wallet": "w_81"}'),
     ('${closed}', 'closed_wallet', 'closed_${stamp}', 300000, '{"wallet": "w_82", "why": "wallet_money"}'), ('${theirs}', 'no_owner', 'iswallet:th_${stamp}', 90000, '{"wallet": "w_83"}')`,
  );
  const finance = await enrol(browser, invite(`bisi-${stamp}@taskiem.test`, "finance"), 390);
  // No iswallet here (api/ops_returns_test.go has one): its answers are stood in.
  const found = { business: null, business_name: "", holds_kobo: 500000, to: "", amount_kobo: 0 };
  const looks: Record<string, unknown> = {
    [nobody]: { found: { ...found, whose: "nobody", can: "return", to: "GTBank ••7766", amount_kobo: 490000, says: "It came from a bank account, and can go back there" } },
    [closed]: {
      found: { ...found, whose: "closed_person", can: "pay_person", holds_kobo: 300000, amount_kobo: 290000, says: "What is left is the person's. Ask them for a bank account in their own name" },
      banks: [{ code: "058", name: "GTBank" }],
    },
    [theirs]: { found: { ...found, whose: "business", business: shop, business_name: "Ada Obi Stores", holds_kobo: null, can: "record", says: "It is the wallet of Ada Obi Stores" } },
  };
  for (const [id, json] of Object.entries(looks)) await finance.route(`**/v1/ops/money/alarms/${id}/look`, (r) => r.fulfill({ json }));
  await finance.goto(`${base}/ops/money`);
  const card = (ref: string) => finance.getByTestId("ops-money-alarm").filter({ hasText: ref });
  for (const ref of ["cr_", "closed_", "th_"]) await card(ref + stamp).getByRole("button", { name: "Look it up" }).click();
  await expect(card("cr_" + stamp).getByText("₦4,900 would go back to GTBank ••7766, after the bank’s fee.")).toBeVisible();
  await expect(card("th_" + stamp).getByRole("button", { name: "Record it with passkey" })).toBeDisabled();
  const person = card("closed_" + stamp);
  await expect(person.getByText("Moderators closed this account.")).toBeVisible();
  await person.getByLabel("The person’s bank").selectOption("058");
  await person.getByLabel(/^Account number/).fill("0123 456 789");
  await person.getByLabel(/^Why/).fill("Case 12: they gave it by email");
  await expect(person.getByLabel(/^Account number/)).toHaveValue("0123456789");
  let asked: { kind?: string; target?: string; detail?: unknown } = {};
  await finance.route("**/v1/ops/requests", (r) => {
    if (r.request().method() !== "POST") return r.fallback();
    asked = r.request().postDataJSON() as typeof asked;
    return r.fulfill({ status: 201, json: { id: closed, state: "waiting", goes_at: null } });
  });
  await check(finance, "money-back", 390);
  await person.getByRole("button", { name: "Ask to send with passkey" }).click();
  await expect(finance.getByText("Asked. Someone else in Finance, or an Owner, approves it in Requests.")).toBeVisible();
  expect(asked).toMatchObject({ kind: "money.return", target: closed, detail: { bank_code: "058", account_number: "0123456789" } });

  // How each stands, for whoever looks next.
  const back = { id: nobody, how: "bank", bank: "GTBank", last4: "7766", account_name: "EZE NGOZI", amount_kobo: 490000, error: null, asked_by: "x", approved_by: "y", at: new Date().toISOString() };
  const alarm = { kind: "no_owner", business: null, business_name: "", amount_kobo: 500000, detail: { wallet: "w_81" }, at: new Date().toISOString(), returning: false, return: null };
  await owner.route("**/v1/ops/money/alarms", (r) =>
    r.fulfill({
      json: {
        alarms: [
          { ...alarm, id: nobody, ref: "iswallet:a", return: { ...back, state: "sent", told: true } },
          { ...alarm, id: closed, ref: "iswallet:b", return: { ...back, state: "sending", error: "ON_HOLD" } },
          { ...alarm, id: theirs, ref: "iswallet:c", return: { ...back, state: "failed", error: "INSUFFICIENT_FUNDS" } },
          { ...alarm, id: shop, ref: "iswallet:d", returning: true },
        ],
      },
    }),
  );
  await owner.setViewportSize({ width: 1280, height: 900 });
  await owner.goto(`${base}/ops/money`);
  await expect(owner.getByText("is with the bank. This closes by itself when it arrives.")).toBeVisible();
  await expect(owner.getByText("is being sent, but payments out are on hold.")).toBeVisible();
  await expect(owner.getByText("did not go: the wallet does not hold enough")).toBeVisible();
  await expect(owner.getByRole("button", { name: "Close with passkey" })).toHaveCount(1);
  // One whose end iswallet's records do not say after a day.
  const late = owner.getByRole("form", { name: "How it ended" });
  await expect(late.getByRole("button")).toBeDisabled();
  await late.getByLabel(/^What iswallet told you/).selectOption("not_paid");
  await late.getByLabel(/^Who told you/).fill("iswallet support, ticket 81");
  await expect(late.getByRole("button")).toBeEnabled();
  await check(owner, "money-back", 1280);
  await owner.setViewportSize({ width: 390, height: 844 });
  await check(owner, "money-told", 390);
  sql(`UPDATE money_alarms SET closed_at = now(), closed_by = 'e2e', note = 'e2e' WHERE id IN ('${nobody}', '${closed}', '${theirs}')`);
});

test("Support says a number unused for long is still its person's", async () => {
  const id = sql(`INSERT INTO users (id, email, name, created_at) VALUES (gen_random_uuid(), 'ife-${stamp}@people.test', 'Ife Bello', now() - interval '400 days') RETURNING id`);
  const number = `+23480${String(Date.now()).slice(-8)}`;
  sql(`INSERT INTO user_phones (user_id, number, verified_at) VALUES ('${id}', '${number}', now() - interval '400 days')`);
  await support.goto(`${base}/ops/accounts/${id}`);
  await support.getByLabel("Your reason").fill("They wrote that they cannot sign in");
  await support.getByRole("button", { name: "Open account" }).click();
  const keep = support.getByTestId("ops-keep-number");
  await keep.getByLabel(/^How you made sure/).fill("Knew the order of 3 March");
  await check(support, "keep-number", 390);
  await keep.getByRole("button", { name: "It is still theirs, with passkey" }).click();
  await expect(support.getByText(/^Done\. A code to their number/)).toBeVisible();
  await expect(keep).toHaveCount(0);
  expect(sql(`SELECT count(*) FROM audit_log WHERE action = 'person.keep_number' AND target = '${id}'`)).toBe("1");
});
