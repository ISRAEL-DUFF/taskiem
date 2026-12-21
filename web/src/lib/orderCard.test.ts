import { describe, expect, it } from "vitest";
import { orderKicker, orderLine, orderPill, ratingBody, removedWords, riderCall, shownAsWords, starsWords, stepBar, usualWords, businessRowLine } from "./orderCard";

const steps = [
  { stage: "awaiting", name: "Accepted", done: true, at: "2026-12-17T10:00:00Z" },
  { stage: "working", name: "Preparing", done: true, now: true, at: "2026-12-17T10:05:00Z" },
  { stage: "ready", name: "Ready", done: false },
  { stage: "done", name: "Collected", done: false },
];

describe("an order card's pill", () => {
  it("takes the business's name for where it is, in the stage's tone", () => {
    expect(orderPill({ stage: "working", name: "Preparing" })).toEqual({ label: "Preparing", tone: "plain" });
    expect(orderPill({ stage: "to_accept", name: "Waiting for them to accept" })).toEqual({ label: "Waiting for them to accept", tone: "warn" });
    expect(orderPill({ stage: "awaiting", name: "Accepted" }).tone).toBe("warn");
    expect(orderPill({ stage: "ready", name: "Ready" }).tone).toBe("lime");
    expect(orderPill({ stage: "on_the_way", name: "On the way" }).tone).toBe("lime");
    expect(orderPill({ stage: "done", name: "Delivered" }).tone).toBe("lime");
    expect(orderPill({ stage: "cancelled", name: "Declined" })).toEqual({ label: "Declined", tone: "danger" });
    expect(orderPill({ stage: "cancelled", name: "Cancelled" })).toEqual({ label: "Cancelled", tone: "plain" });
  });
});

describe("the step bar", () => {
  it("has a part per step, done as far as it went, the current one marked", () => {
    const bar = stepBar({ stage: "working", steps });
    expect(bar?.parts.map((p) => [p.name, p.done, p.now])).toEqual([
      ["Accepted", true, false],
      ["Preparing", true, true],
      ["Ready", false, false],
      ["Collected", false, false],
    ]);
    expect(bar?.label).toBe("Preparing, step 2 of 4");
    expect(bar?.parts[0]?.at).toBe("2026-12-17T10:00:00Z");
  });
  it("says none is done before it is accepted", () => {
    const bar = stepBar({ stage: "to_accept", steps: steps.map((s) => ({ ...s, done: false, now: false })) });
    expect(bar?.label).toBe("Not accepted yet, 4 steps to go");
    expect(bar?.parts.every((p) => !p.done)).toBe(true);
  });
  it("is not drawn for an order that did not go ahead, or with no steps", () => {
    expect(stepBar({ stage: "cancelled", steps })).toBeNull();
    expect(stepBar({ stage: "cancelled" })).toBeNull();
    expect(stepBar({ stage: "working", steps: [] })).toBeNull();
  });
});

describe("what was taken off", () => {
  it("says what went back, or that it is coming back", () => {
    expect(removedWords({ name: "Parfait", quantity: 1, refund_kobo: 300_000, refunded: true })).toBe("Parfait was sold out, ₦3,000 refunded");
    expect(removedWords({ name: "Parfait", quantity: 1, refund_kobo: 300_000 })).toBe("Parfait was sold out, ₦3,000 coming back");
    expect(removedWords({ name: "Chapman", quantity: 2, refund_kobo: 150_050, refunded: false })).toBe("2 × Chapman were sold out, ₦1,500.50 coming back");
    expect(removedWords({ name: "Parfait", quantity: 1 })).toBe("Parfait was sold out");
  });
});

describe("the usual time", () => {
  it("is said in minutes and hours, nothing without one", () => {
    expect(usualWords(40)).toBe("Usually ready in about 40 minutes");
    expect(usualWords(60)).toBe("Usually ready in about 1 hour");
    expect(usualWords(90)).toBe("Usually ready in about 1 hour 30 minutes");
    expect(usualWords(120)).toBe("Usually ready in about 2 hours");
    expect(usualWords(undefined)).toBe("");
    expect(usualWords(0)).toBe("");
  });
});

describe("the card's words", () => {
  it("names the order with its reference", () => {
    expect(orderKicker("Order", "P-NT5A5Y")).toBe("Order · P-NT5A5Y");
    expect(orderKicker("Booking", undefined)).toBe("Booking");
  });
  it("says what is in it, and whether it is paid", () => {
    expect(orderLine({ line: "2 × Parfait, 1 × Jollof", paid_kobo: 900_000, due_kobo: 0 })).toBe("2 × Parfait, 1 × Jollof · paid");
    expect(orderLine({ line: "2 × Parfait", paid_kobo: 200_000, due_kobo: 100_000 })).toBe("2 × Parfait · ₦2,000 paid");
    expect(orderLine({ line: "2 × Parfait", paid_kobo: 0, due_kobo: 300_000 })).toBe("2 × Parfait");
    expect(orderLine({ line: "2 × Parfait", status: "paid" })).toBe("2 × Parfait · paid");
    expect(orderLine({})).toBe("");
  });
});

describe("rating an order", () => {
  it("sends the stars given and the words, only with a star", () => {
    expect(ratingBody(0, {}, "nice")).toBeNull();
    expect(ratingBody(0, { a: 0 }, "")).toBeNull();
    expect(ratingBody(4, { a: 5, b: 0 }, "  Lovely  ")).toEqual({ business_stars: 4, words: "Lovely", items: [{ item_id: "a", stars: 5 }] });
    expect(ratingBody(0, { a: 3 }, "")).toEqual({ business_stars: 0, words: "", items: [{ item_id: "a", stars: 3 }] });
    expect(ratingBody(9, { a: 7 }, "")).toBeNull();
    expect(ratingBody(5, {}, "x".repeat(600))?.words).toHaveLength(500);
  });
  it("says who the words show as", () => {
    expect(shownAsWords({ shown_as: "Chidi O.", business: "Mama Put" })).toBe("Your words show as Chidi O. Stars without words show no name, not even to Mama Put.");
    expect(shownAsWords({ shown_as: "Chidi", business: "Mama Put" })).toBe("Your words show as Chidi. Stars without words show no name, not even to Mama Put.");
  });
  it("counts stars and names the business's row", () => {
    expect(starsWords(1)).toBe("1 star");
    expect(starsWords(4)).toBe("4 stars");
    expect(businessRowLine(false)).toBe("Their service, packing and delivery");
    expect(businessRowLine(true)).toBe("Their service and how they treated you");
  });
});

describe("the rider's number on the customer's card", () => {
  it("is a tel: link next to the rider's name", () => {
    expect(riderCall({ rider: "Bayo", rider_phone: "+234 803 123 4567" })).toEqual({ name: "Bayo", phone: "+234 803 123 4567", href: "tel:+2348031234567" });
    expect(riderCall({ rider_phone: "08031234567" })).toEqual({ name: "Your rider", phone: "08031234567", href: "tel:08031234567" });
  });
  it("is not there without a number to dial", () => {
    expect(riderCall({ rider: "Bayo" })).toBeNull();
    expect(riderCall({ rider: "Bayo", rider_phone: "  " })).toBeNull();
    expect(riderCall({ rider: "Bayo", rider_phone: "ask" })).toBeNull();
  });
});
