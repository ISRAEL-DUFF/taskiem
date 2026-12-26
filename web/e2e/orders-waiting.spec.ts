import { createHmac } from "node:crypto";
import { createServer, type Server } from "node:http";
import { expect, test, type APIRequestContext, type APIResponse, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Waiting for the customer on the web's Orders page (docs/spec/
// mobile-app-look.md, "New order"), on the real server: orders sent to
// customers to confirm, from the app or anywhere, show above the list as
// they do in the app. Two customers write on the business's own WhatsApp
// number; an order is put together and sent to each through the API; one
// is changed after it went, and sent again from the page; a row opens the
// customer's chat at the order; an order the customer answers otherwise
// goes back to staff and leaves. Messages go to a fake Graph API on the
// port whatsapp.spec.ts uses, so this file runs one test at a time and
// apart from it. Set ORDERS_WAITING_SHOTS to a folder to keep screenshots.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const H = { "X-Taskiem-Request": "1" };
const graphPort = 12626;
const shop = { pnid: "222000444999", waba: "333000444999", token: "EAAwait" };
const shots = process.env.ORDERS_WAITING_SHOTS;
let graph: Server;

test.beforeAll(async () => {
  graph = createServer((req, res) => {
    let body = "";
    req.on("data", (c: Buffer) => (body += c.toString("utf8")));
    req.on("end", () => {
      const url = new URL(req.url ?? "/", "http://graph");
      res.writeHead(200, { "Content-Type": "application/json" });
      if (req.method === "POST" && url.pathname.endsWith("/messages")) {
        const m = JSON.parse(body) as { to: string };
        res.end(JSON.stringify({ messaging_product: "whatsapp", contacts: [{ input: m.to, wa_id: m.to.replace(/^\+/, "") }], messages: [{ id: `wamid.wait${Date.now()}` }] }));
        return;
      }
      if (req.method === "GET" && url.pathname === `/v25.0/${shop.pnid}`) {
        res.end(JSON.stringify({ display_phone_number: "+234 800 000 0044", verified_name: "Iya Basira Kitchen", id: shop.pnid }));
        return;
      }
      if (url.pathname.endsWith("/message_templates")) {
        res.end(JSON.stringify({ data: [], paging: { cursors: { before: "a", after: "b" } } }));
        return;
      }
      res.end("{}");
    });
  });
  await new Promise<void>((resolve) => graph.listen(graphPort, "127.0.0.1", resolve));
});

test.afterAll(() => new Promise<void>((resolve) => graph.close(() => resolve())));

let seq = 0;
/** A customer's message on the business's number, as WhatsApp delivers it. */
async function say(req: APIRequestContext, from: string, name: string, text: string) {
  const body = JSON.stringify({
    object: "whatsapp_business_account",
    entry: [{ id: shop.waba, changes: [{ field: "messages", value: {
      messaging_product: "whatsapp",
      metadata: { display_phone_number: "2348000000044", phone_number_id: shop.pnid },
      contacts: [{ profile: { name }, wa_id: from }],
      messages: [{ from, id: `wamid.waitc${Date.now()}${++seq}`, timestamp: String(Math.floor(Date.now() / 1000)), type: "text", text: { body: text } }],
    } }] }],
  });
  const sig = "sha256=" + createHmac("sha256", "e2e-app-secret").update(body).digest("hex");
  const r = await req.post("/channels/whatsapp", { headers: { "Content-Type": "application/json", "X-Hub-Signature-256": sig }, data: body });
  expect(r.status()).toBe(200);
}

type Draft = { id: string; version: number; status: string; changed_since_sent?: boolean };

async function must<T>(r: Promise<APIResponse>, status: number): Promise<T> {
  const res = await r;
  expect(res.status(), await res.text()).toBe(status);
  return (await res.json()) as T;
}

/** An order of a one-off line, picked up, sent to the customer to confirm. */
async function sentOrder(req: APIRequestContext, chat: string, what: string, kobo: number): Promise<Draft> {
  let d = await must<Draft>(req.post(`/v1/customer-chats/${chat}/orders`, { headers: H }), 201);
  d = await must<Draft>(req.put(`/v1/order-drafts/${d.id}`, { headers: H, data: { version: d.version, op: "own", name: what, price_kobo: kobo, quantity: 2 } }), 200);
  d = await must<Draft>(req.put(`/v1/order-drafts/${d.id}`, { headers: H, data: { version: d.version, op: "details", fulfilment: "pickup" } }), 200);
  d = await must<Draft>(req.post(`/v1/order-drafts/${d.id}/ask`, { headers: H, data: { version: d.version } }), 200);
  expect(d.status).toBe("asked");
  return d;
}

async function check(page: Page, where: string, width: number) {
  const found: string[] = [];
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.waitForTimeout(150);
    const vs = await axe(page);
    if (vs.length) found.push(describe(`${where} (${scheme}, ${width}px)`, vs));
    if (shots) await page.getByTestId("waiting").screenshot({ path: `${shots}/waiting-${width}-${scheme}.png` });
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  expect(found, found.join("\n\n")).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(width);
}

test("orders sent to customers wait on the Orders page, are sent again, and open the chat", async ({ page }) => {
  test.setTimeout(120_000);
  await page.addInitScript(() => {
    try {
      localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
  const tag = String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
  const req = page.request;
  await must(req.post("/v1/signup", { headers: H, data: { tenant: `Iya Basira ${tag}`, email: `${tag}@iyabasira.test`, name: "Basira Lawal", password: "correct horse battery" } }), 201);
  await must(req.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } }), 200);
  await must(req.put("/v1/whatsapp/number", { headers: H, data: { phone_number_id: shop.pnid, waba_id: shop.waba, access_token: shop.token, own_app: false } }), 200);

  // Nothing sent yet: no section.
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/storefront/orders");
  await expect(page.getByRole("heading", { level: 1, name: "Orders" })).toBeVisible();
  await expect(page.getByTestId("waiting")).toHaveCount(0);

  const ngozi = "2348035550101";
  const emeka = "2348035550202";
  await say(req, ngozi, "Ngozi Eze", "Good morning, I want to order");
  await say(req, emeka, "Emeka Obi", "Hello, are you open today?");
  type Chats = { chats: { id: string; name: string }[] };
  let chats: Chats["chats"] = [];
  await expect
    .poll(async () => {
      chats = (await must<Chats>(req.get("/v1/customer-chats", { headers: H }), 200)).chats;
      return chats.length;
    })
    .toBe(2);
  const chatOf = (name: string) => chats.find((c) => c.name === name)?.id ?? "";
  const plain = await sentOrder(req, chatOf("Ngozi Eze"), "Jollof rice tray", 1_200_000);
  let changed = await sentOrder(req, chatOf("Emeka Obi"), "Small chops pack", 450_000);

  // Both wait, newest sent first, each with its count, when, total and words.
  await page.goto("/storefront/orders");
  const waiting = page.getByTestId("waiting");
  await expect(waiting.getByRole("heading", { name: "Waiting for the customer" })).toBeVisible();
  const rows = waiting.getByTestId("waiting-order");
  await expect(rows).toHaveCount(2);
  const ngoziRow = rows.filter({ hasText: "Ngozi Eze" });
  const emekaRow = rows.filter({ hasText: "Emeka Obi" });
  await expect(ngoziRow).toContainText("1 item · sent today,");
  await expect(ngoziRow).toContainText("₦24,000");
  await expect(ngoziRow.getByTestId("waiting-state")).toHaveText("Waiting");
  await expect(emekaRow.getByTestId("waiting-state")).toHaveText("Waiting");
  await expect(waiting.getByRole("button", { name: /Send again/ })).toHaveCount(0);

  // Changed after it went: says so, with Send again.
  changed = await must<Draft>(req.put(`/v1/order-drafts/${changed.id}`, { headers: H, data: { version: changed.version, op: "quantity", line: 0, quantity: 3 } }), 200);
  expect(changed.changed_since_sent).toBe(true);
  await page.getByRole("button", { name: "Refresh" }).click();
  await expect(emekaRow).toHaveAttribute("data-state", "changed");
  await expect(emekaRow.getByTestId("waiting-state")).toHaveText("Changed since you sent it");
  await expect(emekaRow).toContainText("₦13,500");
  await expect(ngoziRow).toHaveAttribute("data-state", "waiting");
  await check(page, "Waiting for the customer", 1280);
  await page.setViewportSize({ width: 360, height: 800 });
  await check(page, "Waiting for the customer", 360);

  // Send again: asked first, saying what goes; then the draft's ask on
  // the version shown, and it waits as it is now.
  const again = emekaRow.getByRole("button", { name: "Send again to Emeka Obi" });
  await again.click();
  const sheet = page.getByRole("dialog", { name: "Send the order to Emeka Obi again?" });
  await expect(sheet).toContainText("They get it as it is now: 1 item, ₦13,500 in all. Their yes confirms it.");
  const asked = page.waitForRequest((r) => r.method() === "POST" && r.url().endsWith(`/v1/order-drafts/${changed.id}/ask`));
  await sheet.getByRole("button", { name: "Send again" }).click();
  expect((await asked).postDataJSON()).toEqual({ version: changed.version });
  await expect(emekaRow).toHaveAttribute("data-state", "waiting");
  await expect(emekaRow.getByTestId("waiting-state")).toHaveText("Waiting");
  await expect(emekaRow.getByRole("button", { name: /Send again/ })).toHaveCount(0);

  // A row opens that customer's chat, at the order's card.
  await page.setViewportSize({ width: 1280, height: 900 });
  await ngoziRow.getByRole("link").click();
  await expect(page).toHaveURL(new RegExp(`/chat\\?with=c-${chatOf("Ngozi Eze")}$`));
  const pane = page.getByTestId("customer-pane");
  await expect(pane.getByTestId("customer-order")).toContainText("Jollof rice tray");

  // Their answer other than yes hands it back to staff: it leaves.
  await say(req, ngozi, "Ngozi Eze", "Can you make it three trays?");
  await expect
    .poll(async () => (await must<{ orders: Draft[] }>(req.get("/v1/order-drafts?status=asked", { headers: H }), 200)).orders.map((o) => o.id))
    .toEqual([changed.id]);
  await page.goto("/storefront/orders");
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("Emeka Obi");
  expect(plain.id).not.toBe(changed.id);
});
