// Builds version 7: ../index.html from page.html, and ../stage.js from stage.js.
//   cd website/experiment-3/v7/src && npm install && node build.mjs
import { build } from 'esbuild';
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url)), brand = join(here, '../../../../docs/brand/relay');
let page = readFileSync(join(here, 'page.html'), 'utf8');
for (const [k, f] of [['WORDREV', 'wordmark-reversed.svg'], ['WORD', 'wordmark.svg']]) page = page.replaceAll(`{{${k}}}`, readFileSync(join(brand, f), 'utf8').trim());
writeFileSync(join(here, '../index.html'), page);
await build({ entryPoints: [join(here, 'stage.js')], bundle: true, minify: true, format: 'iife', globalName: 'TK', outfile: join(here, '../stage.js') });
