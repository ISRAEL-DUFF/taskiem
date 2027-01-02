import { generateKeyPairSync } from "node:crypto";
import { mkdirSync } from "node:fs";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Business apps (docs/spec/business-apps.md): a company makes its /gorro on
// the real server, tries it and sees what to put right; a person finds it,
// adds it, answers a yes and looks at Your apps; and Taskiem's people decide.
// What a company's own system answers is given here (api/business_apps_test.go
// runs a real one). Light and dark, on a phone and a computer. Set
// APPS_SHOTS to a folder to keep pictures.
test.use({ bypassCSP: true });

const shots = process.env.APPS_SHOTS;
const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function look(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: `${shots}/${name}-${scheme}.png` });
    }
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(wide, `${name} scrolls sideways`).toBeLessThanOrEqual(0);
}

const HOME = {
  type: "home",
  title: "Hello Tunde",
  tiles: [
    { label: "Saved", value: "₦120,000" },
    { label: "Ajo turn", value: "14 March" },
    { label: "You can borrow", value: "₦300,000" },
    { label: "Loan left", value: "₦0" },
  ],
};
const button = (label: string, i: number) => ({ label, token: `q1.${i}` });

const DOC = {
  app: "app/v1",
  handle: "gorro",
  name: "Gorro",
  about: "Savings, loans and Ajo",
  colour: "purple",
  sees: ["name", "phone"],
  connection: { url: "https://api.gorro.example/taskiem", test_url: "https://test.gorro.example/taskiem" },
  home: { command: "balance" },
  commands: [
    { name: "balance", title: "Balance", about: "What they have", says: ["how much have I saved"], answers_at_once: true },
    { name: "save", title: "Save money", about: "Put money in savings", input: { type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100 } }, required: ["amount"] } },
    { name: "loan", title: "Loan", about: "Ask for a loan" },
    { name: "ajo", title: "Ajo", about: "Groups that take turns", answers_at_once: true },
  ],
  help: { phone: "+2348031234567", hours: "Monday to Friday, 9 to 5" },
};

