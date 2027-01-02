import { answerWith, drawnAnswers, type Drawn } from "./drawnAnswers";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";
import { PUBLIC, familyLink, familySchool } from "./familyschool";
import { K as SALES_LINK, salesStandIn } from "./salesfixture";

// Automated accessibility checks (axe: WCAG 2.1 A/AA and best practices)
// on the console's pages, in the light and the dark theme, plus keyboard
// checks for the dialogs and the narrow-screen menu. axe is injected into
// the page, which the console's Content Security Policy would refuse.
test.use({ bypassCSP: true });

// The app is light unless the reader picks a theme (src/theme.ts), so the
// emulated colour scheme alone never showed the dark theme: follow the
// device ("system") unless a test picks one itself, so each dark run below
// checks the dark theme.
test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      if (!localStorage.getItem("taskiem-theme")) localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

const PAGES = [
  "/home",
  "/search",
  "/workflows",
  "/runs",
  "/approvals",
  "/connections",
  "/catalogue",
  "/settings",
  "/policies",
  "/alerts",
  "/audit",
  "/reports",
  "/members",
  "/staff",
  "/tasks",
  "/account",
  "/link-chat",
  "/dashboard",
  "/templates",
  "/settings/keys",
  "/settings/notifications",
  "/settings/voice",
  "/settings/voice/names",
  "/settings/voice/languages",
  "/voice",
  "/settings/payments",
  "/settings/saved",
  "/settings/billing",
  "/storefront",
  "/storefront/look",
  "/storefront/fronts",
  "/orders",
  "/orders/settings",
  "/orders/settings/places/new",
  "/orders/settings/staff",
  "/orders/to-make",
  "/orders/send-back",
  "/orders/items/a11y-parfait?name=Parfait",
  "/storefront/orders",
  "/storefront/bookings",
  "/storefront/riders",
  "/storefront/riders/pay",
  "/storefront/deliveries",
  "/storefront/stock",
  "/storefront/suppliers",
  "/storefront/price-lists",
  "/chat",
  "/settings/areas",
  "/desk",
  "/desk/agents",
  "/desk/profit",
  "/settings/links",
  "/settings/links/profile",
  "/settings/customers",
  "/ratings",
  "/settings/discover",
  "/bills",
  "/trade-orders",
  "/invoices",
  "/invoices/match",
  "/invoices/settings",
  "/money",
  "/money?period=custom&from=2026-10-01&to=2026-10-31",
  "/money/leaks",
  "/money/statements",
  "/money/entries",
  "/money/wallet",
  "/money/transactions",
  "/money/transactions?period=all&direction=out",
  "/money/fees",
  "/money/payouts",
  "/money/owed",
  "/payments",
  "/payments/several",
  "/payments/several/list",
  "/payroll",
  "/payroll/settings",
  "/payroll/schedules",
  "/payroll/team",
  "/payroll/account-changes",
  "/payroll/me",
  "/payroll/payslips/0192e2e0-0000-7000-8000-00000000f401",
  "/payroll/me/payslips/0192e2e0-0000-7000-8000-00000000f401",
  "/money/labels",
  "/money/settings",
  "/money/things",
  "/money/things?all=true",
  "/schools",
  "/schools/families",
  "/schools/classes",
  "/schools/import",
  "/schools/students/new",
  "/schools/accounts",
  "/schools/payments",
  "/schools/receipts",
  "/schools/debtors",
  "/schools/clearance",
  "/schools/results/setup",
  "/schools/results",
  "/schools/gate",
  "/settings/schools",
  "/start-something",
  "/pages",
  "/app",
  "/app/developers",
];

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(
    page.getByRole("heading", {
      level: 1,
      name: /^Good (morning|afternoon|evening)/,
    }),
  ).toBeVisible();
}

/** A planned term of a session of its own (made once, whichever theme runs first): its id. */
async function plannedTerm(page: Page): Promise<string> {
  const h = { headers: { "X-Taskiem-Request": "1" } };
  type Sessions = {
    sessions: { id: string; label: string; terms: { id: string }[] }[];
  };
  const find = async () =>
    (
      (await (
        await page.request.get("/v1/schools/sessions")
      ).json()) as Sessions
    ).sessions.find((s) => s.label === "2031/2032");
  let s = await find();
  if (!s) {
    await page.request.post("/v1/schools/sessions", {
      ...h,
      data: { label: "2031/2032" },
    });
    s = await find();
  }
  if (s && s.terms.length === 0) {
    await page.request.post(`/v1/schools/sessions/${s.id}/terms`, {
      ...h,
      data: {
        name: "First term",
        starts_on: "2031-09-15",
        ends_on: "2031-12-12",
        fees_due_on: "2031-09-08",
      },
    });
    s = await find();
  }
  const id = s?.terms[0]?.id;
  expect(id, "the accessibility term").toBeTruthy();
  return id ?? "";
}

/** One of Things we have, added by hand (made once, whichever theme runs
 * first): its id. */
async function aThing(page: Page): Promise<string> {
  type List = { things: { id: string; name: string }[] };
  const find = async () =>
    (
      (await (await page.request.get("/v1/things?all=true")).json()) as List
    ).things.find((t) => t.name === "Accessible generator");
  let t = await find();
  if (!t) {
    const r = await page.request.post("/v1/things", {
      headers: { "X-Taskiem-Request": "1" },
      data: { name: "Accessible generator", cost_kobo: 45_000_000, serial: "G-1" },
    });
    expect(r.status(), await r.text()).toBe(201);
    t = await find();
  }
  expect(t?.id, "the accessibility thing").toBeTruthy();
  return t?.id ?? "";
}

/** A run of a workflow that waits (made once, whichever theme runs first): its id. */
async function aRun(page: Page): Promise<string> {
  const h = { headers: { "X-Taskiem-Request": "1" } };
  type List = { workflows: { id: string; name: string }[] };
  let wf = (
    (await (await page.request.get("/v1/workflows")).json()) as List
  ).workflows.find((w) => w.name === "Accessible run");
  if (!wf) {
    const definition = {
      schema: "wd/v1",
      id: "wf_a11yrun",
      version: 1,
      name: "Accessible run",
      trigger: { type: "manual" },
      steps: [
        { id: "change", type: "transform", config: { output: { ok: true } } },
        {
          id: "wait",
          type: "wait",
          needs: ["change"],
          config: { duration: "1h" },
        },
      ],
    };
    const made = (await (
      await page.request.post("/v1/workflows", {
        ...h,
        data: { name: "Accessible run", definition },
      })
    ).json()) as { id: string };
    expect(
      (
        await page.request.post(
          `/v1/workflows/${made.id}/versions/1/publish`,
          h,
        )
      ).ok(),
      "publish the accessibility workflow",
    ).toBeTruthy();
    wf = { id: made.id, name: "Accessible run" };
  }
  const run = (await (
    await page.request.post(`/v1/workflows/${wf.id}/runs`, {
      ...h,
      data: { input: {} },
    })
  ).json()) as { run_id?: string };
  expect(run.run_id, "the accessibility run").toBeTruthy();
  return run.run_id ?? "";
}

/** Opens a page and waits until it has drawn its data. */
async function open(page: Page, path: string) {
  await page.goto(path);
  await expect(page.locator("main h1").first()).toBeVisible();
  await expect(page.locator(".skeleton")).toHaveCount(0);
}

for (const scheme of ["light", "dark"] as const) {
  test(`pages pass axe in the ${scheme} theme`, async ({ page }) => {
    test.setTimeout(180_000);
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.goto("/login?with=email");
    await expect(
      page.getByRole("heading", { name: "Sign in to Taskiem" }),
    ).toBeVisible();
    const found: string[] = [];
    const check = async (where: string) => {
      const vs = await axe(page);
      if (vs.length > 0) found.push(describe(where, vs));
    };
    await check("/login");
    // The connect page a chat's link opens, signed out (connect_links.go):
    // a link that has ended, and how a consent from one ended.
    // And how Add to Slack ended, when Slack did not open the bot.
    for (const path of [
      `/c/${"A".repeat(32)}`,
      "/c/done?service=Google&error=You+did+not+approve",
      "/c/done?service=Google&connected=1",
      "/slack/added",
      "/slack/added?error=You+did+not+add+Taskiem+to+Slack.",
      "/confirm-email",
      // A sign-in link from chat that is not good (chat_signin.go).
      "/signin#token=nope",
      // The Add someone Mini App opened outside Telegram (payroll_add.go).
      "/tg/payroll-add/0192e2e0-0000-7000-8000-00000000a001?add=new&name=Kemi+Ade",
      // The phone way in (taskiem-for-everyone §5.1).
      "/login",
    ]) {
      await page.goto(path);
      await expect(page.locator("main h1").first()).toBeVisible();
      await check(path);
    }
    await signIn(page);
    for (const path of PAGES) {
      await open(page, path);
      await check(path);
    }
    // A term's fees and invoices: a term of its own, not started, so the
    // school's current term (schools.spec.ts) is left alone.
    const term = await plannedTerm(page);
    for (const path of [
      `/schools/terms/${term}/fees`,
      `/schools/terms/${term}/invoices`,
    ]) {
      await open(page, path);
      await check(path.replace(term, ":id"));
    }
    // One of Things we have, on its page.
    const thing = await aThing(page);
    await open(page, `/money/things/${thing}`);
    await expect(page.getByTestId("thing-hero")).toBeVisible();
    await check("/money/things/:id");
    // A voice note on its page, and the notes about one thing (voice.md
    // §25.2): answered here, as the e2e server has nothing to hear with.
    const voiceNote = {
      id: "0192e2e0-0000-7000-8000-00000000a11a",
      said_at: new Date().toISOString(),
      state: "note",
      words: "Ada will pay on Friday",
      all_words: "Ada will pay on Friday and sold two bread",
      line: "Kept as a note",
      reason: "",
      where: "web /home",
      seconds: 3,
      by: { id: "u1", name: "Owner" },
      can_sort: true,
      has_recording: false,
      twice: false,
      twice_seen: false,
      part: 1,
      parts: 2,
      links: [{ kind: "customer", id: "key:book:a11y", name: "Ada Obi" }],
      about_on: "2026-12-11",
    };
    await page.route("**/v1/voice/commands**", (r) => {
      const q = new URL(r.request().url()).searchParams;
      const commands = q.get("from_note") ? [] : q.get("parts_of") ? [voiceNote, { ...voiceNote, id: "0192e2e0-0000-7000-8000-00000000a11b", part: 2, part_of: voiceNote.id, state: "recorded", words: "sold two bread", line: "Sale recorded: 2 Bread" }] : [voiceNote];
      return r.fulfill({ json: { commands, to_sort: 0, to_sort_by: {} } });
    });
    await open(page, `/voice/${voiceNote.id}`);
    await expect(page.getByTestId("voice-about")).toBeVisible();
    await expect(page.getByTestId("voice-all-words")).toBeVisible();
    await check("/voice/:id");
    await open(page, `/voice/about?${new URLSearchParams({ about: "customer:key:book:a11y", name: "Ada Obi" })}`);
    await expect(page.getByTestId("voice-row")).toHaveCount(1);
    await check("/voice/about");
    await page.unroute("**/v1/voice/commands**");
    // A run, live, on its canvas and its timeline.
    const run = await aRun(page);
    await open(page, `/runs/${run}`);
    await expect(
      page.getByLabel("Run canvas").getByTestId("node-wait"),
    ).toHaveAttribute("data-status", "waiting", { timeout: 30_000 });
    await check("/runs/:id");
    await page.getByRole("tab", { name: "Timeline" }).click();
    await check("/runs/:id (timeline)");
    // A dialog, and the workflow editor.
    await open(page, "/workflows");
    await page.getByRole("link", { name: "New workflow" }).click();
    await expect(
      page.getByRole("heading", { level: 1, name: "When should it run?" }),
    ).toBeVisible();
    await check("/workflows/new");
    await page.getByLabel("Its name").fill(`Accessible ${scheme} flow`);
    await page.getByRole("button", { name: /^A payment comes in/ }).click();
    await expect(page.getByTestId("node-trigger")).toBeVisible();
    await check("/workflows/:id (empty)");
    // The picker, a step's window, and the canvas with an If after a test.
    await page.getByRole("button", { name: "Add the first step" }).click();
    await expect(
      page.getByRole("dialog", { name: "What happens next?" }),
    ).toBeVisible();
    await check("/workflows/:id (what happens next)");
    await page
      .getByRole("dialog", { name: "What happens next?" })
      .getByLabel("Search")
      .fill("change the data");
    await page.getByRole("button", { name: /^Change the data/ }).click();
    await expect(page.getByTestId("step-window")).toBeVisible();
    await check("/workflows/:id (a step's window)");
    await page
      .getByTestId("step-window")
      .getByRole("button", { name: "Done" })
      .click();
    await page
      .getByRole("button", { name: "Add a step after Change the data" })
      .click();
    await page
      .getByRole("dialog", { name: "What happens next?" })
      .getByLabel("Search")
      .fill("if");
    await page.getByRole("button", { name: /^If Go one way/ }).click();
    await page
      .getByTestId("step-window")
      .getByRole("button", { name: "Done" })
      .click();
    await page
      .getByRole("button", { name: "Add a step to this path" })
      .first()
      .click();
    await page
      .getByRole("dialog", { name: "What happens next?" })
      .getByLabel("Search")
      .fill("wait");
    await page.getByRole("button", { name: /^Wait An hour/ }).click();
    await page
      .getByTestId("step-window")
      .getByRole("button", { name: "Done" })
      .click();
    await page.getByRole("button", { name: "Test workflow" }).click();
    await expect(page.getByText("Tested with sample data")).toBeVisible();
    await check("/workflows/:id");
    expect(found, found.join("\n\n")).toEqual([]);
  });
}

// The family page on the public host (docs/schools.md "The family page")
// is drawn in the school's theme: every theme passes, as does the page an
// expired or unknown link answers.
test("the family page passes axe in every public theme", async ({
  page,
  browser,
}) => {
  test.setTimeout(240_000);
  const parent = await (await browser.newContext()).newPage();
  for (const theme of ["clean", "bold", "editorial"]) {
    await familySchool(page, `Axe ${theme} Academy`, theme);
    const link = await familyLink(page);
    for (const path of [
      link,
      `${link}?done=paid`,
      `${link}?err=amount&for=paid`,
    ]) {
      await parent.goto(path);
      await expect(
        parent.getByRole("heading", { level: 1, name: "School fees" }),
      ).toBeVisible();
      await expect(parent.locator(`link[href*="theme-${theme}."]`)).toHaveCount(
        1,
      );
      const vs = await axe(parent);
      expect(vs, describe(`${path} (${theme})`, vs)).toEqual([]);
    }
    await parent.goto(`${PUBLIC}/s/${"B".repeat(32)}`);
    await expect(
      parent.getByRole("heading", {
        level: 1,
        name: "Ask the school for a new link",
      }),
    ).toBeVisible();
    const vs = await axe(parent);
    expect(vs, describe(`an unknown link (${theme})`, vs)).toEqual([]);
  }
});

// A report card's check (results R6): the form, and a code no card has.
test("the report card check passes axe", async ({ browser }) => {
  const visitor = await (await browser.newContext()).newPage();
  for (const [path, heading] of [
    ["/rc", "Check a report card"],
    ["/rc/7KQ429XN", "Check a report card"],
  ] as const) {
    await visitor.goto(`${PUBLIC}${path}`);
    await expect(visitor.getByRole("heading", { level: 1, name: heading })).toBeVisible();
    const vs = await axe(visitor);
    expect(vs, describe(path, vs)).toEqual([]);
  }
  await expect(visitor.getByRole("alert")).toContainText("No report card has this code");
});

// A person's own side (taskiem-for-everyone §7), as a phone signs in to
// it: the server's answers stood in for, so every state is drawn (you.spec.ts
// goes through them for real).
const PERSON = {
  tenant_id: null,
  personal: true,
  roles: [],
  permissions: [],
  auth_method: "phone",
  user: {
    id: "0192e2e0-0000-7000-8000-00000000a001",
    email: "person+a11y@phone.taskiem.invalid",
    email_placeholder: true,
    name: "Ada Obi",
    phone: "+2348031234567",
  },
  businesses: [
    { id: "0192e2e0-0000-7000-8000-00000000b001", name: "Ada Kitchen", kind: "business", locked: true, lock: "second_proof_required" },
    { id: "0192e2e0-0000-7000-8000-00000000b002", name: "Ada Obi's workflows", kind: "workflows", locked: false, lock: null },
  ],
  second_proof: { required: true, device_proved: false, ways: { passkey: false, email: true, password: true } },
};

/** What You's Settings reads of the person's money (personal-money.md
 * phase 4): their PIN and their fingerprint's phones. */
async function youSettingsStandIns(page: Page) {
  const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/fingerprint", (r) => r.fulfill(json({ devices: [], one_kobo: 50_000_000, day_kobo: 100_000_000, left_today_kobo: 100_000_000, proofs: [] })));
  // Your bank account's banks: none here, so the account is typed.
  await page.route("**/v1/me/wallet/banks", (r) => r.fulfill(json({ banks: [] })));
}

