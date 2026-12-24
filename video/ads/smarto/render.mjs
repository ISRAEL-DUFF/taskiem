// Films ad.html: node render.mjs <screens folder> <work folder> [--ad folder] [--stills 1.2,5,cover…] [--from s --to s]
// Four browsers draw a frame each at a time; fast moments (timeline blur) are
// drawn four times a frame (or the timeline's sub), for finish.py to average.
import { createRequire } from "node:module";
import { readFileSync, mkdirSync, existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import path from "node:path";
const { chromium } = createRequire(import.meta.url)("playwright");
const [screens, work, ...rest] = process.argv.slice(2);
const arg = (k) => (rest.includes(k) ? rest[rest.indexOf(k) + 1] : null);
const here = path.resolve(arg("--ad") || path.dirname(fileURLToPath(import.meta.url)));
const TL = JSON.parse(readFileSync(path.join(here, "timeline.json"), "utf8"));
const wm = readFileSync(path.join(here, "../../../mobile/assets/brand/wordmark-reversed.svg"), "utf8");
mkdirSync(work, { recursive: true });
let jobs = [];
if (arg("--stills")) jobs = arg("--stills").split(",").map((s) => s === "cover" ? { t: s, f: "cover.jpg" } : ({ t: +s, f: `s${(+s).toFixed(2).padStart(5, "0")}.jpg` }));
else {
  const a = Math.round((+arg("--from") || 0) * TL.fps), b = Math.round((+arg("--to") || TL.dur) * TL.fps);
  for (let n = a; n < b; n++) {
    const t = n / TL.fps, sub = TL.blur.some(([x, y]) => t >= x && t < y) ? TL.sub || 4 : 1, id = String(n).padStart(5, "0");
    for (let k = 0; k < sub; k++) jobs.push({ t: t + (k / sub) * (0.75 / TL.fps), f: sub > 1 ? `b${id}_${k}.jpg` : `f${id}.jpg` });
  }
  // what is there already is kept, a blurred picture put together too
  jobs = jobs.filter((j) => !existsSync(path.join(work, j.f)) && !existsSync(path.join(work, j.f.replace(/^b(\d+)_\d/, "f$1"))));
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
    // (the browser finishes all its drawing before a picture is taken)
    await page.evaluate((t) => window.seek(t), j.t);
    await page.screenshot({ path: path.join(work, j.f), type: "jpeg", quality: 96 });
    if (++done % 200 === 0) console.log(`${done}/${total} ${((Date.now() - t0) / 1000) | 0}s`);
  }
  await browser.close();
}));
console.log(`${done} drawn in ${((Date.now() - t0) / 1000) | 0}s`);
