import { spawn, execFileSync, type ChildProcess } from "node:child_process";
import { createServer, type Server } from "node:http";
import { createConnection } from "node:net";
import { mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money on You on the web (docs/spec/personal-money.md §8, web end to end),
// against the real server and the stand-in iswallet (tools/fakeiswallet) on
// the port serve.sh points Taskiem's own iswallet test client at: a person
// who came in with their phone opens their wallet with their email and BVN,
// saves Your bank account (named by the bank), sets a PIN, withdraws with
// it and follows the withdrawal until it is sent, buys airtime from the
// wallet with its key, sets a daily limit, reads the statement, and talks
// to their own Taskiem chat. Codes go out on WhatsApp to the fake Graph API
// (as you.spec.ts), so this spec runs alone with those that share its
// ports. Phone width, axe in both themes. Set YOU_MONEY_SHOTS to keep
// screenshots.
test.use({ bypassCSP: true, baseURL: "http://localhost:18080", viewport: { width: 360, height: 780 } });
test.describe.configure({ mode: "serial" });

const walletPort = 12829;
const graphPort = 12626;
const root = fileURLToPath(new URL("../..", import.meta.url));
const shots = process.env.YOU_MONEY_SHOTS;
let fake: ChildProcess | undefined;
let graph: Server;
const sent: { to: string; template?: { components?: { parameters?: { text?: string }[] }[] } }[] = [];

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
  for (let i = 0; i < 180 && (await busy(walletPort)); i++) await new Promise((r) => setTimeout(r, 1000));
  execFileSync("go", ["build", "-o", "bin/fakeiswallet", "./tools/fakeiswallet"], { cwd: root, stdio: "ignore" });
  fake = spawn(`${root}/bin/fakeiswallet`, ["-addr", `127.0.0.1:${walletPort}`], { cwd: root, stdio: "ignore" });
  graph = createServer((req, res) => {
    let body = "";
    req.on("data", (c: Buffer) => (body += c.toString("utf8")));
    req.on("end", () => {
      res.writeHead(200, { "Content-Type": "application/json" });
      if (req.method === "POST" && req.url?.endsWith("/messages")) {
        const m = JSON.parse(body) as (typeof sent)[number];
        sent.push(m);
        res.end(JSON.stringify({ messaging_product: "whatsapp", contacts: [{ input: m.to, wa_id: m.to.replace(/^\+/, "") }], messages: [{ id: `wamid.money${sent.length}` }] }));
        return;
      }
      res.end("{}");
    });
  });
  await new Promise<void>((resolve) => graph.listen(graphPort, "127.0.0.1", resolve));
  for (let i = 0; i < 200; i++) {
    if (await busy(walletPort)) return;
    await new Promise((r) => setTimeout(r, 1000));
  }
  throw new Error("the stand-in iswallet did not start");
});

test.afterAll(async () => {
  fake?.kill("SIGTERM");
  await new Promise<void>((resolve) => graph.close(() => resolve()));
});

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      if (!localStorage.getItem("taskiem-theme")) localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

async function look(page: Page, where: string, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: `${shots}/real-${name}-${scheme}.png`, fullPage: true });
    }
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(360);
}

function aNumber(): { typed: string; e164: string } {
  const rest = String(Date.now()).slice(-7) + String(Math.floor(Math.random() * 10));
  const digits = `81${rest.slice(0, 8)}`;
  return { typed: `0${digits.slice(0, 3)} ${digits.slice(3, 6)} ${digits.slice(6)}`, e164: `+234${digits}` };
}

async function codeFor(e164: string, after: number): Promise<string> {
  let code = "";
  await expect
    .poll(() => {
      const m = sent.slice(after).filter((x) => x.to === e164 || x.to === e164.slice(1)).pop();
      code = m?.template?.components?.flatMap((c) => c.parameters ?? []).find((p) => /^\d{6}$/.test(p.text ?? ""))?.text ?? "";
      return code;
    }, { message: `a code to ${e164}` })
    .toMatch(/^\d{6}$/);
  return code;
}

