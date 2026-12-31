import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { mkdirSync } from "node:fs";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money in that is not for an invoice, phase 2 on the web
// (docs/spec/money-in-not-for-an-invoice.md §8): To match's two headings
// and the Not for an invoice sheet, To send back, the transaction's What it
// was with Undo, Money in by kind, and Not a leak asking what the money was.
// The pages are checked with axe in both themes at 360, 390 and 1280 px
// against a stand-in for the money routes; the last test explains a
// payment and undoes it against the real server.
test.use({ bypassCSP: true }); // axe is injected into the page

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      if (!localStorage.getItem("taskiem-theme")) localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

const H = { "X-Taskiem-Request": "1" };
// Pictures of each state, for a person to look at (not compared).
const SHOTS = process.env.MONEYIN_SHOTS ?? "";

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
const now = new Date().toISOString();
const ago = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

const OWED = "0192e2e0-0000-7000-8000-00000000a101";
const NOT_EXPLAINED = "0192e2e0-0000-7000-8000-00000000a102";
const SEND_BACK = "0192e2e0-0000-7000-8000-00000000a103";
const PAYOUT = "0192e2e0-0000-7000-8000-00000000a104";

const REASONS = {
  reasons: [
    { reason: "owner_money", label: "Owner's money", meaning: "The owner or a partner put their own money in", account: "Owner's money put in" },
    { reason: "loan", label: "A loan", meaning: "Money borrowed, to be paid back", account: "Loans received" },
    { reason: "own_transfer", label: "From our own account", meaning: "Moved from another of our accounts", account: "Transfers between own accounts" },
    { reason: "sale", label: "A sale with no invoice", meaning: "A customer paid for something we did not invoice", account: "Sales" },
    { reason: "not_ours", label: "Not ours: to send back", meaning: "Sent to us by mistake", account: "Money to send back" },
    { reason: "other", label: "Other", meaning: "Anything else, in your own words; counted as other income", account: "Other income" },
  ],
  words: [
    { words: "Grant from LSETF", uses: 1, last_used_at: ago(2) },
    { words: "POS settlement", uses: 6, last_used_at: ago(1) },
    { words: "Money back from a supplier", uses: 3, last_used_at: ago(4) },
  ],
};

const explanation = (over: Record<string, unknown> = {}) => ({
  id: "0192e2e0-0000-7000-8000-00000000a201",
  entry_id: NOT_EXPLAINED,
  reason: "loan",
  note: "From Mama Bisi",
  amount_kobo: 4_000_000,
  what_it_was: "A loan: From Mama Bisi",
  account: "Loans received",
  how: "person",
  by: "someone",
  at: ago(1),
  ...over,
});

/** The stand-in for the money routes the pages read. */
async function standIn(page: Page, asked: { path: string; body: unknown }[]) {
  await page.route("**/v1/money/suggestions", (r) => r.fulfill(json({ suggestions: [] })));
  await page.route(/\/v1\/invoices(\?|$)/, (r) => r.fulfill(json({ invoices: [] })));
  await page.route(/\/v1\/money\/reasons(\?|$)/, (r) => r.fulfill(json(REASONS)));
  await page.route(/\/v1\/money\/unmatched(\?|$)/, (r) =>
    r.fulfill(
      json({
        payments: [
          { entry_id: OWED, amount_kobo: 2_500_000, channel: "paystack/main", reference: "TRF-88213", received_at: ago(2), kind: "account_credit", could_be_owed: true, owed_why: "It could be for INV-0104 (the same amount is due)." },
          { entry_id: NOT_EXPLAINED, amount_kobo: 10_000_000, left_kobo: 4_000_000, channel: "iswallet/taskiem", reference: "", received_at: ago(1), kind: "account_credit", could_be_owed: false },
        ],
        orders: [],
        claims: [],
        to_send_back: [{ ...explanation({ id: "0192e2e0-0000-7000-8000-00000000a202", entry_id: SEND_BACK, reason: "not_ours", note: "Meant for Bola's shop", amount_kobo: 1_500_000, what_it_was: "Not ours: to send back: Meant for Bola's shop", account: "Money to send back" }), channel: "paystack/main", reference: "TRF-77120", received_at: ago(3), offered_payout: PAYOUT }],
      }),
    ),
  );
  await page.route(/\/v1\/money\/entries\/[^/]+\/explain$/, (r) => {
    const body = r.request().postDataJSON() as Record<string, unknown>;
    asked.push({ path: new URL(r.request().url()).pathname, body });
    return r.fulfill(json(explanation({ reason: body.reason, note: body.note ?? "", words: body.words ?? "", amount_kobo: body.amount_kobo ?? 4_000_000, what_it_was: body.reason === "other" ? `Other: ${body.words}` : "Owner's money" })));
  });
  await page.route(/\/v1\/money\/explanations\/[^/]+\/(undo|sent-back)$/, (r) => {
    asked.push({ path: new URL(r.request().url()).pathname, body: r.request().postDataJSON() });
    return r.fulfill(json(explanation({ undone_at: now, undone_by: "someone" })));
  });
}

