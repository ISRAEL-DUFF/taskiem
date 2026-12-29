import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  REASONS,
  byOwed,
  canUndo,
  explainAccess,
  explainProblem,
  explainRequest,
  explainedLine,
  explanationState,
  explanationsShown,
  fixedReasons,
  incomeLine,
  kindLink,
  kindRows,
  newExplainForm,
  newRest,
  newSentBack,
  otherWords,
  owedLine,
  pickOther,
  pickReason,
  pickWords,
  plainRefusal,
  quickChoices,
  refusalWords,
  restProblem,
  restRequest,
  saidBy,
  sentBackProblem,
  sentBackRequest,
  sentBackWords,
  share,
  type InByKind,
  countedTwiceHead,
  countedTwiceLine,
} from "./moneyIn";
import { txFilter, txParams, txPath, txStatus } from "./transactions";

describe("the reasons", () => {
  it("offers the five, Other after the business's own words", () => {
    expect(fixedReasons(null).map((r) => r.reason)).toEqual(["owner_money", "loan", "own_transfer", "sale", "not_ours"]);
    expect(fixedReasons(REASONS).every((r) => r.meaning)).toBe(true);
    // A payout of our sales only when the server lists it.
    expect(fixedReasons(REASONS).map((r) => r.reason)).toContain("settlement");
  });

  it("orders the quick choices most used first, then the most recent, each once", () => {
    const words = [
      { words: "Grant from LSETF", uses: 1, last_used_at: "2026-12-01T10:00:00Z" },
      { words: "POS settlement", uses: 5, last_used_at: "2026-11-01T10:00:00Z" },
      { words: "Money back from a supplier", uses: 2, last_used_at: "2026-11-02T10:00:00Z" },
      { words: "pos  settlement", uses: 1, last_used_at: "2026-12-05T10:00:00Z" },
      { words: "Refund", uses: 2, last_used_at: "2026-12-03T10:00:00Z" },
      { words: "Hidden", uses: 0, last_used_at: "2026-12-06T10:00:00Z" },
    ];
    expect(quickChoices(words)).toEqual(["POS settlement", "Refund", "Money back from a supplier", "Grant from LSETF"]);
    expect(quickChoices(words, 2)).toEqual(["POS settlement", "Refund"]);
    expect(quickChoices(null)).toEqual([]);
  });
});

