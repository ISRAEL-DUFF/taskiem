import { describe, expect, it } from "vitest";
import { amendmentProblem, amendmentRequest, emptyAmendment, lineNote, removableLines, type CustomerInvoice } from "./invoices";
import {
  anywayLabel,
  discountProblem,
  discountRequest,
  discountWords,
  emptyDiscount,
  emptyFeeRow,
  feeRows,
  feeRowsChanged,
  feeRowsProblem,
  feeRowsRequest,
  feeRowsTotals,
  invoicedLine,
  needsApproval,
  noFeesAsk,
  planSummary,
  savedFeesLine,
  termTotals,
  type TermInvoiced,
  type TermPlan,
} from "./schoolFees";

const rows = [
  { name: "Tuition", amount: "100,000", kind: "required" as const, passThroughFor: "" },
  { name: "Transport", amount: "20000", kind: "optional" as const, passThroughFor: "" },
  { name: "WAEC fee", amount: "18,000", kind: "required" as const, passThroughFor: " WAEC " },
  emptyFeeRow(),
];

describe("fee structures", () => {
  it("checks the rows, leaving empty ones out", () => {
    expect(feeRowsProblem(rows)).toBeNull();
    expect(feeRowsProblem([...rows, { ...emptyFeeRow(), name: "tuition", amount: "5" }])).toMatch(/twice/);
    expect(feeRowsProblem([{ ...emptyFeeRow(), name: "Books" }])).toMatch(/amount/);
    expect(feeRowsProblem([{ ...emptyFeeRow(), amount: "500" }])).toMatch(/name/);
  });
  it("sends kobo, with who a line is collected for", () => {
    expect(feeRowsRequest(rows).items).toEqual([
      { name: "Tuition", amount_kobo: 10_000_000, kind: "required" },
      { name: "Transport", amount_kobo: 2_000_000, kind: "optional" },
      { name: "WAEC fee", amount_kobo: 1_800_000, kind: "required", pass_through_for: "WAEC" },
    ]);
  });
  it("totals what every student pays", () => {
    expect(feeRowsTotals(rows)).toEqual({ required: 11_800_000, passThrough: 1_800_000, optional: 2_000_000 });
  });
  it("reads items back as rows", () => {
    expect(feeRows([{ id: "1", term_id: "t", class_id: "c", name: "Tuition", amount_kobo: 10_000_050, kind: "required", position: 0 }])[0]?.amount).toBe("100000.50");
  });
  it("says what a save did to drafts", () => {
    const fees = { class_id: "c", class: "JSS 1 A", items: [], required_kobo: 11_800_000, pass_through_kobo: 0 };
    expect(savedFeesLine({ fees, drafts_updated: 0 })).toBe("Saved JSS 1 A's fees: ₦118,000 for every student.");
    expect(savedFeesLine({ fees, drafts_updated: 2 })).toMatch(/2 draft invoices follow the change/);
  });
});

describe("fees not saved, and a class with none", () => {
  it("knows a change from an empty row added", () => {
    const start = rows.slice(0, 3);
    expect(feeRowsChanged([...start, emptyFeeRow()], start)).toBe(false);
    expect(feeRowsChanged(start.slice(1), start)).toBe(true);
    expect(feeRowsChanged(start.map((r, i) => (i === 0 ? { ...r, amount: "90,000" } : r)), start)).toBe(true);
    expect(feeRowsChanged([...start, { ...emptyFeeRow(), name: "Books" }], start)).toBe(true);
  });
  it("asks before a class is saved with nothing every student pays", () => {
    expect(noFeesAsk(rows, "JSS 1 A")).toBeUndefined();
    expect(noFeesAsk([emptyFeeRow()], "JSS 1 A")).toMatchObject({ title: "Save JSS 1 A with no fees?", body: "Nobody in JSS 1 A is invoiced for the term while it has no fees." });
    expect(noFeesAsk(rows.slice(1, 2), "JSS 1 A")).toMatchObject({ title: "Save JSS 1 A with only optional items?", ok: "Save it so" });
  });
});

