import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { ChatMoneyWeekCard } from "../pages/ChatMoneyWeekCard";
import {
  accountantChanged,
  accountantProblem,
  countMoney,
  emailedWords,
  parseMoneyWeek,
  toggleFile,
  weekRows,
  weekStatementName,
  weekStatementPath,
  weekWords,
  type MoneyWeekCard,
} from "./moneyweek";

const card: MoneyWeekCard = {
  from: "2026-12-01",
  to: "2026-12-07",
  in_kobo: 248600000,
  out_kobo: 128400000,
  invoices_paid: 14,
  invoices_paid_kobo: 112000000,
  fees_kobo: 1840000,
  not_explained: 2,
  not_explained_kobo: 4500000,
  leaks: 1,
  leaks_kobo: 15000,
};

describe("the weekly money card", () => {
  it("reads the card, and nothing else", () => {
    expect(parseMoneyWeek(JSON.stringify(card))).toEqual(card);
    expect(parseMoneyWeek(JSON.stringify({ from: "2026-12-01", to: "2026-12-07", in_kobo: 1, out_kobo: 0 }))?.leaks).toBe(0);
    expect(parseMoneyWeek("{}")).toBeUndefined();
    expect(parseMoneyWeek("not json")).toBeUndefined();
  });

  it("says the week as the demo does", () => {
    expect(weekWords("2026-12-01", "2026-12-07")).toBe("1 to 7 December");
    expect(weekWords("2026-11-30", "2026-12-06")).toBe("30 November to 6 December");
    expect(weekWords("2026-12-28", "2027-01-03")).toBe("28 December to 3 January");
  });

  it("draws the rows with counts and money", () => {
    expect(weekRows(card)).toEqual([
      { label: "Invoices paid", value: "14 · ₦1,120,000" },
      { label: "Fees", value: "₦18,400" },
      { label: "Not explained", value: "2 · ₦45,000" },
      { label: "Leaks found", value: "1 · ₦150" },
    ]);
    expect(countMoney(0, 0)).toBe("None");
  });

  it("downloads the week's statement as Transactions does", () => {
    expect(weekStatementPath(card)).toBe("/v1/money/exports/log?from=2026-12-01&to=2026-12-07&format=pdf");
    expect(weekStatementName(card)).toBe("statement-2026-12-01-to-2026-12-07.pdf");
  });

  it("renders its kicker, tiles, rows and buttons", () => {
    const html = renderToStaticMarkup(createElement(ChatMoneyWeekCard, { card, may: true, onSaid: () => undefined }));
    for (const w of ["Money · 1 to 7 December", "₦2,486,000", "₦1,284,000", "Invoices paid", "Leaks found", "Get the statement (PDF)", "Send to my accountant"])
      expect(html).toContain(w);
    const none = renderToStaticMarkup(createElement(ChatMoneyWeekCard, { card, may: false, onSaid: () => undefined }));
    expect(none).not.toContain("Send to my accountant");
  });
});

describe("your accountant", () => {
  it("keeps the files in their order", () => {
    expect(toggleFile(["statement", "invoices"], "log", true)).toEqual(["statement", "log", "invoices"]);
    expect(toggleFile(["statement", "log"], "statement", false)).toEqual(["log"]);
  });

  it("says what is missing", () => {
    expect(accountantProblem({ name: "", email: "bola@example.com", files: ["log"] })).toMatch(/name/);
    expect(accountantProblem({ name: "Bola", email: "bola@", files: ["log"] })).toMatch(/email/);
    expect(accountantProblem({ name: "Bola", email: "bola@example.com", files: [] })).toMatch(/file/);
    expect(accountantProblem({ name: "Bola", email: "bola@example.com", files: ["log"] })).toBe("");
  });

  it("saves only what changed", () => {
    const saved = { name: "Bola Adeyemi", email: "bola@example.com", files: ["statement" as const], saved: true };
    expect(accountantChanged(saved, { name: " Bola  Adeyemi ", email: "bola@example.com", files: ["statement"] })).toBe(false);
    expect(accountantChanged(saved, { name: "Bola Adeyemi", email: "b@example.com", files: ["statement"] })).toBe(true);
    expect(accountantChanged({ ...saved, saved: false }, saved)).toBe(true);
    expect(emailedWords("Bola Adeyemi")).toBe("Emailed to Bola Adeyemi");
  });
});
