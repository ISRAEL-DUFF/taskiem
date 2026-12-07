import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  canRecordSale,
  explainedLine,
  explainedNearLine,
  explainedNearUndone,
  keepSaleKey,
  kindLink,
  kindRows,
  moneySaleProblem,
  moneySaleRequest,
  nameOf,
  newMoneySale,
  newSaleKey,
  offeredSaleDone,
  offeredSaleLine,
  offeredSaleRequest,
  plainRefusal,
  refusalWords,
  saidBy,
  saleAmountKobo,
  saleLine,
  saleLinesKobo,
  saleLinesWords,
  salePath,
  sellable,
  sentBackWords,
  undoneBy,
  type ExplainedNear,
  type InByKind,
  type MoneySaleForm,
} from "./moneyIn";
import type { StockItem } from "./stock";
import { narrowed, txExportPath, txFilter, txParams, txPath } from "./transactions";

// The phase 2 leftovers on the web (docs/spec/money-in-not-for-an-invoice.md,
// "As built: phase 2 leftovers (server)"): Record what was sold, the sale To
// match offers, a family's claim beside explained money, the Sales filter,
// and who said it by name.

const items: StockItem[] = [
  { id: "rice", name: "Rice", available: true, stock: 10, unit: "bag", price_kobo: 3_000_000 },
  { id: "garri", name: "Garri", available: true, stock: 5, unit: "bag" },
  { id: "ankara", name: "Ankara fabric", available: false, stock: 20, unit: "yard", material: true },
  { id: "shoe", name: "Sneakers", available: true, stock: null, choices: [{ name: "Size", values: ["42"] }] },
];

const form = (over: Partial<MoneySaleForm> = {}): MoneySaleForm => ({ ...newMoneySale(), ...over });

describe("Record what was sold", () => {
  it("offers products, not materials nor a product of sizes", () => {
    expect(sellable(items).map((i) => i.id)).toEqual(["rice", "garri"]);
    expect(sellable(null)).toEqual([]);
  });
  it("is offered only with the Stock area on, stock kept, table.edit and naira", () => {
    const yes = { stockArea: true, tableEdit: true, keepsStock: true, items: 2 };
    expect(canRecordSale(yes)).toBe(true);
    expect(canRecordSale({ ...yes, stockArea: false })).toBe(false);
    expect(canRecordSale({ ...yes, tableEdit: false })).toBe(false);
    expect(canRecordSale({ ...yes, keepsStock: false })).toBe(false);
    expect(canRecordSale({ ...yes, items: 0 })).toBe(false);
    expect(canRecordSale({ ...yes, currency: "USD" })).toBe(false);
  });
  it("adds the lines' prices up, the item's price when none is typed", () => {
    const f = form({ lines: [{ item_id: "rice", quantity: "2", price: "" }, { item_id: "garri", quantity: "1", price: "5,000" }] });
    expect(saleLinesKobo(items, f)).toBe(6_500_000);
    expect(saleAmountKobo(items, f)).toBe(6_500_000);
    expect(saleAmountKobo(items, { ...f, amount: "60,000" })).toBe(6_000_000);
    expect(saleLinesKobo(items, form({ lines: [{ item_id: "garri", quantity: "1", price: "" }] }))).toBeNull();
    expect(saleLinesWords(items, f, 10_000_000)).toBe("Leave it empty for ₦65,000, the items' prices. ₦100,000 is left of this payment; the rest can be explained or matched after.");
  });
  it("says why it cannot be recorded", () => {
    const left = 10_000_000;
    expect(moneySaleProblem(items, form(), left)).toBe("Choose the item sold on each line.");
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "two", price: "" }] }), left)).toBe("How many Rice is a whole number, like 2.");
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "0", price: "" }] }), left)).toMatch(/whole number/);
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "1", price: "lots" }] }), left)).toMatch(/price of Rice/);
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "garri", quantity: "1", price: "" }] }), left)).toBe("Garri has no price: give its price, or the amount.");
    // No price is fine when the amount is given.
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "garri", quantity: "1", price: "" }], amount: "4,000" }), left)).toBe("");
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "4", price: "" }] }), left)).toBe("That is more than the ₦100,000 left of this payment. Make the amount smaller, or sell fewer.");
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "1", price: "" }], amount: "-5" }), left)).toMatch(/as naira/);
    expect(moneySaleProblem(items, form({ lines: [{ item_id: "rice", quantity: "1", price: "" }] }), left, "x".repeat(121))).toMatch(/120/);
    expect(moneySaleProblem(items, form({ lines: [] }), left)).toBe("Add what was sold.");
  });
  it("sends the lines, the amount always and the note", () => {
    const f = form({ lines: [{ item_id: "rice", quantity: "2", price: "" }, { item_id: "garri", quantity: "1", price: "4,500" }] });
    expect(moneySaleRequest(items, f, " Walk-in ")).toEqual({
      lines: [
        { item_id: "rice", quantity: 2 },
        { item_id: "garri", quantity: 1, price_kobo: 450_000 },
      ],
      amount_kobo: 6_450_000,
      note: "Walk-in",
    });
    // Part of the money: the amount typed is sent, the prices as they are.
    expect(moneySaleRequest(items, { ...f, amount: "50,000" })).toEqual({
      lines: [
        { item_id: "rice", quantity: 2 },
        { item_id: "garri", quantity: 1, price_kobo: 450_000 },
      ],
      amount_kobo: 5_000_000,
    });
    expect(salePath("e 1")).toBe("/v1/money/entries/e%201/sale");
  });
  it("keeps the key only when no answer came, or a 429 or 5xx", () => {
    expect(keepSaleKey(new ApiError(0, "offline"))).toBe(true);
    expect(keepSaleKey(new ApiError(429, "busy"))).toBe(true);
    expect(keepSaleKey(new ApiError(503, "down"))).toBe(true);
    expect(keepSaleKey(new TypeError("failed to fetch"))).toBe(true);
    expect(keepSaleKey(new ApiError(409, "refused", [], { code: "too_much" }))).toBe(false);
    expect(keepSaleKey(new ApiError(400, "bad"))).toBe(false);
    expect(newSaleKey()).not.toBe(newSaleKey());
  });
  it("says what was recorded, and the sale under its reason", () => {
    const x = { amount_kobo: 6_000_000, what_it_was: "A sale with no invoice", reason: "sale" as const, sale: { id: "s1", reference: "S-7QX4KD", items: "2 bags Rice" } };
    expect(explainedLine(x)).toBe("₦60,000 recorded as sale S-7QX4KD (2 bags Rice): the stock went down. It has left To match. Undo it on the transaction's page.");
    expect(saleLine(x.sale)).toBe("Sale S-7QX4KD: 2 bags Rice");
    expect(saleLine({ ...x.sale, undone_at: "2026-12-07T10:00:00Z" })).toBe("Sale S-7QX4KD: 2 bags Rice. Undone: the stock came back.");
  });
});

