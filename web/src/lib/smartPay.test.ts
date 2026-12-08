import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import { smartPartLine, whichChoices, whichTitle } from "./smartPay";
import { payBody, type Payment } from "./payments";
import { savedSuggestions, smartPartPicks, type SavedPart, type SavedThing } from "./saved";
import { insertMention, mentionQuery, stillNamed } from "./mentions";

// A payment to a Smarto (docs/spec/saved-smart-objects.md §6.2, §6.3):
// the part taken on its card, the which-account sheet from a 409, the
// Pay form's words, and the picker's parts.

const pay = (over: Partial<Payment> = {}): Payment => ({
  id: "p1",
  saved_id: "a",
  personal: false,
  payee: "Adeyemi",
  bank_name: "Guaranty Trust Bank",
  account: "••6789",
  account_name: "ADEYEMI BAKARE",
  amount_kobo: 2_000_000,
  purpose: "other",
  purpose_note: "baby snacks",
  note: "",
  first_payment: false,
  changed_account: false,
  needs_ok: "",
  status: "prepared",
  reason: null,
  fee_kobo: null,
  started_from: "chat",
  prepared_by: "user:ada",
  confirmed_by: null,
  created_at: "2026-12-04T10:00:00Z",
  confirmed_at: null,
  finished_at: null,
  again: false,
  ...over,
});
const part = (id: string, name: string, label: string, hint: string, main: boolean, kind = "bank_account"): SavedPart => ({ id, name, title: "Adeyemi", kind, hint, label, main });

describe("a payment to a Smarto", () => {
  it("says which part was taken", () => {
    expect(smartPartLine(pay({ smart: { id: "s", name: "adeyemi", label: "GTB" } }))).toBe("@adeyemi · GTB ••6789");
    expect(smartPartLine(pay({ smart: { id: "s", name: "adeyemi", label: "" } }))).toBe("@adeyemi · Guaranty Trust Bank ••6789");
    expect(smartPartLine(pay())).toBe("");
  });

  it("asks which account", () => {
    expect(whichTitle("adeyemi")).toBe("Which account for @adeyemi?");
    expect(whichTitle("@adeyemi")).toBe("Which account for @adeyemi?");
  });

  it("reads the accounts a 409 which_account offers", () => {
    const opay = part("b", "adeyemi-opay", "Opay", "OPay ••5485", false);
    const e = new ApiError(409, "Which account?", [], { code: "which_account", choices: [opay] });
    expect(whichChoices(e)).toEqual([{ part: opay, taken: false }]);
    expect(whichChoices(new ApiError(409, "again", [], { code: "pay_again" }))).toBeNull();
    expect(whichChoices(new ApiError(400, "no", [], { code: "which_account" }))).toBeNull();
    expect(whichChoices(new Error("x"))).toBeNull();
    expect(whichChoices(new ApiError(409, "Which?", [], { code: "which_account" }))).toEqual([]);
  });
});

describe("the Pay form's words for a Smarto", () => {
  it("sends the name, and what was said with it", () => {
    expect(payBody({ who: "@adeyemi opay", amount: "20k", for: "other", for_note: "snacks" }, "tools")).toMatchObject({ payee: "@adeyemi", payee_words: "@adeyemi opay" });
    expect(payBody({ who: "@adeyemi-opay", amount: "20k" }, "tools")).not.toHaveProperty("payee_words");
    // A name without @ is sent as it is.
    expect(payBody({ who: "Bola Musa", amount: "20k" }, "tools")).toMatchObject({ payee: "Bola Musa" });
    expect(payBody({ who: "Bola Musa", amount: "20k" }, "tools")).not.toHaveProperty("payee_words");
  });
});

describe("the picker's Smartos", () => {
  const now = "2026-12-04T10:00:00Z";
  const smart: SavedThing = {
    id: "s",
    owner: "business",
    name: "adeyemi",
    title: "Adeyemi",
    kind: "smart",
    hint: "GTB · Opay · MTN",
    details: {},
    check: { state: "none", account_name: null, via: null, at: null, problem: null },
    to_change: true,
    created_at: now,
    updated_at: now,
    parts: [
      part("c", "adeyemi-mtn", "MTN", "••4567", true, "person"),
      part("a", "adeyemi-gtb", "GTB", "Guaranty Trust Bank ••6789", true),
      part("b", "adeyemi-opay", "Opay", "OPay ••5485", false),
    ],
  };

  it("offers a Smarto with its parts' hint, and each part by its own name", () => {
    const [s = { kind: "saved" as const, id: "", name: "" }] = savedSuggestions([], [smart], false);
    expect(s.sub).toBe("Adeyemi · GTB · Opay · MTN");
    expect(s.parts?.map((p) => p.name)).toEqual(["adeyemi-gtb", "adeyemi-opay", "adeyemi-mtn"]);
    expect(s.parts?.[0]).toMatchObject({ kind: "saved", sub: "GTB · Guaranty Trust Bank ••6789 · Main", savedKind: "bank_account", savedOwner: "business", savedSensitive: true });
    expect(s.parts?.[1]?.sub).toBe("Opay · OPay ••5485");
  });

  it("offers no parts where only texts go, nor for other kinds", () => {
    expect(savedSuggestions([], [smart], true)).toEqual([]);
    expect(smartPartPicks({ owner: "mine", name: "x", parts: undefined })).toEqual([]);
  });

  it("writes a part picked under its Smarto as the name and its label", () => {
    const picks = smartPartPicks({ ...smart, parts: [...(smart.parts ?? []), part("d", "adeyemi-lekki", "Lekki Office", "Lekki", false, "place"), part("e", "adeyemi-home", "", "Home", false, "place")] });
    expect(picks.map((p) => p.said)).toEqual(["adeyemi gtb", "adeyemi opay", "adeyemi mtn", "adeyemi lekki office", undefined]);
    const opay = picks[1];
    const q = mentionQuery("send 20k to @adey", 17);
    expect(q && opay && insertMention("send 20k to @adey", q, 17, opay.said ?? opay.name, opay.kind)).toEqual({ text: "send 20k to @adeyemi opay ", caret: 26 });
    // Still named in those words, so it goes as the part.
    expect(opay && stillNamed("send 20k to @adeyemi opay for snacks", [opay])).toEqual([opay]);
    expect(opay && stillNamed("send 20k to @adeyemi for snacks", [opay])).toEqual([]);
  });
});
