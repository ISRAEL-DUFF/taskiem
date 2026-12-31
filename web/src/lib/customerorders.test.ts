import { unsavedDetails } from "./customerorders";
import { describe, expect, it } from "vitest";
import {
  emptyOrder,
  emptyWords,
  lineKobo,
  lineNote,
  lineWords,
  orderPill,
  payChoices,
  payNow,
  unsentOrder,
  workingOn,
  type OrderDraft,
  newProductName,
  priceKobo,
  priceProblem,
  askedFor,
  canSendToConfirm,
  confirmAsk,
  saidWords,
  unsavedNote,
  sentState,
  confirmBody,
  draftPickup,
} from "./customerorders";

const draft = (o: Partial<OrderDraft>): OrderDraft => ({
  id: "d",
  chat_id: "c",
  status: "open",
  lines: [],
  delivery_kobo: 0,
  items_kobo: 0,
  total_kobo: 0,
  questions: 0,
  ready: false,
  version: 1,
  by_reader: true,
  created_at: "2026-11-09T10:00:00Z",
  updated_at: "2026-11-09T10:00:00Z",
  ...o,
});

describe("customer orders", () => {
  it("says an order sent to confirm, and one changed since it was sent", () => {
    const sent = draft({ status: "asked", to_confirm: true, ready: true });
    expect(sentState(sent, "Bola")).toEqual({
      kind: "sent",
      words: "Sent to Bola. Their yes confirms it",
    });
    expect(orderPill(sent).word).toBe("Waiting for them");
    const changed = { ...sent, changed_since_sent: true };
    expect(sentState(changed, "Bola")).toEqual({
      kind: "changed",
      words: "Changed since you sent it",
    });
    expect(orderPill(changed)).toEqual({ word: "Changed", tone: "warn" });
    // Questions asked, or not asked at all: neither.
    expect(sentState(draft({ status: "asked", questions: 1 }))).toBeUndefined();
    expect(sentState(draft({ ready: true, to_confirm: true }))).toBeUndefined();
  });

  it("says when, and the note, theirs or the staff’s", () => {
    expect(saidWords(draft({ when: "Friday", note: "Ring at the gate" }))).toBe(
      "Friday · Note: Ring at the gate",
    );
    expect(saidWords(draft({}))).toBe("");
  });

  it("saves a note typed on the card, and takes one off", () => {
    expect(unsavedNote(draft({}), "")).toBeNull();
    expect(unsavedNote(draft({ note: "Ring" }), "Ring ")).toBeNull();
    expect(unsavedNote(draft({}), " Ring ")).toEqual({ op: "details", note: "Ring" });
    expect(unsavedNote(draft({ note: "Ring" }), "")).toEqual({ op: "details", note: "" });
  });

  it("sends a finished order to be confirmed, a first time", () => {
    const l = [{ item_id: "a", name: "Rice", quantity: 1, price_kobo: 100 }];
    expect(canSendToConfirm(draft({ ready: true, questions: 0, lines: l }))).toBe(true);
    expect(canSendToConfirm(draft({ ready: true, questions: 0, lines: [] }))).toBe(false);
    expect(canSendToConfirm(draft({ ready: false, questions: 0, lines: l }))).toBe(false);
    expect(canSendToConfirm(draft({ ready: true, questions: 0, lines: l, status: "asked" }))).toBe(false);
  });

  it("asks before Confirm, saying what they are sent", () => {
    const n = (k: number) => `₦${k / 100}`;
    expect(confirmAsk({ total_kobo: 900000 }, n, "transfer", "Bola")).toEqual({
      title: "Confirm this order, ₦9000?",
      body: "Bola is told now, with the page to pay on. Confirm it only if they have agreed to it.",
      ok: "Confirm it",
    });
    expect(confirmAsk({ total_kobo: 900000 }, n, "later").body).toBe("The customer is told now. Confirm it only if they have agreed to it.");
  });

  it("finds the one being worked on, and a confirmed one that did not reach them", () => {
    const list = [
      draft({ id: "a", status: "confirmed" }),
      draft({ id: "b", status: "dropped" }),
      draft({ id: "c", status: "confirmed" }),
      draft({ id: "d", status: "asked" }),
    ];
    expect(workingOn(list)?.id).toBe("d");
    expect(unsentOrder(list, "c")?.id).toBe("c");
    // Every other confirmed order is in Orders, not over the reply box.
    expect(unsentOrder(list)).toBeUndefined();
    expect(unsentOrder(list, "d")).toBeUndefined();
    expect(workingOn([])).toBeUndefined();
  });

  it("says what to do with an order just started, with no warning", () => {
    const d = draft({ waits: "The order has no items." });
    expect(emptyOrder(d)).toBe(true);
    expect(orderPill(d)).toEqual({ word: "New", tone: "" });
    expect(emptyWords(3)).toBe("Add items to the order");
    expect(emptyWords(0)).toBe(
      "You have no products yet. Add one in Products first",
    );
    const one = draft({ lines: [{ item_id: "jr", quantity: 1 }] as never });
    expect(emptyOrder(one)).toBe(false);
    expect(orderPill(one).word).toBe("Needs you");
  });

  it("says where an order stands", () => {
    const lines = [{ item_id: "jr", quantity: 1 }] as never;
    expect(orderPill(draft({ lines, questions: 2 }))).toEqual({
      word: "2 questions",
      tone: "warn",
    });
    expect(orderPill(draft({ lines, ready: true })).word).toBe("Ready to confirm");
    expect(orderPill(draft({ status: "asked" })).word).toBe("Waiting for them");
    expect(
      orderPill(
        draft({ status: "confirmed", order_status: "awaiting_payment" }),
      ).word,
    ).toBe("Waiting for payment");
    expect(
      orderPill(draft({ status: "confirmed", order_status: "on_the_way" }))
        .word,
    ).toBe("On the way");
    expect(
      orderPill(draft({ status: "confirmed", order_status: "expired" })),
    ).toEqual({ word: "Not paid in time", tone: "danger" });
  });

  it("offers the ways to pay this order can take", () => {
    expect(payChoices({ fulfilment: "delivery" }, true)).toEqual([
      "transfer",
      "on_delivery",
      "later",
    ]);
    expect(payChoices({ fulfilment: "pickup" }, false)).toEqual(["later"]);
    // A choice no longer offered falls back to the first.
    expect(payNow({ fulfilment: "pickup", pay: "on_delivery" }, true)).toBe(
      "transfer",
    );
    expect(payNow({ fulfilment: "delivery", pay: "on_delivery" }, true)).toBe(
      "on_delivery",
    );
  });

  it("names a new product from what the customer wrote", () => {
    expect(newProductName("3 crates of malt")).toBe("Malt");
    expect(newProductName("2 bottles zobo")).toBe("Zobo");
    expect(newProductName("a pack of puff puff")).toBe("Puff puff");
    expect(newProductName("Malt")).toBe("Malt");
    expect(newProductName(undefined)).toBe("");
    // How many is said once: a number after it is the name's.
    expect(newProductName("3 crates of 33 export")).toBe("33 export");
    expect(newProductName("2 cartons of 7up")).toBe("7up");
  });

  it("reads a typed price as the server reads money", () => {
    expect(priceKobo("1.5k")).toBe(150000);
    expect(priceKobo("5k")).toBe(500000);
    expect(priceKobo("1,500")).toBe(150000);
    expect(priceKobo("₦1,500.50")).toBe(150050);
    expect(priceKobo("2m")).toBe(200000000);
    expect(priceKobo("")).toBeUndefined();
    expect(priceKobo("abc")).toBeNaN();
    expect(priceProblem("five")).toMatch(/naira/);
    expect(priceProblem("0")).toMatch(/more than/);
    expect(priceProblem("1.5k")).toBe("");
    // A comma before one or two digits and k or m is a decimal point.
    expect(priceKobo("1,5k")).toBe(150000);
    expect(priceKobo("2,25m")).toBe(225000000);
    expect(priceKobo("1,50")).toBeNaN();
    expect(priceKobo("1,500,000")).toBe(150000000);
    // More than the server takes is said here, not refused there.
    expect(priceProblem("10m")).toBe("");
    expect(priceProblem("99999999999999m")).toMatch(/at most ₦10,000,000/);
    expect(priceProblem("10,000,001")).toMatch(/at most/);
  });

  it("shows what they asked for in their own unit", () => {
    expect(askedFor({ asked_for: "2 cartons" })).toBe("Asked for 2 cartons");
    expect(askedFor({ said_unit: "crates", said_quantity: 3 })).toBe(
      "Asked for 3 crates",
    );
    expect(askedFor({ quantity: 2 })).toBe("");
  });

  it("words a line", () => {
    expect(
      lineWords({ item_id: "1", name: "Jollof rice plate", quantity: 2 }),
    ).toBe("2 × Jollof rice plate");
    expect(lineWords({ said: "1 shawarma" })).toBe("“1 shawarma”");
    expect(lineWords({ item_id: "j", name: "Party jollof", quantity: 2, options: [{ name: "Size", choice: "Large", price_kobo: 100_000 }, { name: "Extras", choice: "Egg", price_kobo: 20_000 }] })).toBe(
      "2 × Party jollof (Large, Egg)",
    );
    expect(lineKobo({ item_id: "1", quantity: 2, price_kobo: 450000 })).toBe(
      900000,
    );
    expect(lineKobo({ item_id: "1", quantity: 2, no_price: true })).toBe(
      undefined,
    );
    expect(lineNote({ said: "1 shawarma" })).toMatch(
      /Not in your products yet/,
    );
    expect(lineNote({ item_id: "1", out: true, left: 3 })).toBe("Only 3 left.");
    expect(lineNote({ item_id: "1", out: true, left: 0 })).toBe(
      "Out of stock.",
    );
  });

  it("words a one-off line, which has no item", () => {
    const own = {
      name: "Crate packaging",
      quantity: 2,
      price_kobo: 150000,
      own: true,
    };
    expect(lineWords(own)).toBe("2 × Crate packaging");
    expect(lineKobo(own)).toBe(300000);
    expect(lineNote(own)).toBe("");
  });
});

