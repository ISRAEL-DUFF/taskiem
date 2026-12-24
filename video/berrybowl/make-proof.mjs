// An invented photo for a rider to send at the door: two parfaits on a doorstep (emoji on a drawn door).
import { chromium } from "./lib-bb.mjs";
import path from "node:path";
import { fileURLToPath } from "node:url";
const here = path.dirname(fileURLToPath(import.meta.url));
const b = await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined });
const page = await b.newPage({ viewport: { width: 900, height: 1200 } });
await page.setContent(`<body style="margin:0"><div style="width:900px;height:1200px;position:relative;background:linear-gradient(#c9d6d0,#8fa89d);font-family:'Noto Color Emoji',sans-serif;overflow:hidden">
  <div style="position:absolute;left:230px;top:80px;width:440px;height:760px;background:#6b3f2a;border-radius:18px 18px 0 0;box-shadow:inset 0 0 0 14px #53301f"></div>
  <div style="position:absolute;left:600px;top:450px;width:26px;height:26px;border-radius:50%;background:#e6c35a"></div>
  <div style="position:absolute;left:0;top:840px;width:900px;height:360px;background:#b9b2a6"></div>
  <div style="position:absolute;left:250px;top:700px;font-size:230px;line-height:1">🍓</div>
  <div style="position:absolute;left:470px;top:700px;font-size:230px;line-height:1">🍓</div></div></body>`);
await page.screenshot({ path: path.join(here, "..", "out", "berrybowl", "proof.jpg"), type: "jpeg", quality: 86 });
await b.close();
