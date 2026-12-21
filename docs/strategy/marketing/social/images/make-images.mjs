// Draws the social profile picture and covers in the relay brand.
//
//   node docs/strategy/marketing/social/images/make-images.mjs docs/strategy/marketing/social/images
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
const wm = fs.readFileSync(BR + '/wordmark-reversed.svg', 'utf8');
const av = fs.readFileSync(BR + '/avatar.svg', 'utf8');
const css = `
@font-face{font-family:J;src:url(data:font/woff2;base64,${fs.readFileSync(FN+'/plus-jakarta-sans.woff2').toString('base64')}) format('woff2');font-weight:200 800}
@font-face{font-family:M;src:url(data:font/woff2;base64,${fs.readFileSync(FN+'/jetbrains-mono.woff2').toString('base64')}) format('woff2');font-weight:100 800}
*{margin:0;box-sizing:border-box}
body{background:#0d3b2e;font-family:J;color:#fff;overflow:hidden}
.c{position:relative;overflow:hidden;background:#0d3b2e}
.glow{position:absolute;border-radius:50%;background:radial-gradient(circle,rgba(200,241,105,.10),rgba(200,241,105,0) 70%)}
.wm svg{display:block;height:100%;width:auto}
h1{font-weight:800;letter-spacing:-.025em;line-height:1.02}
h1 .d{display:inline-block;border-radius:50%;background:#c8f169;margin-left:.06em}
.sub{max-width:20em;color:rgba(255,255,255,.78);font-weight:500;line-height:1.35}
.url{font-family:M;color:#c8f169;font-weight:600;letter-spacing:.01em}
.chat{display:flex;flex-direction:column;gap:var(--g)}
.b{border-radius:var(--r);padding:var(--p) calc(var(--p)*1.3);font-weight:600;line-height:1.3;max-width:100%}
.me{align-self:flex-end;font-family:M;font-weight:500;background:#fff;color:#0d3b2e;border-bottom-right-radius:calc(var(--r)*.25)}
.tk{align-self:flex-start;background:rgba(255,255,255,.08);border:1.5px solid rgba(255,255,255,.16);color:#fff;border-bottom-left-radius:calc(var(--r)*.25)}
.tk .k{font-family:M;font-size:.78em;color:#c8f169;display:block;margin-bottom:.35em;letter-spacing:.02em}
.flow{display:flex;align-items:center;gap:calc(var(--g)*.7);font-family:M;font-size:.8em;color:#c8f169}
.flow i{font-style:normal;white-space:nowrap;border:1.5px solid rgba(200,241,105,.5);border-radius:999px;padding:.3em .8em}
.flow s{text-decoration:none;color:rgba(200,241,105,.6)}
.lab{font-family:M;font-size:.62em;color:rgba(255,255,255,.45);letter-spacing:.08em;text-transform:uppercase}
`;
const chat = `<div class="chat">
 <div class="b me">remind my customers who owe me</div>
 <div class="b tk"><span class="k">TASKIEM</span>Done. 6 customers got their balance and a way to pay.</div>
 <div class="lab" style="margin-top:.4em">Weekly workflow</div>
 <div class="flow"><i>Every Friday</i><s>→</s><i>Who owes?</i><s>→</s><i>Send reminder</i></div>
</div>`;
// layout: W,H, scale, safe box {x,y,w,h}, font sizes
function cover(o){
  const {W,H,box,h1,sub,wmH,chatW,chatF,showChat=true,showSub=true,gap} = o;
  return `<div class="c" style="width:${W}px;height:${H}px">
  <div class="glow" style="width:${H*2}px;height:${H*2}px;right:${-H*.6}px;top:${-H*.5}px"></div>
  <div style="position:absolute;left:${box.x}px;top:${box.y}px;width:${box.w}px;height:${box.h}px;display:flex;align-items:center;justify-content:space-between;gap:${gap}px">
   <div style="display:flex;flex-direction:column;gap:${h1*.32}px;flex:1;min-width:0">
     <div class="wm" style="height:${wmH}px">${wm}</div>
     <h1 style="font-size:${h1}px">Run your business<br>from the chat<span class="d" style="width:${h1*.2}px;height:${h1*.2}px"></span></h1>
     ${showSub?`<div class="sub" style="font-size:${sub}px">Say it in the chat. Set it once as a workflow, and Taskiem does it every day. <span class="url">taskiem.ng</span></div>`:`<div class="url" style="font-size:${sub}px">taskiem.ng</div>`}
   </div>
   ${showChat?`<div style="width:${chatW}px;font-size:${chatF}px;--g:${chatF*.7}px;--r:${chatF*1.1}px;--p:${chatF*.7}px;flex:none">${chat}</div>`:''}
  </div></div>`;
}
const jobs = {
  // Facebook page cover 1640x624: mobile shows centre ~1110px; desktop avatar bottom-left
  'facebook-cover-1640x624': {W:1640,H:624,box:{x:265,y:60,w:1110,h:504},h1:68,sub:24,wmH:42,chatW:470,chatF:20,gap:44},
  // X header 1500x500: avatar overlaps bottom-left; keep content right of it and vertically centred
  'x-header-1500x500': {W:1500,H:500,box:{x:110,y:30,w:1290,h:350},h1:70,sub:23,wmH:40,chatW:450,chatF:19,gap:60},
  // LinkedIn company cover 1128x191, drawn at 2x; logo overlaps bottom-left
  'linkedin-cover-2256x382': {W:2256,H:382,box:{x:560,y:40,w:1620,h:302},h1:80,sub:30,wmH:0,chatW:640,chatF:26,gap:80,showSub:false},
  // YouTube banner 2560x1440, everything inside the 1546x423 safe area
  'youtube-banner-2560x1440': {W:2560,H:1440,box:{x:507,y:508,w:1546,h:423},h1:84,sub:26,wmH:46,chatW:560,chatF:22,gap:70},
};
(async()=>{
  const b = await chromium.launch();
  const p = await b.newPage();
  const out = process.argv[2] || here;
  fs.mkdirSync(out,{recursive:true});
  for (const [name,o] of Object.entries(jobs)){
    await p.setViewportSize({width:o.W,height:o.H});
    await p.setContent(`<style>${css}</style>${cover(o)}`,{waitUntil:'load'});
    await p.evaluate(()=>document.fonts.ready);
    await p.screenshot({path:`${out}/${name}.png`});
  }
  for (const sz of [1080,400]){
    await p.setViewportSize({width:sz,height:sz});
    await p.setContent(`<style>*{margin:0}svg{display:block;width:${sz}px;height:${sz}px}</style>${av}`);
    await p.screenshot({path:`${out}/profile-${sz}.png`});
  }
  await b.close();
})();
