import { execFileSync } from "node:child_process";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// A business buys from another without connecting first
// (docs/spec/business-links.md §16.12), two real businesses against the real
// server: Order on a card in Find a business, the shop's own prices, what is
// said before it is sent, the chat it opens on both sides, connecting from
// there, and blocking. Axe in both themes, wide and on a phone.
// (api/link_shop_test.go checks the money of it: this server has no tables,
// so the seller's own price of a line is not read here.)
test.use({ bypassCSP: true });
test.setTimeout(150_000);

const SHOTS = process.env.SHOTS;
const DB = process.env.E2E_DB_NAME ?? "taskiem_e2e";
const H = { "X-Taskiem-Request": "1" };
const uid = () => Math.random().toString(36).slice(2, 10);
const letters = () => uid().replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, `/${DB}$1`), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

async function look(page: Page, name: string, width: number) {
  for (const s of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, s);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${name} (${s}, ${width}px)`, vs)).toEqual([]);
    if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}-${width}-${s}.png` });
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), name).toBeLessThanOrEqual(width);
}

async function business(browser: Browser, name: string, width: number) {
  const page = await (
    await browser.newContext({ viewport: { width, height: width < 500 ? 844 : 900 }, deviceScaleFactor: 2, reducedMotion: "reduce", serviceWorkers: "block", bypassCSP: true })
  ).newPage();
  const r = await page.request.post("/v1/signup", { headers: H, data: { tenant: name, email: `${letters()}-${uid()}@meet.test`, name: "Ada Owner", password: "correct horse battery" } });
  expect(r.status(), await r.text()).toBe(201);
  const id = (await (await page.request.get("/v1/me", { headers: H })).json()).tenant_id as string;
  return { page, id, name };
}

/** A seller with a published shop of one product, found in Find a business. */
async function meet(browser: Browser, width: number) {
  const stamp = letters();
  const seller = await business(browser, `Dangote Depot ${stamp}`, width);
  const buyer = await business(browser, `Rivers Foods ${stamp}`, width);
  const ok = async (r: { ok(): boolean; text(): Promise<string> }) => expect(r.ok(), await r.text()).toBeTruthy();
  await ok(await seller.page.request.put("/v1/link-settings", { headers: H, data: { findable: true } }));
  sql(
    `INSERT INTO tenant_verifications (id, tenant_id, level, method, actor) VALUES (gen_random_uuid(), '${seller.id}', 'phone', 'test', 'test'), (gen_random_uuid(), '${seller.id}', 'business', 'test', 'test')`,
  );
  await ok(await seller.page.request.put("/v1/storefront", { headers: H, data: { slug: `depot-${stamp}`, draft: { name: seller.name } } }));
  await ok(await seller.page.request.post("/v1/storefront/publish", { headers: H }));
  sql(`UPDATE storefronts SET status = 'published' WHERE tenant_id = '${seller.id}'`);
  sql(
    `INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) SELECT id, '', 'tissue', tenant_id, 0, ` +
      `'{"id":"tissue","name":"Rose Plus Tissue","unit":"pack","price_kobo":280000,"available":true,"description":"Soft, 10 rolls."}'::jsonb FROM storefronts WHERE tenant_id = '${seller.id}'`,
  );
  // A buyer that keeps its stock (this test server has no store for the
  // tables stock is started in); the order itself is the server's.
  await buyer.page.route("**/v1/stock", (r) => r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ keeps_stock: true, catalogue: "products", items: [] }) }));
  return { seller, buyer };
}

