import { useState } from "react";
import { Link } from "react-router-dom";
import { post } from "../api";
import { initials, isFigure } from "../lib/bizapps";
import { naira } from "../lib/invoices";
import { answerWords, firstRows, pressable, pressErrorWords, stillGoing, waitLink, type AnswerPerson, type PressedButton, type ToolAnswer, type ToolButton } from "../lib/toolanswer";
import { madeIcon } from "../lib/tools";
import { Sheet } from "../kit";
import { toast } from "../toast";
import { AppButtons, AppFacts, AppPhoto, Pairs } from "./BizAppCard";
import type { OpenTool } from "./MadeToolSheet";

// A tool's answer as the conversation draws it (docs/spec/
// workflow-app-screens.md, S4; docs/spec/made-tools.md §7), for the
// business's own people and for a customer in their chat: a sentence, or a
// paper slip with a card, steps, people, how far something is, a home of
// figures or a list; over it its photo, under it its buttons and Open, the
// longer answer on a sheet of its own. The phone app's made_answer.dart
// draws the same.

interface Customer {
  /** Its buttons are pressed through their chat. */
  press: (token: string) => Promise<PressedButton>;
  /** The business's name. */
  business: string;
}

/** An answer's buttons: each opens the tool the server says with the values
 * it gives, for whoever pressed it (made tools M2), calls, or opens a page.
 * A once button someone used says who took it and greys; one that is gone
 * says so. */
