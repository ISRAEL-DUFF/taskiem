import { describe, expect, it } from "vitest";
import { holderWords, reasonWords, telHref, toCallFirst, whereWords, type DeskOrder } from "./desk";

const order = (over: Partial<DeskOrder>): DeskOrder => ({
  order_id: "1", reference: "AK-1", state: "new", holder_id: null, given_at: null, answered_at: null, created_at: "2026-12-07T09:00:00Z",
  summary: "2 × Jollof rice", total_kobo: 650000, payment: "none", status: "pending", ordered_at: "2026-12-07T09:00:00Z", ...over,
});

describe("the order desk's words", () => {
  it("says who holds an order", () => {
    expect(holderWords({ holder_id: null })).toBe("Given to nobody yet");
    expect(holderWords({ holder_id: "u1", holder_name: "Bisi" })).toBe("With Bisi");
    expect(holderWords({ holder_id: "u1" })).toBe("With someone who has left");
  });
  it("says where it goes and where the buyer came from", () => {
    expect(whereWords({ fulfilment: "delivery", zone: "Lekki", source: "ig-ad1" })).toBe("Delivery to Lekki · From ig-ad1");
    expect(whereWords({ fulfilment: "delivery" })).toBe("Delivery");
    expect(whereWords({ fulfilment: "pickup" })).toBe("Pickup");
    expect(whereWords({})).toBe("");
  });
  it("names a reason, or shows one it does not know as sent", () => {
    expect(reasonWords("wrong_number")).toBe("Wrong number");
    expect(reasonWords("other")).toBe("other");
    expect(reasonWords(undefined)).toBe("");
  });
  it("makes a number to dial", () => {
    expect(telHref("+234 803 123 4567")).toBe("tel:+2348031234567");
  });
  it("puts the orders to call first", () => {
    const list = [order({ reference: "a", state: "confirmed" }), order({ reference: "b" }), order({ reference: "c", state: "cancelled" }), order({ reference: "d" })];
    expect(toCallFirst(list).map((o) => o.reference)).toEqual(["b", "d", "a", "c"]);
  });
});
