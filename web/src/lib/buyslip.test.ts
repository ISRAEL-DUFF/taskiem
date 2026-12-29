import { describe, expect, it } from "vitest";
import { buyAnswered, buyLines, buyStands, reorderPays, reorderStands, sendReply, sentPays, slipsMove, toPayWords, unaskedPays, yesTo } from "./buyslip";
import { cardStatus, isDiary } from "./cardframe";
import type { DocCard } from "./linkchat";
import { cardLine, cardSub } from "./linkchat";
import { draftPays, laterIn, payBody, payCard, writtenPays, type PayWays } from "./orderpay";
import type { Purchase } from "./purchases";
import { mergeTaskiem, type TaskiemMessage, type TaskiemPurchase, type TaskiemPurchaseOrder } from "./taskiemchat";
import { sellerLine } from "./tradeorders";

const NOW: PayWays = { now: true, default: "now" };
const BOTH: PayWays = { now: true, later: { terms_days: 14, limit_kobo: 100_000_000, left_kobo: 62_000_000 }, default: "now" };
const LATER: PayWays = { now: false, later: { terms_days: 1 }, default: "later" };
const now = new Date(2026, 9, 14, 12, 0);
const by = new Date(2026, 9, 15, 10, 42).toISOString();

const line = (quantity: number, item: string) => ({ item_id: item, item, quantity, cost_kobo: 100, received: 0 });
const order = (id: string, more: Partial<Purchase> = {}): Purchase =>
  ({ id, reference: `P-${id}`, supplier: "Dangote Stores", lines: [line(10, "Rice, 25kg bag")], total_kobo: 39_500_000, status: "drafted", created_at: new Date(2026, 9, 14, 8, 0).toISOString(), pay_ways: NOW, ...more }) as Purchase;
const x = (o: Purchase, more: Partial<TaskiemPurchaseOrder> = {}): TaskiemPurchaseOrder => ({ order: o, state: "drafted", business_link: "l1", connected: true, may_pay: true, ...more });
const msg = (id: string, purchase?: TaskiemPurchase, more: Partial<TaskiemMessage> = {}): TaskiemMessage => ({ id, channel: "web", inbound: false, kind: "text", text: "x", created_at: `2026-10-14T10:0${id}:00Z`, purchase, ...more });
const none = () => new Set<string>();

