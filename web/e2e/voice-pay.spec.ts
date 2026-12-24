import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Paying by voice on the web (docs/spec/voice.md §38): said, the payment's
// dialog opens by itself on the page it was said on, and is confirmed with
// the PIN there; two accounts are asked about first; one that ran out is
// prepared again. The voice and payments answers are stood in for here (the
// API's own tests read and prepare for real).
test.use({
  bypassCSP: true,
  viewport: { width: 390, height: 844 },
  permissions: ["microphone"],
  launchOptions: { args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"] },
});

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (r: Route, status: number, body: unknown) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
const PAY = "0192e2e0-0000-7000-8000-00000000a001";
const AGAIN = "0192e2e0-0000-7000-8000-00000000a002";

const payment = (over: Record<string, unknown> = {}) => ({
  id: PAY,
  saved_id: "0192e2e0-0000-7000-8000-00000000b001",
  personal: false,
  payee: "Mum",
  bank_name: "GTBank",
  account: "••6789",
  account_name: "GRACE OKAFOR",
  amount_kobo: 200_000,
  purpose: "other",
  purpose_note: "",
  note: "",
  first_payment: false,
  changed_account: false,
  needs_ok: "",
  status: "prepared",
  reason: null,
  fee_kobo: null,
  fee_quote_kobo: 1000,
  started_from: "voice",
  prepared_by: "user:ada",
  confirmed_by: null,
  created_at: new Date().toISOString(),
  confirmed_at: null,
  finished_at: null,
  again: false,
  smart: { name: "mum" },
  expires_at: new Date(Date.now() + 3_600_000).toISOString(),
  ran_out: false,
  voice: { command: "c", heard: "send 2k to @mum", said_at: new Date().toISOString() },
  ...over,
});

/** A business with voice on, the first-time note seen, and what is said
 * next answered with `said`. */
async function start(page: Page, said: Record<string, unknown>, first: Record<string, unknown> = {}) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Mama Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@voice.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const on = await page.request.put("/v1/voice/settings", { headers: H, data: { on: true } });
  expect(on.status(), await on.text()).toBe(200);
  await page.addInitScript(() => {
    const get = Storage.prototype.getItem;
    Storage.prototype.getItem = function (key: string) {
      return key.startsWith("taskiem-voice-intro:") ? "1" : get.call(this, key);
    };
  });
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    // Left for another page while this was asked: its answer is gone with it.
    const body = (await res.json().catch(() => undefined)) as Record<string, unknown> | undefined;
    if (!body) return route.abort().catch(() => undefined);
    return route.fulfill({ response: res, json: { ...body, available: true } });
  });
  let command: Record<string, unknown> | undefined;
  let now = payment(first);
  const calls: { path: string; body: Record<string, unknown> }[] = [];
  const base = { said_at: new Date().toISOString(), words: "send 2k to @mum", line: "", reason: "", where: "", seconds: 2, by: { id: "u1", name: "Ada" }, can_undo: false, can_sort: true, has_recording: false, twice: false, twice_seen: false, action: "pay.person" };
  const ready = { state: "ready_to_pay", made_kind: "payment", made_id: PAY, line: "₦2,000 to Mum" };
  await page.route("**/v1/voice/commands**", (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands") {
      const id = /name="id"\r\n\r\n([^\r]+)/.exec(req.postData() ?? "")?.[1] ?? "";
      command = { ...base, ...ready, ...said, id };
      return json(route, 202, { id, state: "received" });
    }
    if (url.pathname.endsWith("/answer")) {
      calls.push({ path: url.pathname, body: req.postDataJSON() as Record<string, unknown> });
      command = { ...command, ...ready, choices: null, question: "" };
      return json(route, 200, command);
    }
    return json(route, 200, { commands: command ? [command] : [], to_sort: command ? 1 : 0, to_sort_by: {} });
  });
  await page.route(
    (u) => u.pathname.startsWith("/v1/payments"),
    (route) => {
      const req = route.request();
      const path = new URL(req.url()).pathname;
      if (path === "/v1/payments/balance") return json(route, 200, { from: "your wallet", available_kobo: 21_500_000, wallet: true, quotes_fee: true, add_money: null });
      if (req.method() === "POST") {
        const body = (req.postDataJSON() ?? {}) as Record<string, unknown>;
        calls.push({ path, body });
        if (path.endsWith("/confirm")) {
          if (!body.pin) return json(route, 403, { error: "confirm with your PIN", step_up: "required", methods: ["pin"], operation: "money.pay", target: `payment:${now.id}`, pin_limit_kobo: 10_000_000 });
          return json(route, 202, { payment: { ...now, status: "paid", confirmed_at: new Date().toISOString(), finished_at: new Date().toISOString() } });
        }
        if (path.endsWith("/again")) {
          now = payment({ id: AGAIN });
          return json(route, 201, { payment: now });
        }
      }
      return json(route, 200, path === "/v1/payments" ? { payments: [now] } : { payment: now });
    },
  );
  await page.goto("/home");
  return { calls };
}

