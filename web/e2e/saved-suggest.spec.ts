import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Smartos phase 4, suggestions (docs/spec/saved-smart-objects.md, "As
// built: phase 4"). Against the real server: saved things whose titles
// name the same person ("Adeyemi", "Adeyemi Access") are offered on the
// Saved page as a quiet row; Not now lets one go for good; Group makes
// @adeyemi a Smarto. With the payments API stood in for (the e2e server
// pays nobody): "Add this account to @adeyemi?" on a paid payment's page,
// Add it. At 360 px, axe in both themes.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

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

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@suggest.test`, name: "Ada Obi", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

for (const mine of [false, true]) {
  const who = mine ? "a person's own" : "the business's";
  test(`one person's saved things offered for grouping; Not now; Group, ${who}, at 360 px`, async ({ page }) => {
    test.setTimeout(120_000);
    const width = 360;
    await page.setViewportSize({ width, height: 800 });
    await signUp(page);
    const base = mine ? "/v1/me/saved" : "/v1/saved";
    for (const data of [
      { kind: "bank_account", name: "adeyemi", title: "Adeyemi", bank_name: "Guaranty Trust Bank", bank_code: "058", account_number: "0123456789" },
      { kind: "bank_account", name: "ade-access", title: "Adeyemi Access", bank_name: "Access Bank", bank_code: "044", account_number: "2222222222" },
      { kind: "person", name: "mum", title: "Mum", details: { phone: "08031234567" } },
      { kind: "place", name: "mum-house", title: "Mum home", details: { line: "4 Allen Avenue", area: "Ikeja" } },
    ]) {
      const r = await page.request.post(base, { headers: H, data });
      expect(r.status(), await r.text()).toBe(201);
    }

    await page.goto("/settings/saved");
    const card = page.getByTestId(mine ? "my-saved" : "saved");
    const offers = card.getByTestId("saved-suggestion");
    await expect(offers).toHaveCount(2);
    await expect(offers.first()).toContainText("Adeyemi Access and Adeyemi look like the same person. Group them under @adeyemi?");
    await expect(offers.nth(1)).toContainText("Mum and Mum home look like the same person. Group them under @mum?");
    await offers.first().scrollIntoViewIfNeeded();
    await axeBoth(page, "the suggestions", width, `suggest-${mine ? "mine" : "biz"}`);

    // Not now: gone, and not offered again after a reload.
    await offers.nth(1).getByRole("button", { name: /Not now/ }).click();
    await expect(offers).toHaveCount(1);
    await page.reload();
    await expect(card.getByTestId("saved-suggestion")).toHaveCount(1);

    // Group: @adeyemi is a Smarto holding both; only the one that had the
    // name is renamed (@adeyemi-gtb), the other keeps its own.
    await card.getByTestId("saved-suggestion").getByRole("button", { name: /^Group/ }).click();
    await expect(card.getByTestId("saved-suggestion")).toHaveCount(0);
    const smart = card.locator('[data-testid="saved-row"][data-kind="smart"]');
    await expect(smart).toHaveCount(1);
    await expect(smart).toContainText("GTB · Access");
    await expect(card.locator('[data-testid="saved-row"][data-name="ade-access"]')).toHaveCount(1);
    await expect(card.locator('[data-testid="saved-row"][data-name="adeyemi-gtb"]')).toHaveCount(1);
  });
}

const json = (r: Route, status: number, body: unknown) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

const ID = "0192e2e0-0000-7000-8000-00000000e401";
const paid = {
  id: ID,
  saved_id: null,
  personal: false,
  payee: "Account ••5485",
  bank_name: "Access Bank",
  account: "••5485",
  account_name: "BELLO ADEYEMI",
  amount_kobo: 2_000_000,
  purpose: "other",
  purpose_note: "baby snacks",
  note: "",
  first_payment: true,
  changed_account: false,
  needs_ok: "",
  status: "paid",
  reason: null,
  fee_kobo: 1_000,
  run_id: null,
  started_from: "tools",
  prepared_by: "user:ada",
  confirmed_by: "user:ada",
  created_at: new Date().toISOString(),
  confirmed_at: new Date().toISOString(),
  finished_at: new Date().toISOString(),
  again: false,
  awaits_your_ok: false,
  rider_id: null,
  batch_id: null,
  staff_id: null,
  fee_quote_kobo: null,
  route: "bank",
  tell_payee: false,
  send_receipt: false,
  may_tell: false,
  kind: "transfer",
};
const offer = {
  payment: ID,
  into: { id: "0192e2e0-0000-7000-8000-00000000e402", name: "adeyemi", title: "Adeyemi", kind: "smart", hint: "GTB · MTN" },
  smart: true,
  label: "Access",
  new_name: "adeyemi-access",
  words: "Add this account to @adeyemi?",
  sub: "As @adeyemi-access, beside Adeyemi's other things.",
};

