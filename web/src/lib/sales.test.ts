import { describe, expect, it } from "vitest";
import {
  byMonth,
  chatRoute,
  docOpen,
  emptySide,
  emptyWords,
  invoicedWords,
  landingSide,
  progressWords,
  saleDo,
  saleEnd,
  saleHero,
  saleRefs,
  salesNote,
  salesQuery,
  salesRoute,
  saleStages,
  saleState,
  salesSub,
  salesTiles,
  salesTitle,
  saleWhen,
  saleWhere,
  seeInChat,
  stepBox,
  stepDone,
  type Sale,
  type SalePage,
  type SalesList,
  type SaleStep,
  type SaleStepDoc,
  type SaleTotals,
} from "./sales";

const totals = (sales = 0, sold = 0): SaleTotals => ({
  sales,
  sold_kobo: sold,
  paid_kobo: 0,
  receipts: 0,
  owed_kobo: 0,
  owed_sales: 0,
  credit_kobo: 0,
  credit_notes: 0,
});
const sale = (id: string, at: string, extra: Partial<Sale> = {}): Sale => ({
  id,
  kind: "order",
  references: ["P-1"],
  what: "1 × Ear Cleaner",
  at,
  amount_kobo: 2_500_000,
  paid_kobo: 0,
  left_kobo: 2_500_000,
  state: "to_pay",
  receipts: 0,
  ...extra,
});
const list = (side: "seller" | "buyer", rows: Sale[], n = rows.length, since?: string): SalesList => ({
  side,
  title: side === "buyer" ? "Purchases from ismarty" : "Sales to ismarty",
  title_party: "ismarty",
  since,
  totals: totals(n, n * 1000),
  sales: rows,
  more: false,
});

describe("the side a link both ways opens on", () => {
  const sold = list("seller", [sale("s1", "2026-11-11T09:00:00Z")]);
  const bought = list("buyer", [sale("p1", "2026-12-13T09:00:00Z")]);
  it("only purchases: Purchases; only sales: Sales", () => {
    expect(landingSide(list("seller", []), bought)).toBe("buyer");
    expect(landingSide(sold, list("buyer", []))).toBe("seller");
  });
  it("both: the side with the newest activity", () => {
    expect(landingSide(sold, bought)).toBe("buyer");
    expect(landingSide(list("seller", [sale("s2", "2026-12-14T09:00:00Z")]), bought)).toBe("seller");
  });
  it("neither, a tie, or a side not read: the sales, or the side that was read", () => {
    expect(landingSide(list("seller", []), list("buyer", []))).toBe("seller");
    expect(landingSide(null, bought)).toBe("buyer");
    expect(landingSide(list("seller", [sale("s", "2026-12-13T09:00:00Z")]), bought)).toBe("seller");
  });
  it("a cancelled sale counts in no total but is something to see", () => {
    expect(landingSide(list("seller", []), list("buyer", [sale("p", "2026-12-01T00:00:00Z", { state: "cancelled" })], 0))).toBe("buyer");
  });
});

describe("the menu's note and the head", () => {
  it("names only the sides with any, both ways; one way, the count and the figure", () => {
    expect(salesNote(totals(2), totals(3), true)).toBe("2 sales · 3 purchases");
    expect(salesNote(totals(0), totals(3), true)).toBe("3 purchases");
    expect(salesNote(totals(1), totals(0), true)).toBe("1 sale");
    expect(salesNote(null, totals(1), true)).toBe("1 purchase");
    expect(salesNote(totals(0), totals(0), true)).toBe("");
    expect(salesNote(totals(14, 48_650_000))).toBe("14 · ₦486,500");
    expect(salesNote(totals(0))).toBe("");
  });
  it("With ismarty both ways, else the server's title; the line under it", () => {
    const s = list("seller", [sale("s1", "2026-11-11T09:00:00Z")], 2, "2026-11-10T09:00:00Z");
    const b = list("buyer", [sale("p1", "2026-12-13T09:00:00Z")], 3, "2026-12-02T09:00:00Z");
    expect(salesTitle(b, true)).toBe("With ismarty");
    expect(salesTitle(b, false)).toBe("Purchases from ismarty");
    expect(salesSub(b, true, s, b)).toBe("2 sales · 3 purchases since November 2026");
    expect(salesSub(s, false)).toBe("2 sales since November 2026");
    expect(emptySide("seller", "ismarty")).toBe("No sales to ismarty yet");
    expect(emptySide("buyer", "ismarty")).toBe("No purchases from ismarty yet");
  });
  it("the tiles of each side", () => {
    const t = { ...totals(3, 6_100_000), paid_kobo: 4_400_000, receipts: 2, owed_kobo: 1_700_000, owed_sales: 1 };
    expect(salesTiles("buyer", t).map((x) => `${x.label} ${x.value} ${x.line}`)).toEqual([
      "Bought ₦61,000 3 purchases",
      "You paid ₦44,000 2 receipts",
      "You still owe ₦17,000 1 bill",
      "Your credit with them ₦0 0 credit notes",
    ]);
    expect(salesTiles("seller", t).map((x) => x.label)).toEqual(["Sold", "Paid", "Still owed", "Their credit with you"]);
    expect(salesTiles("seller", t)[2]?.warn).toBe(true);
  });
});

