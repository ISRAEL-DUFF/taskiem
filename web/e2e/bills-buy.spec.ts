import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync } from "node:fs";
import { createConnection } from "node:net";
import { fileURLToPath } from "node:url";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";
import { confirmEmail } from "./confirm";

// Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md),
// against the real server and the fake iswallet (tools/fakeiswallet, which
// speaks iswallet's real bills API) on the port serve.sh points Taskiem's
// own iswallet test client at (TASKIEM_ISWALLET_TEST_URL, 127.0.0.1:12829):
// a business turns on Receive money (its Taskiem wallet at the fake), adds
// a passkey, and
// buys from the Pay sheet's "Airtime, data and bills" and from the chat's
// words, each confirmed with the passkey and paid by the buy-bill
// workflow. receive-money.spec.ts stands in on the same port, so this spec
// waits for the port to be free before it starts. Phone width, axe in
// both themes. Set BILLS_SHOTS to a folder to keep screenshots.
test.use({ bypassCSP: true, baseURL: "http://localhost:18080", viewport: { width: 360, height: 780 } });

// One worker for the file: the fake holds the port for all its tests.
test.describe.configure({ mode: "serial" });

const port = 12829;
const root = fileURLToPath(new URL("../..", import.meta.url));
const shots = process.env.BILLS_SHOTS;
let fake: ChildProcess | undefined;

const busy = (p: number) =>
  new Promise<boolean>((ok) => {
    const c = createConnection({ port: p, host: "127.0.0.1" });
    c.once("connect", () => {
      c.destroy();
      ok(true);
    });
    c.once("error", () => ok(false));
  });

test.beforeAll(async () => {
  test.setTimeout(240_000);
  for (let i = 0; i < 180 && (await busy(port)); i++) await new Promise((r) => setTimeout(r, 1000));
  if (await busy(port)) throw new Error(`port ${port} is still taken`);
  // Built, then run itself (not `go run`, whose child outlives a kill).
  execFileSync("go", ["build", "-o", "bin/fakeiswallet", "./tools/fakeiswallet"], { cwd: root, stdio: "ignore" });
  fake = spawn(`${root}/bin/fakeiswallet`, ["-addr", `127.0.0.1:${port}`], { cwd: root, stdio: "ignore" });
  for (let i = 0; i < 200; i++) {
    if (await busy(port)) return;
    await new Promise((r) => setTimeout(r, 1000));
  }
  throw new Error("the fake iswallet did not start");
});

test.afterAll(() => {
  fake?.kill("SIGTERM");
});

// The app is light unless the reader picks a theme (src/theme.ts): follow
// the device, so the emulated dark scheme shows the dark theme.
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
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

async function shot(page: Page, name: string) {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    // A theme just switched fades its buttons' colours for a moment.
    await page.waitForTimeout(400);
    await page.screenshot({ path: `${shots}/${name}-${scheme}.png` });
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
}

/** A business of its own, signed in; with its Taskiem wallet at the
 * fake iswallet and a passkey to confirm with, unless `bare`. */
