// node shot.cjs DIR: every DIR/*.html (mock.py) to a picture beside it.
/* global document -- the evaluate below runs in the page */
const { chromium } = require('playwright');
const fs = require('fs');
(async () => {
  const dir = process.argv[2];
  const b = await chromium.launch();
  for (const f of fs.readdirSync(dir).filter((x) => x.endsWith('.html'))) {
    const pg = await b.newPage({ viewport: { width: 1800, height: 900 }, deviceScaleFactor: +(process.argv[3] || 1) });
    await pg.goto('file://' + dir + '/' + f);
    await pg.evaluate(() => document.fonts.ready);
    await pg.locator('#b').screenshot({ path: dir + '/' + f.replace('.html', '.png') });
    await pg.close();
  }
  await b.close();
})();
