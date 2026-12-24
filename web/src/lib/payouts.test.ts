import { describe, expect, it } from "vitest";
import { canBeMissing, heldLine, payoutAmount, payoutDay, payoutHead, payoutLine, payoutState, payoutsPath, toAsk, unheardLine, type Payout } from "./payouts";

const paid: Payout = {
  id: "s1", channel: "paystack/main", name: "Paystack", payout_id: "3090024", status: "paid", net_kobo: 9_820_000, gross_kobo: 10_000_000, fee_kobo: 150_000,
  taken_kobo: 30_000, currency: "NGN", destination: "bank", settled_at: "2026-12-22T00:00:00Z", late: false, payments: 4, unheard: 0,
};

describe("payouts", () => {
  it("says how one stands", () => {
    expect(payoutState(paid).label).toBe("Paid");
    expect(payoutState({ ...paid, missing_at: "2026-12-23T09:00:00Z" })).toEqual({ label: "You didn't get it", tone: "danger" });
    expect(payoutState({ ...paid, status: "failed" }).tone).toBe("danger");
    expect(payoutState({ ...paid, status: "pending" }).label).toBe("On its way");
    expect(payoutState({ ...paid, status: "pending", late: true }).label).toBe("Late");
    expect(payoutState({ ...paid, status: "unknown" }).label).toBe("Not known yet");
  });

  it("never says one is paid that the company does not", () => {
    for (const status of ["pending", "failed", "unknown"] as const) expect(payoutHead({ ...paid, status })).not.toMatch(/paid this to your bank/);
    expect(payoutHead(paid)).toBe("Paystack paid this to your bank on 22 Dec 2026.");
    expect(payoutHead({ ...paid, status: "pending", late: true })).toBe("Due on 22 Dec 2026, and Paystack does not say it has paid it.");
  });

  it("says when it went to the balance with the company, not the bank", () => {
    const balance: Payout = { ...paid, name: "Flutterwave", destination: "balance" };
    expect(payoutHead(balance)).toBe("Flutterwave paid this to your Flutterwave balance on 22 Dec 2026.");
    expect(payoutLine(balance)).toBe("22 Dec 2026 · 4 payments · to your Flutterwave balance");
    expect(canBeMissing(balance)).toBe(false);
  });

  it("is said to be missing once, and only when paid", () => {
    expect(canBeMissing(paid)).toBe(true);
    expect(canBeMissing({ ...paid, missing_at: "2026-12-23T09:00:00Z" })).toBe(false);
    expect(canBeMissing({ ...paid, status: "pending" })).toBe(false);
    expect(canBeMissing({ ...paid, net_kobo: 0 })).toBe(false);
    expect(toAsk(paid)).toBe(false);
    expect(toAsk({ ...paid, status: "pending", late: true })).toBe(true);
  });

  it("words its lines", () => {
    expect(payoutLine(paid)).toBe("22 Dec 2026 · 4 payments");
    expect(payoutLine({ ...paid, payments: 0 })).toBe("22 Dec 2026");
    expect(heldLine({ channel: "paystack/main", name: "Paystack", kobo: 1, payments: 1, since: "2026-12-23T23:30:00Z" })).toBe("1 payment since 24 Dec 2026");
    expect(unheardLine(paid)).toBe("");
    expect(unheardLine({ ...paid, unheard: 2 })).toBe("2 payments in it are not in your records.");
    expect(payoutDay("x")).toBe("");
    expect(payoutAmount(150_050, "GHS")).toBe("GHS 1,500.50");
    expect(payoutsPath("a b")).toBe("/v1/money/settlements?before=a+b");
  });
});
