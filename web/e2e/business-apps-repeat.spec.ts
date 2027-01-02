import { mkdirSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Repeated payments (docs/spec/business-apps.md §14.5): the cards in the
// Taskiem chat, the yes with the PIN, the pages "Repeated payments", and the
// company's own page of what it offers. What the server says is given here
// (api/business_apps_repeat_test.go runs it). Set APPS_SHOTS to a folder to
// keep pictures.
test.use({ bypassCSP: true });

const shots = process.env.APPS_SHOTS;
const H = { "X-Taskiem-Request": "1" };
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const JOINED = new Date("2027-01-15T09:00:00Z");

async function look(page: Page, name: string, full = false) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: `${shots}/${name}-${scheme}.png`, fullPage: full });
    }
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(wide, `${name} scrolls sideways`).toBeLessThanOrEqual(0);
}

const PERSON = { tenant_id: null, personal: true, roles: [], permissions: [], auth_method: "phone", user: { id: "0192e2e0-0000-7000-8000-00000000d001", email: "p@phone.taskiem.invalid", email_placeholder: true, name: "Tunde Bello", phone: "+2348031234567" }, businesses: [] };
const ID = "0f3c1c6e-54b7-4c0e-9f0e-0f1f9d1f0a11";
const first = { id: "d1", on: "2027-01-15", amount_kobo: 1_500_000, for: "Monthly plan", covers: "2027-02-14" };
const next = { id: "d2", on: "2027-02-15", amount_kobo: 1_500_000, for: "Monthly plan", covers: "2027-03-14" };
const asked = { id: ID, handle: "fitzone", app: "FitZone", colour: "orange", for: "Monthly plan", to: "FitZone Gyms Ltd", by: "date", amount_kobo: 1_500_000, every: "month", often: "Every month", on: "on the 15th", state: "asked", first, next, last: "2027-12-15" };
const agreed = { ...asked, state: "agreed", agreed_at: "2027-01-15T09:02:00Z", agreed_with: "pin", paid_kobo: 1_500_000, paid_times: 1, first: { ...first, state: "paid", payment: "p1" } };
const card = (view: string, agree: object, repeat?: object) => ({ v: 1, handle: "fitzone", name: "FitZone", colour: "orange", view, title: "Monthly plan", agree, ...(repeat ? { repeat } : {}) });