async function check(page: Page, where: string, width: number, scheme: string, shot?: string) {
  const vs = await axe(page);
  expect(vs, describe(where, vs)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), `${where} fits ${width} px`).toBeLessThanOrEqual(width);
  if (SHOTS && shot && (width === 360 || width === 1280)) {
    mkdirSync(SHOTS, { recursive: true });
    // A sheet scrolls inside itself: a tall window shows all of it.
    const sheet = (await page.locator(".modal").count()) > 0;
    if (sheet) await page.setViewportSize({ width, height: 2000 });
    await page.screenshot({ path: `${SHOTS}/${shot}-${width}-${scheme}.png`, fullPage: !sheet });
    if (sheet) await page.setViewportSize({ width, height: 900 });
  }
}

for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`money not for an invoice passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const asked: { path: string; body: unknown }[] = [];
      await standIn(page, asked);

      // To match: Could be owed (with why) and Not explained yet, To send back below.
      await page.goto("/invoices/match");
      await expect(page.getByTestId("could-be-owed")).toBeVisible();
      await expect(page.getByTestId("not-explained")).toBeVisible();
      await expect(page.getByTestId("owed-why")).toContainText("It could be for INV-0104 (the same amount is due).");
      await expect(page.getByTestId("to-send-back")).toContainText("₦15,000");
      await check(page, "To match with both headings", width, scheme, "01-to-match");

      // The sheet: the five reasons, the business's own words most used first, Other…, a note, the amount.
      const card = page.getByTestId("waiting-payment").filter({ hasText: "₦100,000" });
      await card.getByRole("button", { name: /^Not for an invoice/ }).click();
      const sheet = page.getByTestId("explain-sheet");
      await expect(sheet.getByTestId("quick-words").getByRole("radio")).toHaveCount(3);
      await expect(sheet.getByTestId("quick-words").locator("label").first()).toHaveText("POS settlement");
      await expect(sheet.getByLabel("Amount (₦)")).toHaveValue("40000");
      // An owner may tick Always (phase 4, money-recognised.spec.ts); left unticked here.
      await expect(sheet.getByRole("checkbox", { name: /^Always treat money from this payer/ })).not.toBeChecked();
      await check(page, "the Not for an invoice sheet", width, scheme, "02-sheet");
      await sheet.getByRole("button", { name: "Save" }).click();
      await expect(sheet.getByRole("alert")).toHaveText("Choose what the money was.");
      await sheet.getByRole("radio", { name: /Other…/ }).check();
      await sheet.getByLabel("What it was, in your own words").fill("x".repeat(61));
      await sheet.getByRole("button", { name: "Save" }).click();
      await expect(sheet.getByRole("alert")).toContainText("at most 60 characters");
      await check(page, "the sheet with Other… typed", width, scheme, "03-sheet-other");
      await sheet.getByRole("radio", { name: /Owner's money/ }).check();
      await sheet.getByLabel("Amount (₦)").fill("25,000");
      await sheet.getByLabel("Note (optional)").fill("Ada put it in");
      await sheet.getByRole("button", { name: "Save" }).click();
      await expect(sheet).toHaveCount(0);
      await expect(page.getByTestId("match-status")).toContainText("marked as Owner's money");
      expect(asked.at(-1)).toEqual({ path: `/v1/money/entries/${NOT_EXPLAINED}/explain`, body: { reason: "owner_money", note: "Ada put it in", amount_kobo: 2_500_000 } });

      // To send back: Sent back, the money Taskiem found offered.
      await page.getByRole("button", { name: /^Sent back: ₦15,000/ }).click();
      const back = page.getByTestId("sent-back-sheet");
      await expect(back.getByRole("radio", { name: /The money we sent out/ })).toBeChecked();
      await check(page, "the Sent back sheet", width, scheme, "04-sent-back");
      await back.getByRole("button", { name: "Save" }).click();
      await expect(back).toHaveCount(0);
      expect(asked.at(-1)?.body).toEqual({ payout: PAYOUT });

      // The transaction's page: What it was with Undo, an undone one shown undone, What it paid for beside it.
      await page.route(`**/v1/money/entries/${NOT_EXPLAINED}`, (r) =>
        r.fulfill(
          json({
            revealed: false,
            payer: "A••• O•••",
            entry: {
              id: NOT_EXPLAINED, movement: NOT_EXPLAINED, kind: "account_credit", direction: "in", amount_kobo: 10_000_000, status: "settled", channel: "iswallet/taskiem", reference: "",
              when: ago(1), recorded_at: ago(1), source: "event", to_match: false, what_it_was: "A loan: From Mama Bisi", statuses: 1,
              history: [{ status: "settled", kind: "account_credit", amount_kobo: 10_000_000, at: ago(1), source: "event" }],
              counts: [{ what: "invoice", id: "i1", number: "INV-0104", amount_kobo: 6_000_000 }],
            },
            explanations: [explanation(), explanation({ id: "0192e2e0-0000-7000-8000-00000000a203", reason: "other", words: "POS settlement", note: "", what_it_was: "Other: POS settlement", at: ago(2), undone_at: ago(1), undone_by: "someone" })],
          }),
        ),
      );
      await page.goto(`/money/transactions/${NOT_EXPLAINED}`);
      const what = page.getByTestId("tx-what");
      await expect(what.getByTestId("tx-explanation")).toHaveCount(2);
      await expect(what.locator('[data-state="undone"]')).toContainText("Undone");
      await expect(page.getByTestId("tx-counts")).toContainText("INV-0104");
      await check(page, "the transaction's page with What it was", width, scheme, "05-transaction");
      await what.getByRole("button", { name: "Undo: A loan: From Mama Bisi" }).click();
      await expect(page.getByTestId("tx-status")).toContainText("Undone");
      expect(asked.at(-1)?.path).toBe("/v1/money/explanations/0192e2e0-0000-7000-8000-00000000a201/undo");

      // Money > Overview: Money in by kind, Income under Money in.
      await page.route(/\/v1\/money\/summary\?/, (r) =>
        r.fulfill(
          json({
            from: ago(30), to: now, in_settled_kobo: 23_400_000, in_pending_kobo: 0, out_settled_kobo: 5_000_000, out_pending_kobo: 0, fees_kobo: 15_000, channels: [], invoices_paid: 2, invoices_paid_kobo: 6_000_000,
            leaks_opened: 1, leaks_opened_kobo: 2_500_000, leaks_open: 1, leaks_open_kobo: 2_500_000, recovered_kobo: 0, income_kobo: 15_400_000, not_explained: 1, not_explained_kobo: 4_000_000,
            in_by_kind: {
              invoices_and_orders_kobo: 6_000_000, sales_kobo: 3_000_000, owner_money_kobo: 4_000_000, loans_kobo: 2_500_000, own_transfers_kobo: 0, other_kobo: 900_000,
              other_by_words: [{ words: "POS settlement", kobo: 500_000 }, { words: "Grant from LSETF", kobo: 400_000 }], to_send_back_kobo: 1_500_000, customer_credit_kobo: 1_000_000, not_explained_kobo: 4_500_000,
            },
          }),
        ),
      );
      await page.goto("/money?period=month");
      const kinds = page.getByTestId("money-by-kind");
      await expect(kinds.getByTestId("by-kind-income")).toContainText("₦154,000");
      await expect(kinds.getByRole("link", { name: /Loans/ })).toHaveAttribute("href", /matched=explained&reason=loan/);
      await expect(kinds.getByRole("link", { name: /Not explained yet/ })).toHaveAttribute("href", "/invoices/match");
      await expect(page.getByTestId("money-income")).toContainText("Income ₦154,000");
      await kinds.scrollIntoViewIfNeeded();
      await check(page, "Money in by kind", width, scheme, "06-by-kind");

      // Leaks: Not a leak on money in asks what the money was; I don't know yet still closes.
      await page.route(/\/v1\/money\/leaks\?/, (r) =>
        r.fulfill(json({ leaks: [{ id: "l1", kind: "unmatched", entry_id: OWED, amount_kobo: 2_500_000, detail: "₦25,000 came in on 5 Dec and matches no invoice yet. It could be for INV-0104 (the same amount is due).", status: "open", opened_at: ago(1) }], totals: { open: 1, open_kobo: 2_500_000, recovered_kobo: 0 } })),
      );
      let closed: unknown;
      await page.route("**/v1/money/leaks/l1/close", (r) => {
        closed = r.request().postDataJSON();
        return r.fulfill(json({ id: "l1", kind: "unmatched", amount_kobo: 2_500_000, detail: "x", status: "not_a_leak", opened_at: ago(1), explanation: explanation({ reason: "sale", what_it_was: "A sale with no invoice" }) }));
      });
      await page.goto("/money/leaks");
      await page.getByRole("button", { name: "Close…" }).click();
      await page.getByRole("radio", { name: /^Not a leak/ }).check();
      const ask = page.getByTestId("leak-reason");
      await expect(ask.getByRole("radio", { name: /I don't know yet/ })).toBeVisible();
      await check(page, "Not a leak asking what the money was", width, scheme, "07-leak");
      await page.getByRole("button", { name: "Close leak" }).click();
      await expect(page.getByText("Say what the money was, or choose I don't know yet.")).toBeVisible();
      await ask.getByRole("radio", { name: /A sale with no invoice/ }).check();
      await page.getByRole("button", { name: "Close leak" }).click();
      await expect(page.getByTestId("leak-status")).toContainText("A sale with no invoice");
      expect(closed).toEqual({ status: "not_a_leak", explain: { reason: "sale" } });
    });

// --- today's figures made right (docs/spec/reconciliation-plan.md, R0) ---

for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`payouts of sales counted once, by terminal, at ${width} px, ${scheme} theme`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const asked: { path: string; body: unknown }[] = [];
      let twice: unknown = { count: 2, amount_kobo: 11_940_000, words: ["POS settlement"] };
      await page.route("**/v1/money/suggestions", (r) => r.fulfill(json({ suggestions: [] })));
      await page.route(/\/v1\/invoices(\?|$)/, (r) => r.fulfill(json({ invoices: [] })));
      await page.route(/\/v1\/money\/unmatched(\?|$)/, (r) => r.fulfill(json({ payments: [], orders: [], claims: [], to_send_back: [], ...(twice ? { counted_twice: twice } : {}) })));
      await page.route("**/v1/money/settlements/review", (r) => {
        asked.push({ path: "review", body: r.request().postDataJSON() });
        twice = undefined;
        return r.fulfill(json({ changed: 2, amount_kobo: 11_940_000 }));
      });
      let name = "";
      await page.route("**/v1/money/terminals", (r) => {
        const body = r.request().postDataJSON() as { name: string };
        asked.push({ path: "terminal", body });
        name = body.name;
        return r.fulfill(json(body));
      });
      await page.route(/\/v1\/money\/summary\?/, (r) =>
        r.fulfill(
          json({
            from: ago(7), to: now, in_settled_kobo: 10_500_000, in_pending_kobo: 0, out_settled_kobo: 0, out_pending_kobo: 0, fees_kobo: 60_000, invoices_paid: 0, invoices_paid_kobo: 0,
            leaks_opened: 0, leaks_opened_kobo: 0, leaks_open: 0, leaks_open_kobo: 0, recovered_kobo: 0, income_kobo: 10_500_000, not_explained: 0, not_explained_kobo: 0, payouts_kobo: 11_940_000, withdrawn_kobo: 2_000_000,
            channels: [{ channel: "moniepoint_pos/shop", in_settled_kobo: 10_000_000, in_pending_kobo: 0, out_settled_kobo: 0, out_pending_kobo: 0, fees_kobo: 60_000, movements: 4, withdrawn_kobo: 2_000_000 }],
            terminals: [
              { channel: "moniepoint_pos/shop", terminal: "P260302358597", ...(name ? { name } : {}), sales_kobo: 7_000_000, sales: 2, withdrawn_kobo: 0, withdrawals: 0, fees_kobo: 35_000 },
              { channel: "moniepoint_pos/shop", terminal: "P260302358611", name: "Counter 2", sales_kobo: 3_000_000, sales: 1, withdrawn_kobo: 2_000_000, withdrawals: 1, fees_kobo: 25_000 },
            ],
            in_by_kind: { invoices_and_orders_kobo: 0, sales_kobo: 10_000_000, owner_money_kobo: 0, loans_kobo: 0, own_transfers_kobo: 0, other_kobo: 0, other_by_words: [], to_send_back_kobo: 0, customer_credit_kobo: 0, not_explained_kobo: 500_000 },
          }),
        ),
      );

      await page.goto("/money?period=week");
      await expect(page.getByTestId("money-in")).toContainText("₦105,000");
      const moved = page.getByTestId("money-moved");
      await expect(moved).toContainText("₦119,400");
      await expect(moved).toContainText("₦20,000");
      await expect(moved.getByTestId("moved-payouts")).toHaveAttribute("href", /reason=settlement/);
      await expect(page.getByTestId("overview-counted-twice")).toContainText("Counted twice?₦119,400 in");
      await check(page, "the overview with payouts and terminals", width, scheme, "20-overview");
      await page.getByRole("button", { name: "Name terminal P260302358597" }).click();
      await page.getByRole("dialog").getByLabel(/^Name/).fill("Counter 1");
      await check(page, "naming a terminal", width, scheme, "21-name-terminal");
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByTestId("terminal-row").first()).toContainText("Counter 1");
      expect(asked.at(-1)).toEqual({ path: "terminal", body: { channel: "moniepoint_pos/shop", terminal: "P260302358597", name: "Counter 1" } });

      await page.getByTestId("overview-counted-twice").click();
      const card = page.getByTestId("counted-twice");
      await expect(card).toContainText("₦119,400 marked “POS settlement” may be counted twice");
      await check(page, "To match asking about payouts", width, scheme, "22-counted-twice");
      await card.getByRole("button", { name: "Yes, count it once" }).click();
      await expect(card).toHaveCount(0);
      await expect(page.getByTestId("match-status")).toContainText("no longer counted twice");
      expect(asked.at(-1)).toEqual({ path: "review", body: { payouts: true } });
    });

// --- the phase 2 leftovers: Record what was sold, the offered sale, a
// family's claim beside explained money, the Sales filter, names ---

const SOLD = "0192e2e0-0000-7000-8000-00000000a301";
const OFFERED = "0192e2e0-0000-7000-8000-00000000a302";
const WAITING_SALE = "0192e2e0-0000-7000-8000-00000000a303";
const RICE = "0192e2e0-0000-7000-8000-00000000a311";
const GARRI = "0192e2e0-0000-7000-8000-00000000a312";

const STOCK = {
  keeps_stock: true,
  catalogue: "products",
  items: [
    { id: RICE, name: "Rice", available: true, stock: 10, unit: "bag", price_kobo: 3_000_000 },
    { id: GARRI, name: "Garri", available: true, stock: 5, unit: "bag" },
    { id: "0192e2e0-0000-7000-8000-00000000a313", name: "Ankara fabric", available: false, stock: 20, unit: "yard", material: true },
  ],
};

const saleExplanation = (over: Record<string, unknown> = {}) =>
  explanation({
    id: "0192e2e0-0000-7000-8000-00000000a321",
    entry_id: SOLD,
    reason: "sale",
    note: "Walk-in",
    amount_kobo: 6_000_000,
    what_it_was: "A sale with no invoice: Walk-in",
    account: "Sales",
    by: "0192e2e0-0000-7000-8000-00000000aaaa",
    by_name: "Bisi Ade",
    sale: { id: "0192e2e0-0000-7000-8000-00000000a322", reference: "S-7QX4KD", items: "2 bags Rice" },
    ...over,
  });

/** The stand-in for the leftovers' routes; `sale` answers each POST …/sale in turn. */
async function leftoversStandIn(page: Page, asked: { path: string; body: unknown; key?: string }[], sale: { status: number; body: unknown }[]) {
  await page.route("**/v1/money/suggestions", (r) => r.fulfill(json({ suggestions: [] })));
  await page.route(/\/v1\/invoices(\?|$)/, (r) => r.fulfill(json({ invoices: [] })));
  await page.route(/\/v1\/money\/reasons(\?|$)/, (r) => r.fulfill(json(REASONS)));
  await page.route(/\/v1\/stock$/, (r) => r.fulfill(json(STOCK)));
  await page.route(/\/v1\/money\/unmatched(\?|$)/, (r) =>
    r.fulfill(
      json({
        payments: [
          { entry_id: SOLD, amount_kobo: 10_000_000, channel: "paystack/main", reference: "TRF-55100", received_at: ago(0), kind: "payment", could_be_owed: false },
          {
            entry_id: OFFERED, amount_kobo: 9_000_000, channel: "moniepointpos/shop", reference: "POS-2231", received_at: ago(0), kind: "pos_sale", could_be_owed: false,
            offered_sale: { id: WAITING_SALE, reference: "S-12", amount_kobo: 9_000_000, items: "2 bags Rice, 1 Garri", sold_at: ago(0) },
          },
        ],
        orders: [],
        claims: [
          {
            id: "c1", family_id: "f1", student_id: "st1", student: "ADM-104", name: "Tobi Ade", class: "JSS 2", amount_kobo: 4_000_000, paid_on: ago(2).slice(0, 10), how: "transfer", reference: "GTB/88", status: "open", created_at: ago(1),
            explained: [{ ...explanation({ id: "0192e2e0-0000-7000-8000-00000000a331", entry_id: NOT_EXPLAINED, reason: "other", words: "Donation", note: "", what_it_was: "Donation", account: "Other income", by_name: "Ada Bursar" }), channel: "paystack/main", reference: "TRF-1", received_at: ago(2), entry_amount_kobo: 4_000_000 }],
          },
        ],
        to_send_back: [],
      }),
    ),
  );
  await page.route(/\/v1\/money\/entries\/[^/]+\/sale$/, (r) => {
    const body = r.request().postDataJSON() as Record<string, unknown>;
    asked.push({ path: new URL(r.request().url()).pathname, body, key: r.request().headers()["idempotency-key"] });
    const next = body.sale_id ? { status: 200, body: { sale: { id: WAITING_SALE, reference: "S-12", status: "matched" } } } : (sale.shift() ?? { status: 500, body: {} });
    return r.fulfill({ status: next.status, contentType: "application/json", body: JSON.stringify(next.body) });
  });
  await page.route(/\/v1\/money\/explanations\/[^/]+\/undo$/, (r) => {
    asked.push({ path: new URL(r.request().url()).pathname, body: r.request().postDataJSON() });
    return r.fulfill(json(explanation({ undone_at: now, undone_by: "someone" })));
  });
}

for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`money in as a sale, a claim beside explained money and the Sales filter pass axe and fit ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const asked: { path: string; body: unknown; key?: string }[] = [];
      const sale = [
        { status: 503, body: { error: "unavailable" } },
        { status: 409, body: { error: "too_much", code: "too_much" } },
        { status: 201, body: { explanation: saleExplanation(), sale: { id: "0192e2e0-0000-7000-8000-00000000a322", reference: "S-7QX4KD", status: "explained" } } },
      ];
      await leftoversStandIn(page, asked, sale);

      // To match: the sale Taskiem offers, and a family's claim beside money someone explained.
      await page.goto("/invoices/match");
      const offered = page.getByTestId("offered-sale");
      await expect(offered).toContainText("Sale S-12 (2 bags Rice, 1 Garri) — same day, same amount");
      const claim = page.getByTestId("claim-explained");
      await expect(claim).toContainText("Maybe this: ₦40,000 on");
      await expect(claim).toContainText("via Paystack (main), marked Donation by Ada Bursar");
      await offered.scrollIntoViewIfNeeded();
      await check(page, "To match with an offered sale and a claim beside explained money", width, scheme, "11-offered-sale");
      await claim.scrollIntoViewIfNeeded();
      await check(page, "a claim beside explained money", width, scheme, "12-claim-explained");
      await claim.getByRole("button", { name: /^Undo: ₦40,000 marked Donation/ }).click();
      await expect(page.getByTestId("claim-status")).toContainText("Undone: ₦40,000 is back in To match, to match to the student's fees.");
      expect(asked.at(-1)?.path).toBe("/v1/money/explanations/0192e2e0-0000-7000-8000-00000000a331/undo");
      await offered.getByRole("button", { name: "This is it: sale S-12" }).click();
      await expect(page.getByTestId("match-status")).toContainText("₦90,000 matched to sale S-12.");
      expect(asked.at(-1)).toMatchObject({ path: `/v1/money/entries/${OFFERED}/sale`, body: { sale_id: WAITING_SALE } });

      // The sheet: A sale with no invoice offers Record what was sold.
      const card = page.getByTestId("waiting-payment").filter({ hasText: "TRF-55100" });
      await card.getByRole("button", { name: /^Not for an invoice/ }).click();
      const sheet = page.getByTestId("explain-sheet");
      await expect(sheet.getByTestId("record-sale")).toHaveCount(0);
      await sheet.getByRole("radio", { name: /A sale with no invoice/ }).check();
      await sheet.getByRole("checkbox", { name: /Record what was sold/ }).check();
      const line = sheet.getByTestId("sale-line");
      await expect(line.getByLabel("Item").locator("option")).toHaveCount(3); // Choose, Rice, Garri: no materials
      await line.getByLabel("Item").selectOption({ label: "Rice (10 bags)" });
      await line.getByLabel("How many").fill("2");
      await expect(sheet.getByTestId("sale-lines")).toContainText("Leave it empty for ₦60,000, the items' prices.");
      await sheet.getByLabel("Note (optional)").fill("Walk-in");
      await check(page, "the sheet recording what was sold", width, scheme, "13-sale-form");
      // No answer (503): Try again sends the same key.
      await sheet.getByRole("button", { name: "Record the sale" }).click();
      await expect(sheet.locator(".error, [role=alert]").first()).toBeVisible();
      await sheet.getByRole("button", { name: "Record the sale" }).click();
      await expect(sheet.getByText("That is more than is left of this payment.")).toBeVisible();
      const sales = asked.filter((a) => a.path === `/v1/money/entries/${SOLD}/sale`);
      expect(sales).toHaveLength(2);
      expect(sales[0]?.key).toBeTruthy();
      expect(sales[1]?.key).toBe(sales[0]?.key);
      expect(sales[0]?.body).toEqual({ lines: [{ item_id: RICE, quantity: 2 }], amount_kobo: 6_000_000, note: "Walk-in" });
      // Refused (409): the next try is a new sale, with a new key.
      await sheet.getByRole("button", { name: "Record the sale" }).click();
      await expect(sheet).toHaveCount(0);
      const third = asked.filter((a) => a.path === `/v1/money/entries/${SOLD}/sale`)[2];
      expect(third?.key).toBeTruthy();
      expect(third?.key).not.toBe(sales[0]?.key);
      await expect(page.getByTestId("match-status")).toContainText("₦60,000 recorded as sale S-7QX4KD (2 bags Rice): the stock went down.");

      // The transaction's page: the sale under What it was, who said it by name, Undo says the stock comes back.
      await page.route(`**/v1/money/entries/${SOLD}`, (r) =>
        r.fulfill(
          json({
            revealed: false,
            entry: {
              id: SOLD, movement: SOLD, kind: "payment", direction: "in", amount_kobo: 10_000_000, left_kobo: 4_000_000, status: "settled", channel: "paystack/main", reference: "TRF-55100",
              when: ago(0), recorded_at: ago(0), source: "event", to_match: true, what_it_was: "A sale with no invoice: Walk-in", statuses: 1,
              history: [{ status: "settled", kind: "payment", amount_kobo: 10_000_000, at: ago(0), source: "event" }],
              counts: [],
            },
            explanations: [
              saleExplanation(),
              saleExplanation({ id: "0192e2e0-0000-7000-8000-00000000a323", amount_kobo: 1_000_000, at: ago(1), undone_at: ago(0), undone_by: "0192e2e0-0000-7000-8000-00000000aaab", undone_by_name: "Kunle Obi", sale: { id: "s0", reference: "S-OLD1", items: "1 bag Garri", undone_at: ago(0) } }),
            ],
          }),
        ),
      );
      await page.goto(`/money/transactions/${SOLD}`);
      const what = page.getByTestId("tx-what");
      await expect(what.getByTestId("tx-sale").first()).toHaveText("Sale S-7QX4KD: 2 bags Rice");
      await expect(what).toContainText("Said by Bisi Ade");
      await expect(what).toContainText("Undo undoes the sale too: the stock comes back.");
      await expect(what.locator('[data-state="undone"]')).toContainText("Undone by Kunle Obi");
      await expect(what.locator('[data-state="undone"]')).toContainText("Undone: the stock came back.");
      await check(page, "the transaction's page with a sale", width, scheme, "14-transaction-sale");
      await what.getByRole("button", { name: "Undo: A sale with no invoice: Walk-in" }).click();
      await expect(page.getByTestId("tx-status")).toContainText("the stock of sale S-7QX4KD comes back");

      // Transactions: the Sales filter, kept in the address and the downloads.
      let listed = "";
      await page.route(/\/v1\/money\/entries\?/, (r) => {
        listed = r.request().url();
        return r.fulfill(
          json({
            entries: [{ id: SOLD, movement: SOLD, kind: "payment", direction: "in", amount_kobo: 10_000_000, status: "settled", channel: "paystack/main", reference: "TRF-55100", when: ago(0), to_match: false, what_it_was: "A sale with no invoice: Walk-in" }],
            totals: { count: 1, in_settled_kobo: 10_000_000, in_pending_kobo: 0, out_settled_kobo: 0, out_pending_kobo: 0, fees_kobo: 0 },
            channels: ["paystack/main"],
          }),
        );
      });
      await page.goto("/money/transactions?direction=in&sales=all");
      await expect(page.getByLabel("Sales")).toHaveValue("all");
      await expect(page.getByTestId("tx-sales-words")).toContainText("Every sale");
      await expect(page.getByTestId("tx-row")).toHaveCount(1);
      expect(listed).toContain("sales=all");
      await expect(page.getByRole("link", { name: "CSV spreadsheet" })).toHaveAttribute("href", /sales=all/);
      await check(page, "Transactions filtered to every sale", width, scheme, "15-sales-filter");
      await page.getByLabel("Sales").selectOption("");
      await expect(page).not.toHaveURL(/sales=all/);
    });