function AnswerButtons({
  bs,
  onOpenTool,
  row,
  press: pressAt,
  first,
  home,
}: {
  bs?: ToolButton[];
  onOpenTool?: OpenTool;
  row?: string;
  press?: Customer["press"];
  /** Open, before them. */
  first?: { onClick: () => void; what?: string };
  home?: boolean;
}) {
  const [busy, setBusy] = useState(false);
  const [spent, setSpent] = useState<Record<number, true>>({});
  const [note, setNote] = useState<string>();
  const shown = pressable(bs);
  const press = async (token: string | undefined, i: number) => {
    if (!onOpenTool || !token) return;
    setBusy(true);
    setNote(undefined);
    try {
      const p = pressAt ? await pressAt(token) : await post<PressedButton>(`/v1/tools/buttons/${encodeURIComponent(token)}`);
      onOpenTool(p.command, p.inputs ?? {}, token);
    } catch (e) {
      const why = pressErrorWords(e);
      if (why.spent) {
        setSpent((s) => ({ ...s, [i]: true }));
        setNote(why.words);
      } else toast(why.words, "error");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <AppButtons
        all={shown.map(({ b }) => b)}
        onButton={(b, i) => void press(b.token, i)}
        busy={busy}
        first={first}
        home={home}
        icon={(i) => (shown[i]?.b.link ? "link" : madeIcon(shown[i]?.b.icon))}
        spent={(i) => !!spent[i]}
        off={(i) => !onOpenTool && !!shown[i]?.b.token}
        what={row}
      />
      {note && (
        <span className="tk-answer-taken" role="status">
          {note}
        </span>
      )}
    </>
  );
}

/** Its people, a row each: a face, the name, the business's own word. */
function People({ all }: { all: AnswerPerson[] }) {
  return (
    <ul className="ta-people">
      {all.map((p, i) => (
        <li key={i} className={p.state}>
          <b aria-hidden="true">{initials(p.name)}</b>
          <span>
            {p.turn ? <strong>{p.name}</strong> : p.name}
            {(p.turn || p.sub) && <small>{[p.turn && "Their turn", p.sub].filter(Boolean).join(" · ")}</small>}
          </span>
          {p.word && <i>{p.word}</i>}
        </li>
      ))}
    </ul>
  );
}

/** What every kind of an answer shows, without its photo and buttons. */
function Shown({ a, title, sub, all, customer, onOpenTool }: { a: ToolAnswer; title?: string; sub?: string; /** Of a list, every row and what can be done with each. */ all: boolean; customer?: Customer; onOpenTool?: OpenTool }) {
  const rows = a.rows ?? [];
  const list = all ? rows : firstRows(rows).shown;
  return (
    <>
      <AppFacts a={{ type: "card", title, sub, text: a.text, state: a.state, tiles: a.tiles, progress: a.progress, steps: a.steps }} />
      {!!a.people?.length && <People all={a.people} />}
      {!!a.lines?.length && (
        <div className="ta-lines">
          <Pairs pairs={a.lines} />
        </div>
      )}
      {a.type === "list" && rows.length === 0 && <p className="ba-sub">{a.empty || "Nothing to show."}</p>}
      {list.length > 0 && (
        <ul className="ba-rows ta-rows" aria-label={title}>
          {list.map((r, i) => (
            <li key={i}>
              <span className="ba-row-words">
                <span className="ba-row-title">{r.title}</span>
                {r.sub && <span className="ba-row-sub">{r.sub}</span>}
              </span>
              <span className="ba-row-side">
                {r.value && <b>{r.value}</b>}
                {r.state?.text && <span className={`ba-row-sub ${r.state.tone ?? ""}`}>{r.state.text}</span>}
              </span>
              {all && <AnswerButtons bs={r.actions} onOpenTool={onOpenTool} row={r.title} press={customer?.press} />}
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

/** A card's figure is its amount, its title under it. */
const headed = (a: ToolAnswer, title?: string) => (a.amount_kobo === undefined ? { title } : { title: naira(a.amount_kobo), sub: title });

/** The longer answer, its parts one under another. */
function FullSheet({ a, at, name, customer, onOpenTool, onClose }: { a: ToolAnswer; at: string; name: string; customer?: Customer; onOpenTool?: OpenTool; onClose: () => void }) {
  const f = a.full;
  if (!f) return null;
  const open: OpenTool | undefined = onOpenTool && ((...x) => (onClose(), onOpenTool(...x)));
  return (
    <Sheet title={customer?.business ?? name} onClose={onClose} testid="answer-full">
      <div className="ba-full ta-full">
        <h2>
          {f.title}
          {f.sub && <span className="ba-row-sub">{f.sub}</span>}
        </h2>
        {f.sections.map((s, i) => {
          const h = headed(s, s.title);
          const figure = h.title !== undefined && isFigure(h.title);
          return (
            <section key={i}>
              <AppPhoto p={s.photo} at={photoAt(at, s)} />
              {h.title && !figure && !s.state?.text && <h3>{h.title}</h3>}
              <Shown a={s} title={figure || s.state?.text ? h.title : undefined} sub={[h.sub, s.ref].filter(Boolean).join(" · ") || undefined} all customer={customer} onOpenTool={open} />
              <AnswerButtons bs={s.buttons} onOpenTool={open} press={customer?.press} />
            </section>
          );
        })}
        <AnswerButtons bs={a.buttons} onOpenTool={open} press={customer?.press} />
      </div>
    </Sheet>
  );
}

/** Where a photo of the answer read at [at] is. */
const photoAt = (at: string, a: ToolAnswer) => a.photo && `${at}/photos/${encodeURIComponent(a.photo.token)}`;

/** A tool's answer as the chat draws it: a sentence as a message, any other
 * as a slip, a list's with its first rows and See all. */
export function AnswerView({
  answer: a,
  at,
  run,
  name,
  onOpenTool,
  customer,
}: {
  answer: ToolAnswer;
  /** Where it was read: its photos are beside it. */
  at: string;
  run: string;
  name: string;
  onOpenTool?: OpenTool;
  /** A customer's answer (made tools T5): no way to the run, which is the
   * business's. */
  customer?: Customer;
}) {
  const [all, setAll] = useState(false);
  const [open, setOpen] = useState(false);
  const words = answerWords(a);
  if (words !== undefined) {
    const bad = a.status === "failed" || a.status === "needs_reconciliation";
    const act = stillGoing(a.status) ? waitLink(a.waiting_for) : undefined;
    return (
      <div className={`tk-answer-note${bad ? " bad" : ""}`} role="status" data-testid="tool-answer" data-status={a.status}>
        <p>{words}</p>
        {act && (
          <Link to={act.to} data-testid="tool-wait-link">
            {act.label}
          </Link>
        )}
        {(bad || a.status === "cancelled") && !customer && <Link to={`/runs/${encodeURIComponent(run)}`}>Open the run to see why</Link>}
      </div>
    );
  }
  const text = a.type === "text";
  if (text && !a.photo && !a.full && pressable(a.buttons).length === 0)
    return (
      <div className="tk-answer-text" role="status" data-testid="tool-answer" data-status={a.status}>
        <span className="sr-only">{name} says: </span>
        {a.text}
      </div>
    );
  const home = a.type === "home";
  const title = text ? undefined : home ? name : a.title || name;
  const h = headed(a, title);
  // Whose it is, small over it: a customer's answer has it over the slip.
  const over = a.ref || (customer ? "" : name);
  const { more } = firstRows(a.rows ?? []);
  const rest = !all && (more > 0 || (a.rows ?? []).some((r) => pressable(r.actions).length > 0));
  const first = a.full ? { onClick: () => setOpen(true), what: a.title || name } : undefined;
  return (
    <article className="ba-card ta-slip" aria-label={a.title || name} data-testid="tool-answer" data-status={a.status} data-kind={a.type}>
      <AppPhoto p={a.photo} at={photoAt(at, a)} />
      {over && over !== title && <p className="ta-name">{over}</p>}
      <Shown a={a} title={h.title} sub={home && a.title !== name ? a.title : h.sub} all={all} customer={customer} onOpenTool={onOpenTool} />
      {rest && (
        <button type="button" className="tk-slip-act" onClick={() => setAll(true)}>
          {more > 0 ? `See all (${more} more)` : "See all"}
        </button>
      )}
      <AnswerButtons bs={a.buttons} onOpenTool={onOpenTool} press={customer?.press} first={first} home={home} />
      {open && <FullSheet a={a} at={at} name={name} customer={customer} onOpenTool={onOpenTool} onClose={() => setOpen(false)} />}
    </article>
  );
}
