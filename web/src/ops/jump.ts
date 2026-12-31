// Finding a page of the console by what someone types.

import type { Group, OpsPage } from "./menu";

export interface JumpPage {
  path: string;
  label: string;
  group: Group;
  icon: string;
}

/** The pages whose name, or group, has every word typed: those whose name
 * begins with it first. */
export function findPages(menu: { group: Group; pages: OpsPage[] }[], typed: string): JumpPage[] {
  const all = menu.flatMap((g) => g.pages.map((p) => ({ path: p.path, label: p.menu?.label ?? "", group: g.group, icon: p.menu?.icon ?? "" })));
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  if (!words.length) return all;
  const rank = (p: JumpPage) => {
    const name = p.label.toLowerCase();
    return name.startsWith(words.join(" ")) ? 0 : words.every((w) => name.includes(w)) ? 1 : 2;
  };
  return all.filter((p) => words.every((w) => `${p.label} ${p.group}`.toLowerCase().includes(w))).sort((a, b) => rank(a) - rank(b));
}