/** A person, signed in, with these cards in their Taskiem chat. */
async function person(page: Page, cards: () => object[]) {
  await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chat/actions", (r) => r.fulfill(json({ topics: [] })));
  await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [] })));
  await page.route(/\/v1\/me\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: cards().map((c, i) => ({ id: `m${i}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify(c), created_at: "2027-01-15T09:00:00Z" })) })));
}

test("a person agrees once with their PIN, sees the plan, skips one and stops", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.clock.setFixedTime(JOINED);
  let g: Record<string, unknown> = asked;
  await person(page, () => [card("agree", g)]);
  await page.route("**/v1/me/app-agreements", (r) => r.fulfill(json({ agreements: [g, { ...agreed, id: "x2", app: "Lekki Power", colour: "blue", by: "ask", amount_kobo: 2_000_000, often: "Once a month", on: undefined, now: { ...next, state: "unpaid", why: "no_money" } }, { ...agreed, id: "x3", app: "Gorro", colour: "purple", state: "ended", ended_why: "stopped", ended_at: "2027-01-02T09:00:00Z", next: undefined }] })));
  await page.route(`**/v1/me/app-agreements/${ID}`, (r) => r.fulfill(json({ agreement: { ...g, payments: [{ ...(g.now as object ?? next), state: (g.now as { state?: string } | undefined)?.state ?? "told" }, { ...first, state: "paid", payment: "p1" }] } })));
  await page.route(`**/v1/me/app-agreements/${ID}/agree`, (r) => {
    const { pin } = (r.request().postDataJSON() ?? {}) as { pin?: string };
    if (!pin) return r.fulfill(json({ error: "Confirm with your PIN.", code: "step_up", step_up: "required", methods: ["pin", "passkey"], operation: "money.pay", target: `agreement:${ID}` }, 403));
    if (pin !== "4826") return r.fulfill(json({ error: "That PIN is not right. 4 tries left.", code: "pin_wrong" }, 403));
    g = { ...agreed, next: { ...next, can_skip: true } };
    return r.fulfill(json({ agreement: g }));
  });
  await page.route(`**/v1/me/app-agreements/${ID}/stop`, (r) => ((g = { ...g, state: "ended", ended_why: "stopped", ended_at: "2027-01-15T09:10:00Z", next: undefined }), r.fulfill(json({ agreement: g }))));
  await page.route("**/v1/me/app-agreement-payments/d2/*", (r) => {
    g = r.request().url().endsWith("/skip") ? { ...g, now: { ...next, state: "skipped", can_undo: true }, next: { ...next, id: "d3", on: "2027-03-15" } } : { ...g, now: undefined, next: { ...next, can_skip: true } };
    return r.fulfill(json({ agreement: g }));
  });

  await page.goto("/you/taskiem");
  await expect(page.getByText("Every month, on the 15th")).toBeVisible();
  await expect(page.getByText("15 December 2027")).toBeVisible();
  await look(page, "repeat-asked");
  await page.getByTestId("app-agree-open").click();
  const sheet = page.getByTestId("app-agree");
  await expect(sheet.getByText("Agree to pay FitZone every month")).toBeVisible();
  await expect(sheet.getByText("FitZone Gyms Ltd")).toBeVisible();
  await expect(sheet.getByText("Later payments go by themselves, without your PIN.")).toBeVisible();
  await sheet.getByLabel("Your Taskiem PIN").fill("1111");
  await page.getByTestId("app-agree-go").click();
  await expect(sheet.getByText("That PIN is not right. 4 tries left.")).toBeVisible();
  await look(page, "repeat-pin");
  await sheet.getByLabel("Your Taskiem PIN").fill("4826");
  await page.getByTestId("app-agree-go").click();
  await expect(sheet).toHaveCount(0);
  await expect(page.getByText("₦15,000 paid")).toBeVisible();
  await expect(page.getByRole("link", { name: /^Receipt/ })).toBeVisible();

  await page.getByRole("link", { name: /^See the plan/ }).click();
  await expect(page.getByTestId("agreement-page")).toContainText("15 January, with your PIN");
  await look(page, "repeat-plan");
  await page.getByRole("button", { name: "Skip 15 February" }).click();
  await expect(page.getByText("You skipped it")).toBeVisible();
  await page.getByRole("button", { name: "Pay 15 February after all" }).click();
  await expect(page.getByRole("button", { name: "Skip 15 February" })).toBeVisible();

  await page.getByRole("link", { name: "Back to Repeated payments" }).click();
  await expect(page.getByTestId("agreement")).toHaveCount(3);
  await expect(page.getByText("Not paid yet: we are trying again")).toBeVisible();
  await look(page, "repeat-list");
  await page.getByTestId("agreement").first().click();
  await page.getByTestId("agreement-stop").click();
  await expect(page.getByText("Your plan at FitZone may end too. Ask them.").first()).toBeVisible();
  await page.getByTestId("confirm-ok").click();
  await expect(page.getByText("You stopped it. Nothing more is taken.")).toBeVisible();
  await expect(page.getByTestId("agreement-stop")).toHaveCount(0);
});

test("the day before, skipped, paid, not paid, a new price, and when the company asks", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.clock.setFixedTime(new Date("2027-02-14T09:00:00Z"));
  const two = { ...next, id: "d3", on: "2027-03-15" };
  const told = { ...next, state: "told", can_skip: true };
  const all = [
    card("agree", { ...asked, first: { ...first, amount_kobo: 820_000, on: "2027-02-14", covers: "2027-02-28" }, next: { ...next, on: "2027-03-01" }, on: "on the 1st", last: "2028-01-01" }),
    card("agree", { ...asked, by: "ask", amount_kobo: 2_000_000, often: "Once a month", on: undefined, next: undefined }),
    card("repeat", { ...agreed, now: told, next: two }, { moment: "notice", payment: told, wallet_kobo: 4_250_000 }),
    card("repeat", { ...agreed, now: told, next: two }, { moment: "notice", payment: told, wallet_kobo: 1_000_000 }),
    card("repeat", { ...agreed, next: two }, { moment: "notice", payment: { ...next, state: "skipped", can_undo: true } }),
    card("repeat", { ...agreed, next: two }, { moment: "paid", payment: { ...next, state: "paid", payment: "p2" } }),
    card("repeat", { ...agreed, next: two }, { moment: "unpaid", payment: { ...next, state: "unpaid", why: "no_money", try_until: "2027-02-17" }, wallet_kobo: 400_000 }),
    card("repeat", { ...agreed, next: two }, { moment: "missed", payment: { ...next, state: "missed", why: "no_money" } }),
    card("repeat", { ...agreed, price: { amount_kobo: 1_800_000, from: "2027-03-15", before: "2027-03-14", why: "New machines" } }, { moment: "price" }),
  ];
  let show = all.slice(0, 2);
  await person(page, () => show);
  let no: unknown;
  await page.route(`**/v1/me/app-agreements/${ID}/price`, (r) => ((no = r.request().postDataJSON()), r.fulfill(json({ agreement: agreed }))));
  await page.route("**/v1/me/wallet", (r) => r.fulfill(json({ available: true, asks: [], why: {}, withdraw_to: null, pay_limit_kobo: null, wallet: { balance_kobo: 400_000, account_number: "0123456789", bank_name: "Wema Bank", account_name: "TUNDE OLA", tier: "TIER_1", limits: null, opened_at: "" } })));
  await page.goto("/you/taskiem");
  await expect(page.getByText("₦8,200 today")).toBeVisible();
  await expect(page.getByText("14 to 28 February")).toBeVisible();
  await expect(page.getByText("Up to ₦20,000")).toBeVisible();
  await look(page, "repeat-others");
  show = all.slice(2, 5);
  await page.reload();
  await expect(page.getByText("To FitZone tomorrow, for your monthly plan").first()).toBeVisible();
  await expect(page.getByText("You need ₦5,000 more")).toBeVisible();
  await look(page, "repeat-notice");
  await page.getByRole("button", { name: /^Add money/ }).click();
  await expect(page.getByTestId("app-add-money")).toContainText("012 345 6789");
  show = all.slice(5);
  await page.reload();
  await expect(page.getByText("Your wallet has ₦4,000. Nothing was taken.")).toBeVisible();
  await expect(page.getByText("We try again until 17 February, then tell you and FitZone.")).toBeVisible();
  await look(page, "repeat-after");
  await page.getByRole("button", { name: /^Don’t agree/ }).click();
  await expect.poll(() => no).toEqual({ agree: false, amount_kobo: 1_800_000 });
});

const DOC = { app: "app/v1", handle: "fitzone", name: "FitZone", about: "Gym and classes", colour: "orange", pays: true, commands: [{ name: "classes", title: "Classes", about: "What is on today", answers_at_once: true }] };
const live = (document: object) => ({ status: "live", rev: 7, document, problems: [], changed: false, live: { version: 1, state: "live", published_at: "2026-12-20T09:00:00Z" }, hosts: [], tools: [], people: 12, plan_ok: true, colours: ["green", "orange"], sees: ["name"], can_publish: true });

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`a company offers a repeated payment, and sees who agreed, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `FitZone ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
    expect(up.status()).toBe(201);
    let doc: Record<string, unknown> = DOC;
    await page.clock.setFixedTime(JOINED);
    await page.route("**/v1/app", (r) => {
      if (r.request().method() === "PUT") doc = (r.request().postDataJSON() as { document: Record<string, unknown> }).document;
      return r.fulfill(json(live(doc)));
    });
    const one = { agreement: "agr_0f3c1c6e54b74c0e9f0e0f1f9d1f0a11", ref: "m-204", plan: "monthly-plan", customer: "tc_1", for: "Monthly plan", by: "date", amount_kobo: 1_500_000, every: "month", status: "active", agreed_at: "2027-01-15T09:00:00Z", last: "2027-12-15", paid_kobo: 1_500_000, paid_times: 1, next: { ref: "m-204/2027-02-15", on: "2027-02-15", amount_kobo: 1_500_000, status: "planned" } };
    await page.route("**/v1/app/agreements?*", (r) => r.fulfill(json({ more: false, active: 1, unpaid: 0, ended: 1, plans: [], agreements: [one, { ...one, agreement: "agr_1f3c1c6e54b74c0e9f0e0f1f9d1f0a11", ref: "m-203", status: "ended", ended_why: "stopped", ended_at: "2027-01-12T09:00:00Z", next: undefined }] })));
    await page.goto("/app?tab=plans");
    await expect(page.getByTestId("app-agreed")).toHaveCount(2);
    await page.getByRole("button", { name: "New plan" }).click();
    await page.getByLabel("What it is for").fill("Monthly plan");
    await page.getByLabel("How much, in naira").fill("15,000");
    await page.getByText("The same day for everyone").click();
    await page.getByText("Only the days left").click();
    await expect(page.getByText("Joining today pays ₦8,200.")).toBeVisible();
    await expect(page.getByTestId("app-plan-seen")).toContainText("₦8,200 today");
    await expect(page.getByTestId("app-plan-seen")).toContainText("₦15,000 on 1 February");
    await look(page, `repeat-maker-${viewport.width}`, true);
    await page.getByTestId("app-plan-save").click();
    await expect(page.getByTestId("app-plan")).toContainText("₦15,000 every month, on the 1st");
    expect(doc.plans).toEqual([{ name: "monthly-plan", for: "Monthly plan", by: "date", amount_kobo: 1_500_000, every: "month", months: 12, day: 1, first: "days_left" }]);
    expect((doc.commands as unknown[])[1]).toEqual({ name: "join", title: "Monthly plan", about: "₦15,000 every month, on the 1st", plan: "monthly-plan" });
    await look(page, `repeat-maker-list-${viewport.width}`, true);
  });

const AGR = (n: number) => `agr_0f3c1c6e54b74c0e9f0e0f1f9d1f0a1${n}`;
const date = (on: string, status = "planned", more: object = {}) => ({ ref: `m-204:${on}`, on, amount_kobo: 1_500_000, for: "Monthly plan", status, ...more });
const payer = (n: number, ref: string, more: object = {}) => ({ agreement: AGR(n), ref, plan: "monthly-plan", customer: `tc_${n}`, for: "Monthly plan", by: "date", amount_kobo: 1_500_000, every: "month", status: "active", agreed_at: "2026-12-15T09:00:00Z", last: "2027-12-15", paid_kobo: 4_500_000, paid_times: 3, next: date("2027-04-15"), ...more });
const TOLU = { name: "Tolu Adeyemi", phone: "+2348035550142" }, BISI = { name: "Bisi Okafor", phone: "+2348034127788" };
const asks = { plan: "gym-and-classes", for: "Gym and classes", by: "ask", amount_kobo: 2_000_000 };
const PAYING = [
  payer(1, "m-204", TOLU),
  payer(2, "m-198", { ...BISI, next: date("2027-04-01", "unpaid", { why: "no_money" }) }),
  payer(3, "m-187", { next: date("2027-04-18") }),
  payer(4, "m-173", { ...asks, name: "Musa Ibrahim", next: undefined }),
  payer(5, "m-166", { name: "Ada Nwosu", next: date("2027-04-01", "skipped") }),
];
const PLANS = [
  { plan: "monthly-plan", for: "Monthly plan", paying: 46, amount_kobo: 1_500_000, every: "month", by: "date" },
  { ...asks, paying: 12, every: "month" },
];
const TWO = { ...DOC, plans: [{ name: "monthly-plan", for: "Monthly plan", by: "date", amount_kobo: 1_500_000, every: "month", months: 12, day: 1 }, { name: "gym-and-classes", for: "Gym and classes", by: "ask", amount_kobo: 2_000_000, every: "month", months: 12 }] };

for (const [size, viewport] of [["a phone", { width: 390, height: 844 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`a company sees who pays, asks for a new price, reads the answers and ends one, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const phone = viewport.width < 700, w = viewport.width;
    const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `FitZone ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Ada Obi", password: "correct horse battery" } });
    expect(up.status()).toBe(201);
    await page.clock.setFixedTime(new Date("2027-04-08T10:00:00Z"));
    await page.route("**/v1/app", (r) => r.fulfill(json({ ...live(TWO), can_answer: true })));
    let price: object | undefined;
    const sent: [string, unknown][] = [];
    await page.route("**/v1/app/agreements?*", (r) => {
      const q = new URL(r.request().url()).searchParams;
      const plans = PLANS.map((p, i) => (i === 0 && price ? { ...p, price } : p));
      const waits = (x: object) => ({ ...x, price: { amount_kobo: 1_800_000, from: "2027-05-15", before: "2027-05-14" }, price_asked_at: "2027-04-08T10:02:00Z" });
      const agreements = q.get("answer") ? [PAYING[1], PAYING[2], PAYING[4]].map((x) => waits(x ?? {})) : q.get("status") === "unpaid" ? [PAYING[1]] : q.get("q") ? PAYING.filter((x) => JSON.stringify(x).toLowerCase().includes(q.get("q") ?? "")) : PAYING;
      return r.fulfill(json({ more: false, active: 58, unpaid: 2, ended: 9, plans, agreements }));
    });
    await page.route("**/v1/app/agreements/**", (r) => {
      const path = new URL(r.request().url()).pathname;
      if (r.request().method() === "POST") sent.push([path.replace("/v1/app/agreements/", ""), r.request().postDataJSON()]);
      if (path.endsWith("/price/keep")) return r.fulfill(json({ kept: 46 }));
      if (path.endsWith("/price")) {
        price = { amount_kobo: 1_800_000, was_kobo: 1_500_000, from: "2027-05-15", agreed: 31, waiting: 12, no: 3, why: "Two new trainers" };
        return r.fulfill(json({ asked: 46, lower: 0, joiners: true }));
      }
      const all = { ...PAYING[0], payments: [date("2027-04-15"), date("2027-03-15", "paid"), date("2027-02-15", "skipped"), date("2027-01-17", "paid", { tries: 2 }), date("2026-12-15", "paid")] };
      return r.fulfill(json(path.endsWith("/end") ? { ...all, status: "ended", ended_why: "company", ended_at: "2027-04-08T10:05:00Z", next: undefined } : all));
    });

    await page.goto("/app?tab=plans");
    await expect(page.getByTestId("app-agreed")).toHaveCount(5);
    await expect(page.getByTestId("app-agreed").nth(1)).toContainText("Not paid: too little in the wallet");
    await expect(page.getByTestId("app-agreed").nth(2)).toContainText("Customer m-187");
    await expect(page.getByTestId("app-plan").first()).toContainText("46 people");
    await look(page, `company-pays-${w}`, true);
    await page.getByRole("searchbox", { name: "Find who pays" }).fill("musa");
    await expect(page.getByTestId("app-agreed")).toHaveCount(1);
    await page.getByRole("searchbox", { name: "Find who pays" }).fill("");
    await page.getByRole("button", { name: "Not paid 2" }).click();
    await expect(page.getByTestId("app-agreed")).toHaveCount(1);

    await page.getByRole("link", { name: /^Change.*Monthly plan$/ }).click();
    await expect(page.getByText("Monthly plan · 46 people pay ₦15,000 a month")).toBeVisible();
    await page.getByTestId("app-price-ask").click();
    await expect(page.getByText("Write the new price, in naira.")).toBeVisible();
    await page.getByLabel("New price, in naira").fill("18,000");
    await page.getByLabel("From", { exact: true }).fill("2027-04-10");
    await page.getByTestId("app-price-ask").click();
    expect(sent).toEqual([]); // sooner than a week
    await page.getByLabel("From", { exact: true }).fill("2027-05-15");
    await page.getByLabel("Why? (optional)").fill("Two new trainers");
    if (phone) await page.getByRole("button", { name: "See what they get" }).click();
    const seen = page.getByTestId("app-price-seen");
    await expect(seen).toContainText("₦18,000 a month");
    await expect(seen).toContainText("From 15 May. You pay ₦15,000 now.");
    await expect(seen).toContainText("If you don’t, your payments end after 14 May.");
    await look(page, `company-price-${w}`, !phone);
    if (phone) {
      await page.getByRole("button", { name: "Close", exact: true }).click();
      await look(page, `company-price-form-${w}`, true);
    }
    await page.getByTestId("app-price-ask").click();
    await expect(page).toHaveURL(/answers=monthly-plan/);
    expect(sent).toEqual([["price", { plan: "monthly-plan", who: "both", amount_kobo: 1_800_000, from: "2027-05-15", why: "Two new trainers" }]]);
    await expect(page.getByTestId("app-answer")).toHaveCount(3);
    await expect(page.getByText("the payments of everyone who has not agreed end.")).toBeVisible();
    await look(page, `company-answers-${w}`, true);
    await page.getByRole("button", { name: "Keep the old price" }).click();
    await expect(page.getByText("is told that they pay ₦15,000 as before, those who agreed too.")).toBeVisible();
    await page.getByTestId("confirm-ok").click();
    await expect.poll(() => sent.at(-1)).toEqual(["price/keep", { plan: "monthly-plan" }]);

    await page.goto("/app?tab=plans");
    await expect(page.getByRole("link", { name: "31 of 46 people agreed to ₦18,000, from 15 May" })).toBeVisible();
    await page.getByTestId("app-agreed").first().getByRole("link").click();
    await expect(page.getByRole("heading", { name: "Tolu Adeyemi" })).toBeVisible();
    await expect(page.getByText("Monthly plan · your number m-204 · 0803 555 0142")).toBeVisible();
    await expect(page.getByTestId("app-one-payment")).toHaveCount(4);
    await expect(page.getByTestId("app-one-payment").nth(1)).toContainText("Skipped by Tolu");
    await expect(page.getByTestId("app-one-payment").nth(2)).toContainText("Paid · on the second try");
    await look(page, `company-one-${w}`, true);
    await page.getByTestId("app-end").click();
    await expect(page.getByRole("dialog")).toContainText("The payment on 15 April will not be taken.");
    await look(page, `company-end-${w}`);
    await page.getByTestId("app-end-yes").click();
    await expect(page.getByText("You ended it on 8 April. Nothing more is taken.")).toBeVisible();
    await expect(page.getByTestId("app-end")).toHaveCount(0);
  });

test("a person reads that the company ended it, and that it keeps the old price", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.clock.setFixedTime(new Date("2027-04-02T09:00:00Z"));
  const ended = { ...agreed, state: "ended", ended_why: "company", ended_at: "2027-04-02T08:00:00Z", next: undefined, paid_times: 3, paid_kobo: 4_500_000, last_paid: "2027-03-15" };
  const kept = { amount_kobo: 1_500_000, from: "2027-04-02", before: "2027-04-02", agreed: true, started: true, kept: true };
  const off = { amount_kobo: 1_800_000, from: "2027-05-15", before: "2027-05-14", over: true };
  await person(page, () => [card("repeat", { ...agreed, price: off }, { moment: "price" }), card("repeat", { ...agreed, price: kept }, { moment: "price" }), { ...card("repeat", ended, { moment: "ended" }), help: { phone: "+2348030000000" } }]);
  await page.goto("/you/taskiem");
  await expect(page.getByText("This price is off. You pay ₦15,000.")).toBeVisible();
  await expect(page.getByText("The old price stays")).toBeVisible();
  await expect(page.getByRole("button", { name: /^Agree to/ })).toHaveCount(0);
  await expect(page.getByText("FitZone ended your monthly payments.")).toBeVisible();
  await expect(page.getByText("3 times, ₦45,000")).toBeVisible();
  await expect(page.getByRole("link", { name: "Talk to FitZone" })).toHaveAttribute("href", "tel:+2348030000000");
  await look(page, "repeat-company-ended");
});
