// Records a customer ordering on a business's real PUBLIC web order page, at
// phone size (390 x 844 at 2x), with the recording method of
// video/recording/lib.mjs (Chrome's screencast, taps shown as a lime ring):
// pick an item and size, Add to bag, Your bag, Checkout, Delivery, the
// delivery area with its fee, address, When do you pay, Pay / Send order,
// the status page, and Pay by bank transfer (a one-time account number).
// Every step is a tap or a field a visitor has; nothing is pre-filled.
//
//   bash video/berrybowl/world.sh                      # once: the server and Berrybowl Kitchen
//   node video/berrybowl/public-order.mjs              # record (about 50 s)
//   STILLS=/some/dir node video/berrybowl/public-order.mjs   # also keep a picture of each screen
//
// Output: video/out/recording/berrybowl-order.mp4 (OUT_COPY=dir copies it there too).
// The public host answers *.demo.test on 127.0.0.1:18096; Chromium maps the
// name to this machine for this recording only (no hosts file).
import { createRequire } from "node:module";
import { request as httpsRequest } from "node:https";
import { copyFileSync, mkdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { record, sleep, OUT } from "../recording/lib.mjs";

const here = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(path.join(here, "..", "..", "web", "package.json"));
const { chromium } = require("@playwright/test");

const PORT = process.env.PUBLIC_PORT ?? "18096";
const SLUG = process.env.SLUG ?? "berrybowl";
const URL0 = `http://${SLUG}.demo.test:${PORT}/`;
const STILLS = process.env.STILLS;
if (STILLS) mkdirSync(STILLS, { recursive: true });

// The tap ring of lib.mjs (not exported there).
const taps = `addEventListener("pointerdown", (e) => {
  const d = document.createElement("div");
  d.style.cssText = "position:fixed;z-index:2147483647;pointer-events:none;left:" + (e.clientX - 22) + "px;top:" + (e.clientY - 22) + "px;width:44px;height:44px;border-radius:50%;background:rgba(200,241,105,.45);box-shadow:0 0 0 2px rgba(13,59,46,.35);transition:transform .45s ease-out,opacity .45s ease-out";
  document.documentElement.appendChild(d);
  requestAnimationFrame(() => { d.style.transform = "scale(1.6)"; d.style.opacity = "0"; });
  setTimeout(() => d.remove(), 600);
}, true);`;

const browser = await chromium.launch({
  executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined,
  args: [`--host-resolver-rules=MAP *.demo.test 127.0.0.1`],
});
const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, hasTouch: true, isMobile: true, colorScheme: "light", timezoneId: "Africa/Lagos", locale: "en-NG" });
await ctx.addInitScript(taps);
// The demo's photo storage (web/e2e/demo/_fakexenibase) says it is at a public
// IP literal (45.33.0.1:<port>) that only exists as a loopback listener with
// a self-signed certificate. Photos are fetched from there on this machine;
// a real shop's photos come from its own storage host.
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
await page.goto(URL0); // off camera: the phone already has the page open
await page.waitForLoadState("load");
await sleep(500);

let n = 0;
const still = async (name) => {
  if (STILLS) await page.screenshot({ path: path.join(STILLS, `${String(++n).padStart(2, "0")}-${name}.png`) });
};
// A visitor's tap: scroll it into view gently, look, then touch.
const tap = async (loc, { look = 700 } = {}) => {
  await loc.scrollIntoViewIfNeeded();
  await sleep(look);
  await loc.tap();
};
const typeInto = async (loc, text) => {
  await tap(loc, { look: 350 });
  await loc.pressSequentially(text, { delay: 90 });
  await sleep(400);
};

const file = await record(page, "berrybowl-order", async () => {
  // 1 The page: look, then open the parfait.
  await sleep(2200);
  await still("home");
  await page.evaluate(() => window.scrollBy({ top: 420, behavior: "smooth" }));
  await sleep(1500);
  await tap(page.getByRole("link", { name: "Berry Layer Parfait Set", exact: true }));
  await page.waitForURL(/\/i\/\d+/);
  await sleep(1600);

  // 2 The item: pick a size, Add to bag.
  await still("item");
  await tap(page.locator("label.pdp-choice", { hasText: "Medium" }), { look: 1400 });
  await sleep(900);
  await still("item-size");
  await tap(page.getByRole("button", { name: /^Add to bag/ }), { look: 1000 });
  await page.getByRole("heading", { name: "Your bag" }).waitFor();
  await sleep(1600);

  // 3 Your bag: two of them, with +.
  await still("bag");
  await tap(page.getByRole("button", { name: /^One more/ }), { look: 1200 });
  await sleep(1500);
  await still("bag-two");

  // 4 Checkout.
  await tap(page.getByRole("button", { name: "Checkout" }), { look: 1000 });
  await page.getByRole("heading", { name: "Checkout" }).waitFor();
  await sleep(1400);
  await still("checkout");

  // 5 How do you want it? Delivery, then the area with its fee.
  await tap(page.getByText("Delivery", { exact: true }).first(), { look: 1100 });
  await sleep(600);
  await still("how-do-you-want-it");
  const area = page.getByLabel(/Delivery area/);
  await area.scrollIntoViewIfNeeded();
  await sleep(900);
  await area.selectOption("Lekki Phase 1"); // the select's own list is the browser's; the pick is the visitor's
  await sleep(1300);
  await still("delivery-area");
  await typeInto(page.getByLabel(/Delivery address/), "4 Ladoke Akintola Close, Lekki Phase 1");

  // 6 Your details.
  await typeInto(page.getByLabel("Your name"), "Bola Ade");
  await typeInto(page.getByLabel("Phone number"), "0803 555 1234");
  await still("details");

  // 7 When do you pay? Now.
  const pay = page.getByText("When do you pay?");
  await pay.scrollIntoViewIfNeeded();
  await sleep(1200);
  await still("when-do-you-pay");
  await tap(page.getByText("Now", { exact: true }), { look: 900 });
  await sleep(900);
  await still("pay-now");

  // 8 Send: the button reads "Pay ₦…" when paying now ("Send order" when paying on arrival).
  const send = page.getByRole("button", { name: /^(Pay ₦|Send order)/ });
  await tap(send, { look: 1200 });
  await page.getByRole("heading", { name: /We have your order|Pay for your order/ }).waitFor();
  await sleep(1500);
  await still("we-have-your-order");

  // 9 The status page: Pay by bank transfer, then the one-time number.
  const transfer = page.getByRole("button", { name: "Pay by bank transfer" });
  await transfer.waitFor({ timeout: 30000 });
  await sleep(1600);
  await still("status-pay");
  await tap(transfer, { look: 1000 });
  await page.getByText(/Valid until/).waitFor({ timeout: 30000 });
  await sleep(1500);
  await page.getByText(/Valid until/).scrollIntoViewIfNeeded();
  await sleep(2500);
  await still("transfer-number");
});
await ctx.close();
await browser.close();
console.log(file);
if (process.env.OUT_COPY) {
  mkdirSync(process.env.OUT_COPY, { recursive: true });
  copyFileSync(file, path.join(process.env.OUT_COPY, "berrybowl-order.mp4"));
}
process.exit(0);