describe("a slip of orders in the Taskiem chat", () => {
  it("lists what was ordered, short", () => {
    const of = (n: number) => buyLines({ lines: Array.from({ length: n }, (_, i) => line(i + 1, `Item ${i + 1}`)) });
    expect(of(1)).toBe("1 × Item 1");
    expect(of(3)).toBe("1 × Item 1, 2 × Item 2, 3 × Item 3");
    expect(of(5)).toBe("1 × Item 1, 2 × Item 2, 3 more");
  });
  it("says how each is paid", () => {
    expect(unaskedPays(order("a"))).toBe("You pay once they accept");
    expect(unaskedPays(order("a", { pay_ways: LATER }))).toBe("You pay later, in 1 day");
    expect(unaskedPays(order("a", { pay_ways: undefined }))).toBe("");
    expect(sentPays(x(order("a", { pay: { how: "now" } })))).toBe("You pay once they accept");
    expect(sentPays(x(order("a", { later: { terms_days: 14 } })))).toBe("You pay later, in 14 days");
    expect(sentPays(x(order("a", { later: { terms_days: 14, not_given: true } })))).toBe("");
    expect(sentPays(x(order("a"), { business_link: undefined }))).toBe("");
  });
  it("sends back how each is paid, only where that is asked", () => {
    const one: TaskiemPurchase = { kind: "confirm", answer: "yes:q1", orders: [x(order("a"))] };
    expect(sendReply(one, none())).toBe("yes:q1");
    const choice: TaskiemPurchase = { ...one, orders: [x(order("a", { pay_ways: BOTH }))] };
    expect(sendReply(choice, none())).toBe("yes:q1:now");
    expect(sendReply(choice, new Set(["a"]))).toBe("yes:q1:later");
    const three: TaskiemPurchase = { ...one, orders: [x(order("a", { pay_ways: BOTH })), x(order("b")), x(order("c", { pay_ways: BOTH }))] };
    expect(sendReply(three, new Set(["c"]))).toBe("yes:q1:now,-,later");
  });
  it("takes a yes typed for the slip as it stands, while it is the last thing said", () => {
    const slip = msg("1", { kind: "confirm", answer: "yes:q1", orders: [x(order("a", { pay_ways: BOTH }))] });
    const later = (id: string) => new Set(id === "1" ? ["a"] : []);
    for (const w of ["yes", " Yes ", "OK", "send order"]) expect(yesTo(w, [slip], later)).toBe("yes:q1:later");
    expect(yesTo("yes please, later", [slip], later)).toBeUndefined();
    expect(yesTo("yes", [slip, msg("2", undefined, { inbound: true })], later)).toBe("yes:q1:later");
    expect(yesTo("yes", [slip, msg("2")], later)).toBeUndefined();
    expect(yesTo("yes", [msg("1", { kind: "confirm", orders: [x(order("a"))] })], later)).toBeUndefined();
  });
  it("is read again while an order of it may move on", () => {
    expect(slipsMove([msg("1")])).toBe(false);
    expect(slipsMove([msg("1", { kind: "confirm", answer: "yes:q", orders: [] })])).toBe(true);
    expect(slipsMove([msg("1", { kind: "confirm", orders: [x(order("a"), { state: "sent" })] })])).toBe(true);
    expect(slipsMove([msg("1", { kind: "pay", orders: [x(order("a"), { state: "paid" })] })])).toBe(false);
  });
  it("turns to its newest copy, and is not lost to one without it", () => {
    const asked = msg("1", { kind: "confirm", answer: "yes:q1", orders: [x(order("a"))] }, { buttons: [{ id: "b1", title: "Yes" }] });
    const sent = msg("1", { kind: "confirm", orders: [x(order("a"), { state: "sent" })] });
    expect(mergeTaskiem([asked], [sent])).toEqual([sent]);
    expect(mergeTaskiem([sent], [msg("1")])).toEqual([sent]);
  });
  it("tells what became of each", () => {
    const a = order("a", { pay: { how: "now" } });
    expect(buyAnswered(x(a, { state: "sent" }))).toBe("You pay once they accept");
    expect(buyAnswered(x(a, { state: "declined" }))).toBe("They declined it");
    expect(buyAnswered(x({ ...a, seller_note: "No rice today" }, { state: "declined" }))).toBe("They declined it: “No rice today”");
    expect(buyAnswered(x(a, { state: "cancelled" }))).toBe("Nobody owes anything");
    expect(buyStands(x(a, { state: "sent" }), true)).toBe("You pay once they accept");
    expect(buyStands(x(a, { state: "paid" }), false)).toBe("Sent. You pay once they accept");
    expect(buyStands(x(a, { state: "drafted" }), false)).toBe("Not sent");
  });
  it("asks for the money once they accept, or says who is asked", () => {
    const a = order("a", { pay: { how: "now", by } });
    expect(toPayWords(x(a, { state: "to_pay" }), now)).toMatchObject({ word: "To pay", from: "They accepted it", more: "Pay by 10:42 tomorrow, or it cancels itself" });
    expect(toPayWords(x(a, { state: "to_pay", ordered_by: "Tunde" }), now).from).toBe("Tunde ordered 10 × Rice, 25kg bag");
    expect(toPayWords(x(a, { state: "to_pay", reorder: true }), now).from).toBe("They accepted this morning’s reorder");
    expect(toPayWords(x(a, { state: "to_pay", may_pay: false, asked: ["Ada", "Musa"] }), now).more).toBe("Ada and Musa are asked to pay, by 10:42 tomorrow");
    expect(toPayWords(x(a, { state: "to_pay", may_pay: false }), now).more).toBe("Someone who can pay is asked to pay, by 10:42 tomorrow");
    expect(toPayWords(x({ ...a, pay: { how: "now", paid_at: by, paid_how: "wallet" } }, { state: "paid" }), now)).toMatchObject({ word: "Paid", more: "Paid from your wallet. They are preparing it" });
    expect(toPayWords(x({ ...a, pay: { how: "now", unpaid: true } }, { state: "cancelled" }), now)).toMatchObject({ word: "Cancelled", from: "It was not paid in time", more: "Nobody owes anything" });
  });
});

describe("automatic reorders", () => {
  const o = { business: "Dangote Stores", lines: [], total_kobo: 41_300_000 };
  it("say how each is paid, and what became of it", () => {
    expect(reorderPays({ ...o, pay: "later", terms_days: 14, left_kobo: 62_000_000 })).toBe("Pay later: 14 days, ₦620,000 left");
    expect(reorderPays({ ...o, pay: "later" })).toBe("Pay later");
    expect(reorderPays({ ...o, pay: "now" })).toBe("You pay once they accept");
    expect(reorderPays(o)).toBe("");
    expect(reorderStands({ ...o, pay: "later", terms_days: 14, status: "sent" }, true)).toBe("sent, paid in 14 days");
    expect(reorderStands({ ...o, pay: "now", status: "sent" }, true)).toBe("sent, paid once they accept");
    expect(reorderStands({ ...o, pay: "now" }, true)).toBe("going now, paid once they accept");
    expect(reorderStands({ ...o, status: "drafted" }, true)).toBe("waits for a second person to send it");
    expect(reorderStands({ ...o, status: "declined" }, true)).toBe("they declined it");
    expect(reorderStands(o, false)).toBe("not sent, ₦413,000");
  });
});

