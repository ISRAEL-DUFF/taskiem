import { expect, test } from "vitest";
import { manyTarget } from "./client";

// As manyTarget in api/ops.go makes it: a passkey given here is taken there.
test("what a passkey is asked for when it is for many things", async () => {
  expect(await manyTarget(["a", "b"])).toBe("1eb7c54d52831bbfe8942af0b1c56b7409523a59ed6ca99c1174fef7eb32c1b5");
  expect(await manyTarget(Array.from({ length: 50 }, () => crypto.randomUUID()))).toHaveLength(64);
});