describe("the sheet", () => {
  it("starts with nothing chosen and all that is left", () => {
    expect(newExplainForm(4_000_050)).toEqual({ reason: "", words: "", typing: false, note: "", amount: "40000.50" });
    expect(explainProblem(newExplainForm(100), 100)).toBe("Choose what the money was.");
  });

  it("picks a reason, a quick choice, or Other… to type", () => {
    let f = newExplainForm(100_000);
    f = pickWords(f, "POS settlement");
    expect(f).toMatchObject({ reason: "other", words: "POS settlement", typing: false });
    f = pickOther(f);
    expect(f).toMatchObject({ reason: "other", words: "", typing: true });
    f = pickReason({ ...f, words: "x" }, "loan");
    expect(f).toMatchObject({ reason: "loan", words: "", typing: false });
    expect(pickReason(f, "other")).toMatchObject({ reason: "other", typing: true });
  });

  it("checks Other's words: needed, at most 60", () => {
    const f = pickOther(newExplainForm(100_000));
    expect(explainProblem(f, 100_000)).toMatch(/Say in a few words/);
    expect(explainProblem({ ...f, words: "   " }, 100_000)).toMatch(/Say in a few words/);
    expect(explainProblem({ ...f, words: "a".repeat(60) }, 100_000)).toBe("");
    expect(explainProblem({ ...f, words: "a".repeat(61) }, 100_000)).toBe("What it was is at most 60 characters; this is 61.");
    // Spaces are joined as the server joins them, and an emoji is one.
    expect(explainProblem({ ...f, words: `${"a".repeat(58)}   😀` }, 100_000)).toBe("");
  });

  it("checks the note: at most 120", () => {
    const f = pickReason(newExplainForm(100_000), "loan");
    expect(explainProblem({ ...f, note: "n".repeat(120) }, 100_000)).toBe("");
    expect(explainProblem({ ...f, note: "n".repeat(121) }, 100_000)).toMatch(/at most 120/);
  });

  it("checks the amount: a number, above nothing, no more than is left", () => {
    const f = pickReason(newExplainForm(4_000_000), "owner_money");
    expect(explainProblem(f, 4_000_000)).toBe("");
    expect(explainProblem({ ...f, amount: "" }, 4_000_000)).toMatch(/Say how much/);
    expect(explainProblem({ ...f, amount: "abc" }, 4_000_000)).toMatch(/as naira/);
    expect(explainProblem({ ...f, amount: "0" }, 4_000_000)).toMatch(/as naira/);
    expect(explainProblem({ ...f, amount: "40,000.01" }, 4_000_000)).toBe("That is more than the ₦40,000 left of this payment.");
    expect(explainProblem({ ...f, amount: "" }, 4_000_000, false)).toBe("");
  });

  it("sends all that is left as no amount, a part as its amount", () => {
    const f = { ...pickReason(newExplainForm(4_000_000), "loan"), note: "  From Mama Bisi " };
    expect(explainRequest(f, 4_000_000)).toEqual({ reason: "loan", note: "From Mama Bisi" });
    expect(explainRequest({ ...f, amount: "25,000" }, 4_000_000)).toEqual({ reason: "loan", note: "From Mama Bisi", amount_kobo: 2_500_000 });
    expect(explainRequest({ ...f, amount: "25,000" }, 4_000_000, false)).toEqual({ reason: "loan", note: "From Mama Bisi" });
    expect(explainRequest(pickWords(newExplainForm(100), "POS settlement"), 100)).toEqual({ reason: "other", words: "POS settlement" });
  });

  it("says what was done", () => {
    expect(explainedLine({ amount_kobo: 4_000_000, what_it_was: "A loan: From Mama Bisi", reason: "loan" })).toBe(
      "₦40,000 marked as A loan: From Mama Bisi. It has left To match. Undo it on the transaction's page.",
    );
    expect(explainedLine({ amount_kobo: 100, what_it_was: "Not ours: to send back", reason: "not_ours" })).toMatch(/To send back/);
    expect(explainedLine({ amount_kobo: 100_000, what_it_was: "A loan", reason: "loan" }, 550_000)).toBe("₦1,000 marked as A loan. The other ₦4,500 stays in To match. Undo it on the transaction's page.");
  });
});

describe("refusals in plain words", () => {
  it("words every code", () => {
    for (const c of ["nothing_left", "reversed", "not_settled", "customer_credit", "not_money_in", "too_much", "undone", "sent_back", "not_to_send_back", "not_a_payout", "not_yet", "no_payer", "paired", "stopped"]) {
      const w = refusalWords(c);
      expect(w, c).not.toBe("");
      expect(w, c).not.toMatch(/_/);
    }
    expect(refusalWords("sent_back", "undo")).toMatch(/cannot be undone/);
    expect(refusalWords("sent_back", "send_back")).toMatch(/already marked as sent back/);
    expect(refusalWords("mystery")).toBe("");
  });

  it("rewrites a refusal's message by its code, leaving others", () => {
    const e = new ApiError(409, "only 20000 left", [], { code: "too_much", error: "only 20000 left" });
    expect((plainRefusal(e) as ApiError).message).toMatch(/more than is left/);
    const other = new ApiError(400, "what it was is at most 60 characters", [], { error: "x" });
    expect((plainRefusal(other) as ApiError).message).toBe("what it was is at most 60 characters");
  });
});

