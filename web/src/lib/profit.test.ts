import { describe, expect, it } from "vitest";
import { countWords, deliveredShare, madeWords, mineWords, moneyLines, moneyWords, nothingIn, percentText, rowName, ruleTyped, ruleValue, ruleWords, sourceLink, spendWords, type ProfitFigures, type ProfitRow, type SourceSpend } from "./profit";

const f = (over: Partial<ProfitFigures> = {}): ProfitFigures => ({
  orders: 100, confirmed: 62, delivered: 41, sales_kobo: 650000, goods_kobo: 400000, delivery_kobo: 200000, adverts_kobo: 150000, commission_kobo: 32500, made_kobo: -132500, ...over,
});
const row = (key: string, name = ""): ProfitRow => ({ ...f(), key, name });

describe("what the desk made", () => {
  it("knows a period with nothing in it", () => {
    const none = { orders: 0, confirmed: 0, delivered: 0, sales_kobo: 0, goods_kobo: 0, delivery_kobo: 0, adverts_kobo: 0, commission_kobo: 0, made_kobo: 0 };
    expect(nothingIn(none)).toBe(true);
    expect(nothingIn({ ...none, orders: 1 })).toBe(false);
    expect(nothingIn({ ...none, adverts_kobo: 150000, made_kobo: -150000 })).toBe(false);
  });
  it("says the counts that explain the money", () => {
    expect(countWords(f())).toBe("100 orders · 62 confirmed · 41 delivered");
    expect(countWords(f({ orders: 1 }))).toBe("1 order · 62 confirmed · 41 delivered");
    expect(countWords(f(), "agents")).toBe("41 delivered");
    expect(deliveredShare(f())).toBe("41%");
    expect(deliveredShare(f({ orders: 0 }))).toBe("");
  });
  it("names a row that has no name", () => {
    expect(rowName("sources", row("facebook-dec", "Facebook Dec"))).toBe("Facebook Dec");
    expect(rowName("sources", row("tunde"))).toBe("tunde");
    expect(rowName("sources", row(""))).toBe("No source");
    expect(rowName("people", row(""))).toBe("Nobody yet");
    expect(rowName("people", row("u-1"))).toBe("Someone who has left");
    expect(rowName("agents", row("r-1"))).toBe("A rider who has left");
    expect(rowName("states", row(""))).toBe("No area");
  });
  it("shows costs only to those who may see them", () => {
    expect(moneyLines(f(), false)).toEqual([["Sales", "₦6,500"]]);
    expect(moneyLines(f(), true).map((l) => l[0])).toEqual(["Sales", "Goods", "Delivery", "Adverts", "Sales people"]);
    expect(moneyLines(f(), true, "products").map((l) => l[0])).toEqual(["Sales", "Goods"]);
    expect(moneyLines(f(), true, "people").map((l) => l[0])).toEqual(["Sales", "Goods", "Delivery", "Sales people"]);
    expect(moneyWords(f({ units: 4, delivery_kobo: 0 }), true, "products")).toBe("4 sold · Sales ₦6,500 · Goods ₦4,000");
    expect(moneyWords(f({ commission_kobo: 0 }), true, "people")).toBe("Sales ₦6,500 · Goods ₦4,000 · Delivery ₦2,000");
  });
  it("says made or lost", () => {
    expect(madeWords(1750000)).toBe("Made ₦17,500");
    expect(madeWords(-132500)).toBe("Lost ₦1,325");
    expect(madeWords(0)).toBe("Made ₦0");
  });
  it("says and reads a commission rule", () => {
    expect(percentText(250)).toBe("2.5%");
    expect(ruleWords({ user_id: null, kind: "percent", value: 500 })).toBe("5% of what the buyer paid");
    expect(ruleWords({ user_id: "u", kind: "amount", value: 50000 })).toBe("₦500 an order");
    expect(ruleValue("percent", "2.5")).toEqual({ value: 250, problem: "" });
    expect(ruleValue("percent", "101").problem).toBe("A percent is 100 at most.");
    expect(ruleValue("percent", "five").problem).toBe("Enter a percent, as 5 or 2.5.");
    expect(ruleValue("amount", "₦1,500")).toEqual({ value: 150000, problem: "" });
    expect(ruleValue("amount", "").problem).toBe("Enter an amount in naira.");
    expect(ruleTyped({ user_id: null, kind: "percent", value: 250 })).toBe("2.5");
    expect(ruleTyped({ user_id: null, kind: "amount", value: 50000 })).toBe("500");
  });
  it("makes a source's link and says its spending", () => {
    expect(sourceLink("https://ada.example/shop", "facebook-dec")).toBe("https://ada.example/shop?src=facebook-dec");
    expect(sourceLink("https://ada.example/shop?x=1", "tunde")).toBe("https://ada.example/shop?x=1&src=tunde");
    const s = (over: Partial<SourceSpend>): SourceSpend => ({ id: "1", word: "w", day: "2026-12-08", whole_month: false, amount_kobo: 150000, entered_by: "", ...over });
    expect(spendWords(s({}))).toBe("₦1,500 on 8 Dec 2026");
    expect(spendWords(s({ day: "2026-12-01", whole_month: true, amount_kobo: 3100000 }))).toBe("₦31,000 for December 2026");
  });
  it("says a sales person's own figures", () => {
    expect(mineWords({ orders: 4, confirmed: 3, delivered: 2, commission_kobo: 50000 })).toBe("4 orders · 3 confirmed · 2 delivered · You earned ₦500");
    expect(mineWords({ orders: 1, confirmed: 0, delivered: 0, commission_kobo: 0 })).toBe("1 order · 0 confirmed · 0 delivered");
  });
});
