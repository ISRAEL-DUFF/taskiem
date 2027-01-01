import { describe, expect, it } from "vitest";
import { sentWords, lossAsk, agentAway, agentSub, agentsFirst, cashAgeWords, cashProblem, cashWithRiders, lateDaysProblem, lateDaysWords, lateWords, type RiderCashAges, holdingWords, nairaShort, owedNow, owedWords, quantityWords, sendProblem, sendingWords, sendingsFor, statementLines, typedKobo, type Agent, type AgentHolding, type AgentStatement, type StockSending } from "./agents";

const holding = (over: Partial<AgentHolding>): AgentHolding => ({ rider_id: "r", stock_item_id: "i", item: "Ear cleaner", count: 0, on_way: 0, lost: 0, ...over });
const agent = (name: string, holdings: AgentHolding[] = [], zones: string[] = []): Agent => ({ id: name, name, zones, active: true, holdings, keeps_fee: false, owed_kobo: 0 });

describe("stock with agents", () => {
  it("says a quantity with its unit", () => {
    expect(quantityWords(20)).toBe("20");
    expect(quantityWords(20, "pack")).toBe("20 packs");
    expect(quantityWords(1, "pack")).toBe("1 pack");
  });
  it("says what a rider holds", () => {
    expect(holdingWords(holding({ count: 18 }))).toBe("18 with them");
    expect(holdingWords(holding({ count: 3, on_way: 5, lost: 2, unit: "pack" }))).toBe("3 packs with them · 5 on the way · 2 lost");
    expect(holdingWords(holding({ count: 0, on_way: 20, unit: "bottle" }))).toBe("20 bottles on the way to them");
    expect(holdingWords(holding({ count: 0, on_way: 1, lost: 2 }))).toBe("1 on the way to them · 2 lost");
    expect(holdingWords(holding({ count: 0, lost: 2 }))).toBe("0 with them · 2 lost");
  });
  it("says a rider is on leave, and finds what a holding waits on", () => {
    expect(agentAway({ active: true })).toBe("");
    expect(agentAway({ active: false })).toBe("On leave");
    const s = (id: string, rider_id: string, stock_item_id: string, status: StockSending["status"]) => ({ id, rider_id, stock_item_id, status }) as StockSending;
    const list = [s("1", "r", "i", "sent"), s("2", "r", "i", "arrived"), s("3", "r", "j", "sent"), s("4", "x", "i", "asked"), s("5", "r", "i", "asked")];
    expect(sendingsFor(list, holding({})).map((x) => x.id)).toEqual(["1", "5"]);
  });
  it("says where a rider delivers, and when they hold nothing", () => {
    expect(agentSub(agent("Musa", [], ["Kano"]))).toBe("Kano · Holds none of your stock");
    expect(agentSub(agent("Musa", [holding({ count: 1 })], ["Kano", "Kaduna"]))).toBe("Kano, Kaduna");
    expect(agentSub(agent("Musa"))).toBe("Any area · Holds none of your stock");
  });
  it("says a sending", () => {
    const s = { carrier: "GIG", waybill: "W-1" } as StockSending;
    expect(sendingWords(s, "Musa")).toBe("To Musa by GIG, W-1");
    expect(sendingWords({} as StockSending, "")).toBe("To a rider");
  });
  it("puts those who hold stock first", () => {
    expect(agentsFirst([agent("Zara"), agent("Musa", [holding({ count: 1 })]), agent("Ada")]).map((a) => a.name)).toEqual(["Musa", "Ada", "Zara"]);
  });
  it("says why a quantity cannot be sent", () => {
    const item = { stock_item_id: "i", item: "Ear cleaner", count: 30, shelf: 10 };
    expect(sendProblem("", item)).toBe("");
    expect(sendProblem("5", item)).toBe("");
    expect(sendProblem("0", item)).toContain("whole number");
    expect(sendProblem("2.5", item)).toContain("whole number");
    expect(sendProblem("11", item)).toBe("You have 10 of Ear cleaner on your shelf.");
  });
  const statement = (over: Partial<AgentStatement>): AgentStatement => ({
    rider_id: "r", rider: "Musa", from: "", to: "", keeps_fee: true, delivered: 0, failed: 0, collected_kobo: 0, kept_kobo: 0, fees_due_kobo: 0,
    sent_back_kobo: 0, netted_kobo: 0, owed_kobo: 0, owed_orders: 0, owed_since: null, stock_units: 0, stock_value_kobo: 0, ...over,
  });
  it("says money without empty kobo", () => {
    expect(nairaShort(2750000)).toBe("₦27,500");
    expect(nairaShort(2750050)).toBe("₦27,500.50");
    expect(owedWords(2750000)).toBe("Owes you ₦27,500");
    expect(owedWords(0)).toBe("Owes you nothing");
  });
  it("lays a statement out, leaving out what does not apply", () => {
    expect(statementLines(statement({ delivered: 5, collected_kobo: 3250000, kept_kobo: 500000, sent_back_kobo: 2750000 }))).toEqual([
      ["Delivered", "5"],
      ["Cash collected", "₦32,500"],
      ["Kept as their fees", "₦5,000"],
      ["Sent back", "₦27,500"],
    ]);
    const full = statementLines(statement({ failed: 1, fees_due_kobo: 100000, netted_kobo: 5000, stock_units: 18, stock_value_kobo: 9000000 })).map((l) => l[0]);
    expect(statementLines(statement({ stock_units: 18 })).at(-1)).toEqual(["Your stock with them", "18"]);
    expect(statementLines(statement({ stock_units: 18, stock_value_kobo: 9000000 })).at(-1)).toEqual(["Your stock with them", "18, worth ₦90,000"]);
    expect(full).toEqual(["Delivered", "Could not deliver", "Cash collected", "Fees you pay them", "Sent back", "Set against their pay", "Your stock with them"]);
  });
  it("says what is owed now", () => {
    expect(owedNow(statement({}))).toBe("Nothing is owed.");
    expect(owedNow(statement({ owed_kobo: 550000, owed_orders: 1 }))).toBe("Still owes ₦5,500 for 1 order.");
    expect(owedNow(statement({ owed_kobo: 2750000, owed_orders: 5 }))).toBe("Still owes ₦27,500 for 5 orders.");
  });
  it("checks cash handed in against what is owed", () => {
    expect(cashProblem("", 100)).toBe("");
    expect(cashProblem("5,500", 550000)).toBe("");
    expect(cashProblem("abc", 550000)).toBe("Enter an amount in naira.");
    expect(cashProblem("0", 550000)).toBe("Enter an amount in naira.");
    expect(cashProblem("6000", 550000)).toBe("That is more than they owe (₦5,500).");
    expect(typedKobo("₦5,500.50")).toBe(550050);
  });
});