describe("who may", () => {
  it("lets invoice.read see and invoice.manage act", () => {
    expect(explainAccess((p) => p === "invoice.read")).toEqual({ see: true, act: false });
    expect(explainAccess((p) => p === "invoice.read" || p === "invoice.manage")).toEqual({ see: true, act: true });
    expect(explainAccess(() => false)).toEqual({ see: false, act: false });
  });
});

describe("what was said", () => {
  const x = { id: "x1", entry_id: "e1", reason: "loan" as const, amount_kobo: 100, what_it_was: "A loan", account: "Loans received", how: "person" as const, by: "u-1", at: "2026-12-03T10:00:00Z" };
  it("says who said it", () => {
    const names = new Map([["u-2", "Bisi"]]);
    expect(saidBy(x, names, "u-1")).toBe("Said by you");
    expect(saidBy({ ...x, by: "u-2" }, names, "u-1")).toBe("Said by Bisi");
    expect(saidBy({ ...x, how: "recognised" }, names)).toBe("Recognised by Taskiem");
  });
  it("knows undone, sent back and to send back", () => {
    expect(explanationState(x)).toBe("counts");
    expect(explanationState({ ...x, reason: "not_ours" })).toBe("to_send_back");
    expect(explanationState({ ...x, undone_at: "2026-12-04T00:00:00Z" })).toBe("undone");
    expect(canUndo({ ...x, undone_at: "2026-12-04T00:00:00Z" })).toBe(false);
    expect(canUndo({ ...x, sent_back: { by: "u", at: "2026-12-04T00:00:00Z" } })).toBe(false);
    expect(canUndo(x)).toBe(true);
  });
  it("shows those that count first, newest first", () => {
    const l = explanationsShown([
      { ...x, id: "a", at: "2026-12-01T00:00:00Z", undone_at: "2026-12-02T00:00:00Z" },
      { ...x, id: "b", at: "2026-12-01T00:00:00Z" },
      { ...x, id: "c", at: "2026-12-03T00:00:00Z" },
    ]);
    expect(l.map((y) => y.id)).toEqual(["c", "b", "a"]);
  });
});

describe("sent back", () => {
  it("offers the money Taskiem found, else my bank with a note", () => {
    expect(newSentBack("p1")).toEqual({ how: "payout", note: "" });
    expect(newSentBack()).toEqual({ how: "bank", note: "Sent from my bank" });
    expect(sentBackRequest(newSentBack("p1"), "p1")).toEqual({ payout: "p1" });
    expect(sentBackRequest({ how: "bank", note: " Sent from GTBank " }, "p1")).toEqual({ note: "Sent from GTBank" });
    expect(sentBackProblem({ how: "bank", note: "" })).toMatch(/Say how/);
    expect(sentBackProblem({ how: "bank", note: "x".repeat(121) })).toMatch(/120/);
    expect(sentBackWords({ entry_id: "p1", by: "u", at: "" })).toMatch(/sent out/);
    expect(sentBackWords({ note: "Sent from my bank", by: "u", at: "" })).toBe("Sent back: Sent from my bank");
  });
});

describe("To match's headings and a split's rest", () => {
  it("parts could be owed from not explained yet", () => {
    const { owed, notExplained } = byOwed([{ id: 1, could_be_owed: true }, { id: 2 }, { id: 3, could_be_owed: false }]);
    expect(owed.map((p) => p.id)).toEqual([1]);
    expect(notExplained.map((p) => p.id)).toEqual([2, 3]);
    expect(owedLine("It could be for INV-0104 (the same amount is due)")).toBe("It could be for INV-0104 (the same amount is due).");
    expect(owedLine("")).toMatch(/may be for/);
  });
  it("checks and sends the rest", () => {
    const r = newRest();
    expect(restProblem(r, 0)).toBe("");
    expect(restRequest(r)).toEqual({});
    const on = { on: true, form: pickReason(r.form, "owner_money") };
    expect(restProblem(on, 0)).toMatch(/Nothing is left/);
    expect(restProblem({ ...on, form: r.form }, 100)).toBe("Choose what the money was.");
    expect(restProblem(on, 4_000_000)).toBe("");
    expect(restRequest(on)).toEqual({ rest: { reason: "owner_money" } });
  });
});