// Someone who may only read invoices sees what money was, never the actions.
test("a reader sees the reasons but none of the actions", async ({ page }) => {
  await signIn(page);
  await standIn(page, []);
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", async (r: Route) => {
    const res = await r.fetch();
    const me = (await res.json()) as { permissions?: string[] };
    me.permissions = (me.permissions ?? []).filter((p) => p !== "invoice.manage");
    return r.fulfill(json(me));
  });
  await page.goto("/invoices/match");
  await expect(page.getByTestId("not-explained")).toBeVisible();
  await expect(page.getByTestId("to-send-back")).toBeVisible();
  await expect(page.getByRole("button", { name: /^Not for an invoice/ })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /^Sent back/ })).toHaveCount(0);
});

// --- against the real server ---

function dsn(): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}

const sql = (text: string) => execFileSync("psql", [dsn(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();

test("a payment is explained from To match and undone on its page", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  const tenant = sql("SELECT id FROM tenants WHERE name = 'E2E'");
  const entry = randomUUID();
  const ref = `E2E-MONEYIN-${entry.slice(0, 8)}`;
  // Money in that matching looked at and found nothing for (as the matcher writes it).
  sql(
    `INSERT INTO money_entries (id, tenant_id, entry_key, occurred_at, direction, kind, amount_kobo, status, channel, reference, source, mirrored_at)
       VALUES ('${entry}', '${tenant}', 'paystack/main|e2e|${ref}', now(), 'in', 'account_credit', 7300000, 'settled', 'paystack/main', '${ref}', 'event', now());
     INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ('${entry}', '${tenant}', 'unmatched');`,
  );
  await page.goto("/invoices/match");
  const card = page.getByTestId("waiting-payment").filter({ hasText: ref });
  await expect(card).toBeVisible();
  await card.getByRole("button", { name: /^Not for an invoice/ }).click();
  const sheet = page.getByTestId("explain-sheet");
  await sheet.getByRole("radio", { name: /A loan/ }).check();
  await sheet.getByLabel("Note (optional)").fill("From Mama Bisi");
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(page.getByTestId("match-status")).toContainText("₦73,000 marked as A loan: From Mama Bisi");
  await expect(page.getByTestId("waiting-payment").filter({ hasText: ref })).toHaveCount(0);

  // Explaining it again is refused in plain words.
  const again = await page.request.post(`/v1/money/entries/${entry}/explain`, { headers: H, data: { reason: "loan" } });
  expect(again.status()).toBe(409);
  expect(((await again.json()) as { code: string }).code).toBe("nothing_left");

  await page.goto(`/money/transactions/${entry}`);
  const what = page.getByTestId("tx-what");
  await expect(what).toContainText("A loan: From Mama Bisi");
  await expect(what).toContainText("Said by you");
  await what.getByRole("button", { name: /^Undo/ }).click();
  await expect(page.getByTestId("tx-status")).toContainText("back in To match");
  await expect(what.locator('[data-state="undone"]')).toContainText("Undone by you");

  await page.goto("/invoices/match");
  await expect(page.getByTestId("waiting-payment").filter({ hasText: ref })).toBeVisible();
});

// The leftovers against the real server: serve.sh keeps no stock (no
// Xenibase), so recording a sale is refused as stock_off, and the sheet
// never offers it; every sale lists and downloads.
test("without stock the sheet offers no sale, and every sale lists", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  const tenant = sql("SELECT id FROM tenants WHERE name = 'E2E'");
  const entry = randomUUID();
  const ref = `E2E-MONEYIN-SALE-${entry.slice(0, 8)}`;
  sql(
    `INSERT INTO money_entries (id, tenant_id, entry_key, occurred_at, direction, kind, amount_kobo, status, channel, reference, source, mirrored_at)
       VALUES ('${entry}', '${tenant}', 'paystack/main|e2e|${ref}', now(), 'in', 'account_credit', 4500000, 'settled', 'paystack/main', '${ref}', 'event', now());
     INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ('${entry}', '${tenant}', 'unmatched');`,
  );
  const refused = await page.request.post(`/v1/money/entries/${entry}/sale`, { headers: { ...H, "Idempotency-Key": `e2e-${entry}` }, data: { lines: [{ item_id: randomUUID(), quantity: 1, price_kobo: 4500000 }] } });
  expect(refused.status(), await refused.text()).toBe(409);
  expect(((await refused.json()) as { code: string }).code).toBe("stock_off");

  await page.goto("/invoices/match");
  const card = page.getByTestId("waiting-payment").filter({ hasText: ref });
  await card.getByRole("button", { name: /^Not for an invoice/ }).click();
  const sheet = page.getByTestId("explain-sheet");
  await sheet.getByRole("radio", { name: /A sale with no invoice/ }).check();
  await expect(sheet.getByTestId("record-sale")).toHaveCount(0);
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(page.getByTestId("match-status")).toContainText("₦45,000 marked as A sale with no invoice");

  // Every sale: the money marked as a sale with no invoice is listed, by name on its page.
  await page.goto("/money/transactions?period=today&direction=in&sales=all");
  await expect(page.getByTestId("tx-row").filter({ hasText: "A sale with no invoice" }).first()).toBeVisible();
  const day = (d: number) => new Date(Date.now() + d * 86_400_000).toISOString().slice(0, 10);
  const csv = await page.request.get(`/v1/money/exports/log?from=${day(-1)}&to=${day(1)}&direction=in&sales=all`, { headers: H });
  expect(csv.status()).toBe(200);
  expect(await csv.text()).toContain(ref);
  await page.goto(`/money/transactions/${entry}`);
  await expect(page.getByTestId("tx-what")).toContainText("Said by you");
});
