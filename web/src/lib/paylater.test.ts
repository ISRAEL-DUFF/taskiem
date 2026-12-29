import { describe, expect, it } from "vitest";
import type { DocCard } from "./linkchat";
import { cardSub, cardLine } from "./linkchat";
import { cardStatus } from "./cardframe";
import { isMissingNews, overLimitWords, type OrderLater } from "./orderpay";
import { laterEnd, laterTerms, limitHint, nowOrders, stopAsk, untilDay, type PaysLater } from "./paylater";
import { sellerAsk, sellerLine, type TradeOrder } from "./tradeorders";

const R = "Rivers Foods";
const g = (more: Partial<PaysLater>): PaysLater => ({ link: "l", business: "b", name: R, no_limit: false, needs_limit: false, owed_kobo: 0, ...more });

describe("who can pay later", () => {
  it("says each one's terms and what is left", () => {
    expect(laterTerms(g({ limit_kobo: 50_000_000, terms_days: 30 }))).toBe("₦500,000 limit · 30 days");
    expect(laterTerms(g({ no_limit: true, terms_days: 1 }))).toBe("No limit · 1 day");
    expect(laterTerms(g({ needs_limit: true }))).toBe("No limit set. Their orders wait for you.");
    expect(laterEnd(g({ limit_kobo: 100, left_kobo: 0 }))).toEqual({ words: "₦0 left", warn: true });
    expect(laterEnd(g({ limit_kobo: 50_000_000, left_kobo: 32_000_000 }))).toEqual({ words: "₦320,000 left", warn: false });
    expect(laterEnd(g({ no_limit: true, owed_kobo: 6_400_000 }))).toEqual({ words: "₦64,000 owed", warn: false });
    expect(laterEnd(g({ needs_limit: true }))).toEqual({ words: "Set a limit", warn: true });
  });
  it("says how often the others order", () => {
    const now = new Date("2026-05-01T09:00:00Z");
    const o = { link: "l", business: "b", name: R };
    expect(nowOrders({ ...o, orders: 0 }, now)).toBe("No orders yet");
    expect(nowOrders({ ...o, orders: 1, last_order_at: "2025-12-31T23:30:00Z" }, now)).toBe("1 order · last on 1 Jan");
    expect(nowOrders({ ...o, orders: 12, last_order_at: "2025-12-21T09:00:00Z" }, now)).toBe("12 orders · last on 21 Dec 2025");
  });
  it("says what a limit leaves, what stopping means, and until when", () => {
    expect(limitHint(50_000_000, 18_000_000)).toBe("They owe ₦180,000 now, so ₦320,000 is left.");
    expect(limitHint(100, 18_000_000)).toBe("They owe ₦180,000 now, so nothing is left.");
    expect(limitHint(100, 0)).toBe("");
    expect(stopAsk(R, 100).body).toContain("They still owe you ₦1, due as agreed.");
    expect(untilDay("2027-01-03T23:30:00Z")).toBe("4 January");
  });
});

const now = Date.parse("2026-12-28T12:00:00+01:00");
const card = (doc: "order" | "purchase", event: string, later: OrderLater, more: Partial<DocCard> = {}): DocCard => ({ doc, event, reference: "PO-0007", amount_kobo: 5_600_000, later, ...more });
const said = (c: DocCard, current?: DocCard) => [cardLine(c, false, R), cardSub(c, now, R, current), cardStatus(current ?? c, now).word];

describe("an order paid later on the seller's terms, on its card", () => {
  it("says who pays, and why it waits", () => {
    expect(said(card("order", "auto_accepted", { terms_days: 30 }))).toEqual(["Order PO-0007 was accepted by itself", "₦56,000 · they pay later, within 30 days", "Accepted"]);
    expect(said(card("purchase", "auto_accepted", { terms_days: 30 }))).toEqual([`${R} accepted order PO-0007`, "₦56,000 · you pay later, within 30 days", "Accepted"]);
    expect(said(card("purchase", "accept", {}, { note: "Thank you", was_kobo: 6_000_000 }))[1]).toBe("₦56,000 · was ₦60,000 · you pay later · “Thank you”");
    const over = card("order", "ordered", { terms_days: 30, limit_kobo: 50_000_000, left_kobo: 2_000_000, over_kobo: 3_600_000 });
    expect(said(over)).toEqual([`${R} sent order PO-0007`, "₦56,000 · to pay later. It waits for you: it is ₦36,000 over their limit", "New"]);
    expect(said(over, card("order", "accept", {}))[1]).toBe("₦56,000 · to pay later");
    expect(said(card("order", "ordered", { needs_limit: true }, { waits: { why: "limit" } }))[1]).toBe("₦56,000 · to pay later. It waits for you: they have no limit yet");
    // An older server says nothing of it: as it read before.
    expect(cardSub({ ...over, later: undefined }, now, R)).toBe("₦56,000");
  });
  it("on the order's page", () => {
    expect(overLimitWords({ terms_days: 30, limit_kobo: 50_000_000, left_kobo: 2_000_000, over_kobo: 3_600_000 }, R)).toBe(
      `This order is ₦36,000 over ${R}'s limit, so it waits for you. They have ₦20,000 left of ₦500,000. Accept it and they pay within 30 days.`,
    );
    expect(overLimitWords({ limit_kobo: 5_000, over_kobo: 100 }, R)).toContain("They have nothing left of ₦50. Accept it and they pay later.");
    expect(overLimitWords(undefined, R)).toContain("past the credit limit");
  });
});

describe("money back for what did not come of a bill paid already", () => {
  const back = (status: "due" | "short" | "sent", more = {}): OrderLater => ({ terms_days: 30, refund: { status, amount_kobo: 560_000, missing: true, ...more } });
  it("is told on the order's own steps", () => {
    expect(said(card("purchase", "agree", back("due")))).toEqual([`${R} agreed the count of order PO-0007`, "₦5,600 for what did not come is on its way to your wallet", "Count agreed"]);
    const short = card("order", "refund_short", back("short", { short_kobo: 440_000 }));
    expect(said(short)).toEqual(["Not all of order PO-0007 came", "₦5,600 · your wallet has ₦1,200. Add ₦4,400 and the refund goes by itself", "Refund waiting"]);
    expect(cardStatus(short, now)).toMatchObject({ step: 3 });
    expect(cardStatus(short, now)).not.toHaveProperty("steps");
    // Sent since: the older card asks for nothing.
    const sent = card("order", "refunded", back("sent"));
    expect(said(short, sent)[1]).toBe("₦5,600");
    expect(said(card("purchase", "refunded", back("sent")))[0]).toBe("₦5,600 is back in your wallet");
    expect(isMissingNews(card("purchase", "refunded", back("sent")))).toBe(true);
  });
  it("and on its page", () => {
    const o = { status: "delivered", buyer_name: R, later: back("short", { short_kobo: 440_000 }) } as TradeOrder;
    expect(sellerAsk(o)).toBe(`Add ₦4,400 to your wallet and ₦5,600 for what did not come goes back to ${R} by itself.`);
    expect(sellerLine({ supplier: R, seller_status: "delivered", link_id: "l", later: back("sent") })).toBe("₦5,600 for what did not come is back in your wallet.");
  });
});
