import { describe, expect, it } from "vitest";
import { spentAlready, adLines, averageWords, spentOn, countedFromWords, orderedSide, funnelFormName, funnelSourceName, funnelSteps, funnelWords, overWords, type Funnel, type FunnelStep, cancelWords, codeLine, codeWords, confirmLine, countWords, duration, extraWords, firstCallLine, riderTimeWords, speedTiles, timeWords, failWords, madeWords, pct, rateTiles, rateWords, reasonRows, repeatTile, repeatWords, riderRateWords, topFailWords, mineWords, moneyLines, moneyWords, nothingIn, percentText, rowName, ruleTyped, ruleValue, ruleWords, sourceLink, spendWords, type ProfitFigures, type ProfitRow, type SourceSpend } from "./profit";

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
  it("adds up what was spent, and says each part", () => {
    const f = { orders: 1, confirmed: 1, delivered: 1, sales_kobo: 650000, goods_kobo: 200000, delivery_kobo: 100000, adverts_kobo: 150000, commission_kobo: 0, made_kobo: 200000 };
    expect(spentOn(f, "sources")).toEqual({ kobo: 450000, words: "Goods ₦2,000 · Delivery ₦1,000 · Adverts ₦1,500" });
    // Adverts are a source's; a product has its goods alone.
    expect(spentOn(f, "people")).toEqual({ kobo: 300000, words: "Goods ₦2,000 · Delivery ₦1,000" });
    expect(spentOn(f, "products")).toEqual({ kobo: 200000, words: "Goods ₦2,000" });
    expect(averageWords(f)).toBe("");
    expect(averageWords({ ...f, average_kobo: 325049 })).toBe("Average order ₦3,250");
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

describe("how the desk is doing", () => {
  const came = { answered: 50, confirmed: 36, delivered: 31, sent_out: 37, refused: 3, failed: 7 };
  const rates = { confirmation: 0.72, delivery: 31 / 36, success: 31 / 54, refusal: 3 / 37 };
  it("says a share as a percent, and nothing as nothing", () => {
    expect(pct(0.72)).toBe("72%");
    expect(pct(1)).toBe("100%");
    expect(pct(0)).toBe("0%");
    expect(pct(0.996)).toBe("99%");
    expect(pct(0.003)).toBe("under 1%");
    expect(pct(undefined)).toBe("—");
    expect(pct(NaN)).toBe("—");
  });
  it("shows the rates with what each is of", () => {
    expect(rateTiles(f({ orders: 54, came, rates }))).toEqual([
      { name: "Confirmed", value: "72%", of: "36 of 50 answered" },
      { name: "Delivered", value: "86%", of: "31 of 36 confirmed" },
      { name: "Delivered of all", value: "57%", of: "31 of 54 that came" },
      { name: "Refused", value: "8%", of: "3 of 37 sent out" },
    ]);
    // Nothing sent out yet: no rate, never 0%.
    const none = rateTiles(f({ orders: 2, came: { ...came, answered: 0, confirmed: 0, delivered: 0, sent_out: 0, refused: 0 }, rates: { success: 0 } }));
    expect(none.map((t) => t.value)).toEqual(["—", "—", "0%", "—"]);
    expect(none[3]?.of).toBe("None sent out yet");
    expect(rateTiles(f())).toEqual([]);
  });
  it("puts a row's rates in a line", () => {
    expect(rateWords(f({ rates }))).toBe("72% confirmed · 86% delivered · 8% refused");
    expect(rateWords(f({ rates: { confirmation: 0.5 } }))).toBe("50% confirmed");
    expect(rateWords(f({ rates }), "agents")).toBe("86% delivered · 8% refused");
    expect(rateWords(f())).toBe("");
  });
  it("says a rider's rates with their counts", () => {
    expect(riderRateWords(f({ came: { ...came, confirmed: 11, delivered: 9, sent_out: 11, refused: 1 }, rates: { delivery: 9 / 11, refusal: 1 / 11 } }))).toBe("Delivered 9 of 11 (82%) · Refused 1 of 11 (9%)");
    expect(riderRateWords(f({ came: { ...came, sent_out: 0 } }))).toBe("");
  });
  it("ranks the reasons with their shares", () => {
    expect(reasonRows([{ reason: "price", count: 6, share: 0.6 }, { reason: "never_reached", count: 3, share: 0.3 }, { reason: "", count: 1, share: 0.1 }], cancelWords, "order")).toEqual([
      { reason: "price", name: "The price", share: "60%", count: "6 orders" },
      { reason: "never_reached", name: "Never reached", share: "30%", count: "3 orders" },
      { reason: "", name: "No reason given", share: "10%", count: "1 order" },
    ]);
    expect(reasonRows(undefined, failWords, "delivery", "deliveries")).toEqual([]);
    expect(failWords("not_home")).toBe("Nobody was at the address");
    expect(cancelWords("unanswered")).toBe("Nobody answered");
  });
  it("says a rider's most given reason", () => {
    const r = { ...row("r", "Musa"), fail_reasons: [{ reason: "not_home", count: 3, share: 0.6 }, { reason: "refused", count: 2, share: 0.4 }] };
    expect(topFailWords(r)).toBe("Most often not delivered: nobody was at the address (3 of 5)");
    expect(topFailWords(row("r"))).toBe("");
  });
  it("says what adverts brought, only where something was spent", () => {
    expect(adLines(f({ ads: { per_order_kobo: 375000, per_delivered_kobo: 500000, sales_per_naira_kobo: 400, made_per_naira_kobo: 60 } }))).toEqual([
      "Adverts: ₦3,750 an order · ₦5,000 a delivered order",
      "Each ₦1 of adverts: ₦4 of sales, ₦0.60 made",
    ]);
    // An order's cost to the naira.
    expect(adLines(f({ ads: { per_order_kobo: 315413, sales_per_naira_kobo: 392, made_per_naira_kobo: 129 } }))[0]).toBe("Adverts: ₦3,154 an order");
    expect(adLines(f({ ads: { sales_per_naira_kobo: 0, made_per_naira_kobo: -100 } }))).toEqual(["Each ₦1 of adverts: ₦0 of sales, ₦1 lost"]);
    expect(adLines(f())).toEqual([]);
  });
  it("says the desk's confirmation line", () => {
    expect(confirmLine(f({ came, rates }), 7)).toBe("Last 7 days: 72% of the orders answered were confirmed (36 of 50)");
    expect(confirmLine(f({ came: { ...came, answered: 0 } }), 7)).toBe("");
    expect(confirmLine(f(), 7)).toBe("");
  });
});

describe("how fast, the average order, the extra and the codes", () => {
  it("says a time as an owner reads it", () => {
    expect(duration(0)).toBe("under 1m");
    expect(duration(0.4)).toBe("under 1m");
    expect(duration(25)).toBe("25m");
    expect(duration(60)).toBe("1h");
    expect(duration(80)).toBe("1h 20m");
    expect(duration(23 * 60 + 59)).toBe("23h 59m");
    expect(duration(24 * 60)).toBe("1d");
    expect(duration(27 * 60 + 10)).toBe("1d 3h");
    expect(duration(47 * 60 + 50)).toBe("2d");
  });
  it("shows how fast, leaving out what has nothing behind it", () => {
    const times = { first_call: { minutes: 25, of: 36 }, confirm: { minutes: 80, of: 30 } };
    expect(speedTiles(f({ times, average_kobo: 1585400 }))).toEqual([
      { name: "First call", value: "25m", of: "the middle of 36 orders, 8am to 8pm" },
      { name: "Confirmed in", value: "1h 20m", of: "the middle of 30 orders, 8am to 8pm" },
      { name: "Average order", value: "₦15,854", of: "Sales over 41 orders delivered" },
    ]);
    expect(speedTiles(f())).toEqual([]);
    expect(speedTiles(f({ times: { confirm: { minutes: 5, of: 1 } } })).map((t) => t.name)).toEqual(["Confirmed in"]);
  });
  it("says a row's times", () => {
    const times = { first_call: { minutes: 12, of: 9 }, confirm: { minutes: 95, of: 7 }, delivery: { minutes: 55, of: 12 } };
    expect(timeWords(f({ times }), "people")).toBe("First call 12m · Confirmed in 1h 35m (8am to 8pm)");
    expect(timeWords(f({ times }), "agents")).toBe("Delivers in 55m from taking it (the middle of 12 deliveries)");
    expect(riderTimeWords(f({ times: { delivery: { minutes: 30, of: 1 } } }))).toBe("Delivers in 30m from taking it (the middle of 1 delivery)");
    expect(timeWords(f({ times }), "products")).toBe("");
    expect(timeWords(f(), "people")).toBe("");
    expect(timeWords(f(), "agents")).toBe("");
  });
  it("puts the average order after the sales", () => {
    expect(moneyWords(f({ average_kobo: 325000, commission_kobo: 0 }), true, "people")).toBe("Sales ₦6,500 · Average order ₦3,250 · Goods ₦4,000 · Delivery ₦2,000");
    expect(moneyWords(f({ average_kobo: 325000 }), false, "states")).toBe("Sales ₦6,500 · Average order ₦3,250");
    // An average to the naira.
    expect(moneyWords(f({ average_kobo: 2583887 }), false, "people")).toBe("Sales ₦6,500 · Average order ₦25,839");
  });
  it("says how a product's orders took the extra", () => {
    expect(extraWords(f({ extra: { took: 3, of: 12, share: 0.25, added_kobo: 900000 } }))).toBe("Took the extra: 3 of 12 orders (25%), ₦9,000 more");
    expect(extraWords(f())).toBe("");
  });
  it("says a code's figures", () => {
    const code = { ...row("SAVE10", "SAVE10"), orders: 12, discount_kobo: 1800000, rates: { delivery: 0.75 } };
    expect(codeWords(code)).toBe("₦18,000 off · 75% delivered");
    expect(codeLine(code, 30)).toBe("Last 30 days: 12 orders · ₦18,000 off · 75% delivered");
    expect(codeLine({ ...code, rates: {} }, 30)).toBe("Last 30 days: 12 orders · ₦18,000 off");
    expect(codeLine(undefined, 30)).toBe("");
    expect(codeLine({ ...code, orders: 0 }, 30)).toBe("");
    expect(rowName("codes", row("SAVE10"))).toBe("SAVE10");
  });
  it("says the desk's first call line", () => {
    expect(firstCallLine(f({ times: { first_call: { minutes: 25, of: 36 } } }))).toBe("First call in 25m, the middle of 36 orders (8am to 8pm)");
    expect(firstCallLine(f())).toBe("");
  });
});

describe("repeat buyers", () => {
  const f = (repeat?: ProfitFigures["repeat"]) => ({ orders: 0, confirmed: 0, delivered: 4, sales_kobo: 0, goods_kobo: 0, delivery_kobo: 0, adverts_kobo: 0, commission_kobo: 0, made_kobo: 0, repeat }) as ProfitFigures;
  it("says the share of delivered orders from a buyer who had one before", () => {
    expect(repeatTile(f({ buyers: 1, of: 4, share: 0.25 }))).toEqual({ name: "Repeat buyers", value: "25%", of: "1 of 4 delivered, from a buyer who had one before" });
    expect(repeatTile(f({ buyers: 0, of: 1, share: 0 }))?.of).toBe("0 of 1 delivered, from a buyer who had one before");
    expect(repeatWords(f({ buyers: 2, of: 3, share: 2 / 3 }))).toBe("Repeat buyers 67% (2 of 3 delivered)");
  });
  it("says nothing with no phone to tell by", () => {
    expect(repeatTile(f())).toBeUndefined();
    expect(repeatTile(f({ buyers: 0, of: 0, share: 0 }))).toBeUndefined();
    expect(repeatWords(f())).toBe("");
  });
});

describe("from visit to delivered", () => {
  const step = (x: Partial<FunnelStep>): FunnelStep => ({ key: "a", visits: 0, orders: 0, answered: 0, confirmed: 0, delivered: 0, rates: {}, ...x });
  const s = step({ visits: 120, orders: 14, answered: 12, confirmed: 9, delivered: 6, rates: { ordered: 14 / 120, confirmation: 0.75, success: 6 / 14 } });

  it("draws four steps against the visits", () => {
    expect(funnelSteps(s)).toEqual([
      { name: "Visits", count: 120, figure: "120", share: "", of: "", width: 100 },
      { name: "Ordered", count: 14, figure: "14", share: "12%", of: "of visits", width: 12 },
      { name: "Confirmed", count: 9, figure: "9", share: "75%", of: "of those answered", width: 8 },
      { name: "Delivered", count: 6, figure: "6", share: "43%", of: "of orders", width: 5 },
    ]);
    expect(orderedSide(s)).toBe("12% ordered");
    expect(funnelWords(step({ visits: 3356, orders: 412, rates: { ordered: 412 / 3356 } }))).toBe("3,356 visits, 412 ordered (12% of visits), 0 confirmed, 0 delivered");
    expect(funnelWords(s)).toBe("120 visits, 14 ordered (12% of visits), 9 confirmed (75% of those answered), 6 delivered (43% of orders)");
  });

  it("never says over 100%: more orders than visits has no share, and the bars stay inside", () => {
    const over = step({ visits: 2, orders: 3, answered: 3, confirmed: 3, over: true, rates: { confirmation: 1 } });
    const steps = funnelSteps(over);
    expect(steps[1]?.share).toBe("—");
    expect(Math.max(...steps.map((x) => x.width))).toBe(100);
    expect(funnelWords(over)).toBe("2 visits, 3 ordered, 3 confirmed (100% of those answered), 0 delivered");
    expect(overWords(over)).toBe("More orders than visits counted, so there is no share of visits.");
    expect(overWords(step({ orders: 1, over: true }))).toBe("Orders came with no visit counted, so there is no share of visits.");
    expect(overWords(s)).toBe("");
    expect(orderedSide(over)).toBe("—");
    expect(orderedSide(step({}))).toBe("—");
  });

  it("an empty step has no bars and no shares, never 0%", () => {
    expect(funnelSteps(step({})).map((x) => [x.width, x.share])).toEqual([[0, ""], [0, "—"], [0, "—"], [0, "—"]]);
    expect(funnelWords(step({ visits: 1 }))).toBe("1 visit, 0 ordered, 0 confirmed, 0 delivered");
  });

  it("names forms and sources", () => {
    expect(funnelFormName(step({ front: "Ear cleaner" }))).toBe("Ear cleaner");
    expect(funnelFormName(step({}))).toBe("Your shop");
    expect(funnelSourceName(step({ key: "ig-ad1", name: "IG advert" }))).toBe("IG advert");
    expect(funnelSourceName(step({ key: "ig-ad1" }))).toBe("ig-ad1");
    expect(funnelSourceName(step({ key: "" }))).toBe("No link word");
    expect(funnelSourceName(step({ key: "~" }))).toBe("Other links");
  });

  it("says from when visits are counted, when it matters", () => {
    const f = (total: FunnelStep, from: string): Funnel => ({ from, to: "2026-12-22T15:00:00+01:00", began: "2026-12-20", total, forms: [], sources: [] });
    expect(countedFromWords(f(step({}), "2026-12-20T00:00:00+01:00"), "2026-12-16T00:00:00+01:00")).toBe(
      "No visit to your order forms has been counted in these days yet. Visits are counted from 20 Dec 2026, the day this was turned on.",
    );
    expect(countedFromWords(f(s, "2026-12-20T00:00:00+01:00"), "2026-12-16T00:00:00+01:00")).toBe("Visits are counted from 20 Dec 2026, the day this was turned on, so these figures start that day.");
    expect(countedFromWords(f(s, "2026-12-16T00:00:00+01:00"), "2026-12-16T00:00:00+01:00")).toBe("");
  });
  it("finds what is entered already for a day or a month", () => {
    const of = (id: string, day: string, whole_month: boolean) => ({ id, word: "fb", day, whole_month, amount_kobo: 500000, entered_by: "" });
    const list = [of("a", "2026-12-20", false), of("b", "2026-12-01", true)];
    expect(spentAlready(list, "fb", "2026-12-20", false)?.id).toBe("a");
    expect(spentAlready(list, "fb", "2026-12-01", false)).toBeUndefined();
    expect(spentAlready(list, "fb", "2026-12-20", true)?.id).toBe("b");
    expect(spentAlready(list, "ig", "2026-12-20", false)).toBeUndefined();
  });
});
