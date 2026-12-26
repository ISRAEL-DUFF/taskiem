// One-page guides in the relay brand: for businesses (start, team, riders)
// and for dispatch riders. Writes A4 PDFs and PNG previews.
//
//   node docs/strategy/marketing/guides/make-guides.mjs docs/strategy/marketing/guides
//
// Needs Playwright with Chromium (as the card maker does).
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

const here = path.dirname(fileURLToPath(import.meta.url));
const R = path.resolve(here, "../../../..");
const BR = R + "/docs/brand/relay", FN = R + "/tools/docsite/assets/fonts";
const require = createRequire(path.join(R, "web", "package.json"));
let chromium;
try { ({ chromium } = require("playwright")); } catch { ({ chromium } = await import("playwright")); }

const wmW = fs.readFileSync(BR + "/wordmark-reversed.svg", "utf8");
const font = (f) => fs.readFileSync(FN + "/" + f).toString("base64");
const css = `
@font-face{font-family:J;src:url(data:font/woff2;base64,${font("plus-jakarta-sans.woff2")}) format('woff2');font-weight:200 800}
@font-face{font-family:M;src:url(data:font/woff2;base64,${font("jetbrains-mono.woff2")}) format('woff2');font-weight:100 800}
@page{size:A4;margin:0}
*{margin:0;box-sizing:border-box}
html,body{width:210mm;height:297mm;font-family:J;color:#0d3b2e;background:#fff;-webkit-print-color-adjust:exact;print-color-adjust:exact}
.page{width:210mm;height:297mm;display:flex;flex-direction:column;overflow:hidden}
.hd{flex:none;background:#0d3b2e;color:#fff;padding:9mm 13mm 7mm;position:relative;overflow:hidden}
.hd::after{content:"";position:absolute;width:120mm;height:120mm;right:-45mm;top:-60mm;border-radius:50%;background:radial-gradient(circle,rgba(200,241,105,.14),rgba(200,241,105,0) 70%)}
.hd .wm svg{height:7mm;width:auto;display:block}
.hd .lab{font-family:M;font-size:8pt;letter-spacing:.12em;color:#c8f169;margin-top:5mm;text-transform:uppercase;font-weight:600}
.hd h1{font-size:23pt;font-weight:800;letter-spacing:-.02em;line-height:1.05;margin-top:2mm}
.hd h1 .d{display:inline-block;width:.2em;height:.2em;border-radius:50%;background:#c8f169;margin-left:.04em}
.hd p{font-size:10pt;color:rgba(255,255,255,.82);margin-top:3mm;max-width:150mm;line-height:1.45}
.bd{flex:1;min-height:0;padding:5mm 13mm 4mm;display:flex;flex-direction:column;gap:3.6mm}
h2{font-size:12.5pt;font-weight:800;display:flex;align-items:center;gap:2.5mm;margin-bottom:2mm}
h2 b{flex:none;width:6.5mm;height:6.5mm;border-radius:50%;background:#0d3b2e;color:#c8f169;font-family:M;font-size:8.5pt;display:grid;place-items:center}
.cols{display:grid;grid-template-columns:1fr 1fr;gap:4mm}
.cols3{display:grid;grid-template-columns:1fr 1fr 1fr;gap:3mm}
.card{background:#f1f4ef;border-radius:3.5mm;padding:3mm 3.5mm;font-size:8.7pt;line-height:1.4}
.card h3{font-size:9.5pt;font-weight:800;margin-bottom:1.2mm}
ol,ul{padding-left:4.2mm}li{margin:.6mm 0}
p.t{font-size:9.2pt;line-height:1.45}
code,.c{font-family:M;font-size:8.2pt;background:#fff;border:.3mm solid #d5ddd2;border-radius:1.2mm;padding:.1mm 1.2mm;white-space:nowrap}
.pine{background:#0d3b2e;color:#fff}.pine h3{color:#c8f169}.pine code{background:rgba(255,255,255,.1);border-color:rgba(255,255,255,.25);color:#fff}
.steps{display:flex;align-items:stretch;gap:1.8mm}
.st{flex:1;background:#f1f4ef;border-radius:3mm;padding:3mm;font-size:8.6pt;line-height:1.35}
.st i{display:block;font-style:normal;font-family:M;font-size:7.5pt;color:#5d776d;margin-bottom:1mm;letter-spacing:.06em}
.st>b:first-of-type{display:block;font-size:9.5pt;margin-bottom:.8mm}
.ar{align-self:center;color:#5d776d;font-family:M}
table{width:100%;border-collapse:collapse;font-size:8.8pt}
td{padding:1.1mm 2mm;border-bottom:.3mm solid #e3e9e1;vertical-align:top}
td:first-child{width:44%}
.chat{display:flex;flex-direction:column;gap:1.6mm}
.b{border-radius:3mm;padding:2mm 3mm;font-size:8.6pt;line-height:1.35;max-width:92%}
.me{align-self:flex-end;background:#0d3b2e;color:#fff;font-family:M;font-size:8pt;border-bottom-right-radius:.8mm}
.tk{align-self:flex-start;background:#fff;border:.3mm solid #d5ddd2;border-bottom-left-radius:.8mm}
.tk s{text-decoration:none;display:block;font-family:M;font-size:6.8pt;color:#5d776d;letter-spacing:.08em;margin-bottom:.5mm}
.ex{font-family:M;font-size:6.8pt;color:#8aa197;letter-spacing:.1em}
.ft{flex:none;margin-top:auto;background:#0d3b2e;color:#fff;padding:4.5mm 13mm;display:flex;justify-content:space-between;align-items:center;font-size:8.5pt}
.ft .u{font-family:M;color:#c8f169;font-weight:600;font-size:11pt}
`;
const head = (lab, title, sub) => `<div class="hd"><div class="wm">${wmW}</div><div class="lab">${lab}</div><h1>${title}<span class="d"></span></h1><p>${sub}</p></div>`;
const foot = (l) => `<div class="ft"><div>${l}</div><div class="u">taskiem.ng</div></div>`;

