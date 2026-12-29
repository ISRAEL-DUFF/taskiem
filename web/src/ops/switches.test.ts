import { expect, test } from "vitest";
import { offWhat, SWITCHES } from "./switches";

test("every switch says what stops and what goes on", () => {
  for (const what of [...SWITCHES.map((s) => s.what), "connector" as const]) expect(offWhat(what)).toMatch(/\. /);
  expect(offWhat("connector")).toContain("not kept for later");
});
