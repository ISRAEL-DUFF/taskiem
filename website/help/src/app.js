const $ = (s, e = document) => e.querySelector(s), $$ = (s, e = document) => [...e.querySelectorAll(s)], root = document.documentElement;
const still = matchMedia('(prefers-reduced-motion:reduce)').matches, narrow = () => innerWidth <= 900;
const store = { get: k => { try { return localStorage.getItem(k) } catch { } }, set: (k, v) => { try { localStorage.setItem(k, v) } catch { } } };

// ---- search: every guide, task, setting, fix and question
let D, asked; const load = () => asked ??= new Promise(ok => { const s = document.createElement('script'); s.src = 'search.js'; s.onload = () => { D = HELP.rows.map(r => [r[0], r[1], r[2], r[3], r[4] ?? '', words(r[2]), words(r[4] ?? ''), words(HELP.pages[r[0]][0])]); ok() }; document.head.append(s) });
const SKIP = new Set('a an the to do i my in on of is it for and or how what can you me be this that with does are if when your from at by am will'.split(' '));
const stem = w => w.replace(/(ings?|ed|es|s)$/, '') || w, words = t => t.toLowerCase().replace(/[’']/g, '').split(/[^a-z0-9₦]+/).filter(w => w && !SKIP.has(w)).map(stem);
const esc = s => s.replace(/[&<]/g, c => c === '&' ? '&amp;' : '&lt;');
function search(q) {
  const W = words(q); if (!W.length) return null;
  const hit = (list, w) => list.includes(w) ? 1 : w.length > 2 && list.some(x => x.startsWith(w)) ? .7 : 0;
  const df = W.map(w => 1 / Math.log(3 + D.filter(r => hit(r[5], w)).length));
  return D.map(r => { let s = 0; W.forEach((w, i) => s += df[i] * Math.max(hit(r[5], w) * 3, hit(r[6], w) * 2, hit(r[7], w) * 1)); const own = W.filter(w => hit(r[5], w) || hit(r[6], w)).length; return [own ? s * (own / W.length) * ({ Guide: 1.25, 'How to': 1.2, Question: 1, Setting: .95, Fix: .85 })[r[1]] / (1 + r[5].length * .025) : 0, r] }).filter(x => x[0] > 0).sort((a, b) => b[0] - a[0]).slice(0, 9).map(x => x[1]);
}
function wire(input, box, form) {
  let at = 0;
  const show = async () => { await load(); const r = search(input.value); box.hidden = !r; if (!r) return box.innerHTML = '';
    at = 0; box.innerHTML = r.length ? r.map((x, i) => `<a href="${HELP.pages[x[0]][1]}${x[3] ? '#' + x[3] : ''}"${i ? '' : ' class="on"'}><b>${esc(x[2])}</b><small>${x[1] === 'Guide' ? HELP.pages[x[0]][2] : `${x[1]} · ${esc(HELP.pages[x[0]][0])}`}</small></a>`).join('') : '<p>Nothing found. Try one word, like “refund”.</p>' };
  input.addEventListener('focus', load); input.addEventListener('input', show);
  input.addEventListener('keydown', e => { const L = $$('a', box); if (!L.length) return; if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); L[at].classList.remove('on'); at = (at + (e.key === 'ArrowDown' ? 1 : L.length - 1)) % L.length; L[at].classList.add('on'); L[at].scrollIntoView({ block: 'nearest' }) } });
  form.addEventListener('submit', async e => { if (!input.value && form.method === 'dialog') return; e.preventDefault(); if (e.submitter && form.method === 'dialog') return $('#finder').close(); await show(); $$('a', box)[at]?.click() });
  return show;
}
const finder = $('#finder'); wire($('#fq'), $('#fhits'), $('form', finder));
const openFinder = () => { finder.showModal(); $('#fq').select() };
$$('[data-find]').forEach(b => b.onclick = openFinder);
finder.addEventListener('click', e => { if (e.target === finder || e.target.closest('.hits a')) finder.close() });
addEventListener('keydown', e => { if (e.key === '/' && !finder.open && !/INPUT|TEXTAREA/.test(document.activeElement.tagName)) { e.preventDefault(); $('#q') && scrollY < innerHeight / 2 ? $('#q').focus() : openFinder() } });

