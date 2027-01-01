import { describe, expect, it } from "vitest";
import { buyerSteps, handlerAsk, linesTotal, offerLapsed, priceLapsed, sameName, sellerAsk, sellerLine, sellerSteps, stepsFor, tradeStatus, type TradeOrder } from "./tradeorders";

const order: TradeOrder = {
  id: "o1",
  order_reference: "P-ABC123",
  order_status: "received",
  link: "l1",
  buyer: "b1",
  buyer_name: "Ada's Kitchen",
  reference: "P-ABC123",
  lines: [{ item: "Rice", unit: "bag", quantity: 10, price_kobo: 4_000_000 }],
  total_kobo: 40_000_000,
  status: "received",
  invoice_at: "delivered",
  auto_accept: false,
  placed_by_seller: false,
  created_at: "2026-10-31T09:00:00Z",
  updated_at: "2026-10-31T09:00:00Z",
};

describe("orders from linked businesses", () => {
  it("says a status in words", () => {
    expect(tradeStatus("received")).toEqual({ label: "New", tone: "warn" });
    expect(tradeStatus("dispatched").label).toBe("On its way");
    expect(tradeStatus("cancelled").tone).toBe("muted");
  });
  it("offers the seller's steps its status allows", () => {
    const s = sellerSteps(order);
    expect([s.accept, s.change, s.decline, s.delivered, s.cancel]).toEqual([true, true, true, false, false]);
    const live = sellerSteps({ ...order, status: "ready", cancel_asked_at: "x" });
    expect([live.accept, live.dispatched, live.delivered, live.cancel, live.keep]).toEqual([false, true, true, true, true]);
    expect(sellerSteps({ ...order, status: "delivered", short_at: "x" }).agree).toBe(true);
    expect(sellerSteps({ ...order, status: "delivered", short_at: "x", short_agreed_at: "y" }).agree).toBe(false);
  });
  it("says what needs the seller", () => {
    expect(sellerAsk(order)).toBe("Accept it, change it, or decline it.");
    expect(sellerAsk({ ...order, later: { not_given: true }, waits: { why: "later" } })).toBe(
      "You have not let them pay later. Accept it and they get the goods first, then pay you. Or change it, or decline it.",
    );
    expect(sellerAsk({ ...order, status: "accepted", cancel_asked_at: "x" })).toContain("asks to cancel it");
    expect(sellerAsk({ ...order, status: "accepted" })).toBe("");
  });
  it("never offers to accept an offer or a price that has lapsed", () => {
    const offered = { ...order, lines: order.lines.map((l) => ({ ...l, priced_by: "offer" as const })) };
    const lapsed = { ...offered, deal_until: "2020-01-01T09:00:00Z" };
    expect([offerLapsed(lapsed), offerLapsed({ ...lapsed, deal_until: "2999-01-01T09:00:00Z" }), offerLapsed({ ...order, deal_until: "2020-01-01T09:00:00Z" })]).toEqual([true, false, false]);
    expect([sellerSteps(lapsed).accept, sellerSteps(lapsed).change, sellerSteps(lapsed).decline]).toEqual([false, true, true]);
    expect(sellerAsk(lapsed)).toBe("Their offer has lapsed, so it cannot be accepted. Press Change to send them your price, or decline it.");
    const back = { status: "sent", seller_status: "changed", link_id: "l1", supplier: "Kola", change: { lines: [], total_kobo: 1 }, offer: true, deal_until: "2020-01-01T09:00:00Z" } as unknown as Parameters<typeof buyerSteps>[0] & Parameters<typeof sellerLine>[0];
    expect(priceLapsed(back)).toBe(true);
    expect(buyerSteps(back).acceptChange).toBe(false);
    expect(buyerSteps({ ...back, deal_until: "2999-01-01T09:00:00Z" }).acceptChange).toBe(true);
    expect(sellerLine(back)).toBe("The price Kola sent back has lapsed. Ask them to send it again, or cancel the order.");
  });
  it("gives a cashier the steps that set no price", () => {
    const line = (priced_by: "list" | "offer") => ({ item: "Rice", unit: "bag", quantity: 10, price_kobo: 4_000_000, priced_by });
    const priced: TradeOrder = { ...order, lines: [line("list")] };
    expect(stepsFor(priced, true)).toEqual(sellerSteps(priced));
    expect(stepsFor(priced, false)).toMatchObject({ accept: true, decline: true, change: false, cancel: false });
    expect(handlerAsk(priced)).toBe("Accept it, or decline it.");
    // A price the buyer proposed is not theirs to agree; an offer is.
    expect(stepsFor(order, false)).toMatchObject({ accept: false, decline: true });
    expect(handlerAsk(order)).toBe("Ada's Kitchen proposed a price on it, so an owner or admin accepts it. You can decline it.");
    expect(stepsFor({ ...order, lines: [line("offer")] }, false)).toMatchObject({ accept: true, change: true });
    // Under way: ready, sent out and delivered; never cancelled or kept.
    const asked: TradeOrder = { ...priced, status: "ready", cancel_asked_at: "x" };
    expect(stepsFor(asked, false)).toMatchObject({ dispatched: true, delivered: true, cancel: false, keep: false });
    expect(handlerAsk(asked)).toContain("An owner or admin answers this.");
  });
  it("says the seller's side on the buyer's order", () => {
    const p = { supplier: "Dangote", link_id: "l1" };
    expect(sellerLine({ ...p, seller_status: null })).toBe("On its way to Dangote on Taskiem.");
    expect(sellerLine({ ...p, seller_status: "changed" })).toBe("Dangote asks to change it.");
    expect(sellerLine({ ...p, seller_status: "accepted", cancel_asked_at: "x" })).toBe("You asked Dangote to cancel it.");
    expect(sellerLine({ supplier: "Dangote", seller_status: "accepted" })).toBe("");
    // Cancelled while it waited to be paid: whoever did it, never "Dangote cancelled it".
    expect(sellerLine({ ...p, seller_status: "cancelled", pay: { by: "2026-12-30T10:00:00Z" } as never })).toBe("It was cancelled before it was paid. Nobody owes anything.");
  });
  it("offers the buyer's steps", () => {
    const p = { status: "sent" as const, link_id: "l1", seller_status: "changed" as const, change: [] };
    expect(buyerSteps(p)).toEqual({ confirmProposed: false, acceptChange: true, cancel: true, allCame: false, answerDelivery: false });
    expect(buyerSteps({ ...p, status: "confirmed", seller_status: "delivered", change: undefined })).toEqual({
      confirmProposed: false,
      acceptChange: false,
      cancel: false,
      allCame: true,
      answerDelivery: true,
    });
    // Received, by the day's end or All came: only a dispute is still to say.
    expect(buyerSteps({ ...p, status: "received", seller_status: "delivered", change: undefined })).toMatchObject({ allCame: false, answerDelivery: true });
    expect(buyerSteps({ ...p, status: "drafted", seller_status: "proposed" })).toMatchObject({ confirmProposed: true, cancel: true });
    expect(buyerSteps({ ...p, seller_status: "delivered", short_at: "x" }).answerDelivery).toBe(false);
    expect(buyerSteps({ ...p, link_id: undefined }).cancel).toBe(false);
  });
  it("finds the buyer's item of the same name", () => {
    expect(sameName([{ id: "1", name: "Rice " }, { id: "2", name: "Garri" }], "rice")).toBe("1");
    expect(sameName([{ id: "2", name: "Garri" }], "Rice")).toBe("");
    expect(sellerAsk({ ...order, status: "proposed" })).toContain("waiting for them to confirm it");
    expect(sellerSteps({ ...order, status: "proposed" }).cancel).toBe(true);
  });
  it("adds up lines", () => {
    expect(linesTotal([{ quantity: 2, price_kobo: 500 }, { quantity: 1, price_kobo: 100 }])).toBe(1100);
  });
});
