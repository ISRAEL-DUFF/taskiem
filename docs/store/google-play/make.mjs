// Google Play listing images for the Taskiem app: the 3D pictures
// (scenes.py, Blender) with their ground, light and words put on by Chromium.
// The look is the website's: one deep green, the phones the only heroes, lime
// kept for the one thing that matters, Geologica for the words.
//
//   cd mobile && STORE_DIR=/tmp/shots flutter test test/today_tab_test.dart \
//     test/voice_test.dart test/voice_riders_test.dart test/orders_tab_test.dart \
//     test/shop_test.dart test/money_page_test.dart test/taskiem_test.dart \
//     test/stock_page_test.dart test/payroll_test.dart test/school_test.dart
//   python3 -m venv /tmp/bl && /tmp/bl/bin/pip install bpy==5.2.6 pillow
//   /tmp/bl/bin/python docs/store/google-play/scenes.py /tmp/shots /tmp/scenes
//   node docs/store/google-play/make.mjs /tmp/scenes
//
// Writes icon-512.png, feature-1024x500.png and phone-N.png (2160 x 3840,
// as large as Play takes, so the app's words are sharp)
// beside this file. The screens are the app's own, from its screenshot
// tests (mobile/test/looks.dart, STORE_DIR) at three pixels to a point.
import { Buffer } from "node:buffer";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// Playwright is installed once for the machine, not in the repository.
const { chromium } = createRequire(import.meta.url)("playwright");
const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "../../..");
const scenes = process.argv[2];
const out = process.argv[3] ?? here;
if (!scenes) throw new Error("usage: node make.mjs <dir scenes.py wrote> [where to put them]");

const pine = "#0D3B2E";
const lime = "#C8F169";
// Embedded: a page set from a string may not load local files.
const font = (f) => `data:font/ttf;base64,${readFileSync(f).toString("base64")}`;
// The headlines' face, Geologica (OFL), comes from Google Fonts as the website's
// does, not kept here: a font in the repository is one more licence to carry.
const google = await (await globalThis.fetch("https://fonts.googleapis.com/css2?family=Geologica:wght@500")).text();
const url = /url\((https:[^)]+)\)/.exec(google)?.[1];
if (!url) throw new Error("Google Fonts did not give Geologica");
const geologica = Buffer.from(await (await globalThis.fetch(url)).arrayBuffer()).toString("base64");
const faces = `
  @font-face { font-family: Geologica; src: url(data:font/ttf;base64,${geologica}); font-weight: 500; }
  @font-face { font-family: Inter; src: url(${font(join(root, "mobile/assets/fonts/Inter-latin.ttf"))}); font-weight: 100 900; }
  @font-face { font-family: InterMore; src: url(${font(join(root, "mobile/assets/fonts/Inter-latin-ext.ttf"))}); font-weight: 100 900; }
  * { margin: 0; box-sizing: border-box; }
  body { background: ${pine}; overflow: hidden; }
  .all { position: absolute; inset: 0; width: 100%; height: 100%; }
  .words { position: absolute; left: 50px; right: 50px; top: 112px; text-align: center; color: #fff; }
  h1 { font: 500 90px/1.1 Geologica; letter-spacing: -.035em; }
  .words p { font: 400 36px/1.4 Inter; color: #c4d6cc; margin-top: 28px; letter-spacing: -.01em; }`;
const glyph = `<path d="M27 40H61" stroke="${lime}" stroke-width="11" stroke-linecap="round"/><path d="M42 22V58Q42 74 58 74H64" stroke="${lime}" stroke-width="11" stroke-linecap="round" fill="none"/><circle cx="78" cy="74" r="7" fill="#ffffff"/>`;
const wordmark = readFileSync(join(root, "docs/brand/relay/wordmark-reversed.svg"), "utf8");
const img = (n) => `data:image/png;base64,${readFileSync(join(scenes, `${n}.png`)).toString("base64")}`;

// The website's green: light from high on one side, dark at the foot.
const green = (x = 78, y = 34, size = "80% 46%") => `<div class="all" style="background:radial-gradient(${size} at ${x}% ${y}%,#21785a 0,#145440 42%,transparent 100%),linear-gradient(180deg,#0f4536,#0a2f25 58%,#061d17)"></div>`;
// A soft round light, as the website's sparks.
const halo = (x, y, r, a = 1) => `<div style="position:absolute;left:${x - r}px;top:${y - r}px;width:${2 * r}px;height:${2 * r}px;opacity:${a};background:radial-gradient(circle,#f6ffd9 0,#d2f580cc 9%,#c8f16950 28%,#c8f1691a 52%,transparent 70%)"></div>`;
const scene = (n) => `<img class="all" src="${img(n)}" style="filter:drop-shadow(0 40px 60px #02100bb0)">`;