// The step before a business opens for someone new to the apps with no
// way to sign in on a new phone (SignInWay.tsx, taskiem-for-everyone §5.4).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`the sign-in way step passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const me = {
        tenant_id: "0192e2e0-0000-7000-8000-00000000b001",
        tenant_name: "Ada Kitchen",
        tenant_kind: "business",
        personal: false,
        roles: ["owner"],
        permissions: [],
        auth_method: "chat",
        factors: { passkey: false, totp: false, password: false },
        user: { ...PERSON.user, needs_sign_in_way: true, sign_in_way_step: true },
        businesses: [{ id: "0192e2e0-0000-7000-8000-00000000b001", name: "Ada Kitchen", kind: "business", current: true, locked: false, lock: null }],
      };
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json(me)));
      await page.route("**/v1/me/passkeys", (r) => r.fulfill(json({ passkeys: [] })));
      await page.goto("/home");
      const step = page.getByTestId("sign-in-way-step");
      await expect(step.getByRole("heading", { name: "Add a way to sign in on a new phone" })).toBeVisible();
      await expect(step.getByTestId("add-email")).toBeVisible();
      await expect(step.getByRole("button", { name: "Set password" })).toBeVisible();
      const vs = await axe(page);
      expect(vs, describe(`the sign-in way step (${scheme})`, vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`the way in and You pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ sent_via: "whatsapp", expires_in: 600 }, 202)));
      await page.route("**/v1/auth/phone/verify", (r) => r.fulfill(json({ status: "new", ticket: "a11y", expires_in: 900 })));
      await page.goto("/login");
      await expect(page.getByRole("heading", { name: "Welcome to Taskiem" })).toBeVisible();
      await check("the way in");
      await page.getByLabel("Your phone number").fill("0803 123 4567");
      await page.getByRole("button", { name: "Continue" }).click();
      await expect(page.getByRole("heading", { name: "Enter the code" })).toBeVisible();
      await check("the code");
      await page.getByLabel("6-digit code").fill("123456");
      await page.getByRole("button", { name: "Continue" }).click();
      await expect(page.getByRole("heading", { name: "Make your account" })).toBeVisible();
      await check("a new account");

      // Signed in, on You.
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
      await youSettingsStandIns(page);
      // No chats yet, and no orders from shops (stage 2).
      await page.route(/\/v1\/me\/chats(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0 })));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
      await page.route("**/v1/me/storefront-orders?*", (r) => r.fulfill(json({ orders: [], waiting: false, waiting_count: 0 })));
      // No saved addresses yet (Settings).
      await page.route("**/v1/me/notifications", (r) => r.fulfill(json({ messages: true, updates: true, offers: true })));
      // No push keys here: this browser's notifications are not offered.
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
      await page.route("**/v1/me/addresses", (r) => r.fulfill(json({ addresses: [] })));
      await page.route(/\/v1\/me\/saved(\?|$)/, (r) => r.fulfill(json({ saved: [], limit: 500 })));
      await page.route(/\/v1\/me\/saved-kinds(\?|$)/, (r) => r.fulfill(json({ kinds: [], starters: [], limit: 40, to_change: true })));
      await page.route("**/v1/me/invitations", (r) =>
        r.fulfill(json({ invitations: [{ tenant_id: "0192e2e0-0000-7000-8000-00000000b003", tenant: "Bola Stores", roles: ["staff"], invited_at: new Date().toISOString() }] })),
      );
      await page.goto("/you");
      await expect(page.getByRole("heading", { name: "Hello, Ada" })).toBeVisible();
      await check("/you");
      await page.getByTestId("switcher").click();
      await expect(page.getByRole("dialog", { name: "Switch to" })).toBeVisible();
      await check("the switcher");
      await page.route("**/v1/me/switch", (r) =>
        r.fulfill(json({ error: "new device", second_proof_required: true, ways: PERSON.second_proof.ways }, 401)),
      );
      await page.getByRole("dialog").getByRole("button", { name: /Ada Kitchen/ }).click();
      await expect(page.getByTestId("second-proof")).toBeVisible();
      // The PIN pays and approves only: never offered here.
      await expect(page.getByTestId("second-proof").getByText(/PIN/)).toHaveCount(0);
      await check("a second proof");
      await page.getByRole("button", { name: "Not now" }).click();
      // Linked on WhatsApp, not on Telegram; "Account" in a chat's words is here.
      let linked = true;
      await page.route("**/v1/me/whatsapp", (r) => {
        if (r.request().method() === "DELETE") {
          linked = false;
          return r.fulfill({ status: 204 });
        }
        return r.fulfill(json({ enabled: true, platform_number: "+234 800 000 0001", number: linked ? "+2348031230000" : null, verified_at: linked ? "2026-11-01T10:00:00Z" : null, pin: { set: false }, flows: true, dormant: false }));
      });
      await page.route("**/v1/me/telegram", (r) => r.fulfill(json({ enabled: true, linked: false, bot_username: "TaskiemBot", dormant: false })));
      await page.goto("/account");
      await expect(page).toHaveURL(/\/you\/settings$/);
      await expect(page.getByRole("heading", { name: "Settings" })).toBeVisible();
      const chats = page.getByTestId("you-chats");
      await expect(chats.getByRole("link", { name: "Open Telegram" })).toHaveAttribute("href", "https://t.me/TaskiemBot");
      await check("/you/settings");
      await chats.screenshot({ path: `test-results/you-chats-${test.info().title.replace(/\W+/g, "-").slice(0, 40)}.png` });
      page.once("dialog", (d) => void d.accept());
      await chats.getByRole("button", { name: "Unlink WhatsApp" }).click();
      await expect(chats.getByRole("link", { name: "Open WhatsApp" })).toHaveAttribute("href", "https://wa.me/2348000000001?text=apps");
      await page.getByRole("button", { name: "Change number" }).click();
      await expect(page.getByTestId("change-number")).toBeVisible();
      await check("change number");
      await page.goto("/you/start");
      await page.getByTestId("start-business").click();
      await expect(page.getByLabel("Business name")).toBeVisible();
      await check("/you/start");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// A person's chat with a business and a chat link's page (taskiem-for-
// everyone §8, §9), the server's answers stood in for (customer-chat.spec.ts
// goes through them for real and through every tool).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`a person's chat and a chat link pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      await page.route("**/v1/chat-links/a11ya11ya1", (r) =>
        r.fulfill(json({ name: "Mama's Kitchen", area: "Yaba", open_now: true, takes_chats: true, code: "a11ya11ya1", link: "http://localhost/m/a11ya11ya1", words: "", app: "https://taskiem.test/app" })),
      );
      await page.goto("/m/a11ya11ya1");
      await expect(page.getByTestId("chat-here")).toBeVisible();
      await check("/m/{code}");
      // A business with its own WhatsApp number (§11): both ways to chat,
      // then WhatsApp alone with chats in Taskiem off.
      const wa = { number: "+2348000000020", link: "https://wa.me/2348000000020" };
      for (const [code, takes, choices] of [["a11ya11yw1", true, ["whatsapp", "taskiem"]], ["a11ya11yw2", false, ["whatsapp"]]] as const) {
        await page.route(`**/v1/chat-links/${code}`, (r) =>
          r.fulfill(json({ name: "Mama's Kitchen", area: "Yaba", open_now: true, takes_chats: takes, code, link: `http://localhost/m/${code}`, words: "", whatsapp: wa, choices })),
        );
        await page.goto(`/m/${code}`);
        await expect(page.getByTestId("chat-on-whatsapp")).toBeVisible();
        await check(`/m/{code} offering ${choices.join(" and ")}`);
      }
      const chat = { id: "c1", business: "b1", name: "Mama's Kitchen", last: "Hello", last_mine: false, last_at: now, unread: 0, muted: false, archived: false, blocked: false, blocked_you: false, offers: "unasked", ask_offers: true, hours: { open: true, line: "Open now" }, verified: { phone: true, business: true, payments: true, months: 14 }, lines: ["app", "whatsapp"] };
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route("**/v1/me/chats/c1", (r) => r.fulfill(json(chat)));
      await page.route("**/v1/me/chats/c1/messages", (r) =>
        r.fulfill(
          json({
            messages: [
              { id: "m1", mine: false, kind: "text", body: "Hello", read_at: null, created_at: now },
              { id: "m2", mine: false, kind: "card", body: "Order", card: { type: "order", reference: "MK-1", title: "Order MK-1", line: "1 × Jollof rice", status: "received", total_kobo: 250_000, order: { stage: "working", name: "Preparing", steps: [{ stage: "awaiting", name: "Accepted", done: true, at: now }, { stage: "working", name: "Preparing", done: true, now: true, at: now }, { stage: "ready", name: "Ready", done: false }, { stage: "on_the_way", name: "On the way", done: false }, { stage: "done", name: "Delivered", done: false }], removed: [{ name: "Parfait", quantity: 1, refund_kobo: 300_000 }], usual_minutes: 40 } }, read_at: null, created_at: now },
              // An order delivered, to rate (busy-day.md phase 6).
              { id: "m2r", mine: false, kind: "card", body: "Order", card: { type: "order", reference: "MK-2", title: "Order MK-2", line: "2 × Chapman", status: "completed", total_kobo: 300_000, paid_kobo: 300_000, due_kobo: 0, order: { stage: "done", name: "Delivered", steps: [{ stage: "awaiting", name: "Accepted", done: true }, { stage: "done", name: "Delivered", done: true, now: true }], can_rate: true } }, read_at: null, created_at: now },
              { id: "m3", mine: true, kind: "text", body: "Thank you", read_at: now, created_at: now },
              { id: "m3w", mine: false, kind: "text", body: "Your rice is packed", read_at: now, created_at: now, line: "whatsapp" },
              { id: "m3x", mine: true, kind: "text", body: "I'm on my way", read_at: now, created_at: now, line: "whatsapp" },
              { id: "m4", mine: false, kind: "text", body: "Pay to 0123456789 at GTBank", warn_transfer: true, read_at: null, created_at: now },
              { id: "m5", mine: false, kind: "card", body: "Invoice", card: { type: "invoice", reference: "INV-0001", invoice_id: "f1", title: "Invoice INV-0001", status: "part_paid", total_kobo: 150_000, url: "https://pay.example.test/i" }, read_at: null, created_at: now },
              { id: "m6", mine: false, kind: "card", body: "Delivery", card: { type: "delivery", reference: "MK-1", title: "Delivery of MK-1", line: "On its way to you", status: "picked_up", delivery: { status: "picked_up", line: "On its way to you" } }, read_at: null, created_at: now },
            ],
            more: false,
          }),
        ),
      );
      await page.route("**/v1/me/chats/c1/read", (r) => r.fulfill({ status: 204 }));
      await page.route("**/v1/me/chats/c1/orders", (r) => r.fulfill(json({ orders: [] })));
      // The invoice's account number, to pay it by transfer (the payments flow, part 1).
      await page.route("**/v1/me/chats/c1/invoices/f1/transfer", (r) =>
        r.fulfill(
          json({
            invoice: "f1",
            reference: "INV-0001",
            due_kobo: 100_000,
            state: "open",
            bank_name: "Wema Bank",
            account_number: "0123456789",
            account_name: "Mama's Kitchen",
            amount_kobo: 100_000,
            expires_at: new Date(Date.now() + 3 * 60_000).toISOString(),
          }),
        ),
      );
      // A server with no push keys: "We'll text you when they answer."
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
      await page.goto("/you/chats/c1");
      await expect(page.getByTestId("offers-question")).toBeVisible();
      await expect(page.getByTestId("transfer-warning")).toBeVisible();
      await expect(page.getByTestId("tell-me-line")).toHaveText("We'll text you when they answer.");
      await expect(page.getByTestId("person-trust")).toHaveText("Phone checked · Business checked · Payments through Taskiem · Trading 1 year");
      await expect(page.getByTestId("person-whatsapp-here")).toBeVisible();
      await expect(page.getByTestId("person-on-whatsapp")).toHaveCount(2);
      // The number in its last minutes: the warning colour.
      await expect(page.getByTestId("customer-transfer-card").getByTestId("transfer-time")).toHaveText(/^Expires in 2:\d\d$/);
      await check("/you/chats/{id}");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// A chat's sales and a sale's page (invoices-and-money-log.md §6.8), the
// server's sales stood in for (chat-sales.spec.ts goes through the menu).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`a chat's sales and a purchase pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      await salesStandIn(page);
      await page.goto(`/chat/link/${SALES_LINK}/sales`);
      await expect(page.getByTestId("sales-totals")).toContainText("You still owe");
      await check("/chat/link/{link}/sales");
      await page.goto(`/chat/link/${SALES_LINK}/sales/p1?side=buyer`);
      await expect(page.getByTestId("sale-end")).toHaveText("You still owe ₦17,000");
      await check("/chat/link/{link}/sales/{sale}");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// Orders, Discover and the saved addresses on You (taskiem-for-everyone
// §7, §10, §13), the server's answers stood in for (discover-orders.spec.ts
// goes through them on the real server too).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Orders, Discover and addresses on You pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const b1 = "0192e2e0-0000-7000-8000-00000000b201";
      const order = { business_id: b1, business: "Mama's Kitchen", reference: "MK-1", kind: "order", state: "awaiting_payment", summary: "2 × Jollof rice", total_kobo: 900_000, due_kobo: 900_000, pay: true, made_at: now, chat_id: "c1" };
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route(/\/v1\/me\/saved(\?|$)/, (r) => r.fulfill(json({ saved: [{ id: "s1", owner: "mine", name: "mum", title: "Mum", kind: "bank_account", hint: "GTBank ••6789", details: { bank_name: "Guaranty Trust Bank", account_number: "••6789", note: "For her birthday" }, check: { state: "unchecked", account_name: null, via: null, at: null }, to_change: true, created_at: now, updated_at: now }], limit: 500 })));
      await page.route(/\/v1\/me\/saved-kinds(\?|$)/, (r) => r.fulfill(json({ kinds: [], starters: [], limit: 40, to_change: true })));
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      const earlier = { ...order, reference: "MK-E", state: "completed", summary: "", due_kobo: 0, pay: false, earlier: true };
      await page.route(/\/v1\/me\/orders(\?|$)/, (r) => r.fulfill(json({ orders: [order, { ...order, reference: "MK-0", state: "completed", due_kobo: 0, pay: false }, earlier], next: "x", waiting_count: 1 })));
      await page.route(`**/v1/me/orders/${b1}/MK-E`, (r) => r.fulfill(json({ ...earlier, lines: [], paid_kobo: 0 })));
      await page.route(`**/v1/me/orders/${b1}/MK-1`, (r) =>
        r.fulfill(json({ ...order, lines: [{ name: "Jollof rice", quantity: 2, price_kobo: 450_000, line_kobo: 900_000 }], fulfilment: "delivery", zone: "Yaba", paid_kobo: 0, address: { address: "12 Allen Avenue, Ikeja", landmark: "By the blue gate" }, delivery: { status: "accepted", line: "A rider is going to collect it" } })),
      );
      // You's settings read which pushes the person gets.
      await page.route("**/v1/me/notifications", (r) => r.fulfill(json({ messages: true, updates: true, offers: true })));
      // No push keys here: this browser's notifications are not offered.
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
      await page.route("**/v1/me/addresses", (r) =>
        r.fulfill(json({ addresses: [{ id: "a1", label: "Home", line: "12 Allen Avenue", area: "Ikeja", landmark: "By the blue gate", phone: "+2348031234567", default: true, created_at: now, updated_at: now }] })),
      );
      await page.route("**/v1/discover/apps", (r) => r.fulfill(json({ shown: false, kinds: [], apps: [], more: false })));
      await page.route("**/v1/discover/categories", (r) => r.fulfill(json({ categories: [{ key: "food", name: "Food and drinks" }, { key: "fashion", name: "Fashion" }] })));
      await page.route("**/v1/discover/search", (r) =>
        r.fulfill(json({ results: [{ business: b1, name: "Mama's Kitchen", photo: {}, category: "food", category_name: "Food and drinks", area: "Yaba", open_now: true, line: "Open now, closes at 18:00", can_chat: true },
          // Found only through Explore: no photo, category, area or hours (00810).
          { business: "0192e2e0-0000-7000-8000-00000000b202", name: "Dayo Cement Depot", photo: {}, category: "", category_name: "", area: "", open_now: false, line: "", can_chat: true },
        ], more: true })),
      );
      await page.route(`**/v1/discover/${b1}`, (r) =>
        r.fulfill(
          json({ business: b1, name: "Mama's Kitchen", tagline: "Hot jollof", category: "food", category_name: "Food and drinks", area: "Yaba", address: "3 Montgomery Road", map_link: "https://maps.example.test", photos: [], hours: { days: [[{ open: "08:00", close: "18:00" }], null, null, null, null, null, null] }, open_now: true, line: "Open now, closes at 18:00", shop: "https://mamas.example.test", can_chat: true, has_shop: true, has_book: true }),
        ),
      );
      await page.goto("/you/orders");
      await expect(page.getByTestId("you-order")).toHaveCount(3);
      await check("/you/orders");
      await page.goto(`/you/orders/${b1}/MK-1`);
      await expect(page.getByTestId("you-order-address")).toBeVisible();
      await check("/you/orders/{business}/{reference}");
      await page.goto(`/you/orders/${b1}/MK-E`);
      await expect(page.getByTestId("you-order-earlier")).toBeVisible();
      await check("an earlier order");
      await page.goto("/you/discover");
      await expect(page.getByTestId("discover-result")).toHaveCount(2);
      await check("/you/discover");
      // Filters: the sheet of categories, then those chosen as chips.
      await page.getByTestId("discover-filters-open").click();
      await page.getByTestId("discover-filters-sheet-fashion").click();
      await page.getByTestId("discover-filters-sheet-food").click();
      await check("Discover's filters");
      await page.getByTestId("discover-filters-sheet-done").click();
      await expect(page.getByRole("button", { name: "Remove Fashion" })).toBeVisible();
      await check("/you/discover with filters on");
      await page.goto(`/you/discover/${b1}`);
      await expect(page.getByTestId("discover-chat")).toBeVisible();
      await check("/you/discover/{business}");
      await page.getByTestId("discover-report").click();
      await expect(page.getByTestId("discover-report-sheet")).toBeVisible();
      await check("reporting a business");
      await page.route(/\/v1\/me\/chats(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0 })));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
      await page.route(/\/v1\/me\/(whatsapp|telegram)$/, (r) => r.fulfill(json({ enabled: false, linked: false, number: null })));
      await page.goto("/you/settings");
      await expect(page.getByTestId("saved-address")).toBeVisible();
      await check("/you/settings with addresses");
      await page.getByRole("button", { name: "Change Home" }).click();
      await expect(page.getByTestId("address-form")).toBeVisible();
      await check("changing an address");
      await page.getByRole("button", { name: "Cancel" }).click();
      // The person's own saved accounts (saved objects S0).
      await page.route("**/v1/me/banks", (r) => r.fulfill(json({ banks: [{ code: "", name: "Guaranty Trust Bank" }], from: "" })));
      await expect(page.getByTestId("my-saved").getByTestId("saved-row")).toContainText("@mum · GTBank ••6789");
      await page.getByRole("button", { name: "Change @mum" }).click();
      await expect(page.getByTestId("saved-form")).toBeVisible();
      await check("changing a saved account");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// You's settings (§7, §14): the photo, notifications, privacy and
// deleting the account (discover-orders.spec.ts goes through them for real).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`You's photo, notifications, privacy and deleting pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const b1 = "0192e2e0-0000-7000-8000-00000000b301";
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) =>
        r.fulfill(
          json({
            ...PERSON,
            businesses: [],
            second_proof: undefined,
            factors: { passkey: false, totp: false, password: true },
            user: { ...PERSON.user, photo: { url: "/brand/seal/mark-512.png", updated_at: new Date().toISOString() } },
          }),
        ),
      );
      await youSettingsStandIns(page);
      await page.route(/\/v1\/me\/saved(\?|$)/, (r) => r.fulfill(json({ saved: [], limit: 500 })));
      await page.route(/\/v1\/me\/saved-kinds(\?|$)/, (r) => r.fulfill(json({ kinds: [], starters: [], limit: 40, to_change: true })));
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route("**/v1/me/addresses", (r) => r.fulfill(json({ addresses: [] })));
      await page.route(/\/v1\/me\/chats(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0 })));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
      await page.route("**/v1/me/notifications", (r) => r.fulfill(json({ messages: true, updates: true, offers: false })));
      // The server has push keys: this browser's notifications are offered.
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ public_key: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U" })));
      await page.route("**/v1/me/privacy", (r) =>
        r.fulfill(
          json({
            shown_to_businesses: { name: "Ada Obi", phone: "+2348031234567", photo: false },
            businesses: [
              { business_id: b1, business: "Mama's Kitchen", chat_id: "0192e2e0-0000-7000-8000-00000000c301", orders: 3, last_order_at: "2026-11-02T10:00:00Z" },
              { business_id: "0192e2e0-0000-7000-8000-00000000b302", business: "Bola Salon", chat_id: null, orders: 1, last_order_at: "2026-10-12T10:00:00Z" },
            ],
            erase: { words: "Each business keeps its own records under Nigeria's Data Protection Act. To ask one to erase what it holds about you, ask it in its chat.", how: "ask_in_chat" },
          }),
        ),
      );
      await page.route("**/v1/me/delete", (r) => r.fulfill(json({ error: "You own a business on Taskiem.", owns_business: true, businesses: ["Ada Kitchen", "Ada Prints"] }, 409)));

      await page.route(/\/v1\/me\/(whatsapp|telegram)$/, (r) => r.fulfill(json({ enabled: false, linked: false, number: null })));
      await page.goto("/you/settings");
      await expect(page.getByTestId("you-photo").getByText("Only you see it.")).toBeVisible();
      await expect(page.getByTestId("you-notify-offers")).not.toBeChecked();
      await expect(page.getByTestId("you-push-on")).toHaveText("Notify me on this browser");
      await expect(page.getByTestId("you-notify-balance")).not.toBeChecked();
      await check("/you/settings with a photo and notifications");
      // "Not me" on a new sign-in: everywhere else is signed out, asked first.
      let out = 0;
      await page.route("**/v1/me/sign-out-others", (r) => (out++, r.fulfill(json({ signed_out: 2 }))));
      await page.getByRole("link", { name: "Secure your account" }).click();
      await expect(page).toHaveURL(/\/you\/settings\/secure$/);
      await check("/you/settings/secure");
      await page.getByTestId("secure-sign-out").click();
      expect(out).toBe(0);
      await page.getByTestId("confirm-ok").click();
      await expect(page.getByTestId("secure-account")).toContainText("Only this browser is signed in now.");
      expect(out).toBe(1);
      await page.goto("/you/settings/privacy");
      await expect(page.getByTestId("privacy-business")).toHaveCount(2);
      await check("/you/settings/privacy");
      await page.goto("/you/settings/delete");
      await expect(page.getByTestId("delete-proof")).toBeVisible();
      await check("/you/settings/delete");
      await page.getByRole("radio", { name: "Your password" }).check();
      await page.getByTestId("delete-proof").locator("input[type=password]").fill("pw");
      await page.getByTestId("delete-sure").check();
      await page.getByTestId("delete-account").click();
      await expect(page.getByTestId("delete-blocked")).toBeVisible();
      await check("deleting refused, businesses named");
      await page.goto("/account-deleted?told=1");
      await expect(page.getByTestId("account-deleted")).toBeVisible();
      await check("/account-deleted");
      expect(found, found.join("\n\n")).toEqual([]);
    });

test("dialogs keep focus inside and give it back when they close", async ({
  page,
}) => {
  await signIn(page);
  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Workflows" })
    .click();
  await page.getByRole("link", { name: "Forms", exact: true }).click();
  const opener = page
    .getByRole("button", { name: /^(New form|Make your first form)$/ })
    .first();
  await opener.click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  // Focus starts on the first field and Tab stays inside.
  await expect(dialog.getByLabel("What the form is called")).toBeFocused();
  for (let i = 0; i < 6; i++) {
    await page.keyboard.press("Tab");
    expect(
      await dialog.evaluate((d) => d.contains(document.activeElement)),
    ).toBe(true);
  }
  await page.keyboard.press("Shift+Tab");
  expect(await dialog.evaluate((d) => d.contains(document.activeElement))).toBe(
    true,
  );
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(opener).toBeFocused();
});

test.describe("on a phone-sized screen", () => {
  test.use({ viewport: { width: 390, height: 844 } });

  test("the menu opens as a drawer, works by keyboard, and pages fit the width", async ({
    page,
  }) => {
    await signIn(page);
    const menu = page.getByRole("button", { name: "Open menu" });
    const nav = page.getByRole("navigation", { name: "Main" });
    await expect(menu).toBeVisible();
    await expect(nav).toBeHidden();
    await expect(menu).toHaveAttribute("aria-expanded", "false");

    // Opens by keyboard; Tab stays in the drawer; Escape closes it and focus returns.
    await menu.focus();
    await page.keyboard.press("Enter");
    await expect(nav).toBeVisible();
    await expect(menu).toHaveAttribute("aria-expanded", "true");
    for (let i = 0; i < 25; i++) {
      await page.keyboard.press("Tab");
      expect(
        await nav.evaluate((n) => n.contains(document.activeElement)),
      ).toBe(true);
    }
    const found: string[] = [];
    let vs = await axe(page);
    if (vs.length > 0) found.push(describe("drawer open", vs));
    await page.keyboard.press("Escape");
    await expect(nav).toBeHidden();
    await expect(menu).toBeFocused();

    // Following a link closes the drawer.
    await menu.click();
    await nav.getByRole("link", { name: "Activity" }).click();
    await expect(
      page.getByRole("heading", { name: "Activity", exact: true }),
    ).toBeVisible();
    await expect(nav).toBeHidden();

    // No page scrolls sideways; wide tables scroll inside themselves.
    for (const path of [
      "/workflows",
      "/workflows/new",
      "/runs",
      "/connections",
      "/audit",
      "/members",
      "/staff",
      "/tasks",
      "/alerts",
      "/settings",
      "/dashboard",
      "/storefront",
      "/storefront/fronts",
      "/orders",
      "/orders/settings",
      "/storefront/orders",
      "/storefront/bookings",
      "/storefront/riders",
      "/storefront/deliveries",
      "/storefront/stock",
      "/storefront/suppliers",
      "/storefront/price-lists",
      "/chat",
      "/settings/links",
      "/settings/links/profile",
      "/trade-orders",
      "/schools",
      "/schools/classes",
    ]) {
      await open(page, path);
      const wide = await page.evaluate(
        () => document.documentElement.scrollWidth,
      );
      expect(wide, `${path} is ${wide}px wide`).toBeLessThanOrEqual(390);
      vs = await axe(page);
      if (vs.length > 0) found.push(describe(`${path} (390px)`, vs));
    }
    expect(found, found.join("\n\n")).toEqual([]);
  });
});

