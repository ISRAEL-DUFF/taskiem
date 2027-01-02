import { mkdirSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Another company's app inside a business (docs/spec/business-apps.md
// §14.6): an owner adds it and chooses who uses it, staff ask with it, what
// it asks to be paid leaves the business wallet (or waits for an owner), and
// its page. What the server says is given here
// (api/business_apps_inside_test.go runs it). Set APPS_SHOTS to a folder to
// keep pictures.
test.use({ bypassCSP: true });

const shots = process.env.APPS_SHOTS;
const H = { "X-Taskiem-Request": "1" };
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));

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

const SHOP = "Mama Bee Foods";
const APP = { handle: "swiftgo", name: "SwiftGo", about: "Send a parcel across town", colour: "teal", company: "SwiftGo Logistics Ltd", checked_at: "2026-12-20T09:00:00Z", status: "live", for: ["people", "businesses"], commands: [{ name: "send", title: "Send a parcel", about: "A rider picks it up" }], asks: ["name", "phone"], sees: ["name", "phone"], added: true, reminders: true, pays: true, day_limit_kobo: 5_000_000, help: { phone: "+2348031234567" }, known_as: { name: SHOP, phone: "+2348031234567" } };
const at = "2027-01-15T09:00:00Z";
const PAY = { id: "ap1", amount_kobo: 450_000, for: "Bodija to Ring Road", to: "SwiftGo Logistics Ltd", until: new Date(Date.now() + 1_200_000).toISOString(), shop: true, from_wallet: true, may_pay: true, asked_by: "Tunde Bello" };
const payCard = (state: string, pay: object = {}) => ({ v: 1, view: "pay", handle: "swiftgo", name: "SwiftGo", colour: "teal", command: "send", title: "Send a parcel", request: "r1", state, pay: { ...PAY, ...pay }, help: APP.help });
type People = { people: { id: string; name: string; role: string; owner: boolean; uses: boolean; pin: boolean }[]; asks_pin: boolean };

/** A business, signed in to as an owner or as staff, with these cards in
 * the Taskiem chat and this app. */
