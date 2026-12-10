import { describe, expect, it } from "vitest";
import { lineEach, phoneLooksRight, receiptFacts, receiptWhen, type SaleReceipt } from "./receipt";

const rc: SaleReceipt = {
  business: "Ada's Supermarket",
  reference: "S-7QX4KD",
  sold_at: "2026-12-10T09:05:00Z",
  lines: [{ item: "Indomie", quantity: 2, price_kobo: 25_000, line_kobo: 50_000 }],
  amount_kobo: 50_000,
  paid_how: "cash",
  paid: "paid",
  tendered_kobo: 100_000,
  change_kobo: 50_000,
  sold_by: "Chi Okafor",
};

describe("a sale's receipt", () => {
  it("says how it was paid, the change, where the money is and who sold it", () => {
    expect(receiptFacts(rc)).toEqual([
      ["Paid by", "Cash"],
      ["Given", "₦1,000"],
      ["Change", "₦500"],
      ["Status", "Paid"],
      ["Sold by", "Chi Okafor"],
    ]);
    expect(
      receiptFacts({ ...rc, paid_how: "transfer", paid: "waiting", tendered_kobo: undefined, change_kobo: undefined, sold_by: undefined }),
    ).toEqual([
      ["Paid by", "Transfer"],
      ["Status", "Waiting for the money"],
    ]);
    expect(receiptFacts({ ...rc, paid_how: "credit", paid: "credit", tendered_kobo: undefined })[1]).toEqual(["Status", "To be paid"]);
  });

  it("writes a line's count and price, and the time in Lagos", () => {
    expect(lineEach({ item: "Indomie", quantity: 2, price_kobo: 25_000, line_kobo: 50_000 })).toBe("2 × ₦250");
    expect(receiptWhen(rc.sold_at)).toBe("10 Dec 2026, 10:05");
    expect(receiptWhen("nonsense")).toBe("");
  });

  it("knows a phone number from something else", () => {
    expect(phoneLooksRight("0803 123 4567")).toBe(true);
    expect(phoneLooksRight("+234-803-123-4567")).toBe(true);
    expect(phoneLooksRight("12345")).toBe(false);
    expect(phoneLooksRight("ada@shop.test")).toBe(false);
  });
});
