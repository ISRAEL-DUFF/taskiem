import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  CHANGED_LINE,
  capLine,
  countOf,
  countedOut,
  declineAsk,
  declineLabel,
  handLine,
  howSoldKey,
  itemPage,
  kindBody,
  leftLine,
  madeBar,
  madeLine,
  nextLine,
  orderLine,
  outBody,
  outNotice,
  outRequest,
  ordersChanged,
  paidWords,
  removeLabel,
  removeLine,
  sendBackLine,
  sendBackWhy,
  soldLine,
  soldOutWords,
  stagesWords,
  toMakeSections,
  withMade,
  type KindView,
  type ToMakeItem,
} from "./madeDaily";

describe("how an item is sold", () => {
  it("reads a typed count", () => {
    expect(countOf("")).toBeUndefined();
    expect(countOf(" 1,200 ")).toBe(1200);
    expect(countOf("0")).toBeNaN();
    expect(countOf("2.5")).toBeNaN();
    expect(countOf("abc")).toBeNaN();
    expect(countOf("1000001")).toBeNaN();
  });

  it("builds what is saved", () => {
    expect(kindBody("daily", { a: "200", b: "" }, "")).toEqual({ kind: "daily", limits: { a: 200 } });
    expect(kindBody("daily", { a: "" }, "")).toEqual({ kind: "daily" });
    expect(kindBody("daily", { a: "x" }, "")).toBeNull();
    expect(kindBody("to_order", { a: "200" }, "5")).toEqual({ kind: "to_order", day_cap: 5 });
    expect(kindBody("to_order", {}, "")).toEqual({ kind: "to_order" });
    expect(kindBody("to_order", {}, "-1")).toBeNull();
    expect(kindBody("counted", { a: "200" }, "5")).toEqual({ kind: "counted" });
    expect(kindBody("unlimited", {}, "")).toEqual({ kind: "unlimited" });
  });

  it("says today's count", () => {
    expect(soldLine({ sold: 143, limit: 200, out: false })).toBe("143 sold of 200 today");
    expect(soldLine({ sold: 143, limit: 200, out: true })).toBe("143 sold of 200 today · out for today");
    expect(soldLine({ sold: 3, out: false })).toBe("3 sold today");
    expect(soldLine(undefined)).toBe("0 sold today");
    expect(capLine({ sold: 4, limit: 5, out: false })).toBe("4 of 5 today");
    expect(capLine({ sold: 4, out: false })).toBe("4 today");
  });

  it("starts the form again only when what is saved changes, not today's counts", () => {
    const v: KindView = { kind: "daily", limits: { b: 5, a: 200 }, set: true, today: [{ place_id: "a", sold: 1, made: 0, out: false }] };
    const key = howSoldKey(v);
    expect(howSoldKey({ ...v, today: [{ place_id: "a", sold: 143, made: 120, limit: 200, out: true }] })).toBe(key);
    expect(howSoldKey({ ...v, limits: { a: 200, b: 5 } })).toBe(key);
    expect(howSoldKey({ ...v, limits: { a: 150, b: 5 } })).not.toBe(key);
    expect(howSoldKey({ ...v, kind: "to_order" })).not.toBe(key);
    expect(howSoldKey({ ...v, day_cap: 3 })).not.toBe(key);
    expect(howSoldKey({ ...v, today: [{ place_id: "c", sold: 1, made: 0, out: false }] })).not.toBe(key);
  });

  it("links an item's page", () => {
    expect(itemPage("a b", "Parfait & co")).toBe("/orders/items/a%20b?name=Parfait%20%26%20co");
    expect(itemPage("x")).toBe("/orders/items/x");
    // Opened from To make today at one place, at that place.
    expect(itemPage("x", "Parfait", "p2")).toBe("/orders/items/x?name=Parfait&place=p2");
    expect(itemPage("x", undefined, "p2")).toBe("/orders/items/x?place=p2");
  });
});

