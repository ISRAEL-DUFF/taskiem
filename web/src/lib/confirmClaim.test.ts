import { describe, expect, it } from "vitest";
import { afterLine, claimConfirmBody, claimWho, countedLine, firstWhich, waitingCovers, waitingLine, type PaymentClaim } from "./claims";
import { cardStatus } from "./cardframe";
import { cardLine, type DocCard } from "./linkchat";

const claim = (more: Partial<PaymentClaim> = {}): PaymentClaim => ({
  id: "c-1",
  invoice_number: "INV-0004",
  from: "Mama Tunde",
  amount_kobo: 800000,
  how: "transfer",
  status: "open",
  created_at: "2026-12-20T10:00:00Z",
  left_kobo: 2500000,
  ...more,
});
const waiting = { entry_id: "e-9", amount_kobo: 800000, channel: "gtbank/current", received_at: "2026-12-20T09:00:00Z", name_matches: true };
const counted = { entry_id: "e-1", amount_kobo: 800000, channel: "cash", received_at: "2026-12-20T09:00:00Z", by_name: "Sam", on_kobo: 800000, on_number: "INV-0003", here: false };

describe("confirming a payment they say they made", () => {
  it("chooses the money waiting, and nothing where a payment counted already could be it", () => {
    expect(firstWhich(claim())).toBe("apart");
    expect(firstWhich(claim({ waiting }))).toBe("waiting");
    expect(firstWhich(claim({ waiting: { ...waiting, amount_kobo: 700000 } }))).toBe("apart");
    expect(firstWhich(claim({ counted }))).toBeNull();
    expect(firstWhich(claim({ counted, waiting }))).toBeNull();
    expect(waitingCovers(claim({ waiting }), 900000)).toBe(false);
    expect(waitingCovers(claim(), 1)).toBe(false);
  });

  it("sends which money it is", () => {
    const c = claim({ counted, waiting });
    expect(claimConfirmBody(c, "same", 900000, "cash", "2026-12-19")).toEqual({ amount_kobo: 800000, how: "transfer", same_entry_id: "e-1" });
    expect(claimConfirmBody(c, "waiting", 800000, "transfer", "2026-12-19")).toEqual({ amount_kobo: 800000, how: "transfer", paid_on: "2026-12-19", entry_id: "e-9" });
    expect(claimConfirmBody(c, "apart", 900000, "cash", "2026-12-19")).toEqual({ amount_kobo: 900000, how: "cash", paid_on: "2026-12-19", apart: true });
  });

  it("says what each money is, and what is left after", () => {
    expect(countedLine(counted, "today")).toBe("₦8,000 was counted on INV-0003 already by Sam (today).");
    expect(countedLine({ ...counted, by_name: "Taskiem" }, "today")).toBe("₦8,000 was counted on INV-0003 already (today).");
    expect(waitingLine(waiting, "Mama Tunde", "today")).toBe("₦8,000 came into Gtbank (current) from Mama Tunde (today). It is waiting in To match.");
    expect(waitingLine({ ...waiting, channel: "cash", name_matches: false }, "Mama Tunde", "today")).toBe("₦8,000 came in (today). It is waiting in To match.");
    expect([claimWho("M•••"), claimWho("Mama Tunde")]).toEqual(["the customer", "Mama Tunde"]);
    expect(afterLine(2500000, 800000, "Mama Tunde")).toBe("₦17,000 left after this. A receipt goes to Mama Tunde.");
    expect(afterLine(800000, 800000, "Mama Tunde")).toBe("Paid in full after this. A receipt goes to Mama Tunde.");
    expect(afterLine(500000, 800000, "Mama Tunde")).toBe("₦3,000 more than is left: kept as their credit. A receipt goes to Mama Tunde.");
  });
});

describe("a bill changed or cancelled by its supplier", () => {
  const card = (event: string): DocCard => ({ doc: "bill", event, reference: "INV-0004", id: "INV-0004", amount_kobo: 2800000 });
  it("says so on its card", () => {
    expect(cardStatus(card("amended"))).toEqual({ word: "Changed", tone: "warn" });
    expect(cardStatus(card("voided"))).toEqual({ word: "Cancelled", tone: "danger" });
    expect(cardLine(card("amended"), false, "Dangote")).toContain("changed invoice");
    expect(cardLine(card("voided"), false, "Dangote")).toContain("cancelled invoice");
  });
});
