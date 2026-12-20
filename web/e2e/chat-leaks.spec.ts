import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Leaks in the Taskiem chat (decided with the founder on 10 December
// 2026): a leak Taskiem found is a card, closed from there as Money's leak
// screen closes it (Recovered with how much came back), then saying how,
// by whom and when, with Undo for 24 hours, which opens it again. Drawn on
// a phone and a computer, in light and dark, nothing scrolling sideways.
// The rows' contents are the server's (api/chat_leaks_test.go); here they
// are answered.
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

const DETAIL = "a fee of ₦450 on ₦30,000 through paystack/main, where the agreed rate makes ₦300";
const FEE = { leak_id: "0b7c7d1e-3f6a-4c1b-9a51-2d6f0f1e8a11", kind: "fee", title: "₦150 more in fees than agreed", amount_kobo: 15_000, detail: DETAIL, status: "open" };
const leak = (extra: object) => ({ id: FEE.leak_id, kind: "fee", amount_kobo: 15_000, detail: DETAIL, opened_at: new Date().toISOString(), ...extra });

function messages(at: string) {
  return [
    { id: "m1", channel: "web", inbound: false, kind: "leak", created_at: at, text: JSON.stringify(FEE) },
    { id: "m2", channel: "web", inbound: false, kind: "leak", created_at: at, text: JSON.stringify({ more: 4, amount_kobo: 1_250_000 }) },
  ];
}

// Pictures to look at, on a phone, in light and dark.
async function shoot(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
    await page.waitForTimeout(500);
    await page.screenshot({ path: `test-results/leak-${name}-${scheme}.png` });
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`a leak card closed and undone on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@leaks.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    const me = (await (await page.request.get("/v1/me", { headers: H })).json()) as { user: { id: string } };
    const at = new Date().toISOString();
    const asked: { path: string; body: unknown }[] = [];
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: messages(at) })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    await page.route("**/v1/money/leaks/*/*", (q) => {
      const path = new URL(q.request().url()).pathname;
      asked.push({ path, body: q.request().postDataJSON() });
      if (path.endsWith("/close"))
        return q.fulfill(json(leak({ status: "recovered", recovered_kobo: 15_000, note: "Paystack refunded the difference", closed_at: new Date().toISOString(), closed_by: me.user.id })));
      return q.fulfill(json(leak({ status: "open", reopened_at: new Date().toISOString(), reopened_by: me.user.id })));
    });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const card = pane.getByTestId("leak-card");
    await expect(card).toContainText("Leak · Fee above the agreed rate", { ignoreCase: true });
    await expect(card).toContainText("₦150 more in fees than agreed");
    await expect(card).toContainText("A fee of ₦450 on ₦30,000");
    await expect(pane.getByTestId("leak-more-card")).toContainText("4 more leaks found");
    for (const b of ["Recovered", "Written off", "Not a leak", "Assign to"]) await expect(card.getByRole("button", { name: new RegExp(`^${b}`) })).toBeVisible();
    await axeBoth(page, "the open leak card");
    const wide = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      await card.scrollIntoViewIfNeeded();
      await shoot(page, "open");
    }

    // Recovered: how much came back, the leak's amount to start.
    await card.getByRole("button", { name: /^Recovered/ }).click();
    const sheet = page.getByTestId("leak-recovered-sheet");
    await expect(sheet.getByLabel("How much came back?")).toHaveValue("150");
    await sheet.getByLabel("Note (optional)").fill("Paystack refunded the difference");
    await axeBoth(page, "the Recovered sheet");
    if (size === "a phone") await shoot(page, "recovered-sheet");
    await sheet.getByRole("button", { name: "Close the leak" }).click();
    await expect(sheet).toBeHidden();
    expect(asked.at(-1)).toEqual({ path: `/v1/money/leaks/${FEE.leak_id}/close`, body: { status: "recovered", recovered_kobo: 15_000, note: "Paystack refunded the difference" } });
    await expect(card.getByTestId("leak-outcome")).toHaveText("Recovered");
    await expect(card.getByTestId("leak-closed")).toContainText(/₦150 came back · closed by you, \d\d:\d\d/);
    await expect(card).toContainText("for 24 hours");
    await expect(card.getByRole("button", { name: /^Written off/ })).toHaveCount(0);
    await axeBoth(page, "the closed leak card");
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") await shoot(page, "closed");

    // Undo: the leak open again, its buttons back.
    await card.getByTestId("leak-undo").click();
    await expect(page.getByText("Leak reopened")).toBeVisible();
    expect(asked.at(-1)?.path).toBe(`/v1/money/leaks/${FEE.leak_id}/reopen`);
    await expect(card.getByRole("button", { name: /^Recovered/ })).toBeVisible();
    await expect(card.getByTestId("leak-outcome")).toHaveCount(0);
    if (size === "a phone") await shoot(page, "reopened");
  });
}
