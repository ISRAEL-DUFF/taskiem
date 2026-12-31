import { createContext, useCallback, useContext, useEffect, useId, useRef, useState, type InputHTMLAttributes, type ReactNode, type RefObject } from "react";
import { Link } from "react-router-dom";
import { onScreen, toast } from "./toast";
import { ApiError } from "./api";
import { Icon } from "./icons";
import { faceClass, faceLetters, titleClass } from "./lib/face";
import { redact, statusWords } from "./lib/timeline";
import { whenWords } from "./lib/time";
import { useSheetDrag } from "./lib/sheetDrag";

/** Loads data, reloads on demand, and optionally polls while `poll` is true. */
export function useLoad<T>(load: () => Promise<T>, deps: unknown[], poll = false): { data: T | undefined; error: unknown; reload: () => void } {
  const [data, setData] = useState<T>();
  const [error, setError] = useState<unknown>();
  const [tick, setTick] = useState(0);
  const fn = useRef(load);
  fn.current = load;
  useEffect(() => {
    let live = true;
    fn.current().then(
      (d) => {
        if (live) {
          setData(d);
          setError(undefined);
        }
      },
      (e: unknown) => live && setError(e),
    );
    return () => {
      live = false;
    };
  }, [...deps, tick]);
  useEffect(() => {
    if (!poll) return;
    const t = setInterval(() => setTick((n) => n + 1), 2000);
    return () => clearInterval(t);
  }, [poll]);
  return { data, error, reload: useCallback(() => setTick((n) => n + 1), []) };
}

/** Where each action's error is shown, for a toast's Show me. */
const anchors = new WeakMap<object, string>();

/** An error's text for people. */
export function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

/** A refusal in words: the server names the permission missing ("requires invoice.read"), which says nothing to the person reading. */
function plainRefusal(e: ApiError | null, error: unknown): string {
  if (e?.status === 403 && /^requires [a-z_]+\.[a-z_]+/.test(e.message)) return "You do not have access to this. An owner can give it to you, under Team.";
  return e ? e.message : error instanceof Error ? error.message : String(error);
}

