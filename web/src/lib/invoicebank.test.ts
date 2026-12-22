import { describe, expect, it } from "vitest";
import {
  bankAccountForm,
  bankAccountLine,
  bankAccountProblem,
  bankAccountRequest,
  bankDescriptionLine,
  bankInUseWords,
  bankShort,
  cardBank,
  last4,
  OWN_BANK_NOTE,
  ownBankPayee,
  ownBankPaymentLine,
  ownBankReason,
  paidIntoOwnBank,
  type BusinessBankAccount,
} from "./invoicebank";

const gt: BusinessBankAccount = {
  bank_name: "GTBank",
  bank_code: "058",
  account_number: "0123456789",
  account_name: "ADA STORES LIMITED",
  name_checked: true,
  in_use: true,
  set_at: "2026-12-18T10:00:00Z",
};

describe("the business's own bank account", () => {
  it("names it by its bank and last four digits", () => {
    expect(last4("0123 456 789")).toBe("6789");
    expect(bankShort(gt)).toBe("GTBank ••6789");
    expect(bankShort({ bank_name: " Kuda ", account_number: "" })).toBe("Kuda");
    expect(bankAccountLine(gt)).toBe("GTBank ••6789 · ADA STORES LIMITED");
    expect(bankAccountLine(null)).toBe("None");
    expect(bankAccountLine(undefined)).toBe("None");
  });

  it("says whether customers see it now", () => {
    expect(bankInUseWords(gt).word).toBe("In use");
    const off = bankInUseWords({ ...gt, in_use: false });
    expect(off.word).toBe("Not in use");
    expect(off.line).toMatch(/payments connection or Taskiem wallet/);
  });

  it("starts the form from the saved account, or empty", () => {
    expect(bankAccountForm(gt)).toEqual({ bank: "GTBank", number: "0123456789", name: "ADA STORES LIMITED" });
    expect(bankAccountForm(null)).toEqual({ bank: "", number: "", name: "" });
  });

  it("checks the bank, a 10-digit number and the name's length", () => {
    expect(bankAccountProblem({ bank: " ", number: "0123456789", name: "" })?.at).toBe("bank");
    expect(bankAccountProblem({ bank: "GTBank", number: "01234", name: "" })).toEqual({ at: "number", words: "An account number has 10 digits." });
    expect(bankAccountProblem({ bank: "GTBank", number: "0123 456 789", name: "" })).toBeNull();
    expect(bankAccountProblem({ bank: "GTBank", number: "0123456789", name: "x".repeat(201) })?.at).toBe("name");
  });

  it("sends the bank's code only from a connection's list, and the name only when typed", () => {
    const list = { from: "paystack/main", banks: [{ code: "058", name: "GTBank" }] };
    expect(bankAccountRequest({ bank: "GTBank", number: "0123 456 789", name: "  Ada   Stores " }, list)).toEqual({
      bank_name: "GTBank",
      bank_code: "058",
      account_number: "0123456789",
      account_name: "Ada Stores",
    });
    expect(bankAccountRequest({ bank: "GTBank", number: "0123456789", name: "" }, { from: "", banks: [{ code: "", name: "GTBank" }] })).toEqual({
      bank_name: "GTBank",
      account_number: "0123456789",
    });
    expect(bankAccountRequest({ bank: "Kuda", number: "0123456789", name: "" }, null)).toEqual({ bank_name: "Kuda", account_number: "0123456789" });
  });
});

describe("the customer's invoice card", () => {
  const account = { bank_name: "GTBank", account_number: "0123456789", account_name: "ADA STORES LIMITED" };

  it("offers the bank account only when its ways have bank", () => {
    expect(cardBank({ ways_to_pay: ["bank", "wallet"], bank_account: account })).toBe(account);
    expect(cardBank({ ways_to_pay: ["transfer", "wallet"], bank_account: account })).toBeNull();
    expect(cardBank({ ways_to_pay: ["bank"] })).toBeNull();
    expect(cardBank({ ways_to_pay: ["bank"], bank_account: { ...account, account_number: "" } })).toBeNull();
    expect(cardBank({})).toBeNull();
  });

  it("asks for the invoice's number in the description", () => {
    expect(bankDescriptionLine("INV-0042")).toBe("Put INV-0042 in the transfer's description.");
    expect(bankDescriptionLine(undefined)).toBe("Put the invoice's number in the transfer's description.");
  });
});

describe("a payment into the business's own bank account", () => {
  it("is told by its connection alone", () => {
    expect(paidIntoOwnBank({ connection: "taskiem/wallet_to_bank" })).toBe(true);
    expect(paidIntoOwnBank({ connection: "iswallet/taskiem" })).toBe(false);
    expect(paidIntoOwnBank({ connection: "paystack/main" })).toBe(false);
    expect(paidIntoOwnBank({})).toBe(false);
  });

  it("reads as the server's reason, naming the account at the time", () => {
    const why = "Paid from Tolu's Taskiem wallet into GTBank ••6789";
    expect(ownBankReason(["something else", why])).toBe(why);
    expect(ownBankReason(null)).toBeUndefined();
    expect(ownBankPaymentLine({ payer: "Tolu B.", reasons: [why] })).toBe(why);
    expect(ownBankPaymentLine({ payer: "Tolu B.", reasons: [] })).toBe("From Tolu's Taskiem wallet · into your bank account");
    expect(ownBankPaymentLine({ payer: "Chris", reasons: null })).toBe("From Chris' Taskiem wallet · into your bank account");
    expect(ownBankPaymentLine({ reasons: [] })).toBe("From their Taskiem wallet · into your bank account");
  });
});

describe("paying such an invoice from the wallet", () => {
  const x = { payee: "Ada Stores", account_name: "Ada Stores Limited", bank_name: "GTBank", account: "••6789" };
  const card = { bank_name: "GTBank", account_number: "0123456789", account_name: "ADA STORES LIMITED" };

  it("names the payee in full with the card's number when it is the same account", () => {
    expect(ownBankPayee(x, card)).toBe("Ada Stores Limited · GTBank 0123456789 · their bank account");
  });

  it("keeps the payment's masked number for another account, or none on the card", () => {
    expect(ownBankPayee(x, { ...card, account_number: "0123451111" })).toBe("Ada Stores Limited · GTBank ••6789 · their bank account");
    expect(ownBankPayee({ ...x, account_name: null }, null)).toBe("Ada Stores · GTBank ••6789 · their bank account");
  });

  it("says how it is marked paid", () => {
    expect(OWN_BANK_NOTE).toBe("A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through.");
  });
});
