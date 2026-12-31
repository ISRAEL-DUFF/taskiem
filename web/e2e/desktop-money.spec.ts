import { randomUUID } from "node:crypto";
import { expect, test, type Locator, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money on a computer (docs/spec/web-desktop-redesign.md, phase 3): its tabs
// in four named groups, the overview in two columns, and each of its lists
// with the open one beside it; a new invoice with what the customer will see
// changing as it is typed. Invoices and money entered by hand are the
// server's own; payments, bills, payouts and the wallet need companies the
// e2e server has not, so their answers are given here.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const ago = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: "Money Kitchen", email: `money-${randomUUID().slice(0, 8)}@money.test`, name: "Basira", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function make(page: Page, path: string, data: unknown) {
  const r = await page.request.post(path, { headers: { ...H, "Idempotency-Key": randomUUID() }, data });
  expect(r.status(), await r.text()).toBeLessThan(300);
  return (await r.json()) as { id: string; number: string };
}

const invoice = (page: Page, name: string, naira: number) =>
  make(page, "/v1/invoices", { customer: { name, phone: "08031112233" }, lines: [{ description: `Lunch for ${name}`, quantity: 1, unit_kobo: naira * 100 }], fee_paid_by: "business", allow_part_payments: true });

const sideways = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await sideways(page), where).toBeLessThanOrEqual(0);
}

async function box(at: Locator) {
  const b = await at.boundingBox();
  if (!b) throw new Error("it is not on the page");
  return b;
}

/** Where the two stand, so that "beside" is seen, not taken as said. */
async function beside(page: Page, left: string, right: string) {
  const [l, r] = [await box(page.getByTestId(left).first()), await box(page.getByTestId(right).first())];
  expect(l.x + l.width <= r.x, `${right} stands to the right of ${left}`).toBe(true);
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
});

test("Money's tabs are in four named groups, and the overview fills the page", async ({ page }) => {
  await signUp(page);
  await page.goto("/money");
  const tabs = page.getByRole("navigation", { name: "Money", exact: true });
  for (const [group, links] of [
    ["Your money", ["Overview", "Wallet", "Transactions", "Paid to your bank"]],
    ["Owed and lost", ["Leaks", "Fees", "Debtors"]],
    ["Add by hand", ["Upload statement", "Cash and expenses", "Things we have"]],
    ["Set up", ["Labels", "Settings"]],
  ] as const)
    await expect(tabs.getByRole("group", { name: group }).getByRole("link")).toHaveText([...links]);
  await expect(tabs.getByRole("link", { name: "Overview" })).toHaveAttribute("aria-current", "page");
  await axeBoth(page, "Money with nothing in it");

  await make(page, "/v1/money/entries", { kind: "cash", direction: "in", amount_kobo: 8_600_000, description: "Counter sales" });
  await page.reload();
  const kinds = page.getByRole("heading", { name: "Money in by kind" });
  const look = page.getByRole("heading", { name: "To look at" });
  await expect(kinds).toBeVisible();
  await expect(look).toBeVisible();
  const [k, l] = [await box(kinds), await box(look)];
  expect(l.x, "what to look at is on the right").toBeGreaterThan(k.x + 400);
  expect(Math.abs(l.y - k.y), "and level with what came in").toBeLessThan(60);
  await axeBoth(page, "Money");

  // A phone has them in one line, with no group names.
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(tabs.getByRole("group")).toHaveCount(0);
  await expect(tabs.getByRole("link")).toHaveCount(12);
  expect(await sideways(page)).toBeLessThanOrEqual(0);
});

