import { expect, test, type Browser, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Chat tools, phase 3 (docs/spec/chat-tools.md §5): in a supplier's
// conversation the buyer orders from their price list, asks for a quote,
// opens their orders and bills, pays through the supplier's checkout and
// orders again. The supplier's side and the money are answered here (each
// API has tests of its own, and the whole trade between two businesses runs
// in api/chat_trade_test.go): here, what each step sends, and what is shown.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@buy.test`, name: `${tenant.split(" ")[0]} Owner`, password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

/** A buyer linked to a supplier, with chat tools on. */
async function linked(browser: Browser, viewport: { width: number; height: number }) {
  const stamp = letters();
  const supplier = await (await browser.newContext()).newPage();
  await signUp(supplier, `Bayo Rice ${stamp}`);
  const buyer = await (await browser.newContext({ viewport })).newPage();
  await signUp(buyer, `Rivers Foods ${stamp}`);
  await supplier.request.put("/v1/link-settings", { headers: H, data: { findable: true } });
  const found = await (await buyer.request.get(`/v1/links/search?q=${encodeURIComponent(`bayo rice ${stamp}`)}`, { headers: H })).json();
  await buyer.request.post("/v1/links", { headers: H, data: { business: found.results[0].business, role: "supplier" } });
  const id = (await (await supplier.request.get("/v1/links", { headers: H })).json()).links[0].id as string;
  await supplier.request.post(`/v1/links/${id}/accept`, { headers: H });
  const conv = (await (await buyer.request.get("/v1/link-chats", { headers: H })).json()).conversations[0];
  await buyer.request.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  return { buyer, link: conv.link as string, name: conv.name as string };
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

/** The supplier's prices, the buyer's stock, orders and bills, answered. */
async function trade(page: Page, link: string, name: string) {
  const sent: { method: string; path: string; body: unknown }[] = [];
  const remember = async (route: Route) => {
    const r = route.request();
    sent.push({ method: r.method(), path: new URL(r.url()).pathname, body: r.postData() ? r.postDataJSON() : undefined });
  };
  const prices = [
    { item_id: "p1", name: "Rice, 50kg bag", unit: "bag", price_kobo: 7_800_000, min_quantity: 2, available: true },
    { item_id: "p2", name: "Rice, 25kg bag", unit: "bag", price_kobo: 4_100_000, min_quantity: 5, available: true },
    { item_id: "p3", name: "Beans, Oloyin", unit: "bag", price_kobo: 9_500_000, min_quantity: 1, available: false },
  ];
  const now = new Date().toISOString();
  const purchase = {
    id: "u1", reference: "PO-0042", supplier_id: "sup", supplier: name, link_id: link,
    lines: [{ item_id: "s1", item: "Rice, 50kg bag", unit: "bag", quantity: 4, cost_kobo: 7_600_000, received: 4 }],
    total_kobo: 30_400_000, status: "received", drafted_by: "me", approved_by: null, sent_at: now, confirmed_at: now,
    confirmed_how: "supplier", counter: null, counter_at: null, received_at: now, cancelled_at: null,
    received_kobo: 30_400_000, paid_kobo: 0, owed_kobo: 30_400_000, created_at: now, seller_status: "delivered",
  };
  const bill = {
    id: "b1", link, supplier: "sup", supplier_name: name, reference: "INV-0107",
    lines: [{ description: "Rice, 50kg bag", quantity: 4, unit_kobo: 7_600_000 }],
    amount_kobo: 30_400_000, paid_kobo: 0, due_kobo: 30_400_000, status: "open", allow_part_payments: false,
    disputed: false, declared_paid_kobo: 0, paying_kobo: 0, sent_kobo: 0, uncounted_kobo: 0,
    pay_link: "https://pay.example.test/inv/INV-0107", mirrored_at: now, created_at: now,
  };
  await page.route(`**/v1/link-chats/${link}/items`, (r) => r.fulfill(json({ items: prices, whose: "theirs" })));
  await page.route("**/v1/supplier-prices?*", (r) => r.fulfill(json({ suppliers: [{ link, business: "sup", name, items: prices, updated_at: now }] })));
  await page.route(`**/v1/item-links/${link}`, (r) => r.fulfill(json({ item_links: [] })));
  // How a line is treated (what a business buys §6): our stock item of the
  // same name is suggested; no labels yet.
  await page.route("**/v1/stock/stock-items", (r) =>
    r.fulfill(json({ keeps_stock: true, value_kobo: 0, low: 0, items: [{ id: "si1", name: "Rice, 50kg bag", unit: "bag", category: "", count: 3, cost_kobo: null, low_level: null, target_level: null, supplier_id: null, supplier: "", group_of: "", group_name: "", low: false, suggest: null, value_kobo: 0, retired: false, sold_as: [] }] })),
  );
  await page.route("**/v1/money/labels**", (r) => (r.request().method() === "GET" ? r.fulfill(json({ labels: [], suggestions: [] })) : r.fallback()));
  await page.route("**/v1/things**", (r) => r.fulfill(json({ things: [] })));
  await page.route("**/v1/stock", (r) =>
    r.fulfill(json({ keeps_stock: true, catalogue: "products", items: [{ id: "s1", name: "Rice, 50kg bag", available: true, stock: 3, unit: "bag" }] })),
  );
  await page.route("**/v1/stock/suppliers", (r) =>
    r.fulfill(json({ suppliers: [{ id: "sup", name, phone: "0803 123 4567", reached: "link", link_id: link, owed_kobo: 0, open: 0, invited_at: null, created_at: now, retired_at: null }] })),
  );
  await page.route("**/v1/stock/items", async (r) => (await remember(r), r.fulfill(json({ item: { id: "s9" } }, 201))));
  await page.route(`**/v1/supplier-prices/${link}/order`, async (r) => (await remember(r), r.fulfill(json({ purchase: { ...purchase, id: "u2", status: "draft" } }, 201))));
  await page.route("**/v1/stock/purchases/u2/send", async (r) => (await remember(r), r.fulfill(json({ purchase: { ...purchase, id: "u2", status: "sent" } }))));
  await page.route("**/v1/stock/purchases", (r) => r.fulfill(json({ purchases: [purchase] })));
  await page.route("**/v1/bills?*", (r) => r.fulfill(json({ bills: [bill] })));
  await page.route("**/v1/bills/pay", (r) => r.fulfill(json({ workflow_id: null })));
  await page.route("**/v1/bills/b1/query", async (r) => (await remember(r), r.fulfill(json({ bill: { ...bill, disputed: true } }))));
  await page.route(`**/v1/link-chats/${link}/messages`, async (r) =>
    r.request().method() === "POST" ? (await remember(r), r.fulfill(json({ message: { id: "q1" } }, 201))) : r.fallback(),
  );
  return sent;
}

for (const [size, viewport] of [
  ["a phone", { width: 360, height: 780 }],
  ["a computer", { width: 1440, height: 900 }],
] as const) {
  test(`a buyer on ${size}: an order from their price list, a quote, a bill and a reorder`, async ({ browser }) => {
    test.setTimeout(180_000);
    const { buyer, link, name } = await linked(browser, viewport);
    const sent = await trade(buyer, link, name);
    await buyer.goto(`/chat?with=${link}`);
    const pane = buyer.getByTestId("chat-pane");
    const order = buyer.getByTestId("order-sheet");

    // Nothing scrolls sideways; on a computer Order is in the head, on a
    // phone it is a tool (the boards draw no Order in a phone's head).
    expect(await buyer.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    if (size === "a phone") await buyer.screenshot({ path: "test-results/buyer-head.png" });
    // Order: their prices, steppers, the bag.
    await openOrder(buyer);
    await expect(order.getByRole("heading", { name: `Order from ${name}` })).toBeVisible();
    await expect(order.getByTestId("order-row")).toHaveCount(3);
    await expect(order).toContainText("Not available now");
    await expect(order.getByRole("button", { name: "Review order" })).toBeDisabled();
    // The first step is their least; one more after that.
    await order.getByRole("button", { name: "One more Rice, 50kg bag" }).click();
    await order.getByRole("button", { name: "One more Rice, 50kg bag" }).click();
    await expect(order.getByTestId("order-bag")).toContainText("₦234,000");
    await order.getByRole("button", { name: "One more Rice, 25kg bag" }).click();
    await order.getByRole("button", { name: "One fewer Rice, 25kg bag" }).click();
    await expect(order.getByRole("group", { name: "How many Rice, 25kg bag" })).toContainText("0");
    await axeBoth(buyer, "ordering from a price list");
    if (size === "a phone") {
      await buyer.waitForTimeout(600);
      await buyer.screenshot({ path: "test-results/buyer-order.png" });
    }

    // Review: how each is treated (our stock item of the same name
    // suggested), a note.
    await order.getByRole("button", { name: "Review order" }).click();
    await expect(order.getByRole("heading", { name: "Review your order" })).toBeVisible();
    await expect(order).toContainText("3 × Rice, 50kg bag");
    await expect(order.getByTestId("treat")).toContainText("How should we treat it?");
    await expect(order.getByLabel("Which stock item?")).toHaveValue("si1");
    await order.getByLabel("A note for them (optional)").fill("Before Friday, please");
    await axeBoth(buyer, "reviewing an order");
    await order.getByRole("button", { name: "Place order" }).click();
    await expect(buyer.getByRole("status").filter({ hasText: `Order sent to ${name}` })).toBeVisible();
    await expect(order).toHaveCount(0, { timeout: 5000 });
    expect(sent.find((x) => x.path.endsWith("/order"))?.body).toEqual({
      lines: [{ seller_item_id: "p1", quantity: 3, treatment: "stock", stock_item_id: "si1" }],
      note: "Before Friday, please",
      // Pay now comes first (docs/spec/business-links.md).
      pay: "now",
    });
    expect(sent.some((x) => x.path === "/v1/stock/purchases/u2/send")).toBe(true);

    // Ask for a quote: the lines go to them as a message.
    await openOrder(buyer);
    await order.getByRole("button", { name: "One more Rice, 25kg bag" }).click();
    await order.getByRole("button", { name: "Review order" }).click();
    await order.getByRole("button", { name: "Ask for a quote" }).click();
    await expect(order).toHaveCount(0, { timeout: 5000 });
    const quote = sent.find((x) => x.path === `/v1/link-chats/${link}/messages`)?.body as { text: string };
    expect(quote.text).toContain("5 × Rice, 25kg bag");

    // Bills: the invoice, paid through their checkout, or questioned.
    const tool = async (title: string) => {
      await pane.getByRole("button", { name: "Open tools" }).click();
      const panel = buyer.getByRole("region", { name: "Tools" });
      await expect(panel.getByRole("button", { name: /^Their shop From/ })).toContainText(`From ${name}`);
      await panel.getByRole("button", { name: new RegExp(`^${title}`) }).first().click();
    };
    const sheet = buyer.getByTestId("tool-sheet");
    await tool("Bills");
    await sheet.getByRole("button", { name: /INV-0107/ }).click();
    await expect(sheet.getByTestId("bill-hero")).toContainText("₦304,000");
    const pay = sheet.getByRole("link", { name: /Pay ₦304,000/ });
    await expect(pay).toHaveAttribute("href", "https://pay.example.test/inv/INV-0107");
    await expect(pay).toHaveAttribute("target", "_blank");
    await axeBoth(buyer, "a bill in chat");
    if (size === "a phone") {
      await buyer.waitForTimeout(600);
      await buyer.screenshot({ path: "test-results/buyer-bill.png" });
    }
    await sheet.getByRole("button", { name: "Question it" }).click();
    await sheet.getByLabel(/What is wrong with INV-0107/).fill("Two bags were torn");
    await sheet.getByRole("button", { name: "Send the question" }).click();
    await expect(sheet).toHaveCount(0, { timeout: 5000 });
    expect(sent.find((x) => x.path === "/v1/bills/b1/query")?.body).toEqual({ reason: "Two bags were torn" });

    // Your orders: one again, at today's prices.
    await tool("Your orders");
    await sheet.getByRole("button", { name: /PO-0042/ }).click();
    await expect(sheet).toContainText("4 × Rice, 50kg bag");
    await sheet.getByRole("button", { name: "Reorder" }).click();
    await expect(order.getByRole("group", { name: "How many Rice, 50kg bag" })).toContainText("4");
    await expect(order.getByTestId("order-bag")).toContainText("₦312,000");
  });
}

test("a bill's card opens the bill beside the chat, and an order's card the order", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser, { width: 1440, height: 900 });
  await trade(buyer, link, name);
  const at = new Date().toISOString();
  await buyer.route(`**/v1/link-chats/${link}/messages**`, (r) =>
    r.request().method() === "GET"
      ? r.fulfill(
          json({
            messages: [
              { id: "c1", link, mine: false, kind: "card", card: { doc: "purchase", event: "accepted", reference: "PO-0042", id: "u1", amount_kobo: 30_400_000 }, created_at: at },
              { id: "c2", link, mine: false, kind: "card", card: { doc: "bill", event: "bill", reference: "INV-0107", id: "INV-0107", amount_kobo: 30_400_000 }, created_at: at },
            ],
          }),
        )
      : r.fallback(),
  );
  await buyer.goto(`/chat?with=${link}`);
  const pane = buyer.getByTestId("chat-pane");
  const sheet = buyer.getByTestId("tool-sheet");
  await pane.getByRole("button", { name: "Pay ₦304,000 INV-0107" }).click();
  await expect(sheet.getByTestId("bill-hero")).toContainText("₦304,000");
  await expect(sheet.getByRole("link", { name: /Pay ₦304,000/ })).toHaveAttribute("href", "https://pay.example.test/inv/INV-0107");
  await sheet.getByRole("button", { name: "Close panel" }).click();
  await expect(sheet).toHaveCount(0);
  await pane.getByRole("button", { name: "View order PO-0042" }).click();
  await expect(sheet).toContainText("4 × Rice, 50kg bag");
});

test("a quote is confirmed with our own items, and not all of a delivery came", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser, { width: 390, height: 844 });
  const sent = await trade(buyer, link, name);
  const now = new Date().toISOString();
  const base = {
    supplier_id: "sup", supplier: name, link_id: link, drafted_by: "them", approved_by: null, sent_at: null, confirmed_at: null,
    confirmed_how: null, counter: null, counter_at: null, received_at: null, cancelled_at: null, received_kobo: 0, paid_kobo: 0, owed_kobo: 0, created_at: now,
  };
  const quote = { ...base, id: "q1", reference: "PO-0050", status: "drafted", seller_status: "proposed", total_kobo: 15_600_000,
    lines: [{ item_id: "x", position: 0, item: "Rice, 50kg bag", unit: "bag", quantity: 2, cost_kobo: 7_800_000, received: 0, treatment: "stock", stock_item_id: "si1", uses: 1, unconfirmed: true }] };
  const came = { ...base, id: "d1", reference: "PO-0051", status: "confirmed", seller_status: "delivered", total_kobo: 23_400_000, delivered_at: now,
    lines: [{ item_id: "s1", item: "Rice, 50kg bag", unit: "bag", quantity: 3, cost_kobo: 7_800_000, received: 0, delivered: 3 }] };
  await buyer.route("**/v1/stock/purchases", (r) => r.fulfill(json({ purchases: [quote, came] })));
  for (const [id, step] of [["q1", "confirm-proposed"], ["d1", "not-all-came"]])
    await buyer.route(`**/v1/stock/purchases/${id}/${step}`, async (r) => {
      sent.push({ method: "POST", path: new URL(r.request().url()).pathname, body: r.request().postDataJSON() });
      await r.fulfill(json({ purchase: {} }));
    });
  await buyer.goto(`/chat?with=${link}`);
  const pane = buyer.getByTestId("chat-pane");
  const sheet = buyer.getByTestId("tool-sheet");
  const yourOrders = async () => {
    await pane.getByRole("button", { name: "Open tools" }).click();
    await buyer.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Your orders/ }).first().click();
  };
  await yourOrders();
  await expect(buyer.getByRole("region", { name: "Tools" })).toHaveCount(0);
  await expect(sheet.getByRole("button", { name: "New order" })).toBeVisible();
  // Their quote: how each line is treated (as suggested), then confirmed.
  await sheet.getByRole("button", { name: /PO-0050/ }).click();
  await expect(sheet.getByRole("heading", { name: "PO-0050" })).toBeVisible();
  await sheet.getByRole("button", { name: "Confirm their quote" }).click();
  await expect(sheet.getByLabel("Which stock item?")).toHaveValue("si1");
  await axeBoth(buyer, "confirming a quote");
  await sheet.getByRole("button", { name: "Confirm the order" }).click();
  await expect(sheet).toHaveCount(0, { timeout: 5000 });
  expect(sent.find((x) => x.path === "/v1/stock/purchases/q1/confirm-proposed")?.body).toEqual({ lines: [{ treatment: "stock", stock_item_id: "si1" }] });

  // A delivery: two of three came.
  await yourOrders();
  await sheet.getByRole("button", { name: /PO-0051/ }).click();
  await sheet.getByRole("button", { name: "Not all came" }).click();
  await sheet.getByLabel("Rice, 50kg bag: of 3").fill("2");
  // Not now keeps the order open.
  await sheet.getByRole("button", { name: "Not now" }).click();
  await expect(sheet.getByRole("button", { name: "All came", exact: true })).toBeVisible();
  await sheet.getByRole("button", { name: "Not all came" }).click();
  await sheet.getByRole("button", { name: `Tell ${name}` }).click();
  await expect(sheet).toHaveCount(0, { timeout: 5000 });
  expect(sent.find((x) => x.path === "/v1/stock/purchases/d1/not-all-came")?.body).toEqual({ counts: [2] });
});

