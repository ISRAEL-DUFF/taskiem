import { execFileSync } from "node:child_process";
import { expect, test, type APIRequestContext, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The cart on the public shop pages (docs/spec/storefront-shopping-plan.md
// P1, decision 0077), in every look: + adds in place and turns into − n +,
// a note says it is in the bag, an item's page adds with its choice, the
// bar and the drawer show the cart, Checkout opens the details with it,
// and the order once sent empties the cart; going back says it was sent.
// The public host answers *.e2e.test on its own port (serve.sh).

const H = { "X-Taskiem-Request": "1" };
const PUBLIC_PORT = process.env.E2E_PUBLIC_PORT ?? "18082";
const DB = process.env.E2E_DB_NAME ?? "taskiem_e2e";
const LOOKS = ["clean", "bold", "editorial", "kitchen", "fashion", "salon", "grocery"] as const;

test.use({
  bypassCSP: true,
  launchOptions: { args: ["--host-resolver-rules=MAP *.e2e.test 127.0.0.1"] },
});

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, `/${DB}$1`), "-v", "ON_ERROR_STOP=1", "-tAqc", text], {
    encoding: "utf8",
  }).trim();
}

async function must(r: Promise<{ status(): number; text(): Promise<string> }>, status: number) {
  const res = await r;
  expect(res.status(), await res.text()).toBe(status);
}

/** A business in the look, with a published shop of three items, the
 * first in two sizes, its order form on. */
async function shop(req: APIRequestContext, look: string): Promise<string> {
  const n = `${Date.now()}${Math.floor(Math.random() * 1e4)}`;
  await must(req.post("/v1/signup", { headers: H, data: { tenant: `Cart ${look} ${n}`, email: `cart-${n}@cart.test`, name: "Ada Owner", password: "correct horse battery", accept_terms: true } }), 201);
  const me = await req.get("/v1/me");
  const tenant = ((await me.json()) as { tenant_id: string }).tenant_id;
  sql(`INSERT INTO tenant_verifications (id, tenant_id, level, method, actor) VALUES (gen_random_uuid(), '${tenant}', 'phone', 'test', 'test'), (gen_random_uuid(), '${tenant}', 'business', 'test', 'test')`);
  const slug = `cart-${n}`;
  const allDay = { days: Array.from({ length: 7 }, () => [{ open: "00:00", close: "23:59" }, { open: "23:59", close: "00:30" }]) };
  await must(req.put("/v1/storefront", { headers: H, data: { slug, draft: { name: "Adunni Bakes", hours: allDay } } }), 200);
  await must(req.put("/v1/settings/brand", { headers: H, data: { theme: look, color: "#0b6e4f", logo: "", cover: "" } }), 200);
  const made = (await (await req.post("/v1/templates/storefront-order/instantiate", { headers: H, data: { params: {}, name: "Orders" } })).json()) as { id: string };
  await must(req.post(`/v1/workflows/${made.id}/versions/1/publish`, { headers: H }), 200);
  await must(req.put("/v1/storefront/actions/order", { headers: H, data: { enabled: true, payment: "after_accept", pickup_address: "14 Allen Avenue, Ikeja", options: { pickup: true, delivery: true, zones: [{ name: "Yaba", fee_kobo: 100000 }] } } }), 200);
  await must(req.post("/v1/storefront/publish", { headers: H }), 200);
  sql(`UPDATE storefronts SET catalogue_synced_at = now() WHERE tenant_id = '${tenant}'`);
  const items = [
    { id: "1", name: "Party pack", price_kobo: 2500000, available: true, category: "Small chops", options: [{ name: "Size", choices: [{ name: "Regular", price_kobo: 0 }, { name: "Large", price_kobo: 500000 }] }] },
    { id: "2", name: "Puff-puff", price_kobo: 350000, available: true, category: "Small chops" },
    { id: "3", name: "Meat pie", price_kobo: 480000, available: true, category: "Pastries" },
    { id: "4", name: "Chin chin", price_kobo: 300000, available: false, category: "Pastries" },
  ];
  const rows = items.map((it, i) => `('${it.id}', ${i}, '${JSON.stringify(it)}')`).join(", ");
  sql(
    `INSERT INTO storefront_catalogue (storefront_id, row_id, tenant_id, position, item, table_name) SELECT s.id, x.row_id, s.tenant_id, x.position, x.item::jsonb, '' FROM storefronts s, (VALUES ${rows}) AS x(row_id, position, item) WHERE s.tenant_id = '${tenant}'`,
  );
  sql(`UPDATE storefront_snapshots SET model = jsonb_set(model, '{has_catalogue}', 'true') WHERE tenant_id = '${tenant}'`);
  return `http://${slug}.e2e.test:${PUBLIC_PORT}`;
}