test("an invoice opens beside the list, and who owes stands there while none is open", async ({ page }) => {
  await signUp(page);
  await page.goto("/invoices");
  await expect(page.getByText("No invoices yet.")).toBeVisible();
  await expect(page.getByTestId("split-idle")).toHaveCount(0);
  await axeBoth(page, "no invoices");

  const one = await invoice(page, "Greenfield", 180_000);
  const two = await invoice(page, "Chuka", 128_000);
  const sent = await page.request.post(`/v1/invoices/${one.id}/send`, { headers: H, data: {} });
  expect(sent.status(), await sent.text()).toBeLessThan(300);
  await page.reload();
  const rows = page.getByTestId("invoice");
  await expect(rows).toHaveCount(2);
  const owes = page.getByTestId("invoices-who-owes");
  await expect(owes).toContainText("₦180,000");
  await axeBoth(page, "invoices, and who owes");
  await expect(owes.getByRole("link").nth(1)).toHaveAttribute("href", /^\/money\/owed\?customer=/);

  // Narrowed to the ones sent; opening one keeps that.
  await page.getByRole("group", { name: "Show" }).getByRole("button", { name: "Sent" }).click();
  await expect(rows).toHaveCount(1);
  await expect(page).toHaveURL(/\/invoices\?status=sent$/);
  await rows.first().getByRole("link").click();
  const panel = page.getByRole("region", { name: "The open invoice" });
  await expect(panel.getByRole("heading", { level: 1, name: `Invoice ${one.number}` })).toBeVisible();
  await expect(page).toHaveURL(new RegExp(`/invoices/${one.number}\\?status=sent$`));
  await expect(rows.first().getByRole("link")).toHaveAttribute("aria-current", "true");
  await expect(owes).toHaveCount(0);
  await beside(page, "invoice", "split-panel");
  await axeBoth(page, "an invoice beside the list");

  // Back is the list alone; another kept in the address opens by a link.
  await page.goBack();
  await expect(panel).toHaveCount(0);
  await expect(rows).toHaveCount(1);
  await page.goto(`/invoices/${two.number}`);
  await expect(panel.getByRole("heading", { level: 1, name: `Invoice ${two.number}` })).toBeVisible();
  await expect(rows).toHaveCount(2);

  // By keyboard alone: Enter goes to it, Esc comes back to its row.
  await page.goto("/invoices");
  const row = rows.filter({ hasText: one.number }).getByRole("link");
  await row.focus();
  await page.keyboard.press("Enter");
  await expect(panel).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(panel).toHaveCount(0);
  await expect(row).toBeFocused();

  // Narrower, it is a page of its own.
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto(`/invoices/${one.number}`);
  await expect(page.getByRole("heading", { level: 1, name: `Invoice ${one.number}` })).toBeVisible();
  await expect(rows).toHaveCount(0);
  await axeBoth(page, "one invoice in two columns");
});

test("a new invoice shows what the customer will see, as it is typed", async ({ page }) => {
  await signUp(page);
  await page.goto("/invoices/new");
  const paper = page.getByTestId("invoice-preview");
  await expect(paper).toContainText("Money Kitchen");
  await expect(paper).toContainText("What it is for shows here as you type.");
  await expect(page.getByRole("region", { name: "The open invoice" })).toHaveCount(0);

  await page.getByLabel("Name").fill("Greenfield School");
  await page.getByLabel("Phone number").fill("08031112233");
  await page.getByLabel("Amount (₦)").fill("25,000");
  await expect(paper).toContainText("Amount due");
  await page.getByLabel("Description").fill("Lunch packs, week 1");
  await page.getByLabel("Note for the customer").fill("Thank you.");
  await expect(paper).toContainText("Lunch packs, week 1");
  await expect(paper).toContainText("₦25,000");
  await expect(paper).toContainText("Thank you.");
  await axeBoth(page, "a new invoice with its preview");

  // A list of items: each line, and the total.
  await page.getByLabel("A list of items").check();
  await page.getByLabel("Description").first().fill("Jollof, a cooler");
  await page.getByLabel("Quantity").first().fill("2");
  await page.getByLabel("Price each (₦)").first().fill("45000");
  await expect(paper).toContainText("2 × ₦45,000");
  await expect(paper.locator(".due")).toHaveText("₦90,000");

  // What it said is what is saved.
  const title = await paper.locator(".inv-paper-title").innerText();
  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
  await expect(page.getByTestId("invoice-hero")).toContainText("₦90,000");

  // No room for it on a phone.
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/invoices/new");
  await expect(page.getByLabel("Name")).toBeVisible();
  await expect(paper).toHaveCount(0);
});

