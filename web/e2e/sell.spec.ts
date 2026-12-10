import { expect, test, type Browser, type Page, type Route } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { axe, describe } from "./a11y";

// The counter (docs/spec/counter.md §5, §6; C0 and C1): a cashier sells one
// buyer after another without leaving the screen; a handheld scanner's
// typing is a scan and never search text; a barcode the shop does not know
// is taught to an item; a price is a manager's to change. The shop's
// answers are given here (api/counter_test.go reads the real ones).
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const PASSWORD = "correct horse battery";
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}

/** A member of a new shop with a role, signed in on a page of their own. */
async function member(browser: Browser, role: string, viewport = { width: 390, height: 844 }): Promise<Page> {
  const owner = await (await browser.newContext({ viewport })).newPage();
  const ownerEmail = `${letters()}-${Math.random().toString(36).slice(2, 8)}@sell.test`;
  const r = await owner.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Supermarket ${letters()}`, email: ownerEmail, name: "Ada Obi", password: PASSWORD },
  });
  expect(r.status(), await r.text()).toBe(201);
  sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('${ownerEmail}')`);
  if (role === "owner") return owner;
  const email = `${role}-${letters()}-${Math.random().toString(36).slice(2, 6)}@sell.test`;
  const added = await owner.request.post("/v1/members", { headers: H, data: { email, password: PASSWORD, roles: [role] } });
  expect(added.status(), await added.text()).toBe(201);
  const page = await (await browser.newContext({ viewport })).newPage();
  const login = await page.request.post("/v1/auth/login", { headers: H, data: { email, password: PASSWORD } });
  expect(login.status(), await login.text()).toBe(200);
  return page;
}

const ITEMS = [
  { id: "1", name: "Indomie Chicken 70g", available: true, stock: 48, price_kobo: 25000, code: "6151100050014" },
  { id: "2", name: "Peak Milk tin 160g", available: true, stock: 30, price_kobo: 70000, code: "6156000061122" },
  { id: "3", name: "Closeup Toothpaste", available: true, stock: 2, price_kobo: 150000, code: "6160000890013" },
  { id: "4", name: "Kings Vegetable Oil 1L", available: true, stock: 11, price_kobo: 420000 },
  { id: "5", name: "Pure water, sachet", available: true, stock: 200, price_kobo: 5000 },
];

/** Answers the counter's routes; sent holds what the page asked to save. */
async function shop(page: Page, may: { price: boolean; credit: boolean; add_item: boolean }) {
  const sent: { url: string; method: string; body: Record<string, unknown> }[] = [];
  const keep = (r: Route) => sent.push({ url: r.request().url(), method: r.request().method(), body: r.request().postDataJSON() ?? {} });
  await page.route("**/v1/counter", (r) =>
    r.fulfill(json({ keeps_stock: true, items: ITEMS, top: ["5", "1"], may, account: { name: "Ada Supermarket", number: "0123456789", bank: "Moniepoint" } })),
  );
  await page.route("**/v1/counter/customers?*", (r) =>
    r.fulfill(json({ customers: [{ key: "book:1", name: "Mama Chidi", phone: "…4567", owes_kobo: 1250000 }] })),
  );
  await page.route("**/v1/stock/items/*", (r) => (keep(r), r.fulfill(json({ item: {} }))));
  await page.route("**/v1/stock/sales", (r) => {
    keep(r);
    const b = r.request().postDataJSON() as { lines: { item_id: string; quantity: number; price_kobo?: number }[]; paid_how: string; tendered_kobo?: number };
    const lines = b.lines.map((l) => {
      const it = ITEMS.find((x) => x.id === l.item_id);
      const price = l.price_kobo ?? it?.price_kobo ?? 0;
      return { item_id: l.item_id, item: it?.name ?? "", quantity: l.quantity, price_kobo: price, line_kobo: price * l.quantity };
    });
    const amount = lines.reduce((n, l) => n + l.line_kobo, 0);
    return r.fulfill(
      json(
        {
          sale: {
            id: "s", reference: "S-7QX4KD", lines, amount_kobo: amount, paid_how: b.paid_how, via: "counter", by: "user:x", sold_at: new Date().toISOString(),
            status: b.paid_how === "cash" ? "recorded" : b.paid_how === "credit" ? "credit" : "waiting",
            tendered_kobo: b.tendered_kobo,
            short: lines.some((l) => l.item_id === "3" && l.quantity > 2) ? ["Closeup Toothpaste"] : undefined,
          },
        },
        201,
      ),
    );
  });
  // A receipt: its link, and sending it (api/sale_receipt_test.go reads the real ones).
  await page.route("**/v1/stock/sales/s/receipt", (r) => r.fulfill(json({ receipt: RECEIPT, url: "https://app.taskiem.test/receipt/abc.def" })));
  await page.route("**/v1/stock/sales/s/receipt/send", (r) => {
    keep(r);
    const b = r.request().postDataJSON() as { how: string };
    return r.fulfill(json({ sent: b.how, to: "•••• 4567", open: b.how === "whatsapp" ? "about:blank#whatsapp" : undefined }));
  });
  return sent;
}

