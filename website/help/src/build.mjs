// Builds the help site from docs/help: one page a guide, a home page and a
// search. Everything it writes goes in ../dist, which is not committed.
//   cd website/help/src && npm install && node build.mjs
//
// A guide's picture, and the ones for its tasks, are named in pictures.json
// and kept in ../p (see ../README.md for how they are taken).
import { build } from 'esbuild';
import { marked } from 'marked';
import { readFileSync, writeFileSync, readdirSync, mkdirSync, copyFileSync, existsSync, cpSync, rmSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url)), root = join(here, '../../..'), out = join(here, '../dist');
const read = f => readFileSync(join(here, f), 'utf8');
mkdirSync(join(out, 'p'), { recursive: true });
const esc = s => s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('"', '&quot;');
const slug = s => s.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');

// The areas, in the order they are read: only those whose pages are all written.
const AREAS = [
  ['orders', 'Orders', 'From the first message to the door'],
  ['chat', 'Chat', 'Ask Taskiem, find anything, and do the work without leaving the chat'],
  ['voice', 'Voice', 'Say a sale, a payment or a note, and Taskiem writes it down or asks'],
  ['people', 'People', 'Chat with friends and groups, and choose what others see of you'],
  ['you', 'You', 'Your own side: buy from any business, your wallet, your orders and your account'],
  ['shop', 'Shop', 'Your page, your products and your bookings'],
  ['invoices', 'Invoices', 'Send them, get paid, and follow up'],
  ['money', 'Money', 'What came in, what went out, what is missing'],
  ['paying', 'Paying', 'People, suppliers, airtime and light, checked before the money goes'],
  ['stock', 'Stock', 'What you have, what is low, what to buy'],
  ['linked', 'Linked businesses', 'Suppliers and traders you deal with on Taskiem'],
  ['desk', 'Desk', 'Call each buyer first, send the goods with your riders, and see what you made'],
  ['team', 'Team', 'Your staff, their hours, their tasks and what each may do'],
  ['payroll', 'Payroll', 'Prepare it, check it, approve it with a code, and give each person their payslip'],
  ['schools', 'Schools', 'Students, fees, the gate and report cards, and what each family sees'],
  ['building', 'Building', 'Jobs Taskiem does by itself, forms, tables, your own pages and the services you connect'],
  ['settings', 'Settings', 'Your account, your plan and how your business is set up'],
];