// ---- opening the part an address names
const reveal = () => { const e = location.hash && document.getElementById(decodeURIComponent(location.hash.slice(1))); if (!e) return; if (e.tagName === 'DETAILS') e.open = true; requestAnimationFrame(() => e.scrollIntoView({ block: 'start' })) };
addEventListener('hashchange', reveal);

// ---- a guide
if (document.body.classList.contains('guide')) {
  const on = document.body.dataset.on.split(' '), kept = store.get('help-on');
  const pick = k => { document.body.dataset.show = k; $$('.seg input').forEach(i => i.checked = i.value === k) };
  pick(on.includes(kept) ? kept : on.includes('phone') && narrow() ? 'phone' : on[0]);
  $$('.seg input').forEach(i => i.onchange = () => { const mark = $$('details[open]').find(d => d.getBoundingClientRect().bottom > 120), y = mark?.getBoundingClientRect().top; pick(i.value); store.set('help-on', i.value); if (mark) scrollBy({ top: mark.getBoundingClientRect().top - y, behavior: 'instant' }) });
  // the phone beside the words turns to the screen of what is being read
  const scr = $('#scr'); let cur = $('.open').dataset.pic;
  const turn = f => { if (!f || f === cur || !scr.firstElementChild) return; cur = f; const im = new Image; im.src = window.PIC?.[f] ?? `p/${f}.webp`; im.alt = ''; im.width = 390; im.height = 844; im.decode().catch(() => { }).then(() => { if (cur !== f) return; const old = [...scr.children]; scr.append(im); if (still) return old.forEach(o => o.remove()); const o = { duration: 620, easing: 'cubic-bezier(.22,.8,.2,1)', fill: 'both' }; old.at(-1).animate([{ transform: 'none' }, { transform: 'translateX(-26%)', filter: 'brightness(.82)' }], o); im.animate([{ transform: 'translateX(100%)' }, { transform: 'none' }], o).finished.then(() => old.forEach(x => x.remove())) }) };
  const look = () => { if (narrow()) return; let b = $('.open'); for (const e of $$('details[data-pic][open]')) if (e.getBoundingClientRect().top < innerHeight * .6 && e.getBoundingClientRect().bottom > 90) b = e; turn(b.dataset.pic) };
  $$('details').forEach(d => d.addEventListener('toggle', look)); addEventListener('scroll', look, { passive: true });
  reveal(); look();
}

