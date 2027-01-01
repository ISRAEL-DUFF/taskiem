import { describe, expect, it } from "vitest";
import { fieldLabel, fieldValue, subjectWords } from "./approvals";

describe("an approval's subject in words", () => {
  it("leads with the amount in naira, who it goes to and the account", () => {
    const w = subjectWords({ amount_kobo: 4500000, to: "Kunle Supplies", bank: "GTBank", account_number: "0123454821", note: "Friday run" });
    expect(w.amount).toBe("₦45,000");
    expect(w.to).toBe("Kunle Supplies");
    expect(w.account).toBe("GTBank ••4821");
    expect(w.rest).toEqual([["Note", "Friday run"]]);
  });

  it("takes any field in kobo as the amount, and a plain amount as written", () => {
    expect(subjectWords({ fee_kobo: 150050 }).amount).toBe("₦1,500.50");
    expect(subjectWords({ amount: 250000 }).amount).toBe("250,000");
  });

  it("lists the rest by label, and leaves out what is not a plain value", () => {
    const w = subjectWords({ bvn_checked: true, due_date: "2026-10-31", lines: [1, 2], meta: { a: 1 } });
    expect(w.amount).toBeUndefined();
    expect(w.rest).toEqual([
      ["Bvn checked", "Yes"],
      ["Due date", "2026-10-31"],
    ]);
  });

  it("says a payment's codes in words", () => {
    const w = subjectWords({ payee: "Bayo Rice Mills", account_name: "BAYO RICE MILLS", account: "••6789", amount_naira: 45000, for: "delivery", needs_ok: true, why: "limit,first" });
    expect(w).toEqual({
      amount: "₦45,000",
      to: "Bayo Rice Mills",
      account: "••6789",
      rest: [
        ["The bank says", "BAYO RICE MILLS"],
        ["What for", "A delivery"],
        ["Why it needs an OK", "It is over the limit of the person who asked. Your business never paid this account before"],
      ],
    });
  });

  it("says a riders' payout: who gets what, the cash taken off, who is not paid", () => {
    const w = subjectWords({ riders: 2, total_naira: 2300, pay: "Musa (MUSA BELLO): NGN 1500, after NGN 500 of cash they hold is taken off; Tunde (TUNDE ADE): NGN 800.5", not_paid: "Bola", accounts: [{ account_number: "0123456789" }] });
    expect(w).toEqual({
      amount: "₦2,300",
      to: "2 riders",
      rest: [
        ["Musa (MUSA BELLO)", "₦1,500, after ₦500 of cash they hold is taken off"],
        ["Tunde (TUNDE ADE)", "₦800.50"],
        ["Not paid: no bank account yet", "Bola"],
      ],
    });
  });

  it("says nothing for a subject that is not fields", () => {
    for (const s of [null, undefined, "pay", 12, [1]]) expect(subjectWords(s)).toEqual({ rest: [] });
  });

  it("labels and values", () => {
    expect(fieldLabel("amount_kobo")).toBe("Amount");
    expect(fieldLabel("week")).toBe("Week");
    expect(fieldValue("count", 1200)).toBe("1,200");
  });
});
