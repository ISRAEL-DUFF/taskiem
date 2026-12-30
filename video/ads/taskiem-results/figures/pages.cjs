// The family's page and the card's check, whole, three pixels to a point:
//   node pages.cjs <fig>
const { chromium } = require('playwright'), fs = require('fs'), path = require('path');
const out = process.argv[2], at = 'http://127.0.0.1:8977';
(async () => {
  const b = await chromium.launch({ args: ['--proxy-server=direct://'] }), c = await b.newContext({ viewport: { width: 390, height: 773 }, deviceScaleFactor: 3, isMobile: true, colorScheme: 'light', locale: 'en-NG', timezoneId: 'Africa/Lagos' });
  const p = await c.newPage();
  for (const [n, u] of [['family', '/s/FAMILYfamilyFAMILYfamily01234567'], ['check', '/rc/K7M4Q2XP']]) {
    for (let i = 0; ; i++) { try { await p.goto(at + u); break; } catch (e) { if (i > 160) throw e; await new Promise((r) => setTimeout(r, 250)); } }
    await p.evaluate(() => document.fonts.ready); await p.waitForTimeout(300);
    await p.screenshot({ path: path.join(out, n + '.png') });
    await p.screenshot({ path: path.join(out, n + '-all.png'), fullPage: true });
    console.log(n, await p.evaluate(() => document.body.innerText.slice(0, 700)));
  }
  await b.close(); fs.writeFileSync(path.join(out, 'pages.done'), '');
})();
