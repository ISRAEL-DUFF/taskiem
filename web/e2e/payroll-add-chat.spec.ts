import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

test.use({ bypassCSP: true });

// "Add musa to payroll" as a form inside the chat (docs/spec/chat-pay-people.md,
// "As built: adding someone from the chat"): the Taskiem chat's card opens
// the Add someone form as a sheet over the chat, filled in from the staff
// member; saved with the card, the card says who was added, drawn from
// Payrolla. On Telegram the same form opens as a Mini App, its calls
// carrying Telegram's signed data. Payrolla is stood in for.

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

async function signUp(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Team ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@payroll.test`, name: "Ngozi Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

const json = (r: Route, status: number, body: unknown) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

const MUSA = "0192e2e0-0000-7000-8000-00000000b001";
const TENANT = "0192e2e0-0000-7000-8000-00000000a001";
const CARD = "0192e2e0-0000-7000-8000-00000000c001";
const BANKS = [
  { code: "044", name: "Access Bank" },
  { code: "057", name: "Zenith Bank" },
];
const added = {
  id: "e2",
  name: "Musa Ali",
  first_name: "Musa",
  last_name: "Ali",
  phone: "+2348022223333",
  status: "active",
  bank: { bank: "Zenith Bank", bank_code: "057", account_name: "MUSA I. ALI", last4: "3333" },
  waiting_change: null,
  staff: { user_id: MUSA, name: "Musa Ali" },
};

async function noAxe(page: Page, what: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme });
    const vs = await axe(page);
    expect(vs, describe(`${what} (${scheme})`, vs)).toEqual([]);
  }
  await page.emulateMedia({ colorScheme: "light" });
}

const fits = async (page: Page, width: number) => expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

/** Musa saved from the form: the bank's name, then Add to payroll. */
async function fillAndSave(page: Page, scope: ReturnType<Page["locator"]> | Page) {
  await scope.getByTestId("payroll-gross").fill("300000");
  await scope.getByTestId("payroll-bank").selectOption("057");
  await scope.getByTestId("payroll-account").fill("0123456789");
  await scope.getByTestId("payroll-check-account").click();
  await expect(scope.getByTestId("payroll-account-name")).toHaveText("MUSA I. ALI");
  await scope.getByTestId("payroll-add-save").click();
}

for (const width of [390, 360]) {
  test(`The chat's Add someone card opens the form over the chat and becomes the done card, ${width} px`, async ({ page }) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 844 });
    await signUp(page);
    const posts: { path: string; body: Record<string, unknown> }[] = [];
    let saved = false;
    await page.route(
      (u) => u.pathname.startsWith("/v1/payroll"),
      async (r) => {
        const u = new URL(r.request().url());
        const method = r.request().method();
        if (method !== "GET") posts.push({ path: u.pathname, body: r.request().postDataJSON() as Record<string, unknown> });
        if (u.pathname === "/v1/payroll/banks") return json(r, 200, { banks: BANKS });
        if (u.pathname === "/v1/payroll/team" && method === "GET")
          return json(r, 200, { team: [], staff: [{ user_id: MUSA, name: "Musa Ali", phone: "+2348022223333" }], may: { prepare: true, approve: false, see_pay: true }, connection: "payrolla" });
        if (u.pathname === "/v1/payroll/name-check") return json(r, 200, { checked: true, account_name: "MUSA I. ALI", bank: "Zenith Bank", last4: "3333" });
        if (u.pathname === "/v1/payroll/team" && method === "POST") {
          saved = true;
          return json(r, 201, { employee: added });
        }
        if (u.pathname === "/v1/payroll/team/e2") return json(r, 200, { employee: added, may: { prepare: true, approve: false, see_pay: true } });
        return json(r, 404, { error: "not found" });
      },
    );
    const now = new Date().toISOString();
    await page.route("**/v1/taskiem-chat", (r) =>
      r.request().method() === "GET"
        ? json(r, 200, {
            messages: [
              { id: "m1", channel: "web", inbound: true, kind: "text", text: "add musa to payroll", created_at: now },
              // Once saved, the history holds Payrolla's id for him.
              { id: CARD, channel: "web", inbound: false, kind: "payroll_add", text: JSON.stringify({ staff: MUSA, name: "Musa Ali", ...(saved ? { employee: "e2" } : {}) }), created_at: now },
            ],
          })
        : json(r, 200, { messages: [] }),
    );
    await page.goto("/chat?with=taskiem");
    const card = page.getByTestId("payroll-add-card");
    await expect(card).toContainText("Add Musa Ali to payroll");
    await fits(page, width);
    await noAxe(page, "the chat's Add someone card");

    await card.getByTestId("payroll-add-card-open").click();
    const sheet = page.getByRole("dialog", { name: "Add Musa Ali to payroll" });
    await expect(sheet.getByTestId("payroll-first")).toHaveValue("Musa");
    await expect(sheet.getByTestId("payroll-last")).toHaveValue("Ali");
    await expect(sheet.getByTestId("payroll-phone")).toHaveValue("+2348022223333");
    await sheet.getByTestId("payroll-parts").click();
    await fits(page, width);
    await noAxe(page, "the Add someone sheet over the chat");
    await fillAndSave(page, sheet);
    const done = page.getByRole("dialog", { name: "Added to payroll" });
    await expect(done.getByTestId("payroll-added-account")).toHaveText("MUSA I. ALI");
    await done.getByTestId("payroll-added-done").click();
    await expect(card.getByTestId("payroll-add-card-done")).toHaveText("Added Musa Ali — Zenith Bank ••3333");
    await fits(page, width);
    await noAxe(page, "the done card");
    const add = posts.find((p) => p.path === "/v1/payroll/team");
    expect(add?.body).toMatchObject({ card: CARD, staff_user: MUSA, first_name: "Musa", last_name: "Ali", bank: { bank_code: "057", account_number: "0123456789" } });

    // Read again (a reload): the done card from the history, drawn from Payrolla.
    await page.reload();
    await expect(page.getByTestId("payroll-add-card-done")).toHaveText("Added Musa Ali — Zenith Bank ••3333");
    await expect(page.getByTestId("payroll-add-card-open")).toHaveCount(0);
  });
}