test("a supplier added from the link once, with no phone number, a retry that does nothing twice, and the same as last time", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser, { width: 390, height: 844 });
  const sent = await trade(buyer, link, name);
  const suppliers: unknown[] = [];
  let posts = 0;
  await buyer.route("**/v1/stock/suppliers", async (r) => {
    if (r.request().method() === "POST") {
      posts++;
      sent.push({ method: "POST", path: "/v1/stock/suppliers", body: r.request().postDataJSON() });
      return r.fulfill(json({ supplier: { id: "new-sup" } }, 201));
    }
    return r.fulfill(json({ suppliers }));
  });
  await buyer.route("**/v1/stock/suppliers/new-sup/link", async (r) => {
    sent.push({ method: "PUT", path: "/v1/stock/suppliers/new-sup/link", body: r.request().postDataJSON() });
    await r.fulfill(json({ supplier: { id: "new-sup", link_id: link } }));
  });
  // The order fails once, then goes.
  let tries = 0;
  await buyer.route(`**/v1/supplier-prices/${link}/order`, async (r) => {
    tries++;
    if (tries === 1) return r.fulfill(json({ error: "Something went wrong" }, 500));
    sent.push({ method: "POST", path: "order", body: r.request().postDataJSON() });
    return r.fulfill(json({ purchase: { id: "u2", reference: "PO-0099", status: "drafted" } }, 201));
  });
  await buyer.goto(`/chat?with=${link}`);
  const order = buyer.getByTestId("order-sheet");
  await openOrder(buyer);
  // Same as last time: the last order's lines at today's prices.
  await order.getByRole("button", { name: /Same as last time/ }).click();
  await expect(order.getByRole("group", { name: "How many Rice, 50kg bag" })).toContainText("4");
  await order.getByRole("button", { name: "Review order" }).click();
  // Not one of our suppliers yet: they become one with the order, from
  // the link; no phone number is asked (the order reaches them on Taskiem).
  await expect(order).toContainText(`${name} becomes one of your suppliers with this order`);
  await expect(order.getByLabel(`${name}'s phone number`)).toHaveCount(0);
  await expect(order.getByRole("button", { name: "Place order" })).toBeEnabled();
  await order.getByRole("button", { name: "Place order" }).click();
  await expect(order.getByRole("alert")).toBeVisible();
  await order.getByRole("button", { name: "Place order" }).click();
  await expect(order).toHaveCount(0, { timeout: 5000 });
  expect(posts).toBe(1);
  expect(sent.find((x) => x.path === "/v1/stock/suppliers")?.body).toEqual({ name, link_id: link });
});