/** Gorro, live, as its owner reads it. */
const live = (more: Record<string, unknown> = {}) => ({
  status: "live",
  rev: 7,
  document: DOC,
  problems: [],
  changed: false,
  live: { version: 3, state: "live", published_at: "2026-12-20T09:00:00Z" },
  connection: { key_hint: "…7f2c", key_at: "2026-12-01T09:00:00Z", fails: 0, last_ok_at: "2026-12-29T09:02:00Z" },
  checked_as: "Gorro Technologies Ltd",
  checked_at: "2026-12-20T09:00:00Z",
  hosts: ["gorro.example"],
  tools: [],
  people: 1204,
  plan_ok: true,
  colours: ["green", "teal", "blue", "purple", "pink", "red", "orange", "brown", "grey"],
  sees: ["name", "phone", "email", "wallet_account"],
  can_publish: true,
  ...more,
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1320, height: 900 }]] as const) {
  const at = viewport.width;
  test(`a company makes its app on ${size}`, async ({ browser }) => {
    test.setTimeout(150_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const word = `gorro${letters().slice(-8)}`;

    // From nothing, on the real server.
    await page.goto("/app");
    await page.getByRole("button", { name: /^Booking/ }).click();
    await expect(page.getByTestId("app-make")).toContainText("Answers at once");
    await look(page, `begin-booking-${at}`);
    await page.getByRole("button", { name: /^Empty/ }).click();
    await page.getByLabel("Your app’s name").fill("Gorro");
    await page.getByLabel("The word people type after the slash").fill(word);
    await page.getByLabel("What it does, in one line").fill("Savings, loans and Ajo");
    await look(page, `begin-${at}`);
    await page.getByRole("button", { name: "Make the app" }).click();
    await page.getByRole("button", { name: "Add a command" }).click();
    const sheet = page.getByRole("dialog");
    await sheet.getByLabel("What people see").fill("Save money");
    await expect(sheet.getByLabel("The word they can type")).toHaveValue("save-money");
    await sheet.getByLabel("What it does, in one line").fill("Put money in savings");
    await sheet.getByRole("button", { name: "Add a question" }).click();
    // Never a secret: the server says so, in a sentence, beside the command.
    await sheet.getByLabel("Question 1", { exact: true }).fill("Your PIN");
    await look(page, `command-${at}`);
    await sheet.getByRole("button", { name: "Save", exact: true }).click();
    const row = page.getByTestId("app-command");
    await expect(row).toContainText("To put right");
    await expect(row).toContainText("cannot ask for a PIN");
    await row.getByRole("button").click();
    await page.getByRole("dialog").getByLabel("Question 1", { exact: true }).fill("How much");
    await page.getByRole("dialog").getByLabel("What kind of answer 1 is").selectOption("An amount of money");
    await page.getByRole("dialog").getByRole("button", { name: "Save", exact: true }).click();
    await expect(row).toContainText("Asks yes");
    // The server keeps that it is money, and the sheet says so again.
    const made = (await (await page.request.get("/v1/app")).json()) as { document: { commands: { input?: { properties: Record<string, unknown> } }[] } };
    expect(Object.values(made.document.commands[0]?.input?.properties ?? {})).toEqual([{ type: "number", title: "How much", "x-form": { unit: "naira" } }]);
    await row.getByRole("button").click();
    await expect(page.getByRole("dialog").getByLabel("What kind of answer 1 is")).toHaveValue("money");
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
    // The address must be on a website it proved.
    await page.getByRole("navigation", { name: "Your app" }).getByRole("link", { name: /^Connection/ }).click();
    await page.getByLabel("Your system’s address").fill("https://api.gorro.example/taskiem");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText(/Prove that api.gorro.example is yours first/)).toBeVisible();
    await look(page, `connection-new-${at}`);
    await page.getByLabel("Our system asks for a PIN of our own").check();
    await page.getByLabel("Why you ask for it").fill("To take money out");
    const pair = generateKeyPairSync("ec", { namedCurve: "P-256" });
    await page.getByLabel("Your public key").fill(pair.privateKey.export({ format: "pem", type: "pkcs8" }).toString());
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText(/That is the private half/)).toBeVisible();
    await page.getByLabel("Your public key").fill(pair.publicKey.export({ format: "pem", type: "spki" }).toString());
    const saved = page.waitForResponse((x) => x.url().endsWith("/v1/app") && x.request().method() === "PUT");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    expect((await saved).status()).toBe(200);
    // Drawn again with what was saved, so looked for until it stays.
    await expect(() => page.getByTestId("app-own-pin").scrollIntoViewIfNeeded({ timeout: 2000 })).toPass();
    await look(page, `own-pin-${at}`);

    // Live, with what its system answers given here.
    let now = live();
    await page.route("**/v1/app", (q) => {
      if (q.request().method() === "PUT") {
        const body = q.request().postDataJSON() as { document: typeof DOC; rev: number };
        expect(body.rev).toBe(now.rev);
        now = live({ rev: now.rev + 1, document: body.document, changed: true });
      }
      return q.fulfill(json(now));
    });
    const tries: Record<string, unknown>[] = [];
    await page.route("**/v1/app/try", (q) => {
      const b = q.request().postDataJSON() as { command: string; preview: boolean };
      tries.push(b);
      const answer = b.command === "balance" ? { ...HOME, buttons: [{ label: "Save", command: "save", input: { amount: 5000 } }] } : b.preview ? { type: "card", title: "Save ₦5,000", pairs: [{ label: "New balance", value: "₦125,000" }] } : { type: "text", text: "₦5,000 saved." };
      return q.fulfill(json({ request: "req_1", address: "https://test.gorro.example/taskiem", sent: { command: b.command, customer: { id: "cus_test" } }, status: 200, took_ms: 412, got: JSON.stringify({ answer }), answer }));
    });
    const asked = [
      { id: "a1", request: "req_a1", kind: "command", command: "balance", customer: "cus_8f2k", state: "done", took_ms: 412, created_at: "2026-12-29T09:02:00Z" },
      { id: "a2", request: "req_a2", kind: "command", command: "save", customer: "cus_8f2k", state: "trouble", trouble: "slow", why: "Your system took longer than 8 seconds.", took_ms: 8000, created_at: "2026-12-29T09:00:00Z" },
    ];
    await page.route("**/v1/app/requests?*", (q) => q.fulfill(json({ requests: q.request().url().includes("troubles=1") ? [asked[1]] : asked, more: false, day: { asked: 1204, troubles: 3, p95_ms: 412 } })));
    await page.route("**/v1/app/requests", (q) => q.fulfill(json({ requests: asked, more: false, day: { asked: 1204, troubles: 3, p95_ms: 412 } })));
    await page.route("**/v1/app/requests/a2", (q) => q.fulfill(json({ ...asked[1], kept: true, input: { amount: 5000 } })));
    await page.route("**/v1/app/people", (q) =>
      q.fulfill(json({ added: 1204, removed: 31, months: [{ month: "2026-12", used: 860 }, { month: "2026-11", used: 512 }], people: [{ customer: "cus_8f2k6m1q", added_at: "2026-12-01T09:00:00Z", last_used_at: "2026-12-29T09:02:00Z" }] })),
    );
    await page.goto("/app");
    await expect(page.getByTestId("app-command")).toHaveCount(4);
    await expect(page.getByText("Connected to api.gorro.example.")).toBeVisible();
    await page.getByTestId("app-try").click();
    await expect(page.getByTestId("app-tried")).toContainText("₦120,000");
    await look(page, `commands-${at}`);
    // A button in the preview asks again, and what does something shows a yes first.
    await page.getByTestId("app-tried").getByRole("button", { name: "Save" }).click();
    await expect(page.getByTestId("app-tried")).toContainText("Save ₦5,000");
    await page.getByTestId("app-tried").getByRole("button", { name: "Yes" }).click();
    await expect(page.getByTestId("app-tried")).toContainText("₦5,000 saved.");
    expect(tries).toEqual([
      { command: "balance", input: {}, preview: false },
      { command: "save", input: { amount: 5000 }, preview: true },
      { command: "save", input: { amount: 5000 }, preview: false },
    ]);
    const nav = page.getByRole("navigation", { name: "Your app" });
    const GROUPS: [string, string[]][] = [
      ["Build", ["Commands", "Home card", "Connection"]],
      ["About it", []],
      ["Share", ["Link and QR code", "In Discover"]],
      ["Use", ["People", "Payments", "Repeated payments", "Activity"]],
      ["Versions", []],
    ];
    const tab = async (name: string) => {
      const group = GROUPS.find(([g, under]) => g === name || under.includes(name)) ?? ["", []];
      await nav.getByRole("link", { name: group[0], exact: true }).click();
      if (name !== group[0]) await nav.getByRole("link", { name, exact: true }).click();
      await expect(nav.getByRole("link", { name, exact: true })).toHaveAttribute("aria-current", "page");
    };
    await tab("Home card");
    await look(page, `home-${at}`);
    await tab("Connection");
    await expect(page.getByLabel("Your system answers")).toBeVisible();
    await look(page, `connection-${at}`);
    // A new key is shown once: it stays over a save and other tabs, until they say they have it.
    await page.route("**/v1/app/connection", (q) => q.fulfill(json({ ...now, key: "tak_shown_once" })));
    await page.getByTestId("app-new-key").click();
    await expect(page.getByTestId("app-key")).toHaveText("tak_shown_once");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Saved", { exact: true }).first()).toBeVisible();
    await tab("Home card");
    await tab("Connection");
    await expect(page.getByTestId("app-key")).toHaveText("tak_shown_once");
    await page.getByRole("button", { name: "I have kept it" }).click();
    await expect(page.getByTestId("app-key")).toHaveCount(0);
    await tab("About it");
    await page.getByRole("radio", { name: "teal" }).check({ force: true });
    await look(page, `trust-${at}`);
    // What is not saved is not published, nor lost by looking at another tab.
    await page.getByTestId("app-publish").click();
    await expect(page.getByText("Save what you changed first, or it is left out.")).toBeVisible();
    page.once("dialog", (d) => void d.dismiss());
    await nav.getByRole("link", { name: "Use" }).click();
    await expect(page.getByRole("radio", { name: "teal" })).toBeChecked();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("You changed your app since you published it.")).toBeVisible();
    // Publishing says what does not work yet.
    await page.route("**/v1/app/check", (q) =>
      q.fulfill(json({ ok: false, problems: [], tried: [{ what: "Balance", ok: true, took_ms: 300 }, { what: "A customer it does not know", ok: true, got: "Sorry: We found no account for you." }, { what: "A wrong signature is refused", ok: false, problem: "Your system answered a request that was not signed by us." }] })),
    );
    await page.getByTestId("app-publish").click();
    await expect(page.getByRole("dialog")).toContainText("A wrong signature is refused");
    await expect(page.getByRole("dialog").getByRole("listitem").filter({ hasText: "A customer it does not know" })).toContainText("What came back: Sorry: We found no account for you.");
    await look(page, `tried-${at}`);
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).click();
    await tab("People");
    await expect(page.getByText("1,204", { exact: true })).toBeVisible();
    await look(page, `people-${at}`);
    await tab("Activity");
    await page.getByLabel("Only what went wrong").check();
    await expect(page.getByTestId("app-request")).toHaveCount(1);
    await page.getByTestId("app-request").getByRole("button").click();
    await expect(page.getByText("Your system took longer than 8 seconds.")).toBeVisible();
    await look(page, `activity-${at}`);
    // All five are in sight, and every one of its places is under them.
    await nav.scrollIntoViewIfNeeded();
    for (const [g, under] of GROUPS) {
      await expect(nav.getByRole("link", { name: g, exact: true })).toBeInViewport({ ratio: 1 });
      for (const name of under.length ? under : [g]) await tab(name);
      await expect(nav.getByRole("link")).toHaveCount(5 + under.length);
    }
    await page.close();
  });
}

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const) {
  const at = viewport.width;
  test(`a company writes its app from a sentence, gives a version to some, and goes back, on ${size}`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const starts = (await (await page.request.get("/v1/app/starts")).json()) as { starts: Record<string, unknown>[] };
    const { about, system, commands, tables, asks } = starts.starts[0] as Record<string, unknown>;
    await page.route("**/v1/app/starts", (q) => q.fulfill(json({ ...starts, describe: true })));
    await page.route("**/v1/app/builds", (q) => q.fulfill(json({ id: "b1", status: "running" }, 202)));
    await page.route("**/v1/app/builds/b1", (q) => q.fulfill(json({ id: "b1", status: "proposed", goal: "g", created_at: "2026-12-29T09:00:00Z", summary: "People book a time and cancel it.", problems: [], makes: { about, system, commands, tables, asks } })));
    let now: Record<string, unknown> = { status: "none", rev: 0, document: null, problems: [], tools: [], hosts: [] };
    await page.route("**/v1/app", (q) => q.fulfill(json(now)));
    let sent: Record<string, unknown> = {};
    await page.route("**/v1/app/start", (q) => {
      sent = q.request().postDataJSON() as Record<string, unknown>;
      now = live();
      return q.fulfill(json({ tables: [], tools: [], app: now }, 201));
    });
    await page.goto("/app");
    await page.getByLabel("Say what it should do").fill("People book a time at my salon");
    await page.getByRole("button", { name: "Write it for me" }).click();
    const make = page.getByTestId("app-make");
    await expect(make).toContainText("Asks yes");
    await look(page, `described-${at}`);
    await make.getByLabel("What people can book").fill("Braids\n\n Wash and set ");
    await make.getByLabel("Your app’s name").fill("Ada Salon");
    await make.getByRole("button", { name: "Make the app" }).click();
    await expect(page.getByTestId("app-command")).toHaveCount(4);
    expect(sent).toMatchObject({ build: "b1", handle: "adasalon", name: "Ada Salon", who: "tables" });
    expect(Object.values(sent.choices as object)[0]).toEqual(["Braids", "Wash and set"]);

    // A version to some people first.
    const line = (version: number, state: string, changed: string[], more = {}) => ({ version, state, changed, by: "Tunde Bello", published_at: "2026-12-02T09:00:00Z", ...more });
    let versions: Record<string, unknown> = {
      versions: [line(3, "live", ["A new command: cluster"], { live_at: "2026-12-12T09:00:00Z" }), line(2, "past", ["The home card changed"], { live_at: "2026-12-02T09:00:00Z", over_at: "2026-12-12T09:00:00Z", back: true }), line(1, "past", ["Its address changed"], { live_at: "2026-11-01T09:00:00Z", over_at: "2026-12-02T09:00:00Z", back_why: "Older address" })],
    };
    await page.route("**/v1/app/versions", (q) => q.fulfill(json(versions)));
    await page.route("**/v1/app/check", (q) => q.fulfill(json({ ok: true, problems: [], tried: [] })));
    now = live({ changed: true });
    await page.goto("/app?tab=versions");
    await expect(page.getByTestId("app-version")).toHaveCount(3);
    const posts: unknown[] = [];
    await page.route("**/v1/app/publish", (q) => {
      posts.push(q.request().postDataJSON());
      now = live({ some: { version: 4, state: "some", published_at: "2026-12-30T09:00:00Z" }, some_to: "some" });
      versions = { ...versions, some: { version: 4, live: 3, to: "some", since: "2026-12-30T09:00:00Z", people: 124, of: 1240, asked: 412, missed: 6, live_asked: 3906, live_missed: 11 } };
      return q.fulfill(json(now));
    });
    await page.getByTestId("app-publish").click();
    await page.getByRole("dialog").getByRole("radio", { name: /Some people first/ }).check();
    await look(page, `publish-to-${at}`);
    await page.getByRole("button", { name: "Publish to 1 in 10" }).click();
    await expect(page.getByTestId("app-some")).toContainText("124 of 1,240 people have it");
    await look(page, `versions-${at}`);
    for (const path of ["rollout", "back", "closing"])
      await page.route(`**/v1/app/${path}`, (q) => {
        posts.push(q.request().postDataJSON());
        return q.fulfill(json(now));
      });
    await page.getByRole("button", { name: "Give it to half" }).click();
    await expect(page.getByText("Half of them have it")).toBeVisible();
    await page.getByRole("button", { name: /Go back to this/ }).click();
    await page.getByRole("button", { name: "Go back to it" }).click();
    await expect(page.getByText("Version 2 answers again")).toBeVisible();
    now = live({ closes_on: "2027-01-31" });
    await page.getByLabel("Its last day").fill("2027-01-31");
    await page.getByRole("button", { name: "Tell people and set the day" }).click();
    await expect(page.getByText("Your app closes at the end of 31 Jan 2027.")).toBeVisible();
    expect(posts).toEqual([{ to: "some", rev: 7 }, { to: "half", version: 4 }, { version: 2 }, { on: "2027-01-31" }]);

    // Another address for a live app: whom it is for, then who they are, one
    // sheet at a time.
    now = live({ changed: true });
    const proofs: Record<string, unknown>[] = [];
    await page.unroute("**/v1/app/publish");
    await page.route("**/v1/app/publish", (q) => {
      const body = q.request().postDataJSON() as Record<string, unknown>;
      proofs.push(body);
      return body.totp ? q.fulfill(json(live())) : q.fulfill(json({ error: "Confirm it is you.", code: "step_up", step_up: "required", methods: ["totp"], operation: "app.move" }, 403));
    });
    await page.goto("/app");
    await page.getByTestId("app-publish").click();
    await page.getByRole("button", { name: /^Publish to/ }).click();
    await expect(page.getByRole("dialog")).toHaveCount(1);
    await expect(page.getByRole("dialog")).toContainText("Confirm it is you");
    await page.getByRole("dialog").getByRole("textbox").fill("123456");
    await page.getByRole("dialog").getByRole("button", { name: /Confirm/ }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    expect(proofs.at(-1)).toMatchObject({ to: "everyone", totp: "123456" });
    await page.close();
  });
}