describe("we're out for today", () => {
  const orders = [
    ...Array.from({ length: 10 }, () => ({ stage: "to_accept" })),
    ...Array.from({ length: 4 }, () => ({ stage: "working" })),
  ];
  it("says what it does and the orders it touches", () => {
    expect(outBody(orders)).toBe("It shows sold out in your shop until tomorrow. 14 orders have it: 10 to accept and 4 being made.");
    expect(outBody([])).toBe("It shows sold out in your shop until tomorrow. No order waiting has it.");
    expect(outBody([{ stage: "awaiting" }])).toBe("It shows sold out in your shop until tomorrow. 1 order has it: 1 waiting to be paid.");
    expect(stagesWords([{ stage: "to_accept" }, { stage: "awaiting" }, { stage: "working2" }])).toBe("1 to accept, 1 waiting to be paid and 1 being made");
  });

  it("names each order and the buttons", () => {
    expect(orderLine({ customer: "M•••", quantity: 4, reference: "P-1" }, "Parfait")).toBe("M••• · 4 × Parfait");
    expect(orderLine({ customer: "", quantity: 1, reference: "P-1" }, "Parfait")).toBe("P-1 · 1 × Parfait");
    expect(paidWords({ paid: true })).toBe("paid");
    expect(paidWords({ paid: false })).toBe("not paid");
    expect(removeLabel("Parfait", 14)).toBe("Remove Parfait from all 14");
    expect(removeLabel("Parfait", 1)).toBe("Remove Parfait from the order");
    expect(declineLabel(14)).toBe("Decline all 14");
    expect(declineLabel(1)).toBe("Decline the order");
    expect(declineAsk(14)).toBe("Decline all 14 orders? Each customer is told you cannot take their order, and those who paid get their money back.");
    expect(declineAsk(1)).toBe("Decline the order? The customer is told you cannot take it, and gets their money back if they paid.");
  });

  it("sends what was shown with Remove and Decline", () => {
    const list = [{ refund_kobo: 700_000 }, {}, { refund_kobo: 350_000 }, { refund_kobo: -5 }];
    expect(outRequest("remove", list, "pl")).toEqual({ orders: "remove", place_id: "pl", expect_count: 4, expect_refund_kobo: 1_050_000 });
    expect(outRequest("decline", list)).toEqual({ orders: "decline", expect_count: 4, expect_refund_kobo: 1_050_000 });
    expect(outRequest("keep", list, "pl")).toEqual({ orders: "keep", place_id: "pl" });
    expect(outRequest("remove", [])).toEqual({ orders: "remove", expect_count: 0, expect_refund_kobo: 0 });
  });

  it("knows when the orders changed meanwhile", () => {
    expect(ordersChanged(new ApiError(409, "changed", [], { count: 15, refund_kobo: 4_900_000 }))).toEqual({ count: 15, refund_kobo: 4_900_000 });
    expect(ordersChanged(new ApiError(409, "changed"))).toEqual({ count: 0, refund_kobo: 0 });
    expect(ordersChanged(new ApiError(400, "bad", [], { count: 1 }))).toBeUndefined();
    expect(ordersChanged(new Error("x"))).toBeUndefined();
    expect(CHANGED_LINE).toBe("The orders changed while you looked. Check them again.");
  });

  it("says the money going back under Remove, only when there is some", () => {
    const paid = [{ refund_kobo: 700_000 }, { refund_kobo: 0 }, ...Array.from({ length: 5 }, () => ({ refund_kobo: 700_000 }))];
    expect(removeLine(paid)).toBe("The rest of each order stays · ₦42,000 back to 6 paid customers · each is told");
    expect(removeLine([{}, {}])).toBe("The rest of each order stays · each is told");
    expect(removeLine([{ refund_kobo: 350_000 }])).toBe("The rest of the order stays · ₦3,500 back to 1 paid customer · the customer is told");
    // Paid but nothing to give back (paid as much as is left): not counted.
    expect(removeLine([{ refund_kobo: 350_000 }, { refund_kobo: 0 }, {}])).toBe("The rest of each order stays · ₦3,500 back to 1 paid customer · each is told");
  });

  it("says what was done", () => {
    expect(outNotice("Parfait", { orders: "keep", moved: [], refund_card_kobo: 0 })).toBe("Parfait is out for today.");
    expect(outNotice("Parfait", { orders: "remove", moved: ["A", "B"], refund_card_kobo: 500_000 })).toBe(
      "Parfait is out for today. Taken off 2 orders; each customer is told. ₦5,000 going back to cards.",
    );
    expect(outNotice("Parfait", { orders: "decline", moved: ["A"], refund_card_kobo: 0 })).toBe("Parfait is out for today. 1 order declined; the customer is told.");
    expect(outNotice("Parfait", { orders: "decline", moved: ["A", "B"], refund_card_kobo: 0 })).toBe("Parfait is out for today. 2 orders declined; each customer is told.");
    expect(outNotice("Parfait", { orders: "remove", moved: ["A"], refund_card_kobo: 350_000 })).toBe(
      "Parfait is out for today. Taken off 1 order; the customer is told. ₦3,500 going back to the card.",
    );
    expect(handLine(350_000)).toBe("₦3,500 to send back by hand");
  });
});