const business = `<div class="page">
${head("Guide for businesses", "Start your business on Taskiem", "Open your business in minutes, bring your team in, and let your own riders deliver. All from the chat, or on the website.")}
<div class="bd">
 <section><h2><b>1</b>Open your business</h2>
  <div class="cols3">
   <div class="card"><h3>On the website</h3><ol><li>Type your phone number, then the 6-digit code sent to your WhatsApp (or by SMS).</li><li>Your name, tick <b>18 or over</b> and the terms, press <b>Create</b>.</li><li><b>Start something › A business</b>: its name and what it does.</li></ol></div>
   <div class="card"><h3>On WhatsApp</h3><ol><li>Send <code>hi</code> to Taskiem's WhatsApp number.</li><li>Press <b>Start my business</b> and reply <b>Yes</b> to the terms.</li><li>Answer four questions: your business's name, your name, what you sell, how customers pay.</li></ol></div>
   <div class="card"><h3>On Telegram</h3><ol><li>Open Taskiem's Telegram bot.</li><li>Press <b>Start my business</b>, then <b>Share my number</b>.</li><li>Answer the same four questions.</li></ol></div>
  </div>
  <p class="t" style="margin-top:2.5mm">Your first 14 days are free. Taskiem then offers three automations that fit your business. Send <code>help</code> any time to see what you can do.</p>
 </section>
 <section><h2><b>2</b>Bring your team in</h2>
  <div class="cols">
   <div class="card"><p>Send <code>invite +2348012345678 as operator</code> and reply <b>Yes</b>. They get a message with <b>Join</b>, agree to the terms and they're in. Roles include <b>viewer</b>, <b>operator</b> and <b>approver</b>. Or invite them on the website, under <b>Members</b>.</p></div>
   <div class="card"><p>Keep your chat yours: send <code>pin</code> to set a 4-digit PIN. Send <code>sign in</code> for a link that opens the website, already signed in.</p></div>
  </div>
 </section>
 <section><h2><b>3</b>Add your dispatch riders</h2>
  <div class="steps">
   <div class="st"><i>STEP 1</i><b>Delivery areas</b>Storefront › Forms › Order: list each area with its fee, e.g. "Lekki Phase 1, ₦1,500". Tick <b>Customers may pay at the door</b> if you like.</div><div class="ar">→</div>
   <div class="st"><i>STEP 2</i><b>Add a rider</b>Storefront › Riders › <b>Add a rider</b>: name, phone, areas, fee per delivery. Or send <code>add rider Musa 0803 123 4567 Lekki Ajah</code>.</div><div class="ar">→</div>
   <div class="st"><i>STEP 3</i><b>Turn on deliveries</b>Storefront › Deliveries › <b>Turn on deliveries</b>, or send <code>turn on deliveries</code>. Each order you accept then goes to a free rider for that area.</div>
  </div>
  <div class="cols" style="margin-top:3mm">
   <div class="card pine"><h3>Find a rider already on Taskiem</h3><p>Search <b>Explore</b> for "delivery" or "dispatch". You'll see riders who cover your area, how they ride and whether they're free now. Link with them as you would with a supplier.</p></div>
   <div class="card"><h3>Paying your riders</h3><p>Press <b>Confirm</b> on a delivered order to pay that rider's fee, or set up weekly pay under <b>Riders › Pay riders</b>. You approve every payment. If a customer pays at the door, the money goes to you, never through the rider.</p></div>
  </div>
 </section>
 <section><h2><b>4</b>Handy words for the chat</h2>
  <table>
   <tr><td><code>order AK-7QX4KD to Musa</code></td><td>Send an order to a rider yourself (or <code>to any rider</code>)</td></tr>
   <tr><td><code>riders</code> · <code>deliveries</code></td><td>Who's free, busy or off · today's deliveries, late ones first</td></tr>
  </table>
 </section>
</div>
${foot("Order numbers and names here are examples.")}</div>`;