const PERSON = {
  tenant_id: null,
  personal: true,
  roles: [],
  permissions: [],
  auth_method: "phone",
  user: { id: "0192e2e0-0000-7000-8000-00000000d001", email: "p@phone.taskiem.invalid", email_placeholder: true, name: "Tunde Bello", phone: "+2348031234567" },
  businesses: [],
};

test("a person finds an app, adds it, says yes once, and looks at Your apps", async ({ page }) => {
  test.setTimeout(150_000);
  await page.setViewportSize({ width: 360, height: 800 });
  const gorro = (added: boolean) => ({
    handle: "gorro",
    name: "Gorro",
    about: "Save, borrow and ajo",
    colour: "purple",
    company: "Gorro Technologies Ltd",
    checked_at: "2026-12-20T09:00:00Z",
    status: "live",
    commands: [
      { name: "balance", title: "Balance", about: "What you have saved" },
      { name: "save", title: "Save money", about: "Add to your savings" },
    ],
    asks: ["name", "phone"],
    sees: added ? ["name", "phone"] : [],
    added,
    reminders: true,
    help: { phone: "+2348031234567", hours: "Mon to Fri, 9 to 5" },
  });
  let added = false;
  type M = { id: string; channel: string; inbound: boolean; kind: string; text: string; created_at: string };
  const rows: M[] = [];
  const say = (kind: string, text: unknown, inbound = false) => {
    const m = { id: `m${rows.length + 1}`, channel: "web", inbound, kind, text: typeof text === "string" ? text : JSON.stringify(text), created_at: new Date(Date.now() - 60_000 + rows.length * 1000).toISOString() };
    rows.push(m);
    return m;
  };
  const card = (view: string, more: Record<string, unknown> = {}) => ({ v: 1, view, handle: "gorro", name: "Gorro", colour: "purple", ...more });
  const home = card("answer", { answer: { ...HOME, buttons: [...["Save", "Withdraw", "Ajo"].map(button), { label: "Call us", call: "+2348031234567" }] } });
  const ask = card("confirm", { command: "save", title: "Save money", request: "r1", state: "asking", pairs: [{ label: "How much", value: "₦5,000" }] });
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r: Route) => {
    if (r.request().method() === "GET") return r.fulfill(json({ messages: rows }));
    const { text } = r.request().postDataJSON() as { text: string };
    const from = rows.length;
    say("text", text, true);
    if (text === "/gorro balance") say("app", card("answer", { command: "balance", title: "Balance", reads: true, at: new Date(Date.now() - 2 * 3_600_000).toISOString(), answer: { type: "card", title: "₦120,000", state: { text: "On track", tone: "good" }, sub: "Saved so far", pairs: [{ label: "Rent", value: "₦80,000" }, { label: "Everyday", value: "₦40,000" }], buttons: ["Save", "Statement"].map(button) } }));
    if (text === "/gorro save") say("app", ask);
    return r.fulfill(json({ messages: rows.slice(from) }));
  });
  await page.route("**/v1/me/apps", (r) => {
    if (r.request().method() === "GET") return r.fulfill(json({ apps: added ? [gorro(true)] : [] }));
    expect(r.request().postDataJSON()).toEqual({ handle: "gorro", sees: ["name", "phone"], reminders: true });
    added = true;
    return r.fulfill(json({ messages: [say("app", home)] }));
  });
  await page.route("**/v1/me/apps/find?*", (r) => (r.request().url().endsWith("handle=gorro") ? r.fulfill(json({ app: gorro(added) })) : r.fulfill(json({ error: "No app answers to that." }, 404))));
  let sees = ["name", "phone"];
  await page.route("**/v1/me/apps/gorro", (r) => {
    if (r.request().method() === "PATCH") sees = (r.request().postDataJSON() as { sees: string[] }).sees;
    return r.fulfill(json({ app: { ...gorro(added), sees } }));
  });
  await page.route("**/v1/me/apps/gorro/sent", (r) =>
    r.fulfill(
      json({
        customer: { id: "cus_8f2", name: "Tunde Bello", phone: "+2348031234567", wallet_account: { number: "9012345678", bank: "Moniepoint", name: "TUNDE BELLO" } },
        sent: [{ id: "req_2", command: "save", title: "Save money", state: "done", at: "2026-12-29T12:10:00Z", values: [{ label: "How much", value: "₦5,000" }] }],
      }),
    ),
  );
  let yeses = 0;
  await page.route("**/v1/me/app-requests/r1/confirm", (r) => {
    yeses++;
    const i = rows.findIndex((m) => m.text.includes('"asking"'));
    const m = rows[i];
    if (m) rows[i] = { ...m, text: JSON.stringify({ ...ask, state: "done" }) };
    return r.fulfill(json({ messages: [say("app", card("answer", { command: "save", title: "Save money", answer: { type: "text", text: "₦5,000 saved. You now have ₦125,000." } }))] }));
  });

  await page.goto("/you/taskiem");
  const box = page.getByLabel("Message to Taskiem");
  await box.pressSequentially("/gorr");
  await expect(page.getByText("Not added yet")).toHaveCount(0);
  await box.pressSequentially("o");
  await expect(page.getByText(/Not added yet/)).toBeVisible();
  await look(page, "you-found");
  await page.getByText(/Not added yet/).click();
  await expect(page.getByTestId("app-add")).toContainText("Your name and phone number");
  await look(page, "you-add");
  await page.getByTestId("app-add-go").click();
  await expect(page.getByTestId("app-card")).toContainText("₦120,000");
  // Its four in one row, each pressed; the one that calls is a link.
  const acts = page.getByTestId("app-card").locator(".ba-home > *");
  await expect(acts).toHaveCount(4);
  expect(new Set(await acts.evaluateAll((all) => all.map((x) => Math.round(x.getBoundingClientRect().top)))).size).toBe(1);
  await expect(page.getByTestId("app-card").getByRole("link", { name: "Call us" })).toHaveAttribute("href", "tel:+2348031234567");
  await box.fill("");
  await box.pressSequentially("/gorro ");
  await expect(page.getByText("What you have saved")).toBeVisible();
  await look(page, "you-commands");
  await page.getByText("What you have saved").click();
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("app-card")).toHaveCount(2);
  // Two hours old: when it is from, and asked again.
  let again = 0;
  await page.route("**/v1/me/apps/gorro/commands/balance", (r) => {
    again++;
    return r.fulfill(json({ messages: [] }));
  });
  await page.getByTestId("app-refresh").click();
  await expect.poll(() => again).toBe(1);
  await box.fill("/gorro save");
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("app-yes")).toBeVisible();
  await look(page, "you-cards");
  await page.getByTestId("app-yes").click();
  await expect(page.getByText("₦5,000 saved. You now have ₦125,000.")).toBeVisible();
  await expect(page.getByTestId("app-yes")).toHaveCount(0);
  expect(yeses).toBe(1);

  await page.goto("/you/apps");
  await expect(page.getByTestId("your-app")).toHaveCount(1);
  await look(page, "you-apps");
  await page.getByTestId("your-app").getByRole("link").click();
  await expect(page.getByText("Gorro Technologies Ltd")).toBeVisible();
  await look(page, "you-app");
  // One detail taken back: the other stays.
  await page.getByRole("switch", { name: "Gorro sees: Your phone number" }).click();
  await expect.poll(() => sees).toEqual(["name"]);
  await page.goto("/you/apps/gorro/sent");
  await expect(page.getByText("Save money")).toBeVisible();
  await expect(page.getByText("9012345678, Moniepoint, TUNDE BELLO")).toBeVisible();
  await look(page, "you-sent");
  // Its link: what it does when they have it, else its sheet.
  await page.goto("/a/gorro");
  await expect(page.getByText("What you have saved")).toBeVisible();
  added = false;
  await page.goto("/a/gorro");
  await expect(page.getByTestId("app-add")).toBeVisible();
});

