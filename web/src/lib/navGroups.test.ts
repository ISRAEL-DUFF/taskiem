import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  foldedAtFirst,
  groupHolding,
  groupNav,
  groupOpen,
  readFolds,
  writeFolds,
  type NavEntry,
  type NavGroupKey,
} from "./navGroups";

const e = (group: NavGroupKey, to: string, show = true): NavEntry => ({
  group,
  to,
  label: to,
  icon: "home",
  show,
});

describe("groupNav", () => {
  it("puts groups in the menu's order and keeps each group's own order", () => {
    const g = groupNav([
      e("settings", "/settings/areas"),
      e("money", "/money"),
      e("top", "/home"),
      e("selling", "/orders"),
      e("money", "/invoices"),
      e("build", "/workflows"),
      e("top", "/chat"),
    ]);
    expect(g.map((x) => x.key)).toEqual(["top", "selling", "money", "build", "settings"]);
    expect(g[0]?.items.map((x) => x.to)).toEqual(["/home", "/chat"]);
    expect(g[2]?.items.map((x) => x.to)).toEqual(["/money", "/invoices"]);
    expect(g[1]?.label).toBe("Selling");
    expect(g[0]?.label).toBe("");
  });

  it("leaves out items not shown, and a group with none shown", () => {
    const g = groupNav([
      e("top", "/home"),
      e("ecommerce", "/desk", false),
      e("ecommerce", "/desk/agents", false),
      e("money", "/money", false),
      e("money", "/payments"),
    ]);
    expect(g.map((x) => x.key)).toEqual(["top", "money"]);
    expect(g[1]?.items.map((x) => x.to)).toEqual(["/payments"]);
  });

  it("shows nothing when nothing is shown", () => {
    expect(groupNav([e("build", "/workflows", false)])).toEqual([]);
  });
});

describe("groupHolding", () => {
  const groups = groupNav([
    e("top", "/home"),
    e("top", "/forms/requests"),
    e("selling", "/forms"),
    e("money", "/money"),
    e("money", "/money/transactions"),
    e("pages", "/pages/sales"),
    e("build", "/pages"),
    e("settings", "/settings"),
    e("settings", "/settings/areas"),
  ]);
  it("finds the group of the page or a page under it", () => {
    expect(groupHolding(groups, "/money/transactions")).toBe("money");
    expect(groupHolding(groups, "/money/things")).toBe("money");
    expect(groupHolding(groups, "/forms")).toBe("selling");
    expect(groupHolding(groups, "/settings/areas")).toBe("settings");
    expect(groupHolding(groups, "/settings")).toBe("settings");
  });
  it("prefers the closest entry", () => {
    expect(groupHolding(groups, "/forms/requests")).toBe("top");
    expect(groupHolding(groups, "/pages/sales")).toBe("pages");
    expect(groupHolding(groups, "/pages/other")).toBe("build");
  });
  it("does not take every settings page for Secrets & settings", () => {
    expect(groupHolding(groups, "/settings/billing")).toBeUndefined();
    expect(groupHolding(groups, "/nowhere")).toBeUndefined();
  });
});

describe("folding", () => {
  it("starts with Build and Settings folded, the rest open", () => {
    const at = (k: NavGroupKey) => foldedAtFirst(k, {});
    expect((["selling", "ecommerce", "money", "team", "pages"] as NavGroupKey[]).map(at)).toEqual([false, false, false, false, false]);
    expect(at("build")).toBe(true);
    expect(at("settings")).toBe(true);
  });
  it("opens them for a business with the technical parts on, and Build for one that only builds", () => {
    expect(foldedAtFirst("build", { advanced: true })).toBe(false);
    expect(foldedAtFirst("settings", { advanced: true })).toBe(false);
    expect(foldedAtFirst("build", { workflowsOnly: true })).toBe(false);
    expect(foldedAtFirst("settings", { workflowsOnly: true })).toBe(true);
  });
  it("keeps the person's choice, the top always open, and the current page's group open unless folded there", () => {
    expect(groupOpen("top", { chosen: { top: true } })).toBe(true);
    expect(groupOpen("money", { chosen: { money: true } })).toBe(false);
    expect(groupOpen("build", { chosen: { build: false } })).toBe(true);
    expect(groupOpen("build", { chosen: {} })).toBe(false);
    expect(groupOpen("build", { chosen: { build: true }, here: "build" })).toBe(true);
    expect(groupOpen("build", { chosen: {}, here: "build", foldedHere: true })).toBe(false);
  });
});

describe("readFolds and writeFolds", () => {
  const kept = new Map<string, string>();
  beforeEach(() =>
    vi.stubGlobal("localStorage", {
      getItem: (k: string) => kept.get(k) ?? null,
      setItem: (k: string, v: string) => void kept.set(k, v),
    }),
  );
  afterEach(() => {
    kept.clear();
    vi.unstubAllGlobals();
  });
  it("keeps the folds in this browser", () => {
    writeFolds({ build: false, money: true });
    expect(readFolds()).toEqual({ build: false, money: true });
  });
  it("reads nothing from a broken value", () => {
    localStorage.setItem("taskiem-nav-folded", "{");
    expect(readFolds()).toEqual({});
  });
  it("does without storage when the browser blocks it", () => {
    vi.stubGlobal("localStorage", {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("blocked");
      },
    });
    expect(readFolds()).toEqual({});
    expect(() => writeFolds({ build: false })).not.toThrow();
  });
});
