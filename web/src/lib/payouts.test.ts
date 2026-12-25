import { describe, expect, it } from "vitest";
import { canBeMissing, goneLine, heldLine, listedLine, payoutAmount, payoutDay, payoutHead, payoutLine, payoutState, payoutsPath, toAsk, unheardLine, unlistedLine, type Payout, type PayoutSource } from "./payouts";

const paid: Payout = {
  id: "s1", channel: "paystack/main", name: "Paystack", payout_id: "3090024", status: "paid", net_kobo: 9_820_000, gross_kobo: 10_000_000, fee_kobo: 150_000,
  taken_kobo: 30_000, currency: "NGN", destination: "bank", settled_at: "2026-12-22T00:00:00Z", late: false, payments: 4, unheard: 0, listed: "whole", sent_again: false,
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

  it("has nothing to ask about a failed one that was sent again", () => {
    const failed: Payout = { ...paid, status: "failed" };
    expect(toAsk(failed)).toBe(true);
    const again = { ...failed, sent_again: true };
    expect([payoutState(again).label, payoutState(again).tone, toAsk(again)]).toEqual(["Sent again", "muted", false]);
    expect(payoutHead(again)).toBe("Paystack says this payout failed on 22 Dec 2026. It has sent the money again in a later payout.");
  });

  it("says when its sales are not all here", () => {
    expect(listedLine(paid)).toBe("");
    expect(listedLine({ ...paid, listed: "partly" })).toMatch(/some are not listed here/);
    expect(listedLine({ ...paid, listed: "no" })).toBe("Paystack has not given the sales in this payout. Taskiem keeps asking.");
    const source: PayoutSource = { channel: "paystack/main", name: "Paystack", last_ok_at: null, failing: false, unlisted: 0, terminals: [], connected: true };
    expect(unlistedLine(source)).toBe("");
    expect(unlistedLine({ ...source, unlisted: 1 })).toMatch(/every sale in one of Paystack's payouts\. A sale that may be in it /);
    expect(unlistedLine({ ...source, unlisted: 2 })).toMatch(/every sale in 2 of Paystack's payouts\. A sale that may be in them /);
  });

  it("says when the company is not connected now", () => {
    const source: PayoutSource = { channel: "paystack/main", name: "Paystack", last_ok_at: "2026-12-10T08:00:00Z", failing: false, unlisted: 0, terminals: [], connected: true };
    expect(goneLine(source)).toBe("");
    expect(goneLine({ ...source, connected: false })).toBe("Paystack is not connected now, so what it still holds and any newer payouts are not shown. Taskiem last heard from it on 10 Dec 2026.");
    expect(goneLine({ ...source, connected: false, last_ok_at: null })).toMatch(/not shown\.$/);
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
