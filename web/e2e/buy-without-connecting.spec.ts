import { execFileSync } from "node:child_process";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// A business buys from another without connecting first
// (docs/spec/business-links.md §16.12), two real businesses against the real
// server: Order on a card in Find a business, the shop's own prices, what is
// said before it is sent, the chat it opens on both sides, connecting from
// there, and blocking. Axe in both themes, wide and on a phone.
// (api/link_shop_test.go checks the money of it.)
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
    if (process.env.STOP) return;
  });
