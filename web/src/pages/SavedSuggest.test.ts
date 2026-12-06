import { describe, expect, it } from "vitest";
import { groupedWords, groupWord, suggestSub, type SavedSuggestion } from "./SavedSuggest";

const thing = (name: string, title: string) => ({ id: name, name, title, kind: "bank_account", hint: "GTB ••6789" });

describe("suggestions' words", () => {
  const fresh: SavedSuggestion = {
    key: "a,b",
    name: "adeyemi",
    title: "Adeyemi",
    things: [thing("adeyemi", "Adeyemi"), thing("ade-gtb", "Adeyemi GTB")],
    words: "Adeyemi GTB and Adeyemi look like the same person. Group them under @adeyemi?",
  };
  const into: SavedSuggestion = { ...fresh, key: "c,s", into: thing("adeyemi", "Adeyemi"), things: [thing("ade-opay", "Adeyemi Opay")] };

  it("groups a new one, adds to a Smarto there", () => {
    expect(groupWord(fresh)).toBe("Group");
    expect(groupWord(into)).toBe("Add");
    expect(groupedWords(fresh, "adeyemi")).toBe("Grouped under @adeyemi");
    expect(groupedWords(into, "adeyemi")).toBe("Added to @adeyemi");
  });

  it("says nothing is lost", () => {
    expect(suggestSub(fresh)).toBe("Each stays saved under its own name too.");
    expect(suggestSub(into)).toBe("It stays saved under its own name too.");
  });
});