// Chats with people on You (people-chatting.md §5, §7, §8, §10.1, §11): the
// one Chats list with Requests, a chat with ticks, a reply, a forward, a
// warning, cards and a share card, a request, New chat with someone found,
// contacts, the privacy settings, blocked people and the bank account; the
// server's answers stood in for (people.spec.ts goes through them on the
// real server).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`chats with people pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const card = (id: string, extra: Record<string, unknown> = {}) => ({ id, name: "Kemi Adeyemi", deleted: false, contact_name: null, in_contacts: true, they_added_you: true, photo: null, last_seen_at: now, online: false, read_ticks: true, ...extra });
      const kemi = card("p1", { contact_name: "Kemi (school)", online: true });
      const chat = { id: "c1", kind: "person", person_id: "p1", name: "Kemi (school)", gone: false, last: "See you", last_mine: false, last_at: now, unread: 0, muted: false, archived: false, request: false, waiting: false, blocked: false, contact: true, phone: "+2348031234567", person: kemi };
      const req = { ...chat, id: "r1", person_id: "p2", name: "Tunde Bello", request: true, contact: false, phone: null, person: card("p2", { name: "Tunde Bello", in_contacts: false }) };
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) =>
        r.fulfill(
          json({
            chats: [
              { kind: "person", id: "c1", name: "Kemi (school)", person_id: "p1", last: "See you", last_mine: false, last_at: now, unread: 2, muted: false, archived: false, blocked: false, person: kemi },
              { kind: "business", id: "b1c", name: "Mama's Kitchen", business_id: "b1", last: "Your rice is ready", last_mine: false, last_at: now, unread: 0, muted: true, archived: false, blocked: false, verified: { phone: true, business: true, payments: false, months: 3 } },
            ],
            unread: 2,
            requests: 1,
          }),
        ),
      );
      await page.route("**/v1/me/people/c1", (r) => r.fulfill(json(chat)));
      await page.route("**/v1/me/people/r1", (r) => r.fulfill(json(req)));
      await page.route(/\/v1\/me\/people\/(c1|r1)\/read$/, (r) => r.fulfill({ status: 204 }));
      await page.route(/\/v1\/me\/people\/c1\/messages(\?|$)/, (r) =>
        r.fulfill(
          json({
            messages: [
              { id: "m1", mine: false, kind: "text", body: "Are you coming on Saturday?", read_at: now, created_at: now },
              { id: "m2", mine: true, kind: "text", body: "Yes, by noon", reply_to: "m1", status: "read", read_at: now, created_at: now, their_reaction: "👍" },
              { id: "m3", mine: true, kind: "text", body: "On my way", status: "delivered", read_at: null, created_at: now },
              { id: "m3b", mine: true, kind: "text", body: "Are you there?", status: "sent", read_at: null, created_at: now },
              { id: "m4", mine: false, kind: "text", body: "Look at this", forwarded: true, forwarded_many: true, read_at: now, created_at: now },
              { id: "m5", mine: false, kind: "text", body: "Pay into my account 0123456789", warn_transfer: true, read_at: now, created_at: now },
              { id: "m6", mine: false, kind: "card", body: "", card: { type: "product", title: "Jollof rice", business: "Mama's Kitchen", business_id: "b1", item_id: "1", price_kobo: 450_000 }, read_at: now, created_at: now },
              { id: "m7", mine: true, kind: "card", body: "", card: { type: "split", title: "Your share", amount_kobo: 300_000, what: "the cake", pay_to: { bank: "GTBank", account_number: "0123456789", account_name: "Ada Obi" }, paid: false }, status: "read", read_at: now, created_at: now },
              { id: "m8", mine: false, kind: "text", body: "This message was deleted", deleted: true, read_at: now, created_at: now },
              { id: "m9", mine: false, kind: "location", body: "", location: { lat: 6.5095, lng: 3.3711, label: "The gate on Herbert Macaulay" }, read_at: now, created_at: now },
            ],
            more: false,
          }),
        ),
      );
      await page.route(/\/v1\/me\/people\/r1\/messages(\?|$)/, (r) =>
        r.fulfill(json({ messages: [{ id: "q1", mine: false, kind: "text", body: "Hello, we met at the market", warn: true, read_at: null, created_at: now }], more: false })),
      );
      await page.route("**/v1/me/people/requests", (r) => r.fulfill(json({ requests: [req] })));
      const saturday = { id: "m1", mine: false, kind: "text", body: "Are you coming on Saturday?", read_at: now, created_at: now, starred: true };
      await page.route(/\/v1\/me\/people\/search\?/, (r) => r.fulfill(json({ results: [{ chat_id: "c1", chat, message: saturday, snippet: "Are you coming on Saturday?" }], more: true, next: "x" })));
      await page.route(/\/v1\/me\/people\/starred(\?|$)/, (r) => r.fulfill(json({ starred: [{ chat_id: "c1", chat, message: saturday, starred_at: now }], more: false })));
      await page.route(/\/v1\/me\/people(\?|$)/, (r) => r.fulfill(json({ chats: [chat], unread: 0, requests: 1 })));
      // Groups are searched, starred and invited beside (stage 5b): none here.
      await page.route(/\/v1\/me\/groups\/search\?/, (r) => r.fulfill(json({ results: [], more: false })));
      await page.route(/\/v1\/me\/groups\/starred(\?|$)/, (r) => r.fulfill(json({ starred: [], more: false })));
      await page.route("**/v1/me/groups/invites", (r) => r.fulfill(json({ invites: [] })));
      await page.route(/\/v1\/me\/groups(\?|$)/, (r) => r.fulfill(json({ groups: [], unread: 0, invites: 0, more: false })));
      await page.route("**/v1/me/people/blocked", (r) => r.fulfill(json({ people: [{ person_id: "p3", name: "Dayo Ola", chat_id: "c3", at: now }] })));
      await page.route("**/v1/me/contacts", (r) =>
        r.fulfill(json({ contacts: [{ ...kemi, source: "number", added_at: now }, { ...card("p4", { name: "Bola Ade", last_seen_at: null, online: null }), source: "link", added_at: now }] })),
      );
      await page.route("**/v1/me/privacy/people", (r) =>
        r.fulfill(json({ find_by_number: "contacts", find_from_contacts: true, message: "everyone", last_seen: "contacts", read_ticks: true, photo: "contacts", show_number: false })),
      );
      await page.route("**/v1/me/payout-account", (r) =>
        r.fulfill(json({ account: { bank: "GTBank", account_number: "0123456789", account_name: "Ada Obi" }, checked: false, words: "Taskiem does not check this account and moves no money." })),
      );
      await page.route("**/v1/people/lookup", (r) => r.fulfill(json({ found: true, person: card("p5", { name: "Chidi Eze", in_contacts: false }), add_token: "t" })));
      // A people chat offers "Tell me when they answer" when the server has keys.
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ public_key: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U" })));
      await page.route("**/v1/me/link", (r) => r.fulfill(json({ code: "ab23cd45ef", url: "http://localhost/p/ab23cd45ef", created_at: now, words: "Chat with me", qr: "/brand/seal/mark-512.png" })));

      await page.goto("/you");
      await expect(page.getByTestId("people-requests-entry")).toBeVisible();
      await expect(page.getByTestId("people-chat")).toBeVisible();
      await expect(page.getByTestId("chat-row-trust")).toHaveText("Phone checked · Business checked · Trading 3 months");
      await check("/you with people and businesses");
      await page.getByTestId("people-new-chat-open").click();
      await page.getByTestId("people-phone").fill("0803 000 1111");
      await page.getByTestId("people-find").click();
      await expect(page.getByTestId("people-found")).toBeVisible();
      await page.getByTestId("people-show-link").click();
      await expect(page.getByTestId("people-qr")).toBeVisible();
      await check("New chat");

      await page.goto("/you/people/c1");
      await expect(page.getByTestId("people-quote")).toBeVisible();
      await expect(page.getByTestId("people-forwarded")).toHaveText(/Forwarded many times/);
      await expect(page.getByTestId("people-transfer-warning")).toBeVisible();
      await expect(page.getByTestId("people-head-line")).toHaveText("online · +234 803 123 4567");
      await expect(page.getByTestId("people-ticks").first()).toBeVisible();
      await expect(page.getByTestId("people-place")).toContainText("The gate on Herbert Macaulay");
      await check("/you/people/{id}");
      // Sending a place: found, seen before it is sent.
      await page.context().grantPermissions(["geolocation"]);
      await page.context().setGeolocation({ latitude: 6.5095, longitude: 3.3711 });
      await page.getByTestId("people-share-button").click();
      await page.getByTestId("share-place").click();
      await check("send a place, asked");
      await page.getByTestId("place-find").click();
      await expect(page.getByTestId("place-preview")).toBeVisible();
      await check("send a place, seen");
      await page.getByTestId("people-place-sheet").getByRole("button", { name: /Close/ }).first().click();
      await page.getByRole("button", { name: "More about this chat" }).click();
      await page.getByTestId("people-info").click();
      await expect(page.getByTestId("people-kept")).toContainText("kept by Taskiem");
      await check("contact info");

      await page.goto("/you/people/requests");
      await expect(page.getByTestId("people-request")).toBeVisible();
      await check("/you/people/requests");
      await page.goto("/you/people/requests/r1");
      await expect(page.getByTestId("request-bar")).toBeVisible();
      await expect(page.getByTestId("people-scam-warning")).toBeVisible();
      await check("/you/people/requests/{id}");
      await page.getByTestId("request-block").click();
      await expect(page.getByTestId("people-report-sheet")).toBeVisible();
      await check("block and report");

      await page.goto("/you/people/search?q=saturday");
      await expect(page.getByTestId("people-found")).toBeVisible();
      await check("/you/people/search");
      await page.goto("/you/people/search?chat=c1&name=Kemi");
      await expect(page.getByRole("heading", { name: "Search in your chat with Kemi" })).toBeVisible();
      await check("/you/people/search in a chat");
      for (const [path, testid] of [
        ["/you/people/starred", "people-starred-row"],
        ["/you/people/contacts", "people-contact"],
        ["/you/settings/people", "people-privacy"],
        ["/you/settings/blocked", "people-blocked"],
        ["/you/settings/payout", "people-payout"],
      ] as const) {
        await page.goto(path);
        await expect(page.getByTestId(testid).first()).toBeVisible();
        await check(path);
      }
      expect(found, found.join("\n\n")).toEqual([]);
    });

// People groups on You (people-chatting.md §9, stage 5b): a group in the one
// Chats list with an invite in Requests, New group with what each add did,
// a group with every kind of message (events, Taskiem's, mentions,
// reactions counted, our ticks, a warning), Read by, a group's info as an
// admin (members, invited, settings, the link and who waits), reporting a
// member, a closed group's notice and appeal, search in a group, and a
// group's link signed out; the server's answers stood in for (groups.spec.ts
// goes through them on the real server).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`people groups pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const card = (id: string, name: string) => ({ id, name, deleted: false, contact_name: null, in_contacts: true, they_added_you: true, photo: null, last_seen_at: now, online: false, read_ticks: true });
      const group = (over: Record<string, unknown> = {}) => ({
        id: "g1",
        kind: "group",
        name: "Yaba friends",
        description: "Saturday football and jollof",
        photo: null,
        members: 3,
        role: "admin",
        left: false,
        admins_only_post: false,
        admins_only_edit: true,
        approve_joins: true,
        can_post: true,
        can_edit: true,
        muted: false,
        archived: false,
        mentions: true,
        unread: 1,
        mentioned: true,
        last: "@Ada see you",
        last_mine: false,
        last_sender: "Bola Ade",
        last_at: now,
        joined_at: now,
        join_requests: 1,
        ...over,
      });
      const closedWords = "Taskiem's moderators closed this group. No one can send messages in it, and it will be deleted on Fri 18 Dec 2026 unless its admins appeal.";
      const closed = group({ id: "g2", name: "Market deals", role: "admin", can_post: false, can_edit: false, closed: { at: now, until: now, words: closedWords, can_appeal: true, action_id: "a1", reason: "Scams" } });
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route("**/v1/me/push/key", (r) => r.fulfill({ status: 404, contentType: "application/json", body: "{}" }));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) =>
        r.fulfill(json({ chats: [{ kind: "group", id: "g1", name: "Yaba friends", last: "@Ada see you", last_mine: false, last_at: now, unread: 1, muted: false, archived: false, blocked: false, group: group() }], unread: 1, requests: 0, invites: 1 })),
      );
      await page.route("**/v1/me/groups/invites", (r) => r.fulfill(json({ invites: [{ group_id: "g9", name: "Church choir", photo: null, invited_by: "p2", by: "Bola Ade", at: now }] })));
      await page.route("**/v1/me/people/requests", (r) => r.fulfill(json({ requests: [] })));
      await page.route(/\/v1\/me\/people(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
      await page.route(/\/v1\/me\/groups(\?|$)/, (r) => r.fulfill(json({ groups: [group()], unread: 1, invites: 1, more: false })));
      await page.route("**/v1/me/contacts", (r) => r.fulfill(json({ contacts: [{ ...card("p2", "Bola Ade"), source: "number", added_at: now }, { ...card("p3", "Chidi Eze"), source: "link", added_at: now }] })));
      await page.route(/\/v1\/me\/groups\/g1(\?|$)/, (r) => r.fulfill(json(group())));
      await page.route(/\/v1\/me\/groups\/g2(\?|$)/, (r) => r.fulfill(json(closed)));
      await page.route(/\/v1\/me\/groups\/g[12]\/read$/, (r) => r.fulfill({ status: 204 }));
      const members = {
        members: [
          { person_id: "me", name: "Ada Obi", role: "admin", joined_at: now, you: true },
          { person_id: "p2", name: "Bola Ade", role: "member", joined_at: now, you: false, person: card("p2", "Bola Ade") },
          { person_id: "p3", name: "Chidi Eze", role: "admin", joined_at: now, you: false, person: card("p3", "Chidi Eze") },
        ],
        invited: [{ person_id: "p4", name: "Dayo Ola", at: now }],
        waiting: [{ person_id: "p5", name: "Efe Ige", at: now }],
      };
      await page.route(/\/v1\/me\/groups\/g[12]\/members$/, (r) => r.fulfill(json(members)));
      await page.route(/\/v1\/me\/groups\/g[12]\/link$/, (r) => r.fulfill(json({ on: true, code: "ab23cd45ef", url: "http://localhost/g/ab23cd45ef", created_at: now, words: "Join my group", qr: "/brand/seal/mark-512.png" })));
      await page.route(/\/v1\/me\/groups\/g[12]\/media(\?|$)/, (r) => r.fulfill(json({ messages: [], more: false })));
      await page.route(/\/v1\/me\/groups\/g[12]\/joins$/, (r) => r.fulfill(json({ requests: [{ person_id: "p5", name: "Efe Ige", at: now }] })));
      const event = (id: string, type: string, body: string, taskiem = false) => ({ id, group_id: "g1", mine: false, sender_id: taskiem ? null : "p2", sender: taskiem ? "Taskiem" : "Bola Ade", kind: "event", body, event: { type, actor_id: "p2" }, created_at: now });
      await page.route(/\/v1\/me\/groups\/g1\/messages(\?|$)/, (r) =>
        r.fulfill(
          json({
            messages: [
              event("e1", "created", "Ada Obi made the group"),
              { id: "m1", group_id: "g1", mine: false, sender_id: "p2", sender: "Bola Ade", kind: "text", body: "Who is coming on Saturday?", created_at: now, reactions: [{ reaction: "👍", count: 2 }], my_reaction: "👍" },
              { id: "m2", group_id: "g1", mine: true, sender_id: "me", sender: "You", kind: "text", body: "@Chidi Eze bring the ball", mentions: ["p3"], reply_to: "m1", status: "read", created_at: now },
              { id: "m3", group_id: "g1", mine: false, sender_id: "p3", sender: "Chidi Eze", kind: "text", body: "@Ada see you", mentions: ["me"], mentions_me: true, created_at: now },
              { id: "m4", group_id: "g1", mine: false, sender_id: null, sender: "Deleted account", kind: "text", body: "Pay into my account 0123456789", warn_transfer: true, warn: true, created_at: now },
              { id: "m5", group_id: "g1", mine: true, sender_id: "me", sender: "You", kind: "card", body: "", card: { type: "split", title: "Your share", amount_kobo: 300_000, what: "the ball", pay_to: { bank: "GTBank", account_number: "0123456789", account_name: "Ada Obi" }, paid: true, paid_by_me: false }, status: "delivered", created_at: now },
              event("e2", "taskiem_link_off", "Taskiem's moderators turned this group's invite link off.", true),
            ],
            more: false,
          }),
        ),
      );
      await page.route(/\/v1\/me\/groups\/g2\/messages(\?|$)/, (r) =>
        r.fulfill(json({ messages: [{ ...event("e3", "taskiem_closed", closedWords, true), group_id: "g2" }], more: false })),
      );
      await page.route(/\/v1\/me\/groups\/g1\/messages\/m2\/info$/, (r) =>
        r.fulfill(json({ read_by: [{ person_id: "p3", name: "Chidi Eze", at: now }], delivered_to: [{ person_id: "p2", name: "Bola Ade", at: now }], waiting: 0 })),
      );
      await page.route(/\/v1\/me\/groups\/search\?/, (r) =>
        r.fulfill(json({ results: [{ group_id: "g1", group: group(), message: { id: "m1", group_id: "g1", mine: false, sender_id: "p2", sender: "Bola Ade", kind: "text", body: "Who is coming on Saturday?", created_at: now }, snippet: "Who is coming on Saturday?" }], more: false })),
      );
      await page.route(/\/v1\/me\/groups$/, (r) =>
        r.request().method() === "POST" ? r.fulfill(json({ group: group({ id: "g3", name: "Book club" }), added: [{ person_id: "p2", state: "added" }, { person_id: "p3", state: "invited" }] }, 201)) : r.fallback(),
      );
      await page.route("**/v1/group-links/ab23cd45ef", (r) => r.fulfill(json({ code: "ab23cd45ef", link: "http://localhost/g/ab23cd45ef", name: "Yaba friends", photo: null, members: 3, full: false })));

      await page.goto("/you");
      await expect(page.getByTestId("group-chat")).toBeVisible();
      await expect(page.getByTestId("people-requests-entry")).toContainText("Invites to groups");
      await check("/you with a group");
      await page.getByTestId("group-new-open").click();
      await page.getByTestId("group-new-name").fill("Book club");
      await page.getByTestId("group-pick-person").first().check();
      await page.getByTestId("group-pick-person").nth(1).check();
      await check("New group");
      await page.getByTestId("group-new-make").click();
      await expect(page.getByTestId("group-added-row")).toHaveCount(2);
      await expect(page.getByTestId("group-added")).toContainText("Invited: they'll see it in their Requests");
      await check("New group made");

      await page.goto("/you/people/requests");
      await expect(page.getByTestId("group-invite")).toBeVisible();
      await check("/you/people/requests with a group invite");

      await page.goto("/you/groups/g1");
      await expect(page.getByTestId("group-event").first()).toBeVisible();
      await expect(page.getByTestId("group-mentions-me")).toBeVisible();
      await expect(page.getByTestId("group-mention").first()).toBeVisible();
      await expect(page.getByTestId("group-reactions")).toBeVisible();
      await expect(page.getByTestId("group-transfer-warning")).toBeVisible();
      await expect(page.getByTestId("group-sender").first()).toBeVisible();
      await check("/you/groups/{id}");
      const mine = page.getByTestId("group-message").filter({ hasText: "bring the ball" });
      await mine.hover();
      await mine.locator(".bubble-chevron").click({ force: true });
      await page.getByTestId("chat-more").getByRole("button", { name: "Message info", exact: true }).click();
      await expect(page.getByTestId("group-read-by-list")).toContainText("Chidi Eze");
      await check("Read by");

      await page.goto("/you/groups/g1/info");
      await expect(page.getByTestId("group-member")).toHaveCount(3);
      await expect(page.getByTestId("group-invited")).toBeVisible();
      await expect(page.getByTestId("group-waiting")).toBeVisible();
      await expect(page.getByTestId("group-qr")).toBeVisible();
      await check("/you/groups/{id}/info");
      await page.getByTestId("group-add-open").click();
      await expect(page.getByTestId("group-add-sheet")).toBeVisible();
      await check("add people");
      await page.getByTestId("group-add-sheet").getByRole("button", { name: /Close/ }).first().click();
      await page.getByTestId("group-member-report").first().click();
      await expect(page.getByTestId("group-report-sheet")).toBeVisible();
      await check("report a member");

      await page.goto("/you/groups/g2");
      await expect(page.getByTestId("group-closed")).toBeVisible();
      await check("a closed group");
      await page.goto("/you/groups/g2/info");
      await expect(page.getByTestId("group-appeal-text")).toBeVisible();
      await check("a closed group's info with the appeal");

      await page.goto("/you/people/search?q=saturday&group=g1&name=Yaba%20friends");
      await expect(page.getByTestId("group-found")).toBeVisible();
      await check("search in a group");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// A group's link signed out (people-chatting §9, A4): its name, photo and count, Join on Taskiem.
for (const scheme of ["light", "dark"] as const)
  test(`a group's link passes axe, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.route("**/v1/group-links/ab23cd45ef", (r) =>
      r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ code: "ab23cd45ef", link: "http://localhost/g/ab23cd45ef", name: "Yaba friends", photo: null, members: 12, full: false }) }),
    );
    await page.goto("/g/ab23cd45ef");
    await expect(page.getByTestId("group-link-signin")).toBeVisible();
    await expect(page.getByTestId("group-link-count")).toContainText("12 members");
    const vs = await axe(page);
    expect(vs, describe("/g/{code}", vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });

// A person's link signed out (people-chatting §5.2): the name, Chat on Taskiem.
for (const scheme of ["light", "dark"] as const)
  test(`a person's link passes axe, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.route("**/v1/person-links/ab23cd45ef", (r) =>
      r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ code: "ab23cd45ef", link: "http://localhost/p/ab23cd45ef", name: "Kemi Adeyemi", photo: null, app: "https://taskiem.test/app" }) }),
    );
    await page.goto("/p/ab23cd45ef");
    await expect(page.getByTestId("person-link-chat")).toBeVisible();
    const vs = await axe(page);
    expect(vs, describe("/p/{code}", vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });

