import { describe, expect, it } from "vitest";
import type { OpsMonth } from "./client";
import { beforeClosing, leftWords, monthStatus, saleRows, signed } from "./months";

const closing = { figures: {}, note: "Done", by: "operator:a@taskiem.test", at: "2026-12-02T09:00:00Z" } as OpsMonth["closings"][number];

describe("a month's end", () => {
  it("says how a month stands", () => {
    const m = { month: "2026-11", ended: true, closings: [], changed: false };
    expect(monthStatus({ ...m, ended: false }).word).toBe("Not over");
    expect(monthStatus(m).word).toBe("Not closed");
    expect(monthStatus({ ...m, closings: [closing] }).word).toBe("Closed");
    expect(monthStatus({ ...m, closings: [closing], changed: true }).word).toBe("Changed since");
  });
  it("shows what is taken away below zero, and leaves out what is not there", () => {
    expect(signed(-107_50)).toMatch(/^−₦107.50/);
    const none = { n: 0, subtotal_kobo: 0, vat_kobo: 0, total_kobo: 0 };
    const some = { n: 2, subtotal_kobo: 100, vat_kobo: 7, total_kobo: 107 };
    expect(saleRows({ invoices: some, cancelled: none, notes: some, all: some }).map((r) => r.label)).toEqual(["Invoices", "Credit notes"]);
    expect(leftWords({ provider: "hand", currency: "NGN", in: 0, in_kobo: 0, back: 1, back_kobo: -5000 })).toMatch(/^−₦50/);
  });
  it("says what to look at first", () => {
    expect(beforeClosing({ to_send_back: 0, refunds_going: 0, tax_number: true })).toEqual([]);
    expect(beforeClosing({ to_send_back: 1, refunds_going: 2, tax_number: false }).map((x) => x.text)[0]).toBe("1 payment to send back");
  });
});
