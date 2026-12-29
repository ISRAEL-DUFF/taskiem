import { useEffect, useLayoutEffect, useId, useRef, useState, type KeyboardEvent as ReactKeyboardEvent, type ReactNode, type RefObject } from "react";
import { Link, useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { useAuth } from "./auth";
import { Bell, type BellCount } from "./Bell";
import { Icon } from "./icons";
import { faceClass, faceLetters } from "./lib/face";
import { useMediaQuery } from "./kit";
import { NEW_PARAM, SPLIT_FROM, asksSearch, newThings, searchKeys } from "./lib/frame";
import { SearchEverything, useSearchActions } from "./pages/SearchEverywhere";
import { toast } from "./toast";
import { Modal } from "./ui";

// The desktop's frame and the parts its pages share
// (docs/spec/web-desktop-redesign.md). Styles in frame.css.

/** The bar over every page on a computer: search, New and the bell. A phone
 * has its own bar; the chat and the workflow builder fill the window. */
export function DeskBar({ bell }: { bell: BellCount & { reload: () => void } }) {
  const { me } = useAuth();
  const [searching, setSearching] = useState(false);
  // An action found is done over the page, once search has closed.
  const act = useSearchActions();
  useEffect(() => {
    if (act.error) toast(act.error, "error");
  }, [act.error]);
  const wide = useMediaQuery("(min-width: 861px)");
  useEffect(() => {
    if (!wide) return;
    const onKey = (e: KeyboardEvent) => {
      if (!asksSearch(e) || e.defaultPrevented) return;
      // The browser's own Ctrl K never opens over a page of ours.
      e.preventDefault();
      // Something is already open and being answered: not over it.
      if (!document.querySelector('[aria-modal="true"]')) setSearching(true);
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [wide]);
  return (
    <>
      <header className="deskbar" data-testid="deskbar">
        <button type="button" className="desk-search" aria-haspopup="dialog" aria-keyshortcuts="Control+K Meta+K" onClick={() => setSearching(true)}>
          <Icon name="search" />
          <span>Search everything</span>
          <kbd aria-hidden="true">{searchKeys(navigator.platform)}</kbd>
        </button>
        <span className="desk-end">
          <NewMenu />
          {me?.user && <Bell count={bell} onChange={bell.reload} />}
        </span>
      </header>
      {searching && wide && <SearchSheet onClose={() => setSearching(false)} onAction={(a) => (setSearching(false), act.pick(a))} />}
      {act.layer}
    </>
  );
}

/** Search over the page: type, go down the results with the arrows, Enter. */
function SearchSheet({ onClose, onAction }: { onClose: () => void; onAction: ReturnType<typeof useSearchActions>["pick"] }) {
  const box = useRef<HTMLDivElement>(null);
  const keys = (e: ReactKeyboardEvent) => {
    if (e.key !== "ArrowDown" && e.key !== "ArrowUp" && e.key !== "Enter") return;
    const el = e.target as HTMLElement;
    const typing = el.matches('input[type="search"]');
    const rows = Array.from(box.current?.querySelectorAll<HTMLElement>(".search-group .item") ?? []);
    const at = rows.indexOf(el);
    if (!typing && at < 0) return;
    if (e.key === "Enter") {
      // From the box, Enter opens the first found; a row answers for itself.
      if (!typing || !rows[0]) return;
      e.preventDefault();
      rows[0].click();
      return;
    }
    e.preventDefault();
    const next = e.key === "ArrowDown" ? at + 1 : at - 1;
    if (next < 0) box.current?.querySelector<HTMLElement>('input[type="search"]')?.focus();
    else rows[Math.min(next, rows.length - 1)]?.focus();
  };
  return (
    <Modal title="Search" onClose={onClose}>
      <div className="search-sheet" ref={box} onKeyDown={keys}>
        <SearchEverything onOpened={onClose} onAction={onAction} />
      </div>
    </Modal>
  );
}

/** New: what this person may make from anywhere. */
function NewMenu() {
  const { me, can } = useAuth();
  const things = newThings(can, me?.areas);
  const [open, setOpen] = useState(false);
  const { pathname, search } = useLocation();
  const wrap = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const id = useId();
  useEffect(() => setOpen(false), [pathname, search]);
  useEffect(() => {
    if (!open) return;
    const links = () => Array.from(wrap.current?.querySelectorAll<HTMLElement>(".new-menu a") ?? []);
    const keys = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
        button.current?.focus();
        return;
      }
      if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
      const all = links();
      const at = all.indexOf(document.activeElement as HTMLElement);
      e.preventDefault();
      all[(at + (e.key === "ArrowDown" ? 1 : -1) + all.length + (at < 0 && e.key === "ArrowUp" ? 1 : 0)) % all.length]?.focus();
    };
    const away = (e: Event) => !wrap.current?.contains(e.target as Node) && setOpen(false);
    document.addEventListener("keydown", keys);
    document.addEventListener("mousedown", away);
    document.addEventListener("focusin", away);
    return () => {
      document.removeEventListener("keydown", keys);
      document.removeEventListener("mousedown", away);
      document.removeEventListener("focusin", away);
    };
  }, [open]);
  if (things.length === 0) return null;
  return (
    <div className="new-wrap" ref={wrap}>
      <button type="button" ref={button} className="desk-new" aria-expanded={open} aria-controls={id} onClick={() => setOpen(!open)}>
        <Icon name="plus" />
        New
      </button>
      <ul id={id} className="new-menu" hidden={!open} aria-label="Make something new">
        {things.map((t) => (
          <li key={t.label}>
            <Link to={t.to}>
              <Icon name={t.icon} />
              <span>
                <strong>{t.label}</strong>
                <span>{t.line}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Opens a page's own form when New sent the person here (?new=sale), once
 * `ready`; the address loses it, so going back or reloading does not ask again. */
export function useNew(what: string, open: () => void, ready = true) {
  const [params, setParams] = useSearchParams();
  const asked = params.get(NEW_PARAM) === what;
  const fn = useRef(open);
  fn.current = open;
  useEffect(() => {
    if (!asked || !ready) return;
    setParams(
      (p) => {
        p.delete(NEW_PARAM);
        return p;
      },
      { replace: true },
    );
    fn.current();
  }, [asked, ready, setParams]);
}

/** Whether a list shows the open one beside it: on a wide window. */
export const useSplit = () => useMediaQuery(SPLIT_FROM);

/** A list, and the one of its rows that is open beside it. The list keeps
 * its place, its filters and what was read; the address is the open one's,
 * so a link and Back work. `closed` is the list's own address; `at` says which
 * is open, when it is not the address's path that does. A row that opens one
 * is an Item, or a link with `split-row` on it. `rest` stands there while
 * nothing is open, so that the list keeps its width as rows open and close. */
export function Split({ head, list, open, rest, label, closed, at, className }: { /** Over both, so that the list is not moved by its tabs wrapping. */ head?: ReactNode; list: ReactNode; open?: ReactNode; rest?: ReactNode; label: string; /** The list's own address. None: one is always open, so it cannot be closed. */ closed?: string; at?: string; className?: string }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const listRef = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLElement>(null);
  // A row opened with the keyboard takes the reader to it; a click leaves
  // them in the list, to open the next.
  const byKey = useRef(false);
  // Before it is painted, so that Esc works from the first moment.
  useLayoutEffect(() => {
    panel.current?.scrollTo?.(0, 0);
    if (byKey.current && open) panel.current?.focus();
    byKey.current = false;
  }, [at ?? pathname]);
  const close = () => {
    const row = listRef.current?.querySelector<HTMLElement>(':is(.item, .split-row)[aria-current="true"]');
    if (closed) navigate(closed);
    row?.focus({ preventScroll: true });
  };
  return (
    <>
      {head}
      <div className={["split", open || rest ? "open" : "", className ?? ""].filter(Boolean).join(" ")}>
        <div className="split-list" ref={listRef} onClickCapture={(e) => (byKey.current = e.detail === 0 && !!(e.target as Element).closest("a.item, a.split-row"))}>
          {list}
        </div>
        {open && (
          <section
            className="split-panel"
            ref={panel}
            aria-label={label}
            tabIndex={-1}
            data-testid="split-panel"
            onKeyDown={(e) => {
              // A half-typed answer is not thrown away by Esc.
              if (e.key !== "Escape" || e.defaultPrevented || (e.target as Element).matches("input:not([type=checkbox], [type=radio]), textarea, select") || document.querySelector('[aria-modal="true"]')) return;
              close();
            }}
          >
            {closed && (
              <button type="button" className="icon-button split-close" aria-label="Close" onClick={close}>
                <Icon name="close" />
              </button>
            )}
            {open}
          </section>
        )}
        {!open && rest && (
          <div className="split-panel split-idle" data-testid="split-idle">
            {rest}
          </div>
        )}
      </div>
    </>
  );
}

/** An area's pages as tabs, in groups with a name each (Money's, the
 * Storefront's), on a computer. A phone has them in one row to slide along. */
export function TabGroups({ label, groups }: { label: string; groups: { name: string; links: ReactNode[] }[] }) {
  const id = useId();
  return (
    <nav className="tabs tab-groups" aria-label={label}>
      {groups.map((g, i) =>
        g.links.some(Boolean) ? (
          <div key={g.name} role="group" aria-labelledby={`${id}-${i}`}>
            <span id={`${id}-${i}`} className="tab-group-name">
              {g.name}
            </span>
            <span className="tab-group-links">{g.links}</span>
          </div>
        ) : null,
      )}
    </nav>
  );
}

/** The parts of a long page, listed beside it: each goes to its part, and
 * the one being read is marked. Read from the page itself, so a part that
 * comes or goes is listed as it is. */
export function SectionIndex({ of }: { of: RefObject<HTMLElement | null> }) {
  const [parts, setParts] = useState<{ id: string; label: string }[]>([]);
  const [at, setAt] = useState("");
  useEffect(() => {
    const box = of.current;
    if (!box) return;
    const heads = () => Array.from(box.children).flatMap((c) => Array.from(c.querySelectorAll<HTMLElement>(":scope > :is(h2, h3)[id], :scope > .toolbar > h2[id], :scope > section > h2[id]")));
    const read = () => {
      const now = heads().map((h) => ({ id: h.id, label: h.textContent ?? "" }));
      setParts((was) => (was.length === now.length && was.every((p, i) => p.id === now[i]?.id && p.label === now[i]?.label) ? was : now));
    };
    const mark = () => {
      const all = heads();
      const line = window.innerHeight * 0.3;
      const end = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4;
      const past = all.filter((h) => h.getBoundingClientRect().top <= line);
      setAt((end ? all[all.length - 1] : (past[past.length - 1] ?? all[0]))?.id ?? "");
    };
    read();
    mark();
    const seen = new MutationObserver(() => {
      read();
      mark();
    });
    seen.observe(box, { childList: true, characterData: true, subtree: true });
    window.addEventListener("scroll", mark, { passive: true });
    return () => {
      seen.disconnect();
      window.removeEventListener("scroll", mark);
    };
  }, [of]);
  return (
    <nav className="section-index" aria-label="On this page">
      {parts.map((p) => (
        <a
          key={p.id}
          href={`#${p.id}`}
          aria-current={p.id === at ? "true" : undefined}
          onClick={(e) => {
            const h = document.getElementById(p.id);
            if (!h || e.metaKey || e.ctrlKey || e.shiftKey) return;
            // No new address: Back goes to the page before, not up this one.
            e.preventDefault();
            h.tabIndex = -1;
            h.focus({ preventScroll: true });
            h.scrollIntoView({ block: "start" });
          }}
        >
          {p.label}
        </a>
      ))}
    </nav>
  );
}

/** A table's column after its first: figures to the right, and the width of
 * the list under which it is left out (with one open beside it). */
export interface RowTableCol {
  label: string;
  num?: boolean;
  under?: 560 | 700 | 860;
}

/** A list of people or things with figures as a table on a computer. Each row
 * opens by the link that names it; in a Split, beside the list. */
export interface RowTableRow {
  id: string;
  /** Where it opens; none for a row that is only figures. */
  to?: string;
  title: ReactNode;
  sub?: ReactNode;
  lead?: ReactNode;
  cells: ReactNode[];
  current?: boolean;
  testid?: string;
  attrs?: Record<`data-${string}`, string>;
}

export function RowTable({
  caption,
  first,
  cols,
  rows,
  days,
}: {
  caption: string;
  first: string;
  cols: RowTableCol[];
  rows?: RowTableRow[];
  /** The rows under headings of their own, such as the days they fall on
   * (`key` when the heading is not only words). */
  days?: { label: ReactNode; key?: string; testid?: string; rows: RowTableRow[] }[];
}) {
  const cls = (c: RowTableCol | undefined) => [c?.num ? "num" : "", c?.under ? `under-${c.under}` : ""].filter(Boolean).join(" ") || undefined;
  const row = (r: RowTableRow) => (
    <tr key={r.id} data-testid={r.testid} {...r.attrs} className={!r.to ? undefined : r.current ? "open-row is-open" : "open-row"}>
      <th scope="row">
        <span className="tx-what">
          {r.lead}
          <span className="grow">
            {r.to ? (
              <Link to={r.to} className="split-row" aria-current={r.current ? "true" : undefined}>
                {r.title}
              </Link>
            ) : (
              <span className="tx-title">{r.title}</span>
            )}
            {r.sub && <span className="sub">{r.sub}</span>}
          </span>
        </span>
      </th>
      {r.cells.map((x, i) => (
        <td key={cols[i]?.label ?? i} className={cls(cols[i])}>
          {x}
        </td>
      ))}
    </tr>
  );
  return (
    <div className="row-table">
      <table>
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr>
            <th scope="col">{first}</th>
            {cols.map((c) => (
              <th key={c.label} scope="col" className={cls(c)}>
                {c.label}
              </th>
            ))}
          </tr>
        </thead>
        {rows && <tbody>{rows.map(row)}</tbody>}
        {days?.map((g) => (
          <tbody key={g.key ?? String(g.label)} data-testid={g.testid}>
            <tr className="tx-day-row">
              <th scope="rowgroup" colSpan={cols.length + 1}>
                {g.label}
              </th>
            </tr>
            {g.rows.map(row)}
          </tbody>
        ))}
      </table>
    </div>
  );
}

/** Whose a row or a panel is: their letters on their colour. */
export function Face({ name, thing }: { name: string; thing?: boolean }) {
  return (
    <span className={`list-icon ${faceClass(name, thing)}`} aria-hidden="true">
      {faceLetters(name)}
    </span>
  );
}
