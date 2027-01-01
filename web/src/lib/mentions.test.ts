import { describe, expect, it } from "vitest";
import {
  alreadyPicked,
  groupSuggestions,
  unlinkedSuggestion,
  insertMention,
  insertWords,
  mentionParts,
  mentionQuery,
  ranPast,
  stillNamed,
  suggest,
  type Suggestion,
  saysItself,
} from "./mentions";

const list: Suggestion[] = [
  { kind: "business", id: "l1", name: "Dangote Stores" },
  { kind: "business", id: "l2", name: "Cherry Blocks" },
  { kind: "business", id: "l3", name: "Ada's Kitchen" },
];

describe("mentions in the composer", () => {
  it("finds the mention being typed", () => {
    expect(mentionQuery("Buy 4 from @Dan", 15)).toEqual({
      mark: "@",
      query: "Dan",
      start: 11,
    });
    expect(mentionQuery("#ri", 3)).toEqual({
      mark: "#",
      query: "ri",
      start: 0,
    });
    expect(mentionQuery("ada@example.com", 15)).toBeNull();
    expect(mentionQuery("@Dangote\nok", 11)).toBeNull();
    expect(mentionQuery("no mark here", 12)).toBeNull();
  });
  it("suggests by a word's start, then by what a name holds", () => {
    expect(suggest(list, "bl").map((s) => s.id)).toEqual(["l2"]);
    expect(suggest(list, "").map((s) => s.id)).toEqual(["l1", "l2", "l3"]);
    expect(suggest(list, "te").map((s) => s.id)).toEqual(["l1"]);
  });
  it("does not take words after a tag already picked as a search for it", () => {
    const names = ["ade", "Rice, 50kg bag"];
    const at = (text: string) => mentionQuery(text, text.length) as NonNullable<ReturnType<typeof mentionQuery>>;
    expect(alreadyPicked(at("send 20k to @ade "), names)).toBe(true);
    expect(alreadyPicked(at("send 20k to @Ade for groceries"), names)).toBe(true);
    expect(alreadyPicked(at("#Rice, 50kg bag and"), names)).toBe(true);
    // Changed, or another name that only begins so: looked for.
    expect(alreadyPicked(at("send 20k to @ade"), names)).toBe(false);
    expect(alreadyPicked(at("send 20k to @adeyemi"), names)).toBe(false);
    expect(alreadyPicked(at("send 20k to @ade and @b"), names)).toBe(false);
    expect(alreadyPicked(at("/invoice ade for"), names)).toBe(false);
  });

  it("knows words that ran past a name typed by hand", () => {
    const at = (text: string) => mentionQuery(text, text.length) as NonNullable<ReturnType<typeof mentionQuery>>;
    const taskiem = [{ label: "", items: [{ kind: "taskiem", id: "taskiem", name: "Taskiem", sub: "" } as Suggestion] }];
    const mama = [{ label: "Businesses", items: [{ kind: "business", id: "l1", name: "Mama Nkechi Foods", sub: "" } as Suggestion] }];
    expect(ranPast(at("@ade for"), [])).toBe(true);
    expect(ranPast(at("@ade for"), taskiem)).toBe(true);
    expect(ranPast(at("@mama nk"), mama)).toBe(false);
    expect(ranPast(at("@zz"), [])).toBe(false);
    expect(ranPast(at("@zz "), [])).toBe(false);
  });

  it("puts the pick in the text", () => {
    const q = { mark: "@" as const, query: "Dan", start: 11 };
    expect(
      insertMention("Buy 4 from @Dan please", q, 15, "Dangote Stores"),
    ).toEqual({ text: "Buy 4 from @Dangote Stores  please", caret: 27 });
  });
  it("keeps only the mentions still named", () => {
    const picked = [
      { kind: "business", name: "Dangote Stores" },
      { kind: "item", name: "Cement" },
    ];
    expect(stillNamed("Ask @dangote stores for #Cement", picked)).toHaveLength(
      2,
    );
    expect(stillNamed("Ask Dangote for cement", picked)).toHaveLength(0);
  });
  it("marks a message's mentions", () => {
    const parts = mentionParts("400 #Cement, then @Cherry Blocks.", [
      {
        kind: "item",
        name: "Cement",
        item_id: "c",
        price_kobo: 950000,
        unit: "bag",
      },
      { kind: "business", name: "Cherry Blocks", link: "l2" },
    ]);
    expect(parts.map((p) => [p.text, p.mention?.kind ?? ""])).toEqual([
      ["400 ", ""],
      ["#Cement", "item"],
      [", then ", ""],
      ["@Cherry Blocks", "business"],
      [".", ""],
    ]);
    expect(mentionParts("plain")).toEqual([{ text: "plain" }]);
  });
});

describe("/ finding a saved thing (saved objects §15 1)", () => {
  it("reads /mum as a saved thing's name, and /invoice as a document", () => {
    expect(mentionQuery("Pay /mum", 8)).toEqual({ mark: "/", query: "mum", start: 4 });
    expect(mentionQuery("/invoice ada", 12)).toMatchObject({ mark: "/", kind: "invoice", query: "ada" });
    expect(mentionQuery("and/or", 6)).toBeNull();
    expect(mentionQuery("/mum and", 8)).toBeNull();
  });
  it("writes a saved thing found with / as its @name", () => {
    const q = mentionQuery("Pay /mu", 7) ?? { mark: "/" as const, query: "", start: -1 };
    expect(insertMention("Pay /mu", q, 7, "mum")).toEqual({ text: "Pay @mum ", caret: 9 });
  });
});

