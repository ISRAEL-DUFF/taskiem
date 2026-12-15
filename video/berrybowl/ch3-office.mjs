// Chapter 3: the back office, on the web, same order as chapters 1 and 4.
// Acts: Bisi (owner) approves the paid order; Sam (shift manager) offers it to a
// free rider; the rider takes it on WhatsApp and moves it Picked up, Arrived,
// Delivered with a photo; Sam follows each step on the order's page.
// Wants the order paid (ch4-money.mjs).
//   node video/berrybowl/ch3-office.mjs
import { act, build, say } from "../howto/howto.mjs";
import { getState, putState, staff, closeAll, stiller, tapper, sleep, ring } from "./lib-bb.mjs";
import { session, riderTaps, riderSendsPhoto, RIDERS } from "./riders-bb.mjs";

const order = getState();
if (!order.reference) throw new Error("run ch1-order.mjs and ch4-money.mjs first");
const REF = order.reference;
const rider = RIDERS.Ibrahim;
const api = await session("berry");

// ---- Bisi accepts it
if (!process.env.SKIP_OWNER) {
  const { ctx, page } = await staff("berry");
  const still = stiller(page, "c3a");
  const tap = tapper(page);
  await act(page, "bb3-owner", "Bisi Adeyemi · Berrybowl Kitchen, the owner", async () => {
    await sleep(400);
    await say("Bisi opens Menu, then Approvals. Chiamaka's paid order is waiting.", 700);
    await tap(page.locator('nav[aria-label="Quick"]').getByText("Menu", { exact: true }), { look: 700 });
    await sleep(900);
    await still("menu");
    await tap(page.getByRole("link", { name: /^Approvals/ }).first(), { look: 700 });
    const card = page.locator("section, article, li, div").filter({ hasText: REF }).filter({ has: page.getByRole("button", { name: "Approve" }) }).last();
    await card.waitFor();
    await card.scrollIntoViewIfNeeded();
    await sleep(1800);
    await still("approvals");
    await say("The card lists the items, Lekki Phase 1 delivery, and Paid: Yes.", 3000);
    await say("Bisi taps Approve, then Confirm. The order is accepted.", 900);
    await tap(card.getByRole("button", { name: "Approve" }), { look: 900 });
    await sleep(1200);
    await still("approve-sheet");
    await tap(page.getByRole("button", { name: "Confirm" }), { look: 900 });
    await page.getByText("Decision recorded").waitFor();
    await sleep(2200);
    await still("approved");
  });
  await ctx.close();
}

// ---- Sam, on his Home screen, sees it listed as accepted
if (!process.env.SKIP_OWNER) {
  const { ctx, page } = await staff("sam");
  const still = stiller(page, "c3b");
  const tap = tapper(page);
  await act(page, "bb3-sam", "Sam · Berrybowl Kitchen, the shift manager", async () => {
    await sleep(400);
    await say("Sam, the shift manager, taps Orders, then Open orders, on Home.", 700);
    await tap(page.getByRole("button", { name: "Orders", exact: true }), { look: 700 });
    await sleep(900);
    await tap(page.getByText("Open orders").first(), { look: 700 });
    await page.getByText(new RegExp(`${REF}.*accepted`)).first().waitFor();
    await page.getByText(/Open orders, newest first/).scrollIntoViewIfNeeded();
    await sleep(1200);
    await still("open-orders");
    await say("Chiamaka's order is listed as accepted, ready for a rider.", 4200);
  });
  await ctx.close();
}