export function ErrorBox({ error }: { error: unknown }) {
  if (!error) return null;
  const e = error instanceof ApiError ? error : null;
  const msg = plainRefusal(e, error);
  return (
    <div className="error" role="alert" id={typeof error === "object" ? anchors.get(error) : undefined}>
      {msg}
      {e && e.problems.length > 0 && (
        <ul>
          {e.problems.map((p, i) => (
            <li key={i}>{typeof p === "string" ? p : (p.plain ?? `${p.path}: ${p.message}`)}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

export function Badge({ value }: { value: string }) {
  return <span className={`badge ${value}`}>{statusWords(value)}</span>;
}

export function Json({ value }: { value: unknown }) {
  if (value === undefined) return <span className="hint">—</span>;
  return <pre>{JSON.stringify(redact(value), null, 2)}</pre>;
}

/** A labelled field. data-technical marks one an owner meets only under
 * Advanced (no-technical-steps N5: the gate's word test leaves it out). */
export function Field({ label, hint, children }: { label: string; hint?: ReactNode; children: ReactNode; "data-technical"?: boolean }) {
  const id = useId();
  return (
    <label className="field">
      <span id={id}>{label}</span>
      <FieldLabel.Provider value={id}>{children}</FieldLabel.Provider>
      {hint && <div className="hint">{hint}</div>}
    </label>
  );
}

/** A named setting whose control holds buttons of its own (rules, a list to
 * add to): not a label, which would pass a press on the name to the first
 * button, and read the whole setting out as its name. */
export function FieldGroup({ label, hint, children }: { label: string; hint?: ReactNode; children: ReactNode }) {
  const id = useId();
  return (
    <div className="field-group" role="group" aria-labelledby={id}>
      <span id={id}>{label}</span>
      {children}
      {hint && <div className="hint">{hint}</div>}
    </div>
  );
}

/** The id of the label text of the field an input is in (Field, KitField):
 * a control with a button beside it (PasswordInput) is named by that text
 * alone, not by the label's whole content. */
export const FieldLabel = createContext<string | undefined>(undefined);

/** A password or secret box (a key, a token) with an eye at its end, so
 * what was typed can be checked before it is sent (sign-up above all). The
 * eye only switches `type` between password and text: the value and the
 * autocomplete stay. Hidden again when the form is sent, so a browser never
 * offers to keep it as plain text. `what` names it for a screen reader:
 * "Show password", "Show key", and says whether it is pressed. */
export function PasswordInput({ what = "password", ...props }: Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & { what?: string }) {
  const [shown, setShown] = useState(false);
  const labelId = useContext(FieldLabel);
  const id = useId();
  const box = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const form = box.current?.form;
    if (!form) return;
    const hide = () => setShown(false);
    form.addEventListener("submit", hide);
    return () => form.removeEventListener("submit", hide);
  }, []);
  const words = `${shown ? "Hide" : "Show"} ${what}`;
  return (
    <span className="pw-box">
      <input
        {...props}
        ref={box}
        id={props.id ?? id}
        type={shown ? "text" : "password"}
        aria-labelledby={props["aria-label"] ? props["aria-labelledby"] : (props["aria-labelledby"] ?? labelId)}
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
      />
      <button
        type="button"
        className="pw-toggle"
        aria-controls={props.id ?? id}
        aria-pressed={shown}
        title={words}
        disabled={props.disabled}
        onClick={(e) => {
          // A click inside the field's label would otherwise focus the box
          // after the button: keep the press on the button.
          e.preventDefault();
          setShown((v) => !v);
        }}
      >
        <Icon name={shown ? "eye-off" : "eye"} />
        {/* Its name in words, not aria-label: a label search for the box
            ("Password") must still find the box alone. */}
        <span className="sr-only">{words}</span>
      </button>
    </span>
  );
}

const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/** The elements Tab reaches inside `box`, in order. */
export function focusables(box: HTMLElement): HTMLElement[] {
  return Array.from(box.querySelectorAll<HTMLElement>(FOCUSABLE)).filter((el) => el.getClientRects().length > 0);
}

/** Keeps Tab inside `box` while it is open, closes on Escape, and gives
 * focus back to whatever had it before when it closes. `top` says whether
 * this box is the one on top (a modal opened from a modal owns the keys). */
export function useFocusTrap(ref: RefObject<HTMLElement | null>, open: boolean, onClose: () => void, top: () => boolean = () => true) {
  const close = useRef(onClose);
  close.current = onClose;
  const isTop = useRef(top);
  isTop.current = top;
  // What had focus when this first rendered: by the time the effect runs, an
  // autoFocus field inside the box may already have taken it.
  const [atMount] = useState(() => (document.activeElement instanceof HTMLElement ? document.activeElement : null));
  useEffect(() => {
    const box = ref.current;
    if (!open || !box) return;
    const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const opener = active && box.contains(active) ? atMount : active;
    // An autoFocus field inside keeps focus; otherwise the first field, or the box.
    if (!box.contains(document.activeElement)) {
      const fields = focusables(box);
      (fields.find((el) => el.matches("input, select, textarea")) ?? box).focus();
    }
    const onKey = (e: KeyboardEvent) => {
      if (!isTop.current()) return;
      if (e.key === "Escape") {
        e.stopPropagation();
        close.current();
        return;
      }
      if (e.key !== "Tab") return;
      const f = focusables(box);
      const first = f[0];
      const last = f[f.length - 1];
      if (!first || !last) {
        e.preventDefault();
        return;
      }
      const at = document.activeElement;
      if (!box.contains(at)) {
        e.preventDefault();
        first.focus();
      } else if (e.shiftKey && (at === first || at === box)) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && at === last) {
        e.preventDefault();
        first.focus();
      }
    };
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      if (opener?.isConnected) opener.focus();
    };
  }, [ref, open, atMount]);
}

export function Modal({ title, onClose, children, hold = false }: { title: string; onClose: () => void; children: ReactNode; hold?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  const id = useId();
  // Held (what it sends is on its way): Esc, a tap outside and a pull do
  // not close it, so nothing is sent twice.
  const held = useRef(hold);
  held.current = hold;
  // Closed from inside (Esc, a tap outside, pulled down): it leaves with
  // its motion first. Its own buttons close it at once, as they decide.
  const [leaving, setLeaving] = useState(false);
  const shut = () => {
    if (leaving || held.current) return;
    if (window.matchMedia?.("(prefers-reduced-motion: reduce)").matches) return onClose();
    setLeaving(true);
    window.setTimeout(onClose, 200);
  };
  // A modal opened from inside this one is on top and owns the keys.
  useFocusTrap(ref, true, shut, () => !ref.current?.querySelector(".modal"));
  const drag = useSheetDrag(ref, onClose, false, undefined, () => !held.current);
  // Only a dialog without fields can be pulled down to close: one being
  // filled in is never thrown away by a slip of the thumb.
  const [fields, setFields] = useState(true);
  useEffect(() => setFields(!!ref.current?.querySelector('input:not([type="hidden"]), textarea, select')), []);
  return (
    <div className={`modal-backdrop${leaving ? " leaving" : ""}`} onMouseDown={(e) => e.target === e.currentTarget && shut()}>
      <div className={`modal${leaving ? " leaving" : ""}`} role="dialog" aria-modal="true" aria-labelledby={id} tabIndex={-1} ref={ref}>
        {!fields && <div className="modal-grab" aria-hidden="true" {...drag} />}
        <h2 id={id} style={{ marginTop: 0 }}>
          {title}
        </h2>
        {children}
      </div>
    </div>
  );
}

/** On narrow screens wide tables scroll sideways inside themselves (see
 * styles.css); a table that does is made focusable so the keyboard can
 * scroll it too. Watches `box` for tables coming and going. */
export function useScrollableTables(box: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const root = box.current;
    if (!root) return;
    let frame = 0;
    const mark = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        for (const t of Array.from(root.querySelectorAll<HTMLTableElement>("table"))) {
          const scrolls = t.scrollWidth > t.clientWidth + 1;
          if (scrolls && !t.hasAttribute("tabindex")) t.setAttribute("tabindex", "0");
          else if (!scrolls && t.getAttribute("tabindex") === "0") t.removeAttribute("tabindex");
        }
      });
    };
    // A table widens when rows are added, when text in a cell changes in
    // place (React updates text nodes without adding any), and when the
    // page's font finishes loading: each is checked again.
    const watch = new MutationObserver(mark);
    watch.observe(root, { childList: true, characterData: true, subtree: true });
    const sizes = typeof ResizeObserver === "function" ? new ResizeObserver(mark) : null;
    sizes?.observe(root);
    window.addEventListener("resize", mark);
    void document.fonts?.ready.then(mark);
    mark();
    return () => {
      cancelAnimationFrame(frame);
      watch.disconnect();
      sizes?.disconnect();
      window.removeEventListener("resize", mark);
    };
  }, [box]);
}

