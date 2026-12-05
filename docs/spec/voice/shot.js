const { chromium } = require('playwright');
(async () => {
  const dir = process.argv[2];
  const b = await chromium.launch();
  for (const m of ['light', 'dark']) for (const p of ['1', '2', '3']) {
    const pg = await b.newPage({ viewport: { width: 800, height: 900 }, deviceScaleFactor: 1 });
    await pg.goto('file://' + dir + '/' + m + p + '.html');
    await pg.waitForTimeout(300);
    await pg.screenshot({ path: dir + '/voice-' + p + '-' + m + '.png', fullPage: true });
    await pg.close();
  }
  await b.close();
})();
