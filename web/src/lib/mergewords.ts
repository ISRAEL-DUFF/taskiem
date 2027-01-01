// The two sides of a conflicting edit in words (MergeDialog), for a person
// who built the workflow by pictures: only what differs, a line each.

const say = (v: unknown): string => (v === true ? "yes" : v === false ? "no" : v === null ? "nothing" : typeof v === "string" ? v : JSON.stringify(v));
const words = (k: string) => k.replace(/_/g, " ");

function lines(v: unknown, at: string[], out: Map<string, string>) {
  if (v && typeof v === "object") {
    const kids = Array.isArray(v) ? v.map((x, i) => [String(i + 1), x] as const) : Object.entries(v);
    for (const [k, x] of kids) lines(x, [...at, k], out);
    return;
  }
  // Which step a part belongs to is known by its place, and config says nothing.
  const name = at.filter((k) => k !== "config").map(words).join(", ");
  out.set(name.charAt(0).toUpperCase() + name.slice(1), say(v));
}

/** What a side of a conflict says where the two differ; [] when that side took it out. */
export function sideWords(mine: unknown, other: unknown): string[] {
  if (mine === undefined) return [];
  if (mine === null || typeof mine !== "object") return [say(mine)];
  const a = new Map<string, string>();
  const b = new Map<string, string>();
  lines(mine, [], a);
  lines(other, [], b);
  const out = [...a].filter(([k, v]) => b.get(k) !== v).map(([k, v]) => `${k}: ${v}`);
  for (const k of b.keys()) if (other !== undefined && !a.has(k)) out.push(`${k}: not set`);
  return out;
}