describe("the rows", () => {
  it("their state, a purchase's references, months, nothing found", () => {
    expect(saleState({ state: "part_paid", left_kobo: 1_700_000 })).toEqual({ words: "₦17,000 left", tone: "warn" });
    expect(saleState({ state: "paid", left_kobo: 0 }).words).toBe("Paid");
    expect(saleRefs({ kind: "order", references: ["PO-0012", "INV-0001"] }, "buyer")).toBe("PO-0012 · their INV-0001");
    expect(saleRefs({ kind: "invoice", references: ["INV-0003"] }, "buyer")).toBe("their INV-0003");
    expect(saleRefs({ kind: "order", references: ["P-1", "INV-4"] }, "seller")).toBe("P-1 · INV-4");
    expect(byMonth([sale("a", "2026-12-13T09:00:00Z"), sale("b", "2026-12-02T09:00:00Z"), sale("c", "2026-11-30T23:30:00Z")]).map(([m, l]) => [m, l.length])).toEqual([
      ["December 2026", 3],
    ]);
    expect(emptyWords("paid", "")).toBe("Nothing paid yet");
    expect(emptyWords("all", " rice ")).toBe("No sale matches “rice”");
  });
  it("routes: the list keeps the side; See in chat at the message", () => {
    expect(salesRoute({ kind: "link", id: "k1", side: "buyer" }, "p1")).toBe("/chat/link/k1/sales/p1?side=buyer");
    expect(salesRoute({ kind: "customer", id: "c1" })).toBe("/chat/customer/c1/sales");
    expect(salesQuery({ kind: "link", id: "k1", side: "seller" }, { filter: "all", q: " INV ", cursor: "x" })).toBe("/v1/link-chats/k1/sales?side=seller&q=INV&cursor=x");
    expect(salesQuery({ kind: "customer", id: "c1" }, { filter: "paid", summary: true })).toBe("/v1/customer-chats/c1/sales?filter=paid&summary=true");
    expect(chatRoute({ kind: "link", id: "k1" }, "m9")).toBe("/chat?with=k1&msg=m9");
    expect(chatRoute({ kind: "customer", id: "c1" }, "m9")).toBe("/chat?with=c-c1&msg=m9");
    expect(chatRoute({ kind: "customer", id: "c1" })).toBe("/chat?with=c-c1");
  });
});