// A company's app at its link, signed out (business-apps.md §6.9): what it is, who runs it, and signing in to add it.
for (const scheme of ["light", "dark"] as const)
  test(`an app's link passes axe, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.route("**/v1/app-links/gorro", (r) =>
      r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ handle: "gorro", name: "Gorro", about: "Savings, loans and Ajo", colour: "purple", business: "Gorro", checked_as: "Gorro Microfinance Bank Ltd", app: "https://taskiem.test/app" }) }),
    );
    await page.goto("/a/gorro");
    await expect(page.getByTestId("app-link-sign-in")).toBeVisible();
    const vs = await axe(page);
    expect(vs, describe("/a/{handle}", vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });

// People chats' safety (people-chatting "As built: stage 5a gaps, safety and
// moderation"): the operator console's moderators' screens (reports of
// people and businesses, a report opened with its photo, held messages and
// verdicts, a person's standing, appeals, lawful requests), the person's
// Your standing with an appeal, and the published count of lawful requests
// signed out; the server's answers stood in for (ops-people.spec.ts goes
// through them on the real server).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`people safety screens pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const later = new Date(Date.now() + 7 * 864e5).toISOString();
      const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64");
      const ops = (path: string, body: unknown) => page.route(`**/v1/ops${path}`, (r) => r.fulfill(json(body)));
      await ops("/me", { operator: { id: "o1", email: "mod@taskiem.test", name: "Mod", auth_method: "passkey", expires_at: later, roles: ["owner"] }, reviewer: false, can: ["trust", "lawful", "health.view", "business.view"] });
      await ops("/people/overview", {
        open: { people_reports: 2, customer_reports: 1, held: 3, appeals: 1, lawful_requests: 1 },
        closures_waiting: [
          { action_id: "a7", person_id: "p7", name: "Bola Ade", why: "owns_business", since: now, businesses: ["Mama's Kitchen"] },
          { action_id: "a8", person_id: "p8", name: "Kunle Oni", why: "failed", since: now, businesses: [] },
        ],
        storage: [
          { table: "people_files", rows: 1200, bytes: 734003200 },
          { table: "people_messages", rows: 98000, bytes: 52428800 },
        ],
        storage_words: "People chats take 750.0 MB on disk.",
      });
      const row = { id: "r1", reporter_id: "p1", detached: false, reported_id: "p2", reported_name: "Dayo Ola", reported_gone: false, reported_suspended: false, reason: "scam", note: "Wants money first", from_request: true, files: 1, sealed: true, status: "open", created_at: now, reviewed_by: null, reviewed_at: null, reports_against: 2 };
      await page.route(/\/v1\/ops\/people\/reports\?/, (r) => r.fulfill(json({ reports: [row, { ...row, id: "r2", status: "reviewed", reviewed_by: "operator:ana@taskiem.test", reviewed_at: now, detached: true }, { ...row, id: "r3", reported_id: null, reported_name: "", from_request: false, group_id: "g1" }] })));
      await page.route(/\/v1\/ops\/customer-reports\?/, (r) =>
        r.fulfill(json({ reports: [{ id: "cr1", reporter_id: "p1", detached: false, tenant_id: "t1", business: "Mama's Kitchen", reason: "abuse", note: "", messages: 4, status: "open", created_at: now, reviewed_by: null, reviewed_at: null }] })),
      );
      await page.route(/\/v1\/ops\/people\/reports\/r1\?why=/, (r) =>
        r.fulfill(
          json({
            report: { id: "r1", reporter_id: "p1", reported_id: "p2", reported_name: "Dayo Ola", reason: "scam", note: "Wants money first", from_request: true, status: "open", created_at: now, reviewed_by: null, reviewed_at: null, review_note: null },
            messages: [
              { id: "m2", from_reporter: false, kind: "media", body: "Only 5000 naira", attachment: { kind: "photo", type: "image/png", size: 68, name: "dress.png" }, file: true, at: now },
              { id: "m1", from_reporter: false, kind: "text", body: "Hello, send the code you got", at: now },
            ],
            files: [{ message_id: "m2", type: "image/png", size: 68 }],
            sealed: true,
          }),
        ),
      );
      await page.route(/\/v1\/ops\/people\/reports\/r1\/files\/m2\?why=/, (r) => r.fulfill({ status: 200, contentType: "image/png", body: png }));
      const held = { id: "h1", sender_id: "p2", sender_name: "Dayo Ola", recipient_id: "p1", recipient_name: "Ada Obi", kind: "text", reasons: ["code", "prize"], has_file: false, state: "held", created_at: now, decided_by: null, decided_at: null };
      await page.route(/\/v1\/ops\/people\/held\?/, (r) => r.fulfill(json({ held: [held] })));
      await page.route(/\/v1\/ops\/people\/held\/h1\?why=/, (r) =>
        r.fulfill(json({ held: { ...held, file_type: null, file_size: null, decision_note: null, released_message: null }, message: { body: "You have won! Send me the code" } })),
      );
      await ops("/people/verdicts", { verdicts: [{ from_person: "p2", from_name: "Dayo Ola", to_person: "p1", to_name: "Ada Obi", verdict: "hold", reasons: ["code"], at: now }] });
      await ops("/people/persons/p2", {
        person: { id: "p2", name: "Dayo Ola", active: true, deleted: false, suspended: false, created_at: now, reports_against: 2, held: 3, verdicts_week: 4, device_accounts: 3, requests_waiting: 1, requests_accepted: 0, requests_refused: 5 },
        actions: [{ id: "a1", action: "limit", reason: "Many requests deleted", operator: "operator:ana@taskiem.test", report_id: null, until: later, lifted_at: null, lifted_by: null, lift_reason: null, closed_at: null, close_note: null, created_at: now, appeal_id: null, appeal_state: null, appeal_text: null, appeal_at: null }],
        in_business: "in_business",
        closures_waiting: [{ action_id: "a1", person_id: "p2", name: "Dayo Ola", why: "in_business", since: now, businesses: ["Mama's Kitchen"] }],
      });
      await page.route(/\/v1\/ops\/people\/appeals\?/, (r) =>
        r.fulfill(json({ appeals: [{ id: "ap1", action_id: "a1", person_id: "p2", name: "Dayo Ola", action: "limit", action_reason: "Many requests deleted", operator: "operator:ana@taskiem.test", until: later, text: "I sell clothes and message buyers who asked me to.", state: "open", created_at: now, decided_by: null, decided_at: null, decision_note: null }] })),
      );
      const lawful = { id: "l1", authority: "Nigeria Police Force", reference: "NPF/CID/2026/114", legal_basis: "Cybercrimes Act 2015 s.38, court order of 2 Nov 2026", person_id: "p2", person_name: "Dayo Ola", from: now, to: later, with_person_id: null, files: false, scope_note: "", received_at: now, recorded_by: "operator:ana@taskiem.test", recorded_at: now, approved_by: null, approved_at: null, state: "recorded", answered_by: null, answered_at: null, messages_given: null, refused_reason: null, told_at: null, not_told_reason: null };
      await ops("/lawful-requests", { requests: [lawful] });
      await ops("/lawful-requests/l1", { request: lawful });
      const time = (mid: number | null, slow: number | null) => ({ mid, slow });
      const place = (name: string, said: number, timed: number, total: number | null, slow: number | null) => ({
        place: name, said, timed, total: time(total, slow), sending: time(620, 2400), waiting: time(40, 300), hearing: time(1100, 2600), reading: time(90, 410), showing: time(total === null ? null : 900, slow === null ? null : 1900),
      });
      const use = (name: string, said: number) => ({
        name, said, recorded: Math.round(said * 0.6), to_check: Math.round(said * 0.1), answered: Math.round(said * 0.15), asked: Math.round(said * 0.1), not_read: Math.round(said * 0.04), not_heard: Math.round(said * 0.01), undone: Math.round(said * 0.02), put_right: Math.round(said * 0.03),
      });
      await page.route(/\/v1\/ops\/voice\?days=/, (r) =>
        r.fulfill(json({
          days: 30, target_ms: 3000, businesses: 214, people: 391,
          now: { languages: ["English", "Nigerian Pidgin"], reads: true, provider: "openai", host: "api.openai.com", model: "whisper-1", ends_at: later },
          places: [place("all", 12840, 9012, 2900, 6400), place("short", 9120, 7450, 2600, 5100), place("app", 8800, 6900, 2700, 5900), place("web", 2600, 2112, 3400, 7200), place("chat", 1440, 0, null, null)],
          total: use("All", 12840),
          areas: [use("Sales", 7200), use("Money in and out", 2900), use("Staff and payroll", 1240), use("Not understood", 640)],
          languages: [use("English", 9100), use("Nigerian Pidgin", 3100), use("Not known", 640)],
        })),
      );

      await page.route(/\/v1\/ops\/review-work\//, (r) =>
        r.fulfill(json({ waits: true, taken_by: "operator:mod@taskiem.test", taken_at: now, mine: false, notes: [{ id: "n1", text: "Asked for the receipt", by: "operator:mod@taskiem.test", at: now, mine: true }] })),
      );
      for (const [path, testid] of [
        ["/ops/people", "ops-people-storage"],
        ["/ops/people/reports", "ops-people-report"],
        ["/ops/people/reports?kind=business", "ops-customer-report"],
        ["/ops/people/held", "ops-held"],
        ["/ops/people/persons/p2", "ops-person-signals"],
        ["/ops/people/appeals", "ops-appeal"],
        ["/ops/lawful", "ops-lawful"],
        ["/ops/lawful/l1", "ops-lawful-detail"],
        ["/ops/voice", "ops-voice"],
      ] as const) {
        await page.goto(path);
        await expect(page.getByTestId(testid).first()).toBeVisible();
        await check(path);
      }
      await page.goto("/ops/people/persons/p2");
      await page.getByTestId("ops-lift-open").click();
      await expect(page.getByLabel(/Why you are lifting/)).toBeVisible();
      await check("lifting a decision");
      await page.goto("/ops/lawful");
      await page.getByRole("button", { name: "Record a request" }).click();
      await expect(page.getByTestId("ops-lawful-record")).toBeVisible();
      await check("record a lawful request");
      await page.goto("/ops/people/reports/r1");
      await expect(page.getByTestId("ops-why")).toBeVisible();
      await check("why are you opening this report");
      await page.getByLabel(/Your reason/).fill("Handling the queue");
      await page.getByRole("button", { name: "Open report" }).click();
      await expect(page.getByTestId("ops-report-message")).toHaveCount(2);
      await page.getByRole("button", { name: /Show the photo/ }).click();
      await expect(page.getByRole("img", { name: /Photo sent/ })).toBeVisible();
      await check("/ops/people/reports/{id}");
      await page.goto("/ops/people/held/h1");
      await page.getByLabel(/Your reason/).fill("Handling the queue");
      await page.getByRole("button", { name: "Open message" }).click();
      await expect(page.getByTestId("ops-held-message")).toContainText("You have won");
      await check("/ops/people/held/{id}");
      // A group's page (5b): opened saying why; members, reports, decisions, and its actions.
      await page.route(/\/v1\/ops\/people\/groups\/g1\?why=/, (r) =>
        r.fulfill(
          json({
            group: { id: "g1", created_at: now, created_by: "p2", creator_name: "Dayo Ola", members: 41, admins: 2, link_on: false, last_message_at: now, closed_at: now, close_until: later, link_stopped_at: now, reports: 3, held: 1 },
            gone: false,
            members: [
              { person_id: "p2", name: "Dayo Ola", role: "admin", how: "created", joined_at: now, left_at: null, left_how: null, deleted: false, suspended: false },
              { person_id: "p1", name: "Ada Obi", role: "member", how: "link", joined_at: now, left_at: now, left_how: "left", deleted: false, suspended: false },
            ],
            reports: [{ id: "r3", reporter_id: "p1", reported_id: null, reported_name: "", reason: "scam", status: "open", created_at: now }],
            actions: [{ id: "ga1", action: "group_close", reason: "Selling fake prizes", operator: "operator:ana@taskiem.test", report_id: "r3", until: later, lifted_at: null, lifted_by: null, lift_reason: null, closed_at: null, close_note: null, created_at: now, appeal_id: "ap2", appeal_state: "open", appeal_text: "We are real", appeal_at: now }],
          }),
        ),
      );
      await page.goto("/ops/people/groups/g1");
      await page.getByLabel(/Your reason/).fill("Handling the queue");
      await page.getByRole("button", { name: "Open group" }).click();
      await expect(page.getByTestId("ops-group")).toContainText("Closed");
      await expect(page.getByTestId("ops-group-member")).toHaveCount(2);
      await check("/ops/people/groups/{id}");

      // The person's side: the notice on You and Your standing with an appeal.
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
      // Seen once Your standing is opened, as the server keeps it.
      let unseen = 1;
      await page.route("**/v1/me/standing/seen", (r) => ((unseen = 0), r.fulfill({ status: 204 })));
      await page.route("**/v1/me/standing", (r) =>
        r.fulfill(
          json({
            state: "limited",
            words: "You can send only a few message requests to people you don't know, until Wed 25 Nov 2026.",
            until: later,
            unseen,
            appeal_words: "If you think a decision is wrong, tell us why. A different moderator reads your appeal, and we tell you what they decide.",
            actions: [
              { id: "a1", action: "limit", reason: "Many of your requests were deleted.", at: now, until: later, in_force: true, lifted_at: null, seen: false, words: "You can send only a few message requests to people you don't know, until Wed 25 Nov 2026.", can_appeal: true, appeal: null },
              { id: "a0", action: "warn", reason: "Asking strangers for codes.", at: now, until: null, in_force: false, lifted_at: null, seen: true, words: "", can_appeal: false, appeal: { id: "ap0", text: "It was a joke", state: "upheld", at: now, decided_at: now, note: "Codes are never asked for." } },
            ],
          }),
        ),
      );
      await page.goto("/you");
      await expect(page.getByTestId("standing-notice")).toBeVisible();
      await check("/you with a standing notice");
      // Opened from the notice (in the page, not a new load): once read, the
      // notice is gone on You.
      await page.getByTestId("standing-notice").getByRole("link").click();
      await expect(page).toHaveURL(/\/you\/settings\/standing$/);
      await expect(page.getByTestId("standing-now")).toContainText("Your message requests are limited");
      await expect(page.getByTestId("standing-notice")).toHaveCount(0);
      await page.getByTestId("standing-appeal-open").click();
      await check("/you/settings/standing");
      await expect.poll(() => unseen).toBe(0);
      await page.getByRole("navigation", { name: "You" }).getByRole("link", { name: "Chats" }).click();
      await expect(page).toHaveURL(/\/you$/);
      await expect(page.getByTestId("standing-notice")).toHaveCount(0);
      expect(found, found.join("\n\n")).toEqual([]);
    });

