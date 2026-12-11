import { describe, expect, it } from "vitest";
import {
  pageOrderPaid,
  pageOrderState,
  pageOrderSteps,
  pageOrderWhat,
  parsePageOrder,
  ratingLine,
  riderAside,
  riderEnd,
  riderRowLine,
  ridersInOrder,
  riderStep,
  type PageOrderCard,
} from "./pageorder";
import type { Rider } from "./riders";

const card: PageOrderCard = {
  reference: "AK-7QX4KD",
  status: "received",
  customer: "Chiamaka",
  items: "2 Jollof rice, 1 Chicken",
  fulfilment: "delivery",
  zone: "Yaba",
  total_kobo: 2350000,
  delivery_kobo: 150000,
  payment: "at_order",
  paid_by: "transfer",
  paid: true,
};

const rider = (over: Partial<Rider>): Rider => ({
  id: "r",
  name: "Musa Bello",
  phone: "",
  zones: ["Yaba"],
  fee_kobo: 150000,
  active: true,
  reached: "whatsapp",
  presence: { state: "free" },
  rating: 4.8,
  ratings: 12,
  created_at: "2026-12-01T00:00:00Z",
  today: 3,
  ...over,
});

describe("the page order card", () => {
  it("reads its text, and nothing else", () => {
    expect(parsePageOrder(JSON.stringify(card))?.reference).toBe("AK-7QX4KD");
    expect(parsePageOrder('{"reference":"AK-1"}')).toEqual({ reference: "AK-1", total_kobo: 0 });
    expect(parsePageOrder("hello")).toBeNull();
    expect(parsePageOrder('{"total_kobo":1}')).toBeNull();
  });

  it("says what it is and how it was paid", () => {
    expect(pageOrderWhat(card)).toBe("Chiamaka · 2 Jollof rice, 1 Chicken · delivery to Yaba");
    expect(pageOrderPaid(card)).toBe("Paid by transfer · ₦1,500 delivery inside");
    expect(pageOrderPaid({ ...card, paid: false, payment: "on_delivery" })).toBe("Pays at the door · ₦1,500 delivery inside");
    expect(pageOrderPaid({ ...card, paid: false, payment: "none", delivery_kobo: 0 })).toBe("No online payment");
    expect(pageOrderWhat({ ...card, fulfilment: "pickup", customer: undefined })).toBe("2 Jollof rice, 1 Chicken · pickup");
  });

  it("follows the order from New to Delivered", () => {
    expect(pageOrderState(card)).toEqual({ word: "Paid", tone: "lime", step: 0 });
    expect(pageOrderState({ ...card, paid: false })).toEqual({ word: "New", tone: "lime", step: 0 });
    expect(pageOrderState({ ...card, status: "accepted" })).toEqual({ word: "Accepted", tone: "lime", step: 1 });
    // Offered only: still accepted, the rider not yet on the way.
    expect(pageOrderState({ ...card, status: "accepted", rider: { name: "Musa", status: "offered" } }).step).toBe(1);
    expect(pageOrderState({ ...card, status: "accepted", rider: { name: "Musa", status: "picked_up" } })).toEqual({ word: "On the way", tone: "lime", step: 2 });
    expect(pageOrderState({ ...card, status: "accepted", rider: { name: "Musa", status: "delivered" } })).toEqual({ word: "Delivered", tone: "lime", step: 3 });
    expect(pageOrderState({ ...card, status: "completed" }).word).toBe("Delivered");
    expect(pageOrderState({ ...card, status: "declined" })).toEqual({ word: "Declined", tone: "danger" });
    expect(pageOrderState({ ...card, status: "refund_due" }).step).toBeUndefined();
    expect(pageOrderSteps(card)).toEqual(["Placed", "Accepted", "On the way", "Delivered"]);
    const pickup = { ...card, fulfilment: "pickup", status: "completed" };
    expect(pageOrderSteps(pickup)).toEqual(["Placed", "Accepted", "Collected"]);
    expect(pageOrderState(pickup)).toEqual({ word: "Collected", tone: "lime", step: 2 });
  });

  it("follows the rider's taps and the rating", () => {
    expect(riderStep({ name: "Musa", status: "offered" })).toBe(0);
    expect(riderStep({ name: "Musa", status: "arrived" })).toBe(3);
    expect(riderStep({ name: "Musa", status: "delivered" })).toBe(4);
    expect(ratingLine({ ...card, rider: { name: "Musa", status: "delivered", rating: 5 } })).toBe("Chiamaka rated the delivery 5 of 5");
    expect(ratingLine({ ...card, customer: "C•••", rider: { name: "Musa", status: "delivered", rating: 4 } })).toBe("The customer rated the delivery 4 of 5");
    expect(ratingLine(card)).toBe("");
  });
});

describe("Give to a rider", () => {
  it("shows areas, free or busy, deliveries today, the fee and the rating", () => {
    expect(riderRowLine(rider({}))).toBe("Free · 3 deliveries today · covers Yaba");
    expect(riderRowLine(rider({ presence: { state: "busy" }, today: 1, zones: ["Ikeja", "Yaba"] }))).toBe("Busy · 1 delivery today · covers Ikeja, Yaba");
    expect(riderRowLine(rider({ presence: { state: "off" }, today: 0, zones: ["Ikeja"] }))).toBe("Off now · covers Ikeja");
    expect(riderRowLine(rider({ zones: [] }))).toBe("Free · 3 deliveries today · any area");
    expect(riderEnd(rider({}))).toEqual({ fee: "₦1,500", rating: "★ 4.8" });
    expect(riderEnd(rider({ fee_kobo: 0, rating: null, ratings: 0 }))).toEqual({ fee: "", rating: "" });
  });

  it("puts those off or not covering the area last", () => {
    const off = rider({ id: "off", presence: { state: "off" } });
    const far = rider({ id: "far", zones: ["Ikeja"] });
    const busy = rider({ id: "busy", presence: { state: "busy" } });
    const free = rider({ id: "free" });
    expect(ridersInOrder([off, far, busy, free], "Yaba").map((r) => r.id)).toEqual(["free", "busy", "off", "far"]);
    expect(riderAside(far, "Yaba")).toBe(true);
    // No area known: only those off go last.
    expect(riderAside(far, undefined)).toBe(false);
    expect(ridersInOrder([off, far], undefined).map((r) => r.id)).toEqual(["far", "off"]);
  });
});