/** A page's title, a one-line description of what it is for, and its main
 * actions. On phones the description folds behind an "About this page"
 * button so the page opens on what it shows. */
export function PageHeader({ title, description, actions }: { title: ReactNode; description?: ReactNode; actions?: ReactNode }) {
  const [about, setAbout] = useState(false);
  const id = useId();
  return (
    <div className="page-header">
      <div className="page-heading">
        <h1 className={titleClass(title)}>{title}</h1>
        {description && (
          <>
            <button type="button" className="about-page" aria-label="About this page" aria-expanded={about} aria-controls={id} onClick={() => setAbout(!about)}>
              <Icon name="info" />
            </button>
            <p className={about ? "page-desc open" : "page-desc"} id={id}>
              {description}
            </p>
          </>
        )}
      </div>
      {actions && <div className="page-actions">{actions}</div>}
    </div>
  );
}

/** A list of rows that each open something, as on Home (the mockups):
 * an icon on a tint, a title with a line under it, figures on the right. */
export function Items({ label, two, children }: { label?: string; /** Rows that each want an answer: two across on a wide window (desk.css). */ two?: boolean; children: ReactNode }) {
  return (
    <ul className={two ? "items items-two" : "items"} aria-label={label}>
      {children}
    </ul>
  );
}

/** One row of Items. `tone` tints the icon: warn (amber), danger, ok, info, or the brand's.
 * `side` sits at the end of the title line (an amount, a time); `sideSub` under the text (a status). */
