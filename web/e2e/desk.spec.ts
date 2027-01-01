import { execFileSync } from "node:child_process";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// The order desk (docs/ecommerce.md, e-commerce E0): an owner turns
// E-commerce on, puts the shop's order form on the desk and adds a sales
// person; a buyer orders from a link with a source word; the sales person,
// whose session is the desk and nothing else, opens the order, sees the
// buyer and says Confirmed. Every screen passes axe in both themes and fits
// 390 and 360 px.

const H = { "X-Taskiem-Request": "1" };
const PASSWORD = "correct horse battery";
const PUBLIC_PORT = process.env.E2E_PUBLIC_PORT ?? "18082";
const DB = process.env.E2E_DB_NAME ?? "taskiem_e2e";

test.use({
  bypassCSP: true,
  viewport: { width: 390, height: 900 },
  launchOptions: { args: ["--host-resolver-rules=MAP *.e2e.test 127.0.0.1"] },
});

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, `/${DB}$1`), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

async function check(page: Page, where: string) {
  // The notice after an action (toast.tsx) sits over the foot of a phone's
  // screen for a few seconds, over whatever is there (a dialog's last
  // field): let it go first, as the accessibility run's own toast test does.
  const dismiss = page.locator(".toasts").getByRole("button", { name: "Dismiss" });
  for (let i = 0; i < 5 && (await dismiss.count()) > 0; i++) await dismiss.first().click({ timeout: 2000 }).catch(() => undefined);
  await expect(page.locator(".toast")).toHaveCount(0, { timeout: 8000 });
  const found: string[] = [];
  for (const scheme of ["dark", "light"] as const)
    for (const width of [360, 390]) {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      const vs = await axe(page);
      if (vs.length > 0) found.push(describe(`${where}, ${scheme}, ${width} px`, vs));
      expect(await page.evaluate(() => document.documentElement.scrollWidth), `${where}, ${scheme}, ${width} px`).toBeLessThanOrEqual(width);
      if (process.env.SCREENSHOT_DIR && width === 390)
        await page.screenshot({ path: `${process.env.SCREENSHOT_DIR}/${where.replace(/[^a-z0-9]+/gi, "-")}-${scheme}.png`, fullPage: true });
    }
  expect(found, found.join("\n")).toEqual([]);
}

