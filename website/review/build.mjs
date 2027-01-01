// Puts the new website and the help site together for reviewers (README.md):
//   node website/review/build.mjs   -> website/review/dist/website, website/review/dist/help (not committed)
// Each is the site as built, its links to the other pointing at the other's review site,
// with the lock (middleware.js) beside it. The two sites' own packages come first:
//   (cd website/help/src && npm ci) && (cd website/experiment-3/v7/src && npm ci)
import { execFileSync } from 'node:child_process';
import { cpSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url)), web = join(here, '..'), dist = join(here, 'dist');
const WEBSITE = 'https://taskiem-website-review.vercel.app', HELP = 'https://taskiem-help-review.vercel.app';
const run = (...a) => execFileSync('node', a, { stdio: 'inherit' });

run(join(web, 'experiment-3/v7/src/build.mjs'));
run(join(web, 'help/src/build.mjs'), '--site', WEBSITE);
rmSync(dist, { recursive: true, force: true });
for (const [name, from] of [['website', join(web, 'experiment-3/v7')], ['help', join(web, 'help/dist')]]) {
  const to = join(dist, name);
  mkdirSync(to, { recursive: true });
  cpSync(from, to, { recursive: true, filter: f => f !== join(from, 'src') });
  for (const f of readdirSync(to).filter(f => f.endsWith('.html'))) {
    const h = readFileSync(join(to, f), 'utf8');
    writeFileSync(join(to, f), h.replaceAll('https://help.taskiem.ng', HELP).replace(/\n<meta name="claude:search"[^>]*>/, ''));
  }
  cpSync(join(here, 'middleware.js'), join(to, 'middleware.js'));
  cpSync(join(here, 'vercel.json'), join(to, 'vercel.json'));
  writeFileSync(join(to, 'package.json'), '{"private":true,"type":"module"}\n');
  writeFileSync(join(to, 'robots.txt'), 'User-agent: *\nDisallow: /\n');
}
