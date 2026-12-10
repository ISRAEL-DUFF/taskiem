import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money in, in the Taskiem chat (decided with the founder on 10 December
// 2026): the money-in card with "Yes, INV-0002" or "Which is it for?",
// the matched message with Undo, the unmatched payment's card with its
// two likely invoices inline, and the morning card's Money in yesterday
// and To match. Each drawn on a phone and a computer, in light and dark,
// with nothing scrolling sideways. The rows' contents are the server's
// (api/chat_money_in_card_test.go); here they are answered.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

const SUG = { id: "s-1", kind: "invoice", number: "INV-0002", customer: "L•••", due_kobo: 8_500_000 };
const ask = (at: string) => ({ entry_id: "e-1", amount_kobo: 8_500_000, from: "A•••", into: "Paystack (main)", at, state: "ask", suggestion: SUG });
const matched = { entry_id: "e-1", amount_kobo: 8_500_000, kind: "invoice", number: "INV-0002", invoice_id: "i-2", payment_id: "p-1", words: "Matched to INV-0002. It is now paid.", state: "matched" };

function messages(at: string) {
  return [
    { id: "m1", channel: "web", inbound: false, kind: "money_in", created_at: at, text: JSON.stringify(ask(at)) },
    { id: "m2", channel: "web", inbound: false, kind: "money_in", created_at: at, text: JSON.stringify({
      entry_id: "e-2", amount_kobo: 1_250_000, from: "K•••", into: "Paystack (main)", at, state: "none" }) },
    { id: "m3", channel: "web", inbound: false, kind: "money_in", created_at: at, text: JSON.stringify({
      entry_id: "e-3", amount_kobo: 25_000_000, from: "", into: "GTBank (current)", at, state: "auto", number: "INV-0005", done: "Matched by itself to INV-0005." }) },
  ];
}

const unmatched = (at: string) => ({
  key: "unmatched:e-9", kind: "unmatched", at, id: "e-9", reference: "FT2611100042", amount_kobo: 3_000_000,
  title: "A payment of ₦30,000 is not matched yet", line: "Reference FT2611100042 · 9 Dec, 23:00",
  not_for_invoice: "The payment of ₦30,000 (FT2611100042) is not for an invoice",
});
const OPTIONS = [
  { kind: "invoice", number: "INV-0007", customer: "K•••", due_kobo: 3_250_000 },
  { kind: "invoice", number: "INV-0003", customer: "M•••", due_kobo: 9_000_000 },
  { kind: "invoice", number: "INV-0001", customer: "L•••", due_kobo: 3_000_000 },
];

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`money in, in the chat, on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@money.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    const at = new Date().toISOString();
    const day = at.slice(0, 10);
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: messages(at) })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [unmatched(at)] })));
    await page.route("**/v1/chat-alerts/match-options", (q) => q.fulfill(json({ options: OPTIONS })));
    await page.route("**/v1/chat-briefing*", (q) =>
      q.fulfill(json({ ready: true, day, key: `briefing:${day}`, put_off: false, part: "morning", now: "07:30", owed_kobo: 6_850_000, money_in_yesterday_kobo: 48_600_000, to_match: 2 })));
    // Yes: matched, the card says so; Undo: undone.
    await page.route("**/v1/taskiem-chat/money-match", (q) =>
      q.fulfill(json({
        messages: [{ id: "m9", channel: "web", inbound: false, kind: "matched", created_at: new Date().toISOString(), text: JSON.stringify(matched) }],
        cards: [{ id: "m1", channel: "web", inbound: false, kind: "money_in", created_at: at, text: JSON.stringify({ ...ask(at), state: "matched", number: "INV-0002", done: "Matched to INV-0002." }) }],
      })));
    await page.route("**/v1/taskiem-chat/matched/m9/undo", (q) =>
      q.fulfill(json({
        card: { id: "m9", channel: "web", inbound: false, kind: "matched", created_at: at, text: JSON.stringify({ ...matched, state: "undone", words: "Match undone. The ₦85,000 is to match again." }) },
        cards: [{ id: "m1", channel: "web", inbound: false, kind: "money_in", created_at: at, text: JSON.stringify({ ...ask(at), state: "undone", done: "Match undone. It is to match again." }) }],
      })));
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    await expect(pane).toContainText("₦85,000 came in");
    await expect(pane).toContainText("From A••• · into Paystack (main)");
    await expect(pane).toContainText("Is this for INV-0002, ₦85,000 due from L•••?");
    await expect(pane).toContainText("fits no invoice");
    await expect(pane).toContainText("Matched by itself to INV-0005.");
    await expect(pane.getByRole("button", { name: /Which is it for/ })).toBeVisible();
    // The unmatched payment: the two nearest, the same amount marked.
    const maybe = pane.getByTestId("may-be-for");
    await expect(maybe).toContainText("INV-0001");
    await expect(maybe).toContainText("INV-0007");
    await expect(maybe).not.toContainText("INV-0003");
    await expect(maybe).toContainText("Same amount");
    await expect(pane.getByRole("button", { name: /^Another invoice/ })).toBeVisible();
    await expect(pane.getByRole("button", { name: /^Not for an invoice/ })).toBeVisible();
    // The morning card's two tiles.
    const brief = pane.getByTestId("briefing-card");
    await expect(brief).toContainText("Money in yesterday");
    await expect(brief).toContainText("₦486,000");
    await expect(brief).toContainText("To match");
    await axeBoth(page, "money in");
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(wide).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        for (const [n, text] of [[1, "Money in yesterday"], [2, "₦85,000 came in"], [3, "fits no invoice"], [4, "May be for"]] as const) {
          await pane.getByText(text).first().scrollIntoViewIfNeeded();
          await page.waitForTimeout(250);
          await page.screenshot({ path: `test-results/money-in-${n}-${scheme}.png` });
        }
      }
      await page.evaluate(() => delete document.documentElement.dataset.theme);
    }

    // Yes: the matched message with Undo; the card says what happened.
    await pane.getByRole("button", { name: /^Yes, INV-0002/ }).click();
    const said = pane.getByTestId("matched-message");
    await expect(said).toContainText("Matched to INV-0002. It is now paid.");
    await expect(pane.locator('[data-testid="money-in-card"][data-state="matched"]')).toContainText("Matched to INV-0002.");
    await expect(pane.getByRole("button", { name: /^Yes, INV-0002/ })).toHaveCount(0);
    await axeBoth(page, "matched, with Undo");
    if (size === "a phone") await page.screenshot({ path: "test-results/money-in-5-matched.png" });
    // Undo: the notice, and the payment is to match again.
    await said.getByRole("button", { name: /^Undo/ }).click();
    await expect(page.getByText("Match undone", { exact: true })).toBeVisible();
    await expect(said).toContainText("Match undone. The ₦85,000 is to match again.");
    await expect(said.getByRole("button", { name: /^Undo/ })).toHaveCount(0);
    await expect(pane.locator('[data-testid="money-in-card"][data-state="undone"]')).toContainText("It is to match again.");
    if (size === "a phone") await page.screenshot({ path: "test-results/money-in-6-undone.png" });
  });
}
