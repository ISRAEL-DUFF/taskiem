// A form's one-time links as its page lists them: a person's own link has a
// row; open links made together are one row, since nothing tells one from
// another.

export interface SentLink {
  id: string;
  to?: string;
  state: "waiting" | "used" | "ended";
  created_at: string;
  expires_at: string;
}

export interface LinkRow {
  id: string;
  title: string;
  says: string;
  /** Those that still open the form: what Stop stops. */
  waiting: string[];
}

export function linkRows(links: SentLink[], when: (at: string) => string): LinkRow[] {
  const rows: LinkRow[] = [];
  const open = new Map<string, SentLink[]>();
  for (const l of links) {
    if (l.to) {
      const says = l.state === "waiting" ? `Not used yet. Works until ${when(l.expires_at)}` : l.state === "used" ? "Used" : "Does not work any more";
      rows.push({ id: l.id, title: l.to, says, waiting: l.state === "waiting" ? [l.id] : [] });
      continue;
    }
    const made = open.get(l.created_at);
    if (made) made.push(l);
    else {
      open.set(l.created_at, [l]);
      rows.push({ id: l.created_at, title: "", says: "", waiting: [] });
    }
  }
  return rows.map((r) => {
    const made = open.get(r.id);
    const first = made?.[0];
    if (!made || !first) return r;
    const n = (s: SentLink["state"]) => made.filter((l) => l.state === s).length;
    const parts = [n("used") && `${n("used")} used`, n("waiting") && `${n("waiting")} not used yet`, n("ended") && `${n("ended")} ${n("ended") === 1 ? "does" : "do"} not work any more`].filter(Boolean).join(", ");
    return {
      ...r,
      title: `${made.length} open ${made.length === 1 ? "link" : "links"}, made ${when(first.created_at)}`,
      says: n("waiting") ? `${parts}. Until ${when(first.expires_at)}` : parts,
      waiting: made.filter((l) => l.state === "waiting").map((l) => l.id),
    };
  });
}
