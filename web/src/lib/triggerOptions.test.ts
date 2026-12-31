import { expect, test } from "vitest";
import { cleanList, needsOf } from "./triggerOptions";

test("a trigger's settings, from what is typed", () => {
  expect(cleanList("orders, shop.items, ")).toEqual(["orders", "shop.items"]);
  expect(cleanList(" , ")).toBeUndefined();
  const schema = { type: "object", required: ["audience_id"], properties: { audience_id: { type: "string", title: "Audience ID" } } };
  expect(needsOf(schema, {})).toEqual(["Audience ID"]);
  expect(needsOf(schema, { audience_id: "a1" })).toEqual([]);
});
