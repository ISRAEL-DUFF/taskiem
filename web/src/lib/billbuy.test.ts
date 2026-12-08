import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  billsNotAvailable,
  billAmountProblem,
  billBody,
  billDigits,
  billOutcome,
  billWhat,
  customerProblem,
  dataPlanWords,
  guessWords,
  isBill,
  noProvider,
  productLine,
  tokenGroups,
  whichOf,
  type BillBiller,
} from "./billbuy";
import { purposeOf, purposeWords } from "./payments";

const mtn: BillBiller = {
  id: "mtn",
  name: "MTN Airtime",
  short_name: "MTN",
  category: "airtime",
  customer_field: "phone",
  meter_types: null,
  min_amount_kobo: 5_000,
  max_amount_kobo: 5_000_000,
  fixed_price: false,
};

describe("a meter's token", () => {
  it("is shown in groups of four", () => {
    expect(tokenGroups("12345678901234567890")).toBe("1234 5678 9012 3456 7890");
    expect(tokenGroups("1234-5678-9012-3456-7890")).toBe("1234 5678 9012 3456 7890");
    expect(tokenGroups("123456")).toBe("1234 56");
    expect(tokenGroups("")).toBe("");
  });
});

describe("what a purchase buys", () => {
  const bill = (category: "airtime" | "data" | "electricity" | "tv", over = {}) => ({
    amount_kobo: 1_000_000,
    bank_name: "MTN",
    bill: { category, biller: "MTN Airtime", product: null, meter_type: null, ...over },
  });
  it("in words", () => {
    expect(billWhat({ ...bill("airtime"), amount_kobo: 50_000 })).toBe("₦500 MTN airtime");
    expect(billWhat(bill("data", { product: "1GB, 7 days" }))).toBe("MTN 1GB data, 7 days");
    expect(billWhat({ ...bill("electricity", { biller: "Ikeja Electric", meter_type: "prepaid" }), bank_name: "Ikeja Electric" })).toBe("₦10,000 Ikeja Electric prepaid");
    expect(billWhat({ ...bill("tv", { biller: "DStv", product: "DStv Compact" }), bank_name: "DStv" })).toBe("DStv Compact");
    expect(dataPlanWords("500MB")).toBe("500MB data");
    expect(productLine({ name: "2GB, 30 days", amount_kobo: 200_000 })).toBe("2GB, 30 days · ₦2,000");
  });
  it("is a purchase by its kind", () => {
    expect(isBill({ kind: "bill" })).toBe(true);
    expect(isBill({ kind: "transfer" })).toBe(false);
    expect(isBill(undefined)).toBe(false);
  });
  it("says how it went", () => {
    expect(billOutcome({ status: "paid", reason: null, fee_kobo: 10_000 })).toBe("Bought. The fee was ₦100.");
    expect(billOutcome({ status: "prepared", reason: null, fee_kobo: null, bill: { customer_field: "meter_number", has_token: false } })).toMatch(/name found/);
  });
  it("shows a network guessed from the number only when it differs", () => {
    expect(guessWords({ network_guess: "MTN", biller: "Airtel" })).toMatch(/looks like MTN/);
    expect(guessWords({ network_guess: null, biller: "Airtel" })).toBeNull();
  });
  it("has its purposes in words, which a transfer is not for", () => {
    expect(purposeWords({ purpose: "utilities", purpose_note: "" })).toBe("Electricity");
    expect(purposeOf("electricity")).toBeUndefined();
  });
});

describe("the form", () => {
  it("reads numbers as people type them", () => {
    expect(billDigits("+234 803 123 4567")).toBe("08031234567");
    expect(customerProblem("phone", "0803 123 4567")).toBeNull();
    expect(customerProblem("phone", "0803")).toMatch(/11 digits/);
    expect(customerProblem("meter_number", "45012345678")).toBeNull();
    expect(customerProblem("smartcard_number", "70271")).toMatch(/10 to 12/);
  });
  it("keeps the amount within what the biller sells", () => {
    expect(billAmountProblem(mtn, "20")).toBe("MTN sells from ₦50.");
    expect(billAmountProblem(mtn, "500")).toBeNull();
    expect(billAmountProblem(mtn, "100k")).toMatch(/up to ₦50,000/);
  });
  it("makes the purchase's body", () => {
    expect(billBody({ category: "airtime", biller: mtn, payee: "", number: "0803 123 4567", amount: "500" })).toEqual({
      category: "airtime",
      from: "tools",
      biller_id: "mtn",
      customer: "08031234567",
      amount_kobo: 50_000,
    });
    expect(
      billBody({ category: "data", payee: "@adeyemi", number: "", amount: "9", product: { code: "mtn-1gb", name: "1GB", amount_kobo: 100_000 } }),
    ).toEqual({ category: "data", from: "tools", product_code: "mtn-1gb", payee: "@adeyemi" });
  });
  it("reads the server's questions", () => {
    const which = new ApiError(409, "Which network?", [], { code: "which_biller", options: [mtn] });
    expect(whichOf(which)).toEqual({ code: "which_biller", billers: [mtn], message: "Which network?" });
    expect(whichOf(new ApiError(400, "x", [], { code: "amount" }))).toBeNull();
    expect(noProvider(new ApiError(409, "x", [], { code: "no_provider" }))).toBe(true);
  });
  it("says a kind with nothing to buy just now in its own words", () => {
    expect(billsNotAvailable("airtime")).toBe("Airtime isn't available just now. Try again later.");
    expect(billsNotAvailable("data")).toBe("Data plans aren't available just now. Try again later.");
    expect(billsNotAvailable("electricity")).toBe("Electricity isn't available just now. Try again later.");
    expect(billsNotAvailable("tv")).toBe("TV subscriptions aren't available just now. Try again later.");
  });
});
