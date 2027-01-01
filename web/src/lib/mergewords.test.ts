import { describe, expect, it } from "vitest";
import { sideWords } from "./mergewords";

describe("the two sides of a conflicting edit", () => {
  const step = (config: object, name = "Tell the owner") => ({ id: "tell", type: "http", name, config });
  it("says only what differs, in words", () => {
    const mine = step({ to: "0803", message: "Paid", keep_copy: true });
    const theirs = step({ to: "0805", message: "Paid" });
    expect(sideWords(mine, theirs)).toEqual(["To: 0803", "Keep copy: yes"]);
    expect(sideWords(theirs, mine)).toEqual(["To: 0805", "Keep copy: not set"]);
  });
  it("shows a step whole when the other side took it out", () => {
    expect(sideWords(undefined, step({}))).toEqual([]);
    expect(sideWords(step({}), undefined)).toEqual(["Id: tell", "Type: http", "Name: Tell the owner"]);
    expect(sideWords("Orders", "Shop orders")).toEqual(["Orders"]);
  });
});