describe("discounts", () => {
  it("is a percent or an amount, with a reason", () => {
    expect(discountProblem({ ...emptyDiscount(), value: "10", reason: "Second child" })).toBeNull();
    expect(discountProblem({ ...emptyDiscount(), value: "110", reason: "x" })).toMatch(/1 to 100/);
    expect(discountProblem({ ...emptyDiscount(), value: "10" })).toMatch(/why/);
    expect(discountRequest({ kind: "hardship", by: "amount", value: "5,000", reason: " Hard year " })).toEqual({ kind: "hardship", amount_kobo: 500_000, reason: "Hard year" });
    expect(discountWords({ kind: "sibling", percent: 10 })).toBe("Sibling, 10% of the school's own fees");
  });
  it("words a refusal that needs a second person", () => {
    expect(needsApproval(409, { code: "needs_approval" })).toMatch(/second person/);
    expect(needsApproval(202, { code: "needs_approval", request: {} })).toMatch(/not given yet/);
    expect(needsApproval(409, { code: "other" })).toBeNull();
    expect(needsApproval(201, { discount: {} })).toBeNull();
  });
});

const plan: TermPlan = {
  term: { id: "t", session_id: "s", session: "2026/2027", name: "First term", starts_on: "", ends_on: "", fees_due_on: "", state: "current", started_at: null, enrolled: 3, ends_session: null, last_of_session: false },
  enrolled: 3,
  to_invoice: 2,
  total_kobo: 25_000_000,
  pass_through_kobo: 3_600_000,
  classes: [],
  already_invoiced: 0,
  no_contact: [{ id: "x", admission_number: "GCA/3", name: "N•••", class: "JSS 1" }],
  no_fees: [],
  nothing_to_pay: [],
  needs_approval: [],
  discount_waits: [],
  voided: [],
  drafts: 0,
  hash: "h",
};

describe("invoicing a term", () => {
  it("summarises the plan", () => {
    expect(planSummary(plan)).toEqual([
      "2 students to invoice, ₦250,000 in all.",
      "₦36,000 of it is collected for others (such as exam bodies), not the school's own.",
      "1 left out: no guardian to send it to (add one on the Families page).",
    ]);
    expect(planSummary({ ...plan, to_invoice: 0, already_invoiced: 2, pass_through_kobo: 0, no_contact: [] })[0]).toMatch(/Every student/);
  });
  it("says what was done", () => {
    const r: TermInvoiced = { ...plan, created: 2, requested: 0, send: true, sent: 2, failed: 0 };
    expect(invoicedLine(r)).toBe("2 invoices made; 2 sent.");
    expect(invoicedLine({ ...r, send: false })).toMatch(/drafts/);
    expect(invoicedLine({ ...r, created: 0, send: false })).toMatch(/Nobody new/);
    expect(invoicedLine({ ...r, created: 0 })).toBe("Nobody new to invoice; 2 drafts sent.");
    expect(invoicedLine({ ...r, created: 0, sent: 0, send: false, requested: 1 })).toBe("No invoice made now. 1 sent to a second person to approve: that invoice is made once approved.");
    expect(invoicedLine({ ...r, sent: 1, unreached: ["INV-0007"] })).toMatch(/Nobody could be reached for INV-0007/);
  });
  it("names a discount that waits, a voided invoice and the drafts it leaves", () => {
    const s = { id: "y", admission_number: "GCA/4", name: "N•••", class: "JSS 1", total_kobo: 10_000_000 };
    const p = { ...plan, no_contact: [], pass_through_kobo: 0, discount_waits: [s], voided: [{ ...s, void_invoice: "INV-0003", void_paid_kobo: 500_000 }], drafts: 3 };
    expect(planSummary(p)).toEqual([
      "2 students to invoice, ₦250,000 in all.",
      "1 left out: a discount waits for a second person.",
      "1 left out: their invoice for the term was voided.",
      "The term has 3 other drafts: they stay drafts.",
    ]);
    // Ticked: no longer left out.
    expect(planSummary({ ...p, discount_waits: [{ ...s, anyway: true }], voided: [], drafts: 0 })).toEqual(["2 students to invoice, ₦250,000 in all."]);
    expect(planSummary({ ...p, to_invoice: 0 })[0]).toBe("Nobody is invoiced now.");
    expect(anywayLabel(s, "waits")).toBe("Invoice GCA/4, JSS 1 anyway, ₦100,000 without the discount that waits");
    expect(anywayLabel({ ...s, void_invoice: "INV-0003", void_paid_kobo: 500_000 }, "voided")).toBe("Invoice GCA/4, JSS 1 again, ₦100,000 (INV-0003 was voided; ₦5,000 had been paid on it and stays there)");
  });
  it("totals the term's invoices, leaving void ones out", () => {
    expect(
      termTotals([
        { total_kobo: 100, paid_kobo: 40, due_kobo: 60, status: "part_paid" },
        { total_kobo: 50, paid_kobo: 0, due_kobo: 0, status: "void" },
      ]),
    ).toEqual({ total: 100, paid: 40, due: 60 });
  });
});

