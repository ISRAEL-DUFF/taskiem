import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  billsNotAvailable,
  billAmountProblem,
  billerForNumber,
  billerNamed,
  currentProductOf,
  groupPlans,
  networkKey,
  ownNumber,
  planDays,
  planGroup,
  planSize,
  quickAmounts,
  savedNumber,
  billBody,
  billDigits,
  billFeeWords,
  customerLabel,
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
    // Billers sell whole naira only (iswallet's FRACTIONAL_AMOUNT).
    expect(billAmountProblem(mtn, "500.50")).toBe("Bills are bought in whole naira, like 500 or 1,000.");
  });
  it("says the provider's fee on electricity and TV, known or not", () => {
    expect(billFeeWords({ amount_kobo: 50_000, fee_quote_kobo: null, bill: { fee_on_top: false } })).toBe("No fee");
    expect(billFeeWords({ amount_kobo: 1_000_000, fee_quote_kobo: null, bill: { fee_on_top: true } })).toBe("Plus the provider's fee, taken with it");
    expect(billFeeWords({ amount_kobo: 1_000_000, fee_quote_kobo: 10_000, bill: { fee_on_top: true } })).toBe("₦10,000 + ₦100 provider's fee");
  });
  it("labels the number as the biller calls it", () => {
    expect(customerLabel("smartcard_number", { customer_ref_label: "IUC number" })).toBe("IUC number");
    expect(customerLabel("meter_number", {})).toBe("Meter number");
    expect(productLine({ name: "Ikeja Electric Prepaid", amount_kobo: 0 })).toBe("Ikeja Electric Prepaid");
  });
  it("sends the amount with a meter's plan, which has no price", () => {
    expect(
      billBody({ category: "electricity", payee: "", number: "45012345678", amount: "5000", product: { code: "ie-prepaid", name: "Ikeja Electric Prepaid", amount_kobo: 0 } }),
    ).toEqual({ category: "electricity", from: "tools", product_code: "ie-prepaid", customer: "45012345678", amount_kobo: 500_000 });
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

describe("the familiar flows", () => {
  const net = (id: string, short: string, prefixes?: string[]) => ({ ...mtn, id, name: `${short} Airtime`, short_name: short, prefixes });
  const nets = [net("mtn", "MTN", ["0803", "0806", "0703", "07025"]), net("airtel", "Airtel", ["0802", "0808", "0701"]), net("glo", "Glo", ["0805", "0705"]), net("9mobile", "9mobile", ["0809", "0817"])];

  it("picks the network from the number's first four digits", () => {
    expect(billerForNumber(nets, "0803")?.id).toBe("mtn");
    expect(billerForNumber(nets, "0802 123 4567")?.id).toBe("airtel");
    expect(billerForNumber(nets, "+234 805 111")?.id).toBe("glo");
    expect(billerForNumber(nets, "2348091234567")?.id).toBe("9mobile");
    expect(billerForNumber(nets, "080")).toBeUndefined();
    expect(billerForNumber(nets, "0999 123 4567")).toBeUndefined();
    expect(billerForNumber(nets, "abcd")).toBeUndefined();
    // The longest prefix that fits.
    expect(billerForNumber([net("x", "X", ["0702"]), ...nets], "07025 123456")?.id).toBe("mtn");
  });

  it("guesses nothing when the billers carry no prefixes", () => {
    expect(billerForNumber([net("mtn", "MTN"), net("glo", "Glo", [])], "0803 123 4567")).toBeUndefined();
    expect(billerForNumber(undefined, "0803 123 4567")).toBeUndefined();
  });

  it("knows a network's mark from its biller", () => {
    expect(nets.map((b) => networkKey(b))).toEqual(["mtn", "airtel", "glo", "9mobile"]);
    expect(networkKey({ id: "etisalat-data", name: "Etisalat Data", short_name: "Etisalat" })).toBe("9mobile");
    expect(networkKey({ id: "smile", name: "Smile", short_name: "Smile" })).toBeNull();
    expect(networkKey({ id: "globalcom-x", name: "Global", short_name: "Global" })).toBeNull();
  });

  it("groups plans by how long they last", () => {
    expect([undefined, 0, 1, 2, 7, 8, 30, 31, 90].map(planGroup)).toEqual(["other", "other", "daily", "weekly", "weekly", "monthly", "monthly", "monthly", "other"]);
    const plans = [
      { code: "c", name: "10GB, 30 days", amount_kobo: 500_000, validity_days: 30 },
      { code: "a", name: "500MB, 1 day", amount_kobo: 35_000, validity_days: 1 },
      { code: "b", name: "2GB, 30 days", amount_kobo: 200_000, validity_days: 30 },
      { code: "d", name: "Night plan", amount_kobo: 10_000 },
    ];
    expect(groupPlans(plans).map((g) => [g.title, g.plans.map((p) => p.code)])).toEqual([
      ["Daily", ["a"]],
      ["Monthly", ["b", "c"]],
      ["Other", ["d"]],
    ]);
    expect(planSize("2GB, 30 days")).toBe("2GB");
    expect(planDays({ name: "2GB, 30 days", validity_days: 30 })).toBe("30 days");
    expect(planDays({ name: "500MB, 1 day", validity_days: 1 })).toBe("1 day");
    expect(planDays({ name: "1GB, 7 days" })).toBe("7 days");
    expect(planDays({ name: "Night plan" })).toBe("");
  });

  it("offers quick amounts only within the biller's range", () => {
    expect(quickAmounts("airtime").map((k) => k / 100)).toEqual([100, 200, 500, 1_000, 2_000, 5_000]);
    expect(quickAmounts("airtime", { min_amount_kobo: 15_000, max_amount_kobo: 200_000 }).map((k) => k / 100)).toEqual([200, 500, 1_000, 2_000]);
    expect(quickAmounts("electricity", { min_amount_kobo: 100_000, max_amount_kobo: 50_000_000 }).map((k) => k / 100)).toEqual([1_000, 2_000, 5_000, 10_000, 20_000]);
    expect(quickAmounts("electricity", { min_amount_kobo: 300_000, max_amount_kobo: 0 }).map((k) => k / 100)).toEqual([5_000, 10_000, 20_000]);
    expect(quickAmounts("data")).toEqual([]);
    expect(quickAmounts("tv")).toEqual([]);
  });

  it("finds the bouquet a smartcard is on, by code or name", () => {
    const bouquets = [
      { code: "dstv-padi", name: "DStv Padi" },
      { code: "dstv-compact", name: "DStv Compact" },
      { code: "dstv-compact-plus", name: "DStv Compact Plus" },
    ];
    expect(currentProductOf(bouquets, "dstv-padi")?.name).toBe("DStv Padi");
    expect(currentProductOf(bouquets, "DStv Compact")?.code).toBe("dstv-compact");
    expect(currentProductOf(bouquets, "Compact")?.code).toBe("dstv-compact");
    expect(currentProductOf(bouquets, "Compact Plus")?.code).toBe("dstv-compact-plus");
    expect(currentProductOf(bouquets, "Box Office")).toBeUndefined();
    expect(currentProductOf(bouquets, undefined)).toBeUndefined();
  });

  it("fills a number from the person's phone and saved things", () => {
    expect(ownNumber("+2348031234567")).toBe("08031234567");
    expect(ownNumber(null)).toBe("");
    expect(savedNumber({ details: { phone: "0803 123 4567" } })).toBe("08031234567");
    expect(savedNumber({ details: { number: "45012345678" } })).toBe("45012345678");
    expect(savedNumber({ details: { number: "••5678" } })).toBe("");
    expect(savedNumber({ details: null })).toBe("");
    const tv = [
      { name: "DStv", short_name: "DStv" },
      { name: "GOtv", short_name: "GOtv" },
    ];
    expect(billerNamed(tv, "DSTV")?.short_name).toBe("DStv");
    expect(billerNamed([{ name: "Ikeja Electric", short_name: "IKEDC" }], "Ikeja Electric")?.short_name).toBe("IKEDC");
    expect(billerNamed(nets, "MTN Nigeria")?.id).toBe("mtn");
    expect(billerNamed(tv, "Showmax")).toBeUndefined();
    expect(billerNamed(tv, "")).toBeUndefined();
  });
});