describe("Pick up from on an order from a chat", () => {
  const d = (over: Partial<OrderDraft> = {}) =>
    ({ id: "d1", chat_id: "c1", status: "open", lines: [], delivery_kobo: 0, items_kobo: 0, total_kobo: 0, questions: 0, ready: true, version: 4, by_reader: false, created_at: "", updated_at: "", ...over }) as OrderDraft;
  const SHOPS = [
    { id: "p1", name: "Ikeja kitchen", address: "12 Allen Avenue" },
    { id: "p2", name: "Lekki shop" },
  ];
  it("is asked for a pickup with two or more shops, and needed before Confirm", () => {
    expect(draftPickup(d({ fulfilment: "pickup" }), { pickup_places: SHOPS })).toEqual({ choices: SHOPS, chosen: undefined, missing: true });
    expect(draftPickup(d({ fulfilment: "pickup", pickup_place_id: "p2" }), { pickup_places: SHOPS })).toEqual({ choices: SHOPS, chosen: SHOPS[1], missing: false });
    // A shop no longer one of them: to choose again.
    expect(draftPickup(d({ fulfilment: "pickup", pickup_place_id: "gone" }), { pickup_places: SHOPS }).missing).toBe(true);
  });
  it("is not asked for a delivery, or with one shop", () => {
    expect(draftPickup(d({ fulfilment: "delivery" }), { pickup_places: SHOPS })).toEqual({ choices: [], chosen: undefined, missing: false });
    expect(draftPickup(d({ fulfilment: "pickup" }), { pickup_places: SHOPS.slice(0, 1) }).missing).toBe(false);
    expect(draftPickup(d({ fulfilment: "pickup" }), {}).missing).toBe(false);
  });
  it("Confirm sends the version, and the shop chosen", () => {
    expect(confirmBody(d({ fulfilment: "pickup", pickup_place_id: "p1" }), { pickup_places: SHOPS })).toEqual({ version: 4, pickup_place_id: "p1" });
    expect(confirmBody(d({ fulfilment: "pickup" }), { pickup_places: SHOPS })).toEqual({ version: 4 });
    expect(confirmBody(d({ fulfilment: "delivery", pickup_place_id: "p1" }), { pickup_places: SHOPS })).toEqual({ version: 4 });
  });
});

describe("the address and fee typed and not saved", () => {
  const d = { address: "14 Allen Avenue", delivery_kobo: 150000 };
  it("nothing typed, nothing to save", () => {
    expect(unsavedDetails(d, "14 Allen Avenue", "1500")).toBeNull();
  });
  it("saves what is typed", () => {
    expect(unsavedDetails(d, "16 Allen Avenue", "2000")).toEqual({ op: "details", address: "16 Allen Avenue", delivery_kobo: 200000 });
    expect(unsavedDetails(d, "14 Allen Avenue", "")).toEqual({ op: "details", address: "14 Allen Avenue", delivery_kobo: 0 });
  });
  it("a fee asked for: empty is no answer, 0 is free", () => {
    const asked = { address: "Ibadan", delivery_kobo: 0, fee_ask: true };
    expect(unsavedDetails(asked, "Ibadan", "")).toBeNull();
    expect(unsavedDetails(asked, "Ibadan, Bodija", "")).toEqual({ op: "details", address: "Ibadan, Bodija" });
    expect(unsavedDetails(asked, "Ibadan", "0")).toEqual({ op: "details", address: "Ibadan", delivery_kobo: 0 });
  });
});
