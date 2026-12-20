// node shot.cjs DIR [parts]: each DIR/<mode><part>.html to a picture, light
// and dark; parts 1-3 are V1's (v1-N), 4-6 the listening buddy's (b-N),
// 7-8 V2's (v2-N), 9-11 V4's (v4-N), 12-13 V5's (v5-N), 14-15 V6's (v6-N), 16-17 V7's (v7-N).
const { chromium } = require('playwright');
(async () => {
  const dir = process.argv[2];
  const parts = (process.argv[3] || '123456').split(',').length > 1 ? process.argv[3].split(',') : (process.argv[3] || '123456').split('');
  const b = await chromium.launch();
  for (const m of ['light', 'dark']) for (const p of parts) {
    const pg = await b.newPage({ viewport: { width: 800, height: 900 }, deviceScaleFactor: 1 });
    await pg.goto('file://' + dir + '/' + m + p + '.html');
    await pg.waitForTimeout(300);
    const name = +p <= 3 ? 'v1-' + p : +p <= 6 ? 'b-' + (p - 3) : +p <= 8 ? 'v2-' + (p - 6) : +p <= 11 ? 'v4-' + (p - 8) : +p <= 13 ? 'v5-' + (p - 11) : +p <= 15 ? 'v6-' + (p - 13) : 'v7-' + (p - 15);
    await pg.screenshot({ path: dir + '/' + name + '-' + m + '.png', fullPage: true });
    await pg.close();
  }
  await b.close();
})();