describe("a count of 0", () => {
  it("sells it out, unless it has none of its own", () => {
    expect(countedOut({ stock: 0 })).toBe(true);
    expect(countedOut({ stock: 3 })).toBe(false);
    expect(countedOut({ stock: null })).toBe(false);
    expect(countedOut({ stock: 0, choices: [{}] })).toBe(false);
    expect(countedOut(undefined)).toBe(false);
  });
});

describe("to make today", () => {
  const item = (x: Partial<ToMakeItem>): ToMakeItem => ({ product_id: "p", name: "Parfait", kind: "daily", sold: 0, made: 0, to_make: 0, out: false, sold_out: false, ...x });
  it("puts made daily first, then made to order, then counted", () => {
    const s = toMakeSections([item({ kind: "counted" }), item({ kind: "unlimited" }), item({ kind: "to_order" }), item({ kind: "daily" })]);
    expect(s.map((x) => x.title)).toEqual(["Made daily", "Made to order", "Counted stock", "Not limited"]);
  });

  it("says made, to make and sold, and draws the bar", () => {
    expect(madeLine({ made: 177, to_make: 23, sold: 200, limit: 200 })).toBe("177 made · 23 to make · 200 of 200 sold");
    expect(madeLine({ made: 5, to_make: 0, sold: 3 })).toBe("5 made · 0 to make · 3 sold");
    expect(madeBar({ made: 177, sold: 200, limit: 200 })).toEqual({ made: 88.5, toMake: 11.5, label: "177 made, 23 sold and not made yet" });
    expect(madeBar({ made: 0, sold: 0 })).toEqual({ made: 0, toMake: 0, label: "0 made, 0 sold and not made yet" });
  });

  it("keeps +10 made's count only until the list is read again", () => {
    const before = {};
    const after = {};
    const items = [item({ product_id: "a", sold: 30, made: 10, to_make: 20 }), item({ product_id: "b", sold: 5, made: 0, to_make: 5 })];
    // Said over the list on screen, more than it says: shown.
    expect(withMade(items, { a: { made: 20, over: before } }, before)[0]).toMatchObject({ made: 20, to_make: 10 });
    expect(withMade(items, { a: { made: 20, over: before } }, before)[1]).toBe(items[1]);
    // Read again: the list is the truth, even when another device brought it down.
    expect(withMade([item({ product_id: "a", sold: 30, made: 5, to_make: 25 })], { a: { made: 20, over: before } }, after)[0]).toMatchObject({ made: 5, to_make: 25 });
    // Not more than the list says: the list.
    expect(withMade(items, { a: { made: 10, over: before } }, before)[0]).toBe(items[0]);
    expect(withMade(items, { a: { made: 40, over: before } }, before)[0]).toMatchObject({ made: 40, to_make: 0 });
  });

  it("says sold out in words", () => {
    expect(soldOutWords({ out: true, sold_out: true })).toBe("Out for today");
    expect(soldOutWords({ out: false, sold_out: true })).toBe("Sold out");
    expect(soldOutWords({ out: false, sold_out: false })).toBe("");
  });

  it("says the next job and what is left", () => {
    expect(nextLine([{ customer: "K•••", reference: "P-ABC123" }])).toBe("Next: K••• · P-ABC123");
    expect(nextLine([])).toBe("Nothing waiting");
    expect(leftLine({ left: 212, sold: 3 })).toBe("212 left");
    expect(leftLine({ sold: 3 })).toBe("3 sold today");
  });
});

describe("money to send back", () => {
  it("adds up what is still to send, by customer", () => {
    expect(
      sendBackLine([
        { amount_kobo: 200_000, reference: "A", status: "due" },
        { amount_kobo: 150_000, reference: "B", status: "failed" },
        { amount_kobo: 999_900, reference: "C", status: "refunded" },
      ]),
    ).toBe("₦3,500 to send back to 2 customers");
    expect(sendBackLine([{ amount_kobo: 100, reference: "A", status: "due" }])).toBe("₦1 to send back to 1 customer");
  });
  it("says why it is to send by hand", () => {
    expect(sendBackWhy({ how: "card", status: "failed", note: "Paystack said no" })).toBe("The card refund did not go: Paystack said no");
    expect(sendBackWhy({ how: "card", status: "failed" })).toBe("The card refund did not go: send it by hand");
    expect(sendBackWhy({ how: "hand", status: "due" })).toBe("Paid another way: send it by hand");
  });
});
