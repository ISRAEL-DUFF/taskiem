import { describe, expect, it } from "vitest";
import type { Output } from "@sdk/wd";
import {
  answerMissing,
  buttonDoes,
  buttonWords,
  commandProblem,
  COMMAND,
  figureOf,
  firstAnswer,
  itemField,
  itemValue,
  newTool,
  outputName,
  partTitle,
  pickOf,
  pickValue,
  sentenceParts,
  sentenceText,
  shownToCustomers,
  suggestCommand,
  toolProblem,
  toolProblemWords,
} from "./toolbuild";

const out = (name: string, type: Output["type"], title: string): Output => ({
  name,
  type,
  title,
  description: title,
  value: `=steps.s.output.${name}`,
});

describe("suggestCommand", () => {
  it("makes a command from a name", () => {
    expect(suggestCommand("Log an expense")).toBe("log-an-expense");
    expect(suggestCommand("  Leave left?  ")).toBe("leave-left");
    expect(suggestCommand("Café orders")).toBe("cafe-orders");
    expect(suggestCommand("2024 Stock count")).toBe("stock-count");
  });
  it("keeps to 2 to 24 letters, cut where a word ends", () => {
    const long = suggestCommand("Record what every customer bought today");
    expect(long.length).toBeLessThanOrEqual(24);
    expect(long).toBe("record-what-every");
    expect(suggestCommand("x")).toBe("x-tool");
    expect(suggestCommand("!!")).toBe("my-tool");
  });
  it("always gives a command the validator takes", () => {
    for (const n of ["A", "Log an expense", "123", "Ọjà", "a b c d e f g h i j k l m n o p"])
      expect(COMMAND.test(suggestCommand(n)), n).toBe(true);
  });
});

describe("commandProblem", () => {
  it("says what is wrong in words", () => {
    expect(commandProblem("")).toMatch(/word to call it/);
    expect(commandProblem("1st")).toMatch(/letter/);
    expect(commandProblem("Log")).toMatch(/letter/);
    expect(commandProblem("log it")).toMatch(/small letters, numbers and dashes/);
    expect(commandProblem("a")).toMatch(/2 to 24/);
    expect(commandProblem("expense")).toBeUndefined();
  });
});

describe("the answer's values", () => {
  it("writes and reads back a picked output or words", () => {
    expect(pickValue({ output: "total" })).toBe("=outputs.total");
    expect(pickValue({ text: "Done" })).toBe("Done");
    expect(pickOf(pickValue({ text: "=not a formula" }))).toEqual({ text: "=not a formula" });
    expect(pickOf("=outputs.total")).toEqual({ output: "total" });
    expect(pickOf("Plain")).toEqual({ text: "Plain" });
    expect(pickOf("=outputs.a + outputs.b")).toBeUndefined();
    expect(pickOf("")).toBeUndefined();
  });
  it("makes a sentence of words and values, and reads it back", () => {
    const parts = [{ text: "Logged " }, { output: "amount" }, { text: " for " }, { output: "what" }];
    const text = sentenceText(parts);
    expect(text).toBe('="Logged " + string(outputs.amount) + " for " + string(outputs.what)');
    expect(sentenceParts(text)).toEqual(parts);
  });
  it("keeps words with quotes and plus signs", () => {
    const parts = [{ text: 'She said "yes" + more: ' }, { output: "n" }];
    expect(sentenceParts(sentenceText(parts))).toEqual(parts);
  });
  it("joins words side by side, drops empty ones, and is plain words alone", () => {
    expect(sentenceText([{ text: "All " }, { text: "done" }, { text: "" }])).toBe("All done");
    expect(sentenceParts("All done")).toEqual([{ text: "All done" }]);
    expect(sentenceText([])).toBe("");
    expect(sentenceText([{ output: "" }])).toBe("");
  });
  it("leaves a sentence made by hand alone", () => {
    expect(sentenceParts("=outputs.name + ' has ' + string(outputs.days)")).toBeUndefined();
    expect(sentenceParts("=size(outputs.rows)")).toBeUndefined();
  });
  it("reads a row's field", () => {
    expect(itemValue("name")).toBe("=item.name");
    expect(itemValue("unit price")).toBe('=item["unit price"]');
    expect(itemValue(" ")).toBe("");
    expect(itemField("=item.name")).toBe("name");
    expect(itemField('=item["unit price"]')).toBe("unit price");
    expect(itemField(undefined)).toBe("");
    expect(itemField("=item.a + item.b")).toBeUndefined();
  });
});