test("a paid payment to a new account offers to add it to @adeyemi; Add it, at 360 px", async ({ page }) => {
  test.setTimeout(120_000);
  const width = 360;
  await page.setViewportSize({ width, height: 800 });
  await signUp(page);
  let answered = "";
  await page.route(`**/v1/payments/${ID}`, (r) => json(r, 200, { payment: paid }));
  await page.route(`**/v1/payments/${ID}/receipt`, (r) => json(r, 404, { error: "not found" }));
  await page.route(`**/v1/payments/${ID}/add-to-saved`, (r) => {
    if (r.request().method() === "GET") return json(r, 200, answered ? {} : { offer });
    answered = (r.request().postDataJSON() as { answer: string }).answer;
    return json(r, 201, { saved: { id: offer.into.id, name: "adeyemi", title: "Adeyemi", kind: "smart" }, added: { id: "x", name: "adeyemi-access", title: "BELLO ADEYEMI", kind: "bank_account" } });
  });
  await page.goto(`/payments/${ID}`);
  const row = page.getByTestId("add-to-saved");
  await expect(row).toContainText("Add this account to @adeyemi?");
  await expect(row).toContainText("As @adeyemi-access, beside Adeyemi's other things.");
  await row.scrollIntoViewIfNeeded();
  await axeBoth(page, "the offer after paying", width, "add-to-saved");
  await row.getByTestId("add-to-saved-yes").click();
  await expect(page.getByTestId("add-to-saved-done")).toContainText("Added to @adeyemi");
  expect(answered).toBe("yes");
  await page.getByTestId("add-to-saved-done").scrollIntoViewIfNeeded();
  await axeBoth(page, "added", width, "add-to-saved-done");
});

// Phase 4 review fixes: never offered while it is on its way (it may
// fail); an answer refused as changed reads the offer again, and the row
// goes; a name the bank could not check just now is said once added.
test("no offer while sending; a refused answer reads the offer again; the name not checked is said", async ({ page }) => {
  test.setTimeout(120_000);
  await page.setViewportSize({ width: 360, height: 800 });
  await signUp(page);
  let status = "sending";
  let asked = 0;
  let refuse = true;
  await page.route(`**/v1/payments/${ID}`, (r) => json(r, 200, { payment: { ...paid, status } }));
  await page.route(`**/v1/payments/${ID}/receipt`, (r) => json(r, 404, { error: "not found" }));
  await page.route(`**/v1/payments/${ID}/add-to-saved`, (r) => {
    if (r.request().method() === "GET") {
      asked++;
      return json(r, 200, refuse && asked > 1 ? {} : { offer });
    }
    if (refuse) return json(r, 409, { error: "That is not offered any more: look again.", code: "changed" });
    return json(r, 201, {
      saved: { id: offer.into.id, name: "adeyemi", title: "Adeyemi", kind: "smart" },
      added: { id: "x", name: "adeyemi-access", title: "BELLO ADEYEMI", kind: "bank_account" },
      check_problem: "the bank did not answer",
    });
  });
  await page.goto(`/payments/${ID}`);
  await page.waitForLoadState("networkidle");
  await page.waitForTimeout(1000);
  await expect(page.getByTestId("add-to-saved")).toHaveCount(0);
  expect(asked).toBe(0);

  // Paid: offered; Add it refused as changed: read again, and gone.
  status = "paid";
  await page.reload();
  const row = page.getByTestId("add-to-saved");
  await expect(row).toContainText("Add this account to @adeyemi?");
  await expect(row.getByTestId("add-to-saved-yes")).toHaveAccessibleName("Add it to @adeyemi");
  await row.getByTestId("add-to-saved-yes").click();
  await expect(page.getByTestId("add-to-saved")).toHaveCount(0);
  expect(asked).toBe(2);

  // Offered again and added: the name not checked yet is said.
  refuse = false;
  asked = 0;
  await page.reload();
  await page.getByTestId("add-to-saved-yes").click();
  await expect(page.getByTestId("add-to-saved-done")).toContainText("Name not checked yet: the bank did not answer");
});
