import { describe, expect, it } from "vitest";
import { agentSub, agentsFirst, holdingWords, quantityWords, sendProblem, sendingWords, type Agent, type AgentHolding, type StockSending } from "./agents";

const holding = (over: Partial<AgentHolding>): AgentHolding => ({ rider_id: "r", stock_item_id: "i", item: "Ear cleaner", count: 0, on_way: 0, lost: 0, ...over });
const agent = (name: string, holdings: AgentHolding[] = [], zones: string[] = []): Agent => ({ id: name, name, zones, active: true, holdings });

describe("stock with agents", () => {
  it("says a quantity with its unit", () => {
    expect(quantityWords(20)).toBe("20");
    expect(quantityWords(20, "pack")).toBe("20 packs");
    expect(quantityWords(1, "pack")).toBe("1 pack");
  });
  it("says what a rider holds", () => {
    expect(holdingWords(holding({ count: 18 }))).toBe("18 with them");
    expect(holdingWords(holding({ count: 3, on_way: 5, lost: 2, unit: "pack" }))).toBe("3 packs with them · 5 on the way · 2 lost");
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
});
