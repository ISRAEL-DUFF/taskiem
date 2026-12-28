import { expect, test } from "vitest";
import { ago } from "./MoneyAlarms";
import { settledWords } from "./Requests";

test("how long since a job's last round, and how a payment was settled", () => {
  expect([20, 60, 600, 7300, 200_000].map(ago)).toEqual(["less than a minute ago", "a minute ago", "10 minutes ago", "2 hours ago", "2 days ago"]);
  expect(settledWords("paid")).toMatch(/was paid/);
  expect(settledWords("not_paid")).toMatch(/in their wallet/);
  expect(settledWords("on_its_way")).toMatch(/goes on/);
});
