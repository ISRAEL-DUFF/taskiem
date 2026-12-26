// Draws the introductory post's images in the relay brand: a 6-slide
// carousel (1080 × 1350), a single image and a story (1080 × 1920).
//
//   node docs/strategy/marketing/social/intro/make-intro.mjs docs/strategy/marketing/social/intro
//
// Needs Playwright with Chromium (as the card maker does).
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

const here = path.dirname(fileURLToPath(import.meta.url));
const R = path.resolve(here, "../../../../..");
const BR = R + "/docs/brand/relay", FN = R + "/tools/docsite/assets/fonts";
const require = createRequire(path.join(R, "web", "package.json"));
let chromium;
try { ({ chromium } = require("playwright")); } catch { ({ chromium } = await import("playwright")); }

const wmW = fs.readFileSync(BR + "/wordmark-reversed.svg", "utf8");
const wmP = fs.readFileSync(BR + "/wordmark.svg", "utf8");
const font = (f) => fs.readFileSync(FN + "/" + f).toString("base64");
const css = `
@font-face{font-family:J;src:url(data:font/woff2;base64,${font("plus-jakarta-sans.woff2")}) format('woff2');font-weight:200 800}
@font-face{font-family:M;src:url(data:font/woff2;base64,${font("jetbrains-mono.woff2")}) format('woff2');font-weight:100 800}
*{margin:0;box-sizing:border-box}
body{font-family:J;overflow:hidden}
.s{position:relative;width:1080px;height:1350px;padding:96px 88px;display:flex;flex-direction:column;overflow:hidden}
.s.tall{height:1920px;padding:220px 88px}
.pine{background:#0d3b2e;color:#fff}.mist{background:#f1f4ef;color:#0d3b2e}.white{background:#fff;color:#0d3b2e}
.glow{position:absolute;width:1400px;height:1400px;border-radius:50%;right:-600px;top:-500px;background:radial-gradient(circle,rgba(200,241,105,.10),rgba(200,241,105,0) 70%)}
.wm svg{display:block;height:100%;width:auto}
h1{font-weight:800;letter-spacing:-.03em;line-height:1.02;font-size:112px}
h2{font-weight:800;letter-spacing:-.025em;line-height:1.06;font-size:84px}
.d{display:inline-block;width:.2em;height:.2em;border-radius:50%;background:#c8f169;margin-left:.05em}
.white .d,.mist .d{background:#0d3b2e}
p{font-size:38px;line-height:1.4;font-weight:500}
.pine p{color:rgba(255,255,255,.8)}.mist p,.white p{color:#3d5a50}
.lab{font-family:M;font-size:24px;letter-spacing:.1em;text-transform:uppercase;font-weight:600}
.pine .lab{color:#c8f169}.mist .lab,.white .lab{color:#5d776d}
.foot{margin-top:auto;display:flex;justify-content:space-between;align-items:center}
.url{font-family:M;font-weight:600;font-size:34px}
.pine .url{color:#c8f169}
.n{font-family:M;font-size:24px;opacity:.55}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:24px;margin-top:64px}
.tile{background:#fff;border-radius:28px;padding:36px;font-size:44px;font-weight:700;display:flex;flex-direction:column;gap:16px}
.tile i{font-style:normal;font-family:M;font-size:22px;color:#5d776d;font-weight:500;letter-spacing:.04em}
.chat{display:flex;flex-direction:column;gap:22px;margin-top:56px}
.b{border-radius:30px;padding:26px 32px;font-size:36px;line-height:1.35;font-weight:600;max-width:86%}
.me{align-self:flex-end;background:#0d3b2e;color:#fff;font-family:M;font-weight:500;font-size:32px;border-bottom-right-radius:8px}
.tk{align-self:flex-start;background:#f1f4ef;color:#0d3b2e;border-bottom-left-radius:8px}
.pine .me{background:#fff;color:#0d3b2e}
.pine .tk{background:rgba(255,255,255,.08);border:2px solid rgba(255,255,255,.16);color:#fff}
.tk .k{display:block;font-family:M;font-size:22px;letter-spacing:.08em;margin-bottom:8px;color:#5d776d}
.pine .tk .k{color:#c8f169}
.ex{font-family:M;font-size:22px;letter-spacing:.08em;text-transform:uppercase;color:#8aa197}
.pine .ex{color:rgba(255,255,255,.45)}
.flow{display:flex;flex-direction:column;gap:18px;margin-top:56px}
.step{display:flex;align-items:center;gap:24px;font-size:40px;font-weight:700}
.step b{flex:none;width:72px;height:72px;border-radius:50%;background:#c8f169;color:#0d3b2e;display:grid;place-items:center;font-family:M;font-size:28px}
.line{width:4px;height:28px;background:rgba(200,241,105,.5);margin-left:34px}
.chips{display:flex;flex-wrap:wrap;gap:18px;margin-top:56px}
.chip{border:2px solid #0d3b2e;border-radius:999px;padding:16px 30px;font-size:36px;font-weight:700}
.big{font-size:150px;font-weight:800;letter-spacing:-.04em;line-height:1}
`;
const foot = (n, dark) => `<div class="foot"><div class="wm" style="height:44px">${dark ? wmW : wmP}</div><div class="n">${n} / 6</div></div>`;
const slides = [
// 1
`<div class="s pine"><div class="glow"></div>
 <div class="wm" style="height:64px">${wmW}</div>
 <div style="margin-top:auto">
  <div class="lab">Meet Taskiem</div>
  <h1 style="margin-top:28px">Run your business from the chat<span class="d"></span></h1>
  <p style="margin-top:40px;max-width:820px">One system for selling, stock, invoices, getting paid, staff and suppliers. Run it right where your conversations already happen.</p>
 </div>
 <div class="foot" style="margin-top:96px"><div class="url">taskiem.ng</div><div class="n">1 / 6 →</div></div></div>`,
// 2
`<div class="s mist">
 <div class="lab">Everything in one place</div>
 <h2 style="margin-top:28px">Your whole business. One place<span class="d"></span></h2>
 <div class="grid">
  <div class="tile"><i>01</i>Sell and take orders</div>
  <div class="tile"><i>02</i>Keep stock</div>
  <div class="tile"><i>03</i>Send invoices</div>
  <div class="tile"><i>04</i>Get paid, chase debts</div>
  <div class="tile"><i>05</i>Pay staff and riders</div>
  <div class="tile"><i>06</i>Buy from suppliers</div>
 </div>
 ${foot(2, false)}</div>`,
// 3
`<div class="s white">
 <div class="lab">Say it in the chat</div>
 <h2 style="margin-top:28px">Type it the way you'd say it<span class="d"></span></h2>
 <div class="chat">
  <div class="ex">Example chat</div>
  <div class="b me">sold 3 bags of rice 45,000 credit to Ada</div>
  <div class="b tk"><span class="k">TASKIEM</span>Saved. Ada owes you ₦45,000.</div>
  <div class="b me">who owes me?</div>
  <div class="b tk"><span class="k">TASKIEM</span>Ada · ₦45,000<br>Chidi · ₦12,500<br>Bisi · ₦8,000</div>
 </div>
 ${foot(3, false)}</div>`,
// 4
`<div class="s pine"><div class="glow"></div>
 <div class="lab">Workflows</div>
 <h2 style="margin-top:28px">Set it once. Taskiem does it every time<span class="d"></span></h2>
 <p style="margin-top:32px">A workflow is something Taskiem does for you, again and again.</p>
 <div class="flow">
  <div class="step"><b>1</b>Every Friday morning</div><div class="line"></div>
  <div class="step"><b>2</b>Find who owes you</div><div class="line"></div>
  <div class="step"><b>3</b>Send each one their balance</div><div class="line"></div>
  <div class="step"><b>4</b>With a way to pay</div>
 </div>
 ${foot(4, true)}</div>`,
// 5
`<div class="s mist">
 <div class="lab">Made for Nigerian businesses</div>
 <div class="big" style="margin-top:40px">107</div>
 <h2 style="margin-top:12px;font-size:64px">ready-made workflows, in naira, for how you already work<span class="d"></span></h2>
 <div class="chips">
  <div class="chip">Shops</div><div class="chip">Kitchens</div><div class="chip">Wholesalers</div>
  <div class="chip">Schools</div><div class="chip">Salons</div><div class="chip">Distributors</div><div class="chip">Services</div>
 </div>
 ${foot(5, false)}</div>`,
// 6
`<div class="s pine"><div class="glow"></div>
 <div class="wm" style="height:64px">${wmW}</div>
 <div style="margin-top:auto">
  <h2>Not a new chat app to move to<span class="d"></span></h2>
  <p style="margin-top:36px;font-size:44px;color:#fff;font-weight:600">A way to run your business, from the chat you already use.</p>
 </div>
 <div class="foot" style="margin-top:96px"><div><div class="lab" style="color:rgba(255,255,255,.6)">See how it works</div><div class="url" style="font-size:56px;margin-top:12px">taskiem.ng</div></div><div class="n">6 / 6</div></div></div>`,
];
const single = slides[0].replace('<div class="n">1 / 6 →</div>', "");
const story = `<div class="s tall pine"><div class="glow"></div>
 <div class="wm" style="height:64px">${wmW}</div>
 <div class="lab" style="margin-top:120px">Meet Taskiem</div>
 <h1 style="margin-top:28px">Run your business from the chat<span class="d"></span></h1>
 <div class="chat">
  <div class="ex">Example chat</div>
  <div class="b me">remind my customers who owe me</div>
  <div class="b tk"><span class="k">TASKIEM</span>Done. 3 customers got their balance and a way to pay.</div>
 </div>
 <p style="margin-top:56px">Sell, keep stock, invoice, get paid, pay staff and buy from suppliers. Set it once as a workflow, and Taskiem does it every time.</p>
 <div class="foot"><div class="url" style="font-size:52px">taskiem.ng</div></div></div>`;

const out = process.argv[2] || here;
const b = await chromium.launch();
const p = await b.newPage({ deviceScaleFactor: 1 });
const shoot = async (html, w, h, name) => {
  await p.setViewportSize({ width: w, height: h });
  await p.setContent(`<style>${css}</style>${html}`, { waitUntil: "load" });
  await p.evaluate(() => document.fonts.ready);
  await p.screenshot({ path: `${out}/${name}.png` });
};
for (const [i, s] of slides.entries()) await shoot(s, 1080, 1350, `carousel-${i + 1}`);
await shoot(single, 1080, 1350, "single-1080x1350");
await shoot(story, 1080, 1920, "story-1080x1920");
await b.close();
console.log("ok");