const rider = `<div class="page">
${head("Guide for dispatch riders", "Get deliveries from businesses on Taskiem", "Deliveries from the businesses you ride for, straight to your chat. No app to download. Tap, ride, get paid.")}
<div class="bd">
 <section><h2><b>1</b>Get started: two ways</h2>
  <div class="cols">
   <div class="card"><h3>A business adds you</h3><ol><li>You get a text: <i>"You were added as a rider for Ada Stores. Tap to get their deliveries on WhatsApp."</i></li><li>Tap the link. WhatsApp (or Telegram) opens with a message ready: press send.</li><li>Taskiem replies: <i>"You're set up as a rider for Ada Stores."</i> Their deliveries now come to that chat.</li></ol></div>
   <div class="card pine"><h3>Sign up as your own delivery business</h3><ol><li>Sign up on <b>taskiem.ng</b> or from the chat, like any business.</li><li>At <b>What do you sell or do?</b> choose <b>I deliver for businesses</b>.</li><li>On your profile, add what you ride and the areas you cover, so businesses can find you in <b>Explore</b>.</li></ol><p style="margin-top:1mm">One list of deliveries for every business, your own bank account, and a Free / Busy / Off switch.</p></div>
  </div>
 </section>
 <section><h2><b>2</b>A delivery, step by step</h2>
  <div class="steps">
   <div class="st"><i>1</i><b>Accept</b>An offer arrives with the area and your fee. Tap Accept within the time shown, or Can't.</div><div class="ar">→</div>
   <div class="st"><i>2</i><b>Picked up</b>Tap when you have the order. The customer is told it's on its way.</div><div class="ar">→</div>
   <div class="st"><i>3</i><b>Arrived</b>Tap at the door. If it isn't paid yet, the customer gets an account number for it.</div><div class="ar">→</div>
   <div class="st"><i>4</i><b>Delivered</b>Tap when it's handed over. Send a photo if the business asks for one.</div>
  </div>
  <div class="cols" style="margin-top:3mm">
   <div class="card"><h3>Payment at the door</h3><p>The customer pays by transfer to the order's own account number. When it lands, you're told <b>Paid. Hand it over.</b> The money never passes through you.</p><p style="margin-top:1mm">Paid in cash? Tap <b>Cash received</b>, and hand it in or transfer it to the business.</p></div>
   <div class="card"><div class="chat"><div class="ex">EXAMPLE CHAT</div><div class="b tk"><s>TASKIEM</s>Delivery for Ada Stores to Lekki · ₦1,500 · answer within 4 min</div><div class="b me">Accept</div><div class="b tk"><s>TASKIEM</s>Paid. Hand it over.</div></div></div>
  </div>
 </section>
 <section><h2><b>3</b>Say when you're working</h2>
  <table>
   <tr><td><code>off</code></td><td>Not working: no business offers you anything until you send <code>on</code></td></tr>
   <tr><td><code>on</code> or <code>free</code></td><td>Working and free for deliveries</td></tr>
   <tr><td><code>busy till 3pm</code> or <code>busy</code></td><td>Busy until then, or for the rest of the day</td></tr>
  </table>
  <p class="t" style="margin-top:1.5mm">It counts for every business you ride for, and none of them sees who else you ride for.</p>
 </section>
 <section><h2><b>4</b>Getting paid</h2>
  <div class="cols">
   <div class="card"><p>Each business pays your fee to your bank account, per delivery once it confirms it, or every week.</p></div>
   <div class="card"><p>Cash you still hold is taken off your fee. Customers rate each delivery from 1 to 5.</p></div>
  </div>
 </section>
</div>
${foot("Business names and amounts here are examples.")}</div>`;

const out = process.argv[2] || here;
const b = await chromium.launch();
const p = await b.newPage({ viewport: { width: 794, height: 1123 }, deviceScaleFactor: 2 });
for (const [name, html] of [["taskiem-guide-for-businesses", business], ["taskiem-guide-for-riders", rider]]) {
  await p.setContent(`<style>${css}</style>${html}`, { waitUntil: "load" });
  await p.evaluate(() => document.fonts.ready);
  const over = await p.evaluate(() => { const bd = document.querySelector(".bd"); return bd.scrollHeight - bd.clientHeight; });
  if (over > 0) throw new Error(name + " overflows by " + over + " px");
  await p.pdf({ path: `${out}/${name}.pdf`, format: "A4", printBackground: true, preferCSSPageSize: true });
  await p.screenshot({ path: `${out}/${name}.png` });
}
await b.close();
console.log("ok");