test("a company asks, checks its own PIN, answers later, and takes an account in", async ({ page }) => {
  test.setTimeout(150_000);
  await page.setViewportSize({ width: 360, height: 800 });
  const jwk = generateKeyPairSync("ec", { namedCurve: "P-256" }).publicKey.export({ format: "jwk" });
  const app = { handle: "gorro", name: "Gorro", about: "Save", colour: "purple", company: "Gorro Technologies Ltd", checked_at: "2026-12-20T09:00:00Z", status: "live", commands: [{ name: "withdraw", title: "Withdraw" }], asks: [], sees: [], added: true, reminders: true, accounts: true, help: { phone: "+2348031234567" } };
  type M = { id: string; channel: string; inbound: boolean; kind: string; text: string; created_at: string };
  const rows: M[] = [];
  const say = (view: string, more: Record<string, unknown>) => {
    const m = { id: `m${rows.length + 1}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify({ v: 1, view, handle: "gorro", name: "Gorro", colour: "purple", ...more }), created_at: new Date(Date.now() - 60_000 + rows.length * 1000).toISOString() };
    rows.push(m);
    return m;
  };
  /** The server's word on where a card stands when the chat is read. */
  const settle = (view: string, state: string) => {
    for (const m of rows) {
      const c = JSON.parse(m.text) as { view: string; state?: string };
      if (c.view === view) m.text = JSON.stringify({ ...c, state });
    }
  };
  const of = { command: "withdraw", title: "Withdraw", request: "r1" };
  const pin = { for: "Withdraw ₦5,000", pairs: [{ label: "From", value: "Everyday, at Gorro" }], digits: 4, key: { kty: jwk.kty, crv: jwk.crv, x: jwk.x, y: jwk.y }, key_id: "k1", request: "req_1_3", forgot: { command: "withdraw" } };
  say("ask", { ...of, state: "needs", ask: { text: "Which savings?", name: "from", choices: [{ value: "sv_1", label: "Rent", sub: "₦40,000 · Locked until 1 June", note: "₦50 fee" }, { value: "sv_2", label: "Everyday", sub: "₦10,000 · Any time", note: "Free" }] } });
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: rows })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [app] })));
  await page.route("**/v1/me/apps/gorro", (r) => r.fulfill(json({ app })));
  const sent: string[] = [];
  let pins = 0;
  await page.route("**/v1/me/app-requests/r1/*", (r) => {
    const what = r.request().url().split("/").pop() ?? "";
    const body = (r.request().postDataJSON() ?? {}) as Record<string, string>;
    sent.push(`${what} ${what === "pin" ? "" : Object.values(body).join()}`.trim());
    if (what === "answer") {
      settle("ask", "answered");
      return r.fulfill(json({ messages: [say("confirm", { ...of, state: "asking", pairs: [{ label: "How much", value: "₦5,000" }, { label: "Which savings?", value: "Everyday" }] })] }));
    }
    if (what === "confirm") {
      settle("confirm", "working");
      return r.fulfill(json({ messages: [say("pin", { ...of, state: "needs", pin })] }));
    }
    if (what === "pin") {
      // Only the PIN goes, sealed for the company (random letters could hold any four figures by chance).
      expect(Object.keys(body)).toEqual(["pin"]);
      expect(body.pin).toMatch(/^[\w-]+\.\.[\w-]{16}\.[\w-]+\.[\w-]{22}$/);
      settle("pin", "answered");
      if (pins++ === 0) return r.fulfill(json({ messages: [say("pin", { ...of, state: "needs", pin: { ...pin, request: "req_1_4", wrong: true, tries_left: 2 } })] }));
      return r.fulfill(json({ messages: [say("waiting", { ...of, state: "waiting", until: new Date(Date.now() + 1_200_000).toISOString(), note: "Sending it to your bank. You can leave this chat.", stop: "Stop it" })] }));
    }
    settle("waiting", "cancelled");
    return r.fulfill({ status: 204 });
  });
  await page.goto("/you/taskiem");
  await expect(page.getByTestId("app-choice")).toHaveCount(2);
  await look(page, "turn-ask");
  await page.getByTestId("app-choice").nth(1).click();
  await expect(page.getByTestId("app-choice")).toHaveCount(0);
  await page.getByTestId("app-yes").click();
  const sheet = page.getByRole("dialog");
  await expect(sheet).toContainText("Not your Taskiem PIN");
  await look(page, "turn-pin");
  await sheet.getByLabel("Your Gorro PIN").fill("4821");
  await sheet.getByRole("button", { name: "Go on" }).click();
  await expect(sheet).toContainText("Gorro says that is not it. 2 tries left.");
  await expect(sheet.getByLabel("Your Gorro PIN")).toHaveValue("");
  await look(page, "turn-pin-wrong");
  await sheet.getByLabel("Your Gorro PIN").fill("4821");
  await sheet.getByRole("button", { name: "Go on" }).click();
  await expect(sheet).toHaveCount(0);
  await expect(page.getByText("Sending it to your bank. You can leave this chat.")).toBeVisible();
  // Each step that is over is a thin line, not a card.
  await expect(page.locator(".ba-past")).toHaveText([/Gorro · Which savings\? (Everyday|Answered)/, "Gorro · You entered your PIN", "Gorro · You tried your PIN again"]);
  await look(page, "turn-wait");
  await page.getByTestId("app-stop").click();
  await expect(page.getByText("You stopped this")).toBeVisible();
  expect(sent).toEqual(["answer sv_2", "confirm", "pin", "pin", "cancel"]);

  // The account they have there, from its page.
  await page.route("**/v1/me/apps/gorro/link", (r) => r.fulfill(json({ messages: [say("code", { title: "Your account", request: "l1", state: "needs", code: { sent_to: "t•••@gmail.com", digits: 6, pairs: [{ label: "Account", value: "GR••• 4471" }, { label: "Name", value: "Tunde B." }] } })] })));
  await page.route("**/v1/me/app-requests/l1/code", (r) => {
    expect(r.request().postDataJSON()).toEqual({ code: "491735" });
    Object.assign(app, { linked_at: "2026-12-30T10:00:00Z" });
    return r.fulfill(json({ messages: [say("answer", { title: "Your account", answer: { type: "text", text: "Your Gorro account is here." } })] }));
  });
  await page.goto("/you/apps/gorro");
  await page.getByTestId("app-account").getByRole("button", { name: "Bring it" }).click();
  await expect(sheet).toContainText("t•••@gmail.com");
  await look(page, "turn-code");
  await sheet.getByLabel("The code").fill("491735");
  await sheet.getByRole("button", { name: "Bring it here" }).click();
  await expect(page.getByText("Your Gorro account is here.")).toBeVisible();
  await expect(page.getByTestId("app-account")).toContainText("Brought in");
  await look(page, "turn-account");
});

test("Taskiem's people look at an app that waits", async ({ page }) => {
  await page.route("**/v1/ops/me", (r) =>
    r.fulfill(
      json({
        operator: { id: "o1", email: "mod@taskiem.test", name: "Musa", auth_method: "passkey", expires_at: new Date(Date.now() + 3_600_000).toISOString(), roles: ["moderator"] },
        reviewer: false,
        can: ["home", "trust", "business.view"],
        alone: false,
        lock_minutes: 15,
      }),
    ),
  );
  await page.route("**/v1/ops/apps**", (r) =>
    r.fulfill(
      json({
        apps: [
          {
            tenant: "0192e2e0-0000-7000-8000-00000000e001",
            business: "Gorro",
            status: "draft",
            version: 1,
            state: "waiting",
            why: ["first", "protected"],
            tried: [{ what: "Balance", ok: true }],
            document: DOC,
            hosts: ["gorro.example"],
            published_by: "ada@gorro.example",
            published_at: "2026-12-29T09:00:00Z",
          },
        ],
      }),
    ),
  );
  await page.goto("/ops/apps");
  await expect(page.getByTestId("ops-app")).toContainText("its word looks like a well-known name");
  await expect(page.getByRole("button", { name: "Approve with passkey" })).toBeDisabled();
  await look(page, "ops-apps");
});

test("a message a company starts: its buttons, its yes, and muted", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const app = { handle: "gorro", name: "Gorro", about: "Save", colour: "purple", company: "Gorro Technologies Ltd", checked_at: "2026-12-20T09:00:00Z", status: "live", commands: [], asks: [], sees: [], added: true, reminders: true, offers: false, help: {} };
  const row = (id: string, c: Record<string, unknown>) => ({ id, channel: "web", inbound: false, kind: "app", text: JSON.stringify({ v: 1, view: "told", handle: "gorro", name: "Gorro", colour: "purple", at: new Date().toISOString(), ...c }), created_at: new Date().toISOString() });
  const ask = { request: "t2", state: "asking", until: new Date(Date.now() + 86_400_000).toISOString(), tell: { kind: "ask", yes: "Agree", no: "Not now" } as Record<string, unknown>, answer: { type: "card", title: "Send ₦80,000 to Musa Ibrahim", sub: "From Bodija Traders. 1 of 3 has agreed." } };
  const due = { request: "t1", tell: { kind: "due" }, answer: { type: "card", title: "₦21,000", sub: "Your last loan repayment, Friday 8 January", state: { text: "Due tomorrow", tone: "bad" }, buttons: [{ label: "I can’t pay it all", token: "t1.0" }, { label: "Repay", token: "t1.1" }] } };
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: [row("m1", due), row("m2", ask)] })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [app] })));
  const patched: unknown[] = [];
  await page.route("**/v1/me/apps/gorro", (r) => {
    if (r.request().method() === "PATCH") {
      patched.push(r.request().postDataJSON());
      Object.assign(app, r.request().postDataJSON());
    }
    return r.fulfill(json({ app }));
  });
  await page.route("**/v1/me/app-requests/t2/say", (r) => {
    expect(r.request().postDataJSON()).toEqual({ yes: true });
    ask.state = "done";
    ask.tell.said = true;
    return r.fulfill(json({ messages: [row("m3", { view: "answer", request: "t2", answer: { type: "text", text: "Thank you. 2 of 3 have agreed." } })] }));
  });
  await page.goto("/you/taskiem");
  await expect(page.getByText("Due tomorrow")).toBeVisible();
  await expect(page.getByText("Reminder", { exact: true })).toBeVisible();
  await look(page, "told");
  await page.getByTestId("app-say-yes").click();
  await expect(page.getByText("2 of 3 have agreed")).toBeVisible();
  await expect(page.getByText("You said Agree")).toBeVisible();
  await page.getByTestId("app-mute").first().click();
  await expect(page.getByText("Gorro is muted")).toBeVisible();
  await page.goto("/you/apps/gorro");
  await expect(page.getByText("Muted: Gorro cannot write to you")).toBeVisible();
  await expect(page.getByTestId("app-offers")).toHaveCount(0);
  await page.getByRole("switch", { name: "Messages from Gorro" }).click();
  await page.getByRole("switch", { name: "Offers from Gorro" }).click();
  await expect(page.getByRole("switch", { name: "Offers from Gorro" })).toBeChecked();
  expect(patched).toEqual([{ reminders: false }, { reminders: true }, { offers: true }]);
});

test("a form whose choices come from the company, terms, and a card shared in a chat", async ({ page }) => {
  test.setTimeout(150_000);
  await page.setViewportSize({ width: 360, height: 800 });
  const app = { handle: "gorro", name: "Gorro", about: "Save", colour: "purple", company: "Gorro Technologies Ltd", checked_at: "2026-12-20T09:00:00Z", status: "live", commands: [{ name: "visit", title: "Book a visit" }], asks: ["name"], sees: [], added: false, reminders: true, help: { phone: "+2348031234567" } };
  type M = { id: string; channel: string; inbound: boolean; kind: string; text: string; created_at: string };
  const rows: M[] = [];
  const say = (view: string, more: Record<string, unknown>) => {
    const m = { id: `m${rows.length + 1}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify({ v: 1, view, handle: "gorro", name: "Gorro", colour: "purple", at: new Date().toISOString(), ...more }), created_at: new Date(Date.now() - 60_000 + rows.length * 1000).toISOString() };
    rows.push(m);
    return m;
  };
  const share = { title: "₦10,000 a week", sub: "An Ajo with Gorro", pairs: [{ label: "Each turn gets", value: "₦80,000" }, { label: "Order", value: "By draw" }], progress: { value: "6", target: "8 have agreed", percent: 75 }, buttons: [{ label: "Read the rules", link: "https://gorro.example/ajo" }, { label: "Join", command: "join" }] };
  const terms = { type: "terms", title: "Your offer", sub: "From Gorro Technologies Ltd", terms: { get: { label: "You receive", value: "₦60,000" }, give: { label: "You repay", value: "₦63,000" }, document: { label: "The whole agreement", link: "https://gorro.example/terms" } }, pairs: [{ label: "Interest", value: "₦3,000" }, { label: "Fees", value: "None" }, { label: "In a year, that is", value: "60%" }, { label: "Due", value: "8 January 2027" }, { label: "If you pay late", value: "₦200 a day, ₦3,000 at most" }] };
  const names = ["Bola Ige", "Ngozi Ade", "Tunde Adeyemi", "Kemi Obi", "Fatima Musa", "Sade Umar", "Chika Eze", "Hauwa Ali"];
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: rows })));
  await page.route("**/v1/me/apps", (r) => {
    if (r.request().method() === "POST") app.added = true;
    return r.fulfill(json(r.request().method() === "POST" ? { messages: [] } : { apps: [app] }));
  });

  // A list that depends on the day, and none on a Sunday.
  say("form", { command: "visit", title: "Book a visit", form: { type: "object", required: ["day", "time"], properties: { day: { type: "string", title: "Day", enum: ["Monday", "Sunday"] }, time: { type: "string", title: "Time", choices: "times", choices_after: ["day"] } } } });
  let fails = true;
  await page.route("**/v1/me/apps/gorro/commands/visit/choices/time", (r) => {
    if (fails) {
      fails = false;
      return r.fulfill(json({ error: "Gorro is not answering now. Try again." }, 503));
    }
    const { input } = r.request().postDataJSON() as { input: { day: string } };
    return r.fulfill(json(input.day === "Sunday" ? { choices: [], empty: "We are closed on Sundays." } : { choices: [{ value: "t9", label: "9 in the morning", sub: "With Ada", note: "Free" }, { value: "t2", label: "2 in the afternoon", note: "₦500" }] }));
  });
  let asked: unknown;
  await page.route("**/v1/me/apps/gorro/commands/visit", (r) => {
    asked = r.request().postDataJSON();
    return r.fulfill(json({ messages: [say("confirm", { title: "Your offer", request: "r1", state: "asking", answer: terms })] }));
  });
  await page.goto("/you/taskiem");
  await page.getByTestId("app-fill").click();
  const sheet = page.getByRole("dialog");
  await expect(sheet).toContainText("Fill in “Day” first.");
  const day = sheet.getByLabel(/^Day/);
  await day.selectOption({ label: "Monday" });
  await expect(sheet).toContainText("Gorro is not answering now.");
  await sheet.getByRole("button", { name: "Try again" }).click();
  await sheet.getByLabel(/2 in the afternoon/).check();
  await look(page, "more-choices");
  await day.selectOption({ label: "Sunday" });
  await expect(sheet).toContainText("We are closed on Sundays.");
  await expect(sheet.getByRole("button", { name: "Go on" })).toBeDisabled();
  await day.selectOption({ label: "Monday" });
  await sheet.getByLabel(/2 in the afternoon/).check();
  await sheet.getByRole("button", { name: "Go on" }).click();
  await expect(sheet).toHaveCount(0);
  expect(asked).toEqual({ input: { day: "Monday", time: "t2" }, form: true, labels: { time: "2 in the afternoon" } });
  await expect(page.getByTestId("app-yes")).toContainText("Agree");
  await look(page, "more-terms");

  // People, and their card shared with a group.
  rows.length = 0;
  say("answer", { title: "Ajo", answer: { type: "people", title: "Market women", sub: "₦10,000 a week · 8 people", state: { text: "Round 3 of 8", tone: "good" }, people: names.map((name, i) => ({ name, state: i % 3 === 0 ? "waiting" : "done", turn: i === 0 })), pairs: [{ label: "This week", value: "Bola Ige gets ₦80,000" }], buttons: [{ label: "Share it", token: "q1.0", share }] } });
  say("answer", { title: "Cluster", answer: { type: "people", title: "₦150,000", people: [{ name: "Fatima Musa", sub: "Agreed, 09:40", state: "done" }, { name: "You", sub: "Waiting", state: "waiting", turn: true }, { name: "Sam Udo", sub: "Said no", state: "no" }] } });
  say("answer", { title: "Rent", answer: { type: "progress", title: "Rent", progress: { value: "₦35,000", target: "₦100,000", percent: 35 } } });
  const G = "0197aaaa-0000-7000-8000-000000000001";
  const group = { id: G, name: "Market women", can_post: true, members: 8, unread: 0, member_count: 8 };
  await page.route(/\/v1\/me\/people(\?|$)/, (r) => r.fulfill(json({ chats: [] })));
  await page.route(/\/v1\/me\/groups(\?|$)/, (r) => r.fulfill(json({ groups: [group] })));
  let shared: { card?: unknown } = {};
  await page.route(`**/v1/me/groups/${G}/messages`, (r) => {
    shared = r.request().postDataJSON() as typeof shared;
    return r.fulfill(json({ id: "x" }, 201));
  });
  await page.reload();
  await expect(page.getByText("Market women")).toBeVisible();
  await look(page, "more-people");
  await page.getByRole("button", { name: "Share it" }).click();
  await expect(sheet).toContainText("Gorro will not see your chats.");
  await sheet.getByLabel(/Market women/).check();
  await sheet.getByRole("button", { name: "Share", exact: true }).click();
  await expect(sheet).toHaveCount(0);
  expect(shared.card).toEqual({ type: "app", app: "q1.0" });

  // In a chat: Join adds the app first, then asks it as the one who pressed.
  const C = "0197aaaa-0000-7000-8000-000000000002";
  await page.route(`**/v1/me/people/${C}`, (r) => r.fulfill(json({ id: C, name: "Bola Ige", person_id: "p2", unread: 0 })));
  await page.route(new RegExp(`/v1/me/people/${C}/messages`), (r) => r.fulfill(json({ more: false, messages: [{ id: "c1", mine: false, kind: "card", body: "₦10,000 a week", status: "read", created_at: new Date().toISOString(), card: { type: "app", title: "₦10,000 a week", business: "Gorro", app: { handle: "gorro", name: "Gorro", colour: "purple", share } } }] })));
  const pressed: unknown[] = [];
  await page.route("**/v1/me/app-shares", (r) => {
    pressed.push(r.request().postDataJSON());
    return r.fulfill(json(app.added ? { messages: [say("confirm", { title: "Join Market women", request: "r2", state: "asking", answer: { ...terms, title: "Join Market women" } })] } : { add: app }));
  });
  await page.goto(`/you/people/${C}`);
  const card = page.getByTestId("people-card");
  await expect(card).toContainText("Gorro cannot read this chat");
  await look(page, "more-shared");
  await page.setViewportSize({ width: 1440, height: 900 });
  await look(page, "more-shared-wide");
  await page.setViewportSize({ width: 360, height: 800 });
  await card.getByRole("button", { name: "Join" }).click();
  await page.getByTestId("app-add-go").click();
  await page.waitForURL("**/you/taskiem");
  await expect(page.getByText("Join Market women").last()).toBeVisible();
  expect(pressed).toEqual([0, 1].map(() => ({ chat: C, message: "c1", button: 1 })));
});

