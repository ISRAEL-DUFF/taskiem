// The help manual's pages (docs/help/README.md), held to the method:
//
//	node docs/help/pages.mjs          every page keeps the template, and every question names a page; fails if not
//	node docs/help/pages.mjs stale    the pages whose sources changed since the commit they were checked against
//
// Node 22 is all it needs; stale needs the repository's history.
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..", "..");
const NOT_AREAS = ["coverage", "questions"];
const HEADINGS = ["What it is", "When to use it", "Words you will see", "Where to find it", "Who can use it", "How to", "Every setting", "Messages it sends", "If something goes wrong", "What it does not do", "Questions people ask", "Related"];
const FIELDS = ["id", "title", "area", "also_called", "for", "who_can_see", "who_can_change", "needs", "on", "sources", "verified"];
const FOR = ["owner", "staff", "customer", "family", "person"];
const ON = ["web", "phone", "chat"];
const list = (v) => (v ?? "").replace(/^\[|\]$/g, "").split(",").map((x) => x.trim()).filter(Boolean);

function git(...args) {
  try {
    return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] }).trim();
  } catch {
    return null;
  }
}

const pages = [];
for (const d of readdirSync(here, { withFileTypes: true })) {
  if (!d.isDirectory() || NOT_AREAS.includes(d.name)) continue;
  for (const f of readdirSync(join(here, d.name)).filter((x) => x.endsWith(".md")).sort()) {
    const src = readFileSync(join(here, d.name, f), "utf8");
    const front = src.match(/^---\n([\s\S]*?)\n---\n/);
    const meta = Object.fromEntries((front?.[1] ?? "").split("\n").map((l) => l.match(/^(\w+): *(.*?)(?:\s+#.*)?$/)).filter(Boolean).map((m) => [m[1], m[2]]));
    pages.push({ id: `${d.name}/${f.slice(0, -3)}`, area: d.name, meta, body: src.slice(front?.[0].length ?? 0), sources: list(meta.sources) });
  }
}

const cmd = process.argv[2] ?? "check";
const wrong = [];
if (cmd === "check") {
  for (const p of pages) {
    const bad = (why) => wrong.push(`${p.id}: ${why}`);
    for (const f of FIELDS) if (!(f in p.meta)) bad(`no "${f}"`);
    if (p.meta.id !== p.id) bad(`id is "${p.meta.id}"`);
    if (p.meta.area !== p.area) bad(`area is "${p.meta.area}"`);
    for (const x of list(p.meta.for)) if (!FOR.includes(x)) bad(`for "${x}"`);
    for (const x of list(p.meta.on)) if (!ON.includes(x)) bad(`on "${x}"`);
    if (!p.sources.length) bad("no sources");
    for (const s of p.sources) if (!existsSync(join(root, s))) bad(`${s} does not exist`);
    if (!p.body.includes(`\n# ${p.meta.title}\n`)) bad("its first heading is not its title");
    const has = [...p.body.matchAll(/^## (.+)$/gm)].map((m) => m[1]);
    if (has.join("|") !== HEADINGS.join("|")) bad(`headings are ${has.join(", ")}`);
    p.body.split(/^## /m).slice(1).forEach((s) => s.split("\n").slice(1).join("").trim() || bad(`"${s.split("\n")[0]}" is empty`));
    // Each task says all three surfaces it is on, what follows and how to undo it.
    for (const t of (p.body.split(/^## How to$/m)[1] ?? "").split(/^## /m)[0].split(/^### /m).slice(1))
      for (const w of [...list(p.meta.on).map((x) => ({ web: "**On the web**", phone: "**On the phone**", chat: "**In chat**" })[x]), "**What happens next:**", "**To undo it:**"])
        if (!t.includes(w)) bad(`"${t.split("\n")[0]}" has no ${w}`);
    // Each setting says all six things.
    for (const t of (p.body.split(/^## Every setting$/m)[1] ?? "").split(/^## /m)[0].split(/^### /m).slice(1))
      for (const w of ["What it does", "Choices", "Starts as", "When you change it", "Who can change it", "Where"])
        if (!t.includes(`- **${w}:**`)) bad(`setting "${t.split("\n")[0]}" has no "${w}"`);
  }
  const asked = {};
  const dir = join(here, "questions");
  for (const f of existsSync(dir) ? readdirSync(dir).filter((x) => x.endsWith(".jsonl")) : [])
    readFileSync(join(dir, f), "utf8").split("\n").forEach((l, i) => {
      if (!l) return;
      const at = `questions/${f}:${i + 1}`;
      try {
        const q = JSON.parse(l);
        if (!pages.some((p) => p.id === q.page)) wrong.push(`${at}: page "${q.page}"`);
        if (!q.ask || !q.must?.length) wrong.push(`${at}: needs "ask" and "must"`);
        asked[q.page] = (asked[q.page] ?? 0) + 1;
      } catch {
        wrong.push(`${at}: not JSON`);
      }
    });
  for (const p of pages) if ((asked[p.id] ?? 0) < 10) wrong.push(`${p.id}: ${asked[p.id] ?? 0} questions, not 10`);
  wrong.forEach((w) => console.log(w));
  console.log(`${pages.length} pages, ${Object.values(asked).reduce((a, b) => a + b, 0)} questions, ${wrong.length} wrong`);
  process.exitCode = wrong.length ? 1 : 0;
} else if (cmd === "stale") {
  let old = 0;
  for (const p of pages) {
    const known = git("cat-file", "-e", `${p.meta.verified}^{commit}`) !== null;
    // Against the files as they are now, committed or not.
    const moved = known ? (git("diff", "--name-only", p.meta.verified, "--", ...p.sources) ?? "").split("\n").filter(Boolean) : [];
    if (known && !moved.length) continue;
    old++;
    console.log(`${p.id}: ${known ? "read it again, these changed:" : `checked at ${p.meta.verified}, which this clone does not have`}`);
    moved.forEach((f) => console.log(`  ${f}`));
  }
  console.log(`${pages.length} pages, ${old} out of date`);
} else {
  console.error("node docs/help/pages.mjs [check | stale]");
  process.exitCode = 2;
}
