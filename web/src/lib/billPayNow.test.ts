import { describe, expect, it } from "vitest";
import {
  afterPayNow,
  approversWords,
  payingNow,
  payNowFee,
  payNowKey,
  payNowSaid,
  pendingLine,
  proofWay,
  routeWords,
  underWay,
  walletShortWords,
  walletWay,
  WALLET_TO_WALLET,
  WALLET_WAY_WORDS,
} from "./billPayNow";
import { orderWays } from "./paybytransfer";

const bill = (over: Record<string, unknown> = {}) => ({
  status: "open",
  due_kobo: 8_300_000,
  paying_kobo: 0,
  supplier_name: "Dangote Depot",
  ways_to_pay: ["transfer", "taskiem", "wallet_now", "checkout"] as string[] | null,
  pending: null as never,
  ...over,
});

describe("Pay from wallet on a bill: the ways", () => {
  it("is offered as the server's ways say, never guessed", () => {
    expect(walletWay({ ways_to_pay: ["transfer", "taskiem", "wallet_now"] })).toBe("now");
    expect(walletWay({ ways_to_pay: ["transfer", "taskiem", "wallet_approval"] })).toBe("approval");
    expect(walletWay({ ways_to_pay: ["transfer", "checkout"] })).toBeNull();
    expect(walletWay({ ways_to_pay: [] })).toBeNull();
    expect(walletWay({})).toBeNull();
    expect(walletWay({ ways_to_pay: null })).toBeNull();
    expect(WALLET_WAY_WORDS).toEqual({ now: "Pay from wallet", approval: "Ask to pay from wallet" });
  });

  it("the other ways to pay never hold the wallet's", () => {
    expect(orderWays(["transfer", "taskiem", "wallet_now", "checkout"])).toEqual(["transfer", "taskiem", "checkout"]);
  });

  it("asks the PIN where it may pay this one, a passkey beside it where this browser has one", () => {
    expect(proofWay(["pin", "fingerprint", "passkey"], true)).toEqual({ pin: true, passkey: true });
    expect(proofWay(["pin", "fingerprint", "passkey"], false)).toEqual({ pin: true, passkey: false });
    expect(proofWay(["fingerprint", "passkey"], true)).toEqual({ pin: false, passkey: true });
    expect(proofWay(["passkey"], false)).toEqual({ pin: false, passkey: false });
    expect(proofWay([], true)).toEqual({ pin: false, passkey: false });
  });

  it("says how it goes and its fee", () => {
    expect(routeWords({ route: "wallet", note: "ignored" })).toBe(WALLET_TO_WALLET);
    expect(routeWords({ route: "bank", note: "By bank transfer to GTBank · Arrives in minutes" })).toBe("By bank transfer to GTBank · Arrives in minutes");
    expect(routeWords({ route: "bank", note: "", fee_kobo: 5_375 })).toBe("By bank transfer · Fee ₦53.75");
    expect(routeWords({ route: "bank", note: "" })).toBe("By bank transfer · A small bank fee");
    expect(payNowFee({ route: "wallet", fee_kobo: 5_000 })).toBe(0);
    expect(payNowFee({ route: "bank", fee_kobo: 5_000 })).toBe(5_000);
    expect(payNowFee({ route: "bank" })).toBe(0);
  });

  it("names who approves", () => {
    expect(approversWords(["Tunde"])).toBe("Tunde");
    expect(approversWords(["Tunde", "Ada", " "])).toBe("Tunde and Ada");
    expect(approversWords(["Tunde", "Ada", "Bola"])).toBe("Tunde, Ada and Bola");
    expect(approversWords([])).toBe("the owner");
    expect(approversWords(undefined, "a second person")).toBe("a second person");
  });

  it("a new key for each payment", () => {
    expect(payNowKey()).toMatch(/^bp-/);
    expect(payNowKey()).not.toBe(payNowKey());
  });
});

describe("a payment of the bill under way: never Pay again", () => {
  it("waits while one is paying or sent for approval, not once paid", () => {
    expect(underWay(bill())).toBe(false);
    expect(underWay(bill({ paying_kobo: 8_300_000 }))).toBe(true);
    expect(underWay(bill({ pending: { state: "approval", since: "" } }))).toBe(true);
    expect(underWay(bill({ status: "paid", paying_kobo: 8_300_000 }))).toBe(false);
    expect(payingNow(bill({ pending: { state: "paying", since: "" } }))).toBe(true);
    expect(payingNow(bill({ pending: { state: "approval", since: "" }, paying_kobo: 1 }))).toBe(false);
  });

  it("says it in a line", () => {
    expect(pendingLine(bill())).toBe("");
    expect(pendingLine(bill({ pending: { state: "paying", amount_kobo: 8_300_000, since: "" } }))).toBe("Paying ₦83,000…");
    expect(pendingLine(bill({ paying_kobo: 5_000_000 }))).toBe("Paying ₦50,000…");
    expect(pendingLine(bill({ pending: { state: "approval", approvers: ["Tunde"], since: "" } }))).toBe("Sent to Tunde to approve");
    expect(pendingLine(bill({ pending: { state: "setup_approval", approvers: [], since: "" } }))).toBe(
      "Waiting for a second person to approve paying bills from your wallet",
    );
    expect(pendingLine(bill({ status: "paid", pending: { state: "paying", since: "" } }))).toBe("");
  });

  it("is under way at once after pay-now answered, until read again", () => {
    const paying = afterPayNow(bill(), { state: "paying", payment: { amount_kobo: 8_300_000 } });
    expect(underWay(paying)).toBe(true);
    expect(pendingLine(paying)).toBe("Paying ₦83,000…");
    const paid = afterPayNow(bill(), { state: "paid" });
    expect(paid.status).toBe("paid");
    expect(paid.ways_to_pay).toEqual([]);
    expect(underWay(paid)).toBe(false);
    expect(pendingLine(afterPayNow(bill(), { state: "approval", approvers: ["Tunde"] }))).toBe("Sent to Tunde to approve");
    expect(afterPayNow(bill(), { state: "failed", reason: "no" })).toEqual(bill());
  });
});

describe("pay-now's answer, in words", () => {
  const b = { supplier_name: "Dangote Depot", due_kobo: 8_300_000 };
  it("as the phone says it", () => {
    expect(payNowSaid({ state: "paid", payment: { amount_kobo: 8_300_000 } }, b)).toEqual({ words: "Paid ₦83,000 to Dangote Depot", error: false });
    expect(payNowSaid({ state: "paying" }, b).words).toBe("Paying Dangote Depot. The bill turns Paid when it lands.");
    expect(payNowSaid({ state: "approval", approvers: ["Tunde"] }, b).words).toBe("Sent to Tunde to approve");
    expect(payNowSaid({ state: "failed", reason: "Their wallet is closed." }, b)).toEqual({ words: "Their wallet is closed.", error: true });
    expect(payNowSaid({ state: "failed" }, b).words).toBe("Not paid. Nothing left your wallet.");
    expect(payNowSaid({ state: "setup_approval", approvers: ["Ada"] }, b).words).toBe("Waiting for Ada to approve paying bills from your wallet");
  });
  it("the first payment says paying bills is now on", () => {
    expect(payNowSaid({ state: "paid", turned_on: true }, b).words).toBe("Paid. Paying bills from your wallet is now on. Change it in Money › Bills.");
  });
});

describe("a wallet with less than the bill", () => {
  it("says how much more to add", () => expect(walletShortWords(500000)).toBe("Add ₦5,000 to it, then pay this."));
});