for (const width of [1280, 390])
  test(`a business orders without connecting, then they connect (${width})`, async ({ browser }) => {
    const { seller, buyer } = await meet(browser, width);
    const p = buyer.page;
    await p.goto("/chat");
    await p.getByTestId("new-chat").click();
    const ex = p.getByTestId("explore");
    await ex.getByTestId("explore-search").fill(seller.name);
    const card = ex.getByTestId("explore-card").filter({ hasText: seller.name });
    const order = card.getByRole("button", { name: `Order from ${seller.name}` });
    await expect(order).toBeVisible();

    // Connect is there still, under it, asked first; taken back, Order stays.
    await card.getByRole("button", { name: /^Connect/ }).click();
    const ask = p.getByRole("dialog", { name: `Connect with ${seller.name}?` });
    await expect(ask).toBeVisible();
    await look(p, "ask", width);
    await ask.getByRole("button", { name: "Ask to connect" }).click();
    await expect(card).toContainText("You asked to connect. You can order while you wait.");
    await expect(order).toBeVisible();
    await look(p, "find", width);
    await card.getByRole("button", { name: /^Withdraw/ }).click();
    await expect(card.getByRole("button", { name: /^Connect/ })).toBeVisible();

    // The shop: its own prices, no offer and no quote.
    await order.click();
    const shop = p.getByRole("dialog", { name: new RegExp(seller.name) }).last();
    await expect(shop).toContainText("Shop prices");
    await expect(shop).toContainText("Connect for special prices");
    await expect(shop).toContainText("Rose Plus Tissue");
    await look(p, "shop", width);
    await shop.getByRole("button", { name: /Add/ }).first().click();
    await look(p, "added", width);

    // The review: paid once they accept, and what they will see of us.
    await shop.getByTestId("shop-bag-bar").click();
    await shop.getByRole("button", { name: /Review|Place|Check out|Next/ }).last().click();
    const review = p.getByRole("dialog", { name: "Review your order" });
    await expect(review.getByTestId("order-shares")).toHaveText(`${seller.name} sees your business’s name and this order. A chat with them opens.`);
    await expect(review).toContainText("You pay once they accept");
    await expect(review.getByRole("button", { name: "Make an offer" })).toHaveCount(0);
    await expect(review.getByRole("button", { name: "Ask for a quote" })).toHaveCount(0);
    await review.getByTestId("order-shares").scrollIntoViewIfNeeded();
    await look(p, "review", width);
    await review.getByRole("button", { name: "Place order" }).click();

    // Its chat opens, with their first slip, and the tools a connection has
    // are not offered.
    await expect(p).toHaveURL(/\/chat\?with=/);
    const mine = p.getByTestId("meet-buying");
    await expect(mine).toContainText("You are not connected yet");
    await expect(p.getByTestId("chat-pane").locator(".chat-head")).toContainText("Not connected");
    await look(p, "buyers-chat", width);

    // The seller's: who they are, at the start; Not connected in the list.
    const s = seller.page;
    await s.goto("/chat");
    const row = s.getByRole("link", { name: new RegExp(buyer.name) }).or(s.getByRole("button", { name: new RegExp(buyer.name) })).first();
    await expect(row).toBeVisible();
    await look(s, "sellers-list", width);
    await row.click();
    const first = s.getByTestId("meet-first");
    await expect(first).toContainText("First order from them");
    await expect(first).toContainText(/On Taskiem since \w+ \d{4}/);
    await look(s, "sellers-chat", width);

    // We ask; they are asked in the chat; Not now is not told; asked again
    // by them, we accept, and are connected.
    await mine.getByRole("button", { name: /^Connect/ }).click();
    await p.getByRole("dialog").getByRole("button", { name: "Ask to connect" }).click();
    await expect(p.getByTestId("meet-asked")).toContainText("Waiting for their answer. Orders carry on as they are");
    await expect(mine).toHaveCount(0);
    const asks = s.getByTestId("meet-asks");
    await expect(asks).toContainText("Then you can give them special prices and let them pay later", { timeout: 20_000 });
    await expect(asks.getByRole("button", { name: /^Accept/ })).toBeInViewport({ ratio: 1 });
    await look(p, "asked", width);
    await look(s, "asks", width);
    await asks.getByRole("button", { name: /^Accept/ }).click();
    await expect(s.getByTestId("chat-pane")).toContainText(`You are connected with ${buyer.name}`);
    await expect(asks).toHaveCount(0);
    await expect(p.getByTestId("chat-pane")).toContainText(`You are connected with ${seller.name}`, { timeout: 20_000 });
    await expect(p.getByTestId("meet-asked")).toHaveCount(0);
    await expect(p.getByTestId("chat-pane").locator(".chat-head")).not.toContainText("Not connected");
    await look(s, "connected", width);
  });

