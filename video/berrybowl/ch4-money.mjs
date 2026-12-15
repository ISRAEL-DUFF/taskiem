// Chapter 4: the money. Bisi, on the web, sees Chiamaka's order waiting for her
// payment; her transfer to the one-time number arrives; the order shows Money
// matched; the receipt (RCT-...) is in her Taskiem chat.
// Wants ch1-order.mjs's order (out/berrybowl/order.json), unpaid.
//   node video/berrybowl/ch4-money.mjs
import { act, build, say } from "../howto/howto.mjs";
import { getState, putState, staff, closeAll, stiller, tapper, sleep } from "./lib-bb.mjs";
import { transferArrives } from "./pay.mjs";

const order = getState();
if (!order.reference) throw new Error("run ch1-order.mjs first");
const { ctx, page } = await staff("berry");
const still = stiller(page, "c4");
const tap = tapper(page);
let receipt = "";
await act(page, "bb4-money", "Bisi Adeyemi · Berrybowl Kitchen, the owner", async () => {
  await sleep(500);
  await say("Bisi taps Orders. Chiamaka's order waits for her payment.", 800);
  await tap(page.getByRole("link", { name: "Orders", exact: true }).last(), { look: 700 });
  await page.getByText(order.reference).first().waitFor();
  await page.getByText("Waiting for payment").first().waitFor();
  await sleep(1800);
  await still("waiting");
  await say(`Chiamaka sends ${order.total} to her one-time account number.`, 2600);
  await transferArrives({ account_number: order.account_number, amount_kobo: order.amount_kobo });
  await say("Taskiem matches the transfer to her order by itself.", 0);
  // The list refreshes itself; Refresh is there too.
  const row = page.locator("li, tr, a").filter({ hasText: order.reference }).first();
  for (let i = 0; i < 20; i++) {
    await sleep(1500);
    if ((await page.getByText("Waiting for payment").count()) === 0) break;
    if (i % 2 === 1) await page.getByRole("button", { name: "Refresh" }).tap();
  }
  await sleep(800);
  await still("paid-in-list");
  await say("The order now reads New and paid. Bisi opens it.", 1200);
  await tap(page.getByText(order.reference).first(), { look: 800 });
  await page.getByRole("heading", { name: `Order ${order.reference}` }).waitFor();
  await sleep(1800);
  await still("order");
  const money = page.getByRole("heading", { name: "Money matched" });
  await money.scrollIntoViewIfNeeded();
  await say(`Money matched: ${order.total}, paid into the account number given for this order.`, 3200);
  await still("money-matched");
  await sleep(1000);
  await say("Taskiem also tells Bisi in her own Taskiem chat.", 600);
  await tap(page.getByRole("link", { name: "Chat", exact: true }).last(), { look: 800 });
  const chat = page.getByText(/Your own conversation with Taskiem/).first();
  await chat.waitFor();
  await sleep(1200);
  await tap(chat, { look: 600 });
  const line = page.getByText(/Received ₦12,500 from Chiamaka Eze · RCT-/).first();
  await line.waitFor({ timeout: 30000 });
  receipt = (await line.innerText()).match(/RCT-[\w-]+/)[0];
  await sleep(1200);
  await say(`The receipt ${receipt} arrives: Received ${order.total} from Chiamaka Eze.`, 4000);
  await still("receipt");
});
putState({ receipt, paid_at: new Date().toISOString() });
await ctx.close();
await closeAll();
console.log(build("berrybowl-4-money", [{ act: "bb4-money" }]));
process.exit(0);