test("a buyer that keeps no stock orders all the same; to add to stock, it starts keeping it from the order", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser, { width: 360, height: 780 });
  const sent = await trade(buyer, link, name);
  let keeps = false;
  await buyer.route("**/v1/stock", (r) =>
    r.fulfill(json({ keeps_stock: keeps, catalogue: keeps ? "products" : null, items: [] })),
  );
  await buyer.route("**/v1/stock/setup", async (r) => {
    sent.push({ method: "POST", path: "/v1/stock/setup", body: undefined });
    keeps = true;
    await r.fulfill(json({ keeps_stock: true, catalogue: "products", columns: {} }));
  });
  await buyer.goto(`/chat?with=${link}`);
  const order = buyer.getByTestId("order-sheet");
  await openOrder(buyer);
  const first = order.getByTestId("order-stock-off");
  await order.getByRole("button", { name: "One more Rice, 50kg bag" }).click();
  await order.getByRole("button", { name: "One more Rice, 50kg bag" }).click();
  await order.getByRole("button", { name: "Review order" }).click();
  // Only recorded, nothing stops it; added to stock, stock is kept first.
  await order.getByText("Just record it").click();
  await expect(order.getByRole("button", { name: "Place order" })).toBeEnabled();
  await expect(first).toHaveCount(0);
  await order.getByText("Add to stock").click();
  await expect(first).toContainText("First, keep your stock on Taskiem");
  await expect(first).toContainText(`What you add to stock from ${name} is counted in when it comes`);
  await expect(order).toContainText("Start keeping your stock on Taskiem to add to it.");
  await axeBoth(buyer, "the order sheet, no stock kept yet");
  await expect(order.getByRole("button", { name: "Place order" })).toBeDisabled();
  await order.getByRole("button", { name: "Start keeping my stock" }).click();
  await expect(first).toHaveCount(0);
  expect(sent.filter((x) => x.path === "/v1/stock/setup")).toHaveLength(1);
  await expect(order.getByRole("button", { name: "Place order" })).toBeEnabled();
  await order.getByRole("button", { name: "Place order" }).click();
  await expect(order).toHaveCount(0, { timeout: 5000 });
  expect(sent.some((x) => x.path === `/v1/supplier-prices/${link}/order`)).toBe(true);
  expect(await buyer.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
});