// The published count of lawful requests, signed out (people-chatting §8.5).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`the transparency page passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await page.route("**/v1/transparency/lawful-requests", (r) =>
        r.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({ periods: [{ year: 2026, half: 1, label: "January to June 2026", received: 2, answered: 1, refused: 1, pending: 0 }], words: "Taskiem answers only proper legal process." }),
        }),
      );
      await page.goto("/transparency");
      await expect(page.getByTestId("transparency-period").filter({ hasText: "January to June 2026" })).toContainText("2 received, 1 answered, 1 refused.");
      const vs = await axe(page);
      expect(vs, describe("/transparency", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// The privacy notice and how to delete an account, signed out (Google Play asks both).
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`the privacy and account deletion pages pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await page.route("**/v1/app/config", (r) => r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ support_email: "help@taskiem.test" }) }));
      for (const [path, id] of [["/privacy", "privacy"], ["/delete-account", "delete-account"]] as const) {
        await page.goto(path);
        await expect(page.getByTestId(id)).toBeVisible();
        await expect(page.getByTestId("legal-email").first()).toHaveAttribute("href", "mailto:help@taskiem.test");
        const vs = await axe(page);
        expect(vs, describe(path, vs)).toEqual([]);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      }
      await expect(page.getByTestId("delete-steps-app")).toContainText("Delete your account");
    });

// Pay on a rider (paying people, phase 2): the riders' pay page with a Pay
// on each rider whose bank account is kept, and the Pay sheet it opens
// (what for: a delivery), signed in as a new owner. The riders and pay
// APIs are stood in for: the e2e server sends no rider messages.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Pay on a rider passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Rider Pay ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@riderpay.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const rider = "0192e2e0-0000-7000-8000-00000000e001";
      await page.route("**/v1/riders/owed", (q) => q.fulfill(fulfil({ owed: [] })));
      await page.route("**/v1/riders/pay", (q) =>
        q.fulfill(fulfil({ workflow_id: null, payouts: [], lines: [{ rider_id: rider, rider: "Musa Bello", deliveries: 3, fees_kobo: 450_000, owed_kobo: 0, net_kobo: 450_000, bank: "GTBank ••6789" }] })),
      );
      let body: unknown;
      await page.route("**/v1/payments", (q) => {
        body = q.request().postDataJSON();
        return q.fulfill(
          fulfil({
            payment: {
              id: "0192e2e0-0000-7000-8000-00000000e002", saved_id: null, personal: false, payee: "Musa Bello", bank_name: "Guaranty Trust Bank", account: "••6789",
              account_name: "MUSA BELLO", amount_kobo: 450_000, purpose: "delivery", purpose_note: "", note: "", first_payment: false, changed_account: false, needs_ok: "",
              status: "prepared", reason: null, fee_kobo: null, started_from: "tools", prepared_by: "user:ada", confirmed_by: null,
              created_at: new Date().toISOString(), confirmed_at: null, finished_at: null, again: false,
            },
          }),
        );
      });
      await page.goto("/storefront/riders/pay");
      const row = page.getByTestId("rider-due").filter({ hasText: "Musa Bello" });
      await expect(row).toContainText("GTBank ••6789");
      let vs = await axe(page);
      expect(vs, describe("/storefront/riders/pay with Pay", vs)).toEqual([]);
      await row.getByRole("button", { name: "Pay Musa Bello" }).click();
      const sheet = page.getByTestId("pay-sheet");
      await expect(sheet.getByTestId("pay-rider-lead")).toContainText("GTBank ••6789");
      await expect(sheet.getByLabel("How much? in naira")).toHaveValue("4,500");
      await expect(sheet.getByRole("group", { name: "What is it for?" }).getByRole("button", { name: "a delivery" })).toHaveAttribute("aria-pressed", "true");
      vs = await axe(page);
      expect(vs, describe("the Pay sheet for a rider", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await sheet.getByTestId("pay-prepare").click();
      await expect(sheet.getByTestId("pay-name")).toHaveText("MUSA BELLO");
      expect(body).toEqual({ from: "tools", rider_id: rider, amount_kobo: 450_000, purpose: "delivery" });
    });

// Pay several people (paying people, phase 3): one list's page, to
// confirm with a row held out and a changed account, and once sent with
// rows paid, waiting and failed. The batch API is stood in for: the e2e
// server has no payments account to pay from.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`A list of people to pay passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Pay List ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@paylist.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const pay = (id: string, payee: string, status: string, over: Record<string, unknown> = {}) => ({
        id, saved_id: null, personal: false, payee, bank_name: "GTBank", account: "••6789", account_name: payee.toUpperCase(), amount_kobo: 450_000, purpose: "delivery",
        purpose_note: "", note: "", first_payment: false, changed_account: false, needs_ok: "", status, reason: null, fee_kobo: null, run_id: null, started_from: "tools",
        prepared_by: "user:ada", confirmed_by: null, created_at: now, confirmed_at: null, finished_at: null, again: false, ...over,
      });
      const list = (status: string, payments: ReturnType<typeof pay>[]) => ({
        id: "0192e2e0-0000-7000-8000-00000000f001", title: "Riders, week 45", kind: "riders", status, created_by: "user:ada", created_at: now, confirmed_at: status === "sent" ? now : null,
        payments, total_kobo: 450_000 * payments.length, count: payments.length, paid_kobo: 450_000, waiting: 1, failed: 1,
      });
      let sent = false;
      await page.route(
        (u) => u.pathname.startsWith("/v1/payment-batches/"),
        (q) =>
          q.fulfill(
            fulfil({
              batch: sent
                ? list("sent", [pay("p1", "Musa Bello", "paid"), pay("p2", "Kemi Ade", "waiting_ok"), pay("p3", "Tunde Bello", "failed", { reason: "account closed" })])
                : list("prepared", [pay("p1", "Musa Bello", "prepared", { first_payment: true }), pay("p2", "Kemi Ade", "prepared", { changed_account: true })]),
            }),
          ),
      );
      await page.goto("/payments/batches/0192e2e0-0000-7000-8000-00000000f001");
      await expect(page.getByTestId("batch-status")).toHaveText("To confirm");
      await expect(page.getByTestId("batch-warn-changed")).toBeVisible();
      let vs = await axe(page);
      expect(vs, describe("a list to confirm", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      sent = true;
      await page.reload();
      await expect(page.getByTestId("batch-status")).toHaveText("Waiting for an OK");
      await expect(page.getByTestId("batch-approve")).toBeVisible();
      vs = await axe(page);
      expect(vs, describe("a list sent", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// Your list to pay, collected from messages (Pay several people, From
// messages): a row from a link chat, one from a photo with no amount yet,
// the check held up until it has one. The list's API is stood in for.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Your list to pay passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      // The theme the app shows is the one kept in this browser.
      await page.addInitScript((t) => {
        try {
          localStorage.setItem("taskiem-theme", t);
        } catch {
          // the default theme, then
        }
      }, scheme);
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Collect ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@collect.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const now = new Date().toISOString();
      const row = (id: string, name: string, amount: number | null, source: Record<string, string>) => ({
        id, saved_id: null, payee: "", title: "Account ••6789", name, bank_name: "GTBank", last4: "6789", amount_kobo: amount, purpose: "", note: "", source, added_at: now,
      });
      const rows = [
        row("0192e2e0-0000-7000-8000-00000000c001", "Chidi Okeke", 4_500_000, { kind: "link", chat: "L1", message: "m1" }),
        row("0192e2e0-0000-7000-8000-00000000c002", "Tunde", null, { kind: "photo", chat: "customer:C1", message: "m2" }),
      ];
      await page.route(
        (u) => u.pathname === "/v1/pay-collection",
        (q) => q.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ rows, count: 2, total_kobo: 4_500_000, no_amount: 1, in_batch: null }) }),
      );
      await page.goto("/payments/several/list");
      await expect(page.getByTestId("collect-row")).toHaveCount(2);
      await page.getByTestId("collect-check").click();
      await expect(page.getByTestId("collect-blocked")).toBeVisible();
      const vs = await axe(page);
      expect(vs, describe("your list to pay", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// Where we pay a staff member (outside payroll): their page with the
// account linked, Pay and the owner's Change and Unlink, choosing one of
// the saved accounts, and Add staff in Pay several people with someone
// not payable. The staff and saved APIs are stood in for.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Where we pay a staff member passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Staff Pay ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@staffpay.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const musa = "0192e2e0-0000-7000-8000-00000000a201";
      const acct = { saved_id: "0192e2e0-0000-7000-8000-00000000b201", name: "musa", title: "Musa Bello", bank_name: "Access Bank", last4: "6789", account_name: "MUSA BELLO", linked_at: new Date().toISOString() };
      const person = (id: string, name: string, linked: typeof acct | null) => ({ user_id: id, name, phone: "•••4567", roles: ["cashier"], chat: true, profile: { title: "", note: "", rota: [] }, pay_account: linked });
      await page.route(
        (u) => u.pathname.startsWith("/v1/staff"),
        (q) => {
          const path = new URL(q.request().url()).pathname;
          if (path === "/v1/staff") return q.fulfill(fulfil({ people: [person(musa, "Musa Bello", acct), person("0192e2e0-0000-7000-8000-00000000a202", "Kemi Ade", null)], invites: [] }));
          if (path.endsWith("/figures"))
            return q.fulfill(
              fulfil({ period: "week", from: "2026-11-16", to: "2026-11-22", minutes: 0, shifts: 0, late_days: [], missed_days: [], sales: { count: 0, total_kobo: 0, by_how: {} }, handovers: [], orders: 0, tasks: { done: 0, done_late: 0, cant: 0, open: 0, late: 0 } }),
            );
          if (path === `/v1/staff/${musa}`) return q.fulfill(fulfil(person(musa, "Musa Bello", acct)));
          return q.fulfill(fulfil(person("0192e2e0-0000-7000-8000-00000000a202", "Kemi Ade", null)));
        },
      );
      await page.route(
        (u) => u.pathname === "/v1/saved" && u.searchParams.get("kind") === "bank_account",
        (q) =>
          q.fulfill(
            fulfil({
              limit: 100,
              saved: [{ id: acct.saved_id, owner: "business", name: "musa", title: "Musa Bello", kind: "bank_account", hint: "Access Bank ••6789", details: {}, check: { state: "checked", account_name: "MUSA BELLO", via: null, at: null, problem: null }, to_change: false, created_at: "", updated_at: "" }],
            }),
          ),
      );
      await page.goto(`/staff/${musa}`);
      await expect(page.getByTestId("person-pay-account")).toHaveText("@musa · Access Bank ••6789 · MUSA BELLO");
      await expect(page.getByTestId("staff-pay")).toBeVisible();
      let vs = await axe(page);
      expect(vs, describe("a staff member's page with where we pay them", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await page.getByRole("button", { name: "Change where Musa Bello is paid" }).click();
      await expect(page.getByRole("dialog", { name: "Where we pay Musa Bello" }).getByRole("radio", { name: /MUSA BELLO/ })).toBeChecked();
      vs = await axe(page);
      expect(vs, describe("choosing where we pay them", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await page.goto("/payments/several");
      await page.getByTestId("add-staff").click();
      const picker = page.getByRole("dialog", { name: "Add staff" });
      await expect(picker).toContainText("No account linked: link one on their page");
      vs = await axe(page);
      expect(vs, describe("Add staff in Pay several people", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// Payroll, read from Payrolla (P4a): the runs, one run waiting for
// approval with someone not paid, and Staff in Payrolla with a likely
// match. Payrolla's answers are stood in for.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Payroll passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Payroll ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@payroll.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const id = "0192e2e0-0000-7000-8000-00000000d201";
      const musa = "0192e2e0-0000-7000-8000-00000000a301";
      const run = { run_id: id, period_start: "2026-11-01", period_end: "2026-11-30", pay_date: "2026-11-30", run_type: "REGULAR", status: "COMPUTED", employee_count: 2, total_gross_kobo: 36_000_000, total_net_kobo: 30_000_000, awaiting_approval: true };
      await page.route(
        (u) => u.pathname.startsWith("/v1/payroll"),
        (q) => {
          const p = new URL(q.request().url()).pathname;
          if (p === "/v1/payroll") return q.fulfill(fulfil({ connected: true, connection: "payrolla", test: true, company: { name: "Mama's Kitchen Ltd", pay_frequency: "MONTHLY" }, runs: [run, { ...run, run_id: "0192e2e0-0000-7000-8000-00000000d202", period_start: "2026-10-01", period_end: "2026-10-31", status: "COMPLETED" }], next_cursor: "c2" }));
          if (p === "/v1/payroll/staff")
            return q.fulfill(
              fulfil({
                connection: "payrolla",
                staff: [
                  { user_id: musa, name: "Musa Bello", payrolla: null, suggested: { employee_id: "e1", name: "Musa Bello", by: "phone" } },
                  { user_id: "0192e2e0-0000-7000-8000-00000000a302", name: "Kemi Ade", payrolla: { employee_id: "e2", name: "Kemi Ade", linked_by_name: "Ada Owner", linked_at: new Date().toISOString() }, suggested: null },
                ],
                employees: [{ id: "e1", name: "Musa Bello", status: "ACTIVE", linked_to: null }, { id: "e2", name: "Kemi Ade", status: "ACTIVE", linked_to: "0192e2e0-0000-7000-8000-00000000a302" }],
              }),
            );
          return q.fulfill(
            fulfil({
              connection: "payrolla",
              run: { summary: run, created_at: null, updated_at: null, approved_at: null, locked_at: null },
              lines: [
                { payslip_id: "p1", employee_id: "e1", name: "Musa Bello", net_kobo: 15_000_000, status: "CONFIRMED", state: "paid", staff: { user_id: musa, name: "Musa Bello" } },
                { payslip_id: "p2", employee_id: "e2", name: "Kemi Ade", net_kobo: 15_000_000, status: "REVERSED", state: "returned", reason: "The bank sent it back", staff: null },
              ],
              counts: { paid: 1, waiting: 0, failed: 0, returned: 1 },
              approval_url: "https://app.payrolla.example/approve",
            }),
          );
        },
      );
      for (const [path, ready] of [
        ["/payroll", "payroll-hero"],
        [`/payroll/runs/${id}`, "payroll-approve-open"],
        ["/payroll/staff", "payroll-staff-confirm"],
      ] as const) {
        await page.goto(path);
        await expect(page.getByTestId(ready).first()).toBeVisible();
        const vs = await axe(page);
        expect(vs, describe(path, vs)).toEqual([]);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      }
    });

// Save as… beside a message's Pay this account (paying people, phase 2):
// the chip line, the sheet with the likely banks, and the sheet once saved
// with the bank's name, signed in as a new owner. The customer chat, the
// message's reading, the banks and the save are stood in for.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Save as… from a message passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Save As ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@saveas.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      const fulfil = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const text = "Acct: 0123456789, send 45k. Chidi Okafor";
      const chat = { id: "0192e2e0-0000-7000-8000-00000000e101", name: "Tolu Bello", phone: "+234 803 ••• 0099", last: text, last_mine: false, last_at: now, unread: 0, window_open: true, window_until: null, stopped: false, archived: false, line: "whatsapp" };
      await page.route(
        (u) => u.pathname.startsWith("/v1/customer-chats"),
        (q) => {
          const p = new URL(q.request().url()).pathname;
          if (p === "/v1/customer-chats") return q.fulfill(fulfil({ chats: [chat] }));
          if (p === "/v1/customer-chats/unread") return q.fulfill(fulfil({ chats: 0, messages: 0 }));
          if (p === `/v1/customer-chats/${chat.id}`) return q.fulfill(fulfil(chat));
          if (p.endsWith("/messages")) return q.fulfill(fulfil({ messages: [{ id: "m1", mine: false, kind: "text", body: text, read_at: now, created_at: now }], more: false }));
          if (p.endsWith("/orders")) return q.fulfill(fulfil({ orders: [] }));
          return q.fulfill(fulfil({}));
        },
      );
      const banks = [
        { code: "058", name: "Guaranty Trust Bank", likely: true },
        { code: "044", name: "Access Bank", likely: true },
      ];
      await page.route("**/v1/payments/read", (q) => q.fulfill(fulfil({ found: true, account_number: "0123456789", amount_kobo: 4_500_000, name: "Chidi Okafor", likely: banks })));
      await page.route("**/v1/payments/banks?*", (q) => q.fulfill(fulfil({ from: "paystack", banks })));
      await page.route(
        (u) => u.pathname === "/v1/saved",
        (q) => {
          if (q.request().method() !== "POST") return q.fallback();
          return q.fulfill(
            fulfil(
              {
                saved: {
                  id: "0192e2e0-0000-7000-8000-00000000e102", owner: "business", name: "chidi-okafor", title: "Chidi Okafor", kind: "bank_account", hint: "GTBank ••6789",
                  details: { bank_name: "Guaranty Trust Bank", account_number: "••6789" }, check: { state: "checked", account_name: "CHIDI OKEKE", via: "paystack", at: now, problem: null },
                  to_change: false, created_at: now, updated_at: now,
                },
              },
              201,
            ),
          );
        },
      );
      await page.goto(`/chat?with=c-${chat.id}`);
      const message = page.getByTestId("customer-pane").getByTestId("customer-message").filter({ hasText: "send 45k" });
      await expect(message.getByTestId("pay-chip-save")).toBeVisible();
      let vs = await axe(page);
      expect(vs, describe("a message with Save as…", vs)).toEqual([]);
      await message.getByTestId("pay-chip-save").click();
      const sheet = page.getByTestId("save-as-sheet");
      await expect(sheet.getByRole("group", { name: "Banks this number could be with" })).toBeVisible();
      vs = await axe(page);
      expect(vs, describe("the Save as sheet", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await sheet.getByRole("button", { name: "Guaranty Trust Bank" }).click();
      await sheet.getByTestId("save-as-save").click();
      await expect(sheet.getByTestId("save-as-bank-name")).toContainText("CHIDI OKEKE");
      vs = await axe(page);
      expect(vs, describe("the Save as sheet, saved", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });


/** A tool of the business (made tools M1), published once whichever test runs first. */
async function aTool(page: Page): Promise<string> {
  const h = { headers: { "X-Taskiem-Request": "1" } };
  const tools = (await (await page.request.get("/v1/tools")).json()) as { tools: { command: string }[] };
  if (tools.tools.some((t) => t.command === "a11y-note")) return "a11y-note";
  const definition = {
    schema: "wd/v1",
    id: "wf_a11ynote",
    version: 1,
    name: "Accessible note",
    trigger: { type: "manual" },
    inputs: { schema: { type: "object", properties: { what: { type: "string", title: "What for" }, amount: { type: "integer", title: "Amount" } } } },
    steps: [{ id: "note", type: "transform", config: { output: { said: "=trigger.body.what", amount: "=trigger.body.amount" } } }],
    outputs: [
      { name: "what", type: "string", title: "What for", description: "What it was for", value: "=steps.note.output.said" },
      { name: "amount_kobo", type: "integer", title: "Amount", description: "How much", value: "=steps.note.output.amount" },
    ],
    tool: {
      name: "Accessible note",
      command: "a11y-note",
      about: "Note what money went on",
      answer: { type: "card", title: "Noted", ref: "=outputs.what", state: { text: "Kept", tone: "good" }, lines: [{ label: "What for", value: "=outputs.what" }], amount: "=outputs.amount_kobo" },
    },
  };
  const made = (await (await page.request.post("/v1/workflows", { ...h, data: { name: "Accessible note", definition } })).json()) as { id: string };
  const pub = await page.request.post(`/v1/workflows/${made.id}/versions/1/publish`, h);
  // Another test may have published it a moment before.
  const now = (await (await page.request.get("/v1/tools")).json()) as { tools: { command: string }[] };
  expect(pub.ok() || now.tools.some((t) => t.command === "a11y-note"), await pub.text()).toBeTruthy();
  return "a11y-note";
}

// Your tools (made tools M1): a tool's page with its sheet, the tools
// panel with Your tools, and a card answer, at a phone's widths.
for (const scheme of ["light", "dark"] as const)
  for (const width of [390, 360])
    test(`Your tools pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const command = await aTool(page);
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      await page.goto(`/tools/${command}`);
      const sheet = page.getByTestId("made-tool-sheet");
      await expect(sheet.getByLabel("What for")).toBeVisible();
      await check("/tools/:command (its sheet)");
      await sheet.getByRole("button", { name: "Close" }).click();
      await expect(page.getByTestId("tool-page")).toBeVisible();
      await check("/tools/:command");
      // The chat: "/" and Your tools, then its card answer.
      await page.goto("/chat?with=taskiem");
      await page.getByLabel("Message to Taskiem").fill("/a11y");
      await expect(page.getByTestId("your-tools")).toBeVisible();
      await check("/chat (Your tools)");
      await page.getByTestId("tools-panel").getByRole("button", { name: /Accessible note/ }).click();
      await sheet.getByLabel("What for").fill("Diesel");
      await sheet.getByLabel("Amount").fill("450000");
      await sheet.getByRole("button", { name: "Go" }).click();
      const answer = sheet.getByTestId("tool-answer");
      await expect(answer).toHaveAttribute("data-status", "completed", { timeout: 30_000 });
      await expect(answer).toContainText("₦4,500");
      await check("/chat (a tool's card answer)");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// A tool's answer of every kind (docs/spec/workflow-app-screens.md, S4), as
// a slip in the tool's sheet, its longer answer opened, and its buttons.
for (const scheme of ["light", "dark"] as const)
  for (const width of [1440, 390, 360])
    test(`A tool's answers of every kind pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const command = await aTool(page);
      const found: string[] = [];
      const check = async (where: string) => {
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
        await page.screenshot({ path: `test-results/answer-${where}-${width}-${scheme}.png` });
      };
      const sheet = page.getByTestId("made-tool-sheet");
      const answer = sheet.getByTestId("tool-answer");
      for (const kind of Object.keys(drawnAnswers) as Drawn[]) {
        const asked = await answerWith(page, kind);
        await page.goto(`/tools/${command}`);
        await sheet.getByLabel("What for").fill("Diesel");
        await sheet.getByRole("button", { name: "Go" }).click();
        await expect(answer).toHaveAttribute("data-status", "completed", { timeout: 30_000 });
        expect(asked[0]).toContain("?draws=screens");
        await expect(answer).toHaveAttribute("data-kind", drawnAnswers[kind].type);
        if (kind === "photo") {
          await expect(answer.getByRole("img", { name: "A navy blue agbada" })).toBeVisible();
          await expect(answer.getByRole("link", { name: "Call Musa" })).toHaveAttribute("href", "tel:+2348030000000");
          await expect(answer.getByRole("link", { name: /See it/ })).toHaveAttribute("href", "https://www.ada.example/agbada");
        }
        if (kind === "people") await expect(answer.getByRole("listitem").filter({ hasText: "Funmi Ade" })).toContainText("Owing");
        if (kind === "list") {
          await expect(answer.getByRole("listitem").first()).toContainText("₦20,000");
          await answer.getByRole("button", { name: "See all" }).click();
          await expect(answer.getByRole("button", { name: /^Remind\s*: Tunde Bello$/ })).toBeVisible();
        }
        await check(kind);
        if (kind === "steps") {
          await answer.getByRole("button", { name: /^Open/ }).click();
          await expect(page.getByTestId("answer-full")).toContainText("Bring your shoes");
          await check("full");
        }
      }
      expect(found, found.join("\n\n")).toEqual([]);
    });

// School results, step R3: one student at the session's last term (the
// session's figures, a missed exam left out) and a subject teacher's view
// of a class (their subject only). The class's answers are stood in for:
// three terms of sheets would be slow to make here (the API tests make
// them: api/schools_worked_test.go).
for (const scheme of ["light", "dark"] as const)
  for (const width of [1280, 390])
    test(`Results at the third term and a teacher's view pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Results ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@results.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      expect((await page.request.put("/v1/settings/schools", { headers: { "X-Taskiem-Request": "1" }, data: { enabled: true } })).ok()).toBeTruthy();
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const term = { id: "t3", name: "Third term", session_id: "s", session: "2026/2027", current: true };
      const assessments = [
        { name: "CA1", max: 10 },
        { name: "CA2", max: 10 },
        { name: "CA3", max: 10 },
        { name: "Exam", max: 70 },
      ];
      const sc = (id: string, name: string, s: (number | null)[], total: number, grade: string, position: number | undefined, missed = false) => ({
        subject_id: id, name, scores: s, total, grade, word: "", passed: total >= 40, missed_exam: missed, counted: !missed, position,
      });
      const amina = {
        student_id: "a", name: "Amina Yusuf", admission_number: "JSS1/2025/002", taken: 6, counted: 5, passed: 5, total: 384, average: 76.8, position: 3, tied: false,
        grades: [{ grade: "A", n: 3 }, { grade: "B", n: 1 }, { grade: "C", n: 1 }], missed_exam: ["Basic Science"],
        subjects: [
          sc("m", "Mathematics", [7, 9, 9, 54], 79, "A", 4), sc("e", "English Language", [9, 9, 8, 58], 84, "A", 2), sc("b", "Basic Science", [6, 7, 8, null], 21, "F", undefined, true),
          sc("c", "Civic Education", [9, 9, 10, 57], 85, "A", 1), sc("u", "Business Studies", [7, 8, 6, 41], 62, "B", 8), sc("p", "Computer Studies", [6, 5, 6, 35], 52, "C", 10),
        ],
      };
      await page.route(
        (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1/students/a",
        (q) =>
          q.fulfill(
            fulfil({
              term, class_id: "c1", class: "JSS 1A", result: amina, of: 32, assessments, positions: true, pass_mark: 40, missed_exam_counts: "absent",
              scale: [{ from: 70, to: 100, grade: "A", word: "Excellent" }, { from: 60, to: 69, grade: "B", word: "Very good" }, { from: 50, to: 59, grade: "C", word: "Good" }, { from: 0, to: 49, grade: "F", word: "Fail" }],
              record: { days_present: 60, days_open: 64, comment: "A hardworking and polite student.", class_teacher: "Mrs Bello", ratings: [{ name: "Punctuality", value: 5 }, { name: "Neatness", value: 4 }], head_comment: "", head_template: "An excellent result. Keep it up." },
              state: "ready", score_subjects: ["m", "e"],
              prev: { id: "z", name: "Emeka Obi" }, next: { id: "y", name: "Tunde Bakare" },
              traits: ["Punctuality", "Neatness", "Politeness", "Sports"], may_edit: true, done: false,
              cards: [
                { id: "k2", code: "7KQ4 29XM", reason: "correction", made_at: "2026-12-13T11:02:00Z", replaced_at: null, average: 76.8, position: 3, of: 32, current: true },
                { id: "k1", code: "3HZD 8T2C", reason: "published", made_at: "2026-12-02T09:00:00Z", replaced_at: "2026-12-13T11:02:00Z", average: 75.1, position: 3, of: 32, current: false },
              ],
              family: { student_id: "a", name: "Amina Yusuf", state: "held", channels: { whatsapp: 1 }, nobody: false, told_at: "2026-12-02T09:00:00Z", released_at: null, released_reason: "", corrected_at: null, balance_kobo: 4_500_000, plan_state: "", reason: "balance" },
              session: {
                terms: ["First term", "Second term", "Third term"], averages: [72.4, 70.6, 76.8], average: 69.6, position: 2, of: 32,
                subjects: [
                  { subject_id: "m", name: "Mathematics", totals: [78, 74, 79], missed_exam: [false, false, false], average: 77 },
                  { subject_id: "b", name: "Basic Science", totals: [63, 66, 21], missed_exam: [false, false, true], average: 64.5 },
                  { subject_id: "p", name: "Computer Studies", totals: [48, null, 52], missed_exam: [false, false, false], average: 50 },
                ],
              },
            }),
          ),
      );
      await page.goto("/schools/results/t3/c1/a");
      await expect(page.getByTestId("student-average")).toHaveText("76.8% average");
      await expect(page.getByTestId("session-average")).toHaveText("69.6");
      await expect(page.getByTestId("student-missed")).toContainText("Basic Science is left out of this term's average");
      await expect(page.getByTestId("student-card")).toHaveCount(2);
      await expect(page.getByTestId("student-family")).toContainText("Held: fees not cleared");
      await page.screenshot({ path: `test-results/results-third-${scheme}-${width}.png`, fullPage: true });
      let vs = await axe(page);
      expect(vs, describe("a student at the third term", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

      // Step R4: the student's record changed in a box, and the whole class at once.
      await page.getByTestId("record-change").click();
      await expect(page.getByRole("dialog").getByRole("button", { name: "Save and go to Tunde Bakare" })).toBeVisible();
      await page.screenshot({ path: `test-results/results-record-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("a student's record box", vs)).toEqual([]);
      await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
      const rec = (id: string, name: string, average: number, position: number, days: number | null, comment: string, ratings: Record<string, number>) => ({
        student_id: id, name, admission_number: id, average, position, days_present: days, comment, ratings, done: !!days && !!comment && Object.keys(ratings).length === 4,
        head_comment: position === 2 ? "Well done. A fine term." : "", head_template: average >= 70 ? "An excellent result. Keep it up." : average >= 50 ? "A good result. Aim higher next term." : "A weak result. Work harder; we will help.",
      });
      await page.route(
        (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1/records",
        (q) =>
          q.fulfill(
            fulfil({
              term, class_id: "c1", class: "JSS 1A", class_teacher: "Mrs Bello", traits: ["Punctuality", "Neatness", "Politeness", "Sports"], days_open: 62,
              filled: { students: 6, days: 6, comments: 3, ratings: 3, done: 3, traits: 4, head: 2 },
              may_edit: true, may_head: true, state: "ready",
              templates: [{ from: 70, to: 100, text: "An excellent result. Keep it up." }, { from: 50, to: 69, text: "A good result. Aim higher next term." }, { from: 0, to: 49, text: "A weak result. Work harder; we will help." }],
              students: [
                rec("x", "Chidinma Okafor", 78.6, 1, 61, "A brilliant term. Keep reaching higher.", { Punctuality: 5, Neatness: 5, Politeness: 4, Sports: 4 }),
                rec("a", "Amina Yusuf", 72.4, 2, 58, "A hardworking and polite student. Keep it up.", { Punctuality: 5, Neatness: 4, Politeness: 5, Sports: 3 }),
                rec("z", "Emeka Obi", 72.4, 2, 60, "", {}),
                rec("y", "Tunde Bakare", 66.1, 4, 55, "Can do better with more focus in class.", { Punctuality: 3, Neatness: 3, Politeness: 4, Sports: 5 }),
                rec("k", "Kelechi Umeh", 52.3, 5, 47, "", {}),
                rec("b", "Bola Ade", 36.8, 6, 62, "", {}),
              ],
            }),
          ),
      );
      await page.goto("/schools/results/t3/c1/records");
      await expect(page.getByRole("heading", { level: 1, name: "Comments, attendance and ratings" })).toBeVisible();
      if (width >= 900) await expect(page.getByTestId("record-row")).toHaveCount(6);
      else await expect(page.getByRole("heading", { level: 2, name: "Emeka Obi" })).toBeVisible();
      await page.screenshot({ path: `test-results/results-records-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("a class's records", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

      // Step R5: the head's comments for the class.
      await page.goto("/schools/results/t3/c1/head");
      await expect(page.getByTestId("head-row")).toHaveCount(6);
      await expect(page.getByTestId("head-done")).toHaveText("2 typed · 4 from templates");
      await page.screenshot({ path: `test-results/results-head-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("the head's comments", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

      const pupil = (id: string, name: string, s: (number | null)[], total: number, grade: string, position: number) => ({
        student_id: id, name, admission_number: id, taken: 1, counted: 0, passed: 0, total: 0, average: null, grades: [], missed_exam: [],
        subjects: [sc("m", "Mathematics", s, total, grade, position)],
      });
      await page.route(
        (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1",
        (q) =>
          q.fulfill(
            fulfil({
              term, class_id: "c1", class: "JSS 1A", students: 3, state: "collecting", in: 1, may_upload_class: false, view: "subjects", uploads: [], records: null, may_edit_records: false,
              approval: null, may_approve: false, approve_blocked: "", may_publish: false, corrections: [], may_correct: false, may_head: false,
              subjects: [
                { subject_id: "m", name: "Mathematics", teacher: { user_id: "u", name: "Mr Okon" }, in: true, by: "Mr Okon", at: new Date().toISOString(), in_class_sheet: false, may_upload: true },
                { subject_id: "e", name: "English Language", teacher: null, in: false, in_class_sheet: false, may_upload: false },
              ],
              results: {
                assessments, pass_mark: 40, positions: true, average: null, ranked: 0, passed_all: 0, missed_exam: 0,
                students: [pupil("x", "Chidinma Okafor", [10, 9, 10, 65], 94, "A", 1), pupil("y", "Bola Ade", [4, 3, 5, 10], 22, "F", 3), pupil("z", "Emeka Obi", [9, 9, 8, 62], 88, "A", 2)],
                subjects: [{ subject_id: "m", name: "Mathematics", students: 3, average: 68, highest: 94, lowest: 22, passed: 2 }],
              },
            }),
          ),
      );
      await page.goto("/schools/results/t3/c1");
      await expect(page.getByRole("heading", { level: 1, name: "JSS 1A · Mathematics" })).toBeVisible();
      await expect(page.getByTestId("results-subject-average")).toHaveText("68.0 class average");
      await expect(page.getByTestId("results-student").first()).toContainText("Chidinma Okafor");
      await expect(page.getByTestId("results-student").last()).toContainText("Bola Ade");
      await page.screenshot({ path: `test-results/results-teacher-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("a subject teacher's view", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// School results, step R5: a published class with a correction waiting for
// a second person and one approved, and a class ready to check with what
// stands out. The answers are stood in for (api/schools_approval_test.go
// makes them for real).
for (const scheme of ["light", "dark"] as const)
  for (const width of [1280, 390])
    test(`Results checking and corrections pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
      const r = await page.request.post("/v1/signup", {
        headers: { "X-Taskiem-Request": "1" },
        data: { tenant: `Checks ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@checks.test`, name: "Ada Owner", password: "correct horse battery" },
      });
      expect(r.status(), await r.text()).toBe(201);
      expect((await page.request.put("/v1/settings/schools", { headers: { "X-Taskiem-Request": "1" }, data: { enabled: true } })).ok()).toBeTruthy();
      const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
      const term = { id: "t1", name: "First term", session_id: "s", session: "2026/2027", current: true };
      const assessments = [{ name: "CA1", max: 10 }, { name: "CA2", max: 10 }, { name: "CA3", max: 10 }, { name: "Exam", max: 70 }];
      const sub = (id: string, name: string, total: number, grade: string, missed = false) => ({
        subject_id: id, name, scores: [8, 9, 10, missed ? null : total - 27], total, grade, word: "", passed: total >= 40, missed_exam: missed, counted: !missed, position: 1,
      });
      const pupil = (id: string, name: string, average: number, position: number, passed: number, missed: string[] = []) => ({
        student_id: id, name, admission_number: id, taken: 3, counted: 3 - missed.length, passed, total: average * 3, average, position, grades: [{ grade: "A", n: passed }], missed_exam: missed,
        subjects: [sub("m", "Mathematics", Math.round(average), average >= 40 ? "B" : "F", missed.includes("Mathematics")), sub("e", "English Language", 70, "A"), sub("b", "Basic Science", 35, "F")],
      });
      const students = [pupil("x", "Chidinma Okafor", 78.6, 1, 3), pupil("a", "Amina Yusuf", 72.4, 2, 2), pupil("k", "Kelechi Umeh", 41, 3, 2, ["Mathematics"]), pupil("b", "Bola Ade", 36.8, 4, 1)];
      const subjects = [
        { subject_id: "m", name: "Mathematics", teacher: { user_id: "u", name: "Mr Okon" }, in: true, by: "Mr Okon", at: "2026-12-01T09:00:00Z", in_class_sheet: false, may_upload: false },
        { subject_id: "e", name: "English Language", teacher: null, in: true, by: "Mrs Bello", at: "2026-12-01T09:00:00Z", in_class_sheet: false, may_upload: false },
        { subject_id: "b", name: "Basic Science", teacher: null, in: true, by: "Mrs Bello", at: "2026-12-01T09:00:00Z", in_class_sheet: false, may_upload: false },
      ];
      const results = {
        assessments, pass_mark: 40, positions: true, average: 57.2, ranked: 4, passed_all: 1, missed_exam: 1, students,
        subjects: [
          { subject_id: "m", name: "Mathematics", students: 3, average: 64.2, highest: 79, lowest: 37, passed: 2 },
          { subject_id: "e", name: "English Language", students: 4, average: 70, highest: 70, lowest: 70, passed: 4 },
          { subject_id: "b", name: "Basic Science", students: 4, average: 35, highest: 35, lowest: 35, passed: 0 },
        ],
      };
      const change = { student_id: "a", student: "Amina Yusuf", subject_id: "m", subject: "Mathematics", scores: [{ assessment: "Exam", was: 45, now: 54 }],
        was_total: 72, now_total: 81, was_grade: "B", now_grade: "A", was_position: 2, now_position: 1, now_tied: true };
      const base = {
        term, class_id: "c1", class: "SS 1 Science", students: 4, in: 3, subjects, may_upload_class: false, view: "class", results,
        records: { students: 4, days: 4, comments: 4, ratings: 4, done: 4, traits: 2, head: 1 }, may_edit_records: false,
      };
      const published = {
        ...base, state: "published", uploads: [], may_approve: false, approve_blocked: "", may_publish: false, may_correct: true, may_head: false,
        cards: { made: 4, remade: 1, made_at: "2026-12-02T09:00:00Z", students: { x: "2026-12-02T09:00:00Z", a: "2026-12-13T11:02:00Z", k: "2026-12-02T09:00:00Z", b: "2026-12-02T09:00:00Z" } },
        // Step R7: what the families were told.
        families: { withhold: true, sent: 1, held: 2, released: 1, nobody: 1, rows: [
          { student_id: "k", name: "Kelechi Umeh", state: "held", channels: { whatsapp: 1 }, nobody: false, told_at: "2026-12-02T09:00:00Z", released_at: null, released_reason: "", corrected_at: null, balance_kobo: 4_500_000, plan_state: "", reason: "balance" },
          { student_id: "b", name: "Bola Ade", state: "held", channels: {}, nobody: true, told_at: "2026-12-02T09:00:00Z", released_at: null, released_reason: "", corrected_at: null, balance_kobo: 1_250_000, plan_state: "arrears", reason: "balance" },
          { student_id: "a", name: "Amina Yusuf", state: "released", channels: { sms: 1 }, nobody: false, told_at: "2026-12-02T09:00:00Z", released_at: "2026-12-04T09:00:00Z", released_reason: "paid", corrected_at: null, balance_kobo: null, plan_state: "", reason: "" },
        ] },
        approval: { state: "published", approved_by: "Mrs Adeyemi", approved_at: "2026-12-01T10:12:00Z", published_by: "Mrs Adeyemi", published_at: "2026-12-02T09:00:00Z", sent_back_by: "", sent_back_at: null, sent_back_reason: "" },
        corrections: [
          { id: "k1", kind: "score", class_id: "c1", student: "Amina Yusuf", subject: "Mathematics", file_name: "", summary: { changes: [change], more: 0, students: 1, positions: 2, records: [], record_students: 0 },
            reason: "Added up wrongly on the script", state: "waiting", asked_by: "Mr Okon", asked_at: "2026-12-13T09:20:00Z", decided_by: "", decided_at: null, decision_reason: "", may_decide: true },
          { id: "k2", kind: "score", class_id: "c1", student: "Bola Ade", subject: "English Language", file_name: "",
            summary: { changes: [{ ...change, student_id: "b", student: "Bola Ade", subject: "English Language", scores: [{ assessment: "CA2", was: 7, now: 9 }], was_total: 68, now_total: 70, was_grade: "B", now_grade: "A", was_position: 4, now_position: 4 }], more: 0, students: 1, positions: 0, records: [], record_students: 0 },
            reason: "Missed in the sheet", state: "approved", asked_by: "Mrs Bello", asked_at: "2026-12-10T09:20:00Z", decided_by: "Mrs Adeyemi", decided_at: "2026-12-10T11:00:00Z", decision_reason: "", may_decide: false },
        ],
      };
      let page_ = published as Record<string, unknown>;
      await page.route((u) => u.pathname === "/v1/schools/results/terms/t1/classes/c1", (q) => q.fulfill(fulfil(page_)));
      await page.goto("/schools/results/t1/c1");
      await expect(page.getByTestId("correction")).toHaveCount(2);
      await expect(page.getByTestId("class-cards")).toContainText("4 cards, made when SS 1 Science was published");
      await expect(page.getByTestId("family-row")).toHaveCount(2);
      await expect(page.getByTestId("families-told")).toHaveText("3 of 4");
      await expect(page.getByTestId("families-released")).toContainText("Amina Yusuf");
      await page.screenshot({ path: `test-results/results-published-${scheme}-${width}.png`, fullPage: true });
      let vs = await axe(page);
      expect(vs, describe("a published class with corrections", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await page.getByRole("button", { name: "Ask for a correction" }).click();
      await expect(page.getByRole("dialog")).toBeVisible();
      await page.screenshot({ path: `test-results/results-ask-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("asking for a correction", vs)).toEqual([]);
      await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();

      // Step R8: the same class at the session's last term, ranked by the
      // session; the term's own list beside it.
      page_ = {
        ...published,
        term: { ...term, name: "Third term" },
        session: {
          terms: ["First term", "Second term", "Third term"], average: 60.8, ranked: 4,
          students: [
            { student_id: "x", name: "Chidinma Okafor", averages: [78.6, 76.4, 78.7], average: 77.9, position: 1 },
            { student_id: "a", name: "Amina Yusuf", averages: [72.4, 70.6, 76.8], average: 69.6, position: 2 },
            { student_id: "k", name: "Kelechi Umeh", averages: [null, 44.1, 41], average: 42.6, position: 3 },
            { student_id: "b", name: "Bola Ade", averages: [36.8, 40.1, 37.7], average: 38.2, position: 4 },
          ],
          subjects: [{ subject_id: "m", average: 62 }, { subject_id: "e", average: 65.1 }, { subject_id: "b", average: 36.4 }],
        },
      };
      await page.reload();
      await expect(page.getByTestId("tab-session")).toHaveAttribute("aria-pressed", "true");
      await expect(page.getByTestId("session-hint")).toContainText("Ranked by session average");
      await expect(page.getByTestId("session-student")).toHaveCount(4);
      await expect(page.getByTestId("session-student-line").nth(2)).toHaveText("Second 44.1 · Third 41.0 · joined in Second term");
      await expect(page.getByTestId("session-average")).toHaveText("60.8%");
      await expect(page.getByTestId("results-summary-session")).toHaveCount(3);
      await expect(page.getByTestId("session-ends")).toContainText("Promoting students stays yours to do");
      await page.screenshot({ path: `test-results/results-session-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("a class at the session's last term", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await page.getByTestId("tab-term").click();
      await expect(page.getByTestId("results-student-line").first()).toContainText("1st in the session");
      vs = await axe(page);
      expect(vs, describe("the third term's list", vs)).toEqual([]);
      page_ = published;

      page_ = { ...base, state: "ready", uploads: [], may_approve: true, approve_blocked: "", may_publish: false, may_correct: false, may_head: true, approval: null, corrections: [] };
      await page.reload();
      await expect(page.getByTestId("check-lines")).toContainText("Basic Science: 4 of 4 failed");
      await page.screenshot({ path: `test-results/results-check-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("a class ready to check", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

      // Step R6: approved, with a preview of the card before publishing.
      page_ = { ...base, state: "approved", uploads: [], may_approve: false, approve_blocked: "", may_publish: true, may_correct: false, may_head: false, corrections: [],
        families_plan: { withhold: true, get: 2, held: 1, nobody: 1, nobody_names: ["Bola Ade"] },
        approval: { state: "approved", approved_by: "Mrs Adeyemi", approved_at: "2026-12-04T10:12:00Z", published_by: "", published_at: null, sent_back_by: "", sent_back_at: null, sent_back_reason: "" } };
      await page.reload();
      await expect(page.getByTestId("card-preview")).toBeVisible();
      await expect(page.getByTestId("families-plan")).toContainText("1 family is told to see the bursar");
      await page.screenshot({ path: `test-results/results-approved-${scheme}-${width}.png`, fullPage: true });
      vs = await axe(page);
      expect(vs, describe("an approved class with a card preview", vs)).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    });

// Voice V4 (docs/spec/voice.md §29): a teacher's subject with Read the
// scores and a reading kept as an upload, the reading as it fills, the
// check with what is in doubt, a school reminder held for Send, and Names
// I listen for with the school's rows. The answers are stood in for (the
// API's own tests read parts for real); the microphone is a tone.
const V4_READING = {
  id: "r1", term_id: "t1", term: "First term 2026/2027", class_id: "c1", class: "SS 1 Science", subject_id: "m", subject: "Mathematics",
  assessment: "CA2", max: 10, state: "draft", saved_at: new Date().toISOString(), submitted_at: null, upload_id: null, by: { id: "u", name: "Mr Okon" },
  seconds: 38, parts: [{ seq: 1, seconds: 22, heard: "Amina Yusuf eight Bola Ade twelve" }, { seq: 2, seconds: 16, heard: "Chidinma Okafor seven Chinedu six" }],
  rows: [
    { student_id: "a", name: "Amina Yusuf", value: 8, absent: false, heard: "eight", doubt: false },
    { student_id: "b", name: "Bola Ade", value: 12, absent: false, heard: "twelve", doubt: true },
    { student_id: "c", name: "Chidinma Okafor", value: 7, absent: false, heard: "seven", doubt: false },
    { student_id: "k", name: "Kelechi Umeh", value: null, absent: false, heard: "", doubt: false },
  ],
  next_student_id: "k",
  doubts: [
    { id: "d1", kind: "over_max", student_id: "b", title: "Bola Ade: 12?", sub: "CA2 is out of 10 · heard “twelve”", choices: [{ label: "1.2", value: "1.2" }, { label: "10", value: "10" }] },
    { id: "d2", kind: "name", student_id: null, title: "“Chinedu”: not in SS 1 Science", sub: "heard last · 6 · the one not said is Kelechi Umeh", value: 6, choices: [{ label: "Kelechi Umeh", value: "k" }, { label: "Not in this class", value: "none" }] },
  ],
  can_submit: false, scores: 3,
};
for (const scheme of ["light", "dark"] as const)
  test(`Scores read aloud, a held school reminder and the school's names pass axe and fit 390 px, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    // The microphone: a quiet tone, so the reading page listens without a device.
    await page.addInitScript(() => {
      const md = navigator.mediaDevices as MediaDevices | undefined;
      if (!md) return;
      md.getUserMedia = async () => {
        const ctx = new AudioContext();
        const osc = ctx.createOscillator();
        const out = ctx.createMediaStreamDestination();
        osc.connect(out);
        osc.start();
        return out.stream;
      };
    });
    const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
    const r = await page.request.post("/v1/signup", {
      headers: { "X-Taskiem-Request": "1" },
      data: { tenant: `Reading ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@reading.test`, name: "Ada Owner", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    expect((await page.request.put("/v1/settings/schools", { headers: { "X-Taskiem-Request": "1" }, data: { enabled: true } })).ok()).toBeTruthy();
    const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
    await page.route("**/v1/voice/settings", async (route) => {
      if (route.request().method() !== "GET") return route.fallback();
      return route.fulfill(fulfil({ on: true, available: true, at_once: true, keep_days: 90, big_figure_kobo: null, big_figure_learnt_kobo: 0, remind_evening: false }));
    });
    const assessments = [
      { name: "CA1", max: 10 },
      { name: "CA2", max: 10 },
      { name: "CA3", max: 10 },
      { name: "Exam", max: 70 },
    ];
    const pupil = (id: string, name: string, s: (number | null)[]) => ({
      student_id: id, name, admission_number: id, taken: 1, counted: 0, passed: 0, total: 0, average: null, grades: [], missed_exam: [],
      subjects: [{ subject_id: "m", name: "Mathematics", scores: s, total: s.reduce<number>((t, x) => t + (x ?? 0), 0), grade: "F", word: "", passed: false, missed_exam: false, counted: true }],
    });
    const now = new Date().toISOString();
    await page.route(
      (u) => u.pathname === "/v1/schools/results/terms/t1/classes/c1",
      (q) =>
        q.fulfill(
          fulfil({
            term: { id: "t1", name: "First term", session_id: "s", session: "2026/2027", current: true }, class_id: "c1", class: "SS 1 Science", students: 4, state: "collecting", in: 1,
            may_upload_class: false, view: "subjects", records: null, may_edit_records: false, approval: null, may_approve: false, approve_blocked: "", may_publish: false, corrections: [], may_correct: false, may_head: false,
            subjects: [{ subject_id: "m", name: "Mathematics", teacher: { user_id: "u", name: "Mr Okon" }, in: true, by: "Mr Okon", at: now, in_class_sheet: false, may_upload: true }],
            uploads: [
              { id: "u2", subject: "Mathematics", subjects: ["Mathematics"], file_name: "CA2, read aloud", by: "Mr Okon", at: now, students: 4, changes: [], kind: "voice", note: "", student: "", reading_id: "r0", seconds: 38 },
              { id: "u1", subject: "Mathematics", subjects: ["Mathematics"], file_name: "SS1 Maths.xlsx", by: "Mr Okon", at: "2026-12-01T09:00:00Z", students: 4, changes: [{ subject: "Mathematics", changed: 4, new: true }], kind: "sheet", note: "", student: "" },
            ],
            results: {
              assessments, pass_mark: 40, positions: false, average: null, ranked: 0, passed_all: 0, missed_exam: 0,
              students: [pupil("a", "Amina Yusuf", [8, 8, null, null]), pupil("b", "Bola Ade", [9, 10, null, null]), pupil("c", "Chidinma Okafor", [10, 7, null, null]), pupil("k", "Kelechi Umeh", [7, 9, null, null])],
              subjects: [{ subject_id: "m", name: "Mathematics", students: 4, average: null, highest: null, lowest: null, passed: 0 }],
            },
          }),
        ),
    );
    await page.route(
      (u) => u.pathname === "/v1/schools/results/readings/r1",
      (q) => q.fulfill(fulfil(V4_READING)),
    );
    // Parts said while the reading page listens are taken and answered as the reading.
    await page.route(
      (u) => u.pathname === "/v1/schools/results/readings/r1/parts",
      (q) => q.fulfill(fulfil(V4_READING)),
    );
    const check = async (where: string) => {
      await page.screenshot({ path: `test-results/v4-${where.replace(/\W+/g, "-")}-${scheme}.png`, fullPage: true });
      const vs = await axe(page);
      expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
      for (const width of [390, 360]) {
        await page.setViewportSize({ width, height: 844 });
        expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), `${where} at ${width}px`).toBeLessThanOrEqual(0);
      }
      await page.setViewportSize({ width: 390, height: 844 });
    };

    // A subject's page: Scores in, Read CA3 aloud, Uploads with the reading.
    await page.goto("/schools/results/t1/c1");
    await expect(page.getByRole("heading", { level: 1, name: "SS 1 Science · Mathematics" })).toBeVisible();
    await expect(page.getByTestId("scores-in-row")).toHaveCount(4);
    await expect(page.getByTestId("scores-in-row").nth(1)).toContainText("4 of 4 · read aloud");
    await expect(page.getByRole("heading", { name: "Read CA3 aloud" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Read the scores" })).toBeVisible();
    await expect(page.locator('[data-kind="voice"]')).toContainText("0:38");
    await check("a subject with Read the scores");

    // The check: Look at these, the register, Submit waiting.
    await page.goto("/schools/results/readings/r1");
    await expect(page.getByTestId("reading-doubt")).toHaveCount(2);
    await expect(page.getByTestId("reading-submit")).toBeDisabled();
    await expect(page.getByTestId("reading-note")).toContainText("Submit waits until both are settled");
    await check("a reading's check");

    // Reading: the register filling, the last heard and the next, Pause and Done.
    await page.goto("/schools/results/readings/r1?read=1");
    await expect(page.getByTestId("reading-foot")).toBeVisible();
    await expect(page.getByText("SS 1 Science · out of 10 · listening")).toBeVisible();
    await expect(page.getByText("Saved as you speak: nothing is lost if you stop.")).toBeVisible();
    await check("a reading as it is read");
    await page.getByRole("button", { name: "Pause" }).click();
    await expect(page.getByText("SS 1 Science · out of 10 · paused")).toBeVisible();

    // A school reminder held for Send.
    const held = "0192e2e0-0000-7000-8000-00000000b4b4";
    await page.route(
      (u) => u.pathname === "/v1/voice/commands" && u.searchParams.get("ids") === held,
      (q) =>
        q.fulfill(
          fulfil({
            to_sort: 1,
            commands: [
              {
                id: held, said_at: now, state: "held", words: "send a reminder to the Okafors", line: "Reminder to the Okafors ready, not sent", reason: "Not sent yet: Send, or Don't send", where: "school",
                action: "school.remind", seconds: 3, by: { id: "u", name: "Mr Adebayo" }, can_undo: false, can_sort: true, has_recording: false, twice: false, twice_seen: false,
                reminder: {
                  to: "the Okafors", guardian: { name: "Mrs Okafor", via: "WhatsApp" }, students: [{ name: "Tolu", class: "JSS 2A" }, { name: "Dayo", class: "JSS 2B" }], owed_kobo: 18_450_000,
                  message: "Good morning. This is Bright Future School. Tolu (JSS 2A) and Dayo (JSS 2B) owe ₦184,500 for first term fees.",
                },
              },
            ],
          }),
        ),
    );
    await page.goto(`/voice/${held}`);
    await expect(page.getByRole("heading", { level: 1, name: "Reminder" })).toBeVisible();
    await expect(page.getByTestId("voice-reminder-children")).toContainText("₦184,500");
    await expect(page.getByRole("button", { name: "Send", exact: true })).toBeVisible();
    await check("a school reminder held for Send");

    // Names I listen for, with the school's words.
    await page.route("**/v1/voice/names", (q) =>
      q.fulfill(fulfil({ products: [], products_count: 0, people: ["Bola"], people_count: 1, school_words: ["CA1", "CA2", "CA3", "Exam", "JSS 1A", "SS 1 Science", "school fees"], students_never_sent: true })),
    );
    await page.goto("/settings/voice/names");
    await expect(page.getByTestId("voice-names-school")).toContainText("SS 1 Science");
    await expect(page.getByTestId("voice-names-students")).toContainText("Never sent");
    await check("Names I listen for at a school");
  });

// Riders by voice (voice.md §33, V6): a rider business's Deliveries with a
// question from a voice note, one delivery with what was said, Customer not
// home and the photo asked, the business's order with what the rider said,
// and the rider's names. The deliveries and voice notes are stood in for
// (voice-riders.spec.ts goes through them).
for (const scheme of ["light", "dark"] as const)
  test(`a rider's Deliveries, one delivery and the business's order said by voice pass axe and fit 390 px, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
    const r = await page.request.post("/v1/signup", {
      headers: { "X-Taskiem-Request": "1" },
      data: { tenant: `Swift ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@riders.test`, name: "Bayo Rider", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const fulfil = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
    await page.route("**/v1/voice/settings", async (route) => {
      if (route.request().method() !== "GET") return route.fallback();
      return route.fulfill(fulfil({ on: true, available: true, at_once: true, keep_days: 90, big_figure_kobo: null, big_figure_learnt_kobo: 0, remind_evening: false }));
    });
    const now = new Date().toISOString();
    const base = { order_status: "accepted", link: "l1", buyer: "b1", reference: "PO-1", lines: [], invoice_at: "accepted", auto_accept: false, placed_by_seller: false, created_at: now, updated_at: now };
    const q7 = {
      ...base, id: "0192e2e0-0000-7000-8000-0000000d0a01", order_reference: "TK-Q7R8", buyer_name: "Mama Put", total_kobo: 100_000, status: "arrived",
      delivery: { delivery_id: "d1", pickup: "Mama Put, 12 Herbert Macaulay Way", drop_area: "Yaba", proof_required: true, door_payment: true, picked_up_at: now, arrived_at: now, not_home_at: now, cash_kobo: 1_850_000, customer: { name: "Ngozi", phone: "08031234567", address: "4 Akoka Road, Yaba" } },
      said: [{ words: "I'm at the door", at: now, step: "arrived", command_id: "0192e2e0-0000-7000-8000-0000000c0a01", by: "Bayo Rider", told: "Ngozi", playable: true, wrong: true }, { words: "customer not home", at: now, step: "not_home", command_id: "0192e2e0-0000-7000-8000-0000000c0a02", by: "Bayo Rider", told: "Ngozi", playable: true, wrong: false }],
    };
    const orders = [
      q7,
      { ...base, id: "0192e2e0-0000-7000-8000-0000000d0a02", order_reference: "TK-L4M5", buyer_name: "Ada Stores", total_kobo: 150_000, status: "received", delivery: { delivery_id: "d2", drop_area: "Lekki", proof_required: false, door_payment: false } },
      { ...base, id: "0192e2e0-0000-7000-8000-0000000d0a03", order_reference: "TK-A1B2C3", buyer_name: "Ada Stores", total_kobo: 150_000, status: "delivered", delivered_at: now, delivery: { delivery_id: "d3", drop_area: "Ajah", proof_required: false, door_payment: false } },
    ];
    await page.route(/\/v1\/trade-orders(\/[^/?]+)?(\?.*)?$/, (route) => {
      const path = new URL(route.request().url()).pathname;
      if (path === "/v1/trade-orders") return route.fulfill(fulfil({ orders }));
      const found = orders.find((o) => path.endsWith(o.id)) ?? q7;
      return route.fulfill(fulfil({ order: { ...found, said: undefined }, said: "said" in found ? found.said : [] }));
    });
    const question = {
      id: "0192e2e0-0000-7000-8000-0000000c0a09", said_at: now, state: "waiting", words: "delivered, collected fifteen thousand cash", line: "", reason: "₦18,500 is due", where: "deliveries", seconds: 3,
      by: { id: "u1", name: "Bayo Rider" }, can_sort: true, has_recording: true, twice: false, twice_seen: false, ask: "cash", made_kind: "delivery_step", made_id: q7.id, question: "₦15,000 cash?",
      delivery: { ref: "TK-Q7R8", business: "Mama Put", area: "Yaba", step: "delivered", cash_kobo: 1_500_000 },
      choices: [{ label: "₦18,500, all of it", value: "all" }, { label: "₦15,000, short", value: "short" }, { label: "Type it", value: "type" }],
    };
    await page.route("**/v1/voice/commands**", (route) => route.fulfill(fulfil({ commands: [question], to_sort: 1, to_sort_by: { waiting: 1 } })));
    const found: string[] = [];
    const check = async (where: string) => {
      await expect(page.locator(".skeleton")).toHaveCount(0);
      const vs = await axe(page);
      if (vs.length > 0) found.push(describe(where, vs));
      expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(390);
    };
    await page.goto("/trade-orders");
    await expect(page.getByTestId("rider-delivery")).toHaveCount(3);
    await expect(page.getByTestId("rider-question")).toBeVisible();
    await check("a rider's Deliveries");
    await page.goto(`/trade-orders/${q7.id}`);
    await expect(page.getByTestId("rider-said")).toBeVisible();
    await expect(page.getByTestId("rider-not-home")).toBeVisible();
    await expect(page.getByTestId("rider-question")).toContainText("₦15,000 cash?");
    await page.getByTestId("rider-question").getByRole("button", { name: "Type it" }).click();
    await check("one delivery, said by voice, the cash typed");
    await page.goto(`/trade-orders/${q7.id}?photo=1`);
    await expect(page.getByRole("dialog", { name: "Delivered needs a photo" })).toBeVisible();
    await check("Delivered needs a photo");
    await page.route("**/v1/storefront/orders/OR-5K2Q", (route) =>
      route.fulfill(fulfil({ revealed: false, order: { id: "0192e2e0-0000-7000-8000-00000000e5a1", reference: "OR-5K2Q", kind: "order", status: "delivered", fulfilment: "delivery", customer: { name: "Ngozi" }, basket: [{ id: "1", name: "Jollof rice", quantity: 2, price_kobo: 325_000, line_kobo: 650_000 }], total_kobo: 650_000, payment: "before_accept", paid_by: "transfer", paid_at: now, created_at: now } })),
    );
    await page.route("**/v1/storefront/orders/OR-5K2Q/deliveries", (route) =>
      route.fulfill(fulfil({ not_ready: "", deliveries: [{ id: "x1", order_id: "o", reference: "OR-5K2Q", rider_id: "r1", rider: "Bayo", status: "delivered", offered_at: now, accepted_at: now, picked_up_at: now, delivered_at: now, fee_kobo: 150_000, said: [{ id: "0192e2e0-0000-7000-8000-0000000c0a11", words: "delivered", at: now, step: "delivered", by: "Bayo", channel: "whatsapp", playable: false }] }] })),
    );
    await page.goto("/storefront/orders/OR-5K2Q");
    await expect(page.getByTestId("order-rider-said")).toBeVisible();
    await check("the business's order, said by voice");
    await page.route("**/v1/voice/names", (route) => route.fulfill(fulfil({ products: [], products_count: 0, people: [], people_count: 0, rider_words: ["Ada Stores", "Mama Put", "TK-Q7R8", "Yaba", "delivered"], customers_never_sent: true })));
    await page.goto("/settings/voice/names");
    await expect(page.getByTestId("voice-names-rider")).toBeVisible();
    await check("Names I listen for, a rider");
    expect(found, found.join("\n\n")).toEqual([]);
  });

// Money on You (docs/spec/personal-money.md §7, phase 4): the Wallet page in
// each state, withdrawing, Your bank account, the daily limit,
// Transactions, Send money, a payment and the Taskiem chat, as a person
// signed in to their own side sees them; the server's answers stood in for
// (you-money.spec.ts goes through them for real). Set YOU_MONEY_SHOTS to a
// folder to keep screenshots of each.
const youShots = process.env.YOU_MONEY_SHOTS;
for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`money on You passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: width > 800 ? 900 : 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const asked: string[] = [];
      const check = async (where: string, shot: string) => {
        await page.waitForTimeout(150);
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
        if (youShots) await page.screenshot({ path: `${youShots}/${shot}-${width}-${scheme}.png`, fullPage: true });
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const to = { bank: "GTBank", bank_code: "058", account_number: "0123456789", account_name: "ADA OBI", checked: true };
      const wallet = {
        balance_kobo: 4_250_000,
        account_number: "8800000001",
        bank_name: "Wema Bank",
        account_name: "Ada Obi",
        tier: "TIER_1",
        limits: { payment_kobo: 5_000_000, day_kobo: 5_000_000, words: "Up to ₦50,000 a payment and ₦50,000 a day." },
        opened_at: now,
        status: "active",
      };
      let view: Record<string, unknown> = {
        available: true,
        wallet: null,
        asks: ["email", "bvn"],
        why: { email: "Your wallet is opened in your name with your email: the bank writes to you there.", bvn: "Every Nigerian bank account needs a BVN. It goes to the bank once to open your wallet; Taskiem does not keep it." },
        withdraw_to: null,
        pay_limit_kobo: null,
      };
      const move = (id: string, direction: "in" | "out", amount: number, what: string, status = "settled") => ({ id, movement: id, kind: direction === "in" ? "account_credit" : "payout", direction, amount_kobo: amount, status, when: now, description: what, to_match: false });
      const moves = [move("e1", "in", 5_000_000, "From Chidi Okeke"), move("e2", "out", 500_000, "To GTBank ••6789"), move("e3", "out", 50_000, "₦500 MTN airtime", "pending")];
      // Anything not stood in for: refused, as a business's thing on You is.
      await page.route(/\/v1\//, (r) => r.fulfill(json({ error: "not here" }, 404)));
      page.on("request", (r) => {
        const u = new URL(r.url());
        if (u.pathname.startsWith("/v1/")) asked.push(u.pathname);
      });
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await page.route(/\/v1\/me\/(chats|conversations|people|groups)(\?|$)/, (r) => r.fulfill(json({ chats: [], groups: [], unread: 0, requests: 0 })));
      await page.route("**/v1/me/storefront-orders?*", (r) => r.fulfill(json({ orders: [], waiting: false, waiting_count: 0 })));
      await page.route("**/v1/me/notifications", (r) => r.fulfill(json({ messages: true, updates: true, offers: true, people: true, requests: true, groups: true, money: true })));
      await page.route("**/v1/me/addresses", (r) => r.fulfill(json({ addresses: [] })));
      await page.route(/\/v1\/me\/saved(\?|$)/, (r) => r.fulfill(json({ saved: [], limit: 500 })));
      await page.route(/\/v1\/me\/saved-kinds(\?|$)/, (r) => r.fulfill(json({ kinds: [], starters: [], limit: 40, to_change: true })));
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: true, set_at: now, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
      await page.route("**/v1/me/fingerprint", (r) => r.fulfill(json({ devices: [], one_kobo: 50_000_000, day_kobo: 100_000_000, left_today_kobo: 100_000_000, proofs: [] })));
      await page.route("**/v1/me/wallet", (r) => r.fulfill(json(view)));
      await page.route("**/v1/me/wallet/banks", (r) => r.fulfill(json({ banks: [{ code: "058", name: "GTBank" }, { code: "044", name: "Access Bank" }] })));
      await page.route(/\/v1\/me\/transactions\?/, (r) =>
        r.fulfill(json({ entries: moves, totals: { count: 3, in_settled_kobo: 5_000_000, in_pending_kobo: 0, out_settled_kobo: 500_000, out_pending_kobo: 50_000, fees_kobo: 1_000, other_currencies: 0 } })),
      );
      await page.route("**/v1/me/transactions/e1", (r) =>
        r.fulfill(json({ entry: { ...moves[0], recorded_at: now, source: "event", history: [{ status: "settled", kind: "account_credit", amount_kobo: 5_000_000, at: now, source: "event" }], counts: [] }, payer: "Chidi Okeke", revealed: true })),
      );
      await page.route("**/v1/me/pay-limit", (r) => r.fulfill(json({ daily_limit_kobo: 2_000_000, spent_today_kobo: 550_000 })));
      await page.route("**/v1/me/payout-account", (r) => r.fulfill(json({ account: { bank: "GTBank", bank_code: "058", account_number: "0123456789", account_name: "ADA OBI" }, checked: true, words: "" })));
      const payment = { id: "p1", status: "paid", payee: "Mum", account: "••6789", account_name: "ADA OBI SNR", bank_name: "GTBank", amount_kobo: 2_000_000, purpose: "family", created_at: now, confirmed_at: now, finished_at: now, fee_kobo: 0, route: "wallet", mine: true, personal: true };
      await page.route(/\/v1\/me\/payments(\?|$)/, (r) => r.fulfill(json({ payments: [payment] })));
      await page.route("**/v1/me/payments/p1", (r) => r.fulfill(json({ payment })));
      await page.route("**/v1/me/taskiem-chat", (r) =>
        r.fulfill(
          json({
            messages: [
              { id: "t1", channel: "web", inbound: true, kind: "text", text: "balance", created_at: now },
              { id: "t2", channel: "web", inbound: false, kind: "text", text: "Your Taskiem wallet holds *₦42,500*.", created_at: now },
              { id: "t3", channel: "web", inbound: true, kind: "text", text: "record a sale of 2 bags", created_at: now },
              { id: "t4", channel: "web", inbound: false, kind: "text", text: "That is for a business. Start something to have one.", created_at: now, buttons: [{ id: "you:start", title: "Start something" }] },
            ],
          }),
        ),
      );

      // Before a wallet.
      await page.goto("/you/wallet");
      await expect(page.getByTestId("wallet-open")).toBeVisible();
      await check("the wallet before it is opened", "01-wallet-before");
      // Opened, its number not come yet.
      view = { ...view, wallet: { ...wallet, account_number: null, account_problem: "Not issued yet" }, finish: true, asks: [] };
      await page.reload();
      await expect(page.getByTestId("wallet-finish")).toBeVisible();
      await check("the wallet to finish", "02-wallet-finish");
      // Open.
      view = { ...view, wallet, finish: false, withdraw_to: to, pay_limit_kobo: 2_000_000 };
      await page.reload();
      await expect(page.getByTestId("wallet-balance")).toHaveText("₦42,500");
      await expect(page.getByTestId("wallet-move")).toHaveCount(3);
      await page.getByTestId("wallet-add").click();
      await expect(page.getByTestId("add-money")).toContainText("880 000 0001");
      await check("the wallet", "03-wallet");
      // On hold.
      view = { ...view, wallet: { ...wallet, status: "on_hold" } };
      await page.reload();
      await expect(page.getByTestId("wallet-on-hold")).toBeVisible();
      await expect(page.getByTestId("wallet-actions")).toHaveCount(0);
      // The server keeps its movements and statement to itself then: not offered.
      await expect(page.getByTestId("wallet-move")).toHaveCount(0);
      await expect(page.getByTestId("wallet-statement")).toHaveCount(0);
      await expect(page.getByTestId("wallet-settings")).toBeVisible();
      await check("a wallet on hold", "04-wallet-on-hold");
      view = { ...view, wallet: { ...wallet, status: "closed" } };
      await page.reload();
      await expect(page.getByTestId("wallet-closed")).toBeVisible();
      await expect(page.getByTestId("wallet-closed")).not.toContainText("statement stay here");
      await expect(page.getByTestId("wallet-move")).toHaveCount(0);
      await expect(page.getByTestId("wallet-statement")).toHaveCount(0);
      await check("a wallet closed", "04b-wallet-closed");
      view = { ...view, wallet };

      // Withdraw: the PIN, then followed until sent.
      let tries = 0;
      await page.route("**/v1/me/wallet/withdraw", (r) => {
        const body = r.request().postDataJSON() as { pin?: string };
        if (!body.pin) return r.fulfill(json({ error: "Confirm the withdrawal with your PIN or passkey.", code: "step_up", step_up: "required", methods: ["pin"], operation: "you.withdraw", target: "you", pin_limit_kobo: 10_000_000 }, 403));
        tries++;
        return r.fulfill(json({ run_id: "r1", request_id: "q1", created: true, amount_kobo: 500_000, to }, 201));
      });
      await page.route("**/v1/me/wallet/withdrawals/r1", (r) => r.fulfill(json({ run_id: "r1", amount_kobo: 500_000, to, at: now, state: "paid", words: "₦5,000 sent to GTBank ••6789." })));
      await page.goto("/you/wallet/withdraw");
      await page.getByTestId("withdraw-amount").fill("5000");
      await check("withdraw", "05-withdraw");
      await page.getByTestId("withdraw-go").click();
      await expect(page.getByTestId("proof-pin")).toBeVisible();
      await check("withdraw: the PIN", "06-withdraw-pin");
      await page.getByTestId("proof-pin").fill("4826");
      await page.getByTestId("proof-pin-go").click();
      await expect(page.getByTestId("withdraw-state")).toHaveText("Sent", { timeout: 10_000 });
      expect(tries).toBe(1);
      await check("a withdrawal sent", "07-withdraw-sent");

      // A refusal in plain words, with Try again.
      await page.unroute("**/v1/me/wallet/withdraw");
      await page.route("**/v1/me/wallet/withdraw", (r) => r.fulfill(json({ error: "Your wallet moves at most ₦50,000 a day for now (₦0 left today).", code: "tier_limit" }, 409)));
      await page.getByTestId("withdraw-new").click();
      await page.getByTestId("withdraw-amount").fill("5000");
      await page.getByTestId("withdraw-go").click();
      await expect(page.getByTestId("refusal")).toContainText("Over your wallet's limit");
      await expect(page.getByTestId("withdraw-again")).toHaveCount(0);
      await check("a withdrawal refused", "08-withdraw-refused");
      // The bank did not answer: Try again asks with the same key.
      const keys: string[] = [];
      await page.unroute("**/v1/me/wallet/withdraw");
      await page.route("**/v1/me/wallet/withdraw", (r) => {
        keys.push(r.request().headers()["idempotency-key"] ?? "");
        if (keys.length <= 2) return r.fulfill(json({ error: "The bank did not answer: try again.", code: "provider" }, 502));
        return r.fulfill(json({ run_id: "r1", request_id: "q1", created: true, amount_kobo: 500_000, to }, 201));
      });
      await page.getByTestId("withdraw-amount").fill("5000");
      await page.getByTestId("withdraw-go").click();
      await expect(page.getByTestId("refusal")).toContainText("The bank did not answer");
      await check("a withdrawal to try again", "08b-withdraw-again");
      await page.getByTestId("withdraw-again").click();
      await expect(page.getByTestId("withdraw-again")).toBeEnabled();
      // Left mid-way and come back: the same amount is the same withdrawal.
      await page.goto("/you/wallet");
      await page.goto("/you/wallet/withdraw");
      await page.getByTestId("withdraw-amount").fill("5000");
      await page.getByTestId("withdraw-go").click();
      await expect(page.getByTestId("withdraw-state")).toHaveText("Sent", { timeout: 10_000 });
      expect(keys).toHaveLength(3);
      expect(new Set(keys).size, "one withdrawal, one key").toBe(1);

      await page.goto("/you/settings/payout");
      await expect(page.getByTestId("payout-saved")).toContainText("ADA OBI");
      await check("your bank account", "09-bank-account");
      await page.goto("/you/settings/limit");
      await expect(page.getByTestId("pay-limit-now")).toContainText("₦20,000");
      await check("the daily limit", "10-daily-limit");
      await page.route(/\/v1\/me\/(whatsapp|telegram)$/, (r) => r.fulfill(json({ enabled: false, linked: false, number: null })));
      await page.goto("/you/settings");
      await expect(page.getByTestId("you-wallet-settings")).toBeVisible();
      await check("settings with the wallet", "11-settings");
      await page.goto("/you/wallet/transactions?period=all");
      await expect(page.getByTestId("tx-row")).toHaveCount(3);
      await expect(page.getByRole("combobox", { name: "Where" })).toHaveCount(0);
      await check("transactions on You", "12-transactions");
      await page.getByTestId("tx-row").first().click();
      await expect(page.getByTestId("tx-hero")).toContainText("₦50,000");
      await check("a movement on You", "13-transaction");
      await page.goto("/you/pay");
      await expect(page.getByTestId("payment")).toContainText("ADA OBI SNR");
      await expect(page.getByTestId("pay-several")).toHaveCount(0);
      await check("send money", "14-send");
      await page.goto("/you/payments/p1");
      await expect(page.getByTestId("payment-status")).toBeVisible();
      await check("a payment on You", "15-payment");
      await page.goto("/you");
      await expect(page.getByTestId("you-taskiem-row")).toBeVisible();
      await check("chats with Taskiem pinned", "16-chats");
      await page.getByTestId("you-taskiem-row").click();
      await expect(page.getByTestId("taskiem-pane")).toContainText("₦42,500");
      await check("the Taskiem chat on You", "17-taskiem");
      await page.getByRole("button", { name: "Start something", exact: true }).click();
      await expect(page).toHaveURL(/\/you\/start$/);

      // Nothing of a business's was asked: only the person's own addresses.
      const business = asked.filter((p) => !p.startsWith("/v1/me") && !/^\/v1\/(people|discover|link-preview|auth)/.test(p));
      expect(business, business.join(", ")).toEqual([]);
      expect(found, found.join("\n\n")).toEqual([]);
    });

// Pay from my wallet (docs/spec/personal-money.md §10.1, phase 5 web): an
// order on Orders and its page, a pay link, an invoice and an order in a
// chat with a business, and a friend's share card, each offered only where
// the server says pay_from_wallet; the payment prepared for what is shown
// (Try again on the same key), checked, confirmed with the PIN, paid and
// read again, and refused in plain words with the pay link kept. The
// server's answers stood in for (you-money.spec.ts pays for real). Set
// WALLET_PAY_SHOTS to a folder to keep screenshots of each.
const walletShots = process.env.WALLET_PAY_SHOTS;
for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`paying from the wallet passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: width > 800 ? 900 : 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const found: string[] = [];
      const check = async (where: string, shot: string) => {
        await page.waitForTimeout(150);
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
        if (walletShots) await page.screenshot({ path: `${walletShots}/${shot}-${width}-${scheme}.png`, fullPage: width > 800 });
      };
      const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
      const now = new Date().toISOString();
      const order = (reference: string, extra: Record<string, unknown> = {}) => ({
        business_id: "b1",
        business: "Mama's Kitchen",
        reference,
        kind: "order",
        state: "awaiting_payment",
        summary: "2 × Jollof rice",
        total_kobo: 450_000,
        due_kobo: 450_000,
        pay: true,
        pay_from_wallet: true,
        made_at: now,
        chat_id: "c1",
        ...extra,
      });
      let paidOrder = false;
      await page.route(/\/v1\//, (r) => r.fulfill(json({ error: "not here" }, 404)));
      await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
      await page.route("**/v1/me", (r) => r.fulfill(json({ ...PERSON, businesses: [], second_proof: undefined })));
      await youSettingsStandIns(page);
      await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
      await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
      await page.route(/\/v1\/me\/orders\?/, (r) =>
        r.fulfill(
          json({
            orders: [
              paidOrder ? order("MA-7KQ2", { pay: false, pay_from_wallet: false, due_kobo: 0, state: "paid" }) : order("MA-7KQ2"),
              // Payable by its link only: no Pay from my wallet.
              order("MA-9ZZ1", { pay_from_wallet: false, business: "Bola's Cakes", business_id: "b2" }),
            ],
            next: null,
            waiting_count: 0,
          }),
        ),
      );
      // Read first at ₦4,500; then (refused amount_changed) ₦5,000 is due.
      let reads7KQ3 = 0;
      await page.route("**/v1/me/orders/b1/MA-7KQ3", (r) =>
        r.fulfill(json({ ...order("MA-7KQ3", reads7KQ3++ > 0 ? { due_kobo: 500_000 } : {}), lines: [{ name: "Jollof rice", quantity: 2, price_kobo: 225_000, line_kobo: 450_000 }], paid_kobo: 0 })),
      );
      await page.route("**/v1/me/orders/b1/MA-7KQ3/pay", (r) => r.fulfill(json({ reference: "MA-7KQ3", url: "https://pay.example.test/o/MA-7KQ3", due_kobo: 450_000, pay_from_wallet: true })));
      const pays = (kind: string, title: string, reference: string, extra: Record<string, unknown> = {}) => ({ kind, title, reference, settled: false, ...extra });
      const prepared = (id: string, amount: number, p: Record<string, unknown>, payee: string) => ({
        id,
        status: "prepared",
        saved_id: null,
        personal: false,
        payee,
        bank_name: "Taskiem wallet",
        account: "••0042",
        account_name: payee.toUpperCase(),
        amount_kobo: amount,
        purpose: "other",
        purpose_note: String(p.title),
        note: "",
        first_payment: false,
        changed_account: false,
        needs_ok: "",
        reason: null,
        fee_kobo: null,
        started_from: "card",
        prepared_by: "you",
        confirmed_by: null,
        created_at: now,
        confirmed_at: null,
        finished_at: null,
        again: false,
        route: "wallet",
        fee_quote_kobo: 0,
        balance_kobo: 4_250_000,
        pays: p,
      });
      const keys: string[] = [];
      const asked: Record<string, unknown>[] = [];
      let fail502 = true;
      await page.route("**/v1/me/payments", (r) => {
        if (r.request().method() !== "POST") return r.fulfill(json({ payments: [] }));
        keys.push(r.request().headers()["idempotency-key"] ?? "");
        const body = r.request().postDataJSON() as Record<string, unknown>;
        asked.push(body);
        if ("order" in body) {
          const o = body.order as { reference: string };
          if (o.reference === "MA-7KQ3" && body.amount_kobo !== 500_000) return r.fulfill(json({ error: "It is ₦5,000 now: look again before you pay.", code: "amount_changed" }, 409));
          if (o.reference === "MA-7KQ3") return r.fulfill(json({ payment: prepared("pw4", 500_000, pays("order", "Order MA-7KQ3 from Mama's Kitchen", "MA-7KQ3", { business_id: "b1" }), "Mama's Kitchen") }, 201));
          if (fail502) {
            fail502 = false;
            return r.fulfill(json({ error: "Taskiem could not finish that just now: try again.", code: "provider" }, 502));
          }
          return r.fulfill(json({ payment: prepared("pw1", o.reference === "MK-9" ? 250_000 : 450_000, pays("order", `Order ${o.reference} from Mama's Kitchen`, o.reference, { business_id: "b1" }), "Mama's Kitchen") }, 201));
        }
        if ("invoice" in body) return r.fulfill(json({ payment: prepared("pw2", 100_000, pays("invoice", "Invoice INV-0001 from Mama's Kitchen", "f1", { business_id: "b1", chat_id: "c1" }), "Mama's Kitchen") }, 201));
        return r.fulfill(json({ payment: prepared("pw3", 300_000, pays("share", "Your share: the cake", "m7", { chat_id: "p-c1" }), "Kemi Adeyemi") }, 201));
      });
      let sharePaid = false;
      await page.route(/\/v1\/me\/payments\/(pw\d)\/confirm$/, async (r) => {
        const id = /payments\/(pw\d)\//.exec(r.request().url())?.[1] ?? "";
        const body = r.request().postDataJSON() as { pin?: string };
        if (id === "pw2") return r.fulfill(json({ error: "It is ₦1,500 now, not ₦1,000: nothing was sent. Start again to pay it.", code: "changed" }, 409));
        if (!body.pin) return r.fulfill(json({ error: "Confirm with your PIN.", code: "step_up", step_up: "required", methods: ["pin"], operation: "money.pay", target: `payment:${id}`, pin_limit_kobo: 10_000_000 }, 403));
        const base = id === "pw1" ? prepared("pw1", 450_000, pays("order", "Order MA-7KQ2 from Mama's Kitchen", "MA-7KQ2", { business_id: "b1" }), "Mama's Kitchen") : prepared("pw3", 300_000, pays("share", "Your share: the cake", "m7", { chat_id: "p-c1" }), "Kemi Adeyemi");
        if (id === "pw1") paidOrder = true;
        else {
          // Answered slowly: the sheet is closed meanwhile and must stay.
          await new Promise((done) => setTimeout(done, 1_500));
          sharePaid = true;
        }
        return r.fulfill(json({ payment: { ...base, status: "paid", confirmed_at: now, finished_at: now, fee_kobo: 0, pays: { ...base.pays, settled: true } } }));
      });
      await page.route(/\/v1\/me\/payments\/pw\d\/cancel$/, (r) => r.fulfill(json({ payment: { id: "x", status: "cancelled" } })));

      // Orders: offered on the order its wallet can pay, not the other.
      await page.goto("/you/orders");
      await expect(page.getByTestId("you-order")).toHaveCount(2);
      await expect(page.getByTestId("wallet-pay")).toHaveCount(1);
      await expect(page.getByTestId("order-pay")).toHaveCount(2);
      await check("orders with Pay from my wallet", "w01-orders");
      // The first try did not finish: Try again, on the same key.
      await page.getByTestId("wallet-pay").click();
      await expect(page.getByTestId("wallet-pay-again")).toBeVisible();
      await expect(page.getByTestId("order-pay")).toHaveCount(2);
      await check("paying from the wallet, to try again", "w02-try-again");
      await page.getByTestId("wallet-pay-again").click();
      await expect(page.getByTestId("wallet-pay-sheet")).toBeVisible();
      expect(keys).toHaveLength(2);
      expect(keys[1]).toBe(keys[0]);
      expect(asked[0]).toEqual({ order: { business_id: "b1", reference: "MA-7KQ2" }, amount_kobo: 450_000, from: "card" });
      await expect(page.getByTestId("wallet-pay-what")).toContainText("Order MA-7KQ2 from Mama's Kitchen");
      await expect(page.getByTestId("pay-fee")).toBeVisible();
      await check("checking a payment from the wallet", "w03-check");
      await page.getByTestId("pay-confirm").click();
      await expect(page.getByTestId("pay-pin")).toBeVisible();
      await check("the PIN for a payment from the wallet", "w04-pin");
      await page.getByTestId("pay-pin").fill("4826");
      await page.getByTestId("pay-pin-confirm").click();
      await expect(page.getByTestId("pay-sent")).toBeVisible();
      await expect(page.getByTestId("pay-receipt")).toBeVisible();
      await check("paid from the wallet", "w05-paid");
      await page.getByTestId("wallet-pay-done").click();
      // Read again: paid, nothing more to pay.
      await expect(page.getByTestId("wallet-pay")).toHaveCount(0);
      await expect(page.getByTestId("order-pay")).toHaveCount(1);

      // An order's page: the amount changed, said, with its pay link kept.
      await page.goto("/you/orders/b1/MA-7KQ3");
      await expect(page.getByTestId("you-order-hero")).toBeVisible();
      await page.getByTestId("wallet-pay").click();
      await expect(page.getByTestId("refusal")).toContainText("The amount changed");
      await expect(page.getByTestId("refusal")).toContainText("look again before you pay");
      await expect(page.getByTestId("wallet-pay-new-amount")).toContainText("Pay ₦5,000");
      await expect(page.getByTestId("order-pay")).toBeVisible();
      await check("an order whose amount changed", "w06-amount-changed");
      // Paid at the new amount once the person says so: another request, a new key.
      await page.getByTestId("wallet-pay-new-amount").click();
      await expect(page.getByTestId("wallet-pay-sheet")).toBeVisible();
      expect(asked.at(-1)).toEqual({ order: { business_id: "b1", reference: "MA-7KQ3" }, amount_kobo: 500_000, from: "card" });
      expect(keys.at(-1)).not.toBe(keys.at(-2));
      await page.getByTestId("wallet-pay-cancel").click();
      await expect(page.getByTestId("wallet-pay-sheet")).toHaveCount(0);
      await page.getByTestId("order-pay").click();
      await expect(page.getByTestId("order-pay-open")).toBeVisible();
      await expect(page.getByTestId("wallet-pay")).toBeVisible();

      // A chat with a business: a pay link, an order and an invoice.
      const chat = { id: "c1", business: "b1", name: "Mama's Kitchen", last: "Hello", last_mine: false, last_at: now, unread: 0, muted: false, archived: false, blocked: false, blocked_you: false, offers: "no", ask_offers: false, hours: { open: true, line: "Open now" }, lines: ["app"] };
      await page.route("**/v1/me/chats/c1", (r) => r.fulfill(json(chat)));
      await page.route("**/v1/me/chats/c1/read", (r) => r.fulfill({ status: 204 }));
      await page.route("**/v1/me/chats/c1/messages", (r) =>
        r.fulfill(
          json({
            messages: [
              { id: "m1", mine: false, kind: "card", body: "Pay", card: { type: "pay", reference: "MK-2", title: "Pay for MK-2", total_kobo: 250_000, url: "https://pay.example.test/o/MK-2", pay_from_wallet: true }, read_at: now, created_at: now },
              { id: "m2", mine: false, kind: "card", body: "Order", card: { type: "order", reference: "MK-1", title: "Order MK-1", line: "1 × Jollof rice", status: "awaiting_payment", total_kobo: 250_000, pay_from_wallet: true }, read_at: now, created_at: now },
              { id: "m3", mine: false, kind: "card", body: "Invoice", card: { type: "invoice", reference: "INV-0001", invoice_id: "f1", title: "Invoice INV-0001", status: "sent", total_kobo: 100_000, pay_from_wallet: true }, read_at: now, created_at: now },
            ],
            more: false,
          }),
        ),
      );
      await page.route("**/v1/me/chats/c1/orders", (r) =>
        r.fulfill(
          json({
            orders: [
              { reference: "MK-1", kind: "order", status: "awaiting_payment", summary: "1 × Jollof rice", total_kobo: 250_000, due_kobo: 250_000, pay: true, pay_from_wallet: true, created_at: now },
              { reference: "MK-2", kind: "order", status: "awaiting_payment", summary: "1 × Fried rice", total_kobo: 250_000, due_kobo: 250_000, pay: true, pay_from_wallet: true, created_at: now },
            ],
          }),
        ),
      );
      await page.route("**/v1/me/chats/c1/invoices/f1/transfer", (r) => r.fulfill(json({ invoice: "f1", reference: "INV-0001", due_kobo: 100_000, state: "none", pay_from_wallet: true })));
      await page.goto("/you/chats/c1");
      await expect(page.getByTestId("wallet-pay")).toHaveCount(3);
      await check("a chat with a business, paid from the wallet", "w07-business-chat");
      // The invoice changed as it was confirmed: said, and read again.
      await page.getByRole("button", { name: "Pay from my wallet for Invoice INV-0001" }).click();
      await expect(page.getByTestId("wallet-pay-sheet")).toBeVisible();
      expect(asked.at(-1)).toEqual({ invoice: { chat_id: "c1", invoice_id: "f1" }, amount_kobo: 100_000, from: "card" });
      await page.getByTestId("pay-confirm").click();
      await expect(page.getByTestId("refusal")).toContainText("It changed");
      await expect(page.getByTestId("wallet-pay-look")).toBeVisible();
      await check("an invoice that changed as it was confirmed", "w08-changed");
      await page.getByTestId("wallet-pay-look").click();
      await expect(page.getByTestId("wallet-pay-sheet")).toHaveCount(0);

      // An order placed from their shop, paid at ordering: the shop sheet's
      // Pay knows the business (the chat's), so once the pay link says
      // pay_from_wallet the wallet pays it there too.
      await page.route("**/v1/me/chats/c1/shop", (r) =>
        r.fulfill(json({ items: [{ id: "i1", name: "Jollof rice", price_kobo: 250_000, available: true }], open: true, pickup: true, delivery: false, zones: [], payment: "at_order" })),
      );
      await page.route("**/v1/me/chats/c1/tools", (r) => r.fulfill(json({ tools: [] })));
      await page.route("**/v1/me/addresses", (r) => r.fulfill(json({ addresses: [] })));
      await page.route("**/v1/me/chats/c1/orders", (r) =>
        r.request().method() === "POST"
          ? r.fulfill(json({ order: { reference: "MK-9", kind: "order", status: "sent", summary: "1 × Jollof rice", total_kobo: 250_000, due_kobo: 0, pay: false, pay_from_wallet: false, created_at: now } }, 201))
          : r.fallback(),
      );
      await page.route("**/v1/me/chats/c1/orders/MK-9/pay", (r) => r.fulfill(json({ reference: "MK-9", url: "https://pay.example.test/o/MK-9", due_kobo: 250_000, pay_from_wallet: true })));
      await page.getByTestId("person-tools-button").click();
      await page.getByTestId("person-tool-shop").click();
      const browse = page.getByTestId("shop");
      await browse.getByRole("button", { name: "Add Jollof rice to the bag" }).click();
      await browse.getByTestId("shop-bag-button").click();
      await browse.getByTestId("shop-checkout").click();
      const shopSheet = page.getByTestId("shop-sheet");
      await shopSheet.getByTestId("shop-place").click();
      await expect(shopSheet.getByTestId("shop-done")).toContainText("MK-9");
      await expect(shopSheet.getByTestId("wallet-pay")).toHaveCount(0);
      await shopSheet.getByTestId("pay-button").click();
      await expect(shopSheet.getByTestId("pay-open")).toBeVisible();
      await expect(shopSheet.getByTestId("wallet-pay")).toBeVisible();
      await check("an order just placed, Pay from my wallet beside its pay page", "w08b-shop-placed");
      await shopSheet.getByTestId("wallet-pay").click();
      await expect(shopSheet.getByTestId("wallet-pay-sheet")).toBeVisible();
      expect(asked.at(-1)).toEqual({ order: { business_id: "b1", reference: "MK-9" }, amount_kobo: 250_000, from: "card" });
      await expect(shopSheet.getByTestId("wallet-pay-what")).toContainText("Order MK-9 from Mama's Kitchen");
      await expect(shopSheet.getByTestId("pay-check")).not.toContainText("Other");
      await check("checking an order just placed, from the wallet", "w08c-shop-check");
      await shopSheet.getByTestId("wallet-pay-cancel").click();
      await shopSheet.getByRole("button", { name: "Back to the chat" }).click();
      await expect(shopSheet).toHaveCount(0);
      await expect(browse).toHaveCount(0);

      // A friend's share card: paid, marked, and the line in the chat.
      const kemi = { id: "p1", name: "Kemi Adeyemi", deleted: false, contact_name: "Kemi (school)", in_contacts: true, they_added_you: true, photo: null, last_seen_at: now, online: false, read_ticks: true };
      const pchat = { id: "p-c1", kind: "person", person_id: "p1", name: "Kemi (school)", gone: false, last: "Your share", last_mine: false, last_at: now, unread: 0, muted: false, archived: false, request: false, waiting: false, blocked: false, contact: true, phone: "+2348031234567", person: kemi };
      await page.route("**/v1/me/people/p-c1", (r) => r.fulfill(json(pchat)));
      await page.route(/\/v1\/me\/people\/p-c1\/read$/, (r) => r.fulfill({ status: 204 }));
      const share = { type: "split", title: "Your share", amount_kobo: 300_000, what: "the cake", pay_to: { bank: "GTBank", account_number: "0123456789", account_name: "Kemi Adeyemi" } };
      await page.route(/\/v1\/me\/people\/p-c1\/messages(\?|$)/, (r) =>
        r.fulfill(
          json({
            messages: [
              { id: "m6", mine: false, kind: "text", body: "Here is your share of the cake", read_at: now, created_at: now },
              { id: "m7", mine: false, kind: "card", body: "", card: sharePaid ? { ...share, paid: true, paid_at: now, paid_by_me: true } : { ...share, paid: false, pay_from_wallet: true }, read_at: now, created_at: now },
              ...(sharePaid ? [{ id: "m8", mine: true, kind: "text", body: "Paid ₦3,000 from my Taskiem wallet.", reply_to: "m7", status: "sent", read_at: null, created_at: now }] : []),
            ],
            more: false,
          }),
        ),
      );
      await page.goto("/you/people/p-c1");
      await expect(page.getByTestId("wallet-pay")).toBeVisible();
      await expect(page.getByTestId("split-paid")).toBeVisible();
      await expect(page.getByTestId("split-copy")).toBeVisible();
      await check("a friend's share card with Pay from my wallet", "w09-share");
      await page.getByTestId("wallet-pay").click();
      await expect(page.getByTestId("wallet-pay-what")).toContainText("Your share: the cake");
      // What for, in its own words: not "Other: …".
      await expect(page.getByTestId("pay-check")).toContainText("Your share: the cake");
      await expect(page.getByTestId("pay-check")).not.toContainText("Other");
      await check("checking a share from the wallet", "w09b-share-check");
      expect(asked.at(-1)).toEqual({ share: { chat_id: "p-c1", message_id: "m7" }, amount_kobo: 300_000, from: "card" });
      await page.getByTestId("pay-confirm").click();
      await page.getByTestId("pay-pin").fill("4826");
      await page.getByTestId("pay-pin-confirm").click();
      // Closed while it is confirmed: nothing happens, the answer is shown.
      await page.keyboard.press("Escape");
      if (width < 1200) await page.locator(".tk-veil").last().dispatchEvent("mousedown");
      await expect(page.getByTestId("wallet-pay-sheet")).toBeVisible();
      await expect(page.getByTestId("pay-sent")).toBeVisible();
      await page.getByTestId("wallet-pay-done").click();
      await expect(page.getByTestId("wallet-pay")).toHaveCount(0);
      await expect(page.getByText("Paid ₦3,000 from my Taskiem wallet.", { exact: true })).toBeVisible();
      await expect(page.locator("[data-type=split]").getByText("Paid", { exact: true })).toBeVisible();
      await check("a share paid from the wallet", "w10-share-paid");
      expect(found, found.join("\n\n")).toEqual([]);
    });

// The notice after an action (toast.tsx): a dark pill that passes axe in
// both themes, waits while the pointer is on it, has its Dismiss for the
// keyboard, and goes with Escape.
for (const scheme of ["light", "dark"] as const)
  test(`the notice after an action passes axe, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await signIn(page);
    await page.goto("/invoices/settings");
    await page.getByRole("button", { name: "Save settings" }).click();
    const notice = page.locator(".toast").filter({ hasText: "Settings saved" });
    await expect(notice).toBeVisible();
    // Resting on it, it stays past its 3 s.
    await notice.hover();
    const vs = await axe(page);
    expect(vs, describe("/invoices/settings with a notice", vs)).toEqual([]);
    await page.waitForTimeout(3500);
    await expect(notice).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
    const box = await notice.boundingBox();
    expect(box && box.x >= 16 && box.x + box.width <= 344).toBe(true);
    // No ×: its Dismiss is unseen, for the keyboard; Escape takes it away.
    const dismiss = page.locator(".toasts").getByRole("button", { name: "Dismiss" });
    await expect(dismiss).toHaveText("");
    await dismiss.focus();
    await page.keyboard.press("Escape");
    await expect(page.locator(".toast")).toHaveCount(0);
    // Away from it, a new one goes by itself.
    await page.mouse.move(5, 5);
    await page.getByRole("button", { name: "Save settings" }).click();
    await expect(notice).toBeVisible();
    await expect(page.locator(".toast")).toHaveCount(0, { timeout: 6000 });
  });

// Waiting for the customer on Orders (docs/spec/mobile-app-look.md, "New
// order", the web): a row waiting and one changed since it was sent, with
// Send again and its question, and the quiet line when the list cannot be
// read; the server's answers stood in for (orders-waiting.spec.ts goes
// through them on the real server).
for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 1280])
    test(`Waiting for the customer passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: width > 800 ? 900 : 800 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const now = new Date().toISOString();
      const draft = (id: string, name: string, extra: Record<string, unknown>) => ({
        id, chat_id: `0192e2e0-0000-7000-8000-0000000wa${id}`, status: "asked", lines: [{ name: "Chapman", quantity: 2, price_kobo: 150_000 }],
        delivery_kobo: 0, items_kobo: 300_000, total_kobo: 300_000, questions: 0, ready: true, version: 3, by_reader: false,
        asked_at: now, created_at: now, updated_at: now, to_confirm: true, customer_name: name, ...extra,
      });
      let fail = false;
      await page.route("**/v1/order-drafts?status=asked", (r) =>
        fail
          ? r.fulfill({ status: 500, contentType: "application/json", body: JSON.stringify({ error: "down" }) })
          : r.fulfill({
              status: 200,
              contentType: "application/json",
              body: JSON.stringify({
                orders: [
                  draft("01", "Adaeze Okonkwo-Bello", {}),
                  draft("02", "Tunde Bakare", { changed_since_sent: true, total_kobo: 1_250_050, lines: [{}, {}, {}] }),
                ],
              }),
            }),
      );
      const found: string[] = [];
      const check = async (where: string) => {
        await page.waitForTimeout(150);
        const vs = await axe(page);
        if (vs.length > 0) found.push(describe(where, vs));
        expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
      };
      await page.goto("/storefront/orders");
      const waiting = page.getByTestId("waiting");
      await expect(waiting.getByTestId("waiting-order")).toHaveCount(2);
      await expect(waiting.getByTestId("waiting-order").nth(1)).toContainText("Changed since you sent it");
      await check("Waiting for the customer");
      await waiting.getByRole("button", { name: "Send again to Tunde Bakare" }).click();
      await expect(page.getByRole("dialog", { name: "Send the order to Tunde Bakare again?" })).toBeVisible();
      await check("Send again, asked first");
      await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
      fail = true;
      await page.goto("/storefront/orders");
      await expect(page.getByTestId("waiting-error")).toContainText("Try again");
      await check("Waiting for the customer, not loaded");
      expect(found, found.join("\n\n")).toEqual([]);
    });