test("an owner turns on E-commerce, a sales person confirms an order from the desk", async ({ page, browser }) => {
  // The whole desk, from turning it on to the funnel: about 40 seconds
  // here, more on a busy CI runner, past the default minute.
  test.setTimeout(180_000);
  const n = `${Date.now()}${Math.floor(Math.random() * 1e4)}`;
  const email = `desk-${n}@desk.test`;
  const slug = `desk-${n}`;
  const r = await page.request.post("/v1/signup", { headers: H, data: { tenant: `Desk Shop ${n}`, email, name: "Owner", password: PASSWORD, accept_terms: true } });
  expect(r.status(), await r.text()).toBe(201);
  sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('${email}')`);
  const tenant = ((await (await page.request.get("/v1/me", { headers: H })).json()) as { tenant_id: string }).tenant_id;
  sql(`INSERT INTO tenant_verifications (id, tenant_id, level, method, actor) VALUES (gen_random_uuid(), '${tenant}', 'phone', 'test', 'test'), (gen_random_uuid(), '${tenant}', 'business', 'test', 'test')`);
  expect((await page.request.put("/v1/storefront", { headers: H, data: { slug, draft: { name: "Desk Shop" } } })).ok()).toBeTruthy();
  const made = await page.request.post("/v1/templates/storefront-order/instantiate", { headers: H, data: { params: {}, name: "Orders" } });
  expect(made.status(), await made.text()).toBe(201);
  expect((await page.request.post(`/v1/workflows/${((await made.json()) as { id: string }).id}/versions/1/publish`, { headers: H })).ok()).toBeTruthy();
  const a = await page.request.put("/v1/storefront/actions/order", {
    headers: H,
    data: { enabled: true, payment: "after_accept", options: { delivery: true, pay_on_delivery: true, zones: [{ name: "Lekki", fee_kobo: 150000 }] } },
  });
  expect(a.ok(), await a.text()).toBeTruthy();
  const p = await page.request.post("/v1/storefront/publish", { headers: H });
  expect(p.ok(), await p.text()).toBeTruthy();
  // The product in the page's copy: this test server has no data tables to copy it from.
  const stock = () =>
    sql(
      `INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) SELECT id, '', 'ear', tenant_id, 0, ` +
        `'{"id":"ear","name":"Smart Ear Cleaner","price_kobo":2500000,"available":true}'::jsonb FROM storefronts WHERE tenant_id = '${tenant}' ON CONFLICT DO NOTHING`,
    );
  stock();

  sql(`UPDATE storefronts SET catalogue_synced_at = now() WHERE tenant_id = '${tenant}'`);
  sql(`UPDATE storefront_snapshots SET model = jsonb_set(model, '{has_catalogue}', 'true') WHERE tenant_id = '${tenant}'`);

  // Off until turned on: not in the menu, and the page says so.
  await page.goto("/desk");
  await expect(page.getByText("E-commerce is not turned on for your business.")).toBeVisible();
  await page.goto("/settings/areas");
  await expect(page.getByTestId("area-ecommerce")).toHaveAttribute("data-on", "false");
  await page.getByLabel("E-commerce").click();
  const ask = page.getByRole("dialog", { name: "Turn on E-commerce?" });
  await expect(ask).toContainText("None of your order forms changes");
  await check(page, "Turn on E-commerce");
  await ask.getByRole("button", { name: "Turn on" }).click();
  await expect(page.getByTestId("area-ecommerce")).toHaveAttribute("data-on", "true");
  // The Desk manager role came with it; without one, it is added from here.
  const addRole = page.getByRole("button", { name: "Add a Desk manager role" });
  sql(`DELETE FROM roles WHERE tenant_id = '${tenant}' AND name = 'desk_manager'`);
  await page.reload();
  await expect(addRole).toBeVisible();
  await check(page, "E-commerce on with no Desk manager role");
  await addRole.click();
  await expect(page.getByText("Desk manager role added")).toBeVisible();
  await expect(addRole).toHaveCount(0);

  // The desk: nothing to call yet; the shop's form goes on it.
  await page.goto("/desk");
  await expect(page.getByRole("heading", { level: 1, name: "Desk" })).toBeVisible();
  await expect(page.getByText("No order is waiting for a call.")).toBeVisible();
  await expect(page.getByText("Nobody works the desk yet.")).toBeVisible();
  const form = page.getByTestId("desk-form-home");
  await expect(form).toHaveAttribute("data-on", "false");
  await form.getByRole("button", { name: "Use the order desk" }).click();
  await expect(form).toHaveAttribute("data-on", "true");
  await check(page, "the desk with a form on it");
  // More on the desk (E6): a discount code, a form that takes codes, and
  // orders from another tool by a link and by a file.
  await page.getByRole("button", { name: "Add a code" }).click();
  const addCode = page.getByRole("dialog", { name: "Add a discount code" });
  await addCode.getByLabel("The code").fill("a b");
  await expect(addCode.getByText("A code is 3 to 20 letters and numbers, with no spaces.")).toBeVisible();
  await addCode.getByLabel("The code").fill("save10");
  await addCode.getByLabel("Percent off").fill("10");
  await check(page, "adding a discount code");
  await addCode.getByRole("button", { name: "Add", exact: true }).click();
  const codeRow = page.getByTestId("desk-code");
  await expect(codeRow).toContainText("SAVE10");
  await expect(codeRow).toContainText("10% off · Used 0 times");
  await codeRow.getByRole("button", { name: "Switch off SAVE10" }).click();
  await expect(codeRow).toContainText("Off");
  await codeRow.getByRole("button", { name: "Switch on SAVE10" }).click();
  await expect(codeRow.locator(".badge")).toHaveText("On");
  await form.getByRole("button", { name: /^More on this form/ }).click();
  const moreSheet = page.getByRole("dialog", { name: /^More on / });
  // An extra shows under packages, and this form has none.
  await expect(moreSheet.getByText("This is for a form that sells in packages")).toBeVisible();
  await expect(moreSheet.getByLabel("The extra product")).toHaveCount(0);
  await moreSheet.getByLabel("Ask buyers for a discount code").check();
  await check(page, "more on an order form");
  await moreSheet.getByRole("button", { name: "Save" }).click();
  await expect(form).toContainText("Takes codes");
  await page.getByRole("button", { name: "Add a link for a tool" }).click();
  const addHook = page.getByRole("dialog", { name: "Add a link for a tool" });
  await addHook.getByLabel("Name").fill("My shop");
  await check(page, "adding a link for another tool");
  await addHook.getByRole("button", { name: "Add", exact: true }).click();
  const ready = page.getByRole("dialog", { name: "Your link is ready" });
  await expect(ready.getByTestId("desk-hook-secret")).toHaveText(/^tsk_in_/);
  await expect(ready.getByTestId("desk-hook-url")).toHaveText(/\/v1\/in\/orders\//);
  await check(page, "a new link for another tool");
  await ready.getByRole("button", { name: "I have copied it" }).click();
  await expect(page.getByTestId("desk-hook")).toContainText("WooCommerce · No order yet");
  await page.getByLabel("Bring in a file").setInputFiles({
    name: "orders.csv",
    mimeType: "text/csv",
    buffer: Buffer.from("Name,Phone,Address,Area,Item,Quantity,Price,Ref\nNgozi Eze,0805 111 2222,7 Allen Avenue,Ikeja,Ear cleaner,2,22500,F-1\nBad Row,nope,1 Nowhere,Yaba,Ear cleaner,1,25000,F-2\n"),
  });
  const brought = page.getByTestId("desk-import");
  await expect(brought).toContainText("1 order brought in · 1 could not be read");
  await expect(brought).toContainText("Row 3:");
  await check(page, "a file of orders brought in");

  // Profit: one order and nothing delivered yet; a source with its word, what was spent on it, and
  // what sales people earn.
  await page.goto("/desk/profit");
  await expect(page.getByRole("heading", { level: 1, name: "Profit" })).toBeVisible();
  // The one order so far is the one the file brought in.
  await expect(page.getByTestId("profit-counts")).toContainText("1 order · 0 confirmed · 0 delivered");
  await expect(page.getByTestId("profit-total")).toContainText("Made");
  // From visit to delivered (§10.5): no visit yet (the file's order never
  // visited a form), and from which day visits are counted.
  await expect(page.getByTestId("funnel-counted-from")).toContainText("No visit to your order forms has been counted in these days yet. Visits are counted from");
  await check(page, "profit with nothing delivered yet");
  await page.getByRole("button", { name: "Add a source" }).click();
  const addSource = page.getByRole("dialog", { name: "Add a source" });
  await addSource.getByLabel("Name").fill("Facebook Dec");
  await check(page, "adding a source");
  await addSource.getByRole("button", { name: "Add", exact: true }).click();
  const source = page.getByTestId("profit-source");
  await expect(source).toContainText("Facebook Dec");
  await expect(source).toContainText("Word: facebook-dec");
  await source.getByRole("button", { name: "Enter spending" }).click();
  const spendForm = page.getByRole("dialog", { name: "Spending on Facebook Dec" });
  await spendForm.getByLabel("Amount spent (₦)").fill("abc");
  await expect(spendForm.getByText("Enter an amount in naira.")).toBeVisible();
  await spendForm.getByLabel("Amount spent (₦)").fill("1,500");
  await check(page, "entering spending on a source");
  await spendForm.getByRole("button", { name: "Enter", exact: true }).click();
  await expect(page.getByTestId("profit-spend")).toContainText("Spent ₦1,500 on");
  await expect(page.getByTestId("profit-total")).toContainText("Adverts");
  await expect(page.getByTestId("profit-total")).toContainText("Lost");
  await page.getByRole("button", { name: "Change what they earn" }).click();
  const earn = page.getByRole("dialog", { name: "What sales people earn" });
  await earn.getByLabel("How each sales person earns").selectOption("percent");
  await earn.getByLabel("Percent for each sales person").fill("101");
  await expect(earn.getByText("A percent is 100 at most.")).toBeVisible();
  await expect(earn.getByRole("button", { name: "Save" })).toBeDisabled();
  await earn.getByLabel("Percent for each sales person").fill("5");
  await check(page, "setting what sales people earn");
  await earn.getByRole("button", { name: "Save" }).click();
  await expect(page.getByTestId("profit-rule")).toContainText("All sales people");
  await expect(page.getByTestId("profit-rule")).toContainText("5% of what the buyer paid");
  // With orders (the test server takes none in, so the figures are stood in).
  const figures = (over: object) => ({ orders: 0, confirmed: 0, delivered: 0, sales_kobo: 0, goods_kobo: 0, delivery_kobo: 0, adverts_kobo: 0, commission_kobo: 0, made_kobo: 0, ...over });
  const went = {
    came: { answered: 4, confirmed: 3, delivered: 2, sent_out: 3, refused: 1, failed: 1 },
    rates: { confirmation: 0.75, delivery: 2 / 3, success: 0.5, refusal: 1 / 3 },
  };
  const madeBy = figures({ orders: 4, confirmed: 3, delivered: 2, sales_kobo: 650000, goods_kobo: 400000, delivery_kobo: 200000, commission_kobo: 32500, made_kobo: 17500, ...went });
  const refusedOnly = [{ reason: "refused", count: 1, share: 1 }];
  const deskTimes = { first_call: { minutes: 25, of: 4 }, confirm: { minutes: 40, of: 3 } };
  await page.route("**/v1/desk/profit?days=*", (route) =>
    route.fulfill({
      json: {
        costs: true,
        profit: {
          from: new Date().toISOString(),
          to: new Date().toISOString(),
          total: figures({ ...madeBy, adverts_kobo: 150000, made_kobo: -132500, times: deskTimes, average_kobo: 325000, discount_kobo: 130000, repeat: { buyers: 1, of: 2, share: 0.5 } }),
          products: [
            { key: "1", name: "Smart Ear Cleaner", ...madeBy, units: 4, sales_kobo: 500000, delivery_kobo: 0, commission_kobo: 0, made_kobo: 100000, extra: { took: 1, of: 4, share: 0.25, added_kobo: 100000 } },
          ],
          people: [{ key: "u", name: "Bisi", ...madeBy, times: deskTimes }],
          states: [{ key: "Lekki", name: "Lekki", ...madeBy }],
          agents: [
            { key: "r", name: "Musa Bello", ...madeBy, orders: 0, confirmed: 0, came: { ...went.came, answered: 0 }, rates: { delivery: 2 / 3, refusal: 1 / 3 }, fail_reasons: refusedOnly, times: { delivery: { minutes: 55, of: 2 } } },
          ],
          codes: [{ key: "SAVE10", name: "SAVE10", ...figures({ orders: 2, confirmed: 2, delivered: 1, sales_kobo: 650000 }), discount_kobo: 130000, rates: { delivery: 0.5 } }],
          sources: [
            {
              key: "facebook-dec",
              name: "Facebook Dec",
              marketer: true,
              ...figures({ orders: 3, confirmed: 2, delivered: 1, sales_kobo: 650000, goods_kobo: 200000, delivery_kobo: 100000, adverts_kobo: 150000, commission_kobo: 32500, made_kobo: 167500 }),
              ads: { per_order_kobo: 50000, per_delivered_kobo: 150000, sales_per_naira_kobo: 433, made_per_naira_kobo: 112 },
              repeat: { buyers: 1, of: 1, share: 1 },
            },
            { key: "", name: "", ...figures({ orders: 1, confirmed: 1, delivered: 1, goods_kobo: 200000, delivery_kobo: 100000, made_kobo: -300000 }) },
          ],
          no_cost: 1,
          cancel_reasons: [{ reason: "changed_mind", count: 1, share: 1 }],
          fail_reasons: refusedOnly,
        },
      },
    }),
  );
  await page.getByLabel("Period").selectOption("30");
  await expect(page.getByTestId("profit-counts")).toHaveText("4 orders · 3 confirmed · 2 delivered");
  // How the orders went, each rate with what it is of; and why.
  const tiles = page.getByTestId("profit-rates");
  await expect(tiles).toContainText("Confirmed75%3 of 4 answered");
  await expect(tiles).toContainText("Delivered67%2 of 3 confirmed");
  await expect(tiles).toContainText("Delivered of all50%2 of 4 that came");
  await expect(tiles).toContainText("Refused33%1 of 3 sent out");
  await expect(page.getByTestId("profit-cancelled")).toContainText("Changed their mind");
  await expect(page.getByTestId("profit-cancelled")).toContainText("100%");
  await expect(page.getByTestId("profit-failed")).toContainText("The buyer refused the goods");
  await expect(page.getByTestId("profit-people").getByTestId("profit-row-rates")).toHaveText("75% confirmed · 67% delivered · 33% refused");
  await expect(page.getByTestId("profit-agents")).toContainText("67% delivered · 33% refused");
  await expect(page.getByTestId("profit-agents")).toContainText("Most often not delivered: the buyer refused the goods (1 of 1)");
  await expect(page.getByTestId("profit-sources").first()).toContainText("A marketer");
  await expect(page.getByTestId("profit-ads").first()).toHaveText("Adverts: ₦500 an order · ₦1,500 a delivered order");
  await expect(page.getByTestId("profit-ads").nth(1)).toHaveText("Each ₦1 of adverts: ₦4.33 of sales, ₦1.12 made");
  await expect(page.getByTestId("profit-total")).toContainText("Lost");
  await expect(page.getByTestId("profit-total")).toContainText("₦1,325");
  await expect(page.getByTestId("profit-products")).toContainText("4 sold · Sales ₦5,000 · Goods ₦4,000");
  await expect(page.getByTestId("profit-people")).toContainText("Made ₦175");
  await expect(page.getByTestId("profit-agents")).toContainText("2 delivered");
  await expect(page.getByTestId("profit-sources").first()).toContainText("Adverts ₦1,500");
  await expect(page.getByTestId("profit-sources").nth(1)).toContainText("No source");
  await expect(page.getByTestId("profit-sources").nth(1)).toContainText("Lost ₦3,000");
  await expect(page.getByText("1 delivered order took goods with no cost here")).toBeVisible();
  // How fast (§10.2): in working hours, each the middle of the orders; the
  // average order; a rider's time; the extra; a code.
  const speed = page.getByTestId("profit-speed");
  await expect(speed).toContainText("First call25mthe middle of 4 orders, 8am to 8pm");
  await expect(speed).toContainText("Confirmed in40mthe middle of 3 orders, 8am to 8pm");
  await expect(speed).toContainText("Average order₦3,250Sales over 2 orders delivered");
  // Repeat buyers (§10.4): in all, and by source.
  await expect(page.getByTestId("profit-repeat")).toHaveText("Repeat buyers50%1 of 2 delivered, from a buyer who had one before");
  await expect(page.getByTestId("profit-sources").first().getByTestId("profit-repeat-row")).toHaveText("Repeat buyers 100% (1 of 1 delivered)");
  await expect(page.getByTestId("profit-people").getByTestId("profit-times")).toHaveText("First call 25m · Confirmed in 40m (8am to 8pm)");
  await expect(page.getByTestId("profit-agents").getByTestId("profit-times")).toHaveText("Delivers in 55m from taking it (the middle of 2 deliveries)");
  await expect(page.getByTestId("profit-products").getByTestId("profit-extra")).toHaveText("Took the extra: 1 of 4 orders (25%), ₦1,000 more");
  await expect(page.getByTestId("profit-codes")).toContainText("SAVE10");
  await expect(page.getByTestId("profit-code")).toHaveText("₦1,300 off · 50% delivered");
  await check(page, "profit with orders");
  await page.unroute("**/v1/desk/profit?days=*");

  // Agents: a rider is sent stock; it is on the way until it arrives;
  // a count that comes up short is a loss against them.
  await page.goto("/desk/agents");
  await expect(page.getByRole("heading", { level: 1, name: "Agents" })).toBeVisible();
  await expect(page.getByText("An agent is one of your riders who holds your stock.")).toBeVisible();
  const rider = await page.request.post("/v1/riders", { headers: H, data: { name: "Musa Bello", phone: `+23480311${String(Date.now()).slice(-5)}`, zones: ["Lekki"], fee_kobo: 100000 } });
  expect(rider.status(), await rider.text()).toBe(201);
  const stockItem = sql(`INSERT INTO stock_items (id, tenant_id, name, unit, created_by) VALUES (gen_random_uuid(), '${tenant}', 'Smart Ear Cleaner', 'pack', 'e2e') RETURNING id`);
  sql(
    `INSERT INTO stock_movements (id, tenant_id, stock_item_id, item, reason, delta, count_before, count_after, change, actor, key) ` +
      `VALUES (gen_random_uuid(), '${tenant}', '${stockItem}', 'Smart Ear Cleaner', 'received', 30, 0, 30, 30, 'e2e', 'e2e-first')`,
  );
  // How the rider's deliveries went (stood in, as on Profit).
  const riderId = ((await rider.json()) as { rider: { id: string } }).rider.id;
  await page.route("**/v1/desk/profit?days=30", (route) =>
    route.fulfill({
      json: {
        costs: true,
        profit: {
          ...{ from: new Date().toISOString(), to: new Date().toISOString(), products: [], people: [], states: [], sources: [], no_cost: 0, cancel_reasons: [], fail_reasons: [] },
          total: figures({}),
          agents: [
            {
              key: riderId,
              name: "Musa Bello",
              ...figures({ delivered: 9 }),
              came: { answered: 0, confirmed: 11, delivered: 9, sent_out: 11, refused: 1, failed: 3 },
              rates: { delivery: 9 / 11, refusal: 1 / 11 },
              fail_reasons: [{ reason: "not_home", count: 2, share: 2 / 3 }, { reason: "refused", count: 1, share: 1 / 3 }],
              times: { delivery: { minutes: 80, of: 9 } },
            },
          ],
        },
      },
    }),
  );
  await page.reload();
  await expect(page.getByTestId("agent-rates")).toHaveText("Last 30 days: Delivered 9 of 11 (82%) · Refused 1 of 11 (9%)");
  await expect(page.getByTestId("agent-fails")).toHaveText("Most often not delivered: nobody was at the address (2 of 3)");
  await expect(page.getByTestId("agent-time")).toHaveText("Delivers in 1h 20m from taking it (the middle of 9 deliveries)");
  // The cash with riders (§10.2): nothing back today, nothing out, and the
  // days a rider may hold cash before the owner is told, changed here.
  const cashTiles = page.getByTestId("agents-cash");
  await expect(cashTiles).toContainText("Back today₦0");
  await expect(cashTiles).toContainText("Still with riders₦0None held too long");
  await expect(page.getByTestId("agents-late-days")).toContainText("You are told when a rider has held cash for more than 2 days.");
  await page.getByRole("button", { name: "Change when you are told" }).click();
  const limit = page.getByRole("dialog", { name: "When to tell you of cash held too long" });
  await limit.getByLabel("Days a rider may hold cash").fill("0");
  await expect(limit.getByText("Enter a whole number of days, 1 to 30.")).toBeVisible();
  await expect(limit.getByRole("button", { name: "Save" })).toBeDisabled();
  await limit.getByLabel("Days a rider may hold cash").fill("3");
  await check(page, "the days a rider may hold cash");
  await limit.getByRole("button", { name: "Save" }).click();
  await expect(page.getByTestId("agents-late-days")).toContainText("You are told when a rider has held cash for more than 3 days.");
  expect(sql(`SELECT cash_late_days FROM dispatch_settings WHERE tenant_id = '${tenant}'`)).toBe("3");
  // A rider holding cash past it (stood in: the test server delivers nothing).
  await page.route("**/v1/desk/agents", async (route) => {
    const real = await (await route.fetch()).json();
    await route.fulfill({
      json: {
        ...real,
        cash: {
          ...real.cash,
          in_today_kobo: 650000,
          riders: [{ rider_id: riderId, under_day_kobo: 650000, days_kobo: 1300000, over_days_kobo: 650000, oldest: new Date(Date.now() - 4 * 86400000).toISOString(), late: true }],
        },
      },
    });
  });
  await page.reload();
  await expect(cashTiles).toContainText("Back today₦6,500");
  await expect(cashTiles).toContainText("Still with riders₦26,0001 rider has held some too long");
  await expect(page.getByTestId("agent-cash-age")).toHaveText("₦6,500 under a day · ₦13,000 for 1 to 3 days · ₦6,500 over 3 days · Held past your 3 days");
  await check(page, "cash with riders");
  await page.unroute("**/v1/desk/agents");
  await page.reload();
  await page.unroute("**/v1/desk/profit?days=30");
  await page.getByRole("button", { name: "Send stock" }).click();
  const send = page.getByRole("dialog", { name: "Send stock to a rider" });
  await expect(send.getByText("30 packs on your shelf")).toBeVisible();
  await send.getByLabel("How many").fill("31");
  await expect(send.getByText("You have 30 of Smart Ear Cleaner on your shelf.")).toBeVisible();
  await expect(send.getByRole("button", { name: "Send", exact: true })).toBeDisabled();
  await send.getByLabel("How many").fill("20");
  await send.getByLabel("Sent by (optional)").fill("GIG");
  await check(page, "sending stock to a rider");
  await send.getByRole("button", { name: "Send", exact: true }).click();
  const way = page.getByTestId("agent-sending");
  await expect(way).toContainText("20 packs × Smart Ear Cleaner");
  await expect(way).toContainText("To Musa Bello by GIG");
  await check(page, "stock on the way to a rider");
  await way.getByRole("button", { name: "It all arrived" }).click();
  const holding = page.getByTestId("agent-holding");
  await expect(holding).toContainText("20 packs with them");
  await expect(way).toHaveCount(0);
  await holding.getByRole("button", { name: "Count" }).click();
  const count = page.getByRole("dialog", { name: "Count Musa Bello's stock" });
  await count.getByLabel("How many they have").fill("18");
  await expect(count.getByText("2 will be recorded as lost.")).toBeVisible();
  await check(page, "counting a rider's stock");
  // A loss is asked about first: it cannot be taken back.
  page.once("dialog", (d) => void d.accept());
  await count.getByRole("button", { name: "Record the count" }).click();
  await expect(holding).toContainText("18 packs with them · 2 lost");
  expect(sql(`SELECT count FROM stock_items WHERE id = '${stockItem}'`)).toBe("28");
  // What was lost against them in the last 30 days (§10.4): the item has
  // no cost price, so no value. And how long what they hold lasts at
  // their pace (stood in: the test server delivers nothing).
  await expect(page.getByTestId("agent-lost")).toHaveText("Stock lost in the last 30 days: 2 · 2 missing at counts");
  await expect(page.getByTestId("agent-days-left")).toHaveCount(0);
  await page.route("**/v1/desk/agents", async (route) => {
    const real = await (await route.fetch()).json();
    await route.fulfill({
      json: {
        ...real,
        agents: real.agents.map((a: { id: string }) =>
          a.id === riderId
            ? { ...a, days_left: [{ rider_id: riderId, stock_item_id: stockItem, item: "Smart Ear Cleaner", unit: "pack", count: 18, delivered: 63, days: 4, low: true }], lost: { on_way: 1, at_counts: 2, units: 3, value_kobo: 450000 } }
            : a,
        ),
      },
    });
  });
  await page.reload();
  await expect(page.getByTestId("agent-days-left")).toHaveText("4 days left at their pace");
  await expect(page.getByTestId("agent-days-left")).toHaveClass(/agent-cash-late/);
  await expect(page.getByTestId("agent-lost")).toHaveText("Stock lost in the last 30 days: 3 (₦4,500 at cost) · 1 on the way, 2 missing at counts");
  await check(page, "a rider's days of stock left and stock lost");
  await page.unroute("**/v1/desk/agents");
  await page.reload();

  // The Stock page (§10.4): how long each item lasts at the pace it is
  // delivered, and under how many days the owner is told, changed here.
  await page.goto("/storefront/stock");
  const lasts = page.locator("section", { has: page.getByRole("heading", { name: "How long it lasts" }) });
  await expect(lasts.getByTestId("days-left-none")).toHaveText("Nothing you count was delivered in the last 14 days, so there is no pace to tell by yet.");
  await expect(lasts.getByTestId("stock-low-days")).toHaveText("You are told when something has fewer than 5 days of stock left.");
  await lasts.getByRole("button", { name: "Change when you are told" }).click();
  const told = page.getByRole("dialog", { name: "When to tell you stock is running out" });
  await told.getByLabel("Days of stock left").fill("0");
  await expect(told.getByText("Enter a whole number of days, 1 to 60.")).toBeVisible();
  await expect(told.getByRole("button", { name: "Save" })).toBeDisabled();
  await told.getByLabel("Days of stock left").fill("7");
  await check(page, "the days of stock left you are told under");
  await told.getByRole("button", { name: "Save" }).click();
  await expect(lasts.getByTestId("stock-low-days")).toHaveText("You are told when something has fewer than 7 days of stock left.");
  expect(sql(`SELECT low_days FROM stock_settings WHERE tenant_id = '${tenant}'`)).toBe("7");
  // With a pace (stood in): the soonest out first, warned under 7.
  await page.route("**/v1/stock/days-left", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    await route.fulfill({
      json: {
        low_days: 7,
        window_days: 14,
        from: new Date().toISOString(),
        to: new Date().toISOString(),
        items: [
          { stock_item_id: stockItem, item: "Smart Ear Cleaner", unit: "pack", count: 28, delivered: 98, days: 4, low: true },
          { stock_item_id: "00000000-0000-4000-8000-000000000002", item: "Hair Growth Oil", unit: "bottle", count: 60, delivered: 28, days: 30 },
          { stock_item_id: "00000000-0000-4000-8000-000000000003", item: "Shea Butter", count: 12, delivered: 0 },
        ],
      },
    });
  });
  await page.reload();
  const daysRows = lasts.getByTestId("days-left-item");
  await expect(daysRows).toHaveCount(2);
  await expect(daysRows.first()).toContainText("Smart Ear Cleaner");
  await expect(daysRows.first()).toContainText("4 days left");
  await expect(daysRows.first()).toContainText("28 packs now · 98 delivered in the last 14 days");
  await expect(daysRows.nth(1)).toContainText("30 days left");
  await expect(lasts.getByText("1 more was not delivered in the last 14 days.")).toBeVisible();
  await check(page, "how long stock lasts");
  await page.unroute("**/v1/stock/days-left");
  await page.goto("/desk/agents");
  await check(page, "a rider who holds stock");

  // Their money: the statement, the setting to keep their fee from the
  // cash, and a transfer counted for everything they owe.
  const agent = page.getByTestId("agent");
  await expect(agent.getByTestId("agent-owed")).toHaveText("Owes you nothing");
  await agent.getByRole("button", { name: "Money" }).click();
  const money = page.getByRole("dialog", { name: "Musa Bello's money" });
  await expect(money.getByTestId("agent-statement")).toContainText("Delivered");
  await expect(money.getByTestId("agent-statement")).toContainText("Your stock with them");
  await expect(money.getByTestId("agent-owed-now")).toHaveText("Nothing is owed.");
  await money.getByLabel("Keeps their delivery fee from the cash").check();
  await expect(page.getByText("From now on they keep their fee and send back the rest.")).toBeVisible();
  await check(page, "a rider's money with nothing owed");
  await money.getByRole("button", { name: "Send to their chat" }).click();
  await expect(money.getByText("Musa Bello is on no chat app yet, so nothing was sent.")).toBeVisible();
  await money.getByRole("button", { name: "Close" }).click();
  await expect(agent.getByTestId("agent-owed")).toHaveText("Owes you nothing · Keeps their fee from the cash");
  let owed = 2750000;
  await page.route("**/v1/desk/agents/*/statement?days=*", async (route) => {
    const real = await (await route.fetch()).json();
    await route.fulfill({
      json: {
        statement: { ...real.statement, delivered: 5, collected_kobo: 3250000, kept_kobo: 500000, sent_back_kobo: 2750000 - owed, owed_kobo: owed, owed_orders: owed ? 5 : 0, owed_since: owed ? new Date().toISOString() : null },
        transfers: owed ? [{ entry_id: "00000000-0000-4000-8000-000000000001", amount_kobo: owed, left_kobo: owed, description: "Transfer from MUSA BELLO", at: new Date().toISOString(), exact: true }] : [],
      },
    });
  });
  await page.route("**/v1/desk/agents/*/remit", async (route) => {
    expect(route.request().postDataJSON()).toEqual({ entry_id: "00000000-0000-4000-8000-000000000001" });
    owed = 0;
    await route.fulfill({ json: { owed_kobo: 0, counted_kobo: 2750000 } });
  });
  await agent.getByRole("button", { name: "Money" }).click();
  await expect(money.getByTestId("agent-owed-now")).toContainText("Still owes ₦27,500 for 5 orders.");
  await expect(money.getByTestId("agent-statement")).toContainText("Kept as their fees");
  const transfer = money.getByTestId("agent-transfer");
  await expect(transfer).toContainText("₦27,500 · Just what they owe");
  await money.getByLabel("Cash they handed in (₦)").fill("30000");
  await expect(money.getByText("That is more than they owe (₦27,500).")).toBeVisible();
  await expect(money.getByRole("button", { name: "Record cash" })).toBeDisabled();
  await check(page, "a rider's money with a transfer to count");
  page.once("dialog", (d) => void d.accept());
  await transfer.getByRole("button", { name: "Count this transfer" }).click();
  await expect(money.getByTestId("agent-owed-now")).toHaveText("Nothing is owed.");
  await expect(transfer).toHaveCount(0);
  await page.unroute("**/v1/desk/agents/*/statement?days=*");
  await page.unroute("**/v1/desk/agents/*/remit");
  await money.getByRole("button", { name: "Close" }).click();

  // A manager's line on the desk: the last week's confirmation rate and
  // first call; and each code's last 30 days (stood in).
  await page.route("**/v1/desk/profit?days=*", (route) =>
    route.fulfill({
      json: {
        costs: true,
        profit: {
          ...{ from: new Date().toISOString(), to: new Date().toISOString(), products: [], people: [], states: [], agents: [], sources: [], no_cost: 0, cancel_reasons: [], fail_reasons: [] },
          total: figures({ orders: 54, came: { answered: 50, confirmed: 36, delivered: 20, sent_out: 25, refused: 2, failed: 4 }, rates: { confirmation: 0.72 }, times: { first_call: { minutes: 25, of: 36 } } }),
          codes: [{ key: "SAVE10", name: "SAVE10", ...figures({ orders: 12, confirmed: 8, delivered: 6 }), discount_kobo: 1800000, rates: { delivery: 0.75 } }],
        },
      },
    }),
  );
  await page.goto("/desk");
  await expect(page.getByTestId("desk-rate")).toHaveText("Last 7 days: 72% of the orders answered were confirmed (36 of 50)First call in 25m, the middle of 36 orders (8am to 8pm)");
  await expect(page.getByTestId("desk-first-call")).toHaveText("First call in 25m, the middle of 36 orders (8am to 8pm)");
  await expect(page.getByTestId("desk-code-went")).toHaveText("Last 30 days: 12 orders · ₦18,000 off · 75% delivered");
  await check(page, "the desk's manager line and codes");
  await page.unroute("**/v1/desk/profit?days=*");

  // The blocked list: a number added (kept as a hash, shown without it), and taken off.
  await page.goto("/desk");
  await page.getByLabel("Block a number").fill("0803 555 0000");
  await page.getByLabel("A note to know it by (optional)").fill("Refused three times");
  await page.getByRole("button", { name: "Block", exact: true }).click();
  const blocked = page.getByTestId("desk-blocked");
  await expect(blocked).toContainText("Blocked by its number");
  await expect(blocked).toContainText("Refused three times");
  await expect(blocked).not.toContainText("555");
  await check(page, "the blocked list");
  await blocked.getByRole("button", { name: "Take off the list" }).click();
  await expect(blocked).toHaveCount(0);

  // A sales person.
  const sales = `bisi-${n}@desk.test`;
  const added = await page.request.post("/v1/members", { headers: H, data: { email: sales, password: PASSWORD, roles: ["sales"] } });
  expect(added.status(), await added.text()).toBe(201);

  // The buyer, from a link with a source word.
  const buyer = await (await browser.newContext()).newPage();
  stock();
  sql(`UPDATE storefronts SET catalogue_synced_at = now() WHERE tenant_id = '${tenant}'`);
  await buyer.goto(`http://${slug}.e2e.test:${PUBLIC_PORT}/a/order?src=ig-ad1`);
  await buyer.getByRole("button", { name: "One more Smart Ear Cleaner" }).click();
  await buyer.getByLabel("Your name").fill("Bola Ade");
  await buyer.getByLabel("Phone number").fill("0803 555 1234");
  await buyer.getByLabel(/Delivery area/).selectOption("Lekki");
  await buyer.getByLabel(/Delivery address/).fill("12 Admiralty Way");
  await buyer.getByText("When it arrives", { exact: true }).click();
  await buyer.waitForTimeout(3500); // a person takes a few seconds
  await buyer.getByRole("button", { name: "Send order" }).click();
  await expect(buyer.getByRole("heading", { name: /We have your order/ })).toBeVisible();
  // A link preview fetching the same link is not a visit.
  const preview = execFileSync("curl", ["-s", "-o", "/dev/null", "-w", "%{http_code}", "--resolve", `${slug}.e2e.test:${PUBLIC_PORT}:127.0.0.1`, "-A", "WhatsApp/2.23.20.0 A", `http://${slug}.e2e.test:${PUBLIC_PORT}/a/order?src=ig-ad1`], { encoding: "utf8" });
  expect(preview).toBe("200");
  // The buyer's visit, counted on the server, shows on Profit under the
  // link's word (written every second in this test server).
  const funnel = page.getByTestId("profit-funnel");
  await expect
    .poll(async () => {
      await page.goto("/desk/profit");
      await funnel.getByTestId("funnel-by-source").click();
      return (await funnel.getByTestId("funnel-source").filter({ hasText: "ig-ad1" }).textContent().catch(() => "")) ?? "";
    }, { timeout: 20_000 })
    .toContain("1 visit,");
  await expect(funnel.getByTestId("funnel-total")).toContainText("1 visit,");
  await check(page, "from visit to delivered, by source");
  await funnel.getByTestId("funnel-by-form").click();
  await expect(funnel.getByTestId("funnel-form")).toContainText("Your shop");
  await expect(funnel.getByTestId("funnel-form")).toContainText("1 visit,");
  await check(page, "from visit to delivered, by form");

  // The sales person: one screen at any address, and the order.
  const desk = await (await browser.newContext({ viewport: { width: 390, height: 900 } })).newPage();
  await desk.goto("/login?with=email");
  await desk.getByLabel("Email").fill(sales);
  await desk.getByLabel("Password").fill(PASSWORD);
  await desk.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(desk.getByTestId("desk-screen")).toBeVisible();
  await expect(desk.getByRole("heading", { level: 1 })).toContainText("Desk Shop");
  // Their own figures, and nothing of the business's.
  await expect(desk.getByTestId("desk-mine")).toContainText("Your last 30 days:");
  await expect(desk.locator("nav#main-nav")).toHaveCount(0);
  await desk.goto("/storefront/orders");
  await expect(desk.getByTestId("desk-screen")).toBeVisible();
  const refused = await desk.request.get("/v1/storefront/orders", { headers: H });
  expect(refused.status()).toBe(403);
  expect(((await refused.json()) as { sales_only?: boolean }).sales_only).toBe(true);
  // The source word of the buyer's link is on the order.
  await expect.poll(() => sql(`SELECT source FROM storefront_orders WHERE tenant_id = '${tenant}' AND outside_ref IS NULL`)).toBe("ig-ad1");

  // An order given to this person. This test server has no product table,
  // so it takes no shop order in (api/desk_test.go runs the whole chain);
  // the desk's answers are stood in for here.
  const order = {
    order_id: "0192e2e0-0000-7000-8000-00000000d001", reference: "DE-TEST01", state: "new", holder_id: "0192e2e0-0000-7000-8000-00000000d002", holder_name: "Bisi",
    given_at: new Date().toISOString(), answered_at: null as string | null, attempts: 0, call_at: null as string | null, call_why: "", delivery_tries: 0, created_at: new Date().toISOString(), summary: "1 × Smart Ear Cleaner", total_kobo: 2650000,
    fulfilment: "delivery", zone: "Lekki", payment: "on_delivery", source: "ig-ad1", status: "pending", ordered_at: new Date().toISOString(),
  };
  // And one this person confirmed, which the rider could not deliver.
  const failed = { ...order, order_id: "0192e2e0-0000-7000-8000-00000000d003", reference: "DE-TEST02", state: "confirmed", delivery: "failed", delivery_reason: "refused", delivery_tries: 1 };
  let decided: unknown;
  const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });
  let sent: unknown;
  await desk.route("**/v1/desk/orders?*", (r) => {
    const q = new URL(r.request().url()).searchParams;
    const state = q.get("state");
    const waiting = q.get("waiting");
    if (q.get("only") === "failed") return r.fulfill(json({ orders: failed.delivery === "failed" ? [failed] : [], manages: false, reasons: [] }));
    const shown = waiting !== null ? order.state === "new" && (order.call_at !== null) === (waiting === "true") : !state || state === order.state;
    return r.fulfill(json({ orders: shown ? [order] : [], manages: false, reasons: ["changed_mind", "price", "mistake", "wrong_number", "already_bought", "fake"] }));
  });
  await desk.route("**/v1/desk/orders/DE-TEST01", (r) => r.fulfill(json({ order, buyer: { name: "Bola Ade", phone: "+2348035551234", address: "12 Admiralty Way" } })));
  await desk.route("**/v1/desk/orders/DE-TEST01/answer", (r) => {
    sent = r.request().postDataJSON();
    const answer = (sent as { answer: string }).answer;
    if (answer === "not_reached") {
      order.attempts += 1;
      order.call_at = new Date(Date.now() + 3600_000).toISOString();
      order.call_why = "not_reached";
    } else if (answer === "not_now") {
      order.call_at = new Date(Date.now() + 86400_000).toISOString();
      order.call_why = "not_now";
    } else {
      order.state = "confirmed";
      order.call_at = null;
      order.answered_at = new Date().toISOString();
    }
    return r.fulfill(json({ order, lapsed: false }));
  });
  await desk.route("**/v1/desk/orders/DE-TEST02", (r) => r.fulfill(json({ order: failed, buyer: { name: "Chidi Okeke", phone: "+2348035559999", address: "4 Akoka Road" } })));
  await desk.route("**/v1/desk/orders/DE-TEST02/delivery", (r) => {
    decided = r.request().postDataJSON();
    failed.delivery = "";
    return r.fulfill(json({ order: failed }));
  });
  await desk.reload();
  const row = desk.getByTestId("desk-order-DE-TEST01");
  await expect(row).toContainText("From ig-ad1");
  await expect(row).toContainText("Delivery to Lekki");
  await expect(row).toContainText("₦26,500");
  await expect(row).not.toContainText("803");
  await check(desk, "a sales person's desk");
  await row.getByRole("button", { name: "Open and call" }).click();
  const open = desk.getByTestId("desk-order-open");
  await expect(open).toContainText("Bola Ade");
  await expect(open.getByRole("link", { name: "+2348035551234" })).toHaveAttribute("href", "tel:+2348035551234");
  await expect(open).toContainText("12 Admiralty Way");
  await check(desk, "an order open on the desk");
  // Cancelled asks why; Back keeps the order.
  await open.getByRole("button", { name: "Cancelled" }).click();
  await expect(open.getByRole("button", { name: "Cancel the order" })).toBeDisabled();
  await check(desk, "why an order was cancelled");
  await open.getByRole("button", { name: "Back" }).click();
  // Not reached puts it aside, under To call back, with why.
  await open.getByRole("button", { name: "Not reached" }).click();
  await expect(desk.getByText("No order is waiting for you.")).toBeVisible();
  expect(sent).toEqual({ answer: "not_reached" });
  await desk.getByRole("button", { name: "To call back", exact: true }).click();
  await expect(row).toContainText("Not reached once");
  await check(desk, "an order put aside");
  // Not now asks the day.
  await row.getByRole("button", { name: "Open", exact: true }).click();
  await open.getByRole("button", { name: "Not now" }).click();
  await expect(open.getByLabel("Which day does the buyer want it?")).toHaveValue(/^\d{4}-\d{2}-\d{2}$/);
  await check(desk, "the day a buyer wants it");
  await open.getByRole("button", { name: "Keep it for that day" }).click();
  expect((sent as { answer: string; day: string }).answer).toBe("not_now");
  await expect(row).toContainText("The buyer wants it later");
  await row.getByRole("button", { name: "Open", exact: true }).click();
  await open.getByRole("button", { name: "Confirmed" }).click();
  await expect(desk.getByText("No order is put aside.")).toBeVisible();
  expect(sent).toEqual({ answer: "confirmed" });
  // A delivery that could not be made comes back: try again, or close.
  await desk.getByRole("button", { name: "Could not deliver", exact: true }).click();
  const back = desk.getByTestId("desk-order-DE-TEST02");
  await expect(back).toContainText("The buyer refused the goods");
  await check(desk, "a delivery that could not be made");
  await back.getByRole("button", { name: "Open and decide" }).click();
  await expect(open).toContainText("Could not deliver.");
  await expect(open.getByRole("button", { name: "Close it" })).toBeVisible();
  await check(desk, "deciding a failed delivery");
  await open.getByRole("button", { name: "Try again", exact: true }).click();
  expect(decided).toEqual({ action: "try_again" });
  await expect(desk.getByText("No delivery is waiting on you.")).toBeVisible();
  // Their own chat can be linked from here.
  await desk.getByText("Get your orders in your chat").click();
  await check(desk, "linking a chat from the desk");
  await desk.getByRole("button", { name: "Confirmed", exact: true }).click();
  await expect(row).toHaveAttribute("data-state", "confirmed");
  await desk.getByRole("button", { name: "Sign out" }).click();
  await expect(desk.getByTestId("desk-screen")).toHaveCount(0);
});
