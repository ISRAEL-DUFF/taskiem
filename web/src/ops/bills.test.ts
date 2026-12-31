import { describe, expect, it } from "vitest";
import { betweenWords, billerWords, boughtWords, cameWords, fromWalletWords, purchaseStatus, riderPayWords, whyWords } from "./bills";

describe("purchases, in words", () => {
  it("names one", () => {
    expect(boughtWords({ category: "data", biller: "MTN", product: "1GB", prepaid: false })).toBe("Data, MTN 1GB");
    expect(boughtWords({ category: "electricity", biller: "Ikeja Electric", product: "Prepaid", prepaid: true })).toBe("Prepaid electricity, Ikeja Electric");
    expect(purchaseStatus({ status: "sending", stuck: false })).toBe("On its way");
    expect(purchaseStatus({ status: "sending", stuck: true })).toBe("Nobody knows how it ended");
    expect(whyWords({ why: "" })).toBe("");
  });
  it("leaves the buyer's side out of a biller's failures", () => {
    expect(billerWords(0, 0, 0)).toBe("None bought");
    expect(billerWords(12, 5, 2)).toBe("12 bought, 5 not delivered (50%); 2 stopped by the buyer’s side");
    expect(billerWords(3, 0, 3)).toBe("3 bought, none failed; 3 stopped by the buyer’s side");
  });
  it("says what came of asking again", () => {
    expect(cameWords({ came: "delivered", did: "moved", provider: "iswallet" })).toContain("its buyer is told");
    expect(cameWords({ came: "failed", did: "settle", provider: "iswallet" })).toContain("two people settle it");
    expect(cameWords({ came: "failed", did: "differs", provider: "iswallet" })).toContain("Nothing was changed");
    expect(cameWords({ came: "no_answer", did: "", provider: "" })).toBe("iswallet did not answer. Ask again in a few minutes.");
  });
  it("counts bills between businesses, and riders", () => {
    expect(betweenWords({ paid: 1, late: 0, unknown: 2, unmatched: 0, oldest: null })).toEqual(["1 bill paid from Taskiem in the last 30 days.", "2 payments nobody knows the end of."]);
    expect(fromWalletWords({ paid: 2, late: 1, slow: 0, unmatched: 1, oldest: null })).toEqual([
      "2 orders and invoices paid from a Taskiem wallet and counted, in the last 30 days.",
      "1 payment arrived an hour ago or more and not counted yet. Taskiem keeps trying.",
      "1 payment the order or invoice could not take. It waits in the business’s To match.",
    ]);
    expect(riderPayWords({ stopped: 1, stopped_kobo: 500000, unsure: 0, slow: 0, riders_late: 2, cash_kobo: 100000 })).toEqual([
      "1 payout stopped, ₦5,000 in all. The business checks its bank, then marks any that did not arrive as not paid.",
      "2 riders holding ₦1,000 of its cash past its limit.",
    ]);
  });
});
