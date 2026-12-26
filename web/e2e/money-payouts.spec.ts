import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money > Paid to your bank (docs/spec/reconciliation-plan.md, R1), the
// server's answers given here: what is held, the payouts, one of them, and
// "I didn't get this" with the message to send, in both themes and at a
// phone's width.
test.use({ bypassCSP: true }); // axe is injected into the page

const SHOTS = process.env.PAYOUTS_SHOTS ?? "";
const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
const ago = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

const base = { channel: "paystack/main", name: "Paystack", currency: "NGN", destination: "bank", taken_kobo: 0, late: false, payments: 0, unheard: 0, listed: "whole", sent_again: false };
const PAID = { ...base, id: "11111111-1111-4111-8111-111111111111", payout_id: "3090024", status: "paid", net_kobo: 9_820_000, gross_kobo: 10_000_000, fee_kobo: 150_000, taken_kobo: 30_000, settled_at: ago(2), payments: 2, unheard: 1, listed: "partly" };
const LATE = { ...base, id: "22222222-2222-4222-8222-222222222222", payout_id: "3090011", status: "pending", net_kobo: 1_250_000, settled_at: ago(6), late: true, payments: 3 };
const BALANCE = { ...base, channel: "flutterwave/main", name: "Flutterwave", id: "55555555-5555-4555-8555-555555555555", payout_id: "41748", status: "paid", net_kobo: 11_989_200, destination: "balance", settled_at: ago(3), payments: 8 };
const DUE = { ...base, id: "33333333-3333-4333-8333-333333333333", payout_id: "3090031", status: "pending", net_kobo: 4_400_000, settled_at: ago(0), payments: 5 };

