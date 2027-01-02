import { expect, test, type Page, type Route } from "@playwright/test";

// What a card, a form and Your app do when something changed elsewhere, or
// was not finished (docs/spec/business-apps.md): a payment whose money comes
// by bank transfer, a request not known yet, an app another person changed
// meanwhile. What the server answers is given here. What they look like is
// business-apps.spec.ts's.
test.use({ bypassCSP: true });

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const PERSON = {
  tenant_id: null, personal: true, roles: [], permissions: [], auth_method: "phone", businesses: [],
  user: { id: "0192e2e0-0000-7000-8000-00000000d001", email: "p@phone.taskiem.invalid", email_placeholder: true, name: "Tunde Bello", phone: "+2348031234567" },
};
const APP = { handle: "gorro", name: "Gorro", about: "Save", colour: "purple", company: "Gorro Savings Limited", checked_at: "2026-12-20T09:00:00Z", status: "live", commands: [], asks: [], sees: [], added: true, reminders: true, help: { phone: "+2348031234567" } };

/** A person's Taskiem chat holding these cards, as they stand when read. */
async function chat(page: Page, cards: Record<string, unknown>[]) {
  const read = { times: 0 };
  await page.setViewportSize({ width: 390, height: 844 });
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [APP] })));
  const at = new Date().toISOString();
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => {
    const after = r.request().url().includes("after=");
    if (!after) read.times++;
    return r.fulfill(json({ messages: after ? [] : cards.map((c, i) => ({ id: `m${i}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify({ v: 1, handle: "gorro", name: "Gorro", colour: "purple", at, help: APP.help, ...c }), created_at: at })) }));
  });
  return read;
}

const pay = { id: "ap1", amount_kobo: 500_000, for: "Rent savings", to: "Gorro Savings Limited", until: new Date(Date.now() + 1_200_000).toISOString(), from_wallet: true };
const account = { account_number: "9900112233", bank_name: "Wema Bank", account_name: "Gorro Savings Limited", amount_kobo: 500_000, expires_at: null };

test("a payment by bank transfer: looked for while its card is seen, when they come back, and from its notification", async ({ page }) => {
  const card: Record<string, unknown> = { view: "pay", title: "Save money", request: "r9", state: "asked", pay };
  const read = await chat(page, [card]);
  await page.route("**/v1/me/app-payments/ap1/transfer", (r) => r.fulfill(json(account)));
  await page.clock.install();
  await page.goto("/you/taskiem");
  await expect(page.getByTestId("app-pay-bank")).toBeVisible();
  await page.clock.runFor(2000);
  // Nothing to look for before a number is shown.
  let was = read.times;
  await page.clock.runFor(70_000);
  expect(read.times).toBe(was);
  await page.getByTestId("app-pay-bank").click();
  await expect(page.getByTestId("app-pay-account")).toContainText("9900112233");
  await page.clock.runFor(16_000);
  await expect.poll(() => read.times).toBe(was + 1);

  // Out of sight it is not looked for.
  const el = page.getByTestId("app-card");
  await el.evaluate((x) => (x.style.display = "none"));
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(0)))));
  await page.waitForTimeout(100);
  was = read.times;
  await page.clock.runFor(130_000);
  expect(read.times).toBe(was);
  await el.evaluate((x) => (x.style.display = ""));

  // Back from their bank's app: once, at once.
  const turn = (to: string) =>
    page.evaluate((v) => {
      Object.defineProperty(document, "visibilityState", { configurable: true, get: () => v });
      document.dispatchEvent(new Event("visibilitychange"));
    }, to);
  await turn("hidden");
  was = read.times;
  await page.clock.runFor(130_000);
  expect(read.times).toBe(was);
  await turn("visible");
  await expect.poll(() => read.times).toBe(was + 1);

  // Its notification, pressed with the chat open.
  Object.assign(card, { state: "paid", answer: { type: "text", text: "We have your ₦5,000." } });
  await page.evaluate(() => navigator.serviceWorker.dispatchEvent(new MessageEvent("message", { data: { type: "taskiem-go", link: "/you/taskiem" } })));
  await expect(page.getByText("We have your ₦5,000.")).toBeVisible();
  const done = read.times;
  await page.clock.runFor(130_000);
  expect(read.times).toBe(done);
});

test("a payment the company is slow to confirm is looked at for as long as the chat is open", async ({ page }) => {
  const read = await chat(page, [{ view: "pay", title: "Save money", request: "r9", state: "telling", pay: { ...pay, paid_at: new Date().toISOString(), how: "transfer" } }]);
  await page.clock.install();
  await page.goto("/you/taskiem");
  await expect(page.getByText("Asking Gorro to confirm")).toBeVisible();
  await page.clock.runFor(900_000);
  const was = read.times;
  await page.clock.runFor(125_000);
  await expect.poll(() => read.times).toBe(was + 2);
});

test("cards say how things stand, whatever was pressed", async ({ page }) => {
  const asked: Record<string, unknown> = { view: "pay", title: "Save money", request: "r1", state: "asked", pay };
  const unknown: Record<string, unknown> = { view: "unknown", title: "Withdraw", request: "r2", state: "unknown" };
  const told: Record<string, unknown> = { view: "told", request: "r3", state: "asking", tell: { kind: "ask", yes: "Agree", no: "Not now" }, answer: { type: "text", text: "Send it to Musa?" } };
  await chat(page, [
    asked,
    unknown,
    told,
    { view: "pay", title: "Ajo", request: "r4", state: "declined", pay: { ...pay, for: "Ajo", back_kobo: 500_000 }, note: "It came too late, so ₦5,000 went back to your wallet." },
    { view: "pay", title: "Fees", request: "r5", state: "paid", pay: { ...pay, for: "Fees" }, at: new Date(Date.now() - 8 * 86_400_000).toISOString(), answer: { type: "text", text: "Fees are paid.", buttons: [{ label: "See my fees", token: "r5.0" }, { label: "Read more", link: "https://gorro.example/fees" }] } },
    { view: "link", title: "Balance", request: "r6", state: "cancelled" },
  ]);
  await page.route("**/v1/me/app-requests/r1/cancel", (r) => {
    // The money had come already.
    Object.assign(asked, { state: "paid", answer: { type: "text", text: "Your rent is saved." } });
    return r.fulfill(json({}));
  });
  await page.route("**/v1/me/app-requests/r2/confirm", (r) => r.fulfill(json({ messages: [] })));
  await page.route("**/v1/me/app-requests/r3/say", (r) => {
    Object.assign(told, { state: "unknown", tell: { kind: "ask", yes: "Agree", no: "Not now", said: true } });
    return r.fulfill(json({ messages: [] }));
  });
  await page.goto("/you/taskiem");
  const card = (i: number) => page.getByTestId("app-card").nth(i);
  await card(0).getByRole("button", { name: /^Not now/ }).click();
  await expect(card(0)).toContainText("Your rent is saved.");
  await expect(card(0)).not.toContainText("You said not now");
  await card(1).getByRole("button", { name: "Ask again" }).click();
  await expect(card(1).getByRole("button", { name: "Ask again" })).toBeEnabled();
  await expect(card(1)).toContainText("We do not know yet whether Gorro did this.");
  await card(2).getByTestId("app-say-yes").click();
  await expect(card(2)).toContainText("We do not know yet whether Gorro has your answer.");
  await expect(card(2).getByRole("button", { name: "Send it again" })).toBeVisible();
  await expect(card(3)).toContainText("went back to your wallet");
  await expect(card(3)).not.toContainText("Nothing was paid");
  await expect(card(4).getByRole("link", { name: /Read more/ })).toBeVisible();
  await expect(card(4).getByRole("button", { name: /See my fees/ })).toHaveCount(0);
  await expect(card(5)).toContainText("Account not brought");
  await expect(card(5)).not.toContainText("Done");
});

test("a workflow's form reads as its maker wrote it, and Your apps says what waits", async ({ page }) => {
  await chat(page, [
    {
      view: "form", command: "save", title: "Save money",
      form: {
        type: "object", required: ["amount"],
        properties: {
          note: { type: "string", title: "note", "x-form": { label: "Anything to add", widget: "textarea", order: 2 } },
          amount: { type: "integer", title: "amount", "x-form": { label: "How much to save", help: "You can take it out any day.", unit: "naira", order: 1 } },
          secret: { type: "string", "x-form": { hidden: true } },
        },
      },
    },
  ]);
  const sent: unknown[] = [];
  await page.route("**/v1/me/apps/gorro/commands/save", (r) => (sent.push(r.request().postDataJSON()), r.fulfill(json({ messages: [] }))));
  await page.goto("/you/taskiem");
  await page.getByTestId("app-fill").click();
  const sheet = page.getByTestId("app-form");
  await expect(sheet.locator(".field")).toHaveCount(2);
  await expect(sheet.locator(".field").first()).toContainText("How much to save");
  await expect(sheet.locator(".field").first()).toContainText("You can take it out any day.");
  await sheet.getByLabel("How much to save, in naira").fill("4,500");
  await sheet.getByLabel("Anything to add").fill("For rent");
  await sheet.getByRole("button", { name: "Go on" }).click();
  await expect(sheet).toHaveCount(0);
  expect(sent).toEqual([{ input: { amount: 4500, note: "For rent" }, form: true }]);

  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [{ ...APP, waits: 2 }, { ...APP, handle: "kudi", name: "Kudi", waits: 1 }, { ...APP, handle: "ada", name: "Ada" }] })));
  await page.goto("/you/apps");
  const row = (i: number) => page.getByTestId("your-app").nth(i);
  await expect(row(0)).toContainText("2 wait for you");
  await expect(row(1)).toContainText("Waits for you");
  await expect(row(2)).toContainText("Save · /ada");
});

test("inside Telegram, a home still being worked on is not asked for again by itself", async ({ page }) => {
  const SIGNED = "user=%7B%22id%22%3A7301%7D&hash=abc";
  let asked = 0;
  let view: Record<string, unknown> = { view: "waiting", state: "working", command: "balance", title: "Balance" };
  await page.addInitScript(() => Object.assign(window, { TelegramWebviewProxy: { postEvent: () => undefined } }));
  await page.route("**/v1/me/apps/gorro/home", (r) => (asked++, r.fulfill(json({ card: { v: 1, handle: "gorro", name: "Gorro", colour: "purple", ...view } }))));
  await page.clock.install();
  await page.goto(`/tg/app/gorro#tgWebAppData=${encodeURIComponent(SIGNED)}&tgWebAppVersion=8.0`);
  await expect(page.getByText("Gorro is working on it")).toBeVisible();
  const was = asked;
  await page.clock.runFor(70_000);
  expect(asked).toBe(was);
  view = { view: "answer", command: "balance", title: "Balance", answer: { type: "text", text: "You have ₦45,000." } };
  await page.getByTestId("app-look").click();
  await expect(page.getByText("You have ₦45,000.")).toBeVisible();
  expect(asked).toBe(was + 1);
});

const DOC = {
  app: "app/v1", handle: "gorro", name: "Gorro", about: "Savings", colour: "purple", sees: ["name"],
  connection: { url: "https://api.gorro.example/taskiem", test_url: "https://test.gorro.example/taskiem" },
  commands: [{ name: "balance", title: "Balance", about: "What they have", answers_at_once: true }, { name: "save", title: "Save", about: "Put money in" }],
};
const live = (more: Record<string, unknown> = {}) => ({
  status: "live", rev: 7, document: DOC, problems: [], changed: true, live: { version: 3, state: "live", published_at: "2026-12-20T09:00:00Z" },
  connection: { key_hint: "…7f2c", key_at: "2026-12-01T09:00:00Z", fails: 0 }, hosts: ["gorro.example"], tools: [], people: 12, plan_ok: true,
  colours: ["purple", "teal"], sees: ["name", "phone"], can_publish: true, ...more,
});
async function owner(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: { "X-Taskiem-Request": "1" },
    data: { tenant: `Gorro ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

test("an app another person changed meanwhile is never written over, nor published unseen", async ({ page }) => {
  await owner(page);
  let now: Record<string, unknown> = live({ closes_on: "2027-03-01" });
  const revs: unknown[] = [];
  await page.route("**/v1/app", (q) => {
    if (q.request().method() !== "PUT") return q.fulfill(json(now));
    const { rev } = q.request().postDataJSON() as { rev: number };
    revs.push(rev);
    return rev === now.rev ? q.fulfill(json(now)) : q.fulfill(json({ error: "Your app was changed since you opened it." }, 409));
  });
  // A try that is still on its way as a command is opened.
  let answer: () => void = () => undefined;
  const held = new Promise<void>((r) => (answer = r));
  await page.route("**/v1/app/try", async (q) => {
    await held;
    return q.fulfill(json({ request: "req_1", address: "https://test.gorro.example/taskiem", sent: {}, status: 200, took_ms: 400, got: "{}", answer: { type: "text", text: "Tried." } }));
  });
  await page.goto("/app");
  await page.getByTestId("app-try").click();
  await page.getByTestId("app-command").first().getByRole("button").click();
  const sheet = page.getByRole("dialog");
  await sheet.getByLabel("What it does, in one line").fill("What you have saved");
  now = live({ rev: 8, closes_on: "2027-03-01", document: { ...DOC, commands: [{ ...DOC.commands[0], about: "Changed by Bola" }, DOC.commands[1]] } });
  const again = page.waitForResponse((r) => r.url().endsWith("/v1/app"));
  answer();
  await again;
  await expect(page.getByText("Tried.")).toBeVisible();
  await sheet.getByRole("button", { name: "Save", exact: true }).click();
  // Said where they are, with the way on.
  await expect(sheet.getByRole("alert")).toContainText("changed since you opened it");
  expect(revs).toEqual([7]);
  await sheet.getByRole("button", { name: /See the newest/ }).click();
  await expect(sheet).toHaveCount(0);
  await expect(page.getByTestId("app-command").first()).toContainText("Changed by Bola");

  // The links above the tabs ask about what is not saved, as the tabs do.
  await page.goto("/app?tab=trust");
  await page.getByRole("radio", { name: "teal" }).check({ force: true });
  let said = 0;
  page.once("dialog", (d) => (said++, void d.dismiss()));
  await page.getByRole("link", { name: "Change it" }).click();
  expect(said).toBe(1);
  await expect(page).toHaveURL(/tab=trust/);
  await expect(page.getByRole("radio", { name: "teal" })).toBeChecked();

  // Published as it is seen here, or not at all.
  const posts: unknown[] = [];
  await page.route("**/v1/app/check", (q) => q.fulfill(json({ ok: true, problems: [], tried: [] })));
  await page.route("**/v1/app/publish", (q) => {
    const b = q.request().postDataJSON() as { rev: number };
    posts.push(b);
    return b.rev === now.rev ? q.fulfill(json(live({ rev: 9, changed: false }))) : q.fulfill(json({ error: "Your app was changed since you looked at it." }, 409));
  });
  page.once("dialog", (d) => void d.accept());
  await page.goto("/app");
  await expect(page.getByTestId("app-command")).toHaveCount(2);
  now = live({ rev: 9 });
  await page.getByTestId("app-publish").click();
  await page.getByRole("button", { name: "Publish to everyone" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Your app was changed since you looked at it.")).toBeVisible();
  await page.getByRole("button", { name: "See the newest", exact: true }).click();
  await expect(page.getByRole("button", { name: "See the newest", exact: true })).toHaveCount(0);
  await page.getByTestId("app-publish").click();
  await page.getByRole("button", { name: "Publish to everyone" }).click();
  await expect(page.getByText("Published", { exact: true }).first()).toBeVisible();
  expect(posts).toEqual([{ to: "everyone", rev: 8 }, { to: "everyone", rev: 9 }]);
});

test("an older page that comes after the filter changed is not put in the other list", async ({ page }) => {
  await owner(page);
  const now = new Date().toISOString();
  await page.route("**/v1/app", (q) => q.fulfill(json(live({ document: { ...DOC, pays: true } }))));
  let go: () => void = () => undefined;
  let held = new Promise<void>((r) => (go = r));
  const serve = (key: string, one: (id: string) => unknown, filter: string) => async (q: Route) => {
    const u = q.request().url();
    if (u.includes("before=")) {
      await held;
      return q.fulfill(json({ [key]: [one("old")], more: false, unanswered: 0 }));
    }
    return q.fulfill(json({ [key]: [one(u.includes(filter) ? "filtered" : "new")], more: true, unanswered: 0 }));
  };
  const ask = (id: string) => ({ id, request: id, kind: "command", command: id, customer: "c", state: "needs", created_at: now });
  const paid = (id: string) => ({ payment: id, ref: id, for: `For ${id}`, request: "r", customer: "c", until: now, tries: 0, refunds: [], created_at: now, amount_kobo: 100, state: "paid", paid_kobo: 100, paid_at: now });
  await page.route(/\/v1\/app\/requests\?/, serve("requests", ask, "troubles=1"));
  await page.route(/\/v1\/app\/payments\?/, serve("payments", paid, "open=1"));
  for (const [tab, label, row] of [["activity", "Only what went wrong", "app-request"], ["payments", "Only those your system has not answered", "app-payment"]] as const) {
    held = new Promise<void>((r) => (go = r));
    await page.goto(`/app?tab=${tab}`);
    await expect(page.getByTestId(row)).toHaveCount(1);
    if (tab === "activity") await expect(page.getByTestId(row)).toContainText("Waiting for more from them");
    await page.getByRole("button", { name: "See older" }).click();
    await page.getByLabel(label).check();
    await expect(page.getByTestId(row)).toContainText(/filtered/i);
    const old = page.waitForResponse((r) => r.url().includes("before="));
    go();
    await old;
    await expect(page.getByRole("button", { name: "See older" })).toBeEnabled();
    await expect(page.getByTestId(row)).toHaveCount(1);
  }
});

test("what is written for a new app stays as they look at another start", async ({ page }) => {
  await owner(page);
  await page.goto("/app");
  await page.getByRole("button", { name: /^Booking/ }).click();
  const make = page.getByTestId("app-make");
  await make.getByLabel("Your app’s name").fill("Ada Salon");
  await make.getByLabel("The word people type after the slash").fill("braids");
  const list = make.getByRole("textbox").first();
  await list.fill("Braids\nWash");
  await page.getByRole("button", { name: /^Empty/ }).click();
  await expect(make.getByLabel("Your app’s name")).toHaveValue("Ada Salon");
  await expect(make.getByLabel("The word people type after the slash")).toHaveValue("braids");
  await page.getByRole("button", { name: /^Booking/ }).click();
  await expect(list).toHaveValue("Braids\nWash");
});
