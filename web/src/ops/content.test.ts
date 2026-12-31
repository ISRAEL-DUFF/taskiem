import { expect, test } from "vitest";
import type { OpsLegalText, OpsWorkflowTemplate } from "./client";
import { failShare, firstDay, legalStanding, reviewedShare, sheetWords, sortTemplates } from "./content";

test("a language is all reviewed only when all of it is", () => {
  expect(reviewedShare({ texts: 3000, reviewed: 2999, lists: 70, lists_reviewed: 70 })).toBe(99);
  expect(reviewedShare({ texts: 3000, reviewed: 3000, lists: 70, lists_reviewed: 70 })).toBe(100);
  expect(reviewedShare({ texts: 0, reviewed: 0, lists: 0, lists_reviewed: 0 })).toBe(0);
});

test("what a sheet says", () => {
  expect(sheetWords({ agreed: 1, better: 1200, empty: 4 })).toBe("1 right as it is, 1,200 with better words, 4 left empty.");
  expect(sheetWords({ agreed: 0, better: 0, empty: 0 })).toBe("Nothing is filled in.");
});

test("ready workflows by use, by what fails, and by name", () => {
  const t = (title: string, businesses: number, failed: number, lately = 0) => ({ title, businesses, failed, lately, runs: failed * 2 }) as OpsWorkflowTemplate;
  const list = [t("Bills", 2, 9), t("Alerts", 2, 0, 5), t("Cakes", 7, 1)];
  const names = (by: Parameters<typeof sortTemplates>[1]) => sortTemplates(list, by).map((x) => x.title);
  expect(names("used")).toEqual(["Cakes", "Alerts", "Bills"]);
  expect(names("failing")).toEqual(["Bills", "Cakes", "Alerts"]);
  expect(names("new")[0]).toBe("Alerts");
  expect(names("name")).toEqual(["Alerts", "Bills", "Cakes"]);
  expect(list[0]?.title).toBe("Bills");
  expect(failShare({ runs: 0, failed: 0 })).toBeNull();
  expect(failShare({ runs: 8, failed: 2 })).toBe(25);
});

test("one version of a text is in force at a time", () => {
  const t = (document: "terms" | "privacy", starts_on: string, withdrawn_at: string | null = null) => ({ document, starts_on, withdrawn_at }) as OpsLegalText;
  const all = [t("terms", "2027-03-01"), t("terms", "2027-02-01"), t("terms", "2027-02-10", "x"), t("terms", "2027-01-01"), t("privacy", "2027-01-05")];
  expect(all.map((x) => legalStanding(x, all, "2027-02-15"))).toEqual(["later", "now", "withdrawn", "before", "now"]);
  expect(firstDay("2027-02-27")).toBe("2027-03-01");
});
