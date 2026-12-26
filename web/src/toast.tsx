import { useEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";

/**
 * Messages after an action (no-technical-steps N12): "Saved", "Published",
 * or an error the person cannot see where it happened. One Toaster is
 * mounted in the shell; anything calls toast().
 *
 * The notice is a small dark pill at the bottom centre, as a phone's own
 * (WhatsApp, iOS, a bank's app): one at a time, a new one taking the
 * place of the one showing. It goes by itself (TOAST_MS, an error
 * ERROR_TOAST_MS), waits while the pointer rests on it or it has the
 * focus, and goes at once with Escape, a swipe down or sideways on a
 * touch screen, or a tap. It draws no ×: its Dismiss button covers the
 * pill unseen, for the keyboard and screen readers.
 */

export type ToastKind = "success" | "error" | "info";

export interface Toast {
  id: number;
  kind: ToastKind;
  text: string;
  /** An element to scroll to ("Show me"): the error's own box. */
  target?: string;
  /** A link to follow. */
  href?: string;
  linkText?: string;
}

/** How long a success or info message stays. */
export const TOAST_MS = 3000;
/** How long an error stays: longer, to be read. */
export const ERROR_TOAST_MS = 6000;
/** Once the pointer or the focus lets it go, it stays at least this long. */
export const RESUME_MIN_MS = 1000;
/** The fade out, before it is taken from the page. */
export const LEAVE_MS = 220;

/** How long a message of this kind stays. */
export function toastMs(kind: ToastKind): number {
  return kind === "error" ? ERROR_TOAST_MS : TOAST_MS;
}

let push: ((t: Omit<Toast, "id">) => void) | null = null;
let drop: ((text: string) => void) | null = null;
let seq = 0;

/** Takes a message away before its time (one that is no longer true). */
export function untoast(text: string) {
  drop?.(text);
}

/** Shows a message; nothing when no Toaster is mounted (tests, the embed). */
export function toast(text: string, kind: ToastKind = "success", extra: Partial<Pick<Toast, "target" | "href" | "linkText">> = {}) {
  push?.({ text, kind, ...extra });
}

export interface NoticeState {
  /** The notice on screen, or none. */
  shown: Toast | null;
  /** It is fading out. */
  leaving: boolean;
}

/** Why a notice waits: the pointer on it, the focus in it, a finger on it. */
export type Hold = "hover" | "focus" | "touch";

/**
 * The one notice on screen and its time, apart from React so it can be
 * tested: show() replaces what is showing, hold()/release() pause and
 * resume its time, dismiss() fades it out.
 */
export class Notices {
  state: NoticeState = { shown: null, leaving: false };
  private timer: ReturnType<typeof setTimeout> | null = null;
  private leaveTimer: ReturnType<typeof setTimeout> | null = null;
  private remaining = 0;
  private started = 0;
  private holds = new Set<Hold>();

  constructor(private readonly onChange: (s: NoticeState) => void = () => {}) {}

  /** Shows t in place of whatever is showing, for its kind's time. */
  show(t: Toast) {
    this.clear();
    this.holds.clear();
    this.remaining = toastMs(t.kind);
    this.set({ shown: t, leaving: false });
    this.run();
  }

  /** Pauses its time (the first hold does; the others add to it). */
  hold(why: Hold) {
    if (!this.state.shown || this.state.leaving) return;
    if (this.holds.size === 0 && this.timer) {
      this.remaining -= Date.now() - this.started;
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.holds.add(why);
  }

  /** Lets go of a hold; with none left, its time runs on (a second at least). */
  release(why: Hold) {
    if (!this.holds.delete(why) || this.holds.size > 0) return;
    if (!this.state.shown || this.state.leaving || this.timer) return;
    this.remaining = Math.max(this.remaining, RESUME_MIN_MS);
    this.run();
  }

  /** Fades it out (only that one, when id is given). */
  dismiss(id?: number) {
    const t = this.state.shown;
    if (!t || this.state.leaving || (id !== undefined && t.id !== id)) return;
    this.clear();
    this.holds.clear();
    this.set({ shown: t, leaving: true });
    this.leaveTimer = setTimeout(() => {
      this.leaveTimer = null;
      this.set({ shown: null, leaving: false });
    }, LEAVE_MS);
  }

  /** Takes it away when it says text (it is no longer true). */
  drop(text: string) {
    if (this.state.shown?.text === text) this.dismiss();
  }

  /** Whether its time is paused. */
  get held(): boolean {
    return this.holds.size > 0;
  }

  /** Stops every timer (the Toaster goes). */
  stop() {
    this.clear();
  }

  private run() {
    this.started = Date.now();
    this.timer = setTimeout(() => {
      this.timer = null;
      this.dismiss();
    }, this.remaining);
  }

  private clear() {
    if (this.timer) clearTimeout(this.timer);
    if (this.leaveTimer) clearTimeout(this.leaveTimer);
    this.timer = null;
    this.leaveTimer = null;
  }

  private set(s: NoticeState) {
    this.state = s;
    this.onChange(s);
  }
}

/**
 * Whether Escape takes the notice away: always from inside it; from
 * elsewhere only when nothing else answers Escape (a dialog or menu open,
 * words being typed, or a handler that has taken the key already).
 */
export function escapeDismisses(
  e: { key: string; defaultPrevented: boolean },
  where: { inToast: boolean; dialogOpen: boolean; typing: boolean },
): boolean {
  if (e.key !== "Escape") return false;
  if (where.inToast) return true;
  return !e.defaultPrevented && !where.dialogOpen && !where.typing;
}

/** A swipe far enough down or sideways takes it away. */
export function swipeDismisses(dx: number, dy: number): boolean {
  return dy > 36 || Math.abs(dx) > 64;
}

function typing(el: Element | null): boolean {
  if (!(el instanceof HTMLElement)) return false;
  return el.isContentEditable || el.tagName === "TEXTAREA" || el.tagName === "SELECT" || (el.tagName === "INPUT" && (el as HTMLInputElement).type !== "checkbox" && (el as HTMLInputElement).type !== "radio");
}

export function Toaster() {
  const [state, setState] = useState<NoticeState>({ shown: null, leaving: false });
  const notices = useRef<Notices | null>(null);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const n = new Notices(setState);
    notices.current = n;
    push = (t) => n.show({ ...t, id: ++seq });
    drop = (text) => n.drop(text);
    return () => {
      push = null;
      drop = null;
      n.stop();
      notices.current = null;
    };
  }, []);
  const live = !!state.shown && !state.leaving;
  useEffect(() => {
    if (!live) return;
    const onKey = (e: KeyboardEvent) => {
      const active = document.activeElement;
      const where = {
        inToast: !!active && !!box.current?.contains(active),
        dialogOpen: !!document.querySelector('[role="dialog"], [role="alertdialog"], dialog[open], [role="menu"], [role="listbox"]'),
        typing: typing(active),
      };
      if (escapeDismisses(e, where)) notices.current?.dismiss();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [live]);
  const t = state.shown;
  return (
    <div className="toasts" ref={box} aria-live="polite" aria-atomic="false">
      {t && <Notice key={t.id} t={t} leaving={state.leaving} notices={notices} />}
    </div>
  );
}

function Notice({ t, leaving, notices }: { t: Toast; leaving: boolean; notices: { current: Notices | null } }) {
  const el = useRef<HTMLDivElement>(null);
  const drag = useRef<{ id: number; x: number; y: number; dx: number; dy: number } | null>(null);
  const [swiped, setSwiped] = useState(false);
  const close = () => notices.current?.dismiss(t.id);
  const place = (dx: number, dy: number, fade: number) => {
    if (!el.current) return;
    el.current.style.transform = dx || dy ? `translate(${dx}px, ${dy}px)` : "";
    el.current.style.opacity = fade < 1 ? String(fade) : "";
  };
  const down = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (e.pointerType !== "touch" || leaving) return;
    drag.current = { id: e.pointerId, x: e.clientX, y: e.clientY, dx: 0, dy: 0 };
    notices.current?.hold("touch");
  };
  const move = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (e.pointerType === "mouse") {
      // Only a real move: Chrome sends one with no movement when the page
      // changes under a resting pointer, and that is no one reading it.
      if (e.movementX || e.movementY) notices.current?.hold("hover");
      return;
    }
    const d = drag.current;
    if (!d || d.id !== e.pointerId) return;
    d.dx = e.clientX - d.x;
    // Down follows the finger; up gives a little, as a held thing would.
    const raw = e.clientY - d.y;
    d.dy = raw > 0 ? raw : raw / 4;
    if (Math.abs(d.dx) > 4 || Math.abs(d.dy) > 4) el.current?.setPointerCapture?.(e.pointerId);
    place(d.dx, d.dy, 1 - Math.min(0.6, Math.max(Math.abs(d.dx) / 200, Math.max(d.dy, 0) / 120)));
  };
  const up = (e: ReactPointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d || d.id !== e.pointerId) return;
    drag.current = null;
    notices.current?.release("touch");
    if (swipeDismisses(d.dx, d.dy)) {
      setSwiped(true);
      const far = Math.abs(d.dx) > Math.max(d.dy, 0) ? Math.sign(d.dx) * 320 : 0;
      place(far || d.dx, far ? d.dy : d.dy + 80, 0);
      close();
    } else {
      place(0, 0, 1);
    }
  };
  return (
    <div
      ref={el}
      className={`toast toast-${t.kind}${leaving ? " leaving" : ""}${swiped ? " swiped" : ""}`}
      // The region is live: a success needs no role of its own (and so
      // never clashes with a page's own status line); an error is an alert.
      role={t.kind === "error" ? "alert" : undefined}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
      onPointerLeave={(e) => e.pointerType === "mouse" && notices.current?.release("hover")}
      onFocus={() => notices.current?.hold("focus")}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) notices.current?.release("focus");
      }}
    >
      {/* Unseen, over the whole pill: a tap takes it away, and the keyboard
          and screen readers have their Dismiss. */}
      <button type="button" className="toast-dismiss" aria-label="Dismiss" onClick={close} />
      {t.kind === "error" && (
        <svg className="toast-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
          <path className="toast-icon-sign" d="M10.3 4.2a2 2 0 013.4 0l7.9 13.6a2 2 0 01-1.7 3H4.1a2 2 0 01-1.7-3z" />
          <path className="toast-icon-mark" d="M12 9.5v4.5M12 17.2v.1" />
        </svg>
      )}
      <span className="toast-text">{t.text}</span>
      {t.target && (
        <button
          type="button"
          className="toast-action"
          onClick={() => {
            document.getElementById(t.target ?? "")?.scrollIntoView({ behavior: "smooth", block: "center" });
            close();
          }}
        >
          Show me
        </button>
      )}
      {t.href && (
        <a className="toast-action" href={t.href} onClick={close}>
          {t.linkText ?? "Open"}
        </a>
      )}
    </div>
  );
}

/** Whether an element is on screen now. */
export function onScreen(id: string): boolean {
  const el = document.getElementById(id);
  if (!el) return false;
  const r = el.getBoundingClientRect();
  return r.bottom > 0 && r.top < window.innerHeight && r.width > 0;
}
