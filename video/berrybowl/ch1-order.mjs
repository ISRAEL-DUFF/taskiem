// Chapter 1: Chiamaka Eze orders on Berrybowl Kitchen's public web page and gets
// the one-time account number. Same steps as public-order.mjs, with captions.
// The order's reference, amount and account number go to out/berrybowl/order.json
// for chapters 3 and 4.
//   node video/berrybowl/ch1-order.mjs         # record, build
import { createRequire } from "node:module";
import { request as httpsRequest } from "node:https";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { act, build, say } from "../howto/howto.mjs";
import { STILLS, stiller, putState, sleep } from "./lib-bb.mjs";

const here = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(path.join(here, "..", "..", "web", "package.json"));
const { chromium } = require("@playwright/test");
const URL0 = `http://berrybowl.demo.test:${process.env.PUBLIC_PORT ?? "18096"}/`;
const taps = `addEventListener("pointerdown", (e) => {
  const d = document.createElement("div");
  d.style.cssText = "position:fixed;z-index:2147483647;pointer-events:none;left:" + (e.clientX - 22) + "px;top:" + (e.clientY - 22) + "px;width:44px;height:44px;border-radius:50%;background:rgba(200,241,105,.45);box-shadow:0 0 0 2px rgba(13,59,46,.35);transition:transform .45s ease-out,opacity .45s ease-out";
  document.documentElement.appendChild(d);
  requestAnimationFrame(() => { d.style.transform = "scale(1.6)"; d.style.opacity = "0"; });
  setTimeout(() => d.remove(), 600);
}, true);`;
const browser = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined, args: [`--host-resolver-rules=MAP *.demo.test 127.0.0.1`] });
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, hasTouch: true, isMobile: true, colorScheme: "light", timezoneId: "Africa/Lagos", locale: "en-NG" });
await ctx.addInitScript(taps);
// Photo storage of the demo world sits at a loopback listener with its own certificate.
await ctx.route(/^https:\/\/45\.33\.0\.1:\d+\//, (route) => {
  const u = new URL(route.request().url());
  const req = httpsRequest({ host: "127.0.0.1", port: u.port, path: u.pathname + u.search, rejectUnauthorized: false, headers: { Host: u.host } }, (res) => {
    const chunks = [];
    res.on("data", (c) => chunks.push(c));
    res.on("end", () => route.fulfill({ status: res.statusCode ?? 200, headers: { "content-type": String(res.headers["content-type"] ?? "image/jpeg"), "access-control-allow-origin": "*" }, body: Buffer.concat(chunks) }));
  });
  req.on("error", () => route.abort());
  req.end();
});
const page = await ctx.newPage();
page.setDefaultTimeout(20000);
await page.goto(URL0);
await page.waitForLoadState("load");
await sleep(500);
const still = stiller(page, "c1");
const tap = async (loc, { look = 700 } = {}) => { await loc.scrollIntoViewIfNeeded(); await sleep(look); await loc.tap(); };
const typeInto = async (loc, text) => { await tap(loc, { look: 350 }); await loc.pressSequentially(text, { delay: 90 }); await sleep(400); };

await act(page, "bb1-order", "Chiamaka Eze · Berrybowl Kitchen, the customer", async () => {
  await say("Chiamaka opens Berrybowl Kitchen's own web page on her phone.", 2600);
  await still("home");
  await page.evaluate(() => window.scrollBy({ top: 420, behavior: "smooth" }));
  await sleep(1200);
  await say("She taps the Berry Layer Parfait Set to see its sizes.", 1500);
  await tap(page.getByRole("link", { name: "Berry Layer Parfait Set", exact: true }));
  await page.waitForURL(/\/i\/\d+/);
  await sleep(1600);
  await still("item");
  await say("She picks Medium, then taps Add to bag.", 800);
  await tap(page.locator("label.pdp-choice", { hasText: "Medium" }), { look: 1400 });
  await sleep(900);
  await still("item-size");
  await tap(page.getByRole("button", { name: /^Add to bag/ }), { look: 1000 });
  await page.getByRole("heading", { name: "Your bag" }).waitFor();
  await sleep(1600);
  await still("bag");
  await say("In Your bag she taps One more, so she has two.", 800);
  await tap(page.getByRole("button", { name: /^One more/ }), { look: 1200 });
  await sleep(1500);
  await still("bag-two");
  await say("She taps Checkout to give her order details.", 800);
  await tap(page.getByRole("button", { name: "Checkout" }), { look: 1000 });
  await page.getByRole("heading", { name: "Checkout" }).waitFor();
  await sleep(1400);
  await still("checkout");
  await say("She chooses Delivery, then her area, Lekki Phase 1.", 800);
  await tap(page.getByText("Delivery", { exact: true }).first(), { look: 1100 });
  await sleep(600);
  await still("how-do-you-want-it");
  const area = page.getByLabel(/Delivery area/);
  await area.scrollIntoViewIfNeeded();
  await sleep(900);
  await area.selectOption("Lekki Phase 1");
  await sleep(1300);
  await still("delivery-area");
  await say("Her area shows its ₦1,500 delivery fee. She types her address.", 600);
  await typeInto(page.getByLabel(/Delivery address/), "4 Ladoke Akintola Close, Lekki Phase 1");
  await say("She types her name and her phone number on the form.", 400);
  await typeInto(page.getByLabel("Your name"), "Chiamaka Eze");
  await typeInto(page.getByLabel("Phone number"), "0803 555 1234");
  await still("details");
  const pay = page.getByText("When do you pay?");
  await pay.scrollIntoViewIfNeeded();
  await sleep(800);
  await say("Under When do you pay?, she chooses Now to pay online.", 800);
  await still("when-do-you-pay");
  await tap(page.getByText("Now", { exact: true }), { look: 900 });
  await sleep(900);
  await still("pay-now");
  await say("She taps the Pay button to send her order.", 600);
  await tap(page.getByRole("button", { name: /^(Pay ₦|Send order)/ }), { look: 1200 });
  await page.getByRole("heading", { name: /We have your order|Pay for your order/ }).waitFor();
  await sleep(1500);
  await still("we-have-your-order");
  const transfer = page.getByRole("button", { name: "Pay by bank transfer" });
  await transfer.waitFor({ timeout: 30000 });
  await say("Berrybowl has her order. She taps Pay by bank transfer.", 1800);
  await still("status-pay");
  await tap(transfer, { look: 1000 });
  await page.getByText(/Valid until/).waitFor({ timeout: 30000 });
  await say("She gets a one-time account number made for this order.", 1500);
  await page.getByText(/Valid until/).scrollIntoViewIfNeeded();
  await sleep(2500);
  await still("transfer-number");
  await sleep(2000);
});
const text = await page.locator("body").innerText();
const number = text.match(/Transfer ₦[\d,]+ to\s+(\d{10})/)?.[1];
const total = text.match(/Transfer (₦[\d,]+) to/)?.[1];
const reference = text.match(/Reference (BE-[A-Z0-9]+)/)?.[1];
if (!number || !reference) throw new Error("no account number on the page:\n" + text);
putState({ reference, account_number: number, total, amount_kobo: Number(total.replace(/[^\d]/g, "")) * 100, status_url: page.url(), placed_at: new Date().toISOString() });
console.log("ORDER", reference, total, number);
await ctx.close();
await browser.close();
console.log(build("berrybowl-1-order", [{ act: "bb1-order" }]));
process.exit(0);