test("without leave to send orders, their shop is to look around", async ({ browser }) => {
  test.setTimeout(120_000);
  const { buyer, link, name } = await linked(browser, { width: 390, height: 844 });
  await trade(buyer, link, name);
  await buyer.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await buyer.route("**/v1/me", async (r) => {
    const res = await r.fetch();
    const me = await res.json();
    me.permissions = (me.permissions as string[]).filter((p) => p !== "storefront.manage");
    await r.fulfill({ response: res, json: me });
  });
  await buyer.goto(`/chat?with=${link}`);
  const pane = buyer.getByTestId("chat-pane");
  await expect(pane.getByRole("button", { name: "Open tools" })).toBeVisible();
  // They sell to us: their shop is in the head, to look around.
  await expect(pane.getByTestId("chat-order")).toBeVisible();
  await pane.getByRole("button", { name: "Open tools" }).click();
  const panel = buyer.getByRole("region", { name: "Tools" });
  await expect(panel.getByRole("button", { name: /^Your orders/ })).toBeVisible();
  // Their shop, to look around (business-chat-tools.md §3): no bag, no +,
  // nothing to send; no offer to make.
  await expect(panel.getByRole("button", { name: /^Make an offer/ })).toHaveCount(0);
  await panel.getByRole("button", { name: /^Their shop From/ }).click();
  const shop = buyer.getByTestId("shop");
  await expect(shop).toContainText(`You can look around. Placing orders with ${name} is for those on your team who may.`);
  await expect(shop.getByTestId("shop-item-p1")).toBeVisible();
  await expect(shop.getByRole("button", { name: /^Add .* to the bag/ })).toHaveCount(0);
  await expect(shop.getByTestId("shop-bag-button")).toHaveCount(0);
  await axeBoth(buyer, "their shop, to look around");
  // Its List: the Order sheet, to look around.
  await shop.getByRole("button", { name: "List view: their prices as a list" }).click();
  const list = buyer.getByTestId("order-sheet");
  await expect(list.getByRole("heading", { name: `${name}'s shop` })).toBeVisible();
  await expect(list.getByRole("button", { name: /^One more/ })).toHaveCount(0);
  await expect(list.getByTestId("order-bag")).toHaveCount(0);
});

/** Order with a supplier, from the plain list: their shop (the head's Their
 * shop on a computer, the tools' Their shop on a phone), then its List. */
async function openOrder(page: Page) {
  const pane = page.getByTestId("chat-pane");
  if ((page.viewportSize()?.width ?? 1440) >= 861) {
    await expect(pane.getByTestId("chat-order")).toBeVisible();
    await pane.getByTestId("chat-order").click();
  } else {
    await pane.getByRole("button", { name: "Open tools" }).click();
    await page.getByRole("region", { name: "Tools" }).getByRole("button", { name: /^Their shop/ }).first().click();
  }
  await page.getByTestId("shop").getByRole("button", { name: "List view: their prices as a list" }).click();
}
