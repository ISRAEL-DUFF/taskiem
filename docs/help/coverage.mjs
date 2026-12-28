// The help manual's coverage check (docs/help/README.md, "List everything
// first"): finds every screen, form, action, chat command and message in the
// code, and says which have no row in docs/help/coverage/<area>.md.
//
//	node docs/help/coverage.mjs             what is missing, wrong or counted twice; fails if anything is
//	node docs/help/coverage.mjs list [text] every thing found (its key, where it is), those with text in them
//	node docs/help/coverage.mjs area <name> only what is wrong in one area's list
//	node docs/help/coverage.mjs labels      switches whose words are in no row (to look through by hand)
//	node docs/help/coverage.mjs summary     how many rows of each status, by area
//
// It finds things by how the code is written, so it is a floor, not proof:
// read the code too. Node 22 is all it needs.
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..", "..");
const read = (p) => readFileSync(join(root, p), "utf8");
const files = (dir, ext, skip = /$^/) =>
  readdirSync(join(root, dir), { recursive: true, withFileTypes: true })
    .filter((f) => f.isFile() && f.name.endsWith(ext))
    .map((f) => relative(root, join(f.parentPath, f.name)))
    .filter((f) => !skip.test(f))
    .sort();

/** key -> where it is. */
const found = new Map();
/** The words of each switch and tick box: [words, where]. */
const labels = [];
const add = (key, at) => found.has(key) || found.set(key, at);
const lineOf = (src, i) => src.slice(0, i).split("\n").length;

/** A file cut into its top-level parts: [name, body, offset]. */
function parts(src, head) {
  const at = [...src.matchAll(head)];
  return at.map((m, i) => [m.slice(1).find(Boolean), src.slice(m.index, at[i + 1]?.index ?? src.length), m.index]);
}