describe("a sale's page", () => {
  const steps: SaleStep[] = [
    {
      kind: "order",
      at: "2026-12-13T09:02:00Z",
      title: "You ordered",
      message_id: "m1",
      lines: [{ text: "1 × Ear Cleaner", amount_kobo: 2_500_000 }],
      rows: [{ label: "Total", amount_kobo: 2_500_000 }],
      doc: { type: "purchase", id: "po1", number: "PO-0012", label: "Purchase order" },
    },
    {
      kind: "invoice",
      at: "2026-12-13T12:17:00Z",
      title: "ismarty billed you",
      rows: [{ label: "Total", amount_kobo: 2_500_000 }],
      doc: { type: "bill", id: "b1", number: "INV-0001", label: "Their invoice" },
    },
    {
      kind: "payment",
      at: "2026-12-15T13:52:00Z",
      title: "You paid ₦8,000",
      words: "Bank transfer",
      message_id: "m3",
      rows: [{ label: "Still to pay after", amount_kobo: 1_700_000 }],
      doc: { type: "receipt", id: "r1", number: "RCT-2026-0005", label: "Their receipt", pdf_path: "/v1/link-chats/k1/receipts/r1/pdf" },
    },
  ];
  const [order, bill, receipt] = steps as [SaleStep, SaleStep, SaleStep];
  const p = {
    side: "buyer" as const,
    title_party: "ismarty",
    at: "2026-12-13T09:02:00Z",
    state: "part_paid" as const,
    left_kobo: 1_700_000,
    paid_kobo: 800_000,
    amount_kobo: 2_500_000,
    ordered: true,
    invoiced: true,
    paid: "part" as const,
  };
  it("the buyer's words: where, the hero, the end", () => {
    expect(saleWhere(p)).toBe("Purchase from ismarty · 13 Dec");
    expect(saleHero(p)).toMatchObject({ label: "You still owe", amount: 1_700_000, sub: "₦8,000 of ₦25,000 paid", tag: "Part paid" });
    expect(saleEnd(p)).toBe("You still owe ₦17,000");
    expect(saleEnd({ ...p, state: "paid", left_kobo: 0 })).toBe("Paid in full");
    expect(saleEnd({ ...p, side: "seller" })).toBe("ismarty still owes ₦17,000");
    expect(saleEnd({ ...p, state: "cancelled" })).toBe("");
  });
  it("the stages: Ordered, Billed, Part paid; the seller's Invoiced", () => {
    expect(saleStages(p).map((s) => `${s.label} ${s.fill}`)).toEqual(["Ordered 1", "Billed 1", "Part paid 0.5"]);
    expect(saleStages({ ...p, side: "seller", ordered: false, invoiced: false, paid: "none" }).map((s) => s.label)).toEqual(["No order", "Not invoiced", "Not paid"]);
    expect(saleStages({ ...p, state: "cancelled" })[2]?.label).toBe("Cancelled");
  });
  it("each box: the document's own row first, the lines, a total under its lines left out", () => {
    expect(stepBox(p, order)).toEqual([
      { label: "Purchase order", value: "PO-0012" },
      { label: "1 × Ear Cleaner", value: "₦25,000" },
    ]);
    expect(stepBox(p, bill)).toEqual([
      { label: "Their invoice", value: "INV-0001" },
      { label: "Total", value: "₦25,000" },
    ]);
    expect(stepBox(p, receipt)[0]).toEqual({ label: "Their receipt", value: "RCT-2026-0005" });
  });
  it("View opens the web's own pages, else the PDF", () => {
    expect(docOpen("buyer", order.doc as SaleStepDoc)).toEqual({ words: "View purchase order", to: "/purchases/po1" });
    expect(docOpen("buyer", bill.doc as SaleStepDoc)).toEqual({ words: "View bill", to: "/bills/b1" });
    expect(docOpen("buyer", receipt.doc as SaleStepDoc)).toEqual({ words: "View receipt", href: "/v1/link-chats/k1/receipts/r1/pdf" });
    expect(docOpen("seller", { type: "order", id: "o1", number: "P-H2K9W1" }).to).toBe("/storefront/orders/P-H2K9W1");
    expect(docOpen("seller", { type: "invoice", id: "i1", number: "INV-7" }).to).toBe("/invoices/i1");
  });
  it("done marks, the times in Lagos, See in chat at the newest message", () => {
    expect(steps.map(stepDone)).toEqual([true, true, true]);
    expect(stepDone({ kind: "invoice", at: "", title: "", state: "not_sent" })).toBe(false);
    expect(stepDone({ kind: "payment", at: "", title: "", doc: { type: "receipt", id: "r", number: "R", voided: true } })).toBe(false);
    expect(saleWhen("2026-12-15T13:52:00Z")).toBe("15 Dec, 14:52");
    expect(progressWords({ status: "received", at: "2026-12-10T20:02:00Z" }, true)).toBe("Placed");
    expect(progressWords({ status: "accepted", at: "2026-12-10T20:10:00Z" }, false)).toBe("Accepted 21:10");
    expect(seeInChat(steps)).toBe("m3");
  });
});

describe("the sale's next thing to do", () => {
  const page = (actions: SalePage["actions"]) =>
    ({ ...sale("s1", "2026-11-11T09:00:00Z"), title_party: "Bola", steps: [{ kind: "invoice", at: "", title: "", doc: { type: "invoice", id: "i1", number: "INV-7" } }], actions }) as unknown as SalePage;
  it("sends, reminds or invoices as the server says, each asked first", () => {
    const path = "/v1/invoices/i1/send";
    expect(saleDo(page({ send: { invoice_id: "i1", path } }))).toMatchObject({ label: "Send invoice", path, title: "Send INV-7 to Bola?", body: "₦25,000 is left to pay." });
    expect(saleDo(page({ remind: { invoice_id: "i1", path } }))).toMatchObject({ label: "Remind them", path, title: "Send INV-7 to Bola again?", ok: "Send again" });
    expect(saleDo(page({ invoice_order: { order_reference: "P-1", path: "/v1/storefront/orders/P-1/invoice" } }))).toMatchObject({
      label: "Invoice this order",
      path: "/v1/storefront/orders/P-1/invoice",
      title: "Invoice order P-1?",
    });
    expect(saleDo(page({}))).toBeUndefined();
    expect(saleDo(page(undefined))).toBeUndefined();
  });
  it("says when an invoice was made and did not go", () => {
    expect(invoicedWords({ invoice: { number: "INV-8" }, sent: true })).toBe("Invoice INV-8 sent");
    expect(invoicedWords({ invoice: { number: "INV-8" }, sent: false, problem: "no phone" })).toBe("Invoice INV-8 made but not sent: no phone. Send it from the sale.");
  });
});