describe("firstAnswer", () => {
  const outputs = [out("what", "string", "What for"), out("amount_kobo", "integer", "Amount"), out("rows", "list", "Expenses")];
  it("starts a sentence with the first value", () => {
    expect(firstAnswer("text", outputs, "Log")).toEqual({ type: "text", text: '="What for: " + string(outputs.what)' });
    expect(firstAnswer("text", [], "Log")).toEqual({ type: "text", text: "Done." });
  });
  it("starts a card with the values as lines, money as its amount", () => {
    expect(firstAnswer("card", outputs, "Log")).toEqual({
      type: "card",
      title: "Log",
      lines: [{ label: "What for", value: "=outputs.what" }],
      amount: "=outputs.amount_kobo",
    });
  });
  it("starts a list from the first list", () => {
    expect(firstAnswer("list", outputs, "Log")).toEqual({ type: "list", from: "rows", title: "Expenses", item: { title: "=item.name" } });
  });
  it("is part of a new tool when there is something to show", () => {
    expect(newTool("Log an expense", outputs)).toMatchObject({ name: "Log an expense", command: "log-an-expense", about: "", answer: { type: "text" } });
    expect(newTool("", [])).toEqual({ name: "My tool", command: "my-tool", about: "" });
  });
});

describe("outputName", () => {
  it("names an output from its words, apart from the others", () => {
    expect(outputName("Total spent")).toBe("total_spent");
    expect(outputName("Total spent", ["total_spent"])).toBe("total_spent_2");
    expect(outputName("₦")).toBe("result");
    expect(/^[a-z][a-z0-9_]{0,39}$/.test(outputName("3 things, all of them, the very long name of it"))).toBe(true);
  });
});

describe("toolProblemWords", () => {
  it("says a taken or reserved command plainly", () => {
    expect(toolProblemWords(`"invoice" is one of Taskiem's own commands; choose another word`)).toBe("/invoice is one of Taskiem's own words. Choose another word.");
    expect(toolProblemWords("conflict: in prod, the command /expense is already Petty cash's; choose another")).toBe("/expense is already used by “Petty cash”. Choose another word.");
    expect(toolProblemWords("in prod, the command /expense was just taken by another workflow; choose another")).toMatch(/was just taken/);
    expect(toolProblemWords("a tool's command is 2 to 24 lowercase letters")).toBe("A tool's command is 2 to 24 lowercase letters");
  });
});

describe("toolProblem", () => {
  it("says a field's problem by the field", () => {
    expect(toolProblem({ path: "/tool/about", message: "schema: minLength: got 0, want 1", plain: "Schema: minLength" })).toMatch(/^Say in a line what it is for/);
    expect(toolProblem({ path: "/tool/name", message: "schema: maxLength" })).toMatch(/^Give it a name/);
    expect(toolProblem({ path: "/tool/command", message: "schema: pattern" })).toMatch(/2 to 24 small letters/);
  });
  it("keeps a taken word in its own words, else the server's plain words", () => {
    expect(toolProblem({ path: "/tool/command", message: `"run" is one of Taskiem's own commands; choose another word`, plain: "x" })).toBe("/run is one of Taskiem's own words. Choose another word.");
    expect(toolProblem({ path: "/tool/answer", message: "no output is called \"x\"", plain: "The answer shows something it does not give back." })).toBe("The answer shows something it does not give back.");
  });
});

describe("firstAnswer, for every screen", () => {
  const outs = [out("item", "string", "Item"), out("stage", "string", "Stage"), out("paid_kobo", "integer", "Paid"), out("fees_kobo", "integer", "Fees"), out("members", "list", "Members")];
  it("starts from the results that fit", () => {
    expect(firstAnswer("steps", outs, "My order")).toEqual({ type: "steps", title: "=outputs.item", stages: [""], now: "=outputs.stage" });
    expect(firstAnswer("people", outs, "Ajo")).toMatchObject({ from: "members", item: { name: "=item.name" } });
    expect(firstAnswer("progress", outs, "Fees")).toMatchObject({ value: "=outputs.paid_kobo", target: "=outputs.fees_kobo", money: true });
    expect(firstAnswer("home", outs, "Home")).toMatchObject({ tiles: [{ label: "Item", value: "=outputs.item" }, { label: "Stage" }, { label: "Paid", amount: "=outputs.paid_kobo" }, { amount: "=outputs.fees_kobo" }] });
  });
  it("shows a figure in kobo as money", () => {
    expect(figureOf("paid_kobo")).toEqual({ amount: "=outputs.paid_kobo" });
    expect(figureOf("stage")).toEqual({ value: "=outputs.stage" });
    // Chosen again, the one it was is taken off.
    expect(JSON.stringify({ label: "x", value: "=outputs.stage", ...figureOf("paid_kobo") })).toBe('{"label":"x","amount":"=outputs.paid_kobo"}');
  });
  it("gives a card eight lines, the amount one of them", () => {
    const many = Array.from({ length: 12 }, (_, i) => out(`v${i}`, "string", `V${i}`));
    expect((firstAnswer("card", many, "T") as { lines: unknown[] }).lines).toHaveLength(8);
    expect((firstAnswer("card", [...many, out("a_kobo", "integer", "A")], "T") as { lines: unknown[] }).lines).toHaveLength(7);
  });
  it("starts no line of a card from kobo", () => {
    expect(firstAnswer("card", outs, "T")).toMatchObject({ amount: "=outputs.paid_kobo", lines: [{ label: "Item" }, { label: "Stage" }] });
  });
  it("leaves to pick what nothing fits", () => {
    for (const type of ["list", "people", "steps", "progress", "home"] as const) expect(answerMissing(firstAnswer(type, [], "T")), type).not.toEqual([]);
  });
});

