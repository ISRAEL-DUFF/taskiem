import { expect, test } from "vitest";
import { canApprove } from "./Staff";

test("a change to someone needs an Owner who is neither who asks nor them", () => {
  const [ada, bola, efe, sam] = ["ada", "bola", "efe", "sam"].map((n) => ({ email: `${n}@taskiem.test` })) as [Who, Who, Who, Who];
  expect(canApprove([ada, bola], bola, ada.email)).toBe(false);
  expect(canApprove([ada, bola], sam, ada.email)).toBe(true);
  expect(canApprove([ada], sam, ada.email)).toBe(false);
  expect(canApprove([ada, bola, efe], bola, ada.email)).toBe(true);
});

type Who = { email: string };
