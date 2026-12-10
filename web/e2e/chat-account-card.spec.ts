import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The Taskiem chat's account card (decided with the founder on 10 December
// 2026): account details sent alone, the name checked with the bank, with
// Pay and "Save as @francis"; Save as opens its sheet with the name, and
// saved, the card has the Saved pill and how to pay it by name; a name
// taken is a notice with the server's words; Pay opens the Pay sheet
// filled with the account read from the server. On a phone and a
// computer, in light and dark, with nothing scrolling sideways. The rows'
// contents are the server's (api/chat_account_card_test.go); here they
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

const CARD = { name: "FRANCIS OBI", bank: "GTBank", account: "••6789", save_as: "francis", state: "read" };

function messages(at: string) {
  return [
    { id: "m1", channel: "web", inbound: true, kind: "text", text: "0123456789 GTBank", created_at: at },
    { id: "a1", channel: "web", inbound: false, kind: "account_read", created_at: at, text: JSON.stringify(CARD) },
  ];
}

const savedThing = (name: string) => ({
  id: "s1", owner: "business", name, title: "FRANCIS OBI", kind: "bank_account", hint: "GTBank ••6789",
  details: { account_number: "••6789", bank_name: "Guaranty Trust Bank" }, check: { state: "checked", account_name: "FRANCIS OBI" },
  to_change: true, created_at: new Date().toISOString(), updated_at: new Date().toISOString(),
});

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`the account card on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@account.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const at = new Date().toISOString();
    const saves: unknown[] = [];
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: messages(at) })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    await page.route("**/v1/taskiem-chat/accounts/a1", (q) =>
      q.fulfill(json({ found: true, account_number: "0123456789", bank_name: "Guaranty Trust Bank", bank_code: "058", name: "FRANCIS OBI" })),
    );
    await page.route("**/v1/taskiem-chat/accounts/a1/save", (q) => {
      const body = q.request().postDataJSON() as { name: string };
      saves.push(body);
      if (body.name === "francis") return q.fulfill(json({ error: "That name is taken: choose another.", name_taken: true }, 409));
      return q.fulfill(json({ card: { ...CARD, state: "saved", saved_name: body.name }, saved: savedThing(body.name) }));
    });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");
    const card = pane.getByTestId("account-card");
    await expect(card).toContainText("Account · read from your message", { ignoreCase: true });
    await expect(card.getByTestId("account-name")).toHaveText("FRANCIS OBI");
    await expect(card).toContainText("GTBank ••6789 · name checked with the bank");
    await expect(card).not.toContainText("0123456789");
    await expect(card.getByTestId("account-pay")).toBeVisible();
    await expect(card.getByTestId("account-save")).toHaveText("Save as @francis");
    await axeBoth(page, "the account card");
    const wide = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      await card.scrollIntoViewIfNeeded();
      await page.screenshot({ path: "test-results/account-card-light.png" });
    }

    // Pay: the Pay sheet filled with the account the server reads.
    await card.getByTestId("account-pay").click();
    await expect(page.locator('input[value="0123456789"]')).toBeVisible();
    // Docked beside the chat on a computer, the sheet hears Esc from inside.
    await page.locator('input[value="0123456789"]').focus();
    await page.keyboard.press("Escape");
    await expect(page.locator('input[value="0123456789"]')).toHaveCount(0);

    // Save as: the sheet with the name; taken, the server's words.
    await card.getByTestId("account-save").click();
    const sheet = page.getByTestId("account-save-sheet");
    await expect(sheet).toContainText("Save as");
    await expect(sheet.getByTestId("account-save-name")).toHaveValue("@francis");
    await expect(sheet).toContainText("Small letters, numbers and -");
    await axeBoth(page, "the Save as sheet");
    if (size === "a phone") {
      await page.waitForTimeout(400);
      await page.screenshot({ path: "test-results/account-save-sheet.png" });
    }
    await sheet.getByTestId("account-save-go").click();
    await expect(page.getByText("That name is taken: choose another.")).toBeVisible();
    await expect(sheet).toBeVisible();
    await sheet.getByTestId("account-save-name").fill("@francis-o");
    await sheet.getByTestId("account-save-go").click();
    await expect(sheet).toHaveCount(0);
    expect(saves).toEqual([{ name: "francis" }, { name: "francis-o" }]);
    await expect(card.getByTestId("account-saved")).toHaveText("Saved");
    await expect(card.getByTestId("account-saved-line")).toHaveText('Send "pay @francis-o 5k for stock" any time');
    await expect(card.getByTestId("account-pay")).toHaveCount(0);
    await expect(card.getByTestId("account-save")).toHaveCount(0);
    await axeBoth(page, "the saved account card");
    expect(await wide()).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await card.scrollIntoViewIfNeeded();
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/account-card-saved-${scheme}.png` });
      }
    }
  });
}
