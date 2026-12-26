import {
  createContext,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Link } from "react-router-dom";
import { Icon } from "./icons";
import { useSheetDrag } from "./lib/sheetDrag";
import { FieldLabel, useFocusTrap } from "./ui";

// Taskiem's new look as shared parts (docs/spec/chat-tools.md §2,
// docs/brand/screens.md "The new kit"): built in phase 1 and used first by
// the chat; the rest of the app moves onto them page by page. Styles in
// kit.css, timings in motion.css.

/** Whether a media query holds, following changes. */
export function useMediaQuery(q: string): boolean {
  const get = () =>
    typeof window !== "undefined" && !!window.matchMedia?.(q).matches;
  const [on, setOn] = useState(get);
  useEffect(() => {
    const mq = window.matchMedia?.(q);
    if (!mq) return;
    const f = () => setOn(mq.matches);
    f();
    mq.addEventListener?.("change", f);
    return () => mq.removeEventListener?.("change", f);
  }, [q]);
  return on;
}

/** Whether the person asked for less motion. */
export const reducedMotion = () =>
  typeof window !== "undefined" &&
  !!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;

/** A part that leaves with a little motion: mounted while shown and for
 * `ms` after, `leaving` meanwhile (nothing waits with motion turned down). */
export function usePresence(
  show: boolean,
  ms = 180,
): { mounted: boolean; leaving: boolean } {
  const [mounted, setMounted] = useState(show);
  const [leaving, setLeaving] = useState(false);
  useEffect(() => {
    if (show) {
      setMounted(true);
      setLeaving(false);
      return;
    }
    if (!mounted) return;
    if (reducedMotion()) {
      setMounted(false);
      return;
    }
    setLeaving(true);
    const t = window.setTimeout(() => {
      setMounted(false);
      setLeaving(false);
    }, ms);
    return () => window.clearTimeout(t);
  }, [show]);
  return { mounted, leaving };
}

/** A save, done: the tick draws itself, with a light buzz. */
export function SavedTick({ words = "Saved" }: { words?: string }) {
  useEffect(() => {
    if (!reducedMotion()) navigator.vibrate?.(12);
  }, []);
  return (
    <div className="tk-saved" role="status">
      <svg viewBox="0 0 52 52" aria-hidden="true" className="tk-tick">
        <circle cx="26" cy="26" r="24" />
        <path d="M15 27l7 7 15-16" style={{ ["--len" as string]: 34 }} />
      </svg>
      <span>{words}</span>
    </div>
  );
}

/** A small word in a round pill: "4 left", "Accepted". */
export function Pill({
  tone = "plain",
  children,
}: {
  tone?: "lime" | "warn" | "danger" | "plain";
  children: ReactNode;
}) {
  return <span className={`tk-pill ${tone}`}>{children}</span>;
}

/** Nothing to show yet, said kindly, with what to do. */
export function KitEmpty({
  icon = "info",
  title,
  children,
  action,
}: {
  icon?: string;
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="tk-empty">
      <span className="tk-empty-icon" aria-hidden="true">
        <Icon name={icon} />
      </span>
      <p className="tk-empty-title">{title}</p>
      {children && <p className="tk-empty-line">{children}</p>}
      {action}
    </div>
  );
}

/** Rows shimmering while a list loads. */
export function KitLoading({
  rows = 3,
  label = "Loading…",
}: {
  rows?: number;
  label?: string;
}) {
  return (
    <div className="tk-loading" aria-busy="true">
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }, (_, i) => (
        <span key={i} className="tk-loading-row" aria-hidden="true">
          <span className="tk-shimmer tk-loading-tile" />
          <span className="tk-loading-words">
            <span className="tk-shimmer" />
            <span className="tk-shimmer" />
          </span>
        </span>
      ))}
    </div>
  );
}

