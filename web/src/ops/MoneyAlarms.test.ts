import { expect, test } from "vitest";
import { settledWords } from "./Requests";

test("how a payment was settled", () => {
  expect(settledWords("paid")).toMatch(/was paid/);
  expect(settledWords("not_paid")).toMatch(/in their wallet/);
  expect(settledWords("on_its_way")).toMatch(/goes on/);
});
