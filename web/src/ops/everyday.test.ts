import { expect, test } from "vitest";
import type { OpsAppVersion, OpsPayoutRead } from "./client";
import { compareVersions, raisable, readWords, shutOut, weekdayOf } from "./everyday";

const v = (version: string | null, android: number, ios: number): OpsAppVersion => ({ version, android, ios, latest: "2026-12-29T09:00:00Z", old: false });

test("versions are ordered as numbers", () => {
  expect(compareVersions("1.10.0", "1.9.9")).toBeGreaterThan(0);
  expect(compareVersions("1.2.0", "1.2.0")).toBe(0);
  expect(compareVersions("0.9.0", "1.0.0")).toBeLessThan(0);
});

test("the lowest version is raised only to one that every kind of phone has", () => {
  const list = [v("1.10.0", 1, 0), v("1.2.0", 1, 1), v("1.0.0", 1, 0), v(null, 1, 1)];
  expect(raisable(list, "0.1.0")).toEqual([
    { version: "1.2.0", older: 3 },
    { version: "1.0.0", older: 2 },
  ]);
  expect(raisable(list, "1.2.0")).toEqual([]);
  expect(raisable([v("2.0.0", 4, 0)], "1.0.0")).toEqual([{ version: "2.0.0", older: 0 }]);
});

test("how many would have to update", () => {
  expect(shutOut(3, 6)).toBe("3 of 6 phones would have to update before using the app again (50%).");
  expect(shutOut(1, 1000)).toContain("(1%)");
  expect(shutOut(0, 6)).toBe("Every phone in use has it already.");
});

test("what cannot be read", () => {
  const x: OpsPayoutRead = { connector: "paystack", account: "main", failures: 4, last_ok_at: null, last_run_at: null, terminals: 2, terminals_failing: 1, tenant: { id: "t", name: "Ada" }, fault: { class: "credential", http: 401, connector: "paystack", action: "", at: null }, terminal_fault: null };
  expect(readWords(x)[0]).toBe("Its payouts could not be read 4 times in a row. Paystack refused the business’s connection (it answered 401). The owner connects it again in Connections.");
  expect(readWords(x)[1]).toBe("The sales of 1 of its 2 terminals could not be read, 3 times or more in a row.");
  expect(readWords({ ...x, failures: 2, terminals_failing: 0 })).toEqual([]);
});

test("holidays", () => {
  expect(weekdayOf("2027-03-26")).toBe("Friday 26 March 2027");
});
