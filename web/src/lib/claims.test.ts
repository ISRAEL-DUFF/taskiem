import { describe, expect, it } from "vitest";
import { cardStatus } from "./cardframe";
import { paymentHowLine, paymentWhoLine, type InvoicePayment } from "./invoices";
import { cardLine, type DocCard } from "./linkchat";

// Confirming a payment made outside Taskiem (invoices-and-money-log.md §6.10).
describe("a claim's card and the payments it becomes", () => {
  const card = (status: "open" | "confirmed" | "not_received"): DocCard => ({
    doc: "invoice",
    event: "declared",
    reference: "INV-0001",
    amount_kobo: 800000,
    claim: { id: "c1", status, amount_kobo: 800000, how: "transfer" },
  });
  it("says where the claim stands on each side", () => {
    expect(cardStatus(card("open")).word).toBe("Paid, they say");
    expect(cardStatus(card("confirmed")).word).toBe("Counted");
    expect(cardStatus(card("not_received")).word).toBe("Not received");
    expect(cardLine(card("open"), false, "Xenos cloud")).toBe("Xenos cloud says it paid by transfer");
    expect(cardLine(card("confirmed"), false, "Xenos cloud")).toBe("Xenos cloud said it paid by transfer · you confirmed it");
    expect(cardLine(card("confirmed"), true, "Mama Tunde")).toBe("You said you paid by transfer · Mama Tunde confirmed it");
  });
  it("a payment says how and who paid, who confirmed it by name, never ids", () => {
    const p: InvoicePayment = {
      id: "P1", amount_kobo: 800000, payment_id: "biz_5c96", how: "manual", by: "01a1c3fe-6b7d", reasons: [], created_at: "2026-12-15T13:52:00Z",
      method: "transfer", claimed: true, by_name: "Ada", payer: "XENOS CLOUD",
    };
    expect(paymentHowLine(p)).toBe("Transfer from XENOS CLOUD");
    expect(paymentWhoLine(p)).toBe("Confirmed by Ada");
    expect(paymentWhoLine({ ...p, claimed: false })).toBe("Matched by Ada");
    expect(paymentHowLine({ ...p, method: "cash", payer: undefined })).toBe("Cash");
  });
});
