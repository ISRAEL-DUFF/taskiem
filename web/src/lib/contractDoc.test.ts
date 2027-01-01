import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { bits, contractParts, slug } from "./contractDoc";

const parts = contractParts(readFileSync(new URL("../../../docs/contracts/app-v1.md", import.meta.url), "utf8"));
const texts = parts.flatMap((p) => p.blocks.flatMap((b) => (b.kind === "p" || b.kind === "h3" ? [b.text] : b.kind === "list" ? b.items : b.kind === "table" ? [b.head, ...b.rows].flat() : [])));

describe("the contract on the developers' page", () => {
  it("has its parts, the signature with its check in it", () => {
    expect(parts.map((p) => p.id)).toEqual(expect.arrayContaining(["the-request", "the-signature", "the-answer", "being-paid", "the-document"]));
    expect(parts.find((p) => p.id === "the-signature")?.blocks.filter((b) => b.kind === "code").map((b) => b.kind === "code" && b.lang)).toEqual(["js", "python"]);
  });

  it("leaves no Markdown unread", () => {
    for (const t of texts) for (const b of bits(t)) if (b.as !== "code") expect(b.text, t).not.toMatch(/\*\*|\]\(|`|^\s*[-#>|]\s/);
    for (const p of parts) for (const b of p.blocks) if (b.kind === "table") for (const r of b.rows) expect(r, p.title).toHaveLength(b.head.length);
  });

  it("links only to parts that are there", () => {
    const ids = new Set(parts.flatMap((p) => [p.id, ...p.blocks.flatMap((b) => (b.kind === "h3" ? [b.id] : []))]));
    const to = texts.flatMap(bits).flatMap((b) => (b.to ? [b.to.slice(1)] : []));
    expect(to.length).toBeGreaterThan(5);
    for (const t of to) expect(ids, t).toContain(t);
  });

  it("reads words", () => {
    expect(slug("A `card` to share")).toBe("a-card-to-share");
    expect(bits("Use **`customer`**, see [Terms](#terms) and [Git](../git.md)")).toEqual([
      { text: "Use " },
      { text: "customer", as: "code" },
      { text: ", see " },
      { text: "Terms", to: "#terms" },
      { text: " and " },
      { text: "Git" },
    ]);
  });
});
