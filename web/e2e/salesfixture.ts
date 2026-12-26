import { expect, type Page, type Route } from "@playwright/test";

// A chat's sales stood in for (chat-sales.spec.ts, accessibility.spec.ts):
// a business of its own, linked both ways with ismarty, two sales to them
// and three purchases from them, the newest a purchase part paid.

const H = { "X-Taskiem-Request": "1" };
export const K = "0192e2e0-5a1e-7000-8000-00000000000b";
const json = (body: unknown) => ({ status: 200, contentType: "application/json", body: JSON.stringify(body) });

const totals = (sales: number, sold: number, paid = 0, receipts = 0, owed = sold - paid, owedSales = 0) => ({
  sales,
  sold_kobo: sold,
  paid_kobo: paid,
  receipts,
  owed_kobo: owed,
  owed_sales: owedSales,
  credit_kobo: 0,
  credit_notes: 0,
});
const row = (id: string, refs: string[], what: string, at: string, amount: number, state: string, paid = 0) => ({
  id,
  kind: "order",
  references: refs,
  what,
  at,
  amount_kobo: amount,
  paid_kobo: paid,
  left_kobo: state === "cancelled" ? 0 : amount - paid,
  state,
  receipts: paid > 0 ? 1 : 0,
});
const sold = {
  side: "seller",
  title: "Sales to ismarty",
  title_party: "ismarty",
  since: "2026-11-10T09:00:00Z",
  totals: totals(2, 940_000, 0, 0, 940_000, 2),
  sales: [
    row("s1", ["P-NT5A5Y", "INV-0004"], "1 × Habib Youghurt, 1 × Peanuts", "2026-11-11T09:00:00Z", 390_000, "to_pay"),
    row("s2", ["P-BZVH4R", "INV-0005"], "1 × Jollof Rice, 1 × Yam and Egg sauce", "2026-11-10T09:00:00Z", 550_000, "to_pay"),
  ],
  more: false,
  chat: { kind: "link", id: K },
};
const bought = {
  side: "buyer",
  title: "Purchases from ismarty",
  title_party: "ismarty",
  since: "2026-11-20T09:00:00Z",
  totals: totals(3, 6_100_000, 4_400_000, 2, 1_700_000, 1),
  sales: [
    row("p1", ["PO-0012", "INV-0001"], "1 × Ear Cleaner", "2026-12-13T09:02:00Z", 2_500_000, "part_paid", 800_000),
    row("p2", ["PO-0010", "INV-0009"], "2 × Rice 50kg", "2026-12-02T09:00:00Z", 1_800_000, "paid", 1_800_000),
    row("p3", ["PO-0008", "INV-0003"], "Palm oil, 4 kegs", "2026-11-20T09:00:00Z", 1_800_000, "paid", 1_800_000),
  ],
  more: false,
  chat: { kind: "link", id: K },
};
const purchase = {
  ...bought.sales[0],
  side: "buyer",
  title: "Purchase order PO-0012",
  title_party: "ismarty",
  ordered: true,
  invoiced: true,
  paid: "part",
  pdf_path: `/v1/link-chats/${K}/sales/p1/pdf`,
  chat: { kind: "link", id: K },
  actions: {},
  steps: [
    {
      kind: "order",
      at: "2026-12-13T09:02:00Z",
      title: "You ordered",
      message_id: "m1",
      lines: [{ text: "1 × Ear Cleaner", amount_kobo: 2_500_000 }],
      rows: [{ label: "Total", amount_kobo: 2_500_000 }],
      progress: [{ status: "placed", at: "2026-12-13T09:02:00Z" }],
      doc: { type: "purchase", id: "po12", number: "PO-0012", label: "Purchase order", pdf_path: `/v1/link-chats/${K}/sales/p1/order/pdf` },
    },
    {
      kind: "invoice",
      at: "2026-12-13T12:17:00Z",
      title: "ismarty billed you",
      words: "Sent to you · due 20 Dec 2026",
      rows: [{ label: "Total", amount_kobo: 2_500_000 }],
      doc: { type: "bill", id: "b1", number: "INV-0001", label: "Their invoice", pdf_path: `/v1/link-chats/${K}/sales/p1/invoices/b1/pdf` },
    },
    {
      kind: "payment",
      at: "2026-12-15T13:52:00Z",
      title: "You paid ₦8,000",
      words: "Bank transfer, Wema Bank",
      message_id: "m3",
      amount_kobo: 800_000,
      left_kobo: 1_700_000,
      rows: [{ label: "Still to pay after", amount_kobo: 1_700_000 }],
      doc: { type: "receipt", id: "r5", number: "RCT-2026-0005", label: "Their receipt", pdf_path: `/v1/link-chats/${K}/receipts/r5/pdf` },
    },
  ],
};

/** A business of its own, linked both ways with ismarty (stood in for). */
export async function salesStandIn(page: Page) {
  const stamp = String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Ada Kitchen ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@sales.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  const now = new Date().toISOString();
  await page.route(/\/v1\/links$/, (x: Route) =>
    x.request().method() === "GET"
      ? x.fulfill(json({ links: [{ id: K, business: "b-ismarty", name: "ismarty", state: "accepted", role: "both", asked_by_us: true, requested_at: now, expires_at: now }], sent: [] }))
      : x.fallback(),
  );
  await page.route(/\/v1\/link-chats(\?.*)?$/, (x: Route) =>
    x.fulfill(json({ conversations: [{ link: K, business: "b-ismarty", name: "ismarty", state: "active", unread: 0, muted: false, archived: false, pinned: false, typing: false }] })),
  );
  await page.route(new RegExp(`/v1/link-chats/${K}/messages`), (x: Route) => x.fulfill(json({ messages: [] })));
  await page.route(new RegExp(`/v1/link-chats/${K}/sales(\\?.*)?$`), (x: Route) =>
    x.fulfill(json(new URL(x.request().url()).searchParams.get("side") === "buyer" ? bought : sold)),
  );
  await page.route(new RegExp(`/v1/link-chats/${K}/sales/p1(\\?.*)?$`), (x: Route) => x.fulfill(json(purchase)));
}

