import { describe, expect, it } from "vitest";
import { purchaseState } from "./buyer";
import { cardStatus, isDiary } from "./cardframe";
import { cardLine, cardSub, type DocCard } from "./linkchat";
import { byWords, payLaterHint, payWords, refundLine, orderToBePaid, toPay, type OrderPay } from "./orderpay";
import { billsDue, ordersDue, owedBySupplier, type Bill } from "./bills";
import { sellerAsk, sellerLine, sellerSteps, type TradeOrder } from "./tradeorders";

const now = new Date(2026, 9, 14, 12, 0);
const by = new Date(2026, 9, 15, 10, 42).toISOString();
const at = new Date(2026, 9, 14, 10, 42).toISOString();
const card = (doc: "order" | "purchase", event: string, pay: Partial<OrderPay> = {}): DocCard => ({
  doc,
  event,
  reference: "PO-0007",
  id: "p7",
  amount_kobo: 5_600_000,
  pay: { how: "now", ...pay },
});
const said = (c: DocCard, mine: boolean, other: string, current?: DocCard) => {
  const s = cardStatus(current ?? c);
  return [cardLine(c, mine, other), cardSub(c, now.getTime(), other, current), s.word, s.step === undefined ? "" : `${s.steps?.[s.step]}`];
};
const B = "Bayo Rice Mills";
const R = "Rivers Foods";

describe("an order paid once it is accepted, on its cards", () => {
  it("says it to the buyer as drawn", () => {
    expect(said(card("purchase", "ordered"), true, B)).toEqual(["You sent order PO-0007", "₦56,000 · you pay once they accept", "Placed", "Placed"]);
    expect(said(card("purchase", "accept", { by }), false, B)).toEqual([`${B} accepted order PO-0007`, "₦56,000 · pay by 10:42 tomorrow, or it cancels itself", "To pay", "Accepted"]);
    expect(said(card("purchase", "paid", { by, paid_at: at, paid_how: "wallet" }), false, B)).toEqual([`${B} is preparing order PO-0007`, "₦56,000 · paid from your wallet", "Paid", "Paid"]);
    expect(said(card("purchase", "unpaid", { unpaid: true }), false, B)).toEqual(["Order PO-0007 was not paid in time", "₦56,000 · nobody owes anything", "Cancelled", ""]);
    expect(said(card("purchase", "dispatched", { paid_at: at }), false, B)[3]).toBe("On the way");
  });
  it("says it to the seller as drawn", () => {
    expect(said(card("order", "ordered"), false, R)).toEqual([`${R} sent order PO-0007`, "₦56,000 · they pay once you accept", "New", "Placed"]);
    expect(said(card("order", "auto_accepted", { by }), false, R)).toEqual(["Order PO-0007 was accepted by itself", "₦56,000 · prepare it once they pay. They have until 10:42 tomorrow", "Not paid yet", "Accepted"]);
    expect(said(card("order", "paid", { paid_at: at }), false, R)).toEqual([`${R} paid for order PO-0007`, "₦56,000 · you can prepare it now", "Paid", "Paid"]);
    expect(said(card("order", "unpaid", { unpaid: true }), false, R)[1]).toBe("₦56,000 · what you kept for it is back in your stock");
    expect(said(card("order", "cancel_asked", { paid_at: at }), false, R)).toEqual([`${R} asked to cancel order PO-0007`, "₦56,000 · they have paid", "Wants to cancel", ""]);
  });
  it("follows the money back on both sides", () => {
    const due = { paid_at: at, refund: { status: "due" as const, amount_kobo: 5_600_000 } };
    expect(said(card("purchase", "cancel_agreed", due), false, B)).toEqual([`${B} agreed to cancel order PO-0007`, "₦56,000 is on its way to your wallet", "Cancelled", "On its way"]);
    const sent = { paid_at: at, refund: { status: "sent" as const, amount_kobo: 5_600_000, sent_at: new Date(2026, 9, 14, 12, 22).toISOString() } };
    expect(said(card("purchase", "refunded", sent), false, B)).toEqual(["₦56,000 is back in your wallet", "For order PO-0007 · today, 12:22", "Refunded", "In your wallet"]);
    expect(said(card("order", "refunded", sent), false, R)).toEqual([`₦56,000 went back to ${R}`, "For order PO-0007, from your wallet · today, 12:22", "Refunded", "In their wallet"]);
    const short = card("order", "refund_short", { paid_at: at, refund: { status: "short", amount_kobo: 5_600_000, short_kobo: 4_400_000 } });
    expect(said(short, true, R)).toEqual(["You cancelled order PO-0007", "₦56,000 · your wallet has ₦12,000. Add ₦44,000 and the refund goes by itself", "Refund waiting", "Cancelled"]);
    expect(isDiary(short, true)).toBe(false);
    expect(isDiary(card("order", "refund_to_send"), true)).toBe(false);
    expect(refundLine({ status: "sent", amount_kobo: 5_600_000, by_hand: true }, false, B)).toBe(`${B} sent ₦56,000 back to you`);
  });
  it("an older card no longer asks for what is done", () => {
    const paid = card("purchase", "paid", { paid_at: at, paid_how: "transfer" });
    expect(said(card("purchase", "accept", { by }), false, B, paid)).toEqual([`${B} accepted order PO-0007`, "₦56,000", "Paid", "Paid"]);
    expect(said(card("order", "ordered"), false, R, card("order", "paid", { paid_at: at }))[1]).toBe("₦56,000");
  });
  it("leaves an order paid later as it was", () => {
    const c = { ...card("purchase", "accept"), pay: undefined };
    expect(cardLine(c, false, B)).toBe(`${B} accepted order PO-0007`);
    expect(cardStatus(c)).toEqual({ word: "Accepted", tone: "lime", step: 1 });
  });
});

