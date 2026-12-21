// The side menu in groups by business area (App.tsx): what a business uses
// every day at the top with no heading, then Selling, E-commerce, Schools,
// Money, Team, Your pages, Build and Settings. A group shows only the items
// the person may see and whose area is on; a group with none is left out.

export type NavGroupKey =
  | "top"
  | "selling"
  | "ecommerce"
  | "schools"
  | "money"
  | "team"
  | "pages"
  | "build"
  | "settings";

/** One menu entry: where it goes, its words and icon, whether this person
 * sees it, and a count to show by it. */
export type NavEntry = {
  group: NavGroupKey;
  to: string;
  label: string;
  icon: string;
  show: boolean;
  count?: string;
};

export type NavGroup = {
  key: NavGroupKey;
  /** The heading; empty for the top group, which has none. */
  label: string;
  /** The heading's icon, shown only when the menu is a rail of icons. */
  icon: string;
  items: NavEntry[];
};

/** The groups in the menu's order. */
export const NAV_GROUPS: readonly Omit<NavGroup, "items">[] = [
  { key: "top", label: "", icon: "" },
  { key: "selling", label: "Selling", icon: "bag" },
  { key: "ecommerce", label: "E-commerce", icon: "box" },
  { key: "schools", label: "Schools", icon: "schools" },
  { key: "money", label: "Money", icon: "card" },
  { key: "team", label: "Team", icon: "members" },
  { key: "pages", label: "Your pages", icon: "pin" },
  { key: "build", label: "Build", icon: "bolt" },
  { key: "settings", label: "Settings", icon: "settings" },
];

/** The entries in their groups, in the menu's order and each group's own
 * order; only those shown, and no group left empty. */
export function groupNav(entries: NavEntry[]): NavGroup[] {
  return NAV_GROUPS.map((g) => ({
    ...g,
    items: entries.filter((e) => e.group === g.key && e.show),
  })).filter((g) => g.items.length > 0);
}

/** Whether an entry's page is the one at pathname, or one under it. Secrets &
 * settings (/settings) counts only on its own page, since every other
 * settings page is under it. */
function holds(to: string, pathname: string): boolean {
  if (pathname === to) return true;
  return to !== "/settings" && pathname.startsWith(to + "/");
}

/** The group holding the page at pathname: the one whose entry matches it
 * most closely (To fill in, /forms/requests, over Forms), if any. */
export function groupHolding(
  groups: NavGroup[],
  pathname: string,
): NavGroupKey | undefined {
  let best: { key: NavGroupKey; len: number } | undefined;
  for (const g of groups)
    for (const e of g.items)
      if (holds(e.to, pathname) && (!best || e.to.length > best.len))
        best = { key: g.key, len: e.to.length };
  return best?.key;
}

/** Build and Settings start folded; the rest open. A business with the
 * technical parts on (Advanced) has them open, as More was; a business that
 * only builds workflows has Build open, since that is what it is for. */
export function foldedAtFirst(
  key: NavGroupKey,
  o: { advanced?: boolean; workflowsOnly?: boolean },
): boolean {
  if (o.advanced) return false;
  if (key === "build") return !o.workflowsOnly;
  return key === "settings";
}

/** Whether a group's items show: the top group always; the group holding the
 * current page unless the person folded it while there; else the person's
 * choice in this browser, or how it starts. */
export function groupOpen(
  key: NavGroupKey,
  o: {
    here?: NavGroupKey;
    foldedHere?: boolean;
    chosen: Partial<Record<NavGroupKey, boolean>>;
    advanced?: boolean;
    workflowsOnly?: boolean;
  },
): boolean {
  if (key === "top") return true;
  if (key === o.here) return !o.foldedHere;
  const folded = o.chosen[key];
  return folded === undefined ? !foldedAtFirst(key, o) : !folded;
}

const KEY = "taskiem-nav-folded";

/** The groups this browser folded (true) or unfolded (false). */
export function readFolds(): Partial<Record<NavGroupKey, boolean>> {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) || "{}");
    return v && typeof v === "object" ? v : {};
  } catch {
    return {};
  }
}

export function writeFolds(f: Partial<Record<NavGroupKey, boolean>>) {
  try {
    localStorage.setItem(KEY, JSON.stringify(f));
  } catch {
    // Storage blocked: kept for this visit only.
  }
}
