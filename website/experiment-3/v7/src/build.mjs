// Builds version 7: ../index.html from page.html and home.css, ../schools.html from
// schools.html and schools.css (over home.css), ../security.html the same way from
// security.html and security.css, ../pricing.html from pricing.html
// and pricing.css, ../about.html and
// ../contact.html the same way, and ../stage.js from stage.js. Every page takes base.css,
// common.js, top.html and foot.html, and the home, Schools and Security pages parts.js, so they stay the same.
//   cd website/experiment-3/v7/src && npm install && node build.mjs
import { build } from 'esbuild';
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url)), brand = join(here, '../../../../docs/brand/relay');
const read = f => readFileSync(join(here, f), 'utf8');
const APP = 'https://app.taskiem.ng', START = `${APP}/signup?start=business`; // as website/site/build.mjs
const word = f => readFileSync(join(brand, f), 'utf8').trim();
for (const [from, to, css, home] of [['page.html', 'index.html', ['home.css'], ''], ['schools.html', 'schools.html', ['home.css', 'schools.css'], 'index.html'], ['security.html', 'security.html', ['home.css', 'security.css'], 'index.html'], ['about.html', 'about.html', ['about.css'], 'index.html'], ['contact.html', 'contact.html', ['contact.css'], 'index.html'], ['pricing.html', 'pricing.html', ['pricing.css'], 'index.html'], ['404.html', '404.html', [], 'index.html']]) {
  const put = { TOP: read('top.html'), FOOT: read('foot.html'), BASE: read('base.css'), CSS: css.map(read).join(''), COMMON: read('common.js'), PARTS: read('parts.js'), HOME: home, WORDREV: word('wordmark-reversed.svg'), WORD: word('wordmark.svg') };
  let page = read(from);
  for (const [k, v] of Object.entries(put)) page = page.replaceAll(`{{${k}}}`, () => v);
  page = page.replaceAll('href="#start"', `href="${START}"`).replaceAll("'#start'", `'${START}'`).replaceAll('{{APP}}', APP);
  writeFileSync(join(here, '..', to), page);
}
await build({ entryPoints: [join(here, 'stage.js')], bundle: true, minify: true, format: 'iife', globalName: 'TK', outfile: join(here, '../stage.js') });
