import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { LIMIT_WORDS, limitWords } from "./limitWords";

test("every limit the server tells has a plain name and what it means", () => {
  const go = readFileSync(new URL("../../../engine/runtime/limits.go", import.meta.url), "utf8");
  const keys = [...go.slice(go.indexOf("var LimitKeys")).matchAll(/^\t\{"([a-z_]+)", "/gm)].map((m) => m[1] ?? "");
  expect(keys.length).toBeGreaterThan(25);
  expect(keys.filter((k) => !LIMIT_WORDS[k])).toEqual([]);
  expect(limitWords("a_new_one", "what it does")).toEqual({ name: "a new one", what: "what it does" });
});
