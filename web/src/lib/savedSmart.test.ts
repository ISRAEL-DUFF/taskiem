import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  groupOfferOf,
  groupOfferWords,
  labelProblem,
  nameBackQuestion,
  partsByKind,
  partsLabelled,
  partsMain,
  partsWithout,
  savedSub,
  type GroupOffer,
  type SavedPart,
  type SavedThing,
} from "./saved";

// Smartos (docs/spec/saved-smart-objects.md): the group offer in words,
// and a Smarto's parts as PUT …/parts takes them after each change.

const now = "2026-12-04T10:00:00Z";
const thing = (x: Partial<SavedThing>): SavedThing => ({
  id: "t",
  owner: "business",
  name: "adeyemi",
  title: "Adeyemi",
  kind: "bank_account",
  hint: "Guaranty Trust Bank ••6789",
  details: {},
  check: { state: "none", account_name: null, via: null, at: null, problem: null },
  to_change: true,
  created_at: now,
  updated_at: now,
  ...x,
});
const part = (id: string, kind: string, label: string, main: boolean): SavedPart => ({ id, name: `adeyemi-${label.toLowerCase()}`, title: "Adeyemi", kind, hint: "••", label, main });

describe("Smartos", () => {
  const gtb = part("a", "bank_account", "GTB", true);
  const opay = part("b", "bank_account", "Opay", false);
  const mtn = part("c", "person", "MTN", true);
  const home = part("d", "place", "home", true);

  it("reads the group offer only from a 409 that carries one", () => {
    const offer: GroupOffer = { name: "adeyemi", holder: thing({}), holder_label: "GTB", holder_name: "adeyemi-gtb", new_label: "MTN", new_name: "adeyemi-mtn" };
    expect(groupOfferOf(new ApiError(409, "taken", [], { name_taken: true, group_offer: offer }))).toEqual(offer);
    expect(groupOfferOf(new ApiError(409, "taken", [], { name_taken: true }))).toBeNull();
    expect(groupOfferOf(new ApiError(400, "bad", [], { group_offer: offer }))).toBeNull();
    expect(groupOfferOf(new Error("x"))).toBeNull();
  });

  it("words the offer: the holder, and the name each keeps", () => {
    const w = groupOfferWords({ name: "adeyemi", holder: thing({}), holder_label: "GTB", holder_name: "adeyemi-gtb", new_label: "MTN", new_name: "adeyemi-mtn" }, "Adeyemi phone", "person");
    expect(w.title).toBe("Group them under @adeyemi?");
    expect(w.body).toBe("@adeyemi is taken by Adeyemi (Guaranty Trust Bank ••6789). Each keeps a name of its own:");
    expect(w.names).toEqual([
      { name: "@adeyemi-gtb", what: "Adeyemi, as GTB", kind: "bank_account" },
      { name: "@adeyemi-mtn", what: "Adeyemi phone, as MTN", kind: "person" },
    ]);
    const s = groupOfferWords({ name: "adeyemi", holder: thing({ kind: "smart", hint: "GTB · MTN" }), parts: [gtb, mtn], new_label: "home", new_name: "adeyemi-home" }, "Adeyemi home");
    expect(s.title).toBe("Add it to @adeyemi?");
    expect(s.body).toContain("@adeyemi already holds GTB, MTN.");
    expect(s.names.map((n) => n.name)).toEqual(["@adeyemi-gtb", "@adeyemi-mtn", "@adeyemi-home"]);
  });

  it("makes one main of its kind, leaving the other kinds", () => {
    expect(partsMain([gtb, opay, mtn], "b")).toEqual([
      { id: "a", label: "GTB", main: false },
      { id: "b", label: "Opay", main: true },
      { id: "c", label: "MTN", main: true },
    ]);
  });

  it("takes a part out, the next of its kind main when the main one went", () => {
    expect(partsWithout([gtb, opay, mtn], "a")).toEqual([
      { id: "b", label: "Opay", main: true },
      { id: "c", label: "MTN", main: true },
    ]);
    expect(partsWithout([gtb, opay, mtn], "b")).toEqual([
      { id: "a", label: "GTB", main: true },
      { id: "c", label: "MTN", main: true },
    ]);
  });

  it("renames a label, tidied, and checks it", () => {
    expect(partsLabelled([gtb, mtn], "c", "  MTN   line ")[1]).toEqual({ id: "c", label: "MTN line", main: true });
    expect(labelProblem(" ")).toBe("Give it a label, like GTB or home.");
    expect(labelProblem("a".repeat(21))).toBe("A label is 20 letters at most.");
    expect(labelProblem("home")).toBeNull();
  });

  it("lists parts by kind, in their order within a kind", () => {
    expect(partsByKind([home, mtn, gtb, opay]).map((p) => p.label)).toEqual(["GTB", "Opay", "MTN", "home"]);
  });

  it("words a Smarto's row and the name-back question", () => {
    expect(savedSub(thing({ kind: "smart", hint: "GTB · MTN" }))).toBe("@adeyemi · GTB · MTN");
    expect(nameBackQuestion("adeyemi-gtb", "adeyemi")).toBe("Only @adeyemi-gtb is left in @adeyemi. Give it the name @adeyemi back?");
  });
});