// ---- the home page
if (document.body.classList.contains('home')) {
  const C = [
    ['s0', 'take an order?', 'Every order, from first message to the door', 'Take one yourself, accept the ones that come in, and move each along until it is delivered.', [['orders-new-order', 'New order'], ['orders-accepting-and-declining', 'Accepting and declining'], ['orders-moving-an-order-on', 'Moving an order on'], ['orders-cancelling-and-refunds', 'Cancelling and refunds']]],
    ['chats', 'answer my customers?', 'One list for every customer’s chat', 'WhatsApp, Telegram and your page’s chat in one place. Turn what they write into an order.', [['orders-chatting-with-customers', 'Chatting with customers'], ['orders-taking-an-order-in-a-chat', 'Taking an order in a chat'], ['orders-quotes-and-questions', 'Quotes and questions'], ['orders-customer-chats', 'Your chat link']]],
    ['shop', 'sell on my own page?', 'Your shop, open all day', 'Put up your page, add what you sell, and take orders and bookings while you do other work.', [['shop-set-up-your-shop', 'Set up your shop'], ['shop-products', 'Products'], ['shop-bookings', 'Bookings'], ['shop-what-customers-see', 'What customers see']]],
    ['invoices', 'get paid on time?', 'Who owes you, and how to ask nicely', 'Send an invoice, see who has paid, and remind the ones who have not.', [['invoices-send-an-invoice', 'Sending an invoice'], ['invoices-who-owes-you', 'Who owes you'], ['invoices-they-say-they-paid', 'When they say they paid'], ['invoices-match-money-to-invoices', 'Match money to invoices']]],
    ['money', 'see what came in?', 'What came in, and what went out', 'Today’s money, what is still on its way, and anything that does not add up.', [['money-money', 'Money'], ['money-expenses', 'Cash and expenses'], ['money-leaks', 'Leaks'], ['money-your-accountant', 'Your accountant']]],
    ['pay', 'pay my supplier?', 'Checked with the bank before it goes', 'Pay one person or a whole list, buy airtime and light, and settle your suppliers’ bills.', [['paying-pay-someone', 'Pay someone'], ['paying-pay-several-people', 'Pay several people'], ['paying-supplier-bills', 'Bills from suppliers'], ['paying-saved-things', 'Accounts you saved']]],
    ['ask', 'just ask Taskiem?', 'Type it, and Taskiem does it', 'Record a sale, see who owes you or find an old invoice, in your own words or from a menu.', [['chat-talking-to-taskiem', 'Talking to Taskiem'], ['chat-words-that-work', 'Words that work'], ['chat-cards-that-need-you', 'Cards that need you'], ['chat-search', 'Search']]],
    ['voice', 'just say it?', 'Say it, and it is written down', 'Tell Taskiem what you sold, who paid and what to remember. It records what it can and asks when it is not sure.', [['voice-talk-to-taskiem', 'Talk to Taskiem'], ['voice-what-you-can-say', 'What you can say'], ['voice-voice-notes', 'Keep notes by voice'], ['voice-pay-by-voice', 'Pay by voice']]],
    ['people', 'chat with my friends?', 'Friends and groups, without giving out your number', 'Share your link, chat with one person or a group, and choose who can find you, write to you or see your photo.', [['people-start-a-chat', 'Start a chat'], ['people-your-link', 'Your link and QR code'], ['people-make-or-join-a-group', 'Make or join a group'], ['people-privacy-with-people', 'Privacy with people']]],
    ['you', 'order from a shop?', 'Buy, book and pay, in one chat', 'Find a business, order or book in its chat, pay from your own wallet, and see how far your order has got.', [['you-discover', 'Find a business'], ['you-order-in-a-chat', 'Order in a chat'], ['you-your-wallet', 'Your own wallet'], ['you-your-account', 'Your account']]],
    ['stock', 'know what is left?', 'What is on the shelf, and what to buy', 'Record a sale, count the shelf, and order from your suppliers before you run out.', [['stock-stock-page', 'The Stock page'], ['stock-recording-sales', 'Recording sales'], ['stock-running-out', 'Running out'], ['stock-orders-to-suppliers', 'Orders to suppliers']]],
    ['linked', 'order from my supplier?', 'Your suppliers and traders, in one chat', 'Link with a business you trade with. Orders, invoices and payments then reach both of you.', [['linked-finding-businesses', 'Find a business'], ['linked-linking-with-a-business', 'Link with a business'], ['linked-chatting-with-a-business', 'Chat with a business'], ['linked-credit-and-settings', 'Let a business pay later']]],
    ['wallet', 'withdraw my money?', 'Your business’s wallet', 'Customers pay into an account number of your own. Withdraw it to your bank when you like.', [['money-receive-money', 'Open a wallet'], ['money-your-wallet', 'Your wallet'], ['money-withdraw', 'Withdraw to your bank'], ['money-paid-to-your-bank', 'Paid to your bank']]],
    ['desk', 'send it with my rider?', 'Call the buyer, then send it out', 'Share orders among your sales people, give each one to a rider, and know who holds your cash.', [['desk-order-desk', 'The order desk'], ['desk-giving-orders-to-riders', 'Giving orders to riders'], ['desk-cash-with-riders', 'Cash with riders'], ['desk-profit', 'Profit']]],
    ['team', 'know who came to work?', 'Your people, their hours and their tasks', 'Add staff with only a phone number, see who is in, and ask someone to get a thing done.', [['team-add-staff', 'Add staff'], ['team-clock-in-and-out', 'Clock in and out'], ['team-give-a-task', 'Give a task'], ['team-what-each-role-may-do', 'What each role may do']]],
    ['payroll', 'pay my staff?', 'This month’s salaries, checked and approved', 'Prepare the month’s payroll, see what changed, approve it with a code, and give everyone a payslip.', [['payroll-payroll-page', 'Payroll'], ['payroll-prepare-payroll', 'Prepare a payroll'], ['payroll-approve-payroll', 'Approve a payroll'], ['payroll-my-pay', 'My pay']]],
    ['schools', 'chase school fees?', 'Fees, receipts and report cards, for the whole school', 'Invoice a term in one go, see who still owes, and send every family its child’s result.', [['schools-turning-schools-on', 'Turn Schools on'], ['schools-invoice-the-term', 'Invoice the term'], ['schools-debtors-and-reminders', 'Who owes, and reminders'], ['schools-report-cards', 'Report cards']]],
    ['building', 'make it run by itself?', 'Jobs that do themselves', 'Remind who owes you, watch your stock, ask before a payment. Start from a ready one, or say what you want in your own words.', [['building-templates', 'Templates'], ['building-workflows', 'Workflows'], ['building-forms', 'Forms'], ['building-your-pages', 'Your business’s own pages']]],
    ['settings', 'set it up my way?', 'Your account, and how your business is set up', 'Sign in safely, link your WhatsApp, choose what your business uses, and pay for your plan.', [['settings-signing-in', 'Signing in'], ['settings-passkeys-and-codes', 'Passkeys, PIN and codes'], ['settings-link-whatsapp', 'Link your WhatsApp'], ['settings-billing', 'Your plan and paying']]]];
  const file = c => `p/home-${c[0]}.webp`, stageEl = $('.stage'), hits = $('#hits');
  $('#ask').innerHTML = C.map((c, i) => `<i${i ? '' : ' class="on"'}>${c[1]}</i>`).join('');
  $('#chs').innerHTML = C.map(c => `<section class="ch"><div><h2>${c[2]}</h2><p>${c[3]}</p><ul>${c[4].map(x => `<li><a href="${x[0]}.html">${x[1]}<span aria-hidden="true">→</span></a></li>`).join('')}</ul></div><img class="flat" src="${file(c)}" alt="" loading="lazy"></section>`).join('');
  let spin = 0; const at = () => Math.max(0, Math.min(C.length, scrollY / innerHeight));
  try { TK.stage($('#gl'), C.map(file), { at, spin: () => spin, still }) } catch { root.classList.add('nogl') }
  if (!still) setInterval(() => { if (document.hidden || scrollY > innerHeight * .35 || document.activeElement === $('#q')) return; const I = $$('#ask i'), a = spin % C.length; spin++; const b = spin % C.length; I.forEach((e, i) => e.className = i === a ? 'off' : i === b ? 'on' : '') }, 3200);
  wire($('#q'), hits, $('#ff')); addEventListener('click', e => { if (!e.target.closest('#ff')) hits.hidden = true });
  const bar = () => { $('#top').classList.toggle('solid', stageEl.getBoundingClientRect().bottom < 50); $('#top').style.setProperty('--sc', scrollY > 60 ? 1 : 0) };
  addEventListener('scroll', bar, { passive: true }); bar(); reveal();
}
