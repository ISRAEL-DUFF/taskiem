import { describe, expect, it } from "vitest";
import { LAST_CALL, awayWords, confirmedWords, openWords, outsideWords, asideWords, deliveryWords, deskBadge, deskViews, holdWords, holderWords, laterDays, payWords, reasonWords, sourceNames, telHref, toCallFirst, whereWords, type DeskOrder } from "./desk";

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
    // The server sends the name: a sales person, who cannot list the sources, sees it too.
    expect(whereWords({ fulfilment: "delivery", zone: "Lekki", source: "ig-ad1", source_name: "Instagram ad 1" })).toBe("Delivery to Lekki · From Instagram ad 1");
    expect(whereWords({ fulfilment: "pickup" })).toBe("Pickup");
    expect(whereWords({})).toBe("");
    const names = sourceNames([{ word: "ig-ad1", name: "Instagram advert, December" }, { word: "tolu", name: " " }]);
    expect(whereWords({ fulfilment: "pickup", source: "ig-ad1" }, names)).toBe("Pickup · From Instagram advert, December");
    expect(whereWords({ source: "tolu" }, names)).toBe("From tolu");
    expect(whereWords({ source: "tiktok" }, names)).toBe("From tiktok");
  });
  it("badges an order with what is to be done with it", () => {
    const at = () => "Tomorrow, 08:00";
    expect(deskBadge(order({}), at)).toEqual({ label: "To call", tone: "warn" });
    expect(deskBadge(order({ call_at: "2026-12-08T07:00:00Z" }), at)).toEqual({ label: "Back Tomorrow, 08:00", tone: "muted" });
    expect(deskBadge(order({ hold: "blocked" }), at)).toEqual({ label: "Held", tone: "muted" });
    expect(deskBadge(order({ hold: "blocked", released: true }), at).label).toBe("To call");
    expect(deskBadge(order({ state: "confirmed", delivery: "failed" }), at)).toEqual({ label: "Could not deliver", tone: "danger" });
    expect(deskBadge(order({ state: "confirmed", delivery: "retry" }), at)).toEqual({ label: "Going out again", tone: "info" });
    expect(deskBadge(order({ state: "confirmed" }), at)).toEqual({ label: "Confirmed", tone: "ok" });
    expect(deskBadge(order({ state: "cancelled", delivery: "closed" }), at)).toEqual({ label: "Cancelled", tone: "muted" });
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
    expect(holdWords({ hold: "again", hold_ref: "AK-1", released: true })).toBe("Much like AK-1. A manager said they are two orders.");
    expect(holdWords({ hold: "not_taken", hold_count: 2 })).toBe("2 orders from this number were not taken before");
    expect(holdWords({ hold: "blocked" })).toBe("Held: this number is on your blocked list");
    expect(holdWords({ hold: "blocked", released: true })).toContain("let this order through");
    expect(deskViews(false).map((v) => v[0])).not.toContain("held");
    expect(deskViews(true).map((v) => v[0])).toContain("held");
  });
  it("says how it is paid, for the call", () => {
    expect(payWords({ payment: "on_delivery" })).toBe("Pays on delivery");
    expect(payWords({ payment: "on_delivery", paid: true })).toBe("Paid");
    expect(payWords({ payment: "after_accept" })).toBe("");
  });
  it("makes a number to dial", () => {
    expect(telHref("+234 803 123 4567")).toBe("tel:+2348031234567");
  });
  it("puts the orders to call first", () => {
    const list = [order({ reference: "a", state: "confirmed" }), order({ reference: "b" }), order({ reference: "c", state: "cancelled" }), order({ reference: "d" })];
    expect(toCallFirst(list).map((o) => o.reference)).toEqual(["b", "d", "a", "c"]);
  });
  it("says what Confirmed did, and when the buyer heard nothing", () => {
    expect(confirmedWords({ buyer_not_told: false })).toBe("Confirmed. The customer is told.");
    expect(confirmedWords(undefined)).toBe("Confirmed. The customer is told.");
    expect(confirmedWords({ buyer_not_told: true })).toContain("The buyer was not told to pay");
    expect(LAST_CALL).toBe(3);
  });
  it("names who is clocked out, for a manager", () => {
    expect(awayWords([])).toBe("");
    expect(awayWords([{ name: "Bisi" }, { name: "Chika", away: false }])).toBe("");
    expect(awayWords([{ name: "Bisi", away: true }, { name: "Chika" }])).toBe("Clocked out, so given no new orders: Bisi.");
    expect(awayWords([{ name: "Bisi", away: true }])).toContain("Everyone who works the desk is clocked out");
  });
  it("says what a row's button does", () => {
    const o = { state: "new" as const, call_at: null };
    expect(openWords(o)).toBe("Open and call");
    expect(openWords({ ...o, call_at: "2026-12-09T07:00:00Z" })).toBe("Open");
    expect(openWords({ ...o, hold: "blocked" })).toBe("Open");
    expect(openWords({ ...o, state: "confirmed", delivery: "failed" })).toBe("Open and decide");
    expect(outsideWords({ outside_ref: "1045" })).toBe("The shop's number: 1045");
    expect(outsideWords({})).toBe("");
  });
});
