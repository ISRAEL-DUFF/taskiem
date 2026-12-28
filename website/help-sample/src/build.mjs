// Builds the help site's sample: ../index.html and ../stage.js.
//   cd website/help-sample/src && npm install && node build.mjs
import { build } from 'esbuild';
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url)), read = f => readFileSync(join(here, f), 'utf8');
const word = read('../../../docs/brand/relay/wordmark-reversed.svg');
writeFileSync(join(here, '../index.html'), read('page.html').replaceAll('WORDMARK', () => word.slice(word.indexOf('<svg'))).replaceAll('GUIDES;', () => read('guides.json') + ';'));
await build({ entryPoints: [join(here, 'stage.js')], bundle: true, minify: true, format: 'iife', globalName: 'TK', outfile: join(here, '../stage.js') });