/** A field of the new look: the label over a tall, rounded box. */
export function KitField({
  label,
  hint,
  error,
  children,
}: {
  label: string;
  hint?: ReactNode;
  /** What is wrong with what was typed, said under it. */
  error?: string;
  children: ReactNode;
}) {
  const id = useId();
  return (
    <label className="tk-field">
      <span className="tk-field-label" id={id}>
        {label}
      </span>
      <FieldLabel.Provider value={id}>{children}</FieldLabel.Provider>
      {error && (
        <span className="tk-field-error" role="alert">
          {error}
        </span>
      )}
      {hint && <span className="tk-field-hint">{hint}</span>}
    </label>
  );
}

/** A diary line: a change told in the chat as a line, not a card. */
export function DiaryLine({
  to,
  children,
  when,
  fresh,
  more,
  msg,
  time,
}: {
  to?: string;
  children: ReactNode;
  /** "You, 10:42". */
  when: ReactNode;
  /** "10:42": drawn small at the end of the words. */
  time?: string;
  /** Just made: it drops in lit in lime. */
  fresh?: boolean;
  /** "and 2 more changes", with its fold. */
  more?: ReactNode;
  /** The message it is (search results and quotes jump to it). */
  msg?: string;
}) {
  // "Price of Rice: ₦76,000 → ₦78,000": the new value rolls into place.
  const words =
    typeof children === "string" && children.includes(" → ") ? (
      <>
        {children.slice(0, children.lastIndexOf(" → ") + 3)}
        <b className={fresh ? "tk-roll" : undefined}>
          {children.slice(children.lastIndexOf(" → ") + 3)}
        </b>
      </>
    ) : (
      children
    );
  // As drawn (11 December 2026): the tick at the start of the first line,
  // the words left-aligned, the time at their end; a fold's link under the
  // box (a button cannot sit inside the line's link).
  const body = (
    <>
      <Icon name="tick" />
      <span className="tk-diary-words">
        {words}
        {time && (
          <span className="tk-diary-time" aria-hidden="true">
            {time}
          </span>
        )}
      </span>
    </>
  );
  return (
    <div className="tk-diary" data-testid="chat-diary" data-msg={msg}>
      {to ? (
        <Link to={to} className={`tk-diary-pill${fresh ? " tk-land" : ""}`}>
          {body}
        </Link>
      ) : (
        <span className={`tk-diary-pill${fresh ? " tk-land" : ""}`}>
          {body}
        </span>
      )}
      {/* When it was, for a screen reader; the fold's link. */}
      <span className="tk-diary-when">
        <span className="sr-only">{when}</span>
        {more}
      </span>
    </div>
  );
}

/** The steps open inside a sheet, deepest last: each its way back. */
const SheetSteps = createContext<{ add: (back: () => void) => () => void } | null>(
  null,
);

/**
 * A step inside a sheet (a product's sizes over its form, a bill's "paid
 * outside" over the bill): while [open], the sheet's Back (and Esc, and a
 * phone's back) comes back from it first, however deep it is.
 */
export function useSheetStep(open: boolean, back: () => void) {
  const steps = useContext(SheetSteps);
  const latest = useRef(back);
  latest.current = back;
  useEffect(() => {
    if (!open || !steps) return;
    return steps.add(() => latest.current());
  }, [open, steps]);
}

/** What inside a sheet holds it open (a payment being confirmed). */
const SheetHold = createContext<((on: boolean) => () => void) | null>(null);

/**
 * While [busy] (a payment being confirmed inside it), the sheet around it
 * does not close: its ✕, Esc, the veil and pulling it down do nothing, so
 * what is asked is never cut off with its answer lost.
 */
export function useSheetHold(busy: boolean) {
  const hold = useContext(SheetHold);
  useEffect(() => {
    if (!busy || !hold) return;
    return hold(true);
  }, [busy, hold]);
}

/**
 * The sheet a tool opens in, one frame on every screen: up from the bottom
 * on a phone (pulled down to close), a drawer on a tablet, a panel beside
 * the content on a computer, where the page stays usable. From a tile it
 * grows out of the tile (the same shape expands), its content fading in
 * once it has room; it leaves the way it came.
 */
