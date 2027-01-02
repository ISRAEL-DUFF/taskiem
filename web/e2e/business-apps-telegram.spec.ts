import { mkdirSync } from "node:fs";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// A person's apps inside Telegram (docs/spec/business-apps.md §6.7;
// pages/TelegramApps.tsx). What the server answers is given here: that
// Telegram's signed data opens these calls and no other is
// api/telegram_you_test.go's. Set APPS_SHOTS to a folder to keep pictures.
test.use({ bypassCSP: true });

const shots = process.env.APPS_SHOTS;
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const SIGNED = "user=%7B%22id%22%3A7301%7D&hash=abc";
const opened = (dark = false) => `#tgWebAppData=${encodeURIComponent(SIGNED)}&tgWebAppVersion=8.0&tgWebAppThemeParams=${encodeURIComponent(JSON.stringify({ bg_color: dark ? "#17212b" : "#ffffff" }))}`;

async function look(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: `${shots}/tg-${name}-${scheme}.png` });
    }
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(wide, `${name} scrolls sideways`).toBeLessThanOrEqual(0);
}

const APP = {
  handle: "gorro", name: "Gorro", about: "Save, borrow and ajo", colour: "purple", company: "Gorro Savings Limited", checked_at: "2026-12-20T09:00:00Z", status: "live",
  commands: [{ name: "save", title: "Save", about: "Add to your savings" }], asks: ["name", "phone"], sees: ["name", "phone"], added: true, reminders: true, help: { phone: "+2348031234567" },
};
const CARD = "0192e2e0-0000-7000-8000-00000000c0";
const card = (view: string, more: Record<string, unknown> = {}): Record<string, unknown> => ({ v: 1, view, handle: "gorro", name: "Gorro", colour: "purple", ...more });
const said = (n: number, c: unknown) => ({ id: `${CARD}${String(n).padStart(2, "0")}`, channel: "web", inbound: false, kind: "app", text: JSON.stringify(c), created_at: new Date().toISOString() });
const HOME = card("answer", {
  command: "balance", title: "Balance", reads: true, at: new Date().toISOString(),
  answer: {
    type: "home", title: "Hello Tolu",
    tiles: [{ label: "Savings", value: "₦45,000" }, { label: "Loan", value: "₦21,000", sub: "due Friday" }, { label: "Your Ajo turn", value: "6th" }, { label: "Cluster", value: "₦240,000" }],
    buttons: ["Save", "Withdraw", "Repay", "Statement"].map((label, i) => ({ label, token: `q1.${i}` })),
  },
});

