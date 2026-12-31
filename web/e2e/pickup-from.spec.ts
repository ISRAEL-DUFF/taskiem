import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// "Pick up from" (docs/spec/busy-day.md, phase 7): a customer who chooses
// pickup always knows where to go. On the person's side the checkout and
// the order's card say it, drawn from answers stood in for as the other
// chat specs do (api/pickup_from_test.go follows it on the real server).
// The business's side runs on the real server: Pickup is not switched on
// without an address; asked for in the Taskiem chat and on an order's
// card, it is saved from one sheet. Set PICKUP_SHOTS to a folder to keep
// screenshots.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const shots = process.env.PICKUP_SHOTS;
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const ago = (min: number) => new Date(Date.now() - min * 60_000).toISOString();

async function axeBoth(page: Page, where: string, shot: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.waitForTimeout(200);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
    if (shots) await page.screenshot({ path: `${shots}/${shot}-${scheme}.png` });
  }
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), where).toBe(true);
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.addInitScript(() => {
    try {
      localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

const allDay = { days: Array.from({ length: 7 }, () => [{ open: "00:00", close: "23:59" }]) };
const PLACE = { id: "11111111-1111-4111-8111-111111111111", name: "Gina Peanut Plug", address: "14 Allen Avenue, Ikeja", hours: allDay };

/** A person's chat with a business: its shop, and an order to collect. */
async function personChat(page: Page, place: Record<string, unknown>, delivery: boolean) {
  const sent: Record<string, unknown>[] = [];
  const chat = {
    id: "c1", business: "b1", name: "Gina Peanut Plug", last: "Yes", last_at: ago(1), last_mine: false, unread: 0, muted: false, archived: false,
    blocked: false, blocked_you: false, offers: "no", ask_offers: false, hours: { open: true, line: "Open now" }, typing: false,
  };
  const step = (name: string, i: number) => ({ stage: ["awaiting", "working", "ready", "done"][i], name, done: i <= 2, ...(i === 2 ? { now: true } : {}), ...(i <= 2 ? { at: ago(20) } : {}) });
  const card = {
    type: "order", reference: "GI-8KD2PM", title: "Order GI-8KD2PM", line: "1 × Roasted Peanuts", status: "accepted", total_kobo: 450_000, paid_kobo: 450_000, due_kobo: 0,
    order: { stage: "ready", name: "Ready", line: "Ready for pickup", steps: ["Accepted", "Preparing", "Ready", "Collected"].map(step), ...(place.address ? { pickup_from: place } : {}) },
  };
  // Whatever else You reads is not there (never signed out by it).
  await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route("**/v1/me/chats/c1/tools", (r) => r.fulfill(json({ tools: [] })));
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", (r) =>
    r.fulfill(
      json({
        tenant_id: null, personal: true, roles: [], permissions: [], auth_method: "phone", businesses: [],
        user: { id: "0192e2e0-0000-7000-8000-00000000a001", email: "person+pf@phone.taskiem.invalid", email_placeholder: true, name: "Tolu Ade", phone: "+2348031234567" },
      }),
    ),
  );
  await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "+234 803 ••• 4567" })));
  await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
  await page.route("**/v1/me/push/key", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.route(/\/v1\/me\/chats(\?|$)/, (r) => r.fulfill(json({ chats: [chat], unread: 0 })));
  await page.route(/\/v1\/me\/conversations(\?|$)/, (r) => r.fulfill(json({ chats: [{ ...chat, kind: "business", business_id: "b1" }], unread: 0, requests: 0 })));
  await page.route("**/v1/me/chats/c1", (r) => r.fulfill(json(chat)));
  await page.route("**/v1/me/chats/c1/messages", (r) =>
    r.fulfill(json({ messages: [{ id: "m1", mine: true, kind: "card", body: card.title, card, read_at: ago(4), created_at: ago(5) }], more: false })),
  );
  await page.route("**/v1/me/chats/c1/read", (r) => r.fulfill({ status: 204 }));
  await page.route("**/v1/me/chats/c1/shop", (r) =>
    r.fulfill(json({ items: [{ id: "i1", name: "Roasted Peanuts", price_kobo: 450_000, available: true }], open: true, pickup: true, delivery, zones: [], payment: "after_accept", pickup_places: [place] })),
  );
  await page.route("**/v1/me/addresses", (r) => r.fulfill(json({ addresses: [] })));
  await page.route("**/v1/me/chats/c1/orders", (r) => {
    if (r.request().method() !== "POST") return r.fulfill(json({ orders: [] }));
    sent.push(r.request().postDataJSON() as Record<string, unknown>);
    return r.fulfill(json({ order: { reference: "GI-2", kind: "app", status: "sent", summary: "1 × Roasted Peanuts", total_kobo: 450_000, due_kobo: 0, pay: false, created_at: ago(0) } }, 201));
  });
  await page.goto("/you/chats/c1");
  return sent;
}

