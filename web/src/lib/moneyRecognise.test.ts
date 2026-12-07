import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import { explainRequest, explainedLine, newExplainForm, pickReason, plainRefusal, refusalWords, saidBy } from "./moneyIn";
import {
  accountLine,
  alwaysOffered,
  isOwner,
  markedLine,
  oursLine,
  ownAccountPath,
  recogniseAccess,
  recogniseHint,
  recognisedHead,
  recognisedLine,
  recognisedRequest,
  ruleBy,
  ruleMade,
  rulePayer,
  rulesPath,
  rulesShown,
  stopRulePath,
  stoppedLine,
  timesWords,
  usesWords,
  wordsRequest,
  type InRule,
  type OwnAccount,
} from "./moneyRecognise";

const names = new Map([
  ["u-1", "Ada Obi"],
  ["u-2", "Bisi"],
]);

describe("the recognised suggestion on To match", () => {
  const withdraw = { reason: "own_transfer" as const, what_it_was: "From our own account", why: "From the account you withdraw to" };
  it("says what it looks like and why", () => {
    expect(recognisedHead(withdraw)).toBe("Looks like your own money");
    expect(recognisedHead({ reason: "owner_money" })).toBe("Looks like your own money");
    expect(recognisedHead({ reason: "loan" })).toBe("Looks like a loan");
    expect(recognisedHead({ reason: "sale" })).toBe("Looks like a sale with no invoice");
    expect(recognisedHead({ reason: "not_ours" })).toBe("Looks like money sent to you by mistake");
    expect(recognisedHead({ reason: "other", words: "Money back from a supplier" })).toBe("Looks like Money back from a supplier");
    expect(recognisedHead({ reason: "other" })).toBe("Looks like money that is not for an invoice");
    expect(recognisedLine(withdraw)).toBe("From our own account: From the account you withdraw to");
    expect(recognisedLine({ what_it_was: "Owner's money", why: " " })).toBe("Owner's money");
  });
  it("Yes sends its reason, words, note and the paired payout", () => {
    expect(recognisedRequest(withdraw)).toEqual({ reason: "own_transfer" });
    expect(recognisedRequest({ ...withdraw, paired_payout: "p-1" })).toEqual({ reason: "own_transfer", payout: "p-1" });
    expect(recognisedRequest({ reason: "loan", note: "From Mama Bisi", what_it_was: "A loan: From Mama Bisi", why: "You said to always treat money from this payer as a loan", rule_id: "r-1" })).toEqual({
      reason: "loan",
      note: "From Mama Bisi",
    });
    expect(recognisedRequest({ reason: "other", words: "POS settlement", what_it_was: "Other: POS settlement", why: "What you said this payer's money was last time" })).toEqual({
      reason: "other",
      words: "POS settlement",
    });
  });
});

describe("Always on the sheet", () => {
  it("is offered to owners, for naira money that names a payer", () => {
    expect(alwaysOffered({ owner: true, kind: "account_credit" })).toBe(true);
    expect(alwaysOffered({ owner: true, kind: "payment" })).toBe(true);
    expect(alwaysOffered({ owner: true, kind: "statement" })).toBe(true);
    expect(alwaysOffered({ owner: false, kind: "account_credit" })).toBe(false);
    expect(alwaysOffered({ owner: true, kind: "cash_in" })).toBe(false);
    expect(alwaysOffered({ owner: true, kind: "pos_sale" })).toBe(false);
    expect(alwaysOffered({ owner: true, kind: "account_credit", currency: "USD" })).toBe(false);
    expect(alwaysOffered({ owner: true })).toBe(false);
    // Where the page knows the payer, that decides.
    expect(alwaysOffered({ owner: true, kind: "account_credit", hasPayer: false })).toBe(false);
    expect(alwaysOffered({ owner: true, kind: "cash_in", hasPayer: true })).toBe(true);
  });
  it("sends always: true only when ticked", () => {
    const f = pickReason(newExplainForm(500_000), "loan");
    expect(explainRequest(f, 500_000)).toEqual({ reason: "loan" });
    expect(explainRequest(f, 500_000, true, true)).toEqual({ reason: "loan", always: true });
    expect(explainRequest({ ...f, note: "From Mama Bisi" }, 500_000, true, true)).toEqual({ reason: "loan", note: "From Mama Bisi", always: true });
  });
  it("says the rule was made", () => {
    expect(explainedLine({ amount_kobo: 10_000_000, what_it_was: "A loan", reason: "loan", rule: { id: "r-1", what_it_was: "A loan" } })).toMatch(
      /^₦100,000 marked as A loan\. Money from this payer will be marked the same way from now on; stop it in Money settings\./,
    );
  });
  it("knows an owner", () => {
    expect(isOwner(["owner"])).toBe(true);
    expect(isOwner(["admin", "owner"])).toBe(true);
    expect(isOwner(["admin"])).toBe(false);
    expect(isOwner(undefined)).toBe(false);
  });
});

describe("refusals in plain words", () => {
  it("words no_payer, paired and stopped", () => {
    expect(refusalWords("no_payer")).toMatch(/^Taskiem was not told who paid this, so it cannot know their money next time\./);
    expect(refusalWords("paired")).toMatch(/already paired/);
    expect(refusalWords("stopped")).toMatch(/already stopped/);
    for (const c of ["no_payer", "paired", "stopped"]) expect(refusalWords(c)).not.toMatch(/_/);
    const e = new ApiError(409, "no_payer: nobody", [], { code: "no_payer" });
    expect((plainRefusal(e) as Error).message).toBe(refusalWords("no_payer"));
  });
});

