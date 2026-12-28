// Draws the three conversations of the chat section, one picture for each new
// message (c-tk0.webp, c-wa0.webp, c-tg0.webp and so on in ../../img/).
//   node draw.cjs <folder>   writes them there as PNG; the status bar is laid on top
//   and they are saved as WebP afterwards.
// The words are the live site's own (website/site/pages/index.html).
const { chromium } = require('playwright'), fs = require('fs'), path = require('path');
const out = process.argv[2], root = path.join(__dirname, '../../../../..'), font = f => fs.readFileSync(path.join(root, 'mobile/assets/fonts', f)).toString('base64');
const o = (t, h) => ({ me: 1, t, h }), i = (t, h, x = '') => ({ t, h, x }), pay = t => `<u>${t}</u>`;
const row = (a, b, k = '') => `<p class="r ${k}"><span>${a}</span><span>${b}</span></p>`;
const CH = {
  tk: { at: '10:14', name: 'Taskiem', sub: "Ada's Kitchen", m: [
    o('sold 3 bags of rice 45,000 cash', '10:14'),
    i(`<small>Sale recorded</small><b class="big">₦45,000</b>${row('3 × Rice, 25kg bag', 'Cash')}<hr><em>Send receipt R-0218</em>`, '', 'card'),
    o('how many bags of rice do I have?', '10:20'),
    i('<b>Rice, 25kg bag: 3 left.</b><br>That’s below your reorder level of 5.', '10:20'),
    i(`<small>Running low</small><b>Reorder 10 from Rivers Foods at ₦39,500 a bag?</b><hr><em>Order 10</em>`, '', 'card'),
    i('Order sent. It’s in Rivers Foods’ orders now.', '10:21')] },
  wa: { at: '15:12', name: 'Bayo Provisions', sub: 'Business account', av: 'BP', m: [
    o('Good afternoon. Abeg I need 3 crates of Coke and 1 pack of Eva water', '15:10'),
    i(`<b>Your order</b>${row('3 × Coca-Cola crate', '₦19,500')}${row('1 × Eva water, pack', '₦2,800')}${row('Total', '₦22,300', 'tot')}Transfer to Moniepoint 5012 3456 78, or tap Pay.${pay('Pay ₦22,300')}`, '15:10'),
    o('I don transfer', '15:12'),
    i('Seen it: ₦22,300 from Tunde Adeyemi. Thank you! Your order is ready for pickup at 4pm.', '15:12')] },
  tg: { at: '19:23', name: 'Fade Lab Barbers', sub: 'bot', av: 'FL', m: [
    o('I want to book a haircut for Saturday', '19:20'),
    i(`Saturday is open at:<span class="op"><u>10:00</u><u>12:30</u><u>15:00</u></span>`, '19:20'),
    o('12:30', '19:21'),
    i(`Booked: Saturday 12:30 with Kunle. Pay the ₦3,000 deposit to hold your slot.${pay('Pay ₦3,000')}`, '19:21'),
    i('Deposit received. See you on Saturday. I will remind you on Friday evening.', '19:23')] },
};
const S = { tk: ['#fff', '#f6f2ec', '#d6fcc9', '#101613', '#0d3b2e'], wa: ['#fff', '#efeae2', '#d9fdd3', '#101613', '#1daa61'], tg: ['#fff', '#cfe3c9', '#e6fdd6', '#101613', '#2aabee'] };
const css = `@font-face{font-family:I;src:url(data:font/ttf;base64,${font('Inter-latin.ttf')});font-weight:100 900}
*{box-sizing:border-box;margin:0}body{width:390px;height:844px;overflow:hidden;font:16.500px/1.38 I;color:#101613;display:flex;flex-direction:column}
header{height:110px;padding:56px 18px 0 14px;display:flex;align-items:center;gap:10px;border-bottom:1px solid #0000000f;background:#fff;flex:none}header svg{flex:none}header .av{width:42px;height:42px;border-radius:50%;display:grid;place-items:center;font-weight:650;font-size:15px;flex:none;overflow:hidden}header b{display:block;font-size:17px;line-height:1.25;font-weight:650}header small{font-size:13px;color:#5b675f}
main{flex:1;display:flex;flex-direction:column;justify-content:flex-start;gap:9px;padding:16px 12px 0}
.m{max-width:314px;padding:9px 13px 8px;border-radius:18px;background:#fff;align-self:flex-start;border-top-left-radius:5px;box-shadow:0 1px 1px #0000001a}.me{align-self:flex-end;border-radius:18px;border-top-right-radius:5px}
time{float:right;font-size:11.500px;color:#6d7a72;margin:5px 0 0 12px}.r{display:flex;justify-content:space-between;gap:14px;font-size:15px;margin-top:5px;color:#3c4741}.tot{border-top:1px solid #00000014;padding-top:7px;margin:8px 0 9px;font-weight:700;color:#101613;font-size:16.500px}
u{display:block;text-decoration:none;text-align:center;font-weight:650;color:#fff;border-radius:22px;padding:10px;margin-top:10px;background:var(--b)}.op{display:grid;grid-template-columns:1fr 1fr 1fr;gap:7px;width:270px}.op u{background:#2aabee1f;color:#1482bd;border-radius:12px}
.card{width:306px;max-width:none;padding:14px 16px;border-radius:18px}small{color:#5b675f;font-size:13.500px;display:block}.big{font-size:24px;letter-spacing:-.02em;font-weight:700;display:block;line-height:1.25}hr{border:0;border-top:1.500px dashed #0000001f;margin:12px 0}em{font-style:normal;font-weight:650;color:#13784f;display:block;text-align:right}
footer{flex:none;height:92px;padding:6px 12px 0;display:flex;gap:9px}footer i{flex:1;height:48px;border-radius:24px;background:#fff;font-style:normal;color:#76827b;padding:11px 18px}footer s{width:48px;height:48px;border-radius:50%;background:var(--b);display:grid;place-items:center}`;
(async () => {
  const b = await chromium.launch(), p = await b.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 });
  const app = fs.readFileSync(path.join(root, 'docs/brand/relay/mark.svg'), 'utf8');
  for (const [k, c] of Object.entries(CH)) for (let n = 1; n <= c.m.length; n++) {
    const s = S[k];
    await p.setContent(`<style>${css}body{background:${s[1]};--b:${s[4]}}.me{background:${s[2]}}.av{background:${k === 'wa' ? '#f3d9c4' : '#2aabee'};color:${k === 'wa' ? '#8a4520' : '#fff'}}.av svg{width:42px;height:42px}</style>
<header><svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="${k === 'tg' ? '#2aabee' : '#101613'}" stroke-width="2.200" stroke-linecap="round" stroke-linejoin="round"><path d="M15 5l-7 7 7 7"/></svg><span class="av">${c.av || app}</span><div><b>${c.name}</b><small>${c.sub}</small></div></header>
<main>${c.m.slice(0, n).map(m => `<div class="m ${m.me ? 'me' : ''} ${m.x || ''}">${m.t}${m.h ? `<time>${m.h}</time>` : ''}</div>`).join('')}</main>
<footer><i>${k === 'tk' ? 'Ask Taskiem' : 'Message'}</i><s><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="${k === 'tk' ? '#c8f169' : '#fff'}" stroke-width="2.200" stroke-linecap="round"><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.500 11.500a6.500 6.500 0 0013 0M12 18v3"/></svg></s></footer>`);
    await p.waitForTimeout(30); await p.screenshot({ path: path.join(out, `c-${k}${n - 1}.png`) });
  }
  await b.close();
})();
