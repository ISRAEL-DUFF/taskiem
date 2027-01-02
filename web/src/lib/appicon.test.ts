import { describe, expect, it } from "vitest";
import { actsAcross, appIcon } from "./appicon";

describe("what a command is drawn with", () => {
  it("reads it from its words, and a speech bubble when it knows none", () => {
    expect(["Balance", "Withdraw", "Save money", "Loans", "Ajo", "Ask for a ride", "Where is my parcel", "Something else"].map(appIcon)).toEqual(["bank", "money-out", "money-in", "money", "members", "bike", "pin", "chat"]);
    // By whole words: feedback is no fee, plantain no plan.
    expect(["Send feedback", "Order plantain", "Savoury snacks", "School fees", "Fees"].map(appIcon)).toEqual(["chat", "chat", "chat", "schools", "schools"]);
  });
  it("stands them side by side while the longest word has room", () => {
    expect(actsAcross(["Save", "Withdraw", "Ajo", "Loans"])).toBe(4);
    expect(actsAcross(["Log a sale", "Deliveries", "Debtors", "Stock"])).toBe(4);
    expect(actsAcross(["Save", "Commitment", "Ajo", "Loans"])).toBe(2);
    expect(actsAcross(["Save", "Appointments", "Ajo", "Loans"])).toBe(2);
    expect(actsAcross(["Save", "Withdraw", "Ajo"])).toBe(3);
    expect(actsAcross(["Save", "Withdraw", "Ajo", "Loans", "Open"])).toBe(3);
    expect(actsAcross(["Save", "Withdraw", "Help pay.gorro.example"])).toBe(2);
    expect(actsAcross(["Save", "Withdraw", "Help members.gorro.example"])).toBe(1);
  });
});