// The web: every address, and every component with something to fill in or choose.
const WEB = /<(Modal|Sheet|Field|KitField|select|textarea|PasswordInput)\b|type="(checkbox|radio|file)"|role="switch"/;
for (const f of files("web/src", ".tsx", /\.test\.|src\/(kit|ui|toast|icons)\.tsx$/)) {
  const src = read(f);
  for (const m of src.matchAll(/<Route\b[^>]*?\bpath="([^"]+)"/gs)) if (m[1] !== "*") add(`route:${m[1]}`, `${f}:${lineOf(src, m.index)}`);
  const short = f.replace("web/src/", "").replace(".tsx", "");
  for (const [name, body, i] of parts(src, /^(?:export )?(?:default )?(?:async )?(?:function (\w+)|const (\w+)(?=[^\n]*=>|[^\n]*memo\(|[^\n]*forwardRef))/gm)) {
    if (WEB.test(body)) add(`web:${short}#${name}`, `${f}:${lineOf(src, i)}`);
    for (const m of body.matchAll(/<input\b[^>]*type="checkbox"[\s\S]*?\/>\s*(?:<span[^>]*>)?\s*([A-Z][^<{]{2,80})/g)) labels.push([m[1].trim(), `${f}:${lineOf(src, i + m.index)}`]);
  }
}

// The phone: every page, sheet and tab, and every part with something to fill in, choose or press.
const PHONE = /\b(TkSwitch|showTkPick\w*|pickOneOf|pickAction|pickSeveral|showTkActs|showTkArcMenu|TkKitField|TkTextBox|TkStepper|TkChoiceChips|TkFormSheet|TkCta|askSure)\b\s*[<(]/;
for (const f of files("mobile/lib", ".dart", /mobile\/lib\/(kit|theme|api)\/|\.g\.dart$/)) {
  const src = read(f);
  const short = f.replace("mobile/lib/", "").replace(".dart", "");
  for (const [name, body, i] of parts(src, /^(?:abstract |final |sealed )*(?:class (\w+)|mixin (\w+)|extension (?!on )(\w+)|(?!class |mixin |extension |import |export |const |final |typedef |enum |abstract |sealed )(?:[A-Z][\w<>?, ()]*?|void|bool|int|double) (\w+)(?:<[^>(]*>)?\()/gm)) {
    // A widget's State is the widget.
    const w = body.match(/^(?:abstract |final |sealed )*class \w+(?:<[^>]*>)? extends \w*State<(\w+)/)?.[1] ?? name;
    if ((/(Page|Screen|Sheet|Tab)$/.test(name) && /extends \w*(Widget|State)/.test(body.slice(0, 200))) || PHONE.test(body)) add(`phone:${short}#${w}`, `${f}:${lineOf(src, i)}`);
    for (const m of body.matchAll(/TkSwitch\(\s*label: '([^'$]{3,80})'/g)) labels.push([m[1], `${f}:${lineOf(src, i + m.index)}`]);
  }
}

// The server: everything that can be changed.
let path = "";
read("api/openapi/openapi.yaml").split("\n").forEach((l, i) => {
  path = l.match(/^  (\/\S+):/)?.[1] ?? path;
  const m = l.match(/^    (put|post|patch|delete):/);
  if (m) add(`api:${m[1].toUpperCase()} ${path}`, `api/openapi/openapi.yaml:${i + 1}`);
});

// The chat's actions, the parts of Taskiem, the roles.
const each = (f, re, key) => {
  const src = read(f);
  for (const m of src.matchAll(re)) add(key(m), `${f}:${lineOf(src, m.index)}`);
};
each("api/chat_actions.go", /\{ID: "([^"]+)"/g, (m) => `chat:${m[1]}`);
each("engine/areas/areas.go", /^\t\w+ +Area = "(\w+)"/gm, (m) => `area:${m[1]}`);
each("engine/access/access.go", /^\t"(\w+)": +(?:All|\{)/gm, (m) => `role:${m[1]}`);
each("engine/access/access.go", /^const (?:Gate|Sales) = "(\w+)"/gm, (m) => `role:${m[1]}`);

// What it tells people: the phone's notifications, WhatsApp's messages, the bell.
each("engine/push/push.go", /^\s*(?:const )?Kind\w+ += "(\w+)"/gm, (m) => `push:${m[1]}`);
each("engine/whatsapp/templates.go", /Name: "(\w+)", Category/g, (m) => `whatsapp:${m[1]}`);
for (const f of [...files("api", ".go", /_test\.go$/), ...files("engine", ".go", /_test\.go$/)]) {
  const src = read(f);
  for (const [name, body, i] of parts(src, /^func (?:\([^)]*\) )?(\w+)/gm)) if (/notices\.Notice\{[^}]/.test(body)) add(`bell:${f.replace(".go", "")}#${name}`, `${f}:${lineOf(src, i)}`);
}

// The public pages a business's customers and families see.
for (const f of files("engine/publicweb/templates/clean", ".html")) {
  const name = f.split("/").pop().replace(".html", "");
  if (name !== "layout") add(`public:${name}`, f);
}

// ---------------------------------------------------------------- the lists

const STATUS = ["To do", "Written", "Done", "Waiting", "Not for users"];
const KINDS = ["Screen", "Action", "Setting", "Message", "Limit"];
const COLUMNS = ["Thing", "Kind", "Web", "Phone", "Chat", "Page", "Status", "Found at"];
const rows = [];
const wrong = [];
const dir = join(here, "coverage");
for (const f of existsSync(dir) ? readdirSync(dir).filter((x) => x.endsWith(".md")).sort() : []) {
  const area = f.replace(".md", "");
  const seen = new Set();
  readFileSync(join(dir, f), "utf8").split("\n").forEach((l, i) => {
    if (!l.startsWith("|") || /^\|\s*(Thing|-+)\s*\|/.test(l)) return;
    const c = l.split(/(?<!\\)\|/).slice(1, -1).map((x) => x.trim());
    const bad = (why) => wrong.push([area, `${f}:${i + 1}: ${why}`]);
    if (c.length !== COLUMNS.length) return bad(`${c.length} columns, not ${COLUMNS.length}`);
    const [thing, kind, , , , page, status, at] = c;
    const s = STATUS.find((x) => status === x || status.startsWith(x + ": "));
    const keys = [...at.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
    if (!thing) bad("no name");
    if (!KINDS.includes(kind)) bad(`kind "${kind}"`);
    if (!s) bad(`status "${status}"`);
    if ((s === "Not for users" || s === "Waiting") && status === s) bad(`${s} says why`);
    if (s && s !== "Not for users" && !/^`[a-z0-9-]+\/[a-z0-9-]+\.md`$/.test(page)) bad(`page "${page}"`);
    if (!keys.length) bad("found nowhere");
    if (seen.has(kind + thing.toLowerCase() + page)) bad(`"${thing}" is listed twice`);
    seen.add(kind + thing.toLowerCase() + page);
    rows.push({ area, thing, kind, page, status: s, keys, bad });
  });
}

const covered = new Set();
for (const r of rows)
  for (const k of r.keys) {
    // A group (…*) is only for what no user sees: elsewhere each thing is named.
    if (k.endsWith("*") && !found.has(k)) {
      const under = [...found.keys()].filter((x) => x.startsWith(k.slice(0, -1)));
      if (r.status !== "Not for users") r.bad(`${k}: name each one`);
      if (!under.length) r.bad(`${k} is not in the code`);
      under.forEach((x) => covered.add(x));
    } else if (found.has(k)) covered.add(k);
    // What the finder does not look for (a phone menu's code, a limit's file) is named by its file.
    else if (/^[\w.-]+\/[\w./-]+$/.test(k) && existsSync(join(root, k))) continue;
    else r.bad(`${k} is not in the code`);
  }
const missing = [...found].filter(([k]) => !covered.has(k));

const [cmd = "check", arg = ""] = process.argv.slice(2);
const say = (x) => console.log(x);
if (cmd === "list") for (const [k, at] of found) (k + at).toLowerCase().includes(arg.toLowerCase()) && say(`${covered.has(k) ? "  " : "- "}${k}\t${at}`);
else if (cmd === "labels") {
  const all = rows.map((r) => r.thing.toLowerCase()).join("\n");
  for (const [w, at] of labels) all.includes(w.toLowerCase()) || say(`${w}\t${at}`);
} else if (cmd === "summary") {
  for (const a of [...new Set(rows.map((r) => r.area))]) {
    const of = rows.filter((r) => r.area === a);
    say(`${a}\t${of.length}\t${STATUS.map((s) => `${s} ${of.filter((r) => r.status === s).length}`).join(", ")}\t${new Set(of.map((r) => r.page).filter((p) => p.startsWith("`"))).size} pages`);
  }
  say(`all\t${rows.length}\t${covered.size} of ${found.size} things found have a row`);
} else if (cmd === "area" || cmd === "check") {
  for (const [a, w] of wrong) (cmd === "check" || a === arg) && say(w);
  if (cmd === "check") for (const [k, at] of missing) say(`no row: ${k}\t${at}`);
  say(`${rows.length} rows, ${covered.size} of ${found.size} things found, ${wrong.length} wrong`);
  process.exitCode = wrong.length || (cmd === "check" && missing.length) ? 1 : 0;
} else {
  say("node docs/help/coverage.mjs [check | list <text> | area <name> | labels | summary]");
  process.exitCode = 2;
}
