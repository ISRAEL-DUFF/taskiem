import { describe, expect, it } from "vitest";
import { asideWords, holderWords, laterDays, reasonWords, telHref, toCallFirst, whereWords, type DeskOrder } from "./desk";

const order = (over: Partial<DeskOrder>): DeskOrder => ({
  order_id: "1", reference: "AK-1", state: "new", holder_id: null, given_at: null, answered_at: null, created_at: "2026-12-07T09:00:00Z", attempts: 0, call_at: null,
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
  it("says why an order was put aside", () => {
    expect(asideWords({ attempts: 0, call_at: null })).toBe("");
    expect(asideWords({ attempts: 1, call_at: "2026-12-07T10:00:00Z", call_why: "not_reached" })).toBe("Not reached once");
    expect(asideWords({ attempts: 2, call_at: null, call_why: "not_reached" })).toBe("Not reached twice");
    expect(asideWords({ attempts: 3, call_at: null })).toBe("Not reached 3 times");
    expect(asideWords({ attempts: 1, call_at: "2026-12-09T07:00:00Z", call_why: "not_now" })).toBe("The buyer wants it later");
    expect(reasonWords("never_reached")).toBe("Never reached");
  });
  it("offers tomorrow to ten days on", () => {
    expect(laterDays(new Date(2026, 11, 28))).toEqual({ min: "2026-12-29", max: "2027-01-07" });
  });
  it("makes a number to dial", () => {
    expect(telHref("+234 803 123 4567")).toBe("tel:+2348031234567");
  });
  it("puts the orders to call first", () => {
    const list = [order({ reference: "a", state: "confirmed" }), order({ reference: "b" }), order({ reference: "c", state: "cancelled" }), order({ reference: "d" })];
    expect(toCallFirst(list).map((o) => o.reference)).toEqual(["b", "d", "a", "c"]);
  });
});
