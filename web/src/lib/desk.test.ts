import { describe, expect, it } from "vitest";
import { asideWords, deliveryWords, deskViews, holdWords, holderWords, laterDays, reasonWords, telHref, toCallFirst, whereWords, type DeskOrder } from "./desk";

const order = (over: Partial<DeskOrder>): DeskOrder => ({
  order_id: "1", reference: "AK-1", state: "new", holder_id: null, given_at: null, answered_at: null, created_at: "2026-12-07T09:00:00Z", attempts: 0, call_at: null, delivery_tries: 0,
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
  it("says what became of a delivery", () => {
    expect(deliveryWords({ delivery: "", delivery_tries: 0 })).toBe("");
    expect(deliveryWords({ delivery: "failed", delivery_reason: "refused", delivery_tries: 1 })).toBe("The buyer refused the goods");
    expect(deliveryWords({ delivery: "failed", delivery_reason: "unreachable", delivery_tries: 2 })).toBe("The buyer could not be reached (2 times)");
    expect(deliveryWords({ delivery: "retry", delivery_reason: "another_day", delivery_tries: 1 })).toBe("The buyer wants it another day. Going out again.");
    expect(deliveryWords({ delivery: "closed", delivery_reason: "no_money", delivery_tries: 2 })).toBe("Closed: the buyer had no money");
  });
  it("says an order's mark", () => {
    expect(holdWords({})).toBe("");
    expect(holdWords({ hold: "again", hold_ref: "AK-1" })).toBe("The same order again: see AK-1. Confirming one closes the other.");
    expect(holdWords({ hold: "not_taken", hold_count: 2 })).toBe("2 orders from this number were not taken before");
    expect(holdWords({ hold: "blocked" })).toBe("Held: this number is on your blocked list");
    expect(holdWords({ hold: "blocked", released: true })).toContain("let this order through");
    expect(deskViews(false).map((v) => v[0])).not.toContain("held");
    expect(deskViews(true).map((v) => v[0])).toContain("held");
  });
  it("makes a number to dial", () => {
    expect(telHref("+234 803 123 4567")).toBe("tel:+2348031234567");
  });
  it("puts the orders to call first", () => {
    const list = [order({ reference: "a", state: "confirmed" }), order({ reference: "b" }), order({ reference: "c", state: "cancelled" }), order({ reference: "d" })];
    expect(toCallFirst(list).map((o) => o.reference)).toEqual(["b", "d", "a", "c"]);
  });
});