async function a11y(page: Page, where: string) {
  const vs = await axe(page);
  expect(vs, describe(where, vs)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(page.viewportSize()?.width ?? 0);
}

for (const look of LOOKS) {
  test(`the cart in the ${look} look`, async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width: 390, height: 844 });
    const site = await shop(page.request, look);
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(String(e)));

    // + adds in place: the page stays, a note says so, the card counts.
    await page.goto(site + "/");
    await page.getByRole("button", { name: /^Add( to bag)? Puff-puff$/ }).click();
    await expect(page).toHaveURL(site + "/");
    await expect(page.getByRole("status").filter({ hasText: "Puff-puff is in your" })).toBeVisible();
    await page.getByRole("button", { name: "One more Puff-puff" }).click();
    await expect(page.locator("form[data-cart] .cart-step b")).toHaveText("2");

    // An item's page adds with its choice, and stays; its button's sum
    // follows the quantity going back to 1.
    // The grid (P4): an item with choices says Choose rather than +.
    await expect(page.getByRole("link", { name: "Choose Party pack" })).toBeVisible();
    await page.goto(site + "/i/1");
    // The item page (P4): the Add bar in view on a phone; a choice says
    // what it adds, and the big price follows it.
    await expect(page.locator(".pdp-buy")).toBeInViewport();
    await expect(page.locator("label", { hasText: "Large" })).toContainText("+₦5,000");
    await page.locator("label", { hasText: "Large" }).click();
    await expect(page.locator(".pdp-price")).toHaveText("₦30,000");
    await page.locator("form[data-cart] [type=submit]").click();
    await expect(page).toHaveURL(site + "/i/1");
    await expect(page.locator("[data-run-total]")).toHaveText("· ₦30,000");
    // The bag's links carry the cart: opened in a new tab, it is all there.
    expect(await page.locator("a[data-bag-link]").first().getAttribute("href")).toMatch(/step=bag.*q\.2=2/);
    await page.getByRole("button", { name: /^View / }).click();
    const drawer = page.getByRole("dialog");
    await expect(drawer).toBeVisible();
    await expect(drawer.getByText("Large", { exact: true })).toBeVisible();
    await a11y(page, `${look}: the drawer`);
    await page.keyboard.press("Escape");
    await expect(drawer).toBeHidden();

    // The bar says the cart and opens it; Checkout opens the details.
    await page.goto(site + "/");
    await expect(page.locator("a.sticky")).toContainText("3 items");
    await page.locator("a.sticky").click();
    await expect(drawer).toBeVisible();
    await a11y(page, `${look}: the page with the drawer open`);
    await drawer.getByRole("link", { name: "Checkout" }).click();
    await expect(page).toHaveURL(/step=details/);
    expect(new URL(page.url()).searchParams.get("q.2")).toBe("2");
    expect(new URL(page.url()).searchParams.get("o.1.0")).toBe("1");
    // Checkout (P3): the summary first; Pickup or Delivery chosen first,
    // then only the fields it needs; the area's fee added to the total.
    const address = page.locator("textarea[name=address]");
    await expect(address).toBeHidden();
    await page.locator("input[name=fulfilment][value=delivery]").evaluate((r: HTMLInputElement) => r.click());
    await expect(address).toBeVisible();
    await expect(page.locator(".pickup-at")).toBeHidden();
    await page.locator("select[name=zone]").selectOption("Yaba");
    await expect(page.locator(".co-send [data-total]")).toHaveText("Total: ₦38,000 with ₦1,000 delivery");
    await page.locator("input[name=fulfilment][value=pickup]").evaluate((r: HTMLInputElement) => r.click());
    await expect(address).toBeHidden();
    await expect(page.locator(".co-send [data-total]")).toHaveText("Total: ₦37,000");
    // One place: where it is collected, said with Pickup only.
    await expect(page.locator(".pickup-at")).toHaveText("Pick up from Adunni Bakes, 14 Allen Avenue, Ikeja");
    if (process.env.PICKUP_SHOTS) await page.screenshot({ path: `${process.env.PICKUP_SHOTS}/shop-${look}.png`, fullPage: true });
    await page.locator("input[name=name]").fill("Bola Ade");
    await page.locator("input[name=phone]").fill("0803 555 1234");
    // Sent at once (autofill, one tap): it waits a moment and goes, not
    // refused as too fast (C8).
    await page.locator(".co-send [type=submit]").click();
    await expect(page).toHaveURL(/\/o\//, { timeout: 10_000 });
    // The order's page (P5): the way back to the shop. (Still being sent
    // here, it refreshes itself, which axe counts against it; the receipt
    // is checked in engine/publicweb.)
    await expect(page.locator(".rcpt-back a")).toBeVisible();

    // Sent: the cart is empty, and going back says it was sent.
    const cart = await page.evaluate(() => JSON.parse(localStorage.getItem("taskiem-cart") ?? "{}") as { o: Record<string, unknown> });
    expect(cart.o["/a/order"]).toBeUndefined();
    await page.goBack();
    await expect(page.locator(".cart-sent:visible")).toHaveCount(1);
    // The bag page of the same lines (Back to it, after sending): they are
    // not put back in the cart (second review: they were, and sent again).
    await page.goto(page.url().replace("step=details", "step=bag"));
    await expect(page.locator("[data-cart-sync]")).toHaveCount(1);
    expect(
      await page.evaluate(() => (JSON.parse(localStorage.getItem("taskiem-cart") ?? "{}") as { o: Record<string, unknown> }).o["/a/order"]),
    ).toBeUndefined();
    await page.goto(site + "/");
    await expect(page.locator("a.sticky [data-bag-show]").first()).toBeHidden();
    // Adding again is a new order: the sent one no longer holds Send back.
    await page.getByRole("button", { name: /^Add( to bag)? Puff-puff$/ }).click();
    expect(await page.evaluate(() => (JSON.parse(localStorage.getItem("taskiem-cart") ?? "{}") as { s: Record<string, unknown> }).s["/a/order"])).toBeUndefined();
    await page.getByRole("button", { name: "One fewer Puff-puff" }).click();

    // An item that cannot be ordered offers others (P4), and back to the
    // shop by a link comes back where the buyer was.
    await page.goto(site + "/i/4");
    await expect(page.getByRole("heading", { name: "You might like" })).toBeVisible();
    await expect(page.locator(".pdp-others a").first()).toHaveAttribute("href", "/i/3");
    await page.goto(site + "/");
    await page.evaluate(() => window.scrollTo(0, 400));
    await page.locator('a.item-open[href="/i/3"]').click();
    await expect(page).toHaveURL(site + "/i/3");
    await page.locator('a[href="/"]').first().click();
    await expect(page).toHaveURL(site + "/");
    await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(200);

    // The one-page form (C3): a paid choice counts in the total.
    await page.goto(site + "/a/order");
    await page.getByRole("button", { name: "One more Party pack" }).click();
    await page.locator("select.opt").selectOption({ label: "Large (+₦5,000)" });
    await expect(page.locator("[data-total]:visible").first()).toHaveText("Total: ₦30,000");
    await page.goto(site + "/");

    // A wide screen (plan P2): the cart in the header, no bar; nothing
    // wider than the page at a tablet's or a desktop's width.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.getByRole("button", { name: /^Add( to bag)? Meat pie$/ }).click();
    await expect(page.locator(".sticky-nav")).toBeHidden();
    await expect(page.locator("[data-bag-n]:visible").first()).toHaveText("1");
    await a11y(page, `${look}: the page at 1440 px`);
    for (const width of [768, 1024, 1440]) {
      await page.setViewportSize({ width, height: 900 });
      for (const path of ["/", "/i/1", "/a/order?step=details&q.3=1"]) {
        await page.goto(site + path);
        expect(await page.evaluate(() => document.documentElement.scrollWidth), `${look} ${path} at ${width}`).toBeLessThanOrEqual(width);
      }
    }
    expect(errors).toEqual([]);
  });
}

test("the word of the link that brought them goes with them to Checkout", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const site = await shop(page.request, "clean");
  // An advert's link to the home page: an item is looked at, then ordered.
  await page.goto(site + "/?src=ig-ad1");
  await page.locator('a.item-open[href="/i/2"]').click();
  await expect(page).toHaveURL(site + "/i/2");
  await page.goto(site + "/");
  await page.getByRole("button", { name: /^Add( to bag)? Puff-puff$/ }).click();
  await page.locator("a.sticky").click();
  await page.getByRole("dialog").getByRole("link", { name: "Checkout" }).click();
  await expect(page).toHaveURL(/[?&]src=ig-ad1(&|$)/);
  await expect(page.locator('input[name="src"]').first()).toHaveValue("ig-ad1");
});