// The voice, as a line of light that passes behind the phone.
const wave = (y) => {
  let bars = "";
  for (let i = 0; i < 60; i++) {
    const x = 9 + i * 18;
    const far = Math.abs(x - 540) / 540;
    const h = 14 + (0.35 + 0.65 * far) * 190 * Math.abs(Math.sin(i * 0.61) * Math.sin(i * 0.23 + 0.9)) + 16 * Math.abs(Math.sin(i * 1.9));
    bars += `<rect x="${x - 4}" y="${y - h / 2}" width="8" height="${h}" rx="4"/>`;
  }
  return `<svg class="all" viewBox="0 0 1080 1920" fill="${lime}"><g style="filter:blur(22px)" opacity=".7">${bars}</g><g opacity=".95">${bars}</g></svg>`;
};

// The payment: it came along the line and waits at the phone; past it the
// line is dark until somebody says yes.
const line = (y) => `
  <div style="position:absolute;left:0;top:${y - 3}px;width:300px;height:6px;background:linear-gradient(90deg,#c8f16950,${lime})"></div>
  <div style="position:absolute;right:0;top:${y - 2}px;width:300px;height:4px;background:#ffffff2e"></div>${halo(214, y, 210)}`;
const waiting = (y) => `<div style="position:absolute;left:44px;top:${y - 48}px;height:96px;padding:0 38px;border-radius:48px;background:#fff;display:flex;align-items:center;gap:16px;font:500 34px Inter;color:#56625b;box-shadow:0 26px 60px #02100b99;letter-spacing:-.01em"><b style="font:700 40px Inter,InterMore;color:#101613">₦450,000</b>waiting for you</div>`;

// The order a person scrolls through them.
const sale = JSON.parse(readFileSync(join(scenes, "5.json"), "utf8"))[0];
const phones = [
  { title: "Let Taskiem run<br>the busy work", sub: "Orders, stock, money and pay day,<br>on the phone you already carry.", ground: green(50, 42) },
  { title: "Every order, from first<br>message to the door", sub: "Accept it, give it to a rider, see it delivered.", ground: green(80, 36) },
  { title: "What came in,<br>and what went out", sub: "Today’s money, and anything that does not add up.", ground: green(20, 40) },
  { title: "Ask out loud,<br>and hear the answer", sub: "Taskiem listens, looks it up and tells you.", ground: green(50, 52) + wave(1130) },
  {
    title: "One sale,<br>all the way through",
    sub: "The stock goes down, the rider sets off,<br>and the money adds up.",
    ground: '<div class="all" style="background:radial-gradient(90% 44% at 62% 44%,#17543f 0,#0b3024 50%,transparent 100%),linear-gradient(#0a2f25,#04110c 62%)"></div>',
    over: halo(sale[0] * 1080, sale[1] * 1920, 170),
  },
  { title: "Nothing moves<br>without your approval", sub: "A payment over someone’s limit waits for you.", ground: green(50, 50) + line(770), over: waiting(770) },
  { title: "Pay day,<br>person by person", sub: "Approve the month once, and see who is paid.", ground: green(22, 38) },
  { title: "A whole school term<br>on one screen", sub: "What has been collected, and who still owes.", ground: green(78, 40) },
];

const browser = await chromium.launch();
async function shoot(w, h, html, name, sharp = false) {
  const page = await browser.newPage({ deviceScaleFactor: sharp ? 2 : 1 });
  await page.setViewportSize({ width: w, height: h });
  await page.setContent(`<!doctype html><html><head><style>${faces}</style></head><body>${html}</body></html>`);
  await page.evaluate(() => globalThis.document.fonts.ready);
  await page.screenshot({ path: join(out, name), clip: { x: 0, y: 0, width: w, height: h } });
  await page.close();
}

// The icon: the mark on pine, full bleed (Play rounds the corners itself).
await shoot(512, 512, `<svg width="512" height="512" viewBox="0 0 100 100"><rect width="100" height="100" fill="${pine}"/>${glyph}</svg>`, "icon-512.png");

// The feature graphic: the mark and the name, the promise, and the phones.
await shoot(1024, 500, `
  ${green(74, 44, "60% 90%")}${scene("feature")}
  <div style="position:absolute;left:60px;top:118px;width:480px">
    <div style="display:flex;align-items:center;gap:16px">
      <svg width="60" height="60" viewBox="0 0 100 100"><rect width="100" height="100" rx="26" fill="#0a2f24"/>${glyph}</svg>
      <div style="height:38px">${wordmark.replace("<svg", '<svg height="38" width="151"')}</div>
    </div>
    <div style="font:500 47px/1.12 Geologica;color:#fff;margin-top:34px;letter-spacing:-.035em">Let Taskiem run<br>the busy work</div>
    <div style="font:400 21px/1.45 Inter;color:#c4d6cc;margin-top:18px">Orders, stock, money and pay day.</div>
  </div>`, "feature-1024x500.png");

for (const [i, { title, sub, ground, over = "" }] of phones.entries()) {
  await shoot(1080, 1920, `${ground}${scene(i + 1)}${over}<div class="words"><h1>${title}</h1><p>${sub}</p></div>`, `phone-${i + 1}.png`, true);
}
await browser.close();
