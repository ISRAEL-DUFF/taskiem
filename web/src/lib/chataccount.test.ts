import { describe, expect, it } from "vitest";
import { accountLine, accountSavePath, parseAccountCard, savedLine, savedName, type AccountCard } from "./chataccount";
import { messageFill } from "./paymessage";

const card = { name: "FRANCIS OBI", bank: "GTBank", account: "••6789", save_as: "francis", state: "read" };

describe("the account card", () => {
  it("reads the card, and nothing else", () => {
    expect(parseAccountCard(JSON.stringify(card))).toEqual(card);
    expect(parseAccountCard("nope")).toBeUndefined();
    expect(parseAccountCard(JSON.stringify({ name: "X" }))).toBeUndefined();
    expect(parseAccountCard(JSON.stringify({ ...card, state: "odd" }))?.state).toBe("read");
  });

  it("says the bank and the masked number, never more", () => {
    const c = parseAccountCard(JSON.stringify(card)) as AccountCard;
    expect(accountLine(c)).toBe("GTBank ••6789 · name checked with the bank");
    expect(accountLine({ ...c, bank: "" })).toBe("••6789 · name checked with the bank");
  });

  it("once saved, says how to pay it by name", () => {
    const c = parseAccountCard(JSON.stringify({ ...card, state: "saved", saved_name: "francis-o" })) as AccountCard;
    expect(savedName(c)).toBe("francis-o");
    expect(savedLine("@francis-o")).toBe('Send "pay @francis-o 5k for stock" any time');
    expect(savedName(parseAccountCard(JSON.stringify(card)) as AccountCard)).toBe("");
    expect(accountSavePath("a/1")).toBe("/v1/taskiem-chat/accounts/a%2F1/save");
  });

  it("fills the Pay sheet as a message's reading does", () => {
    const a = { found: true, account_number: "0123456789", bank_name: "Guaranty Trust Bank", name: "FRANCIS OBI" };
    expect(messageFill(a)).toMatchObject({ way: "account", initial: { number: "0123456789", bank: "Guaranty Trust Bank" }, expectName: "FRANCIS OBI" });
    expect(messageFill({ ...a, payee: "francis" })).toMatchObject({ way: "person", initial: { who: "@francis" } });
  });
});
