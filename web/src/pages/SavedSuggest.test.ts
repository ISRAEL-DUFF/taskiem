import { describe, expect, it } from "vitest";
import { addedSub, groupedWords, groupWord, savedToast, suggestSub, type SavedSuggestion } from "./SavedSuggest";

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

describe("an account added or saved, its name not checked yet", () => {
  it("says why when the bank could not say", () => {
    expect(addedSub("adeyemi-access")).toBe("As @adeyemi-access, for next time");
    expect(addedSub("adeyemi-access", "the bank did not answer")).toBe("As @adeyemi-access. Name not checked yet: the bank did not answer");
    expect(savedToast("bayo")).toBe("Saved as @bayo.");
    expect(savedToast("bayo", "the bank did not answer")).toBe("Saved as @bayo. Name not checked yet: the bank did not answer");
  });
});