describe("What it was, recognised", () => {
  it("says Taskiem recognised it, for a rule too", () => {
    expect(saidBy({ how: "recognised", by: "system:recognised", by_name: "Taskiem" }, names)).toBe("Recognised by Taskiem");
    expect(saidBy({ how: "rule", by: "system:rule", by_name: "Taskiem" }, names)).toBe("Recognised by Taskiem");
  });
  it("stops a rule at its route", () => {
    expect(stopRulePath("r 1")).toBe("/v1/money/in-rules/r%201");
  });
});

describe("who may do what", () => {
  const can = (perms: string[]) => (p: string) => perms.includes(p);
  it("follows the as-built table", () => {
    expect(recogniseAccess(can(["invoice.read"]), true)).toEqual({ see: true, change: false, words: false, reveal: false });
    expect(recogniseAccess(can(["invoice.read", "invoice.manage"]), false)).toEqual({ see: true, change: false, words: true, reveal: false });
    expect(recogniseAccess(can(["invoice.read", "invoice.manage"]), true)).toEqual({ see: true, change: true, words: true, reveal: false });
    expect(recogniseAccess(can(["invoice.read", "pii.reveal"]), false).reveal).toBe(true);
    expect(recogniseAccess(can([]), true).see).toBe(false);
  });
});

describe("the settings page", () => {
  it("says what the switch does", () => {
    expect(recogniseHint(true)).toMatch(/^On:/);
    expect(recogniseHint(false)).toMatch(/^Off:/);
  });
  it("asks for rules, stopped and revealed", () => {
    expect(rulesPath()).toBe("/v1/money/in-rules");
    expect(rulesPath({ stopped: true })).toBe("/v1/money/in-rules?stopped=true");
    expect(rulesPath({ reveal: true })).toBe("/v1/money/in-rules?reveal=true");
    expect(rulesPath({ stopped: true, reveal: true })).toBe("/v1/money/in-rules?stopped=true&reveal=true");
    expect(ownAccountPath("a-1")).toBe("/v1/money/own-accounts/a-1");
  });
  it("words our accounts", () => {
    const a: OwnAccount = { id: "a-1", name: "gtbank", title: "GTBank main", bank_name: "GTBank", account: "••6789", ours: true, marked_by: "u-1", marked_by_name: "Ada Obi", marked_at: "2026-12-05T10:00:00Z" };
    expect(accountLine(a)).toBe("GTBank ••6789");
    expect(accountLine({ bank_name: "", account: "••6789" })).toBe("••6789");
    expect(markedLine(a, names)).toBe("Marked as ours by Ada Obi on 5 Dec 2026");
    expect(markedLine(a, names, "u-1")).toBe("Marked as ours by you on 5 Dec 2026");
    expect(markedLine({ ...a, ours: false }, names)).toBe("Not marked as ours");
    expect(markedLine({ ...a, marked_by: undefined, marked_by_name: undefined }, names)).toBe("Marked as ours");
    expect(oursLine(a, true)).toMatch(/^GTBank main is marked as ours\./);
    expect(oursLine({ ...a, title: "" }, false)).toBe("gtbank is no longer marked as ours.");
  });
  const rule = (over: Partial<InRule> = {}): InRule => ({
    id: "r-1",
    reason: "loan",
    note: "From Mama Bisi",
    what_it_was: "A loan: From Mama Bisi",
    by: "account",
    payer: "M•••",
    payer_account: "••4445",
    times: 3,
    created_by: "u-1",
    created_by_name: "Ada Obi",
    created_at: "2026-12-05T10:00:00Z",
    ...over,
  });
  it("words a payer's rule", () => {
    expect(rulePayer(rule())).toBe("M••• (••4445)");
    expect(rulePayer(rule({ by: "name", payer_account: undefined }))).toBe("M•••");
    expect(ruleBy(rule())).toBe("By the account they pay from");
    expect(ruleBy(rule({ by: "name" }))).toBe("By their name");
    expect(timesWords(0)).toBe("Has marked no payments yet");
    expect(timesWords(1)).toBe("Marked 1 payment");
    expect(timesWords(3)).toBe("Marked 3 payments");
    expect(ruleMade(rule(), names)).toBe("Made by Ada Obi on 5 Dec 2026");
    expect(ruleMade(rule({ stopped_at: "2026-12-06T10:00:00Z", stopped_by: "u-2", stopped_by_name: "Bisi" }), names, "u-1")).toBe("Made by you on 5 Dec 2026. Stopped by Bisi on 6 Dec 2026");
    expect(stoppedLine(rule())).toBe("Stopped. Taskiem no longer marks money from this payer as A loan: From Mama Bisi on its own.");
  });
  it("lists open rules first, stopped ones only when asked", () => {
    const open = rule({ id: "open", created_at: "2026-12-01T00:00:00Z" });
    const newer = rule({ id: "newer", created_at: "2026-12-06T00:00:00Z" });
    const stopped = rule({ id: "stopped", created_at: "2026-12-07T00:00:00Z", stopped_at: "2026-12-07T01:00:00Z" });
    expect(rulesShown([open, stopped, newer], false).map((r) => r.id)).toEqual(["newer", "open"]);
    expect(rulesShown([open, stopped, newer], true).map((r) => r.id)).toEqual(["newer", "open", "stopped"]);
    expect(rulesShown(null, true)).toEqual([]);
  });
  it("words and hides the business's own words", () => {
    expect(usesWords(1)).toBe("Used once");
    expect(usesWords(4)).toBe("Used 4 times");
    expect(wordsRequest({ words: "POS settlement" }, true)).toEqual({ words: "POS settlement", hidden: true });
    expect(wordsRequest({ words: "POS settlement" }, false)).toEqual({ words: "POS settlement", hidden: false });
  });
});
