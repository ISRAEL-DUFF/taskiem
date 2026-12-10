import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The weekly money card of the Taskiem chat (decided with the founder on
// 10 December 2026): on Monday, last week's money in one card, with Get the
// statement (PDF) and Send to my accountant, whose sheet takes the name,
// the email and the files from Money's settings, saves what changed there,
// and emails the files. Drawn on a phone and a computer, in light and
// dark, with nothing scrolling sideways. The card's row and the email are
// the server's (api/chat_money_week_test.go); here the history and the
// send are answered, and the accountant is saved for real.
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

const WEEK = {
  from: "2026-12-01", to: "2026-12-07", in_kobo: 248_600_000, out_kobo: 128_400_000, invoices_paid: 14, invoices_paid_kobo: 112_000_000,
  fees_kobo: 1_840_000, not_explained: 2, not_explained_kobo: 4_500_000, leaks: 1, leaks_kobo: 15_000,
};

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`the weekly money card on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@week.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
    const at = new Date().toISOString();
    const history = [{ id: "w1", channel: "web", inbound: false, kind: "money_week", created_at: at, text: JSON.stringify(WEEK) }];
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: history })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    let sent: unknown;
    await page.route("**/v1/money/accountant/send", (q) => {
      sent = q.request().postDataJSON();
      return q.fulfill(json({ name: "Bola Adeyemi", email: "bola@example.com", files: ["statement", "log", "invoices"],
        messages: [{ id: "d1", channel: "web", inbound: false, kind: "diary", text: "Sent the week's money to Bola Adeyemi", created_at: new Date().toISOString() }] }));
    });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const card = pane.getByTestId("money-week-card");
    await expect(card).toContainText("Money · 1 to 7 December");
    await expect(card.getByTestId("week-in")).toHaveText("₦2,486,000");
    await expect(card).toContainText("14 · ₦1,120,000");
    await expect(card).toContainText("1 · ₦150");
    await expect(card.getByTestId("week-statement")).toHaveAttribute("href", "/v1/money/exports/log?from=2026-12-01&to=2026-12-07&format=pdf");
    await axeBoth(page, "the weekly money card");
    const wide = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await card.scrollIntoViewIfNeeded();
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/money-week-card-${scheme}.png` });
      }
      await page.evaluate(() => delete document.documentElement.dataset.theme);
    }

    // Send to my accountant: the sheet, filled once and saved in Money's settings.
    await card.getByTestId("week-accountant").click();
    const sheet = page.getByRole("dialog", { name: "Send to your accountant" });
    await expect(sheet).toContainText("Saved in Money's settings. Next week's files go to this email.");
    await expect(sheet.getByTestId("accountant-file-statement")).toBeChecked();
    await expect(sheet.getByTestId("accountant-file-journal")).not.toBeChecked();
    await sheet.getByTestId("accountant-name").fill("Bola Adeyemi");
    await sheet.getByTestId("accountant-email").fill("bola@example.com");
    await axeBoth(page, "Send to your accountant");
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/money-week-sheet-${scheme}.png` });
      }
      await page.evaluate(() => delete document.documentElement.dataset.theme);
    }
    await sheet.getByTestId("accountant-send").click();
    await expect(page.getByText("Emailed to Bola Adeyemi")).toBeVisible();
    await expect(pane).toContainText("Sent the week's money to Bola Adeyemi");
    expect(sent).toEqual({ from: "2026-12-01", to: "2026-12-07" });
    // Saved for next week.
    const saved = await (await page.request.get("/v1/money/accountant", { headers: H })).json();
    expect(saved).toMatchObject({ name: "Bola Adeyemi", email: "bola@example.com", saved: true, files: ["statement", "log", "invoices"] });

    // And in Money's settings.
    await page.goto("/money/settings");
    const section = page.getByTestId("accountant");
    await expect(section.getByTestId("accountant-name")).toHaveValue("Bola Adeyemi");
    await axeBoth(page, "Money's settings with your accountant");
    expect(await wide()).toBeLessThanOrEqual(0);
  });
}
