import { expect, test, type Browser, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Pay a supplier's bill from the wallet on the web (the phone's
// chat/bill_pay_now.dart; docs/spec/invoices-and-money-log.md §6.7), and
// Done that means done. The bill's server is stood in for (page.route): the
// e2e server has no wallets or payments rail to pay a linked bill with
// (api/bill_pay_now_test.go pays them for real); here, what the bill page,
// the chat's bill sheet and the link chat's card show and send. At 390 px,
// axe in both themes.
test.use({ bypassCSP: true, viewport: { width: 390, height: 844 } });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const SHOTS = process.env.SHOTS;

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@paynow.test`, name: `${tenant.split(" ")[0]} Owner`, password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (SHOTS) await page.screenshot({ path: `${SHOTS}/${where.replace(/[^a-z0-9]+/gi, "-")}-${scheme}.png` });
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  await page.emulateMedia({ colorScheme: "light" });
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(page.viewportSize()?.width ?? 390);
}

const ID = "0192e2e0-0000-7000-8000-0000000b2110";
const OPEN = { bank_name: "Wema Bank", account_number: "0123456789", account_name: "Dangote Depot", amount_kobo: 8_300_000 };
const at = (ms: number) => new Date(Date.now() + ms).toISOString();
const BANK = { route: "bank", fee_kobo: 5_375, arrives: "minutes", note: "By bank transfer to Dangote Depot's GTBank · Arrives in minutes", step_up: ["pin", "fingerprint", "passkey"] };
const WALLET = { route: "wallet", fee_kobo: 0, arrives: "now", note: "Taskiem wallet to Taskiem wallet", step_up: ["pin", "fingerprint", "passkey"] };

function bill(over: Record<string, unknown> = {}) {
  const now = new Date().toISOString();
  return {
    id: ID,
    link: "0192e2e0-0000-7000-8000-0000000b9001",
    supplier: "0192e2e0-0000-7000-8000-0000000b5001",
    supplier_name: "Dangote Depot",
    reference: "INV-0042",
    lines: [{ description: "Rice, 50 kg", quantity: 1, unit_kobo: 8_300_000 }],
    amount_kobo: 8_300_000,
    paid_kobo: 0,
    due_kobo: 8_300_000,
    status: "open",
    allow_part_payments: false,
    disputed: false,
    declared_paid_kobo: 0,
    paying_kobo: 0,
    sent_kobo: 0,
    uncounted_kobo: 0,
    ways_to_pay: ["transfer", "taskiem", "wallet_now"],
    transfer: null,
    pay_now: BANK,
    mirrored_at: now,
    created_at: now,
    ...over,
  };
}

interface State {
  bill: ReturnType<typeof bill>;
  /** POST pay-now: its answer. */
  payNow?: (body: Record<string, unknown>) => { status: number; body: unknown };
  /** POST transfer: its answer. */
  transfer?: () => ReturnType<typeof bill>;
  sent: { path: string; body: Record<string, unknown>; key?: string }[];
  quotes: number;
}

/** The bill's server, stood in for, by its id (and `alias`, a card's). */
async function standIn(page: Page, state: State, alias?: string) {
  const ids = [ID, ...(alias ? [alias] : [])].join("|");
  await page.route(new RegExp(`/v1/bills/(${ids})(/transfer|/pay-now)?(\\?.*)?$`), async (r: Route) => {
    const req = r.request();
    const url = new URL(req.url());
    if (req.method() === "POST") {
      const body = (req.postDataJSON() ?? {}) as Record<string, unknown>;
      state.sent.push({ path: url.pathname, body, key: req.headers()["idempotency-key"] });
      if (url.pathname.endsWith("/pay-now")) {
        const out = state.payNow?.(body) ?? { status: 500, body: { error: "no stand-in" } };
        return r.fulfill(json(out.body, out.status));
      }
      if (url.pathname.endsWith("/transfer")) return r.fulfill(json((state.bill = state.transfer?.() ?? state.bill)));
    }
    if (url.searchParams.get("quote") === "true") state.quotes++;
    return r.fulfill(json(state.bill));
  });
  await page.route("**/v1/payments/balance", (r) =>
    r.fulfill(json({ from: "wallet", available_kobo: 20_000_000, wallet: true, quotes_fee: true, add_money: { bank_name: "Wema Bank", account_number: "9876543210", account_name: "Ada Kitchen" } })),
  );
}

test("the owner pays a bill from the wallet on its page: the quote, the PIN, paying followed until paid", async ({ page }) => {
  test.setTimeout(120_000);
  await signUp(page, `Ada Kitchen ${letters()}`);
  const state: State = { bill: bill(), sent: [], quotes: 0 };
  await standIn(page, state);
  await page.goto(`/bills/${ID}`);
  await expect(page.getByTestId("bill-hero")).toContainText("₦83,000");
  // The ways: Pay by transfer, and Pay from wallet (no account number
  // needed: the server says so).
  const buttons = page.getByTestId("bill-pay-button");
  await expect(buttons.getByRole("button", { name: "Pay by transfer" })).toBeVisible();
  await expect(buttons.getByRole("button", { name: "Pay from wallet" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Pay from Taskiem" })).toHaveCount(0);

  // A number was asked for meanwhile: the sheet warns that paying closes it.
  state.bill = bill({ transfer: { state: "open", ...OPEN, expires_at: at(60 * 60_000) } });
  await page.getByRole("button", { name: "Pay from wallet" }).click();
  const sheet = page.getByRole("dialog");
  await expect(sheet.getByTestId("pay-amount")).toHaveText("₦83,000");
  await expect(sheet.getByTestId("bill-pay-route")).toHaveText(BANK.note);
  await expect(sheet.getByTestId("pay-fee")).toHaveText("₦53.75");
  await expect(sheet.getByTestId("bill-pay-balance")).toHaveText("₦200,000");
  await expect(sheet.getByTestId("pay-balance-after")).toHaveText("₦116,946.25");
  await expect(sheet.getByTestId("bill-pay-transfer-open")).toContainText("You asked for a transfer number");
  expect(state.quotes).toBe(1);
  await axeBoth(page, "bill-pay-from-wallet");

  // A wrong PIN: said, typed again.
  state.payNow = (b) => (b.pin === "1234" ? { status: 200, body: { state: "paying", route: "bank", payment: { amount_kobo: 8_300_000 } } } : { status: 403, body: { error: "That PIN is not right. 4 tries left.", code: "pin_wrong" } });
  await expect(sheet.getByTestId("pay-confirm")).toBeDisabled();
  await sheet.getByTestId("pay-pin").fill("9999");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet.getByRole("alert").filter({ hasText: "That PIN is not right" })).toBeVisible();
  await expect(sheet.getByTestId("pay-pin")).toHaveValue("");

  // How it goes changed meanwhile: the sheet again, with the new way.
  state.payNow = () => ({ status: 409, body: { error: "How this bill is paid changed: wallet to wallet", code: "route_changed", pay_now: WALLET } });
  await sheet.getByTestId("pay-pin").fill("1234");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet.getByTestId("bill-pay-changed")).toContainText("How this payment goes has changed");
  await expect(sheet.getByTestId("bill-pay-route")).toHaveText("Taskiem wallet to Taskiem wallet · Free · Arrives at once");
  await expect(sheet.getByTestId("pay-fee")).toHaveCount(0);

  // Paid: paying, followed until it lands.
  state.payNow = (b) => {
    state.bill = bill({ paying_kobo: 8_300_000, ways_to_pay: ["transfer"], pending: { state: "paying", amount_kobo: 8_300_000, since: at(0) } });
    setTimeout(() => (state.bill = bill({ status: "paid", paid_kobo: 8_300_000, due_kobo: 0, ways_to_pay: [] })), 4000);
    return b.pin === "1234" ? { status: 200, body: { state: "paying", route: "wallet", payment: { amount_kobo: 8_300_000 } } } : { status: 403, body: { code: "pin_wrong", error: "no" } };
  };
  await sheet.getByTestId("pay-pin").fill("1234");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet).toHaveCount(0);
  await expect(page.locator(".toast").filter({ hasText: "Paying Dangote Depot. The bill turns Paid when it lands." })).toBeVisible();
  await expect(page.getByTestId("bill-paying")).toHaveText("Paying ₦83,000…");
  await expect(page.getByTestId("bill-pay-button")).toHaveCount(0);
  await expect(page.getByTestId("bill-hero")).toContainText("Paid in full", { timeout: 15_000 });
  await expect(page.getByTestId("bill-paying")).toHaveCount(0);

  const paid = state.sent.filter((s) => s.path.endsWith("/pay-now"));
  expect(paid.map((s) => s.body)).toEqual([
    { pin: "9999", route: "bank" },
    { pin: "1234", route: "bank" },
    { pin: "1234", route: "wallet" },
  ]);
  // Each sent with its key; a new key after each answer.
  expect(paid.every((s) => /^bp-/.test(s.key ?? ""))).toBe(true);
  expect(new Set(paid.map((s) => s.key)).size).toBe(3);
});

test("staff ask to pay from the wallet: sent for approval, said, and no Pay while it waits", async ({ page }) => {
  await signUp(page, `Ada Kitchen ${letters()}`);
  const state: State = { bill: bill({ ways_to_pay: ["transfer", "taskiem", "wallet_approval"], pay_now: { ...BANK, step_up: [] } }), sent: [], quotes: 0 };
  state.payNow = () => {
    state.bill = bill({ paying_kobo: 8_300_000, ways_to_pay: ["transfer"], pending: { state: "approval", approvers: ["Tunde"], amount_kobo: 8_300_000, since: at(0) } });
    return { status: 200, body: { state: "approval", route: "bank", approvers: ["Tunde"] } };
  };
  await standIn(page, state);
  await page.goto(`/bills/${ID}`);
  await expect(page.getByRole("button", { name: "Pay from wallet" })).toHaveCount(0);
  await page.getByRole("button", { name: "Ask to pay from wallet" }).click();
  await expect(page.locator(".toast").filter({ hasText: "Sent to Tunde to approve" })).toBeVisible();
  await expect(page.getByTestId("bill-paying")).toHaveText("Sent to Tunde to approve");
  await expect(page.getByTestId("bill-pay-button")).toHaveCount(0);
  expect(state.sent.map((s) => s.body)).toEqual([{ route: "bank" }]);
  await axeBoth(page, "bill-sent-for-approval");
});

/** A buyer linked to a supplier, with chat tools on. */
async function linked(browser: Browser) {
  const stamp = letters();
  const supplier = await (await browser.newContext()).newPage();
  await signUp(supplier, `Bayo Rice ${stamp}`);
  const buyer = await (await browser.newContext({ viewport: { width: 390, height: 844 } })).newPage();
  await signUp(buyer, `Rivers Foods ${stamp}`);
  await supplier.request.put("/v1/link-settings", { headers: H, data: { findable: true } });
  const found = await (await buyer.request.get(`/v1/links/search?q=${encodeURIComponent(`bayo rice ${stamp}`)}`, { headers: H })).json();
  await buyer.request.post("/v1/links", { headers: H, data: { business: found.results[0].business, role: "supplier" } });
  const id = (await (await supplier.request.get("/v1/links", { headers: H })).json()).links[0].id as string;
  await supplier.request.post(`/v1/links/${id}/accept`, { headers: H });
  const conv = (await (await buyer.request.get("/v1/link-chats", { headers: H })).json()).conversations[0];
  await buyer.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  return { buyer, link: conv.link as string, name: conv.name as string };
}

test("the chat's bill sheet: Done after a transfer number closes it, and Pay does not come back", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser);
  const state: State = { bill: bill({ link, supplier_name: name, ways_to_pay: ["transfer"], pay_now: null }), sent: [], quotes: 0 };
  state.transfer = () => bill({ link, supplier_name: name, ways_to_pay: ["transfer"], pay_now: null, transfer: { state: "open", ...OPEN, expires_at: at(60 * 60_000) } });
  await standIn(buyer, state);
  await buyer.route("**/v1/bills?*", (r) => r.fulfill(json({ bills: [state.bill] })));
  await buyer.route("**/v1/bills/pay", (r) => r.fulfill(json({ workflow_id: null })));
  await buyer.goto(`/chat?with=${link}`);
  const pane = buyer.getByTestId("chat-pane");
  const sheet = buyer.getByTestId("tool-sheet");
  const openBill = async () => {
    await pane.getByRole("button", { name: "Open tools" }).click();
    await buyer.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Bills/ }).first().click();
    await sheet.getByRole("button", { name: /INV-0042/ }).click();
    await expect(sheet.getByTestId("bill-hero")).toContainText("₦83,000");
  };
  await openBill();
  await sheet.getByRole("button", { name: "Pay ₦83,000" }).click();
  await expect(sheet.getByTestId("transfer-head")).toHaveText("Send exactly ₦83,000");
  await sheet.getByRole("button", { name: "Done" }).click();
  // Done: the sheet goes.
  await expect(sheet).toHaveCount(0, { timeout: 5000 });
  expect(state.sent.filter((s) => s.path.endsWith("/transfer"))).toHaveLength(1);

  // Opened again: the number, and Done; never Pay, so no second number.
  await openBill();
  await expect(sheet.getByTestId("transfer-head")).toHaveText("Send exactly ₦83,000");
  await expect(sheet.getByRole("button", { name: /^Pay ₦/ })).toHaveCount(0);
  await expect(sheet.getByTestId("bill-done")).toBeVisible();
  await axeBoth(buyer, "chat-bill-number-open");
  await sheet.getByTestId("bill-done").click();
  await expect(sheet).toHaveCount(0, { timeout: 5000 });
  expect(state.sent.filter((s) => s.path.endsWith("/transfer"))).toHaveLength(1);
});

test("the link chat's bill card: Pay from wallet, then Paying, then nothing to pay", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser);
  const state: State = { bill: bill({ link, supplier_name: name, pay_now: WALLET }), sent: [], quotes: 0 };
  state.payNow = () => {
    state.bill = bill({ link, supplier_name: name, paying_kobo: 8_300_000, ways_to_pay: ["transfer"], pending: { state: "paying", amount_kobo: 8_300_000, since: at(0) } });
    setTimeout(() => (state.bill = bill({ link, supplier_name: name, status: "paid", paid_kobo: 8_300_000, due_kobo: 0, ways_to_pay: [] })), 4000);
    return { status: 200, body: { state: "paying", route: "wallet", payment: { amount_kobo: 8_300_000 } } };
  };
  await standIn(buyer, state);
  await buyer.route(`**/v1/link-chats/${link}/messages**`, (r) =>
    r.request().method() === "GET"
      ? r.fulfill(json({ messages: [{ id: "c2", link, mine: false, kind: "card", card: { doc: "bill", event: "bill", reference: "INV-0042", id: ID, amount_kobo: 8_300_000 }, created_at: at(-60_000) }] }))
      : r.fallback(),
  );
  await buyer.goto(`/chat?with=${link}`);
  const pane = buyer.getByTestId("chat-pane");
  const actions = pane.getByTestId("card-actions");
  await expect(actions.getByRole("button", { name: "Pay from wallet INV-0042" })).toBeVisible();
  await expect(actions.getByRole("button", { name: "Pay ₦83,000 INV-0042" })).toBeVisible();
  await axeBoth(buyer, "link-card-pay-from-wallet");
  await actions.getByRole("button", { name: "Pay from wallet INV-0042" }).click();
  const sheet = buyer.getByTestId("bill-pay-sheet");
  await expect(sheet.getByTestId("bill-pay-route")).toHaveText("Taskiem wallet to Taskiem wallet · Free · Arrives at once");
  await axeBoth(buyer, "link-card-confirm");
  await sheet.getByTestId("pay-pin").fill("1234");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet).toHaveCount(0);
  await expect(pane.getByTestId("bill-pending")).toHaveText("Paying ₦83,000…");
  await expect(actions.getByRole("button")).toHaveCount(0);
  await expect(pane.getByTestId("bill-pending")).toHaveCount(0, { timeout: 15_000 });
  await expect(pane.getByRole("button", { name: /Pay from wallet/ })).toHaveCount(0);
  expect(state.sent.map((s) => s.body)).toEqual([{ pin: "1234", route: "wallet" }]);
});

test("the chat's bill sheet offers Pay from wallet beside Pay by transfer, as the server's ways say", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser);
  const state: State = { bill: bill({ link, supplier_name: name, pay_now: WALLET }), sent: [], quotes: 0 };
  state.payNow = () => {
    state.bill = bill({ link, supplier_name: name, status: "paid", paid_kobo: 8_300_000, due_kobo: 0, ways_to_pay: [] });
    return { status: 200, body: { state: "paid", route: "wallet", payment: { amount_kobo: 8_300_000 } } };
  };
  await standIn(buyer, state);
  await buyer.route("**/v1/bills?*", (r) => r.fulfill(json({ bills: [state.bill] })));
  await buyer.route("**/v1/bills/pay", (r) => r.fulfill(json({ workflow_id: null })));
  await buyer.goto(`/chat?with=${link}`);
  await buyer.getByTestId("chat-pane").getByRole("button", { name: "Open tools" }).click();
  await buyer.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Bills/ }).first().click();
  const sheet = buyer.getByTestId("tool-sheet");
  await sheet.getByRole("button", { name: /INV-0042/ }).click();
  await expect(sheet.getByRole("button", { name: "Pay by transfer" })).toBeVisible();
  await expect(sheet.getByRole("button", { name: "Pay from Taskiem" })).toHaveCount(0);
  await axeBoth(buyer, "chat-bill-pay-from-wallet");
  await sheet.getByRole("button", { name: "Pay from wallet" }).click();
  await expect(sheet.getByTestId("bill-pay-route")).toHaveText("Taskiem wallet to Taskiem wallet · Free · Arrives at once");
  await axeBoth(buyer, "chat-bill-confirm");
  await sheet.getByTestId("pay-pin").fill("1234");
  await sheet.getByTestId("pay-confirm").click();
  await expect(buyer.locator(".toast").filter({ hasText: `Paid ₦83,000 to ${name}` })).toBeVisible();
  await expect(sheet.getByTestId("bill-hero")).toContainText("Paid in full");
  await expect(sheet.getByRole("button", { name: /^Pay/ })).toHaveCount(0);
  expect(state.sent.map((s) => s.body)).toEqual([{ pin: "1234", route: "wallet" }]);
});
