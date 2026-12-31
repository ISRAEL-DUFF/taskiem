import { describe, expect, it } from "vitest";
import { findPages } from "./jump";
import { menuFor, type Permission } from "./menu";
import { groupOf } from "./OpsMenu";

const all = menuFor(["home", "business.view", "staff"] as Permission[]);

describe("jumping to a page", () => {
  it("lists only what the role may open, and all of it before anything is typed", () => {
    const paths = all.flatMap((g) => g.pages.map((p) => p.path));
    expect(findPages(all, " ").map((p) => p.path)).toEqual(paths);
    expect(findPages(menuFor([]), "home")).toEqual([]);
  });
  it("puts a name that begins with what is typed first, and finds words in any order", () => {
    expect(findPages(all, "ALL bus")[0]?.label).toBe("All businesses");
    expect(findPages(all, "businesses all")[0]?.label).toBe("All businesses");
    expect(findPages(all, "zzz")).toEqual([]);
  });
  it("knows the group of a page opened from a list", () => {
    expect(groupOf(all, "/ops/tenants/1234")).toBe("Businesses and people");
    expect(groupOf(all, "/ops/me")).toBeUndefined();
  });
});