describe("an order not sent yet", () => {
  it("says how it is paid once it is, not that it is on its way", () => {
    expect([NOW, BOTH, LATER, undefined].map(draftPays)).toEqual(["You pay once they accept.", "Pay once they accept, or in 14 days.", "You pay later, in 1 day.", ""]);
    const p = { supplier: "Dangote Stores", link_id: "l1", seller_status: undefined, status: "drafted", pay_ways: NOW } as Parameters<typeof sellerLine>[0];
    expect(sellerLine(p)).toBe("You pay once they accept.");
    expect(sellerLine({ ...p, status: "sent", pay_ways: undefined })).toBe("On its way to Dangote Stores on Taskiem.");
    expect(laterIn()).toBe("later");
  });
  it("goes with how it is paid, where that is known", () => {
    expect(payBody(undefined, "now")).toEqual({});
    expect(payBody(NOW, "later")).toEqual({ pay: "now" });
    expect(payBody(BOTH, "later")).toEqual({ pay: "later" });
    expect(payBody(LATER, "now")).toEqual({ pay: "later" });
  });
});

describe("an order the seller writes", () => {
  const card = (doc: "order" | "purchase", event: string, more: Partial<DocCard> = {}): DocCard => ({ doc, event, reference: "PO-0007", id: "p7", amount_kobo: 5_600_000, pay: { how: "now" }, ...more });
  it("tells both sides how it is paid", () => {
    const b = card("purchase", "proposed");
    expect([cardLine(b, false, "Bayo Rice Mills"), cardSub(b, now.getTime(), "Bayo Rice Mills"), cardStatus(b).word]).toEqual(["Bayo Rice Mills wrote order PO-0007 for you", "₦56,000 · you pay as you confirm", "To confirm"]);
    expect(cardSub({ ...b, later: { terms_days: 14 } }, now.getTime(), "x")).toBe("₦56,000 · pay as you confirm, or in 14 days");
    expect(cardSub({ ...b, pay: undefined, later: { terms_days: 14 } }, now.getTime(), "x")).toBe("₦56,000 · you pay later, in 14 days");
    const s = card("order", "proposed");
    expect([cardLine(s, true, "Rivers Foods"), cardSub(s, now.getTime(), "Rivers Foods"), cardStatus(s).word]).toEqual(["You wrote order PO-0007 for Rivers Foods", "₦56,000 · they pay as they confirm", "Waiting"]);
    // Nothing is known of it: an older one.
    expect(cardSub({ ...b, pay: undefined }, now.getTime(), "x")).toBe("₦56,000");
    expect(cardStatus({ ...b, pay: undefined }).word).toBe("To confirm");
    // Answered since: the card after it says how it is paid.
    expect(payCard(b, "x", card("purchase", "confirmed"))?.sub).toBe("₦56,000");
  });
  it("is to be paid once it is confirmed", () => {
    const b = card("purchase", "confirmed", { pay: { how: "now", by } });
    expect(payCard(b, "x", undefined, now)).toEqual({ title: "You confirmed order PO-0007", sub: "₦56,000 · pay by 10:42 tomorrow, or it cancels itself" });
    expect(cardStatus(b).word).toBe("To pay");
    expect(isDiary(b, true)).toBe(false);
    expect(isDiary(card("purchase", "confirmed", { pay: undefined }), true)).toBe(true);
    const s = card("order", "confirmed", { pay: { how: "now", by } });
    expect(payCard(s, "Rivers Foods", undefined, now)).toEqual({ title: "Rivers Foods confirmed order PO-0007", sub: "₦56,000 · prepare it once they pay. They have until 10:42 tomorrow" });
    expect(payCard(card("order", "confirmed", { pay: undefined, later: { terms_days: 14 } }), "Rivers Foods")).toEqual({ title: "Rivers Foods confirmed order PO-0007", sub: "₦56,000 · they pay later, within 14 days" });
  });
  it("says how they pay before it goes", () => {
    expect(writtenPays("Rivers Foods")).toBe("Rivers Foods pays as they confirm. If they have not paid in a day, the order cancels itself.");
    expect(writtenPays("Rivers Foods", { terms_days: 14, left_kobo: 62_000_000 })).toBe("Rivers Foods pays as they confirm, or in 14 days: they have ₦620,000 left to use.");
    expect(writtenPays("Rivers Foods", { terms_days: null })).toBe("Rivers Foods pays as they confirm, or later.");
  });
});
