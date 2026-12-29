// Google Play listing images for the Taskiem app: the 3D pictures
// (scenes.py, Blender) with their words put on by Chromium.
//
//   cd mobile && STORE_DIR=/tmp/shots flutter test test/today_tab_test.dart \
//     test/voice_test.dart test/orders_tab_test.dart test/shop_test.dart \
//     test/money_page_test.dart test/owing_test.dart test/stock_page_test.dart \
//     test/school_test.dart
//   python3 -m venv /tmp/bl && /tmp/bl/bin/pip install bpy==5.2.6 pillow
//   /tmp/bl/bin/python docs/store/google-play/scenes.py /tmp/shots /tmp/scenes
//   node docs/store/google-play/make.mjs /tmp/scenes
//
// Writes icon-512.png, feature-1024x500.png and phone-N.png (1080 x 1920)
// beside this file. The screens are the app's own, from its screenshot
// tests (mobile/test/looks.dart, STORE_DIR) at three pixels to a point.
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
const font = (f) => `data:font/ttf;base64,${readFileSync(join(root, "mobile/assets/fonts", f)).toString("base64")}`;
const faces = `
  @font-face { font-family: DM; src: url(${font("DMSans-latin.ttf")}); font-weight: 100 1000; }
  * { margin: 0; box-sizing: border-box; }
  body { background: ${pine}; overflow: hidden; }`;
const glyph = `<path d="M27 40H61" stroke="${lime}" stroke-width="11" stroke-linecap="round"/><path d="M42 22V58Q42 74 58 74H64" stroke="${lime}" stroke-width="11" stroke-linecap="round" fill="none"/><circle cx="78" cy="74" r="7" fill="#ffffff"/>`;
const wordmark = readFileSync(join(root, "docs/brand/relay/wordmark-reversed.svg"), "utf8");
const img = (n) => `data:image/png;base64,${readFileSync(join(scenes, `${n}.png`)).toString("base64")}`;

// The order a person scrolls through them. Dark: white words on pine.
const phones = [
  { dark: true, title: "Run your business<br>from your phone", sub: "Money, orders and what needs you, every day." },
  { title: "Just ask Taskiem,<br>out loud", sub: "It listens, looks it up and answers." },
  { title: "Every order<br>in one place", sub: "From the first tap to the customer’s hands." },
  { title: "A shop of<br>your own", sub: "Customers choose, order and pay on their phone." },
  { dark: true, title: "Know where<br>your money is", sub: "What came in, what went out, what needs a look." },
  { title: "See who<br>owes you", sub: "Who is late, by how much. Remind them together." },
  { title: "Stock that<br>keeps count", sub: "Every sale counted, low items flagged early." },
  { title: "School fees,<br>collected", sub: "Who has paid, who has not, and how late." },
];

const browser = await chromium.launch();
const page = await browser.newPage();
async function shoot(w, h, html, name) {
  await page.setViewportSize({ width: w, height: h });
  await page.setContent(`<!doctype html><html><head><style>${faces}</style></head><body>${html}</body></html>`);
  await page.evaluate(() => globalThis.document.fonts.ready);
  await page.screenshot({ path: join(out, name), clip: { x: 0, y: 0, width: w, height: h } });
}

// The icon: the mark on pine, full bleed (Play rounds the corners itself).
await shoot(512, 512, `<svg width="512" height="512" viewBox="0 0 100 100"><rect width="100" height="100" fill="${pine}"/>${glyph}</svg>`, "icon-512.png");

// The feature graphic: the mark and the name, the promise, and the phones.
await shoot(1024, 500, `
  <img src="${img("feature")}" style="position:absolute;inset:0;width:1024px;height:500px">
  <div style="position:absolute;left:64px;top:104px;width:480px">
    <div style="display:flex;align-items:center;gap:18px">
      <svg width="68" height="68" viewBox="0 0 100 100"><rect width="100" height="100" rx="26" fill="#0a2f24"/>${glyph}</svg>
      <div style="height:44px">${wordmark.replace("<svg", '<svg height="44" width="175"')}</div>
    </div>
    <div style="font:700 56px/1.05 DM;color:#fff;margin-top:34px;letter-spacing:-1.8px">Run your business<br>from the <span style="color:${lime}">chat</span>.</div>
    <div style="font:450 23px/1.4 DM;color:rgba(255,255,255,.8);margin-top:18px">Orders, money, stock and staff.</div>
  </div>`, "feature-1024x500.png");

for (const [i, { dark, title, sub }] of phones.entries()) {
  await shoot(1080, 1920, `
    <img src="${img(i + 1)}" style="position:absolute;inset:0;width:1080px;height:1920px">
    <div style="position:absolute;left:60px;right:60px;top:104px;text-align:center;color:${dark ? "#fff" : "#0A2A20"}">
      <div style="font:750 104px/1.02 DM;letter-spacing:-4px">${title}</div>
      <div style="font:500 37px/1.35 DM;opacity:.82;margin-top:26px;letter-spacing:-.3px">${sub}</div>
    </div>`, `phone-${i + 1}.png`);
}
await browser.close();