/** A new person, in with their phone, on You. */
async function person(page: Page, name: string) {
  const n = aNumber();
  await page.goto("/login");
  const before = sent.length;
  await page.getByLabel("Your phone number").fill(n.typed);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("6-digit code").fill(await codeFor(n.e164, before));
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("heading", { name: "Make your account" })).toBeVisible();
  await page.getByLabel("Your name").fill(name);
  await page.getByLabel("I'm 18 or over").check();
  await page.getByTestId("way-in-terms").getByRole("checkbox").check();
  await page.getByRole("button", { name: "Create" }).click();
  await expect(page.getByRole("heading", { name: `Hello, ${name.split(" ")[0]}` })).toBeVisible();
  return n;
}

test("a person opens their wallet, withdraws with their PIN, buys airtime and talks to Taskiem", async ({ page }) => {
  test.setTimeout(300_000);
  const n = await person(page, "Ada Obi");
  const keyed: { url: string; key?: string }[] = [];
  page.on("request", (r) => {
    const u = new URL(r.url());
    if (r.method() === "POST" && /^\/v1\/me\/(payments|bills\/purchases|wallet\/withdraw)$/.test(u.pathname)) keyed.push({ url: u.pathname, key: r.headers()["idempotency-key"] });
  });

  // The Wallet tab: before a wallet, then opening it.
  await page.getByTestId("you-tab-wallet").click();
  await expect(page.getByTestId("wallet-open")).toBeVisible();
  await look(page, "the wallet before it is opened", "1-wallet-before");
  await page.getByTestId("wallet-open-go").click();
  await expect(page.getByRole("alert")).toContainText("email");
  await page.getByTestId("wallet-open-email").fill("ada@example.com");
  await page.getByTestId("wallet-open-bvn").fill("22212345678");
  await page.getByTestId("wallet-open-go").click();
  await expect(page.getByTestId("wallet-number")).toHaveText(/^88\d \d{3} \d{4}$/, { timeout: 30_000 });
  await expect(page.getByTestId("wallet-balance")).toHaveText("₦500,000");
  await page.getByTestId("wallet-add").click();
  await expect(page.getByTestId("add-money")).toContainText("Ada Obi");
  await look(page, "the wallet", "2-wallet");

  // Never a business: not in the person's businesses.
  const mine = (await (await page.request.get("/v1/me/businesses")).json()) as { businesses: { name: string }[] };
  expect(mine.businesses).toEqual([]);

  // The statement, in the person's name.
  const pdf = await page.getByTestId("statement-pdf").getAttribute("href");
  expect(pdf).toMatch(/^\/v1\/me\/statement\?/);
  const got = await page.request.get(pdf ?? "");
  expect(got.status()).toBe(200);
  expect(got.headers()["content-type"]).toContain("pdf");

  // Withdraw needs Your bank account first.
  await page.getByTestId("wallet-withdraw").click();
  await expect(page.getByTestId("withdraw-bank-first")).toBeVisible();
  await page.getByRole("link", { name: "Your bank account" }).click();
  await page.getByTestId("payout-bank").selectOption({ label: "GTBank" });
  await page.getByTestId("account-number").fill("0123456789");
  await page.getByTestId("payout-save").click();
  await expect(page.getByTestId("payout-saved")).toContainText("ADA OBI STORES", { timeout: 20_000 });
  await expect(page.getByTestId("payout-checked")).toContainText("Named by the bank");
  await look(page, "your bank account", "3-bank-account");

  // A PIN, by a code to the phone.
  await page.goto("/you/settings");
  const card = page.getByTestId("your-pin");
  await card.getByRole("textbox", { name: /^PIN / }).fill("4829");
  await card.getByLabel("The same PIN again").fill("4829");
  const before = sent.length;
  await card.getByRole("button", { name: "Send me a code" }).click();
  await card.getByTestId("your-pin-code").fill(await codeFor(n.e164, before));
  await card.getByRole("button", { name: "Set PIN" }).click();
  await expect(card.getByTestId("your-pin-state")).toContainText("PIN set");

  // Withdraw ₦5,000 with the PIN, followed until it is sent.
  await page.goto("/you/wallet/withdraw");
  await page.getByTestId("withdraw-amount").fill("5000");
  await page.getByTestId("withdraw-go").click();
  await page.getByTestId("proof-pin").fill("1111");
  await page.getByTestId("proof-pin-go").click();
  await expect(page.getByRole("dialog")).toContainText("That PIN is not right");
  await page.getByTestId("proof-pin").fill("4829");
  await page.getByTestId("proof-pin-go").click();
  await expect(page.getByTestId("withdraw-state")).toHaveText("Sent", { timeout: 90_000 });
  await look(page, "a withdrawal sent", "4-withdrawn");
  const wd = keyed.filter((k) => k.url === "/v1/me/wallet/withdraw");
  expect(wd.length).toBeGreaterThanOrEqual(2);
  expect(new Set(wd.map((k) => k.key)).size).toBe(1);

  // Airtime from the wallet, with its key, confirmed with the PIN.
  await page.goto("/you/wallet");
  await page.getByTestId("wallet-bills").click();
  const sheet = page.getByTestId("bill-sheet");
  await sheet.getByTestId("bill-kind-airtime").click();
  await sheet.getByRole("group", { name: "Which network?" }).getByRole("button", { name: "MTN" }).click();
  await sheet.getByTestId("bill-number").fill("0803 123 4567");
  await sheet.getByTestId("bill-amount").fill("500");
  await sheet.getByTestId("bill-prepare").click();
  await expect(sheet.getByTestId("bill-what")).toHaveText("₦500 MTN airtime");
  await sheet.getByTestId("pay-confirm").click();
  await sheet.getByTestId("pay-pin").fill("4829");
  await sheet.getByTestId("pay-pin-confirm").click();
  await expect(sheet.getByTestId("pay-sent")).toContainText("Bought", { timeout: 60_000 });
  expect(keyed.find((k) => k.url === "/v1/me/bills/purchases")?.key).toBeTruthy();
  await page.keyboard.press("Escape");

  // Send money lists it; Transactions has the movements.
  await page.goto("/you/pay");
  await expect(page.getByTestId("payment").first()).toContainText("MTN airtime");
  await look(page, "send money", "5-send");
  await page.goto("/you/wallet/transactions?period=all");
  await expect(page.getByTestId("tx-row").first()).toBeVisible({ timeout: 30_000 });
  await look(page, "transactions", "6-transactions");

  // The daily limit: set with nothing, taken away with the PIN.
  await page.goto("/you/settings/limit");
  await page.getByTestId("pay-limit-new").fill("20000");
  await page.getByTestId("pay-limit-save").click();
  await expect(page.getByTestId("pay-limit-now")).toContainText("₦20,000 a day");
  await page.getByTestId("pay-limit-remove").click();
  await page.getByTestId("proof-pin").fill("4829");
  await page.getByTestId("proof-pin-go").click();
  await expect(page.getByTestId("pay-limit-now")).toContainText("None of your own");

  // The Taskiem chat on You: the balance, and a business's words.
  await page.goto("/you");
  await page.getByTestId("you-taskiem-row").click();
  const box = page.getByLabel("Message to Taskiem");
  await box.fill("balance");
  await box.press("Enter");
  await expect(page.getByTestId("taskiem-pane")).toContainText(/wallet holds/i, { timeout: 30_000 });
  await box.fill("record a sale of 2 bags of rice");
  await box.press("Enter");
  await expect(page.getByTestId("taskiem-pane")).toContainText("That is for a business", { timeout: 30_000 });
  await look(page, "the Taskiem chat", "7-taskiem");
  await page.getByRole("button", { name: "Start something", exact: true }).click();
  await expect(page).toHaveURL(/\/you\/start$/);
});
