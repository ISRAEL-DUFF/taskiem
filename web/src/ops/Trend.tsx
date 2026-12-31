// The big chart on Home: one figure over the days, lime on pine. The days
// are read by pointing, by pressing, or from the table under it.

import { useId, type PointerEvent } from "react";
import { areaUnder, curve, niceTop, pieces } from "./trend";

export interface TrendDay {
  day: string;
  /** Undefined on a day it was not counted, which is not a day of none. */
  v: number | undefined;
}

const W = 1000;
const H = 300;

export function Trend({ days, picked, onPick, say, dayWords }: { days: TrendDay[]; picked: string | null; onPick: (day: string | null) => void; say: (v: number | undefined) => string; dayWords: (day: string) => string }) {
  const fill = useId();
  const most = Math.max(0, ...days.map((d) => d.v ?? 0));
  const top = niceTop(most);
  const x = (i: number) => (days.length < 2 ? W / 2 : (i * W) / (days.length - 1));
  const y = (v: number) => H - (v / top) * H;
  const runs = pieces(days.map((d, i) => (d.v === undefined ? null : ([x(i), y(d.v)] as const))));
  const at = days.findIndex((d) => d.day === picked);
  const on = days[at];
  const every = Math.ceil(days.length / 5);
  const point = (e: PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    const i = Math.round(((e.clientX - box.left) / box.width) * (days.length - 1));
    const d = days[Math.min(days.length - 1, Math.max(0, i))];
    if (d) onPick(d.day);
  };
  const left = `${(100 * x(at)) / W}%`;
  return (
    <div className="trend" aria-hidden="true">
      <div className="trend-plot" onPointerMove={point} onPointerDown={point} onPointerLeave={(e) => e.pointerType === "mouse" && onPick(null)}>
        <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none">
          <defs>
            <linearGradient id={fill} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" stopColor="var(--brand-dark)" stopOpacity="0.34" />
              <stop offset="1" stopColor="var(--brand-dark)" stopOpacity="0" />
            </linearGradient>
          </defs>
          {[0, 0.5, 1].map((k) => (
            <line key={k} x1="0" x2={W} y1={H * k} y2={H * k} className="trend-grid" />
          ))}
          {runs.map((r, i) => (
            <g key={i}>
              <path d={areaUnder(r, H)} fill={`url(#${fill})`} />
              <path d={curve(r)} className="trend-line" />
            </g>
          ))}
        </svg>
        {most > 0 && <span className="trend-top">{say(top)}</span>}
        {most > 1 && <span className="trend-top half">{say(top / 2)}</span>}
        {on && (
          <>
            <span className="trend-cross" style={{ left }} />
            {on.v !== undefined && <span className="trend-dot" style={{ left, top: `${(100 * y(on.v)) / H}%` }} />}
            <span className={`trend-tip${at > days.length / 2 ? " before" : ""}`} style={{ left }}>
              <strong>{say(on.v)}</strong>
              {dayWords(on.day)}
            </span>
          </>
        )}
      </div>
      <div className="trend-days">
        {days.map((d, i) =>
          (days.length - 1 - i) % every === 0 ? (
            <span key={d.day} style={{ left: `${(100 * x(i)) / W}%` }}>
              {dayWords(d.day).replace(/^\w+,? /, "")}
            </span>
          ) : null,
        )}
      </div>
    </div>
  );
}

/** A small line in a tile: its shape only, the figure is beside it. */
export function Spark({ values }: { values: (number | undefined)[] }) {
  const top = Math.max(1, ...values.map((v) => v ?? 0));
  const runs = pieces(values.map((v, i) => (v === undefined ? null : ([(i * 100) / Math.max(1, values.length - 1), 30 - (v / top) * 27] as const))));
  return (
    <svg className="spark" viewBox="0 0 100 31" preserveAspectRatio="none" aria-hidden="true">
      {runs.map((r, i) => (
        <g key={i}>
          <path d={areaUnder(r, 31)} className="spark-fill" />
          <path d={curve(r)} className="spark-line" />
        </g>
      ))}
    </svg>
  );
}