describe("answerMissing", () => {
  it("says what steps still need", () => {
    expect(answerMissing({ type: "steps", title: "T", stages: ["A", ""] })).toEqual(["Write each step, in order.", "Pick the result that says which step it is at now."]);
    expect(answerMissing({ type: "steps", title: "T", stages: ["A", "a "], now: "=outputs.x" })).toEqual(["Two steps have the same words. Change one."]);
    expect(answerMissing({ type: "steps", title: "T", stages: ["A", "B"], now: "=outputs.x" })).toEqual([]);
  });
});

describe("shownToCustomers", () => {
  it("marks what the answer shows, and nothing else", () => {
    const outs = [out("item", "string", "Item"), out("cost", "string", "Cost"), out("members", "list", "Members")];
    const got = shownToCustomers(outs, { type: "people", title: "=outputs.item", from: "members", item: { name: "=item.name" } });
    expect(got.map((o) => !!o.public)).toEqual([true, false, true]);
    expect(shownToCustomers(got, { type: "text", text: "Hi" })).toBe(got);
  });
});

describe("more on an answer", () => {
  const card = { type: "card", title: "T" } as const;
  it("says what its photo, buttons and longer page still need", () => {
    expect(answerMissing({ ...card, photo: { value: "", words: "" } })).toEqual(["Pick its photo."]);
    expect(answerMissing({ ...card, photo: { value: "=outputs.photo", words: " " } })).toEqual(["Say what the photo shows."]);
    expect(answerMissing({ ...card, buttons: [{ label: "", call: "" }, { label: "Call us", call: " " }, { label: "Styles", link: "" }, { label: "Book", tool: "" }] })).toEqual([
      "Write what the button says.",
      "Write the number “Call us” calls.",
      "Write the page “Styles” opens.",
      "Pick what “Book” opens.",
    ]);
    expect(answerMissing({ ...card, buttons: [{ label: "Show", share: { title: "", buttons: [] } }] })).toEqual(["Give the card “Show” shares a title."]);
    expect(answerMissing({ ...card, buttons: [{ label: "Show", share: { title: "T", buttons: [] } }] })).toEqual(["Add what a friend can press on the card “Show” shares."]);
    expect(answerMissing({ ...card, buttons: [{ label: "Show", share: { title: "T", buttons: [{ label: "See", tool: "" }] } }] })).toEqual(["Pick what “See” opens."]);
    expect(answerMissing({ ...card, full: { title: "T", sections: [] } })).toEqual(["Add a part to the longer page."]);
    expect(answerMissing({ ...card, full: { title: "T", sections: [card, { type: "steps", title: "T", stages: [""], now: "=outputs.x" }] } })).toEqual(["Part 2 of the longer page: write each step, in order."]);
    expect(answerMissing({ ...card, photo: { value: "=outputs.photo", words: "A cloth" }, buttons: [{ label: "Call us", call: "0803 123 4567" }], full: { title: "T", sections: [card] } })).toEqual([]);
  });
  it("says what a button does", () => {
    const tools = [{ command: "book", name: "Book a fitting" }];
    expect(buttonWords({ label: "A", call: "0803 123 4567" }, tools)).toBe("Calls 0803 123 4567");
    expect(buttonWords({ label: "A", link: "https://ada.example/" }, tools)).toBe("Opens ada.example");
    expect(buttonWords({ label: "A", link: "=outputs.page" }, tools)).toBe("Opens a page on my website");
    expect(buttonWords({ label: "A", tool: "book" }, tools)).toBe("Opens Book a fitting");
    expect(buttonWords({ label: "A", tool: "gone" }, tools)).toBe("Opens /gone");
    expect(buttonDoes({ label: "A", share: { title: "T", buttons: [] } })).toBe("share");
  });
  it("names a part by what it says", () => {
    const outs = [out("item", "string", "Item")];
    expect(partTitle({ type: "steps", title: "=outputs.item", stages: [] }, outs)).toBe("Item");
    expect(partTitle({ type: "text", text: "Bring your shoes." }, outs)).toBe("Bring your shoes.");
    expect(partTitle({ type: "text", text: "" }, outs)).toBe("A sentence");
  });
  it("marks what the longer page, its buttons and its photo show", () => {
    const outs = [out("item", "string", "Item"), out("cost", "string", "Cost"), out("paid", "list", "Paid"), out("photo", "string", "Photo"), out("ref", "string", "Ref")];
    const got = shownToCustomers(outs, {
      ...card,
      photo: { value: "=outputs.photo", words: "A cloth" },
      buttons: [{ label: "Book", tool: "book", inputs: { ref: "=outputs.ref" } }],
      full: { title: "T", sections: [{ type: "list", title: "Paid", from: "paid", item: { title: "=item.when" } }] },
    });
    expect(got.map((o) => !!o.public)).toEqual([false, false, true, true, true]);
  });
});
