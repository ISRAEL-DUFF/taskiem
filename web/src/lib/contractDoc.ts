// docs/contracts/app-v1.md read into parts, for the page developers read it
// on (pages/Developers.tsx): the headings, paragraphs, lists, tables and
// code that file has, and no more of Markdown than that. lib/contractDoc
// .test.ts fails when the file has something this does not know.

export type DocBlock =
  | { kind: "p" | "h3"; text: string; id?: string }
  | { kind: "list"; numbered: boolean; items: string[] }
  | { kind: "table"; head: string[]; rows: string[][] }
  | { kind: "code"; lang: string; text: string };

export interface DocPart {
  id: string;
  title: string;
  blocks: DocBlock[];
}

export const slug = (title: string) => title.toLowerCase().replace(/`/g, "").replace(/[^a-z0-9 -]/g, "").trim().replace(/ /g, "-");

const cells = (row: string) =>
  row
    .trim()
    .replace(/^\||\|$/g, "")
    .split(/(?<!\\)\|/)
    .map((c) => c.trim().replace(/\\\|/g, "|"));

/** The parts under each `##`; what stands before the first is left out. */
export function contractParts(md: string): DocPart[] {
  const parts: DocPart[] = [];
  const lines = md.split("\n");
  let i = 0;
  const run = (is: (l: string) => boolean) => {
    const from = i;
    for (let l = lines[i]; l !== undefined && is(l); l = lines[i]) i++;
    return lines.slice(from, i);
  };
  for (let line = lines[i]; line !== undefined; line = lines[i]) {
    if (line.startsWith("## ")) {
      const title = line.slice(3).trim();
      parts.push({ id: slug(title), title, blocks: [] });
      i++;
      continue;
    }
    const part = parts[parts.length - 1];
    if (!part || !line.trim()) {
      i++;
      continue;
    }
    const b = part.blocks;
    if (line.startsWith("### ")) {
      const text = line.slice(4).trim();
      b.push({ kind: "h3", text, id: slug(text) });
      i++;
    } else if (line.startsWith("```")) {
      i++;
      b.push({ kind: "code", lang: line.slice(3).trim(), text: run((l) => !l.startsWith("```")).join("\n") });
      i++;
    } else if (line.startsWith("|")) {
      const [head = [], , ...rows] = run((l) => l.startsWith("|")).map(cells);
      b.push({ kind: "table", head, rows });
    } else if (/^(- |\d+\. )/.test(line)) {
      const numbered = !line.startsWith("-");
      const items = run((l) => (numbered ? /^\d+\. / : /^- /).test(l)).map((l) => l.replace(/^(- |\d+\. )/, ""));
      b.push({ kind: "list", numbered, items });
    } else {
      b.push({ kind: "p", text: line.trim() });
      i++;
    }
  }
  return parts;
}

export interface Bit {
  text: string;
  as?: "code" | "strong";
  /** A part of this page. A link to another file of the docs is its words alone. */
  to?: string;
}

/** Words with their code, bold and links. */
export function bits(text: string): Bit[] {
  const out: Bit[] = [];
  let at = 0;
  for (const m of text.matchAll(/`([^`]+)`|\*\*(.+?)\*\*|\[([^\]]+)\]\(([^)]+)\)/g)) {
    if (m.index > at) out.push({ text: text.slice(at, m.index) });
    const [, code, bold, words = "", to = ""] = m;
    if (code) out.push({ text: code, as: "code" });
    else if (bold) out.push(...bits(bold).map((x) => ({ ...x, as: x.as ?? ("strong" as const) })));
    else out.push(...bits(words).map((x) => (to.startsWith("#") ? { ...x, to } : x)));
    at = m.index + m[0].length;
  }
  if (at < text.length) out.push({ text: text.slice(at) });
  return out;
}
