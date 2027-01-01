import { describe, expect, it } from "vitest";
import type { Me } from "../api";
import { inSettings, settingsAt, settingsGroups, settingsSide } from "./settingsMenu";

const me = (over: Partial<Me> = {}) => ({ user: { id: "u1", name: "Ada" }, roles: ["owner"], areas: { links: true }, schools: false, ...over }) as unknown as Me;
const all = () => true;
const none = () => false;
const labels = (groups: ReturnType<typeof settingsGroups>) => groups.flatMap((g) => g.items.map((e) => e.label));

describe("Settings' own menu", () => {
  it("has every settings page for an owner, in groups", () => {
    const groups = settingsGroups(me(), all);
    expect(groups.map((g) => g.label)).toEqual(["Your business", "Customers", "Every day", "Technical"]);
    expect(labels(groups)).toContain("Billing");
    expect(new Set(groups.flatMap((g) => g.items.map((e) => e.to))).size).toBe(labels(groups).length);
  });

  it("shows each page only to those who may open it, and no empty group", () => {
    const groups = settingsGroups(me({ roles: ["staff"] }), none);
    expect(groups.map((g) => g.label)).toEqual(["Every day"]);
    expect(labels(groups)).toEqual(["Notifications", "Voice", "Saved accounts"]);
  });

  it("leaves Schools to its own page once it is on", () => {
    expect(labels(settingsGroups(me({ schools: true }), all))).not.toContain("Schools");
    expect(inSettings("/settings/schools", me({ schools: true }))).toBe(false);
    expect(inSettings("/settings/schools", me())).toBe(true);
  });

  it("gives the side menu its own part of the list, in its order", () => {
    const side = settingsSide(settingsGroups(me(), all)).map((e) => e.to);
    expect(side[0]).toBe("/settings/areas");
    expect(side).toContain("/audit");
    expect(side).not.toContain("/settings/voice");
  });

  it("puts the saved accounts in the side menu of who has no Secrets & settings", () => {
    expect(settingsSide(settingsGroups(me({ roles: ["cashier"] }), none)).map((e) => e.to)).toEqual(["/settings/notifications", "/settings/saved"]);
    expect(settingsSide(settingsGroups(me(), all)).map((e) => e.to)).not.toContain("/settings/saved");
  });

  it("knows a settings page by its address", () => {
    for (const p of ["/settings", "/settings/voice", "/audit", "/reports"]) expect(inSettings(p, me()), p).toBe(true);
    for (const p of ["/settingsx", "/reports-old", "/home", "/money"]) expect(inSettings(p, me()), p).toBe(false);
  });

  it("lights the closest page above the address", () => {
    const groups = settingsGroups(me(), all);
    expect(settingsAt(groups, "/settings")).toBe("/settings");
    expect(settingsAt(groups, "/settings/areas/")).toBe("/settings/areas");
    expect(settingsAt(groups, "/settings/payments/x")).toBe("/settings/payments");
    // A page not in the list lights nothing, not Secrets & settings.
    expect(settingsAt(groups, "/settings/elsewhere")).toBeUndefined();
  });
});