export function Item({ to, icon, letter, face, tone, title, sub, side, sideSub, extra, testid, className, current }: {
  to: string;
  icon: string;
  /** A short word in the icon's place (a position: 1st). */
  letter?: string;
  /** Whose the row is: their letters on their colour, in the icon's place. */
  face?: string;
  tone?: "warn" | "danger" | "ok" | "info" | "muted";
  title: ReactNode;
  sub?: ReactNode;
  side?: ReactNode;
  sideSub?: ReactNode;
  extra?: ReactNode;
  testid?: string;
  className?: string;
  /** This row is the one open beside the list (frame.tsx, Split). */
  current?: boolean;
}) {
  return (
    <li className={className} data-testid={testid}>
      <Link className="item" to={to} aria-current={current ? "true" : undefined}>
        <span className={(tone && !face ? `list-icon ${tone}` : "list-icon") + (face ? ` ${faceClass(face)}` : letter ? " word" : "")} aria-hidden={face || letter ? true : undefined}>
          {face ? faceLetters(face) : (letter ?? <Icon name={icon} />)}
        </span>
        <span className="grow">
          <span className="item-top">
            <span className="title">{title}</span>
            {side && <span className="item-figure">{side}</span>}
          </span>
          {sub && <span className="sub">{sub}</span>}
          {extra}
          {sideSub && <span className="item-tag">{sideSub}</span>}
        </span>
        <Icon name="chevron" className="go" />
      </Link>
    </li>
  );
}

/** One row of Items with its own buttons instead of a link (a member, a
 * channel, a key): an icon or a letter on a tint, a title with something
 * at its end, lines under it, and the actions under those. */
export function Row({ icon, letter, thing, word, image, tone, title, side, sub, children, testid, className, attrs }: {
  icon?: string;
  /** Whose the row is: a person's or a business's name, shown as its letters on its colour. */
  letter?: string;
  /** The letters are of something sold or kept, not of someone: a square, not a round. */
  thing?: boolean;
  /** A short word in the icon's place (a position: 1st). */
  word?: string;
  /** A photo, in the icon's place (an item's picture). */
  image?: string;
  tone?: "warn" | "danger" | "ok" | "info" | "muted";
  title: ReactNode;
  side?: ReactNode;
  sub?: ReactNode;
  children?: ReactNode;
  testid?: string;
  className?: string;
  /** More attributes for the row, such as data-status for tests. */
  attrs?: Record<string, string>;
}) {
  return (
    <li className={className ? `act-row ${className}` : "act-row"} data-testid={testid} {...attrs}>
      <span className={(tone && (image || word || !letter) ? `list-icon ${tone}` : "list-icon") + (word ? " word" : letter && !image ? ` ${faceClass(letter, thing)}` : thing ? " thing" : "")} aria-hidden="true">
        {image ? <RowImage src={image} fallback={icon ?? "more"} /> : word ? word : letter ? faceLetters(letter) : <Icon name={icon ?? "more"} />}
      </span>
      <div className="grow">
        <div className="item-top">
          <span className="title">{title}</span>
          {side}
        </div>
        {sub}
        {children && <div className="row-actions">{children}</div>}
      </div>
    </li>
  );
}

/** A row's photo; the icon when it cannot be shown. */
function RowImage({ src, fallback }: { src: string; fallback: string }) {
  const [failed, setFailed] = useState(false);
  useEffect(() => setFailed(false), [src]);
  if (failed) return <Icon name={fallback} />;
  return <img src={src} alt="" loading="lazy" onError={() => setFailed(true)} />;
}

/** What a list shows before it has anything: an icon, one sentence saying
 * what goes here, and the action that adds the first one. */
export function EmptyState({ icon, children, action }: { icon: string; children: ReactNode; action?: ReactNode }) {
  return (
    <div className="empty-state">
      <span className="empty-icon">
        <Icon name={icon} />
      </span>
      <p>{children}</p>
      {action && <div className="empty-action">{action}</div>}
    </div>
  );
}

/** A placeholder in the shape of a list while it loads. */
export function Skeleton({ rows = 4, label = "Loading…" }: { rows?: number; label?: string }) {
  return (
    <div className="skeleton" aria-busy="true">
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="skeleton-row" aria-hidden="true">
          <span />
          <span />
          <span />
        </div>
      ))}
    </div>
  );
}

/** Reloads every 30 seconds while the page is visible, and when the window gets focus again. */
export function useLiveRefresh(reload: () => void) {
  useEffect(() => {
    const every = setInterval(() => document.visibilityState === "visible" && reload(), 30_000);
    const back = () => document.visibilityState === "visible" && reload();
    window.addEventListener("focus", back);
    document.addEventListener("visibilitychange", back);
    return () => {
      clearInterval(every);
      window.removeEventListener("focus", back);
      document.removeEventListener("visibilitychange", back);
    };
  }, [reload]);
}

