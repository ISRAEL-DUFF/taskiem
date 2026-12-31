// The shapes of Home's charts: lines that pass through every day's figure
// and never above or below the days beside it.

export type Point = readonly [x: number, y: number];

/** The line's unbroken parts: a day not counted leaves a gap. */
export function pieces(points: (Point | null)[]): Point[][] {
  const out: Point[][] = [];
  let run: Point[] = [];
  for (const p of [...points, null]) {
    if (p) run.push(p);
    else if (run.length) {
      out.push(run);
      run = [];
    }
  }
  return out;
}

const r = (n: number) => Math.round(n * 100) / 100;

/** A smooth path through the points that keeps to the figures: it does not
 * overshoot a high or a low day (a monotone cubic). One point is a dash. */
export function curve(p: readonly Point[]): string {
  const [first] = p;
  if (!first) return "";
  if (p.length === 1) return `M${r(first[0] - 4)} ${r(first[1])}H${r(first[0] + 4)}`;
  // Each step between two days, with how steep it is.
  const steps = p.slice(1).flatMap((b, i) => {
    const a = p[i];
    return a ? [{ a, b, slope: (b[1] - a[1]) / (b[0] - a[0]) }] : [];
  });
  // How steep the line is at a day: level at a peak or a dip.
  const at = (i: number): number => {
    const before = steps[i - 1]?.slope;
    const after = steps[i]?.slope;
    if (before === undefined || after === undefined) return before ?? after ?? 0;
    return before * after <= 0 ? 0 : (2 * before * after) / (before + after);
  };
  let d = `M${r(first[0])} ${r(first[1])}`;
  steps.forEach(({ a, b }, i) => {
    const third = (b[0] - a[0]) / 3;
    d += `C${r(a[0] + third)} ${r(a[1] + at(i) * third)} ${r(b[0] - third)} ${r(b[1] - at(i + 1) * third)} ${r(b[0])} ${r(b[1])}`;
  });
  return d;
}

/** The same path closed down to the floor, to fill. */
export function areaUnder(p: readonly Point[], floor: number): string {
  const first = p[0];
  const last = p[p.length - 1];
  if (!first || !last || p.length < 2) return "";
  return `${curve(p)}L${r(last[0])} ${floor}L${r(first[0])} ${floor}Z`;
}

/** A round figure at or above the highest: what the top line stands for. */
export function niceTop(max: number): number {
  const unit = 10 ** Math.floor(Math.log10(Math.max(1, max)));
  return ([1, 1.5, 2, 3, 4, 5, 6, 8, 10].find((k) => k * unit >= max) ?? 10) * unit;
}
