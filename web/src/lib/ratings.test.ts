import { describe, expect, it } from "vitest";
import { avgWords, itemsRated, ratingsWords, reviewWords } from "./ratings";

describe("a business's ratings", () => {
  it("says the average to one place, and how many", () => {
    expect(avgWords(4.46)).toBe("4.5");
    expect(avgWords(5)).toBe("5");
    expect(ratingsWords(1)).toBe("1 rating");
    expect(ratingsWords(12)).toBe("12 ratings");
  });
  it("says each item's stars and what came of a report", () => {
    expect(itemsRated([{ name: "Jollof rice", stars: 1 }, { name: "Chapman", stars: 4 }])).toBe("Jollof rice 1 star · Chapman 4 stars");
    expect(reviewWords("pending")).toBe("Hidden while Taskiem looks at it");
    expect(reviewWords(undefined)).toBe("");
  });
});