describe("payouts counted twice", () => {
  it("asks about them in the business's own words", () => {
    const x = { count: 2, amount_kobo: 4_000_000, words: ["POS settlement", "Opay payout"] };
    expect(countedTwiceHead(x)).toBe("₦40,000 marked “POS settlement” and “Opay payout” may be counted twice");
    expect(countedTwiceLine(x)).toMatch(/^2 payments are counted as other income/);
    expect(countedTwiceLine({ ...x, count: 1 })).toMatch(/^1 payment is counted/);
  });
});

describe("Money in by kind", () => {
  const k: InByKind = {
    invoices_and_orders_kobo: 6_000_000,
    sales_kobo: 0,
    owner_money_kobo: 4_000_000,
    loans_kobo: 0,
    own_transfers_kobo: 0,
    other_kobo: 900_000,
    other_by_words: [
      { words: "Grant", kobo: 100_000 },
      { words: "POS settlement", kobo: 500_000 },
      { words: "Refund", kobo: 200_000 },
      { words: "Tips", kobo: 100_000 },
    ],
    to_send_back_kobo: 0,
    customer_credit_kobo: 0,
    not_explained_kobo: 2_500_000,
  };
  it("lists the kinds with money, Not explained yet always, linking each", () => {
    const rows = kindRows(k);
    expect(rows.map((r) => r.label)).toEqual(["Invoices and orders", "Owner's money", "Other", "Not explained yet"]);
    expect(rows[1]?.filter).toEqual({ direction: "in", matched: "explained", reason: "owner_money" });
    expect(rows[3]?.toMatch).toBe(true);
    expect(kindRows({ ...k, not_explained_kobo: 0 }).at(-1)).toMatchObject({ label: "Not explained yet", kobo: 0 });
  });
  it("names Other's most used words", () => {
    expect(otherWords(k.other_by_words)).toBe("POS settlement ₦5,000, Refund ₦2,000, Grant ₦1,000 and 1 more");
    expect(otherWords([])).toMatch(/own words/);
  });
  it("opens Transactions for the period, filtered", () => {
    expect(kindLink("/money/transactions?period=week", { matched: "explained", reason: "loan" })).toBe("/money/transactions?period=week&matched=explained&reason=loan");
    expect(kindLink("/money/transactions", { matched: "yes" })).toBe("/money/transactions?matched=yes");
  });
  it("shares and income", () => {
    expect(share(0, 100)).toBe(0);
    expect(share(1, 10_000)).toBe(1);
    expect(share(50, 100)).toBe(50);
    expect(incomeLine(13_400_000, 9_400_000)).toMatch(/₦40,000 of money in/);
    expect(incomeLine(100, 100)).toBe("All of money in is income.");
  });
});

describe("Transactions with Not for an invoice", () => {
  it("filters by explained and a reason", () => {
    const f = txFilter(new URLSearchParams("matched=explained&reason=loan"));
    expect(f).toMatchObject({ matched: "explained", reason: "loan" });
    expect(txParams(f)).toMatchObject({ matched: "explained", reason: "loan" });
    expect(txPath(f)).toContain("matched=explained&reason=loan");
    // A reason means nothing without Not for an invoice, and an unknown one is dropped.
    expect(txFilter(new URLSearchParams("matched=yes&reason=loan")).reason).toBeUndefined();
    expect(txFilter(new URLSearchParams("matched=explained&reason=gift")).reason).toBeUndefined();
  });
  it("reads what it was where To match stood", () => {
    const m = { status: "settled" as const, to_match: false, direction: "in" as const, what_it_was: "A loan: From Mama Bisi" };
    expect(txStatus(m)).toEqual({ label: "A loan: From Mama Bisi", tone: "info" });
    expect(txStatus({ ...m, to_match: true })).toEqual({ label: "To match", tone: "warn" });
  });
});