async function signIn(page: Page) {
  // The theme is the app's own: follow the device, so dark is checked for real.
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

async function look(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
    if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}-${scheme}.png`, fullPage: true });
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
}

test("payouts are listed, one is opened, said not to have arrived, and taken back", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signIn(page);
  let missing = false;
  const one = () => ({ ...PAID, ...(missing ? { missing_at: ago(0), missing_by: "user:1" } : {}) });
  const sent: unknown[] = [];
  await page.route("**/v1/money/settlements*", (r) =>
    r.fulfill(json({
      settlements: [DUE, one(), BALANCE, LATE], more: false,
      held: [{ channel: "paystack/main", name: "Paystack", kobo: 3_150_000, payments: 6, since: ago(1) }],
      sources: [{ channel: "paystack/main", name: "Paystack", last_ok_at: ago(0), failing: false, unlisted: 1, terminals: [], connected: true }],
    })));
  await page.route(`**/v1/money/settlements/${PAID.id}`, (r) =>
    r.fulfill(json({
      settlement: one(), ask: "Hello Paystack. Your record says payout 3090024 of ₦98,200 was paid to our bank account. We have not received it.",
      payments: [
        { reference: "INV-0031-a", amount_kobo: 6_000_000, fee_kobo: 90_000, occurred_at: ago(3), entry_id: "44444444-4444-4444-8444-444444444444" },
        { reference: "tr_9sk2", amount_kobo: 4_000_000, fee_kobo: 60_000, occurred_at: ago(3) },
      ],
    })));
  await page.route(`**/v1/money/settlements/${PAID.id}/missing`, async (r) => {
    const b = r.request().postDataJSON() as { missing: boolean };
    sent.push(b);
    missing = b.missing;
    await r.fulfill(json(one()));
  });

  await page.goto("/money");
  await expect(page.getByTestId("overview-payouts")).toContainText("₦44,000 from Paystack");
  await page.getByTestId("overview-payouts").click();
  await expect(page.getByRole("heading", { level: 1, name: "Paid to your bank" })).toBeVisible();
  await expect(page.getByTestId("payouts-held")).toContainText("₦31,500");
  await expect(page.getByTestId("payout-row")).toHaveCount(4);
  await expect(page.getByTestId("payout-row").nth(2)).toContainText("to your Flutterwave balance");
  await expect(page.getByTestId("payout-row").nth(3)).toContainText("Late");
  await expect(page.getByTestId("payouts-unlisted")).toContainText("one of Paystack's payouts");
  await look(page, "payouts");

  await page.getByTestId("payout-row").nth(1).getByRole("link").click();
  await expect(page.getByTestId("payout-hero")).toContainText("₦98,200");
  await expect(page.getByTestId("payout-sum")).toContainText("− ₦1,500");
  await expect(page.getByTestId("payout-sale")).toHaveCount(2);
  await expect(page.getByTestId("payout-ask")).toHaveCount(0);
  await expect(page.getByText("some are not listed here")).toBeVisible();
  await look(page, "payout");

  await page.getByTestId("payout-missing").click();
  await expect(page.getByRole("dialog")).toContainText("Check your bank for ₦98,200");
  await look(page, "payout-asked");
  await page.getByRole("button", { name: "It did not arrive" }).click();
  await expect(page.getByTestId("payout-ask")).toContainText("payout 3090024");
  await expect(page.getByTestId("payout-missing")).toHaveCount(0);
  await look(page, "payout-missing");
  await page.getByRole("button", { name: "It has arrived" }).click();
  await expect(page.getByTestId("payout-ask")).toHaveCount(0);
  expect(sent).toEqual([{ missing: true }, { missing: false }]);
});

test("with nothing connected, it says what to do", async ({ page }) => {
  await signIn(page);
  await page.goto("/money/payouts");
  await expect(page.getByText("Connect Paystack, Flutterwave, Moniepoint or OPay")).toBeVisible();
  await look(page, "payouts-none");
});

test("a company no longer connected is said to be so", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signIn(page);
  const gone = { last_ok_at: "2026-12-10T08:00:00Z", failing: false, unlisted: 0, terminals: [], connected: false };
  await page.route("**/v1/money/settlements*", (r) =>
    r.fulfill(json({ settlements: [PAID, { ...DUE, status: "unknown" }], more: false, held: [], sources: [{ ...gone, channel: "paystack/main", name: "Paystack" }] })));
  await page.route("**/v1/money/terminal-days*", (r) =>
    r.fulfill(json({ days: [{ ...OPAY, day: "2026-12-09" }], next: "", sources: [{ ...gone, channel: "opay_business/main", name: "OPay" }] })));
  await page.goto("/money/payouts");
  await expect(page.getByTestId("payouts-gone")).toContainText("Paystack is not connected now");
  await expect(page.getByTestId("payouts-gone")).toContainText("Taskiem last heard from it on 10 Dec 2026.");
  await expect(page.getByTestId("terminals-gone")).toContainText("new sales on its terminals do not show here");
  await expect(page.getByTestId("payout-row").nth(1)).toContainText("Not known yet");
  await look(page, "payouts-gone");
});

const OPAY = { channel: "opay_business/main", name: "OPay", sales: 14, sales_kobo: 18_650_000, withdrawals: 0, withdrawn_kobo: 0, fee_kobo: 93_250, taken_kobo: 0, reached_kobo: 18_556_750, untold: 0, pending: 1, missing: 0 };
const MONIE = { ...OPAY, channel: "moniepoint_pos/shop", name: "Moniepoint", sales: 9, sales_kobo: 7_420_000, withdrawals: 3, withdrawn_kobo: 4_500_000, fee_kobo: 0, reached_kobo: 11_920_000, untold: 12, pending: 0 };
const SALE = {
  entry_id: "66666666-6666-4666-8666-666666666666", channel: "opay_business/main", name: "OPay", kind: "pos_sale", status: "settled", reference: "2334345345345245", terminal: "2033ABCD", terminal_name: "Counter 1",
  method: "card", amount_kobo: 1_000_000, fee_kobo: 5_000, reached_kobo: 995_000, occurred_at: "2026-12-21T13:10:00Z",
};

test("terminals show each day into the account, and a sale said not to have reached it", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await signIn(page);
  let missing = false;
  const sale = () => ({ ...SALE, ask: "Hello OPay. A sale of ₦10,000 on terminal 2033ABCD, reference 2334345345345245, is approved on your record. It has not reached our account with you.", ...(missing ? { missing_at: ago(0), missing_by: "user:1" } : {}) });
  const today = () => ({ ...OPAY, day: "2026-12-21", missing: missing ? 1 : 0 });
  const sent: unknown[] = [];
  await page.route("**/v1/money/terminal-days*", (r) =>
    r.fulfill(json(
      r.request().url().includes("before=")
        ? { days: [{ ...OPAY, day: "2026-12-14" }], next: "", sources: [] }
        : { days: [today(), { ...MONIE, day: "2026-12-21" }, { ...OPAY, day: "2026-12-20" }], next: "2026-12-20", sources: [{ channel: "opay_business/main", name: "OPay", last_ok_at: ago(0), failing: false, unlisted: 0, terminals: ["Counter 2"], connected: true }] },
    )));
  await page.route("**/v1/money/terminal-days/2026-12-21*", (r) =>
    r.fulfill(json(
      r.request().url().includes("moniepoint")
        ? { day: { ...MONIE, day: "2026-12-21" }, sales: [{ ...SALE, entry_id: "7", name: "Moniepoint", kind: "pos_withdrawal", fee_kobo: undefined, reached_kobo: undefined }] }
        : { day: today(), sales: [sale(), { ...SALE, entry_id: "8", status: "pending", reference: "2334345345345300", method: "transfer", fee_kobo: undefined, reached_kobo: undefined }] },
    )));
  await page.route(`**/v1/money/terminal-sales/${SALE.entry_id}`, (r) => r.fulfill(json(sale())));
  await page.route(`**/v1/money/terminal-sales/${SALE.entry_id}/missing`, async (r) => {
    const b = r.request().postDataJSON() as { missing: boolean };
    sent.push(b);
    missing = b.missing;
    await r.fulfill(json(sale()));
  });

  await page.goto("/money");
  await expect(page.getByTestId("overview-terminals")).toContainText("Into your OPay account");
  await page.getByTestId("overview-terminals").click();
  await expect(page.getByRole("heading", { name: "Into your Moniepoint and OPay accounts" })).toBeVisible();
  await expect(page.getByTestId("terminal-day").first()).toContainText("₦185,567.50");
  await expect(page.getByTestId("terminal-day").nth(1)).toContainText("Before charges");
  await expect(page.getByText("Connect Paystack")).toHaveCount(0);
  await expect(page.getByTestId("terminals-unread")).toContainText("the sales of Counter 2 lately");
  await look(page, "terminals");
  await page.getByRole("button", { name: "Show older days" }).click();
  await expect(page.getByTestId("terminal-day")).toHaveCount(4);
  await expect(page.getByRole("button", { name: "Show older days" })).toHaveCount(0);

  await page.getByTestId("terminal-day").nth(1).getByRole("link").click();
  await expect(page.getByTestId("terminal-hero")).toContainText("does not tell Taskiem its charges");
  await expect(page.getByTestId("terminal-sum")).not.toContainText("charges");
  await look(page, "terminal-day-moniepoint");
  await page.getByRole("link", { name: "Back to Paid to your bank" }).click();
  await page.getByTestId("terminal-day").first().getByRole("link").click();
  await expect(page.getByTestId("terminal-sum")).toContainText("− ₦932.50");
  await expect(page.getByText("1 is not finished yet, and is not counted here.")).toBeVisible();
  await look(page, "terminal-day");

  await page.getByTestId("terminal-sale").first().getByRole("link").click();
  await expect(page.getByTestId("sale-hero")).toContainText("OPay says ₦9,950 of this reached your OPay account");
  await expect(page.getByTestId("sale-ask")).toHaveCount(0);
  await look(page, "terminal-sale");
  await page.getByTestId("sale-missing").click();
  await expect(page.getByRole("dialog")).toContainText("₦9,950 in your OPay app around 14:10");
  await page.getByRole("button", { name: "It did not arrive" }).click();
  await expect(page.getByTestId("sale-ask")).toContainText("2334345345345245");
  await look(page, "terminal-sale-missing");
  await page.getByRole("link", { name: "Back to OPay, 21 Dec 2026" }).click();
  await expect(page.getByTestId("terminal-hero")).toContainText("1 you didn't get");
  await page.getByTestId("terminal-sale").first().getByRole("link").click();
  await page.getByRole("button", { name: "It has arrived" }).click();
  await expect(page.getByTestId("sale-ask")).toHaveCount(0);
  expect(sent).toEqual([{ missing: true }, { missing: false }]);
});