for (const width of [1280, 390])
  test(`the seller blocks a business it does not know (${width})`, async ({ browser }) => {
    const { seller, buyer } = await meet(browser, width);
    const p = buyer.page, s = seller.page;
    const shop = await (await p.request.post(`/v1/explore/${seller.id}/shop`, { headers: H })).json();
    expect(shop.connected).toBe(false);
    const send = async () => {
      const drafted = await p.request.post(`/v1/supplier-prices/${shop.link}/order`, {
        headers: { ...H, "Idempotency-Key": uid() },
        data: { lines: [{ seller_item_id: "tissue", quantity: 20, treatment: "record" }] },
      });
      expect(drafted.status(), await drafted.text()).toBe(201);
      const id = (await drafted.json()).purchase.id as string;
      const sent = await p.request.post(`/v1/stock/purchases/${id}/send`, { headers: { ...H, "Idempotency-Key": uid() } });
      expect(sent.ok(), await sent.text()).toBe(true);
      return (await sent.json()).purchase.reference as string;
    };
    expect((await p.request.post("/v1/stock/suppliers", { headers: H, data: { name: seller.name, link_id: shop.link } })).status()).toBe(201);
    const ref = await send();

    // The order's page: who it is, with Connect and Block, in the place of
    // how they may pay.
    await expect.poll(async () => (await (await s.request.get("/v1/trade-orders", { headers: H })).json()).orders?.length).toBe(1);
    const order = (await (await s.request.get("/v1/trade-orders", { headers: H })).json()).orders[0].id as string;
    // Priced from the seller's own table, which this server cannot read: put
    // here as api/link_shop_test.go finds it.
    sql(
      `UPDATE link_orders SET lines = jsonb_set(jsonb_set(lines, '{0,price_kobo}', '280000'), '{0,priced_by}', '"catalogue"') WHERE order_id = '${order}'; ` +
        `UPDATE storefront_orders SET total_kobo = 5600000 WHERE id = '${order}'`,
    );
    await s.goto(`/trade-orders/${order}`);
    await expect(s.getByRole("main")).toContainText("₦56,000");
    const card = s.getByTestId("order-first");
    await expect(card).toContainText(`First order from ${buyer.name}`);
    await expect(card).toContainText("Blocked, they can’t order from you or message you, and they are not told.");
    await expect(s.getByTestId("buyer-terms")).toHaveCount(0);
    await expect(s.getByRole("link", { name: "Their statement" })).toHaveCount(0);
    await card.scrollIntoViewIfNeeded();
    await look(s, "order", width);

    // Contact info says the same, and the block says what becomes of the order.
    await s.goto(`/chat?with=${shop.link}`);
    await s.getByTestId("chat-pane").getByRole("button", { name: new RegExp(buyer.name) }).first().click();
    const info = s.getByTestId("chat-info");
    await expect(info).toContainText("Not connected · first ordered today");
    await look(s, "info", width);
    await info.getByTestId("info-block").click();
    const sure = s.getByRole("dialog", { name: `Block ${buyer.name}?` });
    await expect(sure).toContainText(`They can’t order from you or message you, and they are not told. Order ${ref} is declined.`);
    await look(s, "block", width);
    await sure.getByRole("button", { name: "Block" }).click();
    await expect(s.getByTestId("chat-pane").getByText(buyer.name)).toHaveCount(0);

    // To the buyer they are only closed.
    await p.goto(`/chat?with=${shop.link}`);
    await expect(p.getByTestId("chat-pane")).toContainText("They are not taking orders right now", { timeout: 20_000 });
    await expect(p.getByTestId("chat-pane")).not.toContainText(/block/i);
    await look(p, "closed", width);
    expect((await p.request.post(`/v1/explore/${seller.id}/shop`, { headers: H })).status()).toBe(409);
  });