test("transactions are a table, whose rows open beside it", async ({ page }) => {
  await signUp(page);
  await page.goto("/money/transactions");
  await expect(page.getByText("No money moved in this period.")).toBeVisible();
  await make(page, "/v1/money/entries", { kind: "cash", direction: "in", amount_kobo: 8_600_000, description: "Counter sales" });
  await make(page, "/v1/money/entries", { kind: "expense", amount_kobo: 1_850_000, description: "Diesel", vendor: "Total Yaba" });
  await page.reload();
  const table = page.getByRole("table").first();
  await expect(table.getByRole("columnheader")).toHaveText(["What", "Account", "Time", "Status", "Amount"]);
  const rows = page.getByTestId("tx-row");
  await expect(rows).toHaveCount(2);
  await expect(rows.filter({ hasText: "Counter sales" })).toContainText("+₦86,000");
  await axeBoth(page, "transactions as a table");

  const tabs = page.getByRole("navigation", { name: "Money", exact: true });
  const before = await box(tabs);
  // Anywhere on the row opens it, not only its words.
  const amount = rows.filter({ hasText: "Counter sales" }).getByRole("cell").last();
  await amount.scrollIntoViewIfNeeded();
  const cell = await box(amount);
  await page.mouse.click(cell.x + cell.width / 2, cell.y + cell.height / 2);
  const panel = page.getByRole("region", { name: "The open transaction" });
  await expect(panel.getByTestId("tx-hero")).toContainText("+₦86,000");
  expect((await box(tabs)).height, "the tabs do not wrap when one opens").toBe(before.height);
  await axeBoth(page, "a transaction beside the table");
});

test("payments, bills, debtors and payouts open beside their lists", async ({ page }) => {
  await signUp(page);
  const pay = (id: string, over: Record<string, unknown>) => ({
    id, saved_id: null, personal: false, payee: "Bayo Rice Mills", bank_name: "GTBank", account: "••6789", account_name: "BAYO ADEWALE",
    amount_kobo: 4_500_000, purpose: "delivery", purpose_note: "", note: "", first_payment: false, changed_account: false, needs_ok: "", status: "paid",
    reason: null, fee_kobo: 2500, run_id: null, started_from: "tools", prepared_by: "user:ada", confirmed_by: "user:ada",
    created_at: ago(0), confirmed_at: ago(0), finished_at: ago(0), again: false, ...over,
  });
  const P = [pay("0192e2e0-0000-7000-8000-00000000a001", {}), pay("0192e2e0-0000-7000-8000-00000000a002", { account_name: "CHIDI OKEKE", amount_kobo: 1_000_000, status: "failed", reason: "account closed", fee_kobo: null })];
  await page.route((u) => u.pathname === "/v1/payments" || u.pathname.startsWith("/v1/payments/"), (r) => {
    const id = new URL(r.request().url()).pathname.split("/")[3];
    return r.fulfill(json(id ? { payment: P.find((p) => p.id === id) } : { payments: P }));
  });
  await page.goto("/payments");
  await expect(page.getByTestId("split-idle").getByTestId("pay-limits")).toBeVisible();
  await axeBoth(page, "Pay people");
  await page.getByTestId("payment").nth(1).click();
  await expect(page).toHaveURL(/\/payments\/0192e2e0-0000-7000-8000-00000000a002$/);
  const paid = page.getByRole("region", { name: "The open payment" });
  await expect(paid.getByTestId("payment-hero")).toContainText("₦10,000");
  await expect(page.getByTestId("payment")).toHaveCount(2);
  await axeBoth(page, "a payment beside the list");
  await paid.getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(/\/payments$/);
  await expect(page.getByTestId("payment").nth(1).getByRole("link")).toBeFocused();

  const B = {
    id: "0192e2e0-0000-7000-8000-00000000c001", link: "l1", supplier: "s1", supplier_name: "Bayo Rice Mills", reference: "INV-0001",
    lines: [{ description: "Rice, 25kg bag", quantity: 20, unit_kobo: 4_100_000, amount_kobo: 82_000_000 }],
    amount_kobo: 82_000_000, paid_kobo: 0, due_kobo: 82_000_000, status: "sent", allow_part_payments: false, disputed: false,
    declared_paid_kobo: 0, paying_kobo: 0, sent_kobo: 0, uncounted_kobo: 0, created_at: ago(1), updated_at: ago(0),
  };
  await page.route((u) => u.pathname === "/v1/bills" || u.pathname === `/v1/bills/${B.id}`, (r) => {
    const u = new URL(r.request().url());
    return r.fulfill(json(u.pathname !== "/v1/bills" ? B : { bills: u.searchParams.get("status") === "paid" ? [] : [B] }));
  });
  await page.goto("/bills");
  await expect(page.getByTestId("split-idle").getByTestId("paying-bills")).toBeVisible();
  await axeBoth(page, "Bills");
  await page.getByTestId("bill").click();
  await expect(page.getByRole("region", { name: "The open bill" }).getByTestId("bill-hero")).toContainText("₦820,000");
  await expect(page.getByTestId("bills-hero")).toBeVisible();
  await axeBoth(page, "a bill beside the list");

  const D = (id: string, name: string, kobo: number, late: number) => ({ customer_id: id, name, owed_kobo: kobo, open: 1, days_late: late, due_soon: false, credit_kobo: 0, ...(late ? { oldest_due: ago(late).slice(0, 10) } : {}) });
  await page.route("**/v1/debtors", (r) => r.fulfill(json({ debtors: [D("key:book:1", "Suleiman", 650_000, 38), D("key:book:2", "Xenos", 5_500_000, 0)], total_kobo: 6_150_000, can_merge: true, revealed: false, merges: [] })));
  await page.goto("/money/owed");
  await axeBoth(page, "Debtors");
  await page.getByTestId("owed-rows").getByRole("link").first().click();
  await expect(page).toHaveURL(/\/money\/owed\?customer=/);
  const who = page.getByRole("region", { name: "The open customer" });
  await expect(who.getByRole("heading", { name: "Suleiman" })).toBeVisible();
  await axeBoth(page, "a debtor beside the list");
  await page.keyboard.press("Tab");
  await who.focus();
  await page.keyboard.press("Escape");
  await expect(who).toHaveCount(0);
  await expect(page).toHaveURL(/\/money\/owed$/);

  const S = { id: "11111111-1111-4111-8111-111111111111", channel: "paystack/main", name: "Paystack", currency: "NGN", destination: "bank", payout_id: "3090024", status: "paid", net_kobo: 9_820_000, gross_kobo: 10_000_000, fee_kobo: 180_000, taken_kobo: 0, late: false, settled_at: ago(2), payments: 1, unheard: 0, listed: "whole", sent_again: false };
  await page.route(/\/v1\/money\/settlements(\/[^?]+)?(\?.*)?$/, (r) =>
    r.fulfill(json(r.request().url().includes(S.id) ? { settlement: S, ask: "", payments: [{ reference: "tr_9sk2", amount_kobo: 10_000_000, fee_kobo: 180_000, occurred_at: ago(3) }] } : { settlements: [S], more: false, held: [], sources: [{ channel: "paystack/main", name: "Paystack", last_ok_at: ago(0), failing: false, unlisted: 0, terminals: [], connected: true }] })));
  await page.goto("/money/payouts");
  await page.getByTestId("payout-row").getByRole("link").or(page.locator('a[data-testid="payout-row"]')).first().click();
  await expect(page.getByTestId("split-panel").getByTestId("payout-hero")).toContainText("₦98,200");
  await axeBoth(page, "a payout beside the list");
});

