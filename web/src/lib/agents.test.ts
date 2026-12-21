import { describe, expect, it } from "vitest";
import { agentAway, agentSub, agentsFirst, cashProblem, holdingWords, nairaShort, owedNow, owedWords, quantityWords, sendProblem, sendingWords, sendingsFor, statementLines, typedKobo, type Agent, type AgentHolding, type AgentStatement, type StockSending } from "./agents";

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