test("On Telegram the Add someone form opens as a Mini App, its calls signed by Telegram", async ({ page }) => {
  test.setTimeout(90_000);
  await page.setViewportSize({ width: 360, height: 780 });
  const seen: { path: string; init: string | null; body?: Record<string, unknown> }[] = [];
  await page.route(
    (u) => u.pathname.startsWith(`/v1/telegram/payroll/${TENANT}`),
    async (r) => {
      const u = new URL(r.request().url());
      const method = r.request().method();
      seen.push({ path: u.pathname + u.search, init: await r.request().headerValue("x-telegram-init-data"), body: method === "GET" ? undefined : (r.request().postDataJSON() as Record<string, unknown>) });
      if (u.pathname.endsWith("/add")) return json(r, 200, { business: "Amara Foods", staff: { user_id: MUSA, name: "Musa Ali", phone: "+2348022223333" }, banks: BANKS });
      if (u.pathname.endsWith("/name-check")) return json(r, 200, { checked: true, account_name: "MUSA I. ALI", bank: "Zenith Bank", last4: "3333" });
      if (u.pathname.endsWith("/team")) return json(r, 201, { employee: added });
      return json(r, 404, { error: "not found" });
    },
  );
  await page.goto(`/tg/payroll-add/${TENANT}?add=${MUSA}&name=Musa+Ali#tgWebAppData=${encodeURIComponent("user=%7B%22id%22%3A7301%7D&hash=abc")}`);
  await expect(page.getByRole("heading", { level: 1, name: "Add Musa Ali to payroll" })).toBeVisible();
  // The signed data is kept in memory, not in the address bar.
  expect(new URL(page.url()).hash).toBe("");
  await expect(page.getByTestId("payroll-first")).toHaveValue("Musa");
  await fits(page, 360);
  await noAxe(page, "the Add someone Mini App");
  await fillAndSave(page, page);
  await expect(page.getByTestId("payroll-added-account")).toHaveText("MUSA I. ALI");
  await expect(page.getByTestId("payroll-added-back")).toBeVisible();
  await noAxe(page, "the Mini App, added");
  expect(seen.map((s) => s.path.split("?")[0])).toEqual([`/v1/telegram/payroll/${TENANT}/add`, `/v1/telegram/payroll/${TENANT}/name-check`, `/v1/telegram/payroll/${TENANT}/team`]);
  for (const s of seen) expect(s.init).toBe("user=%7B%22id%22%3A7301%7D&hash=abc");
  expect(seen[2]?.body).toMatchObject({ staff_user: MUSA, bank: { bank_code: "057", account_number: "0123456789" } });
  expect(seen[2]?.body?.card).toBeUndefined();
});

test("The Mini App refused says so, in plain words", async ({ page }) => {
  await page.route(`**/v1/telegram/payroll/${TENANT}/add**`, (r) => json(r, 403, { error: "open this form from the button in your Telegram chat with Taskiem" }));
  await page.goto(`/tg/payroll-add/${TENANT}?add=new&name=Kemi+Ade`);
  await expect(page.getByRole("heading", { level: 1, name: "This form can't open" })).toBeVisible();
  await expect(page.getByRole("alert")).toHaveText("Open this form from the button in your Telegram chat with Taskiem.");
  await noAxe(page, "the Mini App refused");
});