async function shop(page: Page, { owner = true, cards = () => [] as object[], apps = () => [APP] as object[], more = {} as object } = {}) {
  const up = await page.request.post("/v1/signup", { headers: H, data: { tenant: `${SHOP} ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@apps.test`, name: "Amaka Eze", password: "correct horse battery" } });
  expect(up.status()).toBe(201);
  const me = (await (await page.request.get("/v1/me")).json()) as Record<string, unknown> & { user: { id: string } };
  await page.route("**/v1/me", (r) => r.fulfill(json({ ...me, tenant_name: SHOP, ...(owner ? {} : { roles: ["operator"] }), ...more })));
  await page.route("**/v1/business/apps", (r) => r.fulfill(json({ apps: apps() })));
  await page.route(/\/v1\/taskiem-chat(\?|$)/, (r) => r.fulfill(json({ messages: cards().map((c, i) => ({ id: `m${i}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify(c), created_at: at })) })));
  const people: People = {
    asks_pin: true,
    people: [
      { id: me.user.id, name: "Amaka Eze", role: "owner", owner: true, uses: true, pin: true },
      { id: "u2", name: "Tunde Bello", role: "cashier", owner: false, uses: false, pin: false },
      { id: "u3", name: "Chika Obi", role: "shift_manager", owner: false, uses: false, pin: false },
    ],
  };
  await page.route("**/v1/business/apps/swiftgo/people", (r) => {
    if (r.request().method() === "PUT") {
      const on = (r.request().postDataJSON() as { people: { id: string; pin: boolean }[] }).people;
      people.people = people.people.map((p) => (p.owner ? p : { ...p, uses: on.some((x) => x.id === p.id), pin: on.some((x) => x.id === p.id && x.pin) }));
    }
    return r.fulfill(json(people));
  });
}

test("an owner adds an app to the business and chooses who uses it", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await shop(page, { apps: () => [] });
  await page.route("**/v1/business/apps/find?*", (r) => r.fulfill(json({ app: { ...APP, added: false } })));
  let sent: unknown;
  await page.route("**/v1/business/apps", (r) => {
    if (r.request().method() !== "POST") return r.fulfill(json({ apps: [] }));
    sent = r.request().postDataJSON();
    return r.fulfill(json({ messages: [{ id: "m9", channel: "web", inbound: false, kind: "app", text: JSON.stringify({ v: 1, view: "pick", handle: "swiftgo", name: "SwiftGo", colour: "teal", options: [{ handle: "swiftgo", name: "SwiftGo", colour: "teal", command: "send", title: "Send a parcel", about: "A rider picks it up" }] }), created_at: at }] }));
  });
  await page.goto("/a/swiftgo");
  await expect(page.getByRole("button", { name: "Use it on You" })).toBeVisible();
  await look(page, "inside-link");
  await page.getByTestId("open-in-business").click();
  const sheet = page.getByTestId("app-add");
  await expect(sheet.getByText("Which of your people asked")).toBeVisible();
  await expect(sheet.getByText("Payments come from the business wallet")).toBeVisible();
  await expect(page.getByTestId("app-add-next")).toBeInViewport();
  await look(page, "inside-add");
  await page.getByTestId("app-add-next").click();
  const who = page.getByTestId("app-add-who");
  await expect(who.getByTestId("app-person").first()).toBeDisabled();
  await who.getByText("Tunde Bello").click();
  await who.getByText("Chika Obi").click();
  await who.getByRole("switch", { name: /Chika Obi/ }).check();
  await expect(page.getByTestId("app-add-go")).toHaveText("Add for 3 people");
  await look(page, "inside-who");
  await page.getByTestId("app-add-go").click();
  await expect(who).toHaveCount(0);
  await expect(page.getByText("A rider picks it up")).toBeVisible();
  expect(sent).toEqual({ handle: "swiftgo", sees: ["name", "phone"], reminders: true, people: [{ id: "u2", pin: false }, { id: "u3", pin: true }] });
});

test("staff who may not use it, or not pay, ask the owner", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const base = { v: 1, view: "not_yours", handle: "swiftgo", name: "SwiftGo", colour: "teal" };
  await shop(page, { owner: false, cards: () => [{ ...base, trouble: "owner", app: { ...APP, added: false } }, { ...base, trouble: "staff" }, { ...base, trouble: "pin" }, { ...base, trouble: "people" }, payCard("asked", { may_pay: false })] });
  const asked: string[] = [];
  await page.route("**/v1/business/**/ask-owner", (r) => (asked.push(new URL(r.request().url()).pathname), r.fulfill({ status: 204 })));
  await page.goto("/chat?with=taskiem");
  await expect(page.getByTestId("app-ask-owner")).toHaveCount(4);
  await expect(page.getByTestId("app-go-you")).toHaveCount(1);
  await expect(page.getByTestId("wallet-pay")).toHaveCount(0);
  await look(page, "inside-not-yours");
  await page.getByTestId("app-ask-owner").last().click();
  await expect(page.getByText("The owner has been asked")).toBeVisible();
  expect(asked).toEqual(["/v1/business/app-payments/ap1/ask-owner"]);
});

test("a payment leaves the business wallet, or waits for an owner", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  let cards: object[] = [payCard("asked")];
  await shop(page, { cards: () => cards });
  const payment = { id: "pw1", status: "prepared", saved_id: null, personal: false, payee: "SwiftGo", bank_name: "Taskiem wallet", account: "••0042", account_name: "SWIFTGO LOGISTICS", amount_kobo: 450_000, purpose: "other", purpose_note: "Bodija to Ring Road, SwiftGo", note: "", first_payment: true, changed_account: false, needs_ok: "", reason: null, fee_kobo: null, started_from: "card", prepared_by: "you", confirmed_by: null, created_at: at, confirmed_at: null, finished_at: null, again: false, route: "wallet", fee_quote_kobo: 0, balance_kobo: 4_250_000, pays: { kind: "app", title: "Bodija to Ring Road, SwiftGo", reference: "d_1", settled: false } };
  await page.route("**/v1/business/app-payments/ap1/pay", (r) => r.fulfill(json({ payment }, 201)));
  await page.route("**/v1/payments/pw1/confirm", (r) => {
    const { pin } = (r.request().postDataJSON() ?? {}) as { pin?: string };
    if (!pin) return r.fulfill(json({ error: "Confirm with your PIN.", code: "step_up", step_up: "required", methods: ["pin"], operation: "money.pay", target: "payment:pw1", pin_limit_kobo: 10_000_000 }, 403));
    cards = [payCard("approval", { may_pay: true, waits_for: ["Amaka Eze"] })];
    return r.fulfill(json({ payment: { ...payment, status: "waiting_ok", needs_ok: "first", confirmed_at: at } }, 202));
  });
  await page.goto("/chat?with=taskiem");
  await expect(page.getByText("Business wallet")).toBeVisible();
  await expect(page.getByTestId("app-pay-bank")).toHaveCount(0);
  await look(page, "inside-pay");
  await page.getByTestId("wallet-pay").click();
  await expect(page.getByTestId("wallet-pay-to")).toContainText("SwiftGo Logistics Ltd");
  await look(page, "inside-pay-sheet");
  await page.getByTestId("pay-confirm").click();
  await page.getByTestId("pay-pin").fill("4826");
  await page.getByTestId("pay-pin-confirm").click();
  await expect(page.getByTestId("pay-sent")).toBeVisible();
  await look(page, "inside-pay-sent");
  await page.getByTestId("wallet-pay-done").click();
  await page.reload();
  await expect(page.getByText("We have asked Amaka Eze to approve this. Nothing is paid yet.")).toBeVisible();
  await look(page, "inside-approval");
  await page.route("**/v1/business/app-requests/r1/cancel", (r) => ((cards = [payCard("paid", { paid_at: at, how: "wallet", payment: "pw1", paid_by: "Tunde Bello", approved_by: "Amaka Eze" })]), r.fulfill({ status: 204 })));
  await page.getByTestId("app-pay-cancel").click();
  await expect(page.getByText("Approved by")).toBeVisible();
  await look(page, "inside-paid");
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`the app's page for an owner, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    await shop(page);
    await page.route("**/v1/business/apps/swiftgo", (r) => r.fulfill(json({ app: APP })));
    await page.route("**/v1/business/apps/swiftgo/sent", (r) => r.fulfill(json({ customer: {}, sent: [{ id: "s1", command: "send", title: "Send a parcel", state: "done", at, by: "Tunde Bello", amount_kobo: 450_000, approved_by: "Amaka Eze", values: [{ label: "To", value: "Ring Road" }] }, { id: "s2", command: "", title: "It was added", state: "done", at }] })));
    await page.goto("/apps");
    await look(page, `inside-list-${viewport.width}`, true);
    await page.getByRole("link", { name: /SwiftGo/ }).click();
    await expect(page.getByTestId("app-used-for").first()).toContainText("₦4,500");
    await expect(page.getByTestId("app-used-for").first()).toContainText("Amaka Eze approved");
    await page.getByTestId("app-who").getByRole("button").click();
    await page.getByTestId("app-people").getByText("Tunde Bello").click();
    await look(page, `inside-people-${viewport.width}`);
    await page.getByTestId("app-people-save").click();
    await expect(page.getByTestId("app-who")).toContainText("Tunde");
    await look(page, `inside-app-${viewport.width}`, true);
  });

test("staff see the app's page and change nothing", async ({ page }) => {
  await shop(page, { owner: false });
  await page.route("**/v1/business/apps/swiftgo", (r) => r.fulfill(json({ app: APP })));
  await page.route("**/v1/business/apps/swiftgo/sent", (r) => r.fulfill(json({ customer: {}, sent: [] })));
  await page.goto("/apps/swiftgo");
  await expect(page.getByTestId("app-sees").first()).toBeVisible();
  await expect(page.getByTestId("app-sees").first().getByRole("switch")).toBeDisabled();
  await expect(page.getByTestId("app-who")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Remove/ })).toHaveCount(0);
});

const DOC = { app: "app/v1", handle: "swiftgo", name: "SwiftGo", about: "Send a parcel across town", colour: "teal", pays: true, sees: ["name", "phone"], commands: [{ name: "send", title: "Send a parcel", about: "A rider picks it up" }] };
const live = (document: object) => ({ status: "live", rev: 7, document, problems: [], changed: false, live: { version: 1, state: "live", published_at: "2026-12-20T09:00:00Z" }, hosts: [], tools: [], people: 12, plan_ok: true, colours: ["green", "teal"], sees: ["name", "phone"], can_publish: true });


for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const)
  test(`a company opens its app to businesses, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    await shop(page);
    let doc: Record<string, unknown> = DOC;
    await page.route("**/v1/app", (r) => {
      if (r.request().method() === "PUT") doc = (r.request().postDataJSON() as { document: Record<string, unknown> }).document;
      return r.fulfill(json(live(doc)));
    });
    await page.goto("/app?tab=trust");
    await expect(page.getByTestId("app-for-people")).toBeDisabled();
    await expect(page.getByTestId("app-for-changes")).toHaveCount(0);
    await page.getByTestId("app-for-businesses").click();
    await expect(page.getByTestId("app-for-changes")).toContainText("The customer is the shop");
    await look(page, `inside-maker-${viewport.width}`, true);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect.poll(() => doc.for).toEqual(["people", "businesses"]);
  });
