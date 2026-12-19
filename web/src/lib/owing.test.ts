import { describe, expect, it } from "vitest";
import { accountChannel, dueDay, lateWords, owesLine, parseDebtPaid, parseDebtors, partLine, pickedNames, rowLine, shownValue, type Debtor } from "./owing";

// Who owes you's words, as the phone app's owing.dart says them.
const now = new Date(2026, 11, 17, 22, 5);
const d = (x: Partial<Debtor>): Debtor => ({ customer_id: "c", name: "Ada", owed_kobo: 0, open: 1, days_late: 0, due_soon: false, credit_kobo: 0, ...x });

describe("who owes you", () => {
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
  it("says due dates as people do", () => {
    expect(dueDay("2026-12-17", now)).toBe("today");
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
});
