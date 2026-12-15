// Shared by the Berrybowl chapter scripts: the stills folder, the world's
// state file, and a phone-sized login for staff on the web back office.
import { readFileSync, writeFileSync, mkdirSync, existsSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { sleep } from "../recording/lib.mjs";

const here = path.dirname(fileURLToPath(import.meta.url));
export const OUTDIR = path.join(here, "..", "out", "berrybowl");
mkdirSync(OUTDIR, { recursive: true });
export const STATE = path.join(OUTDIR, "order.json");
export const getState = () => (existsSync(STATE) ? JSON.parse(readFileSync(STATE, "utf8")) : {});
export const putState = (patch) => writeFileSync(STATE, JSON.stringify({ ...getState(), ...patch }, null, 2));
export const STILLS = process.env.STILLS;
if (STILLS) mkdirSync(STILLS, { recursive: true });
let n = 0;
export const stiller = (page, prefix) => async (name) => {
  if (STILLS) await page.screenshot({ path: path.join(STILLS, `${prefix}-${String(++n).padStart(2, "0")}-${name}.png`) });
};
const require = createRequire(path.join(here, "..", "..", "web", "package.json"));
export const { chromium } = require("@playwright/test");
export { sleep };
// A visitor's tap: scroll it into view gently, look, then touch.
export const tapper = (page) => async (loc, { look = 700 } = {}) => {
  await loc.scrollIntoViewIfNeeded({ timeout: 4000 }).catch(() => {});
  await sleep(look);
  await loc.tap({ force: true });
};

export const BASE = process.env.DEMO_URL ?? "http://localhost:18090";
export const ring = `addEventListener("pointerdown", (e) => {
  const d = document.createElement("div");
  d.style.cssText = "position:fixed;z-index:2147483647;pointer-events:none;left:" + (e.clientX - 22) + "px;top:" + (e.clientY - 22) + "px;width:44px;height:44px;border-radius:50%;background:rgba(200,241,105,.45);box-shadow:0 0 0 2px rgba(13,59,46,.35);transition:transform .45s ease-out,opacity .45s ease-out";
  document.documentElement.appendChild(d);
  requestAnimationFrame(() => { d.style.transform = "scale(1.6)"; d.style.opacity = "0"; });
  setTimeout(() => d.remove(), 600);
}, true);`;
let browser;
/** A person's phone-sized browser on the back office, signed in off camera (the page is left on their Home). */
export async function staff(who) {
  browser ??= await chromium.launch({ executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined });
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, hasTouch: true, isMobile: true, colorScheme: "light", timezoneId: "Africa/Lagos", locale: "en-NG" });
  await ctx.addInitScript(ring);
  const page = await ctx.newPage();
  page.setDefaultTimeout(20000);
  await page.goto(BASE + "/login");
  await page.getByText("Sign in with email").click();
  await page.getByLabel("Email").fill(`${who}@demo.test`);
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.waitForURL((u) => !u.pathname.startsWith("/login"));
  await page.getByRole("button", { name: "Remind me later" }).click({ timeout: 3000 }).catch(() => {});
  await sleep(1000);
  return { ctx, page };
}
export const closeAll = async () => { await browser?.close(); browser = undefined; };
