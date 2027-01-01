// what the film does, and when: presses, keys, rings closing; nothing is drawn.
//   SCREENS=<screens> node trace.mjs crew,zero    → trace-crew,zero.json, here; then sounds.py
import { createRequire } from "node:module"; import { readFileSync, writeFileSync } from "node:fs"; import { fileURLToPath } from "node:url";
const { chromium } = createRequire(new URL("../../taskiem-story/render.mjs", import.meta.url))("playwright");
const D = fileURLToPath(new URL("..", import.meta.url)), TL = JSON.parse(readFileSync(D + "timeline.json"));
let js = readFileSync(D + "film.bundle.js", "utf8"); const n0 = js.length;
const rep = (a, b) => { if (!a.test(js)) throw new Error("no " + a); js = js.replace(a, b); };
rep(/async function play\(P, name, f\d*\) \{/, (m) => m + " window.LOG.push(['play', window.NOW, name, arguments[2]]); return;");
rep(/var shuts = \(t, a, d = 0\.9\) => \{/, (m) => m + " window.LOG.push(['shut', window.NOW, a]);");
js = js.replace(/async (show|cut)\(([^)]*)\) \{/g, "async $1($2) { if (window.DRY) return;"); js = js.replace(/R\.render\(/g, "(()=>{})(");
const b = await chromium.launch({ args: ["--allow-file-access-from-files", "--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--ignore-gpu-blocklist"] }), p = await b.newPage({ viewport: { width: 1920, height: 1080 } });
p.on("pageerror", (e) => { console.error(String(e)); process.exit(1); });
await p.route("**/film.bundle.js", (r) => r.fulfill({ body: js, contentType: "text/javascript" }));
await p.addInitScript(([tl, s, w]) => { window.LOG = []; window.TALL = false; window.TL = tl; window.SCREENS = s; window.WORDMARK = w; }, [TL, "file://" + process.env.SCREENS, readFileSync(D + "../../../mobile/assets/brand/wordmark-reversed.svg", "utf8")]);
await p.goto("file://" + D + "film.html"); await p.evaluate(() => window.ready);
const out = {};
const only = process.argv[2]?.split(",");
for (const s of TL.scenes) if (!only || only.includes(s.id)) out[s.id] = await p.evaluate(async ([id, dur]) => { window.LOG = []; await window.seek(id, 0); window.DRY = true; window.LOG = []; for (let t = 0; t < dur; t += 1 / 10) { window.NOW = t; await window.seek(id, t); } window.DRY = false; return window.LOG; }, [s.id, s.dur]);
writeFileSync(`trace-${process.argv[2] ?? "all"}.json`, JSON.stringify(out)); await b.close();
