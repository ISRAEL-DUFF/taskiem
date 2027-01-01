// Settings has a menu of its own on a computer (docs/spec/web-desktop-redesign.md,
// phase 6): every settings page, in groups, each shown only to those who may
// open it. The side menu's Settings group is part of the same list.

import type { Me } from "../api";
import { areaOn } from "./areas";

export type SettingsEntry = {
  to: string;
  label: string;
  icon: string;
  show: boolean;
};

export type SettingsGroup = { label: string; items: SettingsEntry[] };

/** Settings' pages in their groups, in the order they are read. */
export function settingsGroups(me: Me, can: (permission: string) => boolean): SettingsGroup[] {
  const owner = me.roles.includes("owner");
  const groups: SettingsGroup[] = [
    {
      label: me.tenant_kind === "workflows" ? "General" : "Your business",
      items: [
        { to: "/settings/areas", label: me.tenant_kind === "workflows" ? "What you use" : "What your business uses", icon: "settings", show: owner },
        { to: "/settings/payments", label: "Payments", icon: "money", show: can("invoice.read") || owner },
        { to: "/settings/links", label: "Linked businesses", icon: "connections", show: can("link.manage") && areaOn(me.areas, "links") },
        // Once Schools is on, its settings are a tab of Schools.
        { to: "/settings/schools", label: "Schools", icon: "schools", show: owner && !me.schools },
        { to: "/settings/billing", label: "Billing", icon: "billing", show: can("billing.manage") },
        { to: "/support-access", label: "Taskiem support", icon: "info", show: owner },
      ],
    },
    {
      label: "Customers",
      items: [
        { to: "/settings/customers", label: "Customer chats", icon: "chat", show: can("order.handle") || can("storefront.manage") },
        { to: "/settings/discover", label: "Discover", icon: "search", show: can("storefront.manage") },
      ],
    },
    {
      label: "Every day",
      items: [
        { to: "/settings/notifications", label: "Notifications", icon: "bell", show: !!me.user },
        { to: "/settings/voice", label: "Voice", icon: "mic", show: true },
        // What Taskiem writes and answers in, voice or not: the same page as
        // Voice, Hearing, Languages.
        { to: "/settings/voice/languages", label: "Languages", icon: "chat", show: can("secret.manage") },
        { to: "/settings/saved", label: "Saved accounts", icon: "bank", show: true },
      ],
    },
    {
      label: "Technical",
      items: [
        { to: "/settings", label: "Secrets & settings", icon: "settings", show: can("secret.manage") || can("workflow.read") },
        { to: "/settings/keys", label: "Encryption keys", icon: "keys", show: can("key.manage") && !!me.advanced },
        { to: "/audit", label: "Audit log", icon: "audit", show: can("audit.read") },
        { to: "/reports", label: "Reports", icon: "reports", show: can("audit.read") },
      ],
    },
  ];
  return groups.map((g) => ({ ...g, items: g.items.filter((e) => e.show) })).filter((g) => g.items.length > 0);
}

/** The ones the side menu has under Settings, in its order. The rest are
 * reached from Secrets & settings, or from Settings' own menu. */
const SIDE = ["/settings/areas", "/settings/payments", "/settings/notifications", "/settings/billing", "/settings/links", "/settings", "/settings/keys", "/audit", "/reports"];

export function settingsSide(groups: SettingsGroup[]): SettingsEntry[] {
  const all = groups.flatMap((g) => g.items);
  // Who has no Secrets & settings page to reach it from (a cashier) gets
  // the saved accounts in the menu itself.
  const side = all.some((e) => e.to === "/settings") ? SIDE : SIDE.flatMap((to) => (to === "/settings/notifications" ? [to, "/settings/saved"] : [to]));
  return side.flatMap((to) => all.filter((e) => e.to === to));
}

/** Whether the page at pathname is one of Settings'. */
export function inSettings(pathname: string, me: Me): boolean {
  if (me.schools && pathname.startsWith("/settings/schools")) return false;
  return /^\/(settings|support-access|audit|reports)(\/|$)/.test(pathname);
}

/** The settings page whose row is lit: the closest above the address. */
export function settingsAt(groups: SettingsGroup[], pathname: string): string | undefined {
  const path = pathname.replace(/\/+$/, "");
  return groups
    .flatMap((g) => g.items)
    .map((e) => e.to)
    .filter((to) => path === to || (to !== "/settings" && path.startsWith(`${to}/`)))
    .sort((a, b) => b.length - a.length)[0];
}
