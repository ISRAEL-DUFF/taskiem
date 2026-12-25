import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Smartos, phase 2 on the web (docs/spec/saved-smart-objects.md §6.2,
// §6.3, §12). @adeyemi is seeded through the real server: an account
// (GTB), an OPay account and a person with a phone grouped under the name.
// The Taskiem chat's "@" picker shows the Smarto with its parts' hint, and
// "›" opens its parts, each picked as "@adeyemi opay". The e2e server has no
// payments account to pay from, so the payments API and the chat's answer
// (its "Ready to pay" card) are stood in for, fed the real parts: the card
// says "@adeyemi · GTB ••6789"; Change lists his accounts; Opay picked, the
// card follows the new payment, in the words the server wrote again. On the Pay sheet, a 409 which_account asks
// which, and the one picked is paid by its own @name. 360 px, axe in both
// themes.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (r: Route, status: number, body: unknown) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

// SCREENSHOT_DIR=... saves screenshots for review.
const shot = async (page: Page, name: string) => {
  if (process.env.SCREENSHOT_DIR) await page.screenshot({ path: `${process.env.SCREENSHOT_DIR}/${name}.png` });
};

async function axeBoth(page: Page, where: string, width: number, name?: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (name) await shot(page, `${name}-${width}-${scheme}`);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

interface Part {
  id: string;
  name: string;
  title: string;
  kind: string;
  hint: string;
  label: string;
  main: boolean;
}

/** A business with @adeyemi: GTB (main), OPay and a person with a phone,
 * through the real server. Its parts as the server lists them. */
async function seed(page: Page): Promise<Part[]> {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@smartpay.test`, name: "Ada Obi", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const acct = await page.request.post("/v1/saved", {
    headers: H,
    data: { kind: "bank_account", name: "adeyemi", title: "Adeyemi", bank_name: "Guaranty Trust Bank", bank_code: "058", account_number: "0123456789" },
  });
  expect(acct.status(), await acct.text()).toBe(201);
  const opay = await page.request.post("/v1/saved/group", {
    headers: H,
    data: { name: "adeyemi", saved: { kind: "bank_account", title: "Adeyemi", bank_name: "OPay", account_number: "2222225485" } },
  });
  expect(opay.status(), await opay.text()).toBe(201);
  const person = await page.request.post("/v1/saved/group", {
    headers: H,
    data: { name: "adeyemi", saved: { kind: "person", title: "Adeyemi phone", details: { phone: "08031234567" } } },
  });
  expect(person.status(), await person.text()).toBe(201);
  const list = (await (await page.request.get("/v1/saved")).json()) as { saved: { name: string; kind: string; parts?: Part[] }[] };
  const smart = list.saved.find((x) => x.name === "adeyemi");
  expect(smart?.kind).toBe("smart");
  return smart?.parts ?? [];
}

const P1 = "0192e2e0-0000-7000-8000-00000000e001";
const P2 = "0192e2e0-0000-7000-8000-00000000e002";
const payment = (over: Record<string, unknown> = {}) => ({
  id: P1,
  saved_id: null,
  personal: false,
  payee: "Adeyemi",
  bank_name: "Guaranty Trust Bank",
  account: "••6789",
  account_name: "ADEYEMI BAKARE",
  amount_kobo: 2_000_000,
  purpose: "other",
  purpose_note: "baby snacks",
  note: "",
  first_payment: true,
  changed_account: false,
  needs_ok: "",
  status: "prepared",
  reason: null,
  fee_kobo: null,
  fee_quote_kobo: 1075,
  started_from: "chat",
  prepared_by: "user:ada",
  confirmed_by: null,
  created_at: new Date().toISOString(),
  confirmed_at: null,
  finished_at: null,
  again: false,
  route: "bank",
  may_tell: false,
  ...over,
});

test("a Smarto's parts in the @ picker; the pay card's part and Change, at 360 px", async ({ page }) => {
  test.setTimeout(120_000);
  const width = 360;
  await page.setViewportSize({ width, height: 800 });
  const parts = await seed(page);
  const gtb = parts.find((p) => p.kind === "bank_account" && p.main);
  const opay = parts.find((p) => p.kind === "bank_account" && !p.main);
  expect(gtb?.name).toBeTruthy();
  expect(opay?.name).toBeTruthy();
  if (!gtb || !opay) return;
  const smart = { id: "s1", name: "adeyemi", label: gtb.label };

  // The chat's history and its answer, stood in for: the card a payment
  // prepared from the words puts in the chat.
  const now = new Date().toISOString();
  const said: Record<string, unknown>[] = [];
  await page.route(
    (u) => u.pathname === "/v1/taskiem-chat",
    async (r) => {
      if (r.request().method() === "GET") return json(r, 200, { messages: said });
      const body = (r.request().postDataJSON() ?? {}) as { text?: string };
      const out = [
        { id: "33333333-0000-4000-8000-0000000000e1", channel: "web", inbound: true, kind: "text", created_at: now, text: body.text ?? "" },
        {
          id: "33333333-0000-4000-8000-0000000000e2", channel: "web", inbound: false, kind: "pay_ready", created_at: now, payment: P1, payment_status: "prepared",
          text: `Ready to pay ₦20,000 to Adeyemi (ADEYEMI BAKARE) · @adeyemi ${gtb.label}, Guaranty Trust Bank ••6789, for baby snacks.\n₦20,000 + ₦10.75 fee.`,
        },
      ];
      said.push(...out);
      return json(r, 200, { messages: out });
    },
  );
  // The card's words the server writes again for the account picked, in
  // the person's own language (here Pidgin).
  const changedText = `I don ready to pay ₦20,000 give Adeyemi (ADEYEMI BAKARE) · @adeyemi ${opay.label}, OPay ••5485, for baby snacks.`;
  const calls: { method: string; path: string; body: Record<string, unknown> }[] = [];
  await page.route("**/v1/payments/**", (r) => {
    const req = r.request();
    const path = new URL(req.url()).pathname;
    calls.push({ method: req.method(), path, body: (req.postDataJSON() ?? {}) as Record<string, unknown> });
    if (path === `/v1/payments/${P1}`) return json(r, 200, { payment: payment({ saved_id: gtb.id, smart }) });
    if (path === `/v1/payments/${P1}/choices`)
      return json(r, 200, {
        smart,
        choices: parts.filter((p) => p.kind === "bank_account").map((p) => ({ part: { ...p, hint: p.id === gtb.id ? "Guaranty Trust Bank ••6789" : "OPay ••5485" }, taken: p.id === gtb.id })),
      });
    if (path === `/v1/payments/${P1}/change`)
      return json(r, 200, {
        payment: payment({ id: P2, saved_id: opay.id, bank_name: "OPay", account: "••5485", smart: { ...smart, label: opay.label } }),
        card_text: changedText,
      });
    if (path === `/v1/payments/${P2}`)
      return json(r, 200, { payment: payment({ id: P2, saved_id: opay.id, bank_name: "OPay", account: "••5485", smart: { ...smart, label: opay.label } }) });
    return json(r, 404, { error: "not found" });
  });

  await page.goto("/chat?with=taskiem");
  const pane = page.getByTestId("taskiem-pane");
  const box = pane.locator("#taskiem-text");
  await box.click();
  await box.pressSequentially("send 20k to @adey");

  // The picker: @adeyemi with its parts' hint, and "›" to its parts.
  const picker = page.getByTestId("mention-list");
  const row = picker.locator('[data-testid="pick-smart"][data-name="adeyemi"]');
  await expect(row).toContainText(gtb.label);
  await expect(row).toContainText(opay.label);
  const toggle = picker.getByRole("button", { name: "Parts of @adeyemi" });
  await expect(toggle).toHaveAttribute("aria-expanded", "false");
  await expect(picker.getByTestId("pick-part")).toHaveCount(0);
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-expanded", "true");
  await expect(picker.getByTestId("pick-part")).toHaveCount(parts.length);
  const opayPick = picker.locator(`[data-testid="pick-part"][data-name="${opay.name}"]`);
  await expect(opayPick).toContainText("••5485");
  await expect(picker.locator(`[data-testid="pick-part"][data-name="${gtb.name}"]`)).toContainText("Main");
  await axeBoth(page, "the picker with a Smarto's parts", width, "smart-pay-picker");
  // A part picked: the Smarto's name and the part's label in the words.
  await opayPick.click();
  await expect(box).toHaveValue(`send 20k to @adeyemi ${opay.label.toLowerCase()} `);
  await axeBoth(page, "a part picked into the words", width, "smart-pay-part-picked");

  // Typing on after the name picked is the message, not a search: the
  // picker stays shut. A new "@" opens it.
  await box.pressSequentially("for");
  await expect(picker).toHaveCount(0);
  await box.pressSequentially(" baby snacks");
  await expect(picker).toHaveCount(0);
  await box.pressSequentially(" @");
  await expect(picker).toBeVisible();
  // The name typed by hand, and words that ran past it: shut too.
  await box.fill("send 20k to @adeyemi");
  await expect(picker).toBeVisible();
  await box.pressSequentially(" for snacks");
  await expect(picker).toHaveCount(0);

  // The words sent; the card says which account was taken.
  await box.fill("send 20k to @adeyemi for baby snacks");
  await box.press("Enter");
  const card = page.getByTestId("pay-ready-card");
  await expect(card.getByTestId("pay-smart-part")).toHaveText(new RegExp(`@adeyemi · ${gtb.label} ••6789`));
  await expect(card.getByTestId("pay-ready-go")).toHaveAttribute("href", `/payments/${P1}`);
  await axeBoth(page, "the pay card with the part taken", width, "smart-pay-card");

  // Change: his accounts, GTB ticked and main; Opay picked.
  await card.getByRole("button", { name: "Change the account for @adeyemi" }).click();
  const sheet = page.getByRole("dialog", { name: "Which account for @adeyemi?" });
  const rows = sheet.getByTestId("which-account-row");
  await expect(rows).toHaveCount(2);
  await expect(rows.filter({ hasText: gtb.label })).toContainText("Main");
  await expect(rows.filter({ hasText: gtb.label }).getByRole("button")).toHaveAttribute("aria-current", "true");
  await expect(rows.filter({ hasText: opay.label })).toContainText("OPay ••5485");
  await axeBoth(page, "which account", width, "smart-pay-which");
  await rows.filter({ hasText: opay.label }).getByRole("button").click();
  await expect(sheet).toHaveCount(0);
  expect(calls.find((c) => c.path === `/v1/payments/${P1}/change`)?.body).toEqual({ saved_id: opay.id });

  // The card follows the new payment.
  await expect(card.getByTestId("pay-smart-part")).toHaveText(new RegExp(`@adeyemi · ${opay.label} ••5485`));
  await expect(card.locator("strong")).toHaveText(changedText);
  await expect(card.getByTestId("pay-ready-go")).toHaveAttribute("href", `/payments/${P2}`);
  await axeBoth(page, "the pay card changed", width, "smart-pay-card-changed");

  // Check and pay: the payment's own page says the part, with Change.
  await card.getByTestId("pay-ready-go").click();
  await expect(page).toHaveURL(new RegExp(`/payments/${P2}$`));
  await expect(page.getByTestId("pay-check").getByTestId("pay-smart-part")).toContainText(`@adeyemi · ${opay.label} ••5485`);
  await expect(page.getByRole("button", { name: "Change the account for @adeyemi" })).toBeVisible();
  await axeBoth(page, "the payment's page with the part", width, "smart-pay-page");
});

test("the Pay sheet asks which account of a Smarto, at 360 px", async ({ page }) => {
  test.setTimeout(120_000);
  const width = 360;
  await page.setViewportSize({ width, height: 800 });
  const parts = await seed(page);
  const accounts = parts.filter((p) => p.kind === "bank_account");
  const opay = accounts.find((p) => !p.main);
  expect(opay).toBeTruthy();
  if (!opay) return;
  const posted: Record<string, unknown>[] = [];
  await page.route(
    (u) => u.pathname.startsWith("/v1/payments") || u.pathname.startsWith("/v1/pay-limits"),
    (r) => {
      const req = r.request();
      const path = new URL(req.url()).pathname;
      if (path === "/v1/pay-limits") return json(r, 200, { limits: [] });
      if (path === "/v1/payments" && req.method() === "GET") return json(r, 200, { payments: [] });
      if (path === "/v1/payments" && req.method() === "POST") {
        const body = (req.postDataJSON() ?? {}) as Record<string, unknown>;
        posted.push(body);
        if (body.payee === "@adeyemi")
          return json(r, 409, { code: "which_account", error: "Which of @adeyemi's accounts?", choices: accounts });
        return json(r, 201, { payment: payment({ id: P2, saved_id: opay.id, bank_name: "OPay", account: "••5485", started_from: "tools", smart: { id: "s1", name: "adeyemi", label: opay.label } }) });
      }
      if (path.endsWith("/cancel")) return json(r, 200, { payment: payment({ id: P2, status: "cancelled" }) });
      return json(r, 404, { error: "not found" });
    },
  );
  await page.goto("/payments");
  await page.getByTestId("pay-someone").click();
  const sheet = page.getByTestId("pay-sheet");
  await sheet.getByTestId("pay-field-who").fill("@adeyemi");
  await sheet.getByLabel("How much? in naira").fill("20k");
  await sheet.getByRole("group", { name: "What is it for?" }).getByRole("button", { name: "a delivery" }).click();
  await sheet.getByTestId("pay-prepare").click();

  // Which one: his accounts, the main one marked.
  await expect(sheet.getByRole("heading", { name: "Which account for @adeyemi?" })).toBeVisible();
  const rows = sheet.getByTestId("which-account-row");
  await expect(rows).toHaveCount(accounts.length);
  await expect(rows.filter({ hasText: "Main" })).toHaveCount(1);
  await axeBoth(page, "which account on the Pay sheet", width, "smart-pay-sheet-which");
  await sheet.locator(`[data-testid="which-account-row"][data-name="${opay.name}"]`).getByRole("button").click();

  // Paid by its own name; prepared, the part said.
  await expect(sheet.getByTestId("pay-smart-part")).toHaveText(new RegExp(`@adeyemi · ${opay.label} ••5485`));
  expect(posted.map((b) => b.payee)).toEqual(["@adeyemi", `@${opay.name}`]);
  await axeBoth(page, "prepared to the part picked", width, "smart-pay-sheet-prepared");
});

test("a name being typed on the Pay sheet is kept when the saved accounts come in", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await seed(page);
  // The saved accounts are slow to come: held until some of the name is typed.
  let come = () => {};
  const held = new Promise<void>((done) => (come = done));
  await page.route(
    (u) => /^\/v1\/chat\/actions\/[^/]+\/choices$/.test(u.pathname),
    async (r) => {
      await held;
      await r.continue();
    },
  );
  await page.goto("/payments");
  await page.getByTestId("pay-someone").click();
  const sheet = page.getByTestId("pay-sheet");
  const who = sheet.getByTestId("pay-field-who");
  await who.click();
  await page.keyboard.type("@ade");
  come();
  await expect(sheet.getByRole("group", { name: "Who are you paying?" }).getByRole("button", { name: "@adeyemi", exact: true })).toBeVisible();
  // Still in the same box: what is typed next goes on.
  await expect(who).toBeFocused();
  await page.keyboard.type("yemi");
  await expect(who).toHaveValue("@adeyemi");
});
