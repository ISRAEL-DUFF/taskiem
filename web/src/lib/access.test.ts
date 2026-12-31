import { expect, test } from "vitest";
import { accessStands, looksWords, type Access } from "./access";

const a = { asked_at: "A", lapses_at: "L", decided_at: null, ends_at: null, ended_at: null, ended_by: null };
const says = (x: Partial<Access> & Pick<Access, "state">) => accessStands({ ...a, ...x }, (s) => `at ${s}`);

test("says where a request to look inside stands", () => {
  expect(says({ state: "asked" })).toBe("Asked at A. Waits for an answer until at L.");
  expect(says({ state: "open", ends_at: "E" })).toBe("Open until at E.");
  expect(says({ state: "refused", decided_at: "D" })).toBe("The owner said no at D.");
  expect(says({ state: "ended", ends_at: "E" })).toBe("Its 24 hours ended at E.");
  expect(says({ state: "ended", ends_at: "E", ended_at: "X", ended_by: "owner" })).toBe("The owner ended it at X.");
  expect(says({ state: "ended", ends_at: "E", ended_at: "X", ended_by: "staff" })).toBe("Taskiem finished at X.");
  expect(says({ state: "withdrawn" })).toBe("Taken back before it was answered.");
  expect(says({ state: "lapsed" })).toBe("Nobody answered in three days.");
  expect([0, 1, 4].map(looksWords)).toEqual(["Nothing was opened.", "One thing was opened.", "4 things were opened."]);
});
