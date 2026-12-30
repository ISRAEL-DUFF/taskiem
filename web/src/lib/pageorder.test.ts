import { describe, expect, it } from "vitest";
import {
  alsoWords,
  NEXT_WORDS,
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
  riderLine,
  stepOf,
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
    expect(pageOrderWhat(card)).toBe("Chiamaka · 2 Jollof rice, 1 Chicken · Paid by transfer · delivery to Yaba, ₦1,500 inside");
    expect(pageOrderPaid({ ...card, paid: false, payment: "on_delivery" })).toBe("Pays at the door");
    expect(pageOrderPaid({ ...card, paid: false, payment: "none" })).toBe("No online payment");
    // Its deposit paid is not the whole of it.
    expect(pageOrderPaid({ ...card, left_kobo: 700_000 })).toBe("₦7,000 still to pay");
    expect(pageOrderState({ ...card, left_kobo: 700_000 }).word).toBe("New");
    expect(pageOrderWhat({ ...card, fulfilment: "pickup", customer: undefined, delivery_kobo: 0 })).toBe("2 Jollof rice, 1 Chicken · Paid by transfer · they collect it");
  });

  it("follows the order from New to Delivered", () => {
    expect(pageOrderState(card)).toEqual({ word: "Paid", tone: "lime", step: 0 });
    expect(pageOrderState({ ...card, paid: false })).toEqual({ word: "New", tone: "lime", step: 0 });
    const on = (over: Partial<PageOrderCard>): PageOrderCard => ({ ...card, status: "accepted", ...over });
    const needs = on({ next: "give_rider", also: ["deliver_self"] });
    expect(pageOrderState(needs)).toEqual({ word: "Needs a rider", tone: "warn", step: 0 });
    expect(pageOrderSteps(needs)).toEqual(["Paid", "With rider", "On the way", "Delivered"]);
    const musa = (status: "offered" | "accepted" | "picked_up" | "arrived" | "delivered") => on({ rider: { name: "Musa Bello", status } });
    expect(pageOrderState(musa("offered"))).toEqual({ word: "Asked Musa", tone: "warn", step: 0 });
    expect(pageOrderState(musa("accepted"))).toEqual({ word: "Musa has it", tone: "blue", step: 1 });
    expect(pageOrderState(musa("picked_up"))).toEqual({ word: "On the way", tone: "blue", step: 2 });
    expect(pageOrderState(musa("arrived")).word).toBe("At the door");
    expect(pageOrderState(musa("delivered"))).toEqual({ word: "Delivered", tone: "lime", step: 3 });
    const mine = on({ self: true, next: "delivered", stage: "on_the_way" });
    expect(pageOrderState(mine)).toEqual({ word: "You have it", tone: "blue", step: 1 });
    expect(pageOrderSteps(mine)).toEqual(["Paid", "You have it", "Delivered"]);
    // No riders: never asked for one.
    expect(pageOrderState(on({ next: "deliver_self" })).word).toBe("To deliver");
    expect(pageOrderSteps(on({ next: "deliver_self" }))).toEqual(["Paid", "On the way", "Delivered"]);
    const pickup = on({ fulfilment: "pickup", next: "ready" });
    expect(pageOrderState(pickup)).toEqual({ word: "To collect", tone: "warn", step: 0 });
    expect(pageOrderSteps(pickup)).toEqual(["Paid", "Ready", "Collected"]);
    expect(pageOrderState({ ...pickup, stage: "ready", next: "collected" })).toEqual({ word: "Ready", tone: "blue", step: 1 });
    expect(pageOrderState({ ...pickup, status: "completed" })).toEqual({ word: "Collected", tone: "lime", step: 2 });
    expect(pageOrderState({ ...card, status: "declined" })).toEqual({ word: "Declined", tone: "danger" });
    expect(pageOrderState({ ...card, status: "refund_due" }).step).toBeUndefined();
  });

  it("says how far the rider is, and what is asked", () => {
    const now = Date.parse("2026-12-24T13:00:00Z");
    expect(riderLine({ name: "Musa", status: "offered", expires_at: "2026-12-24T13:03:20Z" }, now)).toBe("Has 4 min to accept");
    expect(riderLine({ name: "Musa", status: "offered", expires_at: "2026-12-24T12:59:00Z" }, now)).toBe("Has not answered yet");
    expect(riderLine({ name: "Musa", status: "picked_up", picked_up_at: "2026-12-24T13:05:00Z" })).toBe("Picked up 14:05");
    expect(NEXT_WORDS.collected).toBe("They've collected it");
    expect(alsoWords("pay_fee", { name: "Musa Bello", status: "delivered", fee_kobo: 150000 })).toBe("Pay Musa's fee, ₦1,500");
    expect(alsoWords("delivered_for_rider")).toBe("");
    expect(stepOf("collected", "AK-1")?.action).toBe("done");
    expect(stepOf("give_rider", "AK-1")).toBeUndefined();
  });

  it("says the rating", () => {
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
