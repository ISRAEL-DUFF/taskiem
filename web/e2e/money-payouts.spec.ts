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

const base = { channel: "paystack/main", name: "Paystack", currency: "NGN", destination: "bank", taken_kobo: 0, late: false, payments: 0, unheard: 0 };
const PAID = { ...base, id: "11111111-1111-4111-8111-111111111111", payout_id: "3090024", status: "paid", net_kobo: 9_820_000, gross_kobo: 10_000_000, fee_kobo: 150_000, taken_kobo: 30_000, settled_at: ago(2), payments: 2, unheard: 1 };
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
      sources: [{ channel: "paystack/main", name: "Paystack", last_ok_at: ago(0), failing: false }],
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
  await look(page, "payouts");

  await page.getByTestId("payout-row").nth(1).getByRole("link").click();
  await expect(page.getByTestId("payout-hero")).toContainText("₦98,200");
  await expect(page.getByTestId("payout-sum")).toContainText("− ₦1,500");
  await expect(page.getByTestId("payout-sale")).toHaveCount(2);
  await expect(page.getByTestId("payout-ask")).toHaveCount(0);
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
  await expect(page.getByText("Connect Paystack, Flutterwave or Moniepoint, and each payout")).toBeVisible();
  await look(page, "payouts-none");
});