describe("amendments", () => {
  const x: Pick<CustomerInvoice, "lines" | "amendments"> = {
    lines: [
      { description: "Tuition", quantity: 1, unit_kobo: 10_000_000 },
      { description: "WAEC fee", quantity: 1, unit_kobo: 1_800_000, pass_through_for: "WAEC" },
      { description: "Sibling discount (10%)", quantity: 1, unit_kobo: -1_000_000, kind: "discount", reason: "Second child" },
      { description: "Taken out: WAEC fee", quantity: 1, unit_kobo: -1_800_000, kind: "removal", amendment: "a1", reason: "Not sitting" },
    ],
    amendments: [{ id: "a1", kind: "remove", line: { description: "", quantity: 1, unit_kobo: 0 }, amount_kobo: -1_800_000, removes: 1, reason: "Not sitting", by: "u", created_at: "" }],
  };
  it("offers only items not taken out", () => {
    expect(removableLines(x)).toEqual([{ index: 0, label: "Tuition (₦100,000)" }]);
  });
  it("needs a reason, and an amount or the line", () => {
    expect(amendmentProblem({ ...emptyAmendment(), description: "Books", amount: "5000" })).toMatch(/why/);
    expect(amendmentProblem({ ...emptyAmendment(), description: "Books", amount: "5000", reason: "Lost" })).toBeNull();
    expect(amendmentProblem({ ...emptyAmendment(), kind: "remove", reason: "x" })).toMatch(/Choose/);
    expect(amendmentRequest({ ...emptyAmendment(), kind: "remove", line: "0", reason: " x " })).toEqual({ kind: "remove", line: 0, reason: "x" });
    expect(amendmentRequest({ ...emptyAmendment(), kind: "discount", amount: "1,000", reason: "Goodwill", passThroughFor: "WAEC" })).toEqual({ kind: "discount", amount_kobo: 100_000, reason: "Goodwill" });
  });
  it("labels pass-through lines and reasons", () => {
    expect(lineNote({ description: "WAEC fee", quantity: 1, unit_kobo: 1_800_000, pass_through_for: "WAEC" })).toBe("Collected on behalf of WAEC.");
    expect(lineNote({ description: "Sibling discount (10%)", quantity: 1, unit_kobo: -1_000_000, kind: "discount", reason: "Second child" })).toBe("Second child");
    expect(lineNote({ description: "Books", quantity: 1, unit_kobo: 100, amendment: "a2", reason: "Lost" })).toBe("Added after the invoice was sent. Lost");
  });
});