async function toCheckout(page: Page) {
  await page.getByTestId("person-tools-button").click();
  await page.getByTestId("person-tool-shop").click();
  const shop = page.getByTestId("shop");
  await shop.getByRole("button", { name: "Add Roasted Peanuts to the bag" }).click();
  await shop.getByTestId("shop-bag-bar").click();
  await shop.getByTestId("shop-checkout").click();
  return page.getByTestId("shop-sheet");
}

test("the customer: one place is said, not chosen, and the order's card says it with Directions", async ({ page }) => {
  test.setTimeout(120_000);
  const sent = await personChat(page, PLACE, true);
  const card = page.getByTestId("app-card");
  await expect(card.getByTestId("order-card-pickup")).toContainText("Pick up from Gina Peanut Plug");
  await expect(card.getByTestId("order-card-pickup")).toContainText("14 Allen Avenue, Ikeja · Open");
  await expect(card.getByTestId("order-card-where")).toHaveCount(0);
  await expect(card.getByRole("link", { name: "Directions to Gina Peanut Plug" })).toHaveAttribute("href", "https://www.google.com/maps/dir/?api=1&destination=14%20Allen%20Avenue%2C%20Ikeja");
  await axeBoth(page, "the order's card, to collect", "order-card");

  const sheet = await toCheckout(page);
  await sheet.getByTestId("shop-way").getByRole("radio", { name: "Pickup" }).check();
  const at = sheet.getByTestId("shop-pickup-at");
  await expect(at).toContainText("Pick up from");
  await expect(at).toContainText("14 Allen Avenue, Ikeja · Open");
  await expect(at.getByRole("radio")).toHaveCount(0);
  await axeBoth(page, "checkout, one place", "checkout-one");
  await sheet.getByTestId("shop-place").click();
  await expect(sheet.getByTestId("shop-done")).toBeVisible();
  expect(sent[0]?.fulfilment).toBe("pickup");
  expect(sent[0]?.pickup_place_id).toBeUndefined();
});

test("the customer: no address yet, the business says it in the chat, and the order goes", async ({ page }) => {
  test.setTimeout(120_000);
  const sent = await personChat(page, { id: PLACE.id, name: PLACE.name }, false);
  await expect(page.getByTestId("order-card-pickup")).toHaveCount(0);
  const sheet = await toCheckout(page);
  await expect(sheet.getByTestId("shop-pickup-at")).toContainText("Gina Peanut Plug will tell you here in the chat where to collect it.");
  await axeBoth(page, "checkout, no address", "checkout-none");
  await sheet.getByTestId("shop-place").click();
  await expect(sheet.getByTestId("shop-done")).toBeVisible();
  expect(sent).toHaveLength(1);
});

