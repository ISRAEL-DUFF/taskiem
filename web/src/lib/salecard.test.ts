import { describe, expect, it } from "vitest";
import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { SaleChatCard } from "../pages/ChatSaleCard";
import {
  lowWords,
  paidHowWords,
  parseSaleCard,
  receiptSharedLine,
  receiptShareWords,
  soldWords,
  type SaleCard,
} from "./salecard";

const RICE = { name: "Rice, 25kg bag", quantity: 3, unit: "bag", price_kobo: 4_800_000, line_kobo: 14_400_000 };
const GARRI = { name: "Garri", quantity: 1, unit: "bag", price_kobo: 3_800_000, line_kobo: 3_800_000 };
const OIL = { name: "Vegetable oil, 25L", quantity: 2, unit: "", price_kobo: 6_100_000, line_kobo: 12_200_000 };
const card: SaleCard = {
  sale_id: "s1",
  reference: "S-7QX4KD",
  amount_kobo: 14_400_000,
  paid_how: "cash",
  lines: [RICE],
  left: [
    { name: "Rice, 25kg bag", unit: "bag", left: 3, reorder_level: 5 },
    { name: "Garri", unit: "bag", left: 11, reorder_level: null },
  ],
};

describe("the Sale card's words", () => {
  it("reads its text, and nothing else", () => {
    expect(parseSaleCard(JSON.stringify(card))).toEqual(card);
    expect(parseSaleCard(JSON.stringify({ ...card, left: undefined }))?.left).toEqual([]);
    expect(parseSaleCard("Sold 3 Rice")).toBeNull();
    expect(parseSaleCard(JSON.stringify({ reference: "S-1" }))).toBeNull();
  });

  it("says how it was paid", () => {
    expect(["cash", "transfer", "pos", "credit"].map(paidHowWords)).toEqual(["Cash", "Transfer", "POS", "On credit"]);
  });

  it("says what was sold in one short line", () => {
    expect(soldWords([RICE])).toBe("3 Rice, 25kg bag at ₦48,000");
    expect(soldWords([RICE, GARRI])).toBe("3 Rice, 25kg bag, 1 Garri");
    expect(soldWords([RICE, GARRI, OIL])).toBe("3 Rice, 25kg bag, 1 Garri and 1 more");
    expect(soldWords([])).toBe("");
  });

  it("names only the items at or under their reorder level", () => {
    expect(lowWords(card.left)).toEqual(["Rice, 25kg bag: 3 left · you reorder at 5"]);
    expect(lowWords([{ name: "Salt", unit: "", left: 5, reorder_level: 5 }])).toEqual(["Salt: 5 left · you reorder at 5"]);
    expect(lowWords([{ name: "Salt", unit: "", left: 6, reorder_level: 5 }])).toEqual([]);
  });

  it("shares the receipt in the founder's words", () => {
    expect(receiptShareWords("Mama Put Stores", "https://x/r")).toBe("Receipt from Mama Put Stores: https://x/r");
    expect(receiptSharedLine("S-7QX4KD")).toBe("Receipt for S-7QX4KD shared");
  });
});

describe("SaleChatCard", () => {
  const html = renderToString(createElement(SaleChatCard, { card, when: "You, 10:14" }));
  it("shows the sale, its stock line and its two buttons", () => {
    expect(html).toContain("Sale · S-7QX4KD");
    expect(html).toContain('class="tk-pill plain">Cash<');
    expect(html).toContain("₦144,000");
    expect(html).toContain("3 Rice, 25kg bag at ₦48,000");
    expect(html).toContain('class="tk-sale-low" data-testid="sale-low">Rice, 25kg bag: 3 left · you reorder at 5<');
    expect(html).not.toContain("Garri: 11");
    expect(html).toMatch(/<button[^>]*class="tk-alert-soft"[^>]*>See the sale<\/button>/);
    expect(html).toMatch(/<button[^>]*class="tk-alert-go"[^>]*>Send receipt<\/button>/);
    expect(html).toContain("You, 10:14");
  });
});