const RECEIPT = {
  business: "Ada Supermarket",
  reference: "S-7QX4KD",
  sold_at: "2026-12-10T09:05:00Z",
  lines: [
    { item: "Indomie Chicken 70g", quantity: 2, price_kobo: 25000, line_kobo: 50000 },
    { item: "Peak Milk tin 160g", quantity: 1, price_kobo: 70000, line_kobo: 70000 },
  ],
  amount_kobo: 120000,
  paid_how: "cash",
  paid: "paid",
  tendered_kobo: 200000,
  change_kobo: 80000,
  sold_by: "Chi Okafor",
};

/** A handheld scanner: the code's keys a few milliseconds apart, then Enter. */
async function scanner(page: Page, code: string) {
  await page.keyboard.type(code, { delay: 4 });
  await page.keyboard.press("Enter");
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

test("a cashier sells three buyers in a row without leaving the screen", async ({ browser }) => {
  const page = await member(browser, "cashier");
  const sent = await shop(page, { price: false, credit: false, add_item: false });
  await page.goto("/sell");
  await expect(page.getByRole("heading", { name: "Sell", level: 1 })).toBeVisible();
  // The most sold lead; nothing yet.
  await expect(page.getByTestId("sell-top").first()).toContainText("Pure water");
  await expect(page.getByTestId("sell-pay")).toBeDisabled();
  await axeBoth(page, "the counter, empty");

  // Buyer one: a scanner reads Indomie twice and milk once, into the search
  // box's focus; none of it is search text. Cash, with ₦2,000 given.
  await page.getByTestId("sell-search").click();
  await scanner(page, "6151100050014");
  await scanner(page, "6151100050014");
  await scanner(page, "6156000061122");
  await expect(page.getByTestId("sell-search")).toHaveValue("");
  await expect(page.getByTestId("sell-heard")).toBeVisible();
  await expect(page.getByTestId("sell-row")).toHaveCount(2);
  await expect(page.getByTestId("sell-row").first()).toContainText("₦500");
  await expect(page.getByTestId("sell-count")).toHaveText("3 items");
  await expect(page.getByTestId("sell-total")).toHaveText("₦1,200");
  await axeBoth(page, "the counter, with a sale");
  await page.getByTestId("sell-pay").click();
  await page.getByTestId("sell-how-cash").click();
  await page.getByTestId("sell-given").fill("2000");
  await expect(page.getByTestId("sell-change")).toContainText("₦800");
  await axeBoth(page, "cash");
  await page.getByTestId("sell-record").click();
  await expect(page.getByTestId("sell-sold")).toContainText("Sold");
  await expect(page.getByTestId("sell-sold")).toContainText("Change");
  await expect(page.getByTestId("sell-sold")).toContainText("₦800");
  await axeBoth(page, "sold");
  // The buyer wants a receipt: their number, typed once, as a text message.
  await page.getByTestId("sell-receipt").click();
  await expect(page.getByTestId("sell-receipt-text")).toBeDisabled();
  await page.getByTestId("sell-receipt-phone").fill("0803 123 4567");
  await axeBoth(page, "send a receipt");
  await page.getByTestId("sell-receipt-text").click();
  await expect(page.getByTestId("sell-receipt-said")).toContainText("Sent to •••• 4567 as a text message.");
  expect(sent.at(-1)).toMatchObject({ method: "POST", body: { phone: "0803 123 4567", how: "sms" } });
  await page.getByTestId("sell-receipt-sheet").getByRole("button", { name: "Close" }).click();
  expect(sent.find((x) => x.url.endsWith("/v1/stock/sales"))?.body).toMatchObject({ paid_how: "cash", via: "counter", tendered_kobo: 200000, expect_kobo: 120000, lines: [{ item_id: "1", quantity: 2 }, { item_id: "2", quantity: 1 }] });

  // Buyer two: a scan starts the next sale; sold short is said before, and
  // the sale still goes through, by transfer.
  await scanner(page, "6160000890013");
  await expect(page.getByTestId("sell-sold")).toHaveCount(0);
  await page.getByTestId("sell-search").fill("water");
  await page.getByTestId("sell-result").click();
  await scanner(page, "6160000890013");
  await scanner(page, "6160000890013");
  await expect(page.getByTestId("sell-row").first()).toContainText("Only 2 in stock");
  await page.getByTestId("sell-pay").click();
  await page.getByTestId("sell-how-transfer").click();
  await expect(page.getByTestId("sell-transfer")).toContainText("0123456789");
  await page.getByTestId("sell-record").click();
  await expect(page.getByTestId("sell-sold")).toContainText("Waiting for it to come in");
  await expect(page.getByTestId("sell-sold")).toContainText("More Closeup Toothpaste sold than the stock showed");

  // Buyer three: by search, on the terminal. A price is not a cashier's to
  // change, nor credit theirs to give.
  await page.getByTestId("sell-next").click();
  await page.getByTestId("sell-search").fill("oil");
  await page.getByTestId("sell-result").click();
  await page.getByRole("button", { name: /Price of Kings Vegetable Oil 1L/ }).click();
  await expect(page.getByTestId("sell-price")).toContainText("Only a manager can change a price");
  await page.getByTestId("sell-price").getByRole("button", { name: "OK" }).click();
  await page.getByTestId("sell-pay").click();
  await page.getByTestId("sell-how-credit").click();
  await expect(page.getByTestId("sell-credit")).toContainText("Only a manager can sell on credit here");
  await page.getByTestId("sell-credit").getByRole("button", { name: "Another way to pay" }).click();
  await page.getByTestId("sell-how-pos").click();
  await page.getByTestId("sell-record").click();
  await expect(page.getByTestId("sell-sold")).toContainText("Terminal");
  expect(sent.filter((s) => s.url.endsWith("/v1/stock/sales"))).toHaveLength(3);
});

test("a manager teaches a barcode, changes a price and sells on credit", async ({ browser }) => {
  const page = await member(browser, "shift_manager", { width: 1280, height: 800 });
  const sent = await shop(page, { price: true, credit: true, add_item: true });
  await page.goto("/sell");
  await expect(page.getByTestId("sell-top").first()).toBeVisible();

  // A code nobody has: which item is it? Picked, it is saved and sold.
  await scanner(page, "6159000077410");
  await expect(page.getByTestId("sell-unknown")).toContainText("This barcode is new. Which item is it?");
  await axeBoth(page, "a new barcode");
  await page.getByTestId("sell-teach").filter({ hasText: "Kings Vegetable Oil" }).click();
  await expect(page.getByTestId("sell-note")).toContainText("Barcode saved");
  await expect(page.getByTestId("sell-row")).toContainText("Kings Vegetable Oil 1L");
  expect(sent.at(-1)).toMatchObject({ method: "PATCH", body: { code: "6159000077410" } });
  expect(sent.at(-1)?.url).toMatch(/\/v1\/stock\/items\/4$/);
  // Scanned again: no question.
  await scanner(page, "6159000077410");
  await expect(page.getByTestId("sell-unknown")).toHaveCount(0);
  await expect(page.getByTestId("sell-count")).toHaveText("2 items");

  // The price, changed: the listed one stays beside it.
  await page.getByRole("button", { name: /Price of Kings Vegetable Oil 1L/ }).click();
  await page.getByTestId("sell-price").getByRole("textbox").fill("4000");
  await page.getByTestId("sell-price").getByRole("button", { name: "Save price" }).click();
  await expect(page.getByTestId("sell-total")).toHaveText("₦8,000");
  await expect(page.getByTestId("sell-row")).toContainText("₦4,200");

  // On credit, to a customer the name finds.
  await page.getByTestId("sell-pay").click();
  await page.getByTestId("sell-how-credit").click();
  await page.getByTestId("sell-who").fill("mama");
  await expect(page.getByTestId("sell-customer")).toContainText("Owes ₦12,500");
  await axeBoth(page, "on credit");
  await page.getByTestId("sell-customer").click();
  await expect(page.getByTestId("sell-sold")).toContainText("Mama Chidi");
  expect(sent.at(-1)?.body).toMatchObject({ paid_how: "credit", customer: { key: "book:1" }, lines: [{ item_id: "4", quantity: 2, price_kobo: 400000 }] });

  // A browser with no barcode reader of its own says so.
  await page.evaluate(() => delete (window as unknown as Record<string, unknown>).BarcodeDetector);
  await page.getByTestId("sell-scan").click();
  await expect(page.getByTestId("sell-note")).toContainText("cannot read barcodes with its camera");
});

test("a buyer opens the receipt by its link alone, signed out", async ({ browser }) => {
  const page = await (await browser.newContext({ viewport: { width: 390, height: 844 } })).newPage();
  await page.route("**/v1/sale-receipts/abcdefghijklmnopqrstuv.wxyz0123456789", (r) =>
    r.fulfill(json({ receipt: RECEIPT, pdf: "/v1/sale-receipts/abcdefghijklmnopqrstuv.wxyz0123456789/pdf" })),
  );
  await page.route("**/v1/sale-receipts/goneabcdefghijklmnopqrstuv.wxyz", (r) => r.fulfill(json({ error: "not found" }, 404)));
  await page.goto("/receipt/abcdefghijklmnopqrstuv.wxyz0123456789");
  await expect(page.getByRole("heading", { name: "Ada Supermarket", level: 1 })).toBeVisible();
  const card = page.getByTestId("receipt-page");
  await expect(card).toContainText("Receipt S-7QX4KD · 10 Dec 2026, 10:05");
  await expect(card).toContainText("2 × ₦250");
  await expect(page.getByTestId("receipt-total")).toHaveText("₦1,200");
  await expect(card).toContainText("Change");
  await expect(card).toContainText("₦800");
  await expect(card).toContainText("Sold by");
  await expect(card.getByRole("link", { name: "Open it as a PDF" })).toHaveAttribute("href", /\/v1\/sale-receipts\/.+\/pdf$/);
  // Nothing of the shop but the receipt: no menu, no way in.
  await expect(page.getByRole("navigation")).toHaveCount(0);
  await axeBoth(page, "the receipt's page");
  await page.goto("/receipt/goneabcdefghijklmnopqrstuv.wxyz");
  await expect(page.getByTestId("receipt-gone")).toContainText("This receipt is not here");
  await axeBoth(page, "a receipt that is gone");
});