// --public <address>: the site people find, with its list of pages for search engines, and without
// the guides of features that are off (docs/help/public.json). --site: where taskiem.ng is.
const arg = k => { const i = process.argv.indexOf('--' + k); return i < 0 ? '' : process.argv[i + 1] ?? '' };
const PUBLIC = arg('public').replace(/\/$/, ''), SITE = arg('site') || 'https://www.taskiem.ng';
const off = new Set(JSON.parse(readFileSync(join(root, 'docs/help/public.json'), 'utf8')).off);
const pages = [], byId = new Map();
rmSync(out, { recursive: true, force: true }); mkdirSync(join(out, 'p'), { recursive: true });
for (const [area] of AREAS) for (const f of readdirSync(join(root, 'docs/help', area)).filter(f => f.endsWith('.md'))) {
  const [, front, body] = readFileSync(join(root, 'docs/help', area, f), 'utf8').match(/^---\n([\s\S]*?)\n---\n([\s\S]*)$/);
  const get = k => front.match(new RegExp(`^${k}: (.*)$`, 'm'))?.[1] ?? '', list = k => get(k).replace(/^\[|\]$/g, '').split(',').map(x => x.trim()).filter(Boolean);
  const p = { id: get('id'), area, title: get('title'), called: list('also_called'), who: list('for'), can: list('who_can_change'), see: list('who_can_see'), on: list('on'), file: get('id').replace('/', '-') + '.html', s: {} };
  for (const part of body.split(/^## /m).slice(1)) { const i = part.indexOf('\n'); p.s[part.slice(0, i).trim()] = part.slice(i + 1).trim() }
  if (PUBLIC && (off.has(p.id) || off.has(area))) continue;
  pages.push(p); byId.set(p.id, p);
}

// "Title (`area/page`)" becomes a link to the page, or plain words while that page is not written.
const refs = md => md.replace(/(\*\*|["“]?)([^`\n]*?)(["”]?)(\*\*)? ?\(`([a-z]+\/[a-z-]+)`\)/g, (m, _a, _b, _c, _d, id) => {
  const p = byId.get(id), before = m.slice(0, m.lastIndexOf('(`')).trimEnd();
  if (!p) return before;
  for (const t of [`"${p.title}"`, `“${p.title}”`, `**${p.title}**`, p.title]) if (before.endsWith(t)) return before.slice(0, -t.length) + `[${p.title}](${p.file})`;
  return `${before} (see [${p.title}](${p.file}))`;
}).replace(/`([a-z]+\/[a-z-]+)`/g, (m, id) => byId.has(id) ? `[${byId.get(id).title}](${byId.get(id).file})` : m);
// A table of three columns or more: on a phone each row stands alone, each cell under its column's name.
const stack = h => h.replace(/<table>([\s\S]*?)<\/table>/g, (all, t) => { const cols = [...t.matchAll(/<th[^>]*>([\s\S]*?)<\/th>/g)].map(m => m[1].replace(/<[^>]+>/g, '')); if (cols.length < 3) return all; return `<table class="wide">${t.replace(/<tr>([\s\S]*?)<\/tr>/g, (row, c) => { let i = 0; return `<tr>${c.replace(/<td>/g, () => `<td data-l="${cols[i++].replaceAll('"', '&quot;')}">`)}</tr>` })}</table>` });
// Names such as whatsapp_templates_monthly may break after an underscore, so a table's other columns keep their room.
const breaks = h => h.replace(/<code>([a-z0-9_]{12,})<\/code>/g, (all, n) => `<code>${n.replaceAll('_', '_<wbr>')}</code>`);
const md = t => breaks(stack(marked.parse(refs(t)))), inline = t => marked.parseInline(refs(t));
const plus = '<svg viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.700" stroke-linecap="round" aria-hidden="true"><path d="M9 2v14M2 9h14"/></svg>';
const row = (id, head, body, more = '') => `<details id="${id}"${more}><summary><span>${head}</span>${plus}</summary><div class="in">${body}</div></details>`;
const plain = t => t.replace(/\(`[^`]*`\)/g, '').replace(/[*`]/g, '').trim();

const index = []; // [page number, kind, words, anchor]
const SURF = [['web', '**On the web**', 'On the web'], ['phone', '**On the phone**', 'On the phone'], ['chat', '**In chat**', 'In chat']];

/** One task: what is said first, the steps for each surface, what happens next and how to undo it. */
function task(body, pic) {
  const parts = { top: [], web: [], phone: [], chat: [], next: [], undo: [] }; let at = 'top';
  for (const l of body.split('\n')) {
    const s = SURF.find(x => l.trim() === x[1]);
    if (s) { at = s[0]; continue }
    if (l.startsWith('**What happens next:**')) { at = 'next'; parts.next.push(cap(l.slice(23))); continue }
    if (l.startsWith('**To undo it:**')) { at = 'undo'; parts.undo.push(cap(l.slice(15))); continue }
    parts[at].push(l);
  }
  const t = k => parts[k].join('\n').trim(); let h = t('top') ? `<div class="say">${md(t('top'))}</div>` : '';
  for (const [k, , name] of SURF) if (t(k)) h += `<div class="s ${k}"><h4>${name}</h4>${md(t(k))}${k === 'phone' && pic ? `<img src="p/${pic}.webp" alt="" loading="lazy" width="390" height="844">` : ''}</div>`;
  if (t('next')) h += `<div class="then"><h4>What happens next</h4>${md(t('next'))}</div>`;
  if (t('undo')) h += `<div class="then"><h4>To undo it</h4>${md(t('undo'))}</div>`;
  return h;
}
const cap = s => { s = s.trim(); return s.charAt(0).toUpperCase() + s.slice(1) };
/** The ### parts of a section: what comes before the first, then each heading with its words. */
const split = t => { const [first, ...r] = ('\n' + t).split(/\n### /); return [first.trim(), r.map(x => { const i = x.indexOf('\n'); return [x.slice(0, i < 0 ? undefined : i).trim(), i < 0 ? '' : x.slice(i + 1).trim()] })] };
/** A line's name and its words: "**Name:** words", "**Name**: words", or a name of more than one part, "**This** (web) or **That** (phone): words". */
const name = l => l.match(/^- \*\*([^*]+?):?\*\*:? ?(.*)$/)?.[0] && (l.match(/^- \*\*([^*]+):\*\* ?(.*)$/) || (m => m && [m[0], m[1].replaceAll('**', ''), m[2]])(l.match(/^- (\*\*[^*]+\*\*(?:[^*:]|\*\*[^*]+\*\*)*): ?(.*)$/)));
/** A list of "- **Name:** words" as names and words side by side; anything else as it is written. */
function pairs(t) {
  const L = t.split('\n'), items = [], rest = [];
  for (const l of L) { const m = name(l); if (/^- /.test(l) && !m) return md(t); if (m) items.push([m[1], m[2]]); else if (/^\s+\S/.test(l) && items.length) items.at(-1)[1] += '\n' + l.trim(); else rest.push(l) }
  if (items.length < 2) return md(t);
  return `<dl>${items.map(([a, b]) => `<div><dt>${inline(a)}</dt><dd>${b.includes('\n') ? md(cap(b)) : inline(cap(b))}</dd></div>`).join('')}</dl>${md(rest.join('\n').trim())}`;
}
/** What went wrong: each line of a table opens to what it means and what to do. */
function wrong(t, n, p) {
  return blocks(t).map(b => {
    if (!b.startsWith('|')) return md(b);
    const cells = l => l.trim().replace(/^\||\|$/g, '').split(/(?<!\\)\|/).map(x => x.trim().replaceAll('\\|', '|'));
    const [head, , ...rows] = b.split('\n').map(cells);
    return rows.map(r => { const id = `fix-${++n.n}`; index.push([p, 'Fix', plain(r[0]), id]);
      return row(id, inline(r[0]), r.length > 2 ? `<dl>${r.slice(1).map((c, i) => `<div><dt>${inline(head[i + 1])}</dt><dd>${inline(c)}</dd></div>`).join('')}</dl>` : `<p>${inline(r[1] ?? '')}</p>`) }).join('');
  }).join('');
}
const blocks = t => { const o = []; let tab = null; for (const l of t.split('\n')) { const isT = l.startsWith('|'); if (isT !== tab || !o.length) { o.push(l); tab = isT } else o[o.length - 1] += '\n' + l } return o.filter(b => b.trim()) };

const pics = JSON.parse(read('pictures.json')), used = new Set();
const have = f => existsSync(join(here, '../p', f + '.webp'));
const ROLE = { owner: 'owners', admin: 'admins', shift_manager: 'shift managers', cashier: 'cashiers', operator: 'operators', builder: 'builders', auditor: 'auditors', viewer: 'viewers', approver: 'approvers', customer: 'customers', supplier: 'suppliers', rider: 'riders', bursar: 'bursars', exam_officer: 'exam officers', 'exam officer': 'exam officers', head_teacher: 'head teachers', 'head teacher': 'head teachers', gate: 'people at the gate' };
const names = a => { const n = a.map(x => ROLE[x] ?? x.replaceAll('_', ' ')); return n.length > 1 ? n.slice(0, -1).join(', ') + ' and ' + n.at(-1) : n[0] ?? '' };

const guide = read('guide.html'), top = read('top.html'), foot = read('foot.html'), word = readFileSync(join(root, 'docs/brand/relay/wordmark-reversed.svg'), 'utf8');
const fill = (t, o) => t.replace(/\{\{(\w+)\}\}/g, (m, k) => o[k] ?? '');
const shared = { top: '', foot: (PUBLIC ? foot.replace(/A private draft[^.]*\. /, '') : foot).replace('{{site}}', SITE).replace('{{word}}', () => word.slice(word.indexOf('<svg'))) };

pages.forEach((p, n) => {
  const S = p.s, [hero, map = {}] = pics[p.id] ?? [];
  const pic = have(hero) ? hero : ''; if (pic) used.add(pic);
  const forTask = h => { const k = Object.keys(map).find(k => h.toLowerCase().includes(k.toLowerCase())), f = k && map[k]; if (!f || !have(f)) return ''; used.add(f); return f };
  index.push([n, 'Guide', p.title, '', p.called.join(' ')]);
  const what = S['What it is'].split(/\n\n+/), lead = what[0].startsWith('-') || what[0].startsWith('|') ? '' : what.shift();
  const [howTop, tasks] = split(S['How to']);
  const how = tasks.map(([h, b]) => { const id = slug(h), f = forTask(h); index.push([n, 'How to', plain(h), id]); return row(id, inline(h), task(b, f), f ? ` data-pic="${f}"` : '') }).join('');
  const [setTop, sets] = split(S['Every setting']);
  const settings = sets.map(([h, b]) => { const id = 'set-' + slug(h); index.push([n, 'Setting', plain(h), id]); return row(id, inline(h), pairs(b)) }).join('');
  const c = { n: 0 }, [wTop, ws] = split(S['If something goes wrong']);
  const wrongs = (wTop ? wrong(wTop, c, n) : '') + ws.map(([h, b]) => b.includes('\n|') || b.startsWith('|') ? `<h3>${inline(h)}</h3>${wrong(b, c, n)}` : (index.push([n, 'Fix', plain(h), `fix-${++c.n}`]), row(`fix-${c.n}`, inline(h), md(b)))).join('');
  let q = 0; const ask = S['Questions people ask'].split(/\n\n+/).reduce((o, b) => { const m = b.match(/^\*\*(.+?)\*\*\s*([\s\S]*)$/); if (m) o.push([m[1], m[2]]); else if (o.length) o.at(-1)[1] += '\n\n' + b; return o }, []).map(([a, b]) => { const id = `q-${++q}`; index.push([n, 'Question', plain(a), id]); return row(id, inline(a), md(b)) }).join('');
  const related = S['Related'].split('\n').map(l => l.match(/^- (.+?) \(`([^`]+)`\):? ?(.*)$/)).filter(m => m && byId.has(m[2])).map(m => `<li><a href="${byId.get(m[2]).file}"><b>${byId.get(m[2]).title}</b><span>${inline(cap(m[3]))}</span></a></li>`).join('');
  const sec = (id, h, body, cls = '') => body ? `<section class="part ${cls}" id="${id}"><h2>${h}</h2><div class="prose">${body}</div></section>` : '';
  const count = (k, one, many, id) => k ? `<li><a href="#${id}">${k} ${k > 1 ? many : one}</a></li>` : '';
  const surf = p.on.filter(x => ['web', 'phone', 'chat'].includes(x));
  const where = pairs(S['Where to find it']), roles = p.can.length ? p.can : p.see;
  writeFileSync(join(out, p.file), fill(guide, {
    ...shared, top, title: p.title, area: AREAS.find(a => a[0] === p.area)[1], areaId: p.area, on: surf.join(' '), desc: esc(plain(lead)),
    lead: inline(lead.replace(/\n/g, ' ')), more: what.length ? md(what.join('\n\n')) : '',
    who: p.who.every(w => w === 'customer') ? 'For <b>customers</b>' : `For <b>${names(roles)}</b>${p.who.includes('customer') ? '. Customers have their own steps here too.' : p.who.includes('family') && p.can.length ? '. Families have their own steps here too.' : ''}`,
    counts: count(tasks.length, 'thing to do', 'things to do', 'how') + count(sets.length, 'setting', 'settings', 'settings') + count(c.n, 'fix', 'fixes', 'wrong') + count(q, 'question', 'questions', 'questions'),
    seg: surf.length > 1 ? `<div class="seg" role="radiogroup" aria-label="Show the steps for">${surf.map(s => `<label><input type="radio" name="on" value="${s}"><span>${{ web: 'Web', phone: 'Phone', chat: 'Chat' }[s]}</span></label>`).join('')}</div>` : `<p class="only">${{ web: 'On the web only', phone: 'In the phone app only', chat: 'In chat only' }[surf[0]] ?? ''}</p>`,
    how: (howTop ? `<div class="say">${md(howTop)}</div>` : '') + how,
    settings: sec('settings', 'Every setting', sets.length ? (setTop ? md(setTop) : '') + settings : ''),
    wrong: sec('wrong', 'If something goes wrong', wrongs), ask: sec('questions', 'Questions people ask', ask),
    where: sec('where', 'Where to find it', where), when: sec('when', 'When to use it', md(S['When to use it']), 'list'), words: sec('words', 'Words you will see', pairs(S['Words you will see'])),
    access: sec('who', 'Who can use it', md(S['Who can use it'])), sends: sec('messages', 'Messages it sends', md(S['Messages it sends']), 'list'), not: sec('limits', 'What it does not do', md(S['What it does not do']) + (sets.length ? '' : `<h3>Settings</h3>${md(setTop)}`), 'list'),
    related: related ? `<section class="next" id="related"><h2>Read next</h2><ul>${related}</ul></section>` : '',
    pic, picTag: pic ? `<img src="p/${pic}.webp" alt="The Taskiem app: ${esc(p.title)}" width="390" height="844">` : '',
  }));
});

const homePics = ['s0', 'chats', 'shop', 'invoices', 'money', 'pay', 'ask', 'voice', 'people', 'you', 'stock', 'linked', 'wallet', 'desk', 'team', 'payroll', 'schools', 'building', 'settings'];
const list = AREAS.map(([a, name, line], i) => { const mine = pages.filter(p => p.area === a); return `<details name="g" id="${a}"${i ? '' : ' open'}><summary><span>${name}<small>${line}</small></span><em>${mine.length}</em></summary><ul class="cols">${mine.map(p => `<li><a href="${p.file}">${p.title}</a></li>`).join('')}</ul></details>` }).join('');
writeFileSync(join(out, 'index.html'), fill(read('home.html'), { ...shared, top, list, count: String(pages.length) }));
writeFileSync(join(out, '404.html'), fill(read('404.html'), { ...shared, top }));
if (PUBLIC) {
  const at = f => `${PUBLIC}/${f.replace(/(index)?\.html$/, '')}`;
  for (const f of ['index.html', ...pages.map(p => p.file)]) {
    const h = readFileSync(join(out, f), 'utf8').replace(/\n<meta name="claude:search"[^>]*>/, ''), title = h.match(/<title>(.*?)<\/title>/)[1], desc = h.match(/<meta name="description" content="([^"]*)"/)?.[1] ?? '';
    writeFileSync(join(out, f), h.replace('<link rel="preconnect"', () => `<link rel="canonical" href="${at(f)}"><meta property="og:title" content="${title}"><meta property="og:description" content="${desc}"><meta property="og:image" content="${PUBLIC}/share.png"><meta property="og:url" content="${at(f)}"><meta name="twitter:card" content="summary_large_image">\n<link rel="preconnect"`));
  }
  writeFileSync(join(out, 'sitemap.xml'), `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${['index.html', ...pages.map(p => p.file)].map(f => `<url><loc>${at(f)}</loc></url>`).join('\n')}\n</urlset>\n`);
  writeFileSync(join(out, 'robots.txt'), `User-agent: *\nAllow: /\nSitemap: ${PUBLIC}/sitemap.xml\n`);
  copyFileSync(join(here, '../share.png'), join(out, 'share.png'));
}
writeFileSync(join(out, 'style.css'), read('style.css'));
writeFileSync(join(out, 'app.js'), read('app.js'));
writeFileSync(join(out, 'search.js'), 'window.HELP=' + JSON.stringify({ pages: pages.map(p => [p.title, p.file, AREAS.find(a => a[0] === p.area)[1]]), rows: index }) + ';\n');
await build({ entryPoints: [join(here, '../../help-sample/src/stage.js')], bundle: true, minify: true, format: 'iife', globalName: 'TK', outfile: join(out, 'stage.js'), nodePaths: [join(here, 'node_modules')], logLevel: 'error' });
for (const f of new Set([...used, ...homePics.map(x => 'home-' + x)])) if (have(f)) copyFileSync(join(here, '../p', f + '.webp'), join(out, 'p', f + '.webp')); else console.log('no picture', f);
console.log(`${pages.length} guides, ${index.length} things to find, ${used.size} pictures`);
// --packed: the private site takes 512 files at most, so there each guide carries its own pictures (dist-packed/).
if (process.argv.includes('--packed')) {
  const to = join(out, '../dist-packed'); rmSync(to, { recursive: true, force: true }); cpSync(out, to, { recursive: true });
  for (const p of pages) {
    const f = join(to, p.file), h = readFileSync(f, 'utf8'), own = [...new Set([...h.matchAll(/(?:src="p\/|data-pic=")([\w-]+)(?:\.webp)?"/g)].map(m => m[1]))];
    if (!own.length) continue;
    const data = Object.fromEntries(own.map(k => [k, 'data:image/webp;base64,' + readFileSync(join(out, 'p', k + '.webp'), 'base64')]));
    const tag = '<script src="app.js"'; if (!h.includes(tag)) throw new Error(p.file + ': no app.js');
    writeFileSync(f, h.replace(/ src="p\/([\w-]+)\.webp"/g, ' data-p="$1"').replace(tag, () => `<script>PIC=${JSON.stringify(data)};for(const i of document.querySelectorAll('[data-p]'))i.src=PIC[i.dataset.p]</script>\n${tag}`));
  }
  for (const f of readdirSync(join(to, 'p'))) if (!f.startsWith('home-')) rmSync(join(to, 'p', f));
  console.log(`packed: ${readdirSync(to, { recursive: true, withFileTypes: true }).filter(d => d.isFile()).length} files`);
}
const lost = Object.entries(pics).flatMap(([id, [h, m = {}]]) => [h, ...Object.values(m)].filter(f => !have(f)).map(f => `${id}: ${f}`)); if (lost.length) console.log('pictures not taken yet:', lost.length);