test("the business: Pickup needs an address; Taskiem and an order's card ask for one", async ({ page }) => {
  test.setTimeout(180_000);
  const must = async (r: Promise<{ status(): number; text(): Promise<string>; json(): Promise<unknown> }>, want: number) => {
    const got = await r;
    expect(got.status(), await got.text()).toBe(want);
    return (await got.json().catch(() => ({}))) as Record<string, unknown>;
  };
  const req = page.request;
  await must(req.post("/v1/signup", { headers: H, data: { tenant: `Gina ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@pickup.test`, name: "Gina", password: "correct horse battery" } }), 201);
  await must(req.put("/v1/settings/areas", { headers: H, data: { areas: { storefront: true, orders: true } } }), 200);
  await req.put("/v1/settings/chat-tools", { headers: H, data: { chat_tools: true } });
  await must(req.put("/v1/storefront", { headers: H, data: { slug: `gina-${letters()}`, draft: { name: "Gina Peanut Plug", area: "Ikeja" } } }), 200);
  const made = await must(req.post("/v1/templates/storefront-order/instantiate", { headers: H, data: { params: {}, name: "Orders" } }), 201);
  await must(req.post(`/v1/workflows/${String(made.id)}/versions/1/publish`, { headers: H }), 200);

  await page.goto("/storefront#sf-form-order");
  const form = page.locator("article.sf-form").filter({ has: page.locator("#sf-form-order") });
  await form.getByRole("switch", { name: "Show this form on your page" }).check();
  await form.getByRole("checkbox", { name: "Pickup" }).check();
  const box = form.getByTestId("sf-pickup-address");
  await expect(box).toBeVisible();
  await expect(form).toContainText("Customers see this before they order.");
  await expect(form).toContainText("Add the address customers collect from.");
  await form.scrollIntoViewIfNeeded();
  await axeBoth(page, "the order form, Pickup ticked", "form");
  // The server says the same to anyone who asks it.
  const refused = await req.put("/v1/storefront/actions/order", { headers: H, data: { enabled: true, payment: "after_accept", options: { pickup: true } } });
  expect(refused.status()).toBe(400);
  expect(await refused.text()).toContain("Add the address customers collect from.");
  await box.fill("14 Allen Avenue, Ikeja");
  await form.getByRole("button", { name: /^Save/ }).click();
  await expect(form.getByRole("status")).toContainText("Saved");
  expect((await must(req.get("/v1/order-pickup-address"), 200)).address).toBe("14 Allen Avenue, Ikeja");
  await page.reload();
  await expect(page.getByTestId("sf-pickup-address")).toHaveValue("14 Allen Avenue, Ikeja");

  // The Taskiem chat, for a business that offered pickup before.
  const order = { reference: "GI-8KD2PM", customer: "Tolu", items: "1 Roasted Peanuts", fulfilment: "pickup", total_kobo: 450_000, payment: "after_accept", paid: true, status: "accepted", stage: "working", next: "ready" };
  const message = (v: object) => ({ id: "p1", channel: "web", inbound: false, kind: "page_order", created_at: ago(3), text: JSON.stringify(v) });
  const later: unknown[] = [];
  const saved: unknown[] = [];
  await page.route("**/v1/taskiem-chat", (r) => (r.request().method() === "GET" ? r.fulfill(json({ messages: [message({ ...order, address_missing: PLACE.id })] })) : r.fallback()));
  await page.route("**/v1/taskiem-chat/page-orders/p1", (r) => r.fulfill(json({ message: message(order) })));
  await page.route("**/v1/chat-alerts", (r) =>
    r.fulfill(json({ alerts: later.length ? [] : [{ key: "pickup_address", kind: "pickup_address", at: ago(1), title: "Where do customers collect?", line: "You offer pickup, but customers can’t see an address." }] })),
  );
  await page.route("**/v1/chat-alerts/later", (r) => (later.push(r.request().postDataJSON()), r.fulfill({ status: 204 })));
  await page.route("**/v1/order-pickup-address*", (r) => {
    if (r.request().method() === "GET") return r.fulfill(json({ address: "14 Allen Avenue, Ikeja", from_shop_page: true, waiting: 1, places: 1 }));
    saved.push(r.request().postDataJSON());
    return r.fulfill(json({ told: 1, places: [] }));
  });
  await page.goto("/chat?with=taskiem");
  const card = page.getByTestId("page-order-card");
  await expect(card.getByTestId("page-order-address")).toContainText("Tolu doesn’t know where to collect it");
  await expect(card.getByRole("button", { name: /It.s ready/ })).toBeVisible();
  const ask = page.getByTestId("chat-alert");
  await expect(ask).toContainText("Where do customers collect?");
  await axeBoth(page, "Taskiem asks where customers collect", "chat");
  await card.scrollIntoViewIfNeeded();
  await axeBoth(page, "the order whose customer does not know where", "business-card");
  await card.getByRole("button", { name: /^Add address/ }).click();
  const sheet = page.getByTestId("pickup-address-sheet");
  await expect(sheet.getByTestId("pickup-address")).toHaveValue("14 Allen Avenue, Ikeja");
  await expect(sheet).toContainText("From your shop page. Change it if they collect somewhere else.");
  await axeBoth(page, "where customers collect", "sheet");
  await sheet.getByRole("button", { name: "Save and tell 1 customer" }).click();
  await expect(page.getByText("Address saved. 1 customer told where to collect")).toBeVisible();
  expect(saved).toEqual([{ address: "14 Allen Avenue, Ikeja", place_id: PLACE.id }]);
  await expect(card.getByTestId("page-order-address")).toHaveCount(0);
  await ask.getByRole("button", { name: "Close: Where do customers collect?" }).click();
  await expect(ask).toHaveCount(0);
  expect(later).toEqual([{ key: "pickup_address" }]);
});