it("asks us to pay when we accept their change", () => {
  expect(isDiary(card("purchase", "change_accepted", { by }), true)).toBe(false);
  expect(isDiary(card("purchase", "change_accepted", { by, paid_at: at }), true)).toBe(true);
  expect(isDiary({ ...card("purchase", "change_accepted"), pay: undefined }, true)).toBe(true);
});

describe("the choice and the wait", () => {
  it("says until when", () => {
    expect(byWords(by, now)).toBe("10:42 tomorrow");
    expect(byWords(new Date(2026, 9, 14, 18, 0).toISOString(), now)).toBe("18:00 today");
  });
  it("says what paying later gives", () => {
    expect(payLaterHint({ terms_days: 30, limit_kobo: 1, left_kobo: 32_000_000 }, 5_600_000, B)).toBe("You have ₦320,000 left to use · 30 days to pay");
    expect(payLaterHint({ left_kobo: 4_000_000 }, 5_600_000, B)).toBe(`You have ₦40,000 left. This order is over that, so it waits for ${B}`);
    expect(payLaterHint({ terms_days: 1 }, 1, B)).toBe("1 day to pay");
    expect(payLaterHint({}, 1, B)).toBe("The bill comes with the order, to pay later");
  });
  it("says what happens next", () => {
    expect(payWords("now", true, true)).toBe("An order not paid in a day cancels itself, and nobody owes anything. Delivery as you agree in the chat.");
    expect(payWords("later", true, true)).toBe("Delivery as you agree in the chat. The bill arrives here.");
    expect(payWords("now", false, true)).toBe("You pay once they accept, by wallet or transfer. An order not paid in a day cancels itself, and nobody owes anything. Delivery as you agree in the chat.");
  });
  it("is to pay only between accepted and paid", () => {
    expect(toPay({ how: "now" })).toBe(false);
    expect(toPay({ how: "now", by })).toBe(true);
    expect(toPay({ how: "now", by, paid_at: at })).toBe(false);
    expect(toPay(undefined)).toBe(false);
  });
});

describe("the order's own page", () => {
  const p = { status: "sent" as const, seller_status: "awaiting_payment" as const, cancel_asked_at: undefined };
  it("puts Paid among the buyer's steps", () => {
    expect(purchaseState({ ...p, pay: { how: "now", by } })).toMatchObject({ word: "To pay", step: 1 });
    expect(purchaseState({ ...p, seller_status: "accepted", pay: { how: "now", by, paid_at: at } })).toMatchObject({ word: "Paid", step: 2 });
    expect(purchaseState({ ...p, seller_status: "delivered", pay: { how: "now", paid_at: at } })).toMatchObject({ step: 4 });
    expect(purchaseState({ ...p, seller_status: "accepted" })).toMatchObject({ word: "Accepted", step: 1 });
    expect(sellerLine({ supplier: B, link_id: "l", seller_status: "awaiting_payment", cancel_asked_at: undefined, pay: { how: "now", by } })).toContain("or it cancels itself");
  });
  it("lets the seller cancel an unpaid order, not prepare it", () => {
    const o = { status: "awaiting_payment", buyer_name: R, pay: { how: "now", by } } as TradeOrder;
    expect(sellerSteps(o)).toMatchObject({ ready: false, dispatched: false, delivered: false, cancel: true });
    expect(sellerAsk(o)).toContain(`Prepare it once ${R} pays.`);
  });
});

it("never counts an order waiting to be paid as owed", () => {
  const b = (x: Partial<Bill>) => ({ supplier: "s", supplier_name: B, status: "open", due_kobo: 100, ...x }) as Bill;
  const list = [b({}), b({ pay_by: by, due_kobo: 500 })];
  expect(billsDue(list)).toBe(100);
  expect(ordersDue(list)).toBe(500);
  expect(owedBySupplier(list)[0]?.dueKobo).toBe(100);
});

it("knows an order cancelled before it was paid is not to be paid", () => {
  const pay: OrderPay = { how: "now", by };
  expect(orderToBePaid({ status: "sent", seller_status: "awaiting_payment", pay })).toBe(true);
  expect(orderToBePaid({ status: "cancelled", seller_status: "awaiting_payment", pay })).toBe(false);
  expect(orderToBePaid({ status: "sent", seller_status: "cancelled", pay })).toBe(false);
  expect(orderToBePaid({ status: "sent" })).toBe(false);
});
