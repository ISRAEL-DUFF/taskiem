// Films ad.html, scene by scene: node render.mjs <screens folder> <work folder> [scene…]
//   → <work>/<scene>/f00000.jpg …; the full film and its parts are joined from the same scenes (finish.py).
// To look first: --stills money:3.2,save:10,cover:full… → <work>/stills
import { createRequire } from "node:module";
import { readFileSync, mkdirSync, existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import path from "node:path";
const { chromium } = createRequire(import.meta.url)("playwright");
const [screens, work, ...rest] = process.argv.slice(2);
const here = path.dirname(fileURLToPath(import.meta.url));
const TL = JSON.parse(readFileSync(path.join(here, "timeline.json"), "utf8"));
const wm = readFileSync(path.join(here, "../../../mobile/assets/brand/wordmark-reversed.svg"), "utf8");
const jobs = [];
if (rest[0] === "--stills") {
  mkdirSync(path.join(work, "stills"), { recursive: true });
  for (const s of rest[1].split(",")) { const [id, t] = s.split(":"); jobs.push({ id, t: id === "cover" ? t : +t, f: `stills/${id}-${t}.jpg` }); }
} else for (const s of TL.scenes) if (!rest.length || rest.includes(s.id)) {
  mkdirSync(path.join(work, s.id), { recursive: true });
  for (let n = 0; n < Math.round(s.dur * TL.fps); n++) { const f = `${s.id}/f${String(n).padStart(5, "0")}.jpg`; if (!existsSync(path.join(work, f))) jobs.push({ id: s.id, t: n / TL.fps, f }); }
}
const total = jobs.length, t0 = Date.now();
let done = 0;
await Promise.all([0, 1, 2, 3].map(async () => {
  const browser = await chromium.launch({ args: ["--allow-file-access-from-files", "--force-gpu-mem-available-mb=3000", "--run-all-compositor-stages-before-draw", "--disable-new-content-rendering-timeout", "--disable-threaded-animation", "--disable-checker-imaging"] });
  const page = await browser.newPage({ viewport: { width: 1080, height: 1920 }, deviceScaleFactor: 1 });
  page.on("pageerror", (e) => { console.error(String(e)); process.exit(1); });
  await page.addInitScript(([tl, s, w]) => { window.TL = tl; window.SCREENS = s; window.WORDMARK = w; }, [TL, "file://" + path.resolve(screens), wm]);
  await page.goto("file://" + path.join(here, "ad.html"));
  await page.evaluate(() => document.fonts.ready);
  for (let j; (j = jobs.shift()); ) {
    await page.evaluate(([id, t]) => (id === "cover" ? window.cover(t) : window.seek(id, t)), [j.id, j.t]);
    await page.screenshot({ path: path.join(work, j.f), type: "jpeg", quality: 93 });
    if (++done % 300 === 0) console.log(`${done}/${total} ${((Date.now() - t0) / 1000) | 0}s`);
  }
  await browser.close();
}));
console.log(`${done} drawn in ${((Date.now() - t0) / 1000) | 0}s`);