export function Sheet({
  title,
  count,
  from,
  onClose,
  footer,
  testid,
  onBack,
  onOut,
  shut = false,
  headExtra,
  lead,
  sub,
  crumb,
  children,
}: {
  title: string;
  count?: ReactNode;
  /** Where it grows from: the tile or card that opened it. */
  from?: DOMRect | null;
  onClose: () => void;
  footer?: ReactNode;
  testid?: string;
  /** A step back inside the sheet (from a form to its list). */
  onBack?: () => void;
  /** At its top level, the back arrow out to what opened it (a tool's
   * sheet, back to the tools panel). Esc does not take it: Esc closes the
   * sheet and only it. */
  onOut?: () => void;
  /** Closes it, with its motion (after a save). */
  shut?: boolean;
  /** Beside the title: a link to the full page. */
  headExtra?: ReactNode;
  /** Before the title: the business's mark (the Buyer board). */
  lead?: ReactNode;
  /** Under the title: "Your prices · updated today". */
  sub?: ReactNode;
  /** With onBack: the list's name, for a "Products / Jollof rice" head. */
  crumb?: string;
  children: ReactNode;
}) {
  const ref = useRef<HTMLElement>(null);
  const body = useRef<HTMLDivElement>(null);
  const id = useId();
  const docked = useMediaQuery("(min-width: 1200px)");
  const [leaving, setLeaving] = useState(false);
  // Steps open inside it, each its way back (useSheetStep).
  const [steps, setSteps] = useState<Array<() => void>>([]);
  const [stepsCtx] = useState(() => ({
    add: (back: () => void) => {
      setSteps((s) => [...s, back]);
      return () => setSteps((s) => s.filter((b) => b !== back));
    },
  }));
  // Back: out of the deepest step, else the sheet's own (form to list).
  const inner = steps.length ? steps[steps.length - 1] : onBack;
  const back = inner ?? onOut;
  // Pulled up, the sheet takes the whole screen; down again, its own height.
  const [full, setFull] = useState(false);
  // Opened from a tile or a card: it grows out of it, and that is its one
  // entrance. The class is in the markup from the first render, so the CSS
  // rise is off before the sheet is measured, and stays off: removing it
  // when the grow ended played the rise again (a sheet that came up twice).
  const [grown] = useState(() => !!from && !reducedMotion());
  const closing = useRef(false);
  // Held open by something asked inside it (useSheetHold).
  const holds = useRef(0);
  const [holdCtx] = useState(() => () => {
    holds.current++;
    return () => {
      holds.current--;
    };
  });
  const [canClose] = useState(() => () => holds.current === 0);
  // Leaves with its motion, then is gone (at once with motion turned down).
  const close = () => {
    if (closing.current || holds.current > 0) return;
    closing.current = true;
    if (reducedMotion()) return onClose();
    setLeaving(true);
    window.setTimeout(onClose, 260);
  };
  // A step inside (a list to its form and back) keeps the focus in the
  // sheet: what was tapped is gone, and Esc must still reach it.
  useEffect(() => {
    const el = ref.current;
    if (el && !el.contains(document.activeElement))
      el.focus({ preventScroll: true });
  }, [title]);
  // Esc steps back from a form to its list, then closes the sheet only.
  const escape = () => (holds.current > 0 ? undefined : inner ? inner() : close());
  useFocusTrap(ref, !docked, escape);
  useEffect(() => {
    if (shut) close();
  }, [shut]);
  const drag = useSheetDrag(ref, onClose, full, setFull, canClose);
  // On a computer the page makes room for the panel beside it.
  useEffect(() => {
    document.documentElement.classList.add("tk-sheet-open");
    return () => document.documentElement.classList.remove("tk-sheet-open");
  }, []);
  // Grows out of what opened it.
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || !from || !grown || typeof el.animate !== "function") return;
    const to = el.getBoundingClientRect();
    if (!to.width || !to.height) return;
    const sx = from.width / to.width;
    const sy = from.height / to.height;
    const dx = from.left - to.left;
    const dy = from.top - to.top;
    el.animate(
      [
        {
          transformOrigin: "0 0",
          transform: `translate(${dx}px, ${dy}px) scale(${sx}, ${sy})`,
          borderRadius: "16px",
        },
        { transformOrigin: "0 0", transform: "none" },
      ],
      { duration: 360, easing: "cubic-bezier(0.2, 0.9, 0.2, 1)" },
    );
    body.current?.animate(
      [{ opacity: 0 }, { opacity: 0, offset: 0.55 }, { opacity: 1 }],
      { duration: 420, easing: "ease-out" },
    );
  }, []);
  return (
    <>
      {!docked && (
        <div
          className={`tk-veil${leaving ? " leaving" : ""}`}
          onMouseDown={close}
          aria-hidden="true"
        />
      )}
      <section
        ref={ref}
        className={`tk-sheet${docked ? " docked" : ""}${full ? " full" : ""}${grown ? " tk-grown" : ""}${leaving ? " leaving" : ""}`}
        role="dialog"
        aria-modal={!docked}
        aria-labelledby={id}
        tabIndex={-1}
        data-testid={testid}
        onKeyDown={(e) => {
          // Esc steps back from a form to its list, then closes the
          // sheet only, not what is under it.
          // (With the focus held, the trap hears Esc; docked, this does.)
          if (e.key === "Escape" && docked) {
            e.preventDefault();
            escape();
          }
        }}
      >
        <div className="tk-sheet-grab" aria-hidden="true" {...drag} />
        <div ref={body} className="tk-sheet-body">
          <div className={`tk-sheet-head${back && crumb && !steps.length ? " crumbed" : ""}`}>
            {back && (!crumb || steps.length > 0) && (
              <button
                type="button"
                className="tk-round tk-back"
                aria-label="Back"
                onClick={() => holds.current === 0 && back()}
              >
                <Icon name="back" />
              </button>
            )}
            {back && crumb && !steps.length && (
              // Where you are, as the boards draw it: "Products / Jollof
              // rice", the first word the way back.
              <button type="button" className="tk-crumb-back" onClick={() => holds.current === 0 && back()}>
                {crumb}
                <span className="sr-only">: back to the list</span>
              </button>
            )}
            {lead}
            <div className="tk-sheet-titles">
              <h2 id={id}>
                {title}
                {count !== undefined && (
                  <span className="tk-sheet-count">{count}</span>
                )}
              </h2>
              {sub && <span className="tk-sheet-sub">{sub}</span>}
            </div>
            {headExtra}
            <button
              type="button"
              className="tk-round"
              aria-label={docked ? "Close panel" : "Close"}
              onClick={close}
            >
              <Icon name="close" />
            </button>
          </div>
          <SheetSteps.Provider value={stepsCtx}>
            <SheetHold.Provider value={holdCtx}>
              {children}
              {footer && <div className="tk-sheet-foot">{footer}</div>}
            </SheetHold.Provider>
          </SheetSteps.Provider>
        </div>
      </section>
    </>
  );
}

