import { describe, expect, it } from "vitest";
import {
  linesWords,
  sizeParents,
  limitInput,
  limitRequest,
  payProblem,
  cancelAsk,
  purchaseActions,
  shownPurchases,
  purchaseItems,
  purchaseSub,
  purchaseWrong,
  supplierAdded,
  unpriced,
  receiveForm,
  receiveProblem,
  receiveRequest,
  supplierProblem,
  supplierSub,
  deliverToOpen,
  deliverToSub,
  type Purchase,
  type Supplier,
} from "./purchases";

describe("where a purchase is delivered", () => {
  it("can be changed until the supplier has it", () => {
    expect(deliverToOpen({ status: "drafted" })).toBe(true);
    expect(deliverToOpen({ status: "sent", seller_status: null })).toBe(true);
    expect(deliverToOpen({ status: "sent", seller_status: "received" })).toBe(false);
    expect(deliverToOpen({ status: "confirmed", seller_status: "accepted" })).toBe(false);
    expect(deliverToOpen({ status: "cancelled" })).toBe(false);
  });
  it("says whose place it is", () => {
    expect(deliverToSub({ address: "", phone: "", own: false })).toBe("Nowhere set: you pick it up.");
    expect(deliverToSub({ address: "12 Allen Avenue", phone: "+2348031234567", own: false })).toBe("Where your orders usually go");
    expect(deliverToSub({ address: "The farm", phone: "+2348031234567", own: true })).toBe("This order's own place");
  });
});

const po: Purchase = {
  id: "p1",
  reference: "P-K2M9PA",
  supplier_id: "s1",
  supplier: "Dangote Depot",
  lines: [
    {
      item_id: "1",
      item: "Indomie",
      unit: "carton",
      quantity: 46,
      cost_kobo: 850000,
      received: 46,
    },
    {
      item_id: "2",
      item: "Rice",
      unit: "bag",
      quantity: 17,
      cost_kobo: 4000000,
      received: 10,
    },
  ],
  total_kobo: 107100000,
  status: "part_received",
  drafted_by: "user:ada",
  approved_by: "user:ada",
  sent_at: new Date().toISOString(),
  confirmed_at: new Date().toISOString(),
  confirmed_how: "supplier",
  counter: null,
  counter_at: null,
  received_at: null,
  cancelled_at: null,
  received_kobo: 79100000,
  paid_kobo: 0,
  owed_kobo: 79100000,
  created_at: new Date().toISOString(),
};

describe("suppliers", () => {
  it("says where orders reach a supplier and what is owed", () => {
    const s: Supplier = {
      id: "s1",
      name: "Dangote Depot",
      phone: "+2348031234567",
      reached: "sms",
      owed_kobo: 57100000,
      open: 2,
      invited_at: null,
      created_at: "",
      retired_at: null,
    };
    expect(supplierSub(s)).toBe(
      "+2348031234567 · Gets orders by text message until they tap the link · 2 open orders · you owe ₦571,000",
    );
    expect(
      supplierSub({ ...s, reached: "whatsapp", open: 0, owed_kobo: 0 }),
    ).toBe("+2348031234567 · Gets orders on WhatsApp");
  });
  it("checks a supplier's name and phone", () => {
    expect(supplierProblem({ name: "", phone: "", items: [] }, true)).toBe(
      "Give the supplier a name.",
    );
    expect(
      supplierProblem({ name: "Dangote", phone: "12", items: [] }, true),
    ).toContain("mobile number");
    expect(
      supplierProblem(
        { name: "Dangote", phone: "0803 123 4567", items: [] },
        true,
      ),
    ).toBeNull();
    expect(
      supplierProblem({ name: "Dangote", phone: "", items: [] }, false),
    ).toBeNull();
  });
  it("reads the approval limit", () => {
    expect(limitInput({ purchase_limit_kobo: null })).toBe("");
    expect(limitInput({ purchase_limit_kobo: 50000000 })).toBe("500000");
    expect(limitRequest("500,000")).toEqual({ purchase_limit_kobo: 50000000 });
    expect(limitRequest(" ")).toEqual({ purchase_limit_kobo: null });
  });
});