test("the wallet and the pages that add by hand, in two columns", async ({ page }) => {
  await signUp(page);
  await page.route("**/v1/settings/receive-money", (r) =>
    r.fulfill(json({ available: true, plan: true, on: true, default_owner_type: "business", mode: "live", owner_type: "business", connection: "taskiem", account: { account_number: "9012345678", bank_name: "Wema Bank", account_name: "MONEY KITCHEN" }, two_approvers_above_kobo: 0 })));
  await page.route("**/v1/receive-money/balance", (r) => r.fulfill(json({ available_kobo: 34_250_000, ledger_kobo: 34_250_000, currency: "NGN", at: ago(0) })));
  await page.goto("/money/wallet");
  await expect(page.getByTestId("wallet-balance")).toContainText("₦342,500");
  await beside(page, "wallet-balance", "wallet-statement");
  await axeBoth(page, "the wallet");

  // What was just added is in the list beside the form at once.
  await page.goto("/money/entries");
  await page.getByLabel("Amount (₦)").fill("18500");
  await page.getByLabel("Description").fill("Diesel for the generator");
  await page.getByRole("button", { name: "Add to the money log" }).click();
  await expect(page.getByTestId("wallet-recent")).toContainText("Diesel for the generator");
  await axeBoth(page, "cash and expenses, with the latest movements");
  for (const [path, name] of [["/money/fees", "Fees"], ["/money/statements", "Upload a statement"], ["/money/leaks", "Leaks"], ["/invoices/match", "To match"], ["/invoices/settings", "Invoice settings"]] as const) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
    await axeBoth(page, name);
  }
});