describe("the grouped picker (chat tools)", () => {
  const items = [
    { kind: "item" as const, id: "i1", name: "Rice, 50kg bag", sub: "₦78,000 a bag" },
    { kind: "item" as const, id: "i2", name: "Rice, 25kg bag" },
    { kind: "item" as const, id: "i3", name: "Beans" },
  ];
  const businesses = [{ kind: "business" as const, id: "l1", name: "Rivers Foods Ltd" }];
  it("groups things, then businesses, then Taskiem", () => {
    const g = groupSuggestions("ri", { items, businesses }, true);
    expect(g.map((x) => x.label)).toEqual(["Products", "Businesses", ""]);
    expect(g[0]?.items.map((x) => x.id)).toEqual(["i1", "i2"]);
    const all = groupSuggestions("", { items, businesses }, true);
    expect(all.map((x) => x.label)).toEqual(["Products", "Businesses", ""]);
    expect(all[2]?.items[0]?.kind).toBe("taskiem");
    expect(groupSuggestions("zzz", { items, businesses }, true).map((x) => x.label)).toEqual([""]);
    expect(groupSuggestions("", { items, businesses }, false).some((x) => x.label === "")).toBe(false);
  });
  it("puts saved things between services and businesses", () => {
    const saved = [{ kind: "saved" as const, id: "s1", name: "rivers-depot", sub: "Rivers depot · Yaba", savedKind: "place" }];
    expect(groupSuggestions("ri", { items, businesses, saved }, true).map((x) => x.label)).toEqual(["Products", "Saved", "Businesses", ""]);
  });
  it("puts a saved text's words in place of what was typed", () => {
    const q = mentionQuery("Hello @bank", 11);
    expect(q).not.toBeNull();
    if (!q) return;
    expect(insertWords("Hello @bank", q, 11, "Pay to Bola\nGTBank 0123")).toEqual({ text: "Hello Pay to Bola\nGTBank 0123", caret: 29 });
  });
  it("knows an item written with @ or #", () => {
    const picked = [{ kind: "item", name: "Rice, 25kg bag" }];
    expect(stillNamed("@Rice, 25kg bag is out", picked)).toHaveLength(1);
    expect(stillNamed("#Rice, 25kg bag is out", picked)).toHaveLength(1);
    const parts = mentionParts("@Rice, 25kg bag is out", [{ kind: "item", name: "Rice, 25kg bag" }]);
    expect(parts[0]).toEqual({ text: "@Rice, 25kg bag", mention: { kind: "item", name: "Rice, 25kg bag" } });
  });
});

describe("businesses found in Explore (chat tools phase 6)", () => {
  const card = (name: string, state: string, area = "Yaba") => ({
    business: name.toLowerCase(),
    name,
    area,
    logo: false,
    photos: 0,
    captions: [],
    state: state as "none",
  });
  it("offers those not linked, saying so, and not the linked or blocked", () => {
    expect(unlinkedSuggestion(card("Kola's Bakery", "none"))?.sub).toBe("Not linked · Yaba");
    expect(unlinkedSuggestion(card("Kola's Bakery", "requested"))?.sub).toBe("Not linked · you asked to link");
    expect(unlinkedSuggestion(card("Kola's Bakery", "asked_us"))?.sub).toBe("Not linked · asked you to link");
    expect(unlinkedSuggestion(card("Kola's Bakery", "active"))).toBeNull();
    expect(unlinkedSuggestion(card("Kola's Bakery", "blocked_by_us"))).toBeNull();
    expect(unlinkedSuggestion(card("Kola's Bakery", "none"))?.explore?.name).toBe("Kola's Bakery");
  });
  it("lists them after the linked ones, once each, three at most", () => {
    const linked = [{ kind: "business" as const, id: "l1", name: "Kola Foods" }];
    const found = ["Kola Foods", "Kola's Bakery", "Kolawole Mills", "Kola Stores", "Kola Market"]
      .map((n) => unlinkedSuggestion(card(n, "none")))
      .filter((x) => x !== null);
    const g = groupSuggestions("kola", { items: [], businesses: linked, unlinked: found }, false);
    expect(g).toHaveLength(1);
    expect(g[0]?.items.map((s) => s.name)).toEqual(["Kola Foods", "Kola's Bakery", "Kolawole Mills", "Kola Stores"]);
    expect(g[0]?.items[0]?.explore).toBeUndefined();
  });
});

describe("Enter after a name typed by hand, in the chat with Taskiem", () => {
  const enter = (text: string, first: { kind: "saved" | "business"; name: string; body?: string }) => {
    const q = mentionQuery(text, text.length);
    return !!q && saysItself(text, q, first);
  };
  it("sends a name typed whole, and a new name being given", () => {
    expect(enter("pay @mum", { kind: "saved", name: "mum" })).toBe(true);
    expect(enter("group @a and @b as @tb", { kind: "saved", name: "tunde-bello-gtb" })).toBe(true);
    expect(enter("rename @a to @tb", { kind: "saved", name: "tb-shop" })).toBe(true);
  });
  it("still takes a name half typed, a saved text's words and another's tag", () => {
    expect(enter("pay @mu", { kind: "saved", name: "mum" })).toBe(false);
    expect(enter("@price-list", { kind: "saved", name: "price-list", body: "Rice 45k" })).toBe(false);
    expect(enter("order rice from @kola", { kind: "business", name: "Kola" })).toBe(false);
    expect(enter("pay 45k to @mu", { kind: "saved", name: "mum" })).toBe(false);
  });
});
