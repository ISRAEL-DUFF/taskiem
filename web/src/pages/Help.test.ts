import { expect, test } from "vitest";
import { helpStands } from "./Help";

test("a person reads where their question stands", () => {
  const now = Date.parse("2026-12-28T10:00:00Z");
  const at = (s: string) => s;
  expect(helpStands({ state: "open", reply_due_at: "2026-12-28T13:00:00Z" }, now, at)).toBe("We answer by 2026-12-28T13:00:00Z");
  // Late, or they wrote again: no promise that is past.
  expect(helpStands({ state: "open", reply_due_at: "2026-12-28T09:00:00Z" }, now, at)).toBe("We have it, and will answer");
  expect(helpStands({ state: "open", reply_due_at: null }, now, at)).toBe("We have it, and will answer");
  expect(helpStands({ state: "waiting", reply_due_at: null }, now, at)).toBe("Answered");
  expect(helpStands({ state: "closed", reply_due_at: null }, now, at)).toBe("Closed");
});