test("a company asks to be paid: from the wallet, checked, then its word; by bank transfer; and the most in a day", async ({ page }) => {
  test.setTimeout(150_000);
  await page.setViewportSize({ width: 360, height: 800 });
  const app = { handle: "gorro", name: "Gorro", about: "Save", colour: "purple", company: "Gorro Savings Limited", checked_at: "2026-12-20T09:00:00Z", status: "live", commands: [], asks: [], sees: [], added: true, reminders: true, pays: true, day_limit_kobo: 5_000_000, help: { phone: "+2348031234567" } };
  const pay = { id: "ap1", amount_kobo: 500_000, for: "Rent savings", to: "Gorro Savings Limited", until: new Date(Date.now() + 1_200_000).toISOString(), from_wallet: true } as Record<string, unknown>;
  const card = { v: 1, view: "pay", handle: "gorro", name: "Gorro", colour: "purple", command: "save", title: "Save money", request: "r9", state: "asked", pay, help: app.help, answer: { type: "card", title: "₦5,000", sub: "Into Rent", pairs: [{ label: "Rent will hold", value: "₦45,000" }] } } as Record<string, unknown>;
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: true, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: [{ id: "m1", channel: "web", inbound: false, kind: "app", text: JSON.stringify(card), created_at: new Date().toISOString() }] })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [app] })));
  await page.route("**/v1/me/apps/gorro", (r) => {
    if (r.request().method() === "PATCH") Object.assign(app, r.request().postDataJSON());
    return r.fulfill(json({ app }));
  });
  const now = new Date().toISOString();
  const payment = { id: "pw1", status: "prepared", saved_id: null, personal: false, payee: "Gorro", bank_name: "Taskiem wallet", account: "••0042", account_name: "GORRO SAVINGS", amount_kobo: 500_000, purpose: "other", purpose_note: "Rent savings, Gorro", note: "", first_payment: false, changed_account: false, needs_ok: "", reason: null, fee_kobo: null, started_from: "card", prepared_by: "you", confirmed_by: null, created_at: now, confirmed_at: null, finished_at: null, again: false, route: "wallet", fee_quote_kobo: 0, balance_kobo: 4_250_000, pays: { kind: "app", title: "Rent savings, Gorro", reference: "sv_201", settled: false } };
  await page.route("**/v1/me/payments", (r) => {
    expect(r.request().postDataJSON()).toEqual({ app: { payment_id: "ap1" }, amount_kobo: 500_000, from: "card" });
    return r.fulfill(json({ payment }, 201));
  });
  await page.route("**/v1/me/payments/pw1/confirm", (r) => {
    const { pin } = r.request().postDataJSON() as { pin?: string };
    if (!pin) return r.fulfill(json({ error: "Confirm with your PIN.", code: "step_up", step_up: "required", methods: ["pin"], operation: "money.pay", target: "payment:pw1", pin_limit_kobo: 10_000_000 }, 403));
    Object.assign(card, { state: "checking", answer: undefined });
    Object.assign(pay, { paid_at: now, how: "wallet", payment: "pw1" });
    return r.fulfill(json({ payment: { ...payment, status: "paid", confirmed_at: now, finished_at: now, fee_kobo: 0 } }));
  });
  await page.route("**/v1/me/app-payments/ap1/transfer", (r) => r.fulfill(json({ account_number: "9900112233", bank_name: "Wema Bank", account_name: "Gorro Savings Limited", amount_kobo: 500_000, expires_at: null })));

  await page.goto("/you/taskiem");
  await expect(page.getByText("Gorro Savings Limited")).toBeVisible();
  await look(page, "pay-asked");
  await page.getByTestId("app-pay-bank").click();
  await expect(page.getByTestId("app-pay-account")).toContainText("9900112233");
  await look(page, "pay-bank");
  await page.getByTestId("wallet-pay").click();
  await expect(page.getByTestId("wallet-pay-to")).toContainText("Gorro Savings Limited");
  await look(page, "pay-sheet");
  await page.getByTestId("pay-confirm").click();
  await page.getByTestId("pay-pin").fill("4826");
  await page.getByTestId("pay-pin-confirm").click();
  await expect(page.getByTestId("pay-sent")).toBeVisible();
  await page.getByTestId("wallet-pay-done").click();
  await expect(page.getByText("We keep asking. You will not pay twice.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Call Gorro" })).toBeVisible();
  await look(page, "pay-checking");
  // The company answers: the card, read again by itself, is its word.
  Object.assign(card, { state: "paid", answer: { type: "progress", title: "₦5,000", sub: "Saved for Rent", state: { text: "Saved", tone: "good" }, progress: { value: "₦45,000", target: "₦100,000", percent: 45 }, buttons: [{ label: "See my savings", token: "r9.0" }] } });
  await expect(page.getByRole("button", { name: /See my savings/ })).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("link", { name: /Receipt/ })).toBeVisible();
  await look(page, "pay-paid");

  await page.goto("/you/apps/gorro");
  await expect(page.getByTestId("app-day-limit")).toContainText("₦50,000");
  await page.getByTestId("app-day-limit").getByRole("button").click();
  await page.getByLabel("How much, in naira").fill("20,000");
  await look(page, "pay-day");
  await page.getByTestId("app-day-save").click();
  await expect(page.getByTestId("app-day-limit")).toContainText("₦20,000");
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`an app whose system confirms nothing: why, until when, and asked again, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
    expect(up.status()).toBe(201);
    const now = new Date().toISOString();
    const one = (n: number, what: string, kobo: number) => ({ payment: `pay_${n}`, request: `req_${n}`, customer: "tc_1", ref: `sv_20${n}`, for: what, until: now, tries: 31 - n, why: "It answered 500", refunds: [], created_at: now, amount_kobo: kobo, state: "paid", paid_kobo: kobo, paid_at: now, how: "wallet" });
    let open = [one(1, "Rent savings", 500_000), one(2, "Ajo, January", 1_200_000), one(3, "Loan repayment", 2_100_000)];
    await page.route("**/v1/app", (r) => r.fulfill(json(live({ document: { ...DOC, pays: true }, ...(open.length ? { not_confirming: { since: now, unanswered: open.length, stops_at: "2027-01-08T09:00:00Z" } } : {}) }))));
    await page.route(/\/v1\/app\/payments\?/, (r) => r.fulfill(json({ more: false, unanswered: open.length, payments: open })));
    await page.route("**/v1/app/payments/ask", (r) => ((open = []), r.fulfill(json({ asked: 3 }))));
    await page.goto("/app?tab=payments");
    await expect(page.getByTestId("app-held")).toContainText("3 payments wait for it");
    await expect(page.getByTestId("app-held")).toContainText("If it confirms none by Friday 8 January, your app stops.");
    await expect(page.getByTestId("app-payment")).toHaveCount(3);
    await expect(page.getByTestId("app-slow")).toContainText("You can still pay.");
    await look(page, `maker-slow-${viewport.width}`);
    await page.getByTestId("app-ask-again").click();
    await expect(page.getByTestId("app-held")).toHaveCount(0);
    await expect(page.getByText("Your system confirmed them all.")).toBeVisible();
  });

test("a company slow to confirm payments, and one that was stopped for it, in the chat", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const help = { phone: "+2348031234567" };
  const base = { v: 1, handle: "gorro", name: "Gorro", colour: "purple", help };
  const slow = { ...base, view: "pay", command: "save", title: "Save money", request: "r9", state: "asked", slow: true, pay: { from_wallet: true, id: "ap1", amount_kobo: 500_000, for: "Rent savings", to: "Gorro Savings Limited", until: new Date(Date.now() + 1_200_000).toISOString() } };
  const home = { ...base, view: "answer", command: "balance", slow: true, answer: { type: "home", title: "", tiles: [{ label: "Savings", value: "₦45,000" }] } };
  const stopped = { ...base, view: "trouble", trouble: "unheard", pairs: [{ label: "Phone", value: "+2348031234567" }, { label: "Paid, not confirmed", value: "₦5,000" }] };
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: [slow, home, stopped].map((c, i) => ({ id: `m${i}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify(c), created_at: new Date().toISOString() })) })));
  await page.goto("/you/taskiem");
  await expect(page.getByTestId("app-slow")).toHaveCount(2);
  await expect(page.getByTestId("app-slow").first()).toContainText("You can still pay. It may take longer");
  await expect(page.getByRole("button", { name: /^Pay ₦5,000/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /^Not now/ })).toBeVisible();
  await expect(page.getByText("Gorro has not confirmed payments for a week, so we stopped its app.")).toBeVisible();
  await expect(page.getByRole("link", { name: "My receipts" })).toBeVisible();
  await look(page, "slow");
});