// ---- Bisi finds a rider and follows the delivery
{
  const { ctx, page } = await staff("berry");
  const still = stiller(page, "c3c");
  const tap = tapper(page);
  const status = async (re) => {
    // The card follows by itself; reload shortens the wait, then the card is put back in view.
    for (let i = 0; i < 12; i++) {
      if ((await page.getByText(re).count()) > 0) break;
      await sleep(2000);
      if (i === 1 || i === 4) {
        await page.reload();
        await page.getByRole("heading", { name: "Delivery", exact: true }).waitFor();
        await page.getByRole("heading", { name: "Delivery", exact: true }).evaluate((el) => window.scrollBy({ top: el.getBoundingClientRect().top - 90 }));
      }
    }
    await page.getByText(re).first().waitFor({ timeout: 20000 });
  };
  await act(page, "bb3-rider", "Bisi Adeyemi · Berrybowl Kitchen, the owner", async () => {
    await sleep(400);
    await say("Bisi taps Orders and opens Chiamaka's order, now Accepted.", 700);
    await tap(page.locator('nav[aria-label="Quick"]').getByText("Orders", { exact: true }), { look: 700 });
    await page.getByText(REF).first().waitFor();
    await sleep(1500);
    await still("orders");
    await tap(page.getByText(REF).first(), { look: 700 });
    await page.getByRole("heading", { name: `Order ${REF}` }).waitFor();
    const offer = page.getByRole("button", { name: "Offer to a free rider" });
    await offer.scrollIntoViewIfNeeded();
    await sleep(2000);
    await still("order-accepted");
    await say("No rider has it yet. Bisi taps Offer to a free rider.", 800);
    await tap(offer, { look: 900 });
    await status(/Offered to Ibrahim/);
    await sleep(1200);
    await still("offered");
    await say("It is offered to Ibrahim, the rider for Lekki Phase 1.", 2400);
    await riderTaps(api.rq, rider, "Accept");
    await status(/Accepted \d/);
    await sleep(1500);
    await still("accepted");
    await say("Ibrahim accepts on his phone. The Delivery card shows Accepted.", 2600);
    await riderTaps(api.rq, rider, "Picked up");
    await status(/Picked up \d/);
    await sleep(1200);
    await still("picked-up");
    await say("He taps Picked up. The card adds Picked up and the time.", 2600);
    await riderTaps(api.rq, rider, "Arrived");
    await status(/At the door \d/);
    await sleep(1200);
    await still("arrived");
    await say("He taps Arrived at the door. The card adds At the door.", 2600);
    await riderTaps(api.rq, rider, "Delivered");
    await sleep(2500);
    await riderSendsPhoto(api.rq, rider);
    const photo = page.getByText("See the photo from the door");
    await photo.waitFor({ timeout: 40000 });
    // The card's last line is the photo link; what pays the rider stays below the bar.
    await photo.evaluate((el) => window.scrollBy({ top: el.getBoundingClientRect().bottom - 772, behavior: "smooth" }));
    await sleep(1800);
    await still("delivered");
    await say("He taps Delivered and sends a photo from the door.", 3400);
    await still("delivered-2");
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: "smooth" }));
    await sleep(1500);
    await say("The order's status at the top now reads Completed.", 3200);
    await still("completed");
  });
  await ctx.close();
}
// ---- Chiamaka's page, as she sees it
{
  const { chromium: _c } = await import("./lib-bb.mjs");
  const browser = await _c.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined, args: [`--host-resolver-rules=MAP *.demo.test 127.0.0.1`] });
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, hasTouch: true, isMobile: true, colorScheme: "light", timezoneId: "Africa/Lagos", locale: "en-NG" });
  await ctx.addInitScript(ring);
  const page = await ctx.newPage();
  page.setDefaultTimeout(20000);
  await page.goto(order.status_url);
  const still = stiller(page, "c3d");
  const tap = tapper(page);
  await act(page, "bb3-customer", "Chiamaka Eze · Berrybowl Kitchen, the customer", async () => {
    await sleep(600);
    await say("On Chiamaka's phone, her order page now says it is complete.", 3000);
    await still("complete");
    await say("She taps 5 to rate the delivery. Only Berrybowl Kitchen sees it.", 800);
    await tap(page.getByRole("button", { name: "5", exact: true }).or(page.getByText("5", { exact: true })).first(), { look: 1000 });
    await sleep(2200);
    await still("rated");
  });
  await ctx.close();
  await browser.close();
}
await api.close();
await closeAll();
console.log(build("berrybowl-3-office", [{ act: "bb3-owner" }, { act: "bb3-sam" }, { act: "bb3-rider" }, { act: "bb3-customer" }]));
process.exit(0);