/** Runs an async action with a busy flag and an error. */
let actionSeq = 0;

/**
 * An action a person starts (save, publish, upload). run(fn, success)
 * says success in a toast ("Saved"), or nothing when it is false (the
 * page shows the result, or moves on). An error is shown where the page
 * puts its ErrorBox, and in a toast too when that box is not on screen,
 * with Show me (no-technical-steps N12).
 */
export function useAction(): {
  busy: boolean;
  error: unknown;
  run: (fn: () => Promise<unknown>, success: string | false) => Promise<boolean>;
  clear: () => void;
} {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [anchor] = useState(() => `action-error-${++actionSeq}`);
  const run = useCallback(
    async (fn: () => Promise<unknown>, success: string | false) => {
      setBusy(true);
      setError(undefined);
      try {
        await fn();
        if (success) toast(success);
        return true;
      } catch (e) {
        if (typeof e === "object" && e !== null) anchors.set(e, anchor);
        setError(e);
        // After the page has drawn the error: toast it if it cannot be seen.
        requestAnimationFrame(() =>
          requestAnimationFrame(() => {
            if (!onScreen(anchor)) toast(errorText(e), "error", document.getElementById(anchor) ? { target: anchor } : {});
          }),
        );
        return false;
      } finally {
        setBusy(false);
      }
    },
    [anchor],
  );
  return { busy, error, run, clear: () => setError(undefined) };
}

/** A JSON text area that reports parse errors and only emits valid values.
 * A page that saves refuses to while onBad says the box is not valid. */
export function JsonInput({ value, onChange, rows = 6, label, onBad, readOnly }: { value: unknown; onChange: (v: unknown) => void; rows?: number; label?: string; onBad?: (bad: boolean) => void; readOnly?: boolean }) {
  const [text, setText] = useState(() => (value === undefined ? "" : JSON.stringify(value, null, 2)));
  const [bad, setBad] = useState(false);
  useEffect(() => onBad?.(bad), [bad, onBad]);
  const last = useRef(value);
  useEffect(() => {
    if (value !== last.current) {
      last.current = value;
      setText(value === undefined ? "" : JSON.stringify(value, null, 2));
      setBad(false);
    }
  }, [value]);
  return (
    <>
      <textarea
        className="mono"
        rows={rows}
        value={text}
        aria-label={label}
        spellCheck={false}
        readOnly={readOnly}
        onChange={(e) => {
          setText(e.target.value);
          if (e.target.value.trim() === "") {
            setBad(false);
            last.current = undefined;
            onChange(undefined);
            return;
          }
          try {
            const v: unknown = JSON.parse(e.target.value);
            setBad(false);
            last.current = v;
            onChange(v);
          } catch {
            setBad(true);
          }
        }}
      />
      {bad && <div className="hint" style={{ color: "var(--danger)" }}>{onBad ? "This is not valid JSON, so it cannot be saved. Look for a missing comma, quote or bracket." : "Not valid JSON yet; the last valid value is kept."}</div>}
    </>
  );
}

/** The clock alone, for a list already told by its days: "14:05". */
export const fmtClock = (s: string) => new Date(s).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });

export const fmtTime = (s: string | null | undefined) => (s ? whenWords(new Date(s)) : "—");

/** A number that counts up to `to` when it first shows, then follows it;
 * no counting for people who ask for less motion. */
const stillMotion = () => typeof window.matchMedia === "function" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

export function useCountUp(to: number, ms = 700): number {
  const [shown, setShown] = useState(() => (stillMotion() ? to : 0));
  const from = useRef<number | null>(null);
  useEffect(() => {
    const still = stillMotion();
    const start = from.current ?? 0;
    from.current = to;
    if (still || start === to) {
      setShown(to);
      return;
    }
    let frame = 0;
    const t0 = performance.now();
    const step = (t: number) => {
      const k = Math.min(1, (t - t0) / ms);
      setShown(Math.round(start + (to - start) * (1 - Math.pow(1 - k, 3))));
      if (k < 1) frame = requestAnimationFrame(step);
    };
    frame = requestAnimationFrame(step);
    return () => cancelAnimationFrame(frame);
  }, [to, ms]);
  return shown;
}