/** One choice of a filters sheet: its key, its name, and how many are in
 * it when the server says (Explore's categories). */
export interface FilterChoice {
  key: string;
  name: string;
  n?: number;
}

/** "1 business", "12 businesses". */
export const businessesWords = (n: number) => (n === 1 ? "1 business" : `${n} businesses`);

/** Filters (docs/spec/mobile-app-look.md, "Filters"): the Filters button,
 * with how many are on, under the search; the filters chosen as chips,
 * each with ✕ that takes it off; and Clear when onClear is given
 * (everything back: the words and the area too where the page has them).
 * The app's TkFilterBar (mobile/lib/kit/filters.dart). */
export function FilterBar({
  chosen,
  onOpen,
  onRemove,
  onClear,
  testid = "filters",
}: {
  chosen: { key: string; name: string }[];
  onOpen?: () => void;
  onRemove: (key: string) => void;
  onClear?: () => void;
  testid?: string;
}) {
  const n = chosen.length;
  return (
    <div className="tk-filters" data-testid={testid}>
      <div className="tk-filters-row">
        <button
          type="button"
          className="tk-filters-open"
          disabled={!onOpen}
          aria-haspopup="dialog"
          onClick={onOpen}
          data-testid={`${testid}-open`}
        >
          <Icon name="filter" />
          Filters
          {n > 0 && " "}
          {n > 0 && <span className="tk-filters-n">{n}</span>}
          {/* Read as "Filters all categories" or "Filters 2 on". */}
          <span className="sr-only">{n === 0 ? "all categories" : "on"}</span>
        </button>
        {onClear && (
          <button type="button" className="tk-filters-clear" aria-label="Clear the search and filters" onClick={onClear} data-testid={`${testid}-clear`}>
            Clear
          </button>
        )}
      </div>
      {n > 0 && (
        <ul className="tk-filters-on" aria-label="Filters on">
          {chosen.map((c) => (
            <li key={c.key}>
              <button type="button" className="tk-filter-chip" aria-label={`Remove ${c.name}`} onClick={() => onRemove(c.key)}>
                {c.name}
                <Icon name="close" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

/** The filters sheet: every choice as a row with a tick, several at once
 * (none is every one), Clear all, and the main button. onDone has the keys
 * ticked, in the list's order, once the sheet has gone. The app's
 * pickFilters. */
export function FilterSheet({
  choices,
  chosen,
  onDone,
  onClose,
  title = "Filters",
  section = "Categories",
  action = "Show businesses",
  testid = "filters-sheet",
}: {
  choices: FilterChoice[];
  chosen: string[];
  onDone: (keys: string[]) => void;
  onClose: () => void;
  title?: string;
  section?: string;
  action?: string;
  testid?: string;
}) {
  const [picked, setPicked] = useState<string[]>(chosen);
  const [done, setDone] = useState<string[] | null>(null);
  const n = picked.length;
  const flip = (key: string) => setPicked((p) => (p.includes(key) ? p.filter((k) => k !== key) : [...p, key]));
  return (
    <Sheet
      title={title}
      sub={n === 0 ? "All categories" : `${n} chosen`}
      onClose={() => (done ? onDone(done) : onClose())}
      shut={done !== null}
      testid={testid}
      footer={
        <div className="tk-filters-foot">
          <button type="button" className="tk-filters-clearall" disabled={n === 0} onClick={() => setPicked([])} data-testid={`${testid}-clear`}>
            Clear all
          </button>
          <button
            type="button"
            className="tk-cta"
            onClick={() => setDone(choices.filter((c) => picked.includes(c.key)).map((c) => c.key))}
            data-testid={`${testid}-done`}
          >
            {action}
          </button>
        </div>
      }
    >
      <h3 className="tk-filters-section">{section}</h3>
      <ul className="tk-filter-rows" aria-label={section}>
        {choices.map((c) => {
          const on = picked.includes(c.key);
          return (
            <li key={c.key}>
              <button type="button" className="tk-filter-row" aria-pressed={on} onClick={() => flip(c.key)} data-testid={`${testid}-${c.key}`}>
                <span className="tk-filter-row-words">
                  <span className="tk-filter-row-name">{c.name}</span>
                  {c.n !== undefined && <span className="tk-filter-row-n">{businessesWords(c.n)}</span>}
                </span>
                <span className="tk-filter-tick" aria-hidden="true">
                  {on && <Icon name="check" />}
                </span>
              </button>
            </li>
          );
        })}
      </ul>
    </Sheet>
  );
}
