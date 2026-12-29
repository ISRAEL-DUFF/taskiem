import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { GROUPS, landing, menuFor, PAGES } from "./menu";

const roles = readFileSync(new URL("../../../engine/ops/roles.go", import.meta.url), "utf8");
const permissions = new Set([...roles.matchAll(/Permission\s*=\s*"([a-z.]+)"/g)].map((m) => m[1]));

test("every page needs a permission the server has", () => {
  expect(permissions.size).toBeGreaterThan(10);
  for (const p of PAGES) {
    expect(p.needs.length, p.path).toBeGreaterThan(0);
    for (const n of p.needs) expect(permissions, p.path).toContain(n);
  }
  expect(new Set(PAGES.map((p) => p.path)).size).toBe(PAGES.length);
});

test("every icon in the menu is drawn", () => {
  const icons = readFileSync(new URL("../icons.tsx", import.meta.url), "utf8");
  for (const p of PAGES) if (p.menu) expect(icons, p.menu.icon).toMatch(new RegExp(`^  ${p.menu.icon}: `, "m"));
});

test("a page opened from another needs no less than it", () => {
  for (const p of PAGES.filter((x) => x.path.endsWith("/:id"))) {
    const list = PAGES.find((x) => x.path === p.path.replace(/\/:id$/, ""));
    if (list) expect(p.needs, p.path).toEqual(list.needs);
  }
});

test("the menu shows what a role may use, and no empty group", () => {
  const labels = (can: string[]) => menuFor(can).map((g) => `${g.group}: ${g.pages.map((p) => p.menu?.label).join(", ")}`);
  expect(labels(["signed", "business.view", "business.suspend.ask", "case.view", "data.requests", "health.view", "person.view", "status.view"])).toEqual([
    "Support: Cases",
    "Businesses and people: All businesses, Find a person, Sign-ups, Data requests",
    "Money: Wallets",
    "Platform health: Message channels, Message templates, Stuck work, Connected services, Background jobs, Emergency switches, Status page, Voice",
    "Staff and audit: Requests",
  ]);
  // Engineers approve large raises, so they have Requests too.
  expect(labels(["signed", "limit.raise", "limit.approve"])).toEqual(["Staff and audit: Requests"]);
  expect(labels(["signed", "home", "announce", "featured", "growth.view"])).toEqual(["Home: Home", "Growth and content: Growth, Announcements, Featured in Explore", "Staff and audit: Requests"]);
  expect(labels(["signed", "translate", "templates", "legal"])).toEqual(["Growth and content: Translations, Ready workflows, Terms and privacy", "Staff and audit: Requests"]);
  expect(labels(["signed", "holidays", "payouts.reads"])).toEqual(["Money: Payouts and terminals, Public holidays"]);
  expect(labels(["signed", "app.versions"])).toEqual(["Platform health: App versions", "Staff and audit: Requests"]);
  expect(labels(["signed", "partners"])).toEqual(["Businesses and people: Partners", "Staff and audit: Requests"]);
  expect(labels(["signed", "moderation.figures", "website"])).toEqual(["Trust and safety: Moderation figures", "Growth and content: Waiting list, Website messages"]);
  expect(labels(["signed"])).toEqual([]);
  expect(menuFor([...permissions] as string[]).map((g) => g.group)).toEqual([...GROUPS]);
});

test("signing in leads to the page they came for, if their role has it", () => {
  const support = ["signed", "business.view", "business.suspend.ask"];
  expect(landing("/ops/requests", support)).toBe("/ops/requests");
  expect(landing("/ops/tenants/b1?x=1", support)).toBe("/ops/tenants/b1?x=1");
  for (const no of ["/ops/staff", "/ops/nowhere", "/ops", "//evil.test", "https://evil.test/ops/requests", undefined, 3]) expect(landing(no, support)).toBe("/ops");
});
