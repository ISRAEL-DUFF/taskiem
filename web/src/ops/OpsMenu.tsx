// The console's menu: a page for each thing staff do, in groups that fold.
// The group of the page on screen is open; what someone opens or folds
// themselves stays so in their browser.

import { useEffect, useState } from "react";
import { matchPath, NavLink } from "react-router-dom";
import { Icon } from "../icons";
import type { Group, OpsPage } from "./menu";

const KEPT = "taskiem-ops-menu";
/** A menu this short has nothing to fold. */
const SHORT = 14;

const ICONS: Record<Group, string> = {
  Home: "dashboard",
  Support: "chat",
  "Businesses and people": "store",
  "Trust and safety": "approvals",
  Money: "money",
  "Platform health": "activity",
  "Growth and content": "sparkle",
  "Staff and audit": "members",
};

function kept(): string[] {
  try {
    const x: unknown = JSON.parse(localStorage.getItem(KEPT) ?? "[]");
    return Array.isArray(x) ? x.filter((g) => typeof g === "string") : [];
  } catch {
    return [];
  }
}

/** The group a page is in: its own, or that of the list it was opened from. */
export function groupOf(menu: { group: Group; pages: OpsPage[] }[], pathname: string): Group | undefined {
  return menu.find((g) => g.pages.some((p) => matchPath({ path: p.path, end: false }, pathname)))?.group;
}

export function OpsMenu({ menu, pathname }: { menu: { group: Group; pages: OpsPage[] }[]; pathname: string }) {
  const [open, setOpen] = useState<string[]>(kept);
  const here = groupOf(menu, pathname);
  // Folded by hand while its page is on screen: until the next page.
  const [shut, setShut] = useState(false);
  useEffect(() => setShut(false), [here]);
  const short = menu.reduce((n, g) => n + g.pages.length, 0) <= SHORT;
  const isOpen = (g: Group) => (g === here ? !shut : open.includes(g));
  const toggle = (g: Group) => {
    const now = isOpen(g);
    const next = now ? open.filter((x) => x !== g) : [...new Set([...open, g])];
    if (g === here) setShut(now);
    setOpen(next);
    try {
      localStorage.setItem(KEPT, JSON.stringify(next));
    } catch {
      // A browser that keeps nothing: open until the page is loaded again.
    }
  };
  return menu.map((g) => {
    const id = `ops-menu-${g.group.toLowerCase().replaceAll(" ", "-")}`;
    const on = short || g.group === "Home" || isOpen(g.group);
    return (
      <div key={g.group} role="group" aria-label={g.group} className={`ops-group${on ? " open" : ""}${g.group === here ? " here" : ""}`}>
        {g.group !== "Home" && !short && (
          <button type="button" className="ops-heading" aria-expanded={on} aria-controls={id} onClick={() => toggle(g.group)}>
            <Icon name={ICONS[g.group]} />
            <span>{g.group}</span>
            <Icon name="chevron" />
          </button>
        )}
        {g.group !== "Home" && short && (
          <div className="section" aria-hidden="true">
            {g.group}
          </div>
        )}
        <div id={id} className={g.group === "Home" || short ? "ops-links flat" : "ops-links"} hidden={!on}>
          {g.pages.map((p) => (
            <NavLink key={p.path} to={p.path}>
              {(g.group === "Home" || short) && <Icon name={p.menu?.icon ?? ""} />}
              {p.menu?.label}
            </NavLink>
          ))}
        </div>
      </div>
    );
  });
}
