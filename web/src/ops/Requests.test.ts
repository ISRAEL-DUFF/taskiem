import { expect, test } from "vitest";
import { timeLeft } from "./Requests";

test("how long a request still waits", () => {
  const now = Date.parse("2026-12-27T12:00:00Z");
  const at = (h: number) => timeLeft(new Date(now + h * 3_600_000).toISOString(), now);
  expect([at(168), at(167.9), at(50), at(47), at(1.5), at(0.5), at(-2)]).toEqual([
    "7 days left", "7 days left", "2 days left", "47 hours left", "1 hour left", "less than an hour left", "less than an hour left",
  ]);
});
