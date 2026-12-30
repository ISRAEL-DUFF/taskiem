import { describe, expect, it } from "vitest";
import type { Suggestion } from "./mentions";
import { parseSmarto, saysSmarto, SMARTO_ACTS, smartoDetail, smartoGroups, smartoNameOf, smartoPartWords, smartoTyped } from "./smarto";

const smart = (name: string, title: string, holds: string): Suggestion => ({ kind: "saved", id: name, name, words: title, sub: `${title} · ${holds}`, savedKind: "smart" });
const saved: Suggestion[] = [smart("adeyemi", "Adeyemi", "GTB"), smart("ade", "Ade", "GTB · MTN"), { kind: "saved", id: "m", name: "ade-gtb", savedKind: "bank_account" }];
const says = (typed: string) => smartoGroups(typed, saved).flatMap((g) => g.items.map((i) => i.body));

describe("Smarto in the chat", () => {
  it("is offered as /smarto is typed, and only as the whole message", () => {
    expect(smartoTyped("/s")).toBeNull();
    expect(smartoTyped("/sm")).toBe("");
    expect(smartoTyped("/smarto")).toBe("");
    expect(smartoTyped("/Smarto add ade")).toBe("add ade");
    expect(smartoTyped("/smartphone")).toBeNull();
    expect(smartoTyped("pay /smarto")).toBeNull();
    expect(saysSmarto("/smarto")).toBe(true);
    expect(saysSmarto("/smartos ade")).toBe(true);
    expect(saysSmarto("/smartphone")).toBe(false);
  });
  it("offers all of them, a new one, and each Smarto", () => {
    expect(says("")).toEqual(["/smarto", "/smarto new", "/smarto adeyemi", "/smarto ade"]);
    // The one of that very name first: Enter takes it.
    expect(says("ade")).toEqual(["/smarto ade", "/smarto adeyemi"]);
    expect(says("@adey")).toEqual(["/smarto adeyemi"]);
    expect(says("add ade")).toEqual(["/smarto add ade", "/smarto add adeyemi"]);
    expect(says("delete adey")).toEqual(["/smarto delete adeyemi"]);
    // Details being typed: sent as they are.
    expect(says("new tunde: 08031234567")).toEqual([]);
    expect(says("add ade Opay 9128940507")).toEqual([]);
    expect(smartoGroups("", saved)[0]?.items[3]).toMatchObject({ name: "Ade", sub: "@ade · GTB · MTN" });
  });
  it("reads a card, and nothing that is not one", () => {
    expect(parseSmarto("nope")).toBeNull();
    expect(parseSmarto('"/smarto"')).toBeNull();
    expect(parseSmarto('{"view":"list","count":1}')).toMatchObject({ view: "list", count: 1, smartos: [], owner: "mine" });
  });
  it("says a part by its label and last digits", () => {
    const part = { id: "1", name: "ade-gtb", kind: "bank_account", main: true };
    expect(smartoPartWords({ ...part, group: "account", label: "GTB", hint: "Guaranty Trust Bank ••5432" })).toBe("GTB ••5432");
    expect(smartoPartWords({ ...part, group: "address", label: "Ikeja", hint: "12 Allen Avenue, Ikeja" })).toBe("12 Allen Avenue, Ikeja");
  });
  it("starts the sentences the chat reads", () => {
    expect(SMARTO_ACTS.map((a) => a.start("ade").join("5"))).toEqual(["Send ₦5 to @ade", "Send ₦5 airtime to @ade", "Deliver 5 to @ade", "Invoice @ade 5"]);
  });
  it("names one, and checks what is typed of them", () => {
    expect(smartoNameOf(" @Mama Tunde's Shop ")).toBe("mama-tundes-shop");
    // As the server names one said in words (smartoNameOr).
    expect(smartoNameOf("Adébáyọ̀ Olú")).toBe("adebayo-olu");
    expect(smartoNameOf("Ɗan Lami & Sons")).toBe("dan-lami-sons");
    expect(smartoDetail("phone", "0803")).toMatch(/whole phone/);
    expect(smartoDetail("phone", "0803 123 4567")).toMatchObject({ shown: "••4567", body: { kind: "person" } });
    expect(smartoDetail("email", "tunde@")).toMatch(/whole email/);
    expect(smartoDetail("address", "12 Allen Avenue", "Ikeja")).toEqual({ shown: "12 Allen Avenue, Ikeja", body: { kind: "place", details: { line: "12 Allen Avenue", area: "Ikeja" } } });
  });
});
