import { createRequire } from "node:module";
import type { Page } from "@playwright/test";

// axe-core is a dev-only dependency (MPL-2.0, tools/licencecheck/policy.json):
// the tests inject it into the page under test; it is never bundled.
const axeSource = createRequire(import.meta.url).resolve("axe-core/axe.min.js");

export interface Violation {
  id: string;
  impact: string | null;
  help: string;
  nodes: string[];
}

/** Runs axe (WCAG 2.1 A and AA, and its best practices) on the page and
 * returns the violations, each with up to five offending elements. */
export async function axe(page: Page): Promise<Violation[]> {
  // A theme just switched fades its colours (0.12 s on a button's ground,
  // while its words change at once): on a slow runner axe could read one half
  // way, light words on a white button. Wait for the transitions running now
  // (not the looping animations), 2 s at most. A page that has drawn no frame
  // meanwhile still holds them at their start (CI once read a dark theme's
  // words on the light #ffffff ground of a button), so whatever is left is
  // then taken to its end: axe checks the colours a person sees once settled.
  await page.evaluate(async () => {
    const fading = () => document.getAnimations().filter((a) => a instanceof CSSTransition);
    await Promise.race([
      Promise.all(fading().map((a) => a.finished.catch(() => undefined))),
      new Promise((r) => setTimeout(r, 2000)),
    ]);
    for (const a of fading()) a.finish();
  });
  if (!(await page.evaluate(() => "axe" in window))) await page.addScriptTag({ path: axeSource });
  return page.evaluate(async () => {
    const w = window as unknown as {
      axe: {
        run: (
          ctx: Document,
          opts: object,
        ) => Promise<{ violations: { id: string; impact: string | null; help: string; nodes: { target: string[]; failureSummary?: string }[] }[] }>;
      };
    };
    const r = await w.axe.run(document, {
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa", "best-practice"] },
      resultTypes: ["violations"],
    });
    // A button big enough in itself, partly under a bar that stays or a
    // dialog, is not a small one: scrolling or closing uncovers it. axe
    // measures the part in sight, so it depended on where the page stood.
    const under = (sel: string) => {
      const el = document.querySelector(sel);
      if (!el) return false;
      const b = el.getBoundingClientRect();
      if (b.width < 24 || b.height < 24) return false;
      const over = ".deskbar, .topbar, .tabbar, .modal-backdrop";
      return [b.top + 1, b.bottom - 1].some((y) => {
        const top = document.elementFromPoint(b.left + b.width / 2, y)?.closest(over);
        return !!top && !top.contains(el);
      });
    };
    for (const v of r.violations)
      if (v.id === "target-size") v.nodes = v.nodes.filter((n) => !(n.failureSummary ?? "").includes("partially obscured") || !under(n.target[0] ?? ""));
    return r.violations.filter((v) => v.nodes.length > 0).map((v) => ({
      id: v.id,
      impact: v.impact,
      help: v.help,
      nodes: v.nodes.slice(0, 5).map((n) => `${n.target.join(" ")}: ${(n.failureSummary ?? "").replace(/\s+/g, " ")}`),
    }));
  });
}

/** A readable list of violations for a failed expectation. */
export const describe = (where: string, vs: Violation[]) =>
  vs.map((v) => `${where}: ${v.id} (${v.impact}) ${v.help}\n  ${v.nodes.join("\n  ")}`).join("\n");
