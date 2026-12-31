import { describe, expect, it, vi } from "vitest";
import { accountChannel, dueDay, foldedLine, isFolded, isLate, owedFilter, owedSub, setFolded, lateWords, owesLine, parseDebtPaid, parseDebtors, partLine, pickedNames, rowLine, shownValue, type Debtor } from "./owing";

// Debtors' words, as the phone app's owing.dart says them.
const now = new Date(2026, 11, 17, 22, 5);
const d = (x: Partial<Debtor>): Debtor => ({ customer_id: "c", name: "Ada", owed_kobo: 0, open: 1, days_late: 0, due_soon: false, credit_kobo: 0, ...x });

describe("debtors", () => {
  it("says what a customer owes as drawn", () => {
    const sule = d({ name: "Suleiman", owed_kobo: 650_000, days_late: 38, oldest_due: "2026-11-09" });
    expect(lateWords(sule, now)).toBe("38 days late");
    expect(owesLine(sule, now)).toBe("Owes ₦6,500 · 1 debt · 38 days late");
    expect(rowLine(sule, now)).toBe("38 days late");
    const soon = d({ owed_kobo: 100_000, open: 2, due_soon: true, oldest_due: "2026-12-18" });
    expect(rowLine(soon, now)).toBe("2 debts · due tomorrow");
    expect(owesLine(d({ owed_kobo: 2_170_000, open: 2 }), now)).toBe("Owes ₦21,700 · 2 debts");
    expect(owesLine(d({ credit_kobo: 20_000 }), now)).toBe("Owes nothing · ₦200 credit");
    // Found outside the book: where.
    expect(owesLine(d({ from: "link" }), now)).toBe("A linked business");
    expect(owesLine(d({ from: "chat" }), now)).toBe("Chatted with you");
    expect(owesLine(d({ from: "saved" }), now)).toBe("Saved");
  });
  it("says the time a debt is due by", () => {
    // Late from its time that day, though no whole day late.
    const late = d({ owed_kobo: 1_200_000, oldest_due: "2026-12-17", oldest_time: "17:00", late: true });
    expect(isLate(late)).toBe(true);
    expect(rowLine(late, now)).toBe("Late since 5:00 pm");
    expect(rowLine({ ...late, late: false, oldest_time: "23:00", due_soon: true }, now)).toBe("Today, 11:00 pm");
    expect(rowLine(d({ oldest_due: "2026-12-30" }), now)).toBe("Due 30 Dec");
    expect(partLine({ invoice_id: "i", number: "INV-0007", description: "", due_on: "2026-12-17", due_time: "17:00", late: true, days_late: 0, due_kobo: 1, pays_kobo: 1, full: true }, now)).toBe("due today, 5:00 pm · late");
  });
  it("says due dates as people do", () => {
    expect(dueDay("2026-12-17", now)).toBe("today");
    // The days are Lagos's, wherever the browser is: 23:30 UTC is tomorrow there.
    expect(dueDay("2026-12-18", new Date("2026-12-17T23:30:00Z"))).toBe("today");
    expect(dueDay("2026-12-22", now)).toBe("Tue");
    expect(dueDay("2026-11-09", now)).toBe("9 Nov");
    expect(partLine({ invoice_id: "i", number: "INV-0007", description: "", due_on: "2026-12-04", days_late: 13, due_kobo: 1, pays_kobo: 1, full: true }, now)).toBe("due 4 Dec · 13 days late");
  });
  it("names an account typed for a transfer as the money log keeps it", () => {
    expect(accountChannel("GTBank shop")).toBe("gtbank-shop");
    expect(accountChannel(" gtbank/shop ")).toBe("gtbank/shop");
    expect(accountChannel("a/b/c")).toBeNull();
    expect(accountChannel("")).toBeNull();
  });
  it("shows a picked customer by name and reads the cards", () => {
    pickedNames.set("phone:x", "Xenos cloud technologies");
    expect(shownValue({ picker: "customer" }, "phone:x")).toBe("Xenos cloud technologies");
    expect(shownValue({ picker: "customer" }, "Chidi")).toBe("Chidi");
    expect(shownValue({}, "phone:x")).toBe("phone:x");
    expect(parseDebtors('{"total_kobo":100,"count":2}')).toEqual({ total_kobo: 100, count: 2 });
    expect(parseDebtors("nope")).toBeNull();
    expect(parseDebtPaid('{"entry_id":"e","name":"ispend","amount_kobo":1,"owed_kobo":0,"credit_kobo":0,"customer_id":"c"}')?.how).toBe("cash");
    expect(parseDebtPaid("{}")).toBeNull();
  });

  it("says the total's line and the folded card as drawn", () => {
    expect(owedSub(48, 12)).toBe("48 customers · 12 late");
    expect(owedSub(1, 0)).toBe("1 customer");
    expect(foldedLine(128_450_000, 48)).toBe("Debtors · ₦1,284,500 · 48 customers");
    expect(foldedLine(50_000, 1)).toBe("Debtors · ₦500 · 1 customer");
  });

  it("finds by name or phone digits, and keeps late, due soon or biggest first", () => {
    const list = [
      d({ customer_id: "a", name: "Sule Bello", owed_kobo: 6_500_000, days_late: 38, phone: "+2348031234567" }),
      d({ customer_id: "b", name: "ismarty", owed_kobo: 940_000, due_soon: true }),
      d({ customer_id: "c", name: "Ada Okafor", owed_kobo: 4_820_000, phone: "•••4321" }),
    ];
    const ids = (x: Debtor[]) => x.map((y) => y.customer_id);
    expect(ids(owedFilter(list, "", "all"))).toEqual(["a", "b", "c"]);
    expect(ids(owedFilter(list, "", "late"))).toEqual(["a"]);
    expect(ids(owedFilter(list, "", "soon"))).toEqual(["b"]);
    expect(ids(owedFilter(list, "", "big"))).toEqual(["a", "c", "b"]);
    expect(ids(owedFilter(list, "  SULE ", "all"))).toEqual(["a"]);
    expect(ids(owedFilter(list, "0803 123", "all"))).toEqual(["a"]);
    expect(ids(owedFilter(list, "4321", "all"))).toEqual(["c"]);
    expect(ids(owedFilter(list, "sule", "soon"))).toEqual([]);
    // A whole number typed finds the one shown with its middle hidden.
    expect(ids(owedFilter(list, "0803 123 4321", "all"))).toEqual(["c"]);
    expect(ids(owedFilter(list, "+234 803 123 4321", "all"))).toEqual(["c"]);
    expect(ids(owedFilter(list, "0803 123 4322", "all"))).toEqual([]);
  });

  it("keeps a card folded per message, and opens without storage", () => {
    // No storage at all (as here, outside a browser): open, and no throw.
    expect(isFolded("m1")).toBe(false);
    expect(() => setFolded("m1", true)).not.toThrow();
    const kept = new Map<string, string>();
    vi.stubGlobal("localStorage", { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v) });
    try {
      expect(isFolded("m1")).toBe(false);
      setFolded("m1", true);
      expect(isFolded("m1")).toBe(true);
      expect(isFolded("m2")).toBe(false);
      setFolded("m1", false);
      expect(isFolded("m1")).toBe(false);
      kept.set("taskiem.owing.folded", "not json");
      expect(isFolded("m1")).toBe(false);
      setFolded("m1", true);
      expect(isFolded("m1")).toBe(true);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
