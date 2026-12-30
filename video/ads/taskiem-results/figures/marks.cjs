// The invented school's crest and the head's signature, for the report card:
//   node marks.cjs <out>
const { chromium } = require('playwright'), fs = require('fs'), path = require('path');
const font = fs.readFileSync(path.join(__dirname, '../../taskiem-story/node_modules/@fontsource/caveat/files/caveat-latin-600-normal.woff2')).toString('base64');
const crest = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 440" width="800" height="880">
<path d="M200 14 376 62v150c0 112-74 180-176 214C98 392 24 324 24 212V62Z" fill="#1f4e8c"/>
<path d="M200 38 354 80v132c0 96-62 156-154 188C108 368 46 308 46 212V80Z" fill="none" stroke="#e9b949" stroke-width="7"/>
<path d="M46 250q77-74 154-26 77-48 154 26-10 92-154 150Q56 342 46 250Z" fill="#e9b949" opacity=".95"/>
<g stroke="#e9b949" stroke-width="10" stroke-linecap="round"><path d="M200 84v26M142 100l12 22M258 100l-12 22M100 142l22 12M300 142l-22 12"/></g>
<circle cx="200" cy="164" r="36" fill="#e9b949"/>
<path d="M200 268c-26-20-60-24-92-18v78c32-6 66-2 92 18 26-20 60-24 92-18v-78c-32-6-66-2-92 18Z" fill="#fff" stroke="#1f4e8c" stroke-width="7" stroke-linejoin="round"/><path d="M200 268v78" stroke="#1f4e8c" stroke-width="7"/></svg>`;
const sign = `<style>@font-face{font-family:C;src:url(data:font/woff2;base64,${font})}</style><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 190" width="1200" height="380">
<text x="30" y="118" font-family="C" font-size="118" fill="#1a2a5e" transform="rotate(-5 200 110)">F. Fashola</text><path d="M60 158c150-24 300-34 470-40-60 12-110 20-150 34" fill="none" stroke="#1a2a5e" stroke-width="4" stroke-linecap="round"/></svg>`;
(async () => {
  const b = await chromium.launch(), p = await b.newPage({ viewport: { width: 1300, height: 900 } });
  for (const [n, s] of [['logo', crest], ['signature', sign]]) {
    await p.setContent(`<body style="margin:0;background:transparent">${s}`); await p.evaluate(() => document.fonts.ready);
    await p.locator('svg').screenshot({ path: path.join(process.argv[2], n + '.png'), omitBackground: true });
  }
  await b.close();
})();