test("Payments in Your app: what came, and what its system has not answered", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
  expect(up.status()).toBe(201);
  const now = new Date().toISOString();
  const p = { request: "req_1", customer: "tc_1", until: now, tries: 0, refunds: [], created_at: now, amount_kobo: 500_000, state: "paid", paid_kobo: 500_000, paid_at: now, how: "wallet" };
  await page.route("**/v1/app", (r) => r.fulfill(json(live({ document: { ...DOC, pays: true } }))));
  await page.route(/\/v1\/app\/payments\?/, (r) =>
    r.fulfill(json({ more: false, unanswered: 1, payments: [
      { ...p, payment: "pay_2", ref: "sv_202", for: "Rent savings", tries: 4, why: "Your system took too long" },
      { ...p, payment: "pay_1", ref: "sv_201", for: "School fees", answered_at: now, how: "transfer", refunds: [{ ref: "rf_1", amount_kobo: 200_000, state: "short", reason: "company", created_at: now }] },
      { ...p, payment: "pay_0", ref: "sv_200", for: "Ajo", state: "declined", paid_kobo: undefined, paid_at: undefined, how: undefined },
    ] })),
  );
  await page.goto("/app?tab=payments");
  await expect(page.getByTestId("app-payment")).toHaveCount(3);
  await expect(page.getByTestId("app-unanswered")).toContainText("One payment was made");
  await look(page, "maker-payments");
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`the page for who connects its system, and an app kept in Git, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
    expect(up.status()).toBe(201);
    await page.route("**/v1/app", (r) => r.fulfill(json(live({ git: { path: "flows/app.json", repo: "gorro/flows" } }))));
    await page.goto("/app?tab=connection");
    await expect(page.getByText("Your app is kept in Git.")).toBeVisible();
    await expect(page.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
    await page.getByRole("link", { name: "How to connect your system" }).click();
    await expect(page.getByRole("note")).toContainText("never input, to decide whose data to show");
    await look(page, `developers-${viewport.width}`);
    await page.getByRole("button", { name: "PHP" }).click();
    await expect(page.getByLabel("The check in PHP", { exact: true })).toContainText("hash_hmac");
    await look(page, `developers-check-${viewport.width}`);
    const got = page.waitForEvent("download");
    await page.getByRole("button", { name: /^Download ?: taskiem.mjs/ }).click();
    expect((await got).suggestedFilename()).toBe("taskiem.mjs");
    await page.getByRole("button", { name: /^See it ?: app.json/ }).click();
    await expect(page.getByLabel("app.json", { exact: true })).toContainText("savingsclub");
    await look(page, `developers-sample-${viewport.width}`);
  });

const SPIN = `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="400"><rect width="800" height="400" fill="#f0a868"/><circle cx="600" cy="110" r="50" fill="#fbe6c8"/><path d="M0 330 200 190 330 260 500 150 800 300V400H0Z" fill="#7a3b2a"/></svg>`;

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`a photo on a card, one opened, an app that closes, and their tiles, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const at = new Date().toISOString();
    const day = new Date(Date.now() + 20 * 86_400_000);
    const closes = day.toISOString().slice(0, 10);
    const words = day.toLocaleDateString("en-GB", { day: "numeric", month: "long", timeZone: "UTC" });
    const gorro = { handle: "gorro", name: "Gorro", colour: "purple", about: "Save, borrow and ajo", company: "Gorro Technologies Ltd", status: "live", added: true, commands: [] };
    const rows = [
      { v: 1, view: "answer", handle: "fitzone", name: "FitZone", colour: "orange", command: "classes", title: "Classes", request: "r1", reads: true, at, answer: { type: "card", title: "Sunset spin", sub: "Tomorrow, 6:30 pm · Ring Road", photo: { words: "A spin class at sunset", token: "r1.0" }, open: true, pairs: [{ label: "Coach", value: "Amaka" }, { label: "Places left", value: "4 of 20" }], buttons: [button("Book it", 0)] } },
      { v: 1, view: "closing", handle: "swiftgo", name: "SwiftGo", colour: "teal", at, closes_on: closes, help: { phone: "+2348030000000" } },
      { v: 1, view: "answer", handle: "swiftgo", name: "SwiftGo", colour: "teal", at, closes_on: closes, answer: { type: "card", title: "Bodija to Ring Road", sub: "On the way · about 20 minutes", photo: { words: "A map", token: "gone.0" } } },
    ].map((c, i) => ({ id: `m${i}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify(c), created_at: at }));
    const sent: string[] = [];
    await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
    await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
    await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
    await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
    await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
    await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [gorro, { ...gorro, handle: "fitzone", name: "FitZone", colour: "orange", about: "Classes near you" }] })));
    await page.route("**/v1/me/app-photos/r1.0", (r) => r.fulfill({ contentType: "image/svg+xml", body: SPIN }));
    await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => {
      if (r.request().method() === "POST") sent.push((r.request().postDataJSON() as { text: string }).text);
      return r.fulfill(json({ messages: r.request().method() === "GET" ? rows : [] }));
    });
    await page.route("**/v1/me/app-requests/r1/open", (r) =>
      r.fulfill(json({ card: { v: 1, view: "full", handle: "fitzone", name: "FitZone", colour: "orange", request: "r2", at, full: { title: "Your month", sub: "December", buttons: [button("Book it", 1)], sections: [
        { type: "home", tiles: [{ label: "Classes", value: "9" }, { label: "Left", value: "3", sub: "to 1 January" }] },
        { type: "progress", title: "Your goal", progress: { value: "9", target: "12", percent: 75 } },
        { type: "list", title: "This week", rows: [{ title: "Spin", sub: "Monday", value: "45 min" }, { title: "Yoga", sub: "Wednesday", value: "1 hour" }] },
      ] } } })),
    );
    await page.goto("/you/taskiem");
    const cards = page.getByTestId("app-card");
    await expect(cards).toHaveCount(3);
    await expect(cards.nth(0).getByRole("img", { name: "A spin class at sunset" })).toBeVisible();
    // One that cannot be fetched is left out.
    await expect(cards.nth(2).getByRole("img", { name: "A map" })).toHaveCount(0);
    await expect(cards.nth(2)).toContainText(`Closes on ${words}`);
    await expect(cards.nth(1)).toContainText(`SwiftGo closes its app on ${words}`);
    await expect(cards.nth(1).getByRole("link", { name: "Talk to SwiftGo" })).toHaveAttribute("href", "tel:+2348030000000");
    await look(page, `you-photo-closing-${viewport.width}`);
    await cards.nth(1).getByRole("button", { name: /Remove it/ }).click();
    await expect(cards.nth(1)).toContainText("Remove SwiftGo?");
    await cards.nth(1).getByRole("button", { name: /Keep it/ }).click();
    await expect(cards.nth(1).getByRole("button", { name: /Remove it/ })).toBeVisible();
    await cards.nth(0).getByRole("button", { name: /^Open/ }).click();
    const full = page.getByTestId("app-full");
    await expect(full).toContainText("9 of 12");
    await page.route("**/v1/me/app-buttons/**", (r) => r.fulfill(json({ messages: [{ ...rows[0], id: "m9", text: JSON.stringify({ v: 1, view: "answer", handle: "fitzone", name: "FitZone", colour: "orange", at, answer: { type: "text", text: "You are in." } }) }] })));
    await look(page, `you-full-${viewport.width}`);
    await page.keyboard.press("Escape");
    await expect(full).toHaveCount(0);
    await page.getByTestId("tools-button").click();
    await expect(page.getByTestId("app-tile")).toHaveCount(3);
    await look(page, `you-tiles-${viewport.width}`);
    await page.getByTestId("app-tile").filter({ hasText: "Gorro" }).click();
    await expect.poll(() => sent).toEqual(["/gorro"]);
  });

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`sharing an app: its QR code and link, what the link shows, and Add in a chat, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    // Its link, for someone signed out.
    const card = { handle: "gorro", name: "Gorro", about: "Savings, loans and Ajo", colour: "purple", business: "Gorro", checked_as: "Gorro Microfinance Bank Ltd" };
    await page.route("**/v1/app-links/gorro", (r) => r.fulfill(json(card)));
    await page.goto("/a/gorro");
    await expect(page.getByTestId("app-link-page")).toContainText("Gorro Microfinance Bank Ltd");
    await look(page, `link-page-${viewport.width}`);
    await page.getByTestId("app-link-sign-in").click();
    await expect(page).toHaveURL(/\/login\?next=%2Fa%2Fgorro$/);
    await page.goto("/a/nobodyhere");
    await expect(page.getByTestId("app-link-gone")).toBeVisible();

    const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
    expect(up.status()).toBe(201);
    let shows = true;
    let whatsapp = false;
    const now = () => live({ in_chats: shows, on_whatsapp: whatsapp, live: { version: 3, state: "live", handle: "gorro", published_at: "2026-12-20T09:00:00Z" } });
    await page.route("**/v1/app", (r) => r.fulfill(json(now())));
    await page.route("**/v1/app/chats", (r) => {
      shows = (r.request().postDataJSON() as { show: boolean }).show;
      return r.fulfill(json(now()));
    });
    await page.route("**/v1/app/qr", (r) => r.fulfill({ contentType: "image/svg+xml", body: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"><path fill="#fff" d="M0 0h9v9H0z"/><path d="M1 1h3v3H1zM5 1h3v3H5zM1 5h3v3H1zM6 6h1v2H6z"/></svg>` }));
    await page.route("**/v1/app/whatsapp", (r) => {
      whatsapp = (r.request().postDataJSON() as { on: boolean }).on;
      return r.fulfill({ json: now() });
    });
    await page.goto("/app?tab=share");
    const onWhatsApp = page.getByRole("switch", { name: /on WhatsApp/ });
    await expect(onWhatsApp).not.toBeChecked();
    await expect(page.getByText("Loans are not offered there")).toBeVisible();
    await onWhatsApp.click();
    await expect(onWhatsApp).toBeChecked();
    expect(whatsapp).toBe(true);
    await expect(page.getByRole("img", { name: /QR code for .*\/a\/gorro/ })).toBeVisible();
    await look(page, `maker-share-${viewport.width}`);
    await page.getByRole("switch", { name: /Show “Add Gorro/ }).click();
    await expect(page.getByText("It is not shown any more")).toBeVisible();
    expect(shows).toBe(false);

    // The line in a chat with the business, and not again once put away.
    await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
    await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
    await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
    await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
    await page.route("**/v1/me/chats/c1", (r) => r.fulfill(json({ id: "c1", business: "b1", name: "Gorro", last: "", last_mine: false, last_at: new Date().toISOString(), unread: 0, muted: false, archived: false, blocked: false, blocked_you: false, offers: "no", ask_offers: false, app: { handle: "gorro", name: "Gorro", about: "Balances and savings, any time" } })));
    await page.route("**/v1/me/chats/c1/messages", (r) => r.fulfill(json({ messages: [{ id: "m1", mine: false, kind: "text", body: "Good morning Tolu. Add our app and ask it any time.", created_at: new Date().toISOString() }], more: false })));
    await page.goto("/you/chats/c1");
    const offer = page.getByTestId("chat-app-offer");
    await expect(offer).toContainText("Gorro is in your Taskiem chat too");
    await expect(offer.getByRole("link", { name: "Add Gorro" })).toHaveAttribute("href", "/a/gorro");
    await look(page, `chat-offer-${viewport.width}`);
    await offer.getByRole("button", { name: "Not now" }).click();
    await expect(offer).toHaveCount(0);
    await page.reload();
    await expect(page.getByText("Good morning Tolu. Add our app and ask it any time.", { exact: true })).toBeVisible();
    await expect(offer).toHaveCount(0);
  });
