// A film's YouTube thumbnails (its thumbnails.html; script.md,
// "Thumbnails"): each design as a PNG and a JPG under YouTube's 2 MB, in
// out/<film>/thumbnails/, with the web app's own Inter (no network).
//
//   node video/films/launch/make-thumbnails.mjs [juggle]

import { readFile, mkdir } from "node:fs/promises";
import { spawnSync } from "node:child_process";
import { createRequire } from "node:module";
import { fileURLToPath, pathToFileURL } from "node:url";
import path from "node:path";

const film = process.argv[2] ?? "launch";
const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");
const here = path.join(repo, "video", "films", film);
const require = createRequire(path.join(repo, "web", "package.json"));
const { chromium } = require("@playwright/test");
const out = path.join(repo, "video", "out", film, "thumbnails");
await mkdir(out, { recursive: true });

const inter = await readFile(require.resolve("@fontsource-variable/inter/files/inter-latin-wght-normal.woff2"));
const fontCSS = `@font-face{font-family:"Inter";src:url(data:font/woff2;base64,${inter.toString("base64")}) format("woff2");font-weight:100 900}`;

const designs = {
  launch: { say: [1280, 720], familiar: [1280, 720], before: [1280, 720], short: [1080, 1920] },
  juggle: { jobs: [1280, 720], hats: [1280, 720], short: [1080, 1920] },
}[film];
const browser = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined });
for (const [name, [w, h]] of Object.entries(designs)) {
  const page = await browser.newPage({ viewport: { width: w, height: h }, deviceScaleFactor: 1 });
  const url = pathToFileURL(path.join(here, "thumbnails.html"));
  url.search = `v=${name}`;
  await page.goto(url.href);
  await page.addStyleTag({ content: fontCSS });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForLoadState("networkidle");
  const png = path.join(out, `thumbnail-${name}.png`);
  await page.locator(".t").screenshot({ path: png });
  const jpg = png.replace(/\.png$/, ".jpg");
  spawnSync("ffmpeg", ["-loglevel", "error", "-y", "-i", png, "-q:v", "2", jpg]);
  console.log(jpg);
  await page.close();
}
await browser.close();