/** Telegram's window: what the page asks of it is kept in __told. */
async function telegram(page: Page) {
  const strays: string[] = [];
  await page.addInitScript(() => {
    const told: [string, unknown][] = [];
    Object.assign(window, { __told: told, TelegramWebviewProxy: { postEvent: (t: string, d: string) => told.push([t, JSON.parse(d)]) } });
  });
  await page.route("**/v1/**", (r: Route) => {
    strays.push(`${r.request().method()} ${new URL(r.request().url()).pathname}`);
    return r.fulfill(json({ error: "not found" }, 404));
  });
  page.on("request", (q) => {
    if (q.url().includes("/v1/") && q.headers()["x-telegram-init-data"] !== SIGNED) strays.push(`unsigned ${q.url()}`);
  });
  const told = () => page.evaluate(() => (window as unknown as { __told: [string, unknown][] }).__told);
  const back = () => page.evaluate(() => (window as unknown as { Telegram: { WebView: { receiveEvent: (t: string) => void } } }).Telegram.WebView.receiveEvent("back_button_pressed"));
  return { strays, told, back };
}

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const) {
  const at = viewport.width;
  test(`an app's home and its form, inside Telegram on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    const tg = await telegram(page);
    const form = said(1, card("form", { command: "save", title: "Save", form: { type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100, "x-form": { unit: "naira" } }, goal: { type: "string", title: "What for", enum: ["Everyday", "Rent"] } }, required: ["amount"] } }));
    const sure = said(2, card("confirm", { command: "save", title: "Save", request: "r1", state: "asking", pairs: [{ label: "How much", value: "₦5,000" }] }));
    const done = said(3, card("answer", { command: "save", title: "Save", answer: { type: "progress", title: "₦5,000", sub: "Saved for Rent", state: { text: "Saved", tone: "good" }, progress: { value: "₦40,000", target: "₦100,000", percent: 40 } } }));
    let presses = 0;
    await page.route("**/v1/me/apps", (r) => r.fulfill(json({ apps: [APP] })));
    await page.route("**/v1/me/apps/gorro/home", (r) => r.fulfill(json({ card: HOME })));
    await page.route("**/v1/me/app-buttons/*", (r) => (presses++, r.fulfill(json({ messages: [form] }))));
    await page.route("**/v1/me/apps/gorro/commands/save", (r) => {
      expect(r.request().postDataJSON()).toMatchObject({ input: { amount: 5000 }, form: true });
      return r.fulfill(json({ messages: [sure] }));
    });
    await page.route("**/v1/me/app-requests/r1/confirm", (r) => r.fulfill(json({ messages: [done] })));
    await page.route(`**/v1/me/app-cards/${done.id}`, (r) => r.fulfill(json({ message: done })));

    // The list, from the button beside the message box.
    await page.goto(`/tg/apps${opened()}`);
    await expect(page).toHaveURL(/\/tg\/apps$/);
    await expect(page.getByTestId("tg-app")).toContainText("Save, borrow and ajo");
    await look(page, `apps-${at}`);
    await page.getByRole("link", { name: /^Gorro/ }).click();
    await expect(page.getByText("₦45,000")).toBeVisible();
    await look(page, `home-${at}`);
    expect(await tg.told()).toContainEqual(["web_app_setup_back_button", { is_visible: true }]);

    // Its form is the page at once; what it leads to takes its place.
    await page.getByRole("button", { name: "Save", exact: true }).click();
    const sheet = page.getByTestId("app-form");
    await sheet.getByLabel(/How much/).fill("5,000");
    await look(page, `form-${at}`);
    await sheet.getByRole("button", { name: "Go on" }).click();
    await page.getByTestId("app-yes").click();
    await expect(page.getByText("Saved for Rent")).toBeVisible();
    await expect(page.getByTestId("app-form")).toHaveCount(0);
    await look(page, `done-${at}`);
    // Telegram's own Back: to its home, not to the yes already said.
    await tg.back();
    await expect(page.getByText("₦45,000")).toBeVisible();
    await page.getByTestId("tg-close").click();
    expect(await tg.told()).toContainEqual(["web_app_close", {}]);

    // A button in the chat whose command needs filling in: asked once.
    presses = 0;
    await page.goto("about:blank");
    await page.goto(`/tg/app/gorro?b=q1.0${opened()}`);
    await expect(page.getByTestId("app-form")).toBeVisible();
    expect(presses).toBe(1);
    expect(tg.strays).toEqual([]);
  });
}

test("a company's PIN and Taskiem's, inside Telegram", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const tg = await telegram(page);
  const key = { kty: "EC", crv: "P-256", x: "f83OJ3D2xF1Bg8vub9tLe1gHMzV76e8Tus9uPHvRVEU", y: "x_FEzRu9m36HLN_tue659LNpXW6pCyStikYjKIWI5a0" };
  const pin = said(4, card("pin", { command: "withdraw", title: "Withdraw", request: "r2", state: "needs", pin: { for: "Take ₦2,000 out", pairs: [{ label: "To", value: "Your bank" }], digits: 4, key, key_id: "k1", request: "r2" } }));
  const out = said(5, card("answer", { command: "withdraw", title: "Withdraw", answer: { type: "card", title: "₦2,000", sub: "On its way to your bank" } }));
  await page.route(`**/v1/me/app-cards/${pin.id}`, (r) => r.fulfill(json({ message: pin })));
  await page.route(`**/v1/me/app-cards/${out.id}`, (r) => r.fulfill(json({ message: out })));
  await page.route("**/v1/me/app-requests/r2/pin", (r) => {
    expect(r.request().postData()).not.toContain("4826");
    return r.fulfill(json({ messages: [out] }));
  });
  await page.goto(`/tg/card/${pin.id}${opened()}`);
  const sheet = page.getByTestId("app-pin");
  await expect(sheet).toContainText("Not your Taskiem PIN");
  await expect(sheet).toContainText("Telegram does not see it, and it is not in the chat.");
  await look(page, "company-pin");
  await sheet.getByLabel("Your Gorro PIN").fill("4826");
  await sheet.getByRole("button", { name: "Go on" }).click();
  await expect(page.getByText("On its way to your bank")).toBeVisible();

  const now = new Date().toISOString();
  const pay = { id: "ap1", amount_kobo: 500_000, for: "Rent savings", to: "Gorro Savings Limited", until: new Date(Date.now() + 1_200_000).toISOString(), from_wallet: true } as Record<string, unknown>;
  const c = card("pay", { command: "save", title: "Save", request: "r9", state: "asked", pay, answer: { type: "card", title: "₦5,000", sub: "Into Rent" } });
  const payment = { id: "pw1", status: "prepared", saved_id: null, personal: false, payee: "Gorro", bank_name: "Taskiem wallet", account: "••0042", account_name: "GORRO SAVINGS", amount_kobo: 500_000, purpose: "other", purpose_note: "Rent savings, Gorro", note: "", first_payment: false, changed_account: false, needs_ok: "", reason: null, fee_kobo: null, started_from: "card", prepared_by: "you", confirmed_by: null, created_at: now, confirmed_at: null, finished_at: null, again: false, route: "wallet", fee_quote_kobo: 0, balance_kobo: 4_250_000, pays: { kind: "app", title: "Rent savings, Gorro", reference: "sv_201", settled: false } };
  const id = said(6, c).id;
  await page.route(`**/v1/me/app-cards/${id}`, (r) => r.fulfill(json({ message: said(6, c) })));
  await page.route("**/v1/me/payments", (r) => r.fulfill(json({ payment }, 201)));
  await page.route("**/v1/me/payments/pw1/confirm", (r) => {
    if (!(r.request().postDataJSON() as { pin?: string }).pin) return r.fulfill(json({ error: "confirm with your PIN", step_up: "required", methods: ["pin"], operation: "money.pay", target: "payment:pw1", pin_limit_kobo: 10_000_000 }, 403));
    Object.assign(c, { state: "paid", answer: { type: "progress", title: "₦5,000", sub: "Saved for Rent", progress: { value: "₦40,000", target: "₦100,000", percent: 40 } } });
    Object.assign(pay, { paid_at: now, how: "wallet", payment: "pw1" });
    return r.fulfill(json({ payment: { ...payment, status: "paid", confirmed_at: now, finished_at: now, fee_kobo: 0 } }));
  });
  await page.route("**/v1/me/payments/pw1/receipt", (r) => r.fulfill(json({ url: "https://app.taskiem.test/r/abc" })));
  await page.goto("about:blank");
  await page.goto(`/tg/card/${id}${opened(true)}`);
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await look(page, "pay");
  await page.getByTestId("wallet-pay").click();
  await page.getByTestId("pay-confirm").click();
  await expect(page.getByText(/Telegram does not see it/)).toBeVisible();
  await page.getByTestId("pay-pin").fill("4826");
  await look(page, "pay-pin");
  await page.getByTestId("pay-pin-confirm").click();
  await expect(page.getByTestId("pay-sent")).toBeVisible();
  await page.getByTestId("wallet-pay-done").click();
  await expect(page.getByText("Saved for Rent")).toBeVisible();
  await look(page, "paid");
  await page.getByTestId("tg-receipt").click();
  await expect.poll(tg.told).toContainEqual(["web_app_open_link", { url: "https://app.taskiem.test/r/abc" }]);
  expect(tg.strays).toEqual([]);
});

test("finding and adding an app inside Telegram, and a page open too long", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const tg = await telegram(page);
  let added = false;
  const found = { handle: "gorro", name: "Gorro", line: "Save, borrow and ajo", colour: "purple", company: APP.company, kind: "money", added: false, known: false };
  await page.route("**/v1/discover/apps", (r) => r.fulfill(json({ shown: true, kinds: [{ key: "money", name: "Money" }], apps: [found], more: false })));
  await page.route("**/v1/discover/apps/gorro", (r) => r.fulfill(json({ app: { ...APP, added }, kind: "money", line: found.line, examples: [{ command: "balance", title: "Balance", answer: HOME.answer }] })));
  await page.route("**/v1/me/apps/find?*", (r) => r.fulfill(json({ app: { ...APP, added } })));
  await page.route("**/v1/me/apps", (r) => {
    expect(r.request().method()).toBe("POST");
    added = true;
    return r.fulfill(json({ messages: [said(7, HOME)] }));
  });
  await page.route(`**/v1/me/app-cards/${said(7, HOME).id}`, (r) => r.fulfill(json({ message: said(7, HOME) })));
  await page.route("**/v1/me/apps/gorro/home", (r) => (added ? r.fulfill(json({ card: HOME })) : r.fulfill(json({ error: "Add this app first." }, 409))));
  await page.goto(`/tg/apps?find=1${opened()}`);
  await expect(page.getByTestId("found-app")).toBeVisible();
  await look(page, "find");
  await page.getByRole("link", { name: /^Gorro/ }).click();
  await expect(page.getByTestId("discover-app")).toBeVisible();
  await look(page, "find-one");
  await page.getByTestId("discover-app-add").click();
  await expect(page.getByTestId("app-add")).toContainText("What Gorro will see");
  await page.getByTestId("app-add-go").click();
  await expect(page.getByText("₦45,000")).toBeVisible();

  // Opened before it is theirs: what it is, and adding it.
  added = false;
  await page.goto("about:blank");
  await page.goto(`/tg/app/gorro${opened()}`);
  await expect(page.getByTestId("app-add")).toContainText("Gorro Savings Limited");
  await look(page, "add");
  await page.getByTestId("app-add-go").click();
  await expect(page.getByText("₦45,000")).toBeVisible();
  expect(tg.strays).toEqual([]);

  // What Telegram signed is good for an hour.
  await page.route("**/v1/me/apps/gorro/home", (r) => r.fulfill(json({ error: "sign in" }, 401)));
  await page.goto("about:blank");
  await page.goto(`/tg/app/gorro${opened()}`);
  await expect(page.getByRole("heading", { name: "Open it again from the chat" })).toBeVisible();
  await look(page, "ended");
  // Outside Telegram there is nothing to show.
  await page.goto("about:blank");
  await page.goto("/tg/app/gorro");
  await expect(page.getByRole("heading", { name: "Open this in Telegram" })).toBeVisible();
});