describe("the sale To match offers", () => {
  const o = { id: "s9", reference: "S-12", amount_kobo: 9_000_000, items: "2 bags Rice", sold_at: "2026-12-07T09:15:00Z" };
  it("reads as the sale, the same day and amount, and takes it by its id", () => {
    const at = new Date(o.sold_at).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
    expect(offeredSaleLine(o)).toBe(`Sale S-12 (2 bags Rice) — same day, same amount, recorded at ${at}`);
    expect(offeredSaleLine({ ...o, sold_at: "soon" })).toBe("Sale S-12 (2 bags Rice) — same day, same amount, recorded the same day");
    expect(offeredSaleRequest(o)).toEqual({ sale_id: "s9" });
    expect(offeredSaleDone(o)).toBe("₦90,000 matched to sale S-12. It has left To match.");
  });
});

describe("refusals in plain words", () => {
  it("words the sale's codes", () => {
    for (const code of ["stock_off", "key_used", "sale_not_waiting", "not_free"]) expect(refusalWords(code, "sale")).not.toBe("");
    expect(refusalWords("stock_off", "sale")).toMatch(/keeps no stock/);
    expect(refusalWords("sale_not_waiting", "sale")).toMatch(/already paid or matched/);
    expect(refusalWords("not_free", "sale")).toMatch(/not the sale's amount/);
    expect(refusalWords("key_used", "sale")).toMatch(/open it again/);
    // Explaining's codes come back when recording a sale too.
    expect(refusalWords("too_much", "sale")).toMatch(/more than is left/);
    const e = plainRefusal(new ApiError(409, "stock_off", [], { code: "stock_off" }), "sale") as ApiError;
    expect(e.message).toMatch(/keeps no stock/);
  });
});

describe("who said it, by name", () => {
  const names = new Map([["u-2", "Bisi"]]);
  const x = { how: "person" as const, by: "u-3", by_name: "Ada Obi" };
  it("names the member as the server does, you for the one reading", () => {
    expect(saidBy(x, names, "u-1")).toBe("Said by Ada Obi");
    expect(saidBy({ ...x, by: "u-1" }, names, "u-1")).toBe("Said by you");
    expect(saidBy({ how: "person", by: "u-2" }, names, "u-1")).toBe("Said by Bisi");
    expect(saidBy({ how: "person", by: "u-9" }, names)).toBe("Said by a member");
    expect(saidBy({ ...x, by_name: "A member" }, names)).toBe("Said by a member");
    expect(saidBy({ ...x, by: "key:1", by_name: "An API key" }, names)).toBe("Said by an API key");
    expect(saidBy({ ...x, by_name: "  " }, names)).toBe("Said by a member");
    expect(nameOf(undefined, undefined, names)).toBe("a member");
  });
  it("names who undid it and who said it was sent back", () => {
    expect(undoneBy({ undone_by: "u-3", undone_by_name: "Ada Obi" }, names)).toBe("Undone by Ada Obi");
    expect(undoneBy({ undone_by: "system:reversal", undone_by_name: "Taskiem" }, names)).toBe("Undone by Taskiem");
    expect(undoneBy({ undone_by: "u-2" }, names)).toBe("Undone by Bisi");
    expect(undoneBy({}, names)).toBe("Undone");
    expect(sentBackWords({ note: "Sent from my bank", by: "u-3", by_name: "Ada Obi", at: "" }, names)).toBe("Sent back: Sent from my bank, said by Ada Obi");
    expect(sentBackWords({ note: "Sent from my bank", by: "u-1", by_name: "Ada Obi", at: "" }, names, "u-1")).toBe("Sent back: Sent from my bank, said by you");
    expect(sentBackWords({ note: "Sent from my bank", by: "u-3", at: "" })).toBe("Sent back: Sent from my bank");
  });
});

describe("a family's claim beside money someone explained", () => {
  const x: ExplainedNear = {
    id: "x1",
    entry_id: "e1",
    reason: "other",
    words: "Donation",
    amount_kobo: 4_000_000,
    what_it_was: "Donation",
    account: "Other income",
    how: "person",
    by: "u-3",
    by_name: "Ada Bursar",
    at: "2026-12-03T10:00:00Z",
    channel: "paystack/main",
    reference: "TRF-1",
    received_at: "2026-12-03T09:00:00Z",
    entry_amount_kobo: 4_000_000,
  };
  it("says maybe this, when, how it came, and who marked it what", () => {
    expect(explainedNearLine(x)).toBe("Maybe this: ₦40,000 on 3 Dec 2026 via Paystack (main), marked Donation by Ada Bursar");
    expect(explainedNearLine({ ...x, by_name: undefined, by: "u-1" }, new Map(), "u-1")).toMatch(/marked Donation by you$/);
    expect(explainedNearLine({ ...x, how: "recognised", by: "system:own", by_name: "Taskiem" })).toMatch(/by Taskiem$/);
    expect(explainedNearUndone(x)).toBe("Undone: ₦40,000 is back in To match, to match to the student's fees.");
  });
});

describe("the Sales filter", () => {
  const k: InByKind = {
    invoices_and_orders_kobo: 0,
    sales_kobo: 3_000_000,
    owner_money_kobo: 0,
    loans_kobo: 0,
    own_transfers_kobo: 0,
    other_kobo: 0,
    other_by_words: [],
    to_send_back_kobo: 0,
    customer_credit_kobo: 0,
    not_explained_kobo: 0,
  };
  it("Money in by kind's Sales opens every sale in", () => {
    const sales = kindRows(k).find((r) => r.key === "sales");
    expect(sales?.filter).toEqual({ direction: "in", sales: "all" });
    expect(kindLink("/money/transactions?period=week", sales?.filter ?? {})).toBe("/money/transactions?period=week&direction=in&sales=all");
  });
  it("is read from the address, kept in it, sent, and carried by the downloads", () => {
    const f = txFilter(new URLSearchParams("direction=in&sales=all"));
    expect(f.sales).toBe("all");
    expect(narrowed(f)).toBe(true);
    expect(txParams(f)).toEqual({ direction: "in", sales: "all" });
    expect(txPath(f, undefined, new Date("2026-12-07T12:00:00Z"))).toContain("direction=in&sales=all");
    const p = { from: "2026-12-01", to: "2026-12-07" };
    expect(txExportPath(f, p, "csv")).toBe("/v1/money/exports/log?from=2026-12-01&to=2026-12-07&direction=in&sales=all");
    expect(txExportPath(f, p, "pdf")).toBe("/v1/money/exports/log?from=2026-12-01&to=2026-12-07&direction=in&sales=all&format=pdf");
    // Any other value is not the filter (the server refuses it).
    expect(txFilter(new URLSearchParams("sales=yes")).sales).toBeUndefined();
    expect(txParams(txFilter(new URLSearchParams("sales=yes")))).toEqual({});
  });
});