async function say(page: Page) {
  await page.getByTestId("voice-mic-top").click();
  const bar = page.getByTestId("voice-listening");
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await bar.getByRole("button", { name: "Done" }).click();
}

/** Axe in both themes, nothing sideways at 360 px, and (PICS set) a picture. */
async function look(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
    if (process.env.PICS) await page.screenshot({ path: `${process.env.PICS}/${name}-${scheme}.png` });
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  await page.setViewportSize({ width: 360, height: 800 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await page.setViewportSize({ width: 390, height: 844 });
}

test("a payment said opens by itself, and is paid with the PIN", async ({ page }) => {
  const { calls } = await start(page, {}, { voice: { command: "c", heard: "send 2k to @mum", said_at: new Date().toISOString(), check: "Much more than you usually send. Check the amount." } });
  await say(page);
  const box = page.getByRole("dialog", { name: "Send to Mum" });
  await expect(box).toBeVisible({ timeout: 10_000 });
  await expect(box.getByTestId("voice-pay-amount")).toHaveText("₦2,000");
  await expect(box.getByTestId("pay-name")).toHaveText("GRACE OKAFOR");
  await expect(box.getByTestId("voice-pay-heard")).toContainText("Heard: “send 2k to @mum”");
  await expect(box.getByTestId("voice-pay-check")).toContainText("Much more");
  await expect(box).toContainText("From your wallet · ₦215,000 · ₦10 fee");
  // Nothing is confirmed by itself, no quiet line, no microphone over a PIN.
  expect(calls).toEqual([]);
  await expect(page.getByTestId("voice-line")).toHaveCount(0);
  await look(page, "web-voice-pay");
  await box.getByTestId("voice-pay-confirm").click();
  await expect(box.getByLabel(/PIN/).first()).toBeVisible();
  await look(page, "web-voice-pay-pin");
  await box.getByLabel(/PIN/).first().fill("4829");
  await expect(box.getByTestId("voice-pay-confirm")).toHaveCount(0);
  await box.getByTestId("pay-pin-confirm").click();
  await expect(box.getByTestId("pay-sent")).toContainText("Received by the bank");
  await look(page, "web-voice-pay-sent");
  expect(calls.at(-1)).toMatchObject({ path: `/v1/payments/${PAY}/confirm`, body: { pin: "4829" } });
});

test("two accounts: which one first, then the payment; closed, nothing is sent", async ({ page }) => {
  const { calls } = await start(page, {
    state: "unsorted",
    made_id: undefined,
    ask: "chat",
    question: "Which account for @mum?",
    amount_kobo: 200_000,
    choices: [
      { label: "GTBank: ••6789 · Main", value: "t:1" },
      { label: "Opay: ••4410", value: "t:2" },
      { label: "Continue in chat", value: "continue" },
    ],
  });
  await say(page);
  const which = page.getByRole("dialog", { name: "Which account for @mum?" });
  await expect(which).toBeVisible({ timeout: 10_000 });
  await expect(which.getByRole("listitem")).toHaveCount(2);
  await expect(which).toContainText("Sending ₦2,000.");
  await look(page, "web-voice-pay-which");
  await which.getByRole("button", { name: /GTBank/ }).click();
  const box = page.getByRole("dialog", { name: "Send to Mum" });
  await expect(box.getByTestId("voice-pay-amount")).toBeVisible();
  expect(calls[0]?.body).toEqual({ value: "t:1" });
  await box.getByRole("button", { name: "Not now" }).click();
  await expect(box).toHaveCount(0);
  expect(calls).toHaveLength(1);
});

test("gone to another page: a quiet line; its hour up: prepared again", async ({ page }) => {
  const { calls } = await start(page, {}, { ran_out: true, expires_at: new Date(Date.now() - 1000).toISOString() });
  await say(page);
  await page.getByRole("link", { name: /^Orders today/ }).click();
  await expect(page).not.toHaveURL(/\/home$/);
  const line = page.getByTestId("voice-line").filter({ hasText: "Ready to pay ₦2,000 to Mum" });
  await expect(line).toBeVisible({ timeout: 10_000 });
  await expect(page.getByTestId("voice-pay")).toHaveCount(0);
  await line.getByRole("link", { name: "Pay" }).click();
  await expect(page).toHaveURL(/\/voice\//);
  await page.goto(`/payments/${PAY}`);
  await expect(page.getByTestId("payment-ran-out-again")).toBeVisible();
  await expect(page.getByText("Ran out").first()).toBeVisible();
  await expect(page.getByTestId("payment-confirm")).toHaveCount(0);
  await look(page, "web-voice-pay-ran-out");
  await page.getByTestId("payment-ran-out-again").click();
  await expect(page).toHaveURL(new RegExp(`/payments/${AGAIN}$`));
  await expect(page.getByTestId("payment-confirm")).toBeVisible();
  expect(calls.map((c) => c.path)).toEqual([`/v1/payments/${PAY}/again`]);
});

test("Change: the usual form, filled in; the one said waits until it is sent", async ({ page }) => {
  const { calls } = await start(page, {});
  await page.route("**/v1/chat/actions/*/choices", (r) => json(r, 200, { fields: { who: ["@mum", "@bayo"] } }));
  await say(page);
  const box = page.getByRole("dialog", { name: "Send to Mum" });
  await expect(box).toBeVisible({ timeout: 10_000 });
  await box.getByRole("button", { name: "Change this payment" }).click();
  const sheet = page.getByTestId("pay-sheet");
  await expect(sheet.getByLabel("How much? in naira")).toHaveValue("2,000");
  await expect(sheet.getByRole("group", { name: "Who are you paying?" }).getByRole("button", { name: "@mum" })).toHaveAttribute("aria-pressed", "true");
  await look(page, "web-voice-pay-change");
  expect(calls).toEqual([]);
});

test("a digit missing, one misheard, then the payment in full; paid, kept by a name", async ({ page }) => {
  const number = "0123456784";
  const { calls } = await start(
    page,
    {
      state: "unsorted",
      made_id: undefined,
      ask: "pick",
      action: "pay.account",
      words: "send 3k to 012345678 Access Bank",
      question: "That is 9 digits.",
      pay_ask: { need: "number", why: "digits", amount_kobo: 300_000, number: "012345678", bank: "Access Bank" },
      choices: [{ label: "Continue in chat", value: "continue" }],
    },
    {
      saved_id: null,
      smart: undefined,
      payee: "BAYO RICE MILLS",
      account_name: "BAYO RICE MILLS",
      bank_name: "Access Bank",
      account: "••6784",
      amount_kobo: 300_000,
      first_payment: true,
      voice: { command: "c", heard: "send 3k to 0123456784 Access Bank", said_at: new Date().toISOString(), account: number, save_as: "bayo" },
    },
  );
  let saved: unknown;
  await page.route("**/v1/saved", async (r) => {
    if (r.request().method() !== "POST") return r.fallback();
    saved = r.request().postDataJSON();
    return json(r, 201, { saved: { id: "s9", kind: "bank_account", name: "bayo", title: "Bayo Rice Mills" } });
  });
  await say(page);
  const nine = page.getByRole("dialog", { name: "A digit is missing" });
  await expect(nine).toBeVisible({ timeout: 10_000 });
  await expect(nine).toContainText("₦3,000 · Access Bank");
  await expect(nine).toContainText("I heard 9 digits. Account numbers have 10.");
  await expect(nine.getByLabel("Account number")).toHaveValue("0123 456 78");
  await expect(nine.getByRole("button", { name: "Say the number again" })).toBeVisible();
  await look(page, "web-voice-pay-digit");
  await nine.getByRole("button", { name: "Check the number" }).click();
  await expect(nine.getByRole("alert")).toContainText("That is 9 digits");
  expect(calls).toEqual([]);
  await nine.getByLabel("Account number").fill("0123 456 784");
  await nine.getByRole("button", { name: "Check the number" }).click();
  const box = page.getByRole("dialog", { name: "Send to Bayo Rice Mills" });
  await expect(box.getByTestId("voice-pay-account")).toHaveText("0123 456 784");
  expect(calls[0]?.body).toEqual({ words: number });
  await look(page, "web-voice-pay-account");
  await box.getByTestId("voice-pay-confirm").click();
  await box.getByLabel(/PIN/).first().fill("4829");
  await box.getByTestId("pay-pin-confirm").click();
  const keep = box.getByTestId("voice-pay-save");
  await expect(keep).toContainText("Next time, say “send 3k to Bayo”.");
  await look(page, "web-voice-pay-save");
  await keep.getByRole("button", { name: "Save" }).click();
  await expect(box.getByTestId("voice-pay-saved")).toHaveText("Saved as @bayo");
  expect(saved).toEqual({ kind: "bank_account", name: "bayo", title: "Bayo Rice Mills", bank_name: "Access Bank", account_number: number });
});

test("how much airtime: another amount typed; which bank: the ones that fit", async ({ page }) => {
  const airtime = {
    state: "unsorted",
    made_id: undefined,
    ask: "pick",
    action: "bills.buy",
    words: "recharge this MTN phone number 08031234567",
    question: "How much airtime?",
    pay_ask: { need: "amount", category: "airtime", number: "08031234567", network: "MTN" },
    choices: [100, 200, 500, 1000, 2000].map((n) => ({ label: `₦${n.toLocaleString("en")}`, value: String(n) })),
  };
  const { calls } = await start(page, airtime);
  // The first answer leaves the bank to ask.
  const bank = {
    ...airtime,
    action: "pay.account",
    pay_ask: { need: "bank", amount_kobo: 300_000, number: "0123456784" },
    choices: ["Access Bank", "First Bank", "UBA"].map((b) => ({ label: b, value: b })),
  };
  await page.route("**/v1/voice/commands/*/answer", (r) => {
    const body = r.request().postDataJSON() as Record<string, unknown>;
    if (body.words !== "750") return r.fallback();
    const id = new URL(r.request().url()).pathname.split("/").at(-2);
    return json(r, 200, { said_at: new Date().toISOString(), can_sort: true, ...bank, id });
  });
  await say(page);
  const much = page.getByRole("dialog", { name: "How much airtime?" });
  await expect(much).toBeVisible({ timeout: 10_000 });
  await expect(much).toContainText("From your wallet · ₦215,000");
  await expect(much).toContainText("0803 123 4567");
  await expect(much.getByRole("group", { name: "Amounts" }).getByRole("button")).toHaveText(["₦100", "₦200", "₦500", "₦1,000", "₦2,000"]);
  await look(page, "web-voice-pay-how-much");
  await much.getByRole("button", { name: "Another amount" }).click();
  await much.getByLabel("Amount in naira").fill("750");
  await much.getByRole("button", { name: "Continue" }).click();
  const which = page.getByRole("dialog", { name: "Which bank?" });
  await expect(which).toContainText("₦3,000 to 0123 456 784");
  await expect(which).toContainText("These banks fit the number.");
  await look(page, "web-voice-pay-bank");
  await which.getByRole("button", { name: "UBA" }).click();
  await expect(page.getByRole("dialog", { name: "Send to Mum" })).toBeVisible();
  expect(calls.at(-1)?.body).toEqual({ value: "UBA" });
});

test("a phone number not whole, then an amount refused: asked again with why", async ({ page }) => {
  const airtime = {
    state: "unsorted",
    made_id: undefined,
    ask: "pick",
    action: "bills.buy",
    words: "buy MTN airtime for 0803123456",
    question: "Which phone number?",
    pay_ask: { need: "number", category: "airtime", number: "0803123456", network: "MTN", problem: "That is not a phone number: one has 11 digits, like 0803 123 4567." },
    choices: [],
  };
  const { calls } = await start(page, airtime, {
    kind: "bill",
    payee: "••4567",
    saved_id: null,
    smart: undefined,
    account: "••4567",
    account_name: null,
    bank_name: "MTN",
    bill: { category: "airtime", biller: "MTN", customer: "••4567", customer_field: "phone" },
    voice: { command: "c", heard: "buy MTN airtime for 0803123456", said_at: new Date().toISOString(), account: "08031234567" },
  });
  const short = "Only ₦300 is available: this needs ₦50,000.";
  await page.route("**/v1/voice/commands/*/answer", (r) => {
    const body = r.request().postDataJSON() as Record<string, unknown>;
    if (body.words !== "08031234567" && body.words !== "50000") return r.fallback();
    const id = new URL(r.request().url()).pathname.split("/").at(-2);
    const pay_ask = { need: "amount", category: "airtime", number: "08031234567", network: "MTN", ...(body.words === "50000" ? { problem: short } : {}) };
    return json(r, 200, { said_at: new Date().toISOString(), can_sort: true, ...airtime, pay_ask, choices: [{ label: "₦100", value: "100" }], id });
  });
  await say(page);
  const which = page.getByRole("dialog", { name: "Check the phone number" });
  await expect(which.getByRole("alert")).toContainText("one has 11 digits");
  await look(page, "web-voice-pay-phone");
  await which.getByLabel("Phone number").fill("0803 123 456");
  await which.getByRole("button", { name: "Check the number" }).click();
  await expect(which).toContainText("That is 10 digits. Phone numbers have 11.");
  await which.getByLabel("Phone number").fill("0803 123 4567");
  await which.getByRole("button", { name: "Check the number" }).click();
  const much = page.getByRole("dialog", { name: "How much airtime?" });
  await much.getByRole("button", { name: "Another amount" }).click();
  await much.getByLabel("Amount in naira").fill("50000");
  await much.getByRole("button", { name: "Continue" }).click();
  await expect(much.getByRole("alert")).toContainText(short);
  await much.getByRole("button", { name: "₦100" }).click();
  await expect(page.getByTestId("voice-pay-account")).toHaveText("0803 123 4567");
  expect(calls.at(-1)?.body).toEqual({ value: "100" });
  await look(page, "web-voice-pay-phone-full");
});