describe("cash with riders", () => {
  const c = (over: Partial<RiderCashAges> = {}): RiderCashAges => ({ rider_id: "r", under_day_kobo: 650000, days_kobo: 1300000, over_days_kobo: 650000, oldest: "2026-12-18T09:00:00Z", late: true, ...over });
  it("says a rider's cash by its age, leaving out what is nothing", () => {
    expect(cashAgeWords(c())).toBe("₦6,500 under a day · ₦13,000 for 1 to 3 days · ₦6,500 over 3 days");
    expect(cashAgeWords(c({ days_kobo: 0, over_days_kobo: 0 }))).toBe("₦6,500 under a day");
    expect(cashAgeWords(undefined)).toBe("");
  });
  it("adds up the cash with riders", () => {
    expect(cashWithRiders({ riders: [c(), c({ under_day_kobo: 100, days_kobo: 0, over_days_kobo: 0 })], in_today_kobo: 0, late_days: 2 })).toBe(2600100);
    expect(cashWithRiders({ riders: [], in_today_kobo: 0, late_days: 2 })).toBe(0);
  });
  it("says the limit, and why one typed cannot be kept", () => {
    expect(lateDaysWords(2)).toBe("You are told when a rider has held cash for more than 2 days.");
    expect(lateDaysWords(1)).toBe("You are told when a rider has held cash for more than 1 day.");
    expect(lateWords(3)).toBe("Held past your 3 days");
    expect(lateDaysProblem("3")).toBe("");
    expect(lateDaysProblem("")).toBe("");
    for (const bad of ["0", "31", "1.5", "two", "-1"]) expect(lateDaysProblem(bad)).toBe("Enter a whole number of days, 1 to 30.");
  });
  it("says who was not told, and asks before a loss", () => {
    expect(sentWords({ told: true }, "Musa")).toBe("Sent. It is on the way until they say it arrived.");
    expect(sentWords({ told: false }, "Bayo")).toContain("Bayo is on no chat app yet");
    expect(lossAsk(2, { item: "Ear cleaner", unit: "pack" }, "Musa")).toMatch(/^Record 2 packs? × Ear cleaner as lost with Musa\?/);
    expect(agentAway({ active: true, retired: true })).toBe("Retired");
  });
});
