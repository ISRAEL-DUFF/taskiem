// Films the scenes, one picture at a time: node render.mjs <screens folder> <work folder> [scene…]
//   (FILM=<folder> in front: another film made of the same parts, such as ../taskiem-money)
//   (TALL=1 in front: the upright film, 1080 × 1920, in a work folder of its own)
//   → <work>/<scene>/f00000.jpg …; the full film and its parts are joined from the same scenes (finish.py).
// To look first: --stills money:3.2,make:10,cover:full… → <work>/stills
import { createRequire } from "node:module";
import { readFileSync, mkdirSync, existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { build } from "esbuild";
const { chromium } = createRequire(import.meta.url)("playwright");
const [screens, work, ...rest] = process.argv.slice(2);
const here = process.env.FILM ? path.resolve(process.env.FILM) : path.dirname(fileURLToPath(import.meta.url)), brand = path.join(here, "../../../mobile/assets/brand/wordmark-reversed.svg");
await build({ entryPoints: [path.join(here, "film.js")], bundle: true, outfile: path.join(here, "film.bundle.js"), logLevel: "warning" });
const TL = JSON.parse(readFileSync(path.join(here, "timeline.json"), "utf8")), wm = readFileSync(brand, "utf8"), jobs = [];
if (rest[0] === "--stills") {
  mkdirSync(path.join(work, "stills"), { recursive: true });
  for (const s of rest[1].split(",")) { const [id, t] = s.split(":"); jobs.push({ id, t: id === "cover" ? t : +t, f: `stills/${id}-${t}.${id === "cover" ? "png" : "jpg"}` }); }
} else for (const s of TL.scenes) if (!rest.length || rest.includes(s.id)) {
  mkdirSync(path.join(work, s.id), { recursive: true });
  for (let n = 0; n < Math.round(s.dur * TL.fps); n++) { const f = `${s.id}/f${String(n).padStart(5, "0")}.jpg`; if (!existsSync(path.join(work, f))) jobs.push({ id: s.id, t: n / TL.fps, f }); }
}
const TALL = !!process.env.TALL, total = jobs.length, t0 = Date.now();
let done = 0;
await Promise.all(Array.from({ length: +(process.env.PAGES || 2) }, async () => {
  const browser = await chromium.launch({ args: ["--allow-file-access-from-files", "--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--ignore-gpu-blocklist"] });
  const page = await browser.newPage({ viewport: TALL ? { width: 1080, height: 1920 } : { width: 1920, height: 1080 }, deviceScaleFactor: 1 });
  page.on("pageerror", (e) => { console.error(e.stack || String(e)); process.exit(1); });
  page.on("console", (m) => { if (m.type() === "error") console.error(m.text().slice(0, 600)); });
  await page.addInitScript(([tl, s, w, tall]) => { window.TALL = tall; window.TL = tl; window.SCREENS = s; window.WORDMARK = w; }, [TL, "file://" + path.resolve(screens), wm, TALL]);
  await page.goto("file://" + path.join(here, "film.html"));
  await page.evaluate(() => window.ready);
  for (let j; (j = jobs.shift()); ) {
    await page.evaluate(([id, t]) => (id === "cover" ? window.cover(t) : window.seek(id, t)), [j.id, j.t]);
    await page.screenshot({ path: path.join(work, j.f), ...(j.f.endsWith("png") ? {} : { type: "jpeg", quality: 94 }) });
    if (++done % 300 === 0) console.log(`${done}/${total} ${((Date.now() - t0) / 1000) | 0}s`);
  }
  await browser.close();
}));
console.log(`${done} drawn in ${((Date.now() - t0) / 1000) | 0}s`);