async function business(page: Page, bare = false) {
  const email = `${letters()}-${Math.random().toString(36).slice(2, 8)}@bills-buy.test`;
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Bayo Stores ${letters()}`, email, name: "Bayo", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  if (bare) return;
  confirmEmail(email);
  const on = await page.request.post("/v1/settings/receive-money", { headers: H, data: { business_email: "owner@bills-buy.test", bvn: "22212345678" } });
  expect(on.status(), await on.text()).toBe(201);
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: { protocol: "ctap2", transport: "internal", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  await page.goto("/account");
  await page.getByLabel("Name for this passkey").fill("Phone");
  await page.getByLabel("Your password, to add or remove a passkey").fill("correct horse battery");
  await page.getByRole("button", { name: "Add a passkey" }).click();
  await expect(page.getByTestId("passkey").filter({ hasText: "Phone" })).toBeVisible();
}

async function openBills(page: Page) {
  await page.goto("/payments");
  await page.getByTestId("pay-bills").click();
  const sheet = page.getByTestId("bill-sheet");
  await expect(sheet).toBeVisible();
  return sheet;
}

test("airtime: the number picks MTN, Airtel chosen instead, a quick amount, to bought", async ({ page }) => {
  test.setTimeout(150_000);
  await business(page);
  const sheet = await openBills(page);
  await expect(sheet.getByRole("list", { name: "What to buy" })).toContainText("Electricity");
  await axeBoth(page, "the bills sheet");
  await shot(page, "1-bills-entry");

  await sheet.getByTestId("bill-kind-airtime").click();
  const nets = sheet.getByRole("group", { name: "Which network?" });
  // The number first; its first four digits pick the network.
  await sheet.getByTestId("bill-number").fill("0803");
  await expect(nets.getByRole("button", { name: "MTN" })).toHaveAttribute("aria-pressed", "true");
  await expect(sheet.getByTestId("bill-network-from-number")).toHaveText("From the number");
  await sheet.getByTestId("bill-number").fill("0803 123 4567");
  await expect(nets.getByRole("button", { name: "MTN" })).toHaveAttribute("aria-pressed", "true");
  // Quick amounts within the network's range.
  const quick = sheet.getByRole("group", { name: "Quick amounts" });
  await expect(quick.getByRole("button")).toHaveText(["₦100", "₦200", "₦500", "₦1,000", "₦2,000", "₦5,000"]);
  await quick.getByRole("button", { name: "₦500" }).click();
  await expect(sheet.getByTestId("bill-amount")).toHaveValue("500");
  await expect(sheet.getByTestId("bill-prepare")).toHaveText("Continue · ₦500");
  await axeBoth(page, "airtime's form");
  await shot(page, "2-airtime-form");

  // Changed by hand: Airtel's biller is what is sent.
  await nets.getByRole("button", { name: "Airtel" }).click();
  await expect(nets.getByRole("button", { name: "Airtel" })).toHaveAttribute("aria-pressed", "true");
  await expect(nets.getByRole("button", { name: "MTN" })).toHaveAttribute("aria-pressed", "false");
  await expect(sheet.getByTestId("bill-network-from-number")).toHaveCount(0);
  const asked = page.waitForRequest((r) => r.url().endsWith("/v1/bills/purchases") && r.method() === "POST");
  await sheet.getByTestId("bill-prepare").click();
  const body = (await asked).postDataJSON() as Record<string, unknown>;
  expect(body).toMatchObject({ category: "airtime", biller_id: "airtel", customer: "08031234567", amount_kobo: 50_000 });

  const check = sheet.getByTestId("pay-check");
  await expect(check.getByTestId("bill-what")).toHaveText("₦500 Airtel airtime");
  await expect(check.getByTestId("bill-customer")).toContainText("Phone number ••4567");
  await expect(sheet).not.toContainText("08031234567");
  await axeBoth(page, "airtime to confirm");
  await sheet.getByTestId("pay-confirm").click();
  const sent = sheet.getByTestId("pay-sent");
  await expect(sent).toContainText("Bought", { timeout: 30_000 });

  await page.keyboard.press("Escape");
  await page.goto("/payments");
  await expect(page.getByTestId("payment").first()).toContainText("₦500 Airtel airtime");
});

test("data: a saved phone fills the number and network, a monthly plan bought", async ({ page }) => {
  test.setTimeout(150_000);
  await business(page);
  const saved = await page.request.post("/v1/saved", { headers: H, data: { kind: "person", name: "adeyemi", title: "Adeyemi", details: { phone: "08031234567" } } });
  expect(saved.status(), await saved.text()).toBe(201);
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-data").click();
  await sheet.getByTestId("bill-saved").getByRole("button", { name: "Saved: Adeyemi" }).click();
  await expect(sheet.getByTestId("bill-number")).toHaveValue("08031234567");
  const nets = sheet.getByRole("group", { name: "Which network?" });
  await expect(nets.getByRole("button", { name: "MTN" })).toHaveAttribute("aria-pressed", "true");

  // Plans by how long they last.
  const groups = sheet.getByRole("group", { name: "How long it lasts" });
  await expect(groups.getByRole("button")).toHaveText(["Daily", "Weekly", "Monthly"]);
  await groups.getByRole("button", { name: "Monthly" }).click();
  const plans = sheet.getByRole("list", { name: "Which plan?" });
  await expect(plans.getByTestId("bill-plan")).toHaveCount(2);
  await plans.getByRole("button", { name: /^2GB/ }).click();
  await expect(plans.getByRole("button", { name: /^2GB/ })).toContainText("30 days");
  await expect(sheet.getByTestId("bill-prepare")).toHaveText("Continue · ₦2,000");
  await axeBoth(page, "data's plans");
  await shot(page, "3-data-plans");

  const asked = page.waitForRequest((r) => r.url().endsWith("/v1/bills/purchases") && r.method() === "POST");
  await sheet.getByTestId("bill-prepare").click();
  const body = (await asked).postDataJSON() as Record<string, unknown>;
  expect(body).toMatchObject({ category: "data", payee: "@adeyemi" });
  expect(String(body.product_code)).toMatch(/2gb/);
  const check = sheet.getByTestId("pay-check");
  await expect(check.getByTestId("bill-what")).toHaveText("MTN 2GB data, 30 days");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet.getByTestId("pay-sent")).toContainText("Bought", { timeout: 30_000 });
});

test("TV: the smartcard checked, its bouquet renewed first", async ({ page }) => {
  test.setTimeout(150_000);
  await business(page);
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-tv").click();
  await sheet.getByRole("group", { name: "Which TV provider?" }).getByRole("button", { name: "DStv" }).click();
  await sheet.getByTestId("bill-number").fill("7027123456");
  const found = sheet.getByTestId("bill-found");
  await expect(found.getByTestId("bill-found-name")).toHaveText("ADA OBI");
  await expect(found.getByTestId("bill-found-bouquet")).toHaveText("On DStv Padi now");
  const renew = sheet.getByTestId("bill-renew");
  await expect(renew).toContainText("Renew DStv Padi · ₦4,400");
  await expect(sheet.getByRole("list", { name: "Which bouquet?" })).not.toContainText("DStv Padi");
  await renew.click();
  await expect(renew).toHaveAttribute("aria-pressed", "true");
  await expect(sheet.getByTestId("bill-prepare")).toHaveText("Continue · ₦4,400");
  await axeBoth(page, "TV's renew");
  await shot(page, "4-tv-renew");

  await sheet.getByTestId("bill-prepare").click();
  const check = sheet.getByTestId("pay-check");
  await expect(check.getByTestId("pay-name")).toHaveText("ADA OBI");
  await expect(check.getByTestId("bill-what")).toHaveText("DStv Padi");
  await sheet.getByTestId("pay-confirm").click();
  await expect(sheet.getByTestId("pay-sent")).toContainText("Bought", { timeout: 30_000 });
});

test("electricity: the meter's name before it is prepared, the meter's code after", async ({ page }) => {
  test.setTimeout(150_000);
  await business(page);
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-electricity").click();
  await sheet.getByRole("group", { name: "Which electricity company?" }).getByRole("button", { name: "Ikeja Electric" }).click();
  // A meter is checked on its side (its company's prepaid or postpaid
  // plan): nothing is asked before it is said.
  await sheet.getByTestId("bill-number").fill("45012345678");
  await expect(sheet.getByTestId("bill-found")).toHaveCount(0);
  await sheet.getByRole("group", { name: "Prepaid or postpaid?" }).getByRole("button", { name: "Postpaid" }).click();
  // A prepaid meter checked as postpaid: not found on that side.
  await expect(sheet.getByTestId("bill-not-found")).toHaveText("We couldn't find that number with Ikeja Electric. Check it and type it again.");
  await sheet.getByRole("group", { name: "Prepaid or postpaid?" }).getByRole("button", { name: "Prepaid" }).click();
  const found = sheet.getByTestId("bill-found");
  await expect(found.getByTestId("bill-found-name")).toHaveText("ADEYEMI STORES");
  await expect(found).toContainText("12 Allen Avenue, Ikeja");
  await expect(found).toContainText("Prepaid meter");
  const quick = sheet.getByRole("group", { name: "Quick amounts" });
  await expect(quick.getByRole("button")).toHaveText(["₦1,000", "₦2,000", "₦5,000", "₦10,000", "₦20,000"]);
  await quick.getByRole("button", { name: "₦10,000" }).click();
  await expect(sheet.getByTestId("bill-prepare")).toHaveText("Continue · ₦10,000");
  await axeBoth(page, "electricity's form with the meter's name");
  await shot(page, "5-meter-name");

  await sheet.getByTestId("bill-prepare").click();
  const check = sheet.getByTestId("pay-check");
  await expect(check.getByTestId("pay-name")).toHaveText("ADEYEMI STORES");
  await expect(check.getByTestId("bill-address")).toHaveText("12 Allen Avenue, Ikeja");
  await expect(check.getByTestId("bill-what")).toHaveText("₦10,000 Ikeja Electric prepaid");
  // No provider's fee spoken of: iswallet charges none today and will say
  // one before it does.
  await expect(check.getByTestId("pay-fee")).toHaveText("No fee");
  await shot(page, "6-electricity-to-confirm");
  await sheet.getByTestId("pay-confirm").click();

  const code = sheet.getByTestId("bill-token-digits");
  await expect(code).toHaveText(/^\d{4}( \d{4}){4}$/, { timeout: 30_000 });
  // iswallet gives no units: none are shown.
  await expect(sheet.getByTestId("bill-token-units")).toHaveCount(0);
  await axeBoth(page, "electricity bought");
  await shot(page, "7-meter-code-sheet");

  const digits = (await code.textContent()) ?? "";
  await sheet.getByRole("link", { name: "See the payment" }).click();
  await expect(page.getByTestId("payment-status")).toHaveText("Paid");
  await expect(page.getByTestId("bill-token-digits")).toHaveText(digits);
  await expect(page.getByTestId("payment-hero")).toContainText("Bought");
  await axeBoth(page, "the purchase's page");
  await shot(page, "8-meter-code-page");
});

// A company whose plans do not say which side they are (their names hold
// neither prepaid nor postpaid): the meter's check answers which_product
// with them, and they are offered to pick, never left as an error the
// person cannot get past; the meter is then checked on the plan picked.
test("electricity: plans that do not say their side are offered, then the meter checked on the one picked", async ({ page }) => {
  await business(page);
  const plans = [
    { code: "IKEDC_TOKEN", name: "Ikeja Electric Token", amount_kobo: 0 },
    { code: "IKEDC_BILL", name: "Ikeja Electric Bill", amount_kobo: 0 },
  ];
  const checked: Record<string, unknown>[] = [];
  await page.route("**/v1/bills/validate", (r) => {
    const b = r.request().postDataJSON() as Record<string, unknown>;
    checked.push(b);
    if (!b.product_code) {
      return r.fulfill({ status: 409, contentType: "application/json", body: JSON.stringify({ error: "Is it a prepaid or postpaid Ikeja Electric meter?", code: "which_product", options: plans }) });
    }
    return r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ valid: true, customer_name: "ADEYEMI STORES", address: "12 Allen Avenue, Ikeja", product_code: b.product_code }) });
  });
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-electricity").click();
  await sheet.getByRole("group", { name: "Which electricity company?" }).getByRole("button", { name: "Ikeja Electric" }).click();
  await sheet.getByTestId("bill-number").fill("45012345678");
  await sheet.getByRole("group", { name: "Prepaid or postpaid?" }).getByRole("button", { name: "Prepaid" }).click();
  const which = sheet.getByRole("group", { name: "Which plan?" });
  await which.getByRole("button", { name: "Ikeja Electric Token" }).click();
  await expect(sheet.getByTestId("bill-found").getByTestId("bill-found-name")).toHaveText("ADEYEMI STORES");
  expect(checked.at(-1)?.product_code).toBe("IKEDC_TOKEN");
});

test("the chat's card for buy 1GB data for @adeyemi", async ({ page }) => {
  test.setTimeout(150_000);
  await business(page);
  const saved = await page.request.post("/v1/saved", { headers: H, data: { kind: "person", name: "adeyemi", title: "Adeyemi", details: { phone: "08031234567" } } });
  expect(saved.status(), await saved.text()).toBe(201);
  const said = await page.request.post("/v1/taskiem-chat", { headers: H, data: { text: "buy 1GB data for @adeyemi" } });
  expect(said.status(), await said.text()).toBe(200);

  await page.goto("/chat?with=taskiem");
  const card = page.getByTestId("pay-ready-card").last();
  await expect(card).toContainText("Ready to buy");
  await expect(card.getByTestId("pay-ready-what")).toHaveText("MTN 1GB data, 7 days");
  await expect(card).toContainText("Phone number ••4567");
  await axeBoth(page, "the chat's card");
  await shot(page, "9-chat-card");

  await card.getByTestId("pay-ready-go").click();
  await expect(page.getByTestId("payment-hero")).toContainText("₦1,000");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Buy MTN 1GB data, 7 days");
  await page.getByTestId("payment-confirm").click();
  // Confirmed (the page shows what confirming answered), then bought.
  await expect(page.getByTestId("payment-status")).not.toHaveText("To confirm", { timeout: 20_000 });
  await expect(async () => {
    await page.reload();
    await expect(page.getByTestId("payment-status")).toHaveText("Paid", { timeout: 2_000 });
  }).toPass({ timeout: 40_000 });
});

test("a business with nothing that sells bills is told so", async ({ page }) => {
  await business(page, true);
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-tv").click();
  await expect(sheet.getByTestId("bill-no-provider")).toContainText("Bills aren't set up for this business yet");
  await axeBoth(page, "no bills");
});

// iswallet withdrew every biller, or its answer could not be read, so the
// list came back empty
// (docs/integrations/iswallet.md, Bills): said in words, nothing to pick,
// the button off.
test("a kind with nothing to buy just now is said so, not shown blank", async ({ page }) => {
  await business(page, true);
  await page.route("**/v1/bills/billers?category=airtime", (r) => r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ billers: [] }) }));
  const sheet = await openBills(page);
  await sheet.getByTestId("bill-kind-airtime").click();
  await expect(sheet.getByTestId("bill-not-available")).toHaveText("Airtime isn't available just now. Try again later.");
  await expect(sheet.getByTestId("bill-billers")).toHaveCount(0);
  await expect(sheet.getByTestId("bill-number")).toHaveCount(0);
  await expect(sheet.getByTestId("bill-prepare")).toBeDisabled();
  await axeBoth(page, "nothing to buy just now");
  await shot(page, "10-not-available");
});
