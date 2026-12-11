import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { ChatExpenseCard, ChatSpendingCard } from "../pages/ChatExpenseCard";
import {
  accountChoices,
  accountName,
  expenseSavePath,
  expenseWhen,
  labelChoices,
  onDay,
  parseExpense,
  parseSpending,
  saveBody,
  spendingBars,
  spendingLink,
  spendingSplit,
  type ExpenseCard,
  type SpendingChart,
} from "./chatexpense";

const draft: ExpenseCard = {
  amount_kobo: 1_200_000,
  what: "diesel",
  vendor: "Total",
  label: "Diesel",
  channel: "cash",
  occurred_at: "2026-12-10T09:20:00Z",
  state: "draft",
};

const chart: SpendingChart = {
  title: "Spent this month",
  period: "this month",
  from: "2026-12-01",
  to: "2026-12-10",
  total_kobo: 128_550_000,
  bought_to_sell_kobo: 70_200_000,
  bought_to_keep_kobo: 0,
  running_costs_kobo: 58_350_000,
  labels: [
    { name: "Rice and grains", kobo: 70_200_000, bought_to_sell_kobo: 70_200_000, bought_to_keep_kobo: 0, running_costs_kobo: 0 },
    { name: "Salaries", kobo: 32_000_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 32_000_000 },
    { name: "Other", kobo: 150_000, bought_to_sell_kobo: 0, bought_to_keep_kobo: 0, running_costs_kobo: 150_000, other: true },
  ],
};

describe("the expense card", () => {
  it("reads the card and names the account", () => {
    expect(parseExpense(JSON.stringify(draft))).toEqual(draft);
    expect(parseExpense("not json")).toBeUndefined();
    expect(parseExpense("{}")).toBeUndefined();
    expect(accountName("cash")).toBe("Cash");
    expect(accountName("")).toBe("Cash");
    expect(accountName("gtbank/current")).toBe("Gtbank (current)");
    expect(expenseSavePath("a b")).toBe("/v1/taskiem-chat/expenses/a%20b/save");
  });

  it("says when in Lagos time", () => {
    const now = new Date("2026-12-10T15:00:00Z");
    expect(expenseWhen("2026-12-10T09:20:00Z", now)).toBe("Today, 10:20");
    expect(expenseWhen("2026-12-09T22:30:00Z", now)).toBe("Yesterday, 23:30");
    expect(expenseWhen("2026-12-08T08:00:00Z", now)).toBe("8 Dec, 09:00");
    expect(onDay("2026-12-10T09:20:00Z", "2026-12-08")).toBe("2026-12-08T09:20:00Z");
  });

  it("offers the new label first, then the business's, each once", () => {
    const view = {
      labels: [
        { id: "f", name: "Fuel", created_by: "", created_at: "", uses: 4 },
        { id: "g", name: "Generator", created_by: "", created_at: "", uses: 2 },
        { id: "m", name: "Old", merged_into: "f", created_by: "", created_at: "", uses: 0 },
      ],
      suggestions: [{ name: "Fuel", label_id: "f" }, { name: "Diesel fuel" }],
    };
    expect(labelChoices(draft, view)).toEqual([
      { name: "Diesel", id: undefined, isNew: true },
      { name: "Fuel", id: "f", isNew: false },
      { name: "Generator", id: "g", isNew: false },
    ]);
    expect(labelChoices({ label: "fuel", label_id: "f" }, view).map((l) => l.name)).toEqual(["fuel", "Generator"]);
    expect(accountChoices(["gtbank/current", "paystack/main"], "cash")).toEqual(["cash", "gtbank/current", "paystack/main"]);
    expect(accountChoices([], "opay/main")).toEqual(["cash", "opay/main"]);
  });

  it("sends only what Change set", () => {
    expect(saveBody(draft, draft)).toEqual({});
    expect(saveBody(draft, { ...draft, label: "Fuel", label_id: "f", channel: "gtbank/current" })).toEqual({ label_id: "f", channel: "gtbank/current" });
    expect(saveBody({ ...draft, label_id: "d" }, { ...draft, label: "Diesel" })).toEqual({ label: "Diesel" });
    expect(saveBody(draft, { ...draft, occurred_at: "2026-12-08T09:20:00Z" })).toEqual({ occurred_at: "2026-12-08T09:20:00Z" });
  });

  it("is drawn with Change and Save until it is saved", () => {
    const html = renderToStaticMarkup(createElement(ChatExpenseCard, { id: "c1", card: draft, may: true, onSaid: () => undefined }));
    expect(html).toContain("Expense · check it");
    expect(html).toContain("Not saved");
    expect(html).toContain("₦12,000");
    expect(html).toContain("<dt>For</dt><dd data-testid=\"expense-label\">Diesel</dd>");
    expect(html).toContain("<dt>At</dt><dd>Total</dd>");
    expect(html).toContain("Cash");
    expect(html).toContain(">Change<");
    expect(html).toContain(">Save<");
    const saved = renderToStaticMarkup(
      createElement(ChatExpenseCard, { id: "c1", card: { ...draft, vendor: undefined, state: "saved", entry_id: "e" }, may: true, onSaid: () => undefined }),
    );
    expect(saved).toContain("tk-pill lime");
    expect(saved).toContain(">Saved<");
    expect(saved).not.toContain(">Save<");
    expect(saved).not.toContain("<dt>At</dt>");
    // One who cannot record money sees the card, not its buttons.
    expect(renderToStaticMarkup(createElement(ChatExpenseCard, { id: "c1", card: draft, may: false, onSaid: () => undefined }))).not.toContain(">Save<");
  });
});

describe("the spending card", () => {
  it("reads the card, its bars and its split", () => {
    expect(parseSpending(JSON.stringify(chart))).toEqual(chart);
    expect(parseSpending("[]")).toBeUndefined();
    expect(spendingBars(chart.labels)).toEqual([
      { width: 1, bought: 1 },
      { width: 32_000_000 / 70_200_000, bought: 0 },
      { width: 0.02, bought: 0 },
    ]);
    expect(spendingBars([])).toEqual([]);
    expect(spendingSplit(chart)).toBe("₦702,000 to sell or make with · ₦0 to keep · ₦583,500 running");
    expect(spendingLink(chart)).toBe("/money?period=custom&from=2026-12-01&to=2026-12-10#spending-h");
  });

  it("is drawn with a bar per label and See it on Money", () => {
    const html = renderToStaticMarkup(createElement(MemoryRouter, null, createElement(ChatSpendingCard, { chart })));
    expect(html).toContain("Spent this month");
    expect(html).toContain("₦1,285,500");
    expect(html).toContain("Rice and grains");
    expect(html).toContain('class="other"');
    expect(html).toContain("See it on Money");
    expect(html).toContain("₦702,000 to sell or make with");
  });
});