describe("purchase orders", () => {
  it("reads an order in a row", () => {
    expect(purchaseItems(po)).toBe("46 cartons Indomie, 17 bags Rice");
    expect(purchaseSub(po)).toContain(
      "the supplier confirmed · 1 item still to come · owed ₦791,000",
    );
  });
  it("offers what fits the status", () => {
    expect(purchaseActions(po)).toEqual({
      send: false,
      confirm: false,
      receive: true,
      answerDelivery: false,
      pay: true,
      cancel: false,
    });
    expect(purchaseActions({ ...po, status: "drafted" })).toEqual({
      send: true,
      confirm: false,
      receive: false,
      answerDelivery: false,
      pay: false,
      cancel: true,
    });
    // A linked supplier's order is never received by hand: All came or
    // Not all came once it is delivered, on the order's page.
    const linked = { ...po, status: "confirmed" as const, link_id: "l1", seller_status: "accepted" as const };
    expect(purchaseActions(linked)).toMatchObject({ receive: false, answerDelivery: false });
    expect(purchaseActions({ ...linked, seller_status: "delivered" })).toMatchObject({ receive: false, answerDelivery: true });
    expect(purchaseActions({ ...linked, status: "received", seller_status: "delivered" })).toMatchObject({ receive: false, answerDelivery: false });
    expect(purchaseActions({ ...linked, seller_status: "delivered", short_at: "x" }).answerDelivery).toBe(false);
    expect(purchaseActions({ ...po, status: "sent" }).confirm).toBe(true);
  });
  it("fills a receipt with what is still to come", () => {
    const f = receiveForm(po);
    expect(f).toEqual({ "1": "0", "2": "7" });
    expect(receiveProblem(f)).toBeNull();
    expect(receiveRequest(f)).toEqual({
      lines: [{ item_id: "2", quantity: 7 }],
    });
    expect(receiveProblem({ "1": "0", "2": "0" })).toContain("at least one");
    expect(receiveProblem({ "2": "1.5" })).toContain("whole number");
  });
  it("checks a payment", () => {
    expect(payProblem("")).toContain("amount");
    expect(payProblem("0")).toContain("amount");
    expect(payProblem("425,000")).toBeNull();
  });
});

describe("orders on the Stock page", () => {
  it("keeps every open one, however old", () => {
    const many = Array.from({ length: 25 }, (_, i) => ({ ...po, id: `n${i}` }));
    const old = { ...po, id: "n23" };
    expect(shownPurchases(many, [...many.slice(2, 3), old]).map((p) => p.id)).toEqual([...many.slice(0, 20).map((p) => p.id), "n23"]);
  });
  it("says that a supplier not on Taskiem is not told of a cancel", () => {
    expect(cancelAsk({ ...po, status: "sent" })).toBe("Cancel P-K2M9PA to Dangote Depot? Dangote Depot is sent nothing about it, so tell them yourself.");
    expect(cancelAsk({ ...po, status: "drafted" })).toBe("Cancel P-K2M9PA to Dangote Depot?");
    expect(cancelAsk({ ...po, status: "sent", link_id: "l1" })).toBe("Cancel P-K2M9PA to Dangote Depot?");
  });
});

describe("lines in words", () => {
  it("tells a product's sizes and colours together", () => {
    const parents = sizeParents([
      { id: "a42", variant_of: "am90" },
      { id: "a43", variant_of: "am90" },
      { id: "am90" },
      { id: "rice" },
    ]);
    expect(
      linesWords(
        [
          { item_id: "a42", item: "Air Max 90 – 42, Black", quantity: 20, unit: "pair" },
          { item_id: "rice", item: "Rice", quantity: 2, unit: "bag" },
          { item_id: "a43", item: "Air Max 90 – 43, Black", quantity: 16, unit: "pair" },
        ],
        parents,
      ),
    ).toBe("36 pairs Air Max 90 in 2 sizes and colours, 2 bags Rice");
    expect(linesWords([{ item_id: "a42", item: "Air Max 90 – 42, Black", quantity: 1, unit: "pair" }], parents)).toBe(
      "1 pair Air Max 90 – 42, Black",
    );
  });

  it("never groups items that only share the start of their names", () => {
    // Two plain products named with a dash are not one product's sizes.
    expect(
      linesWords([
        { item_id: "i1", item: "Indomie – Chicken", quantity: 5, unit: "carton" },
        { item_id: "i2", item: "Indomie – Onion", quantity: 3, unit: "carton" },
      ]),
    ).toBe("5 cartons Indomie – Chicken, 3 cartons Indomie – Onion");
  });
});

describe("what is wrong with an order to a supplier not on Taskiem", () => {
  const bare = { ...po, lines: po.lines.map((l, i) => (i === 0 ? { ...l, cost_kobo: 0 } : l)) };
  it("says what has no price, so nothing is owed for it", () => {
    expect(purchaseWrong(po)).toBe("");
    expect(purchaseWrong(bare)).toBe("No price yet for Indomie, so nothing is owed for it. Set the price on the order.");
    expect(unpriced(bare).map((l) => l.item)).toEqual(["Indomie"]);
    expect(unpriced({ ...bare, status: "cancelled" })).toEqual([]);
    expect(unpriced({ ...bare, link_id: "l1" })).toEqual([]);
  });
  it("says when they were told nothing", () => {
    expect(purchaseWrong({ ...po, not_told: true })).toBe("Dangote Depot was not told: your text messages for this month are used up. Call them with this order.");
  });
});

describe("a supplier added", () => {
  it("says whether the link went to them", () => {
    expect(supplierAdded("Dayo", { reached: "sms", invited_at: "2026-11-10T09:00:00Z" })).toBe("Dayo added; the link is on its way by SMS");
    expect(supplierAdded("Dayo", { reached: "sms", invited_at: null })).toMatch(/^Dayo added, but the link was not sent:/);
    expect(supplierAdded("Dayo", { reached: "whatsapp", invited_at: null })).not.toMatch(/SMS/);
  });
});
