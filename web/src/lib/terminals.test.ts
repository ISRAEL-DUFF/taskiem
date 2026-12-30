import { describe, expect, it } from "vitest";
import { goneTerminalsLine, saleCanBeMissing, saleHead, saleLine, saleState, saleTitle, saleToAsk, terminalDayHead, terminalDayLine, terminalDayLink, terminalDayPath, terminalDayState, terminalDaysPath, terminalPendingLine, terminalTitle, unreadTerminalsLine, type TerminalDay, type TerminalSale } from "./terminals";

const day: TerminalDay = {
  day: "2026-12-23", channel: "opay_business/main", name: "OPay", sales: 14, sales_kobo: 18_650_000, withdrawals: 0, withdrawn_kobo: 0, fee_kobo: 93_250, taken_kobo: 0,
  reached_kobo: 18_556_750, untold: 0, pending: 0, missing: 0,
};
const monie: TerminalDay = { ...day, channel: "moniepoint_pos/shop", name: "Moniepoint", sales: 1, withdrawals: 2, fee_kobo: 0, untold: 3 };
const sale: TerminalSale = {
  entry_id: "e1", channel: "opay_business/main", name: "OPay", kind: "pos_sale", status: "settled", reference: "PAY-1", terminal: "2033", terminal_name: "Counter 1", method: "card",
  amount_kobo: 1_000_000, fee_kobo: 5_000, reached_kobo: 995_000, occurred_at: "2026-12-23T13:10:00Z",
};

describe("terminal days", () => {
  it("says what reached the account only when the company does", () => {
    expect(terminalDayState(day)).toEqual({ label: "Paid in", tone: "ok" });
    expect(terminalDayHead(day)).toBe("OPay says it paid these into your OPay account.");
    expect(terminalDayState(monie).label).toBe("Before charges");
    expect(terminalDayHead(monie)).toMatch(/^Moniepoint pays each sale straight into your Moniepoint account. It does not tell Taskiem its charges/);
    expect(terminalDayHead({ ...day, untold: 2 })).toMatch(/did not say its charge on 2 of them/);
    expect(terminalDayState({ ...day, missing: 1 })).toEqual({ label: "1 you didn't get", tone: "danger" });
    const open = { ...day, sales: 0, pending: 2 };
    expect(terminalDayState(open).label).toBe("Not finished");
    expect(terminalDayHead(open)).not.toMatch(/paid/);
  });

  it("words its lines", () => {
    expect(terminalDayLine(day)).toBe("23 Dec 2026 · 14 sales");
    expect(terminalDayLine(monie)).toBe("23 Dec 2026 · 1 sale · 2 cash withdrawals");
    expect(terminalDayLine({ ...day, sales: 0, pending: 2 })).toBe("23 Dec 2026 · 2 not finished");
    expect(terminalPendingLine(day)).toBe("");
    expect(terminalPendingLine({ ...day, pending: 1 })).toBe("1 is not finished yet, and is not counted here.");
    expect(terminalTitle([day])).toBe("Into your OPay account");
    expect(terminalTitle([day, monie, day])).toBe("Into your Moniepoint and OPay accounts");
    expect(terminalDaysPath("2026-12-17")).toBe("/v1/money/terminal-days?before=2026-12-17");
    expect(terminalDayPath("2026-12-23", "opay_business/main")).toBe("/v1/money/terminal-days/2026-12-23?channel=opay_business%2Fmain");
    expect(terminalDayLink(day)).toBe("/money/payouts/terminals/2026-12-23?channel=opay_business%2Fmain");
  });

  it("names the terminals it could not read, unless the company is not answering at all", () => {
    const s = { channel: "opay_business/main", name: "OPay", last_ok_at: null, failing: false, unlisted: 0, terminals: [] as string[], connected: true };
    expect(unreadTerminalsLine(s)).toBe("");
    expect(unreadTerminalsLine({ ...s, terminals: ["Counter 1", "Terminal 2033"] })).toBe("OPay did not give Taskiem all the sales of Counter 1 and Terminal 2033 lately, so one it did not tell us of may be missing here.");
    expect(unreadTerminalsLine({ ...s, failing: true, terminals: ["Counter 1"] })).toBe("");
    expect(goneTerminalsLine(s)).toBe("");
    expect(goneTerminalsLine({ ...s, connected: false, last_ok_at: "2026-12-10T08:00:00Z" })).toBe("OPay is not connected now, so new sales on its terminals do not show here. Taskiem last heard from it on 10 Dec 2026.");
  });

  it("says how one sale stands", () => {
    expect(saleTitle(sale)).toBe("Card");
    expect(saleTitle({ ...sale, kind: "pos_withdrawal" })).toBe("Cash withdrawal");
    expect(saleTitle({ ...sale, method: "other" })).toBe("Sale");
    expect(saleLine(sale)).toBe("14:10 · Counter 1 · PAY-1");
    expect(saleLine({ ...sale, terminal_name: undefined })).toBe("14:10 · Terminal 2033 · PAY-1");
    expect(saleHead(sale)).toBe("OPay says ₦9,950 of this reached your OPay account on 23 Dec 2026.");
    expect(saleHead({ ...sale, reached_kobo: undefined })).not.toMatch(/reached/);
    expect(saleState({ ...sale, reached_kobo: undefined }).label).toBe("Approved");
    expect(saleCanBeMissing(sale)).toBe(true);
    expect(saleToAsk(sale)).toBe(false);
    const pending: TerminalSale = { ...sale, status: "pending" };
    expect([saleState(pending).label, saleCanBeMissing(pending), saleToAsk(pending)]).toEqual(["Not finished", false, true]);
    const missing: TerminalSale = { ...sale, missing_at: "2026-12-24T09:00:00Z" };
    expect([saleState(missing).tone, saleCanBeMissing(missing), saleToAsk(missing)]).toEqual(["danger", false, true]);
  });
});
