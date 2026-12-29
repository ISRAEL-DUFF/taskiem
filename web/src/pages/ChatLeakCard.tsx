import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Link } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { koboInput, naira, toKobo } from "../lib/invoices";
import { leakKindWords, leakPath, leakStatus, NOTE_LIMIT, type MoneyLeak } from "../lib/money";
import { asksWhat, canUndo, cardFromLeak, closedWords, leakKicker, leakLine, leakOutcome, moreLine, moreTitle, parseLeak, type LeakCard } from "../lib/chatleak";
import { explainProblem, explainRequest, newExplainForm, type ExplainBody, type ExplainForm } from "../lib/moneyIn";
import { ReasonPicker, useReasons } from "./MoneyIn";
import { toast } from "../toast";
import { ErrorBox, useAction } from "../ui";
import { VoiceTextarea } from "../voiceType";

// The leak card of the Taskiem chat (api/chat_leaks.go): a leak Taskiem
// found, in Money's words, drawn as the alert cards are (ChatAlerts.tsx)
// with a red tile. Its buttons are Money's leak screen's: Recovered (how
// much came back), Written off, Not a leak, and Assign to. Closed, the
// card says how, by whom and when, with Undo for 24 hours.

/** A leak card, or the card for the leaks past the first three. */
export function ChatLeakCard({ text }: { text: string }) {
  const card = parseLeak(text);
  if (!card) return null;
  if (card.more) return <MoreLeaksCard card={card} />;
  return <LeakChatCard card={card} text={text} />;
}

function MoreLeaksCard({ card }: { card: LeakCard }) {
  const title = moreTitle(card);
  return (
    <article className="tk-alert tk-leak" aria-label={title} data-testid="leak-more-card">
      <span className="tk-kicker">Leaks</span>
      <span className="tk-alert-top">
        <span className="tk-alert-tile danger" aria-hidden="true">
          <Icon name="warn" />
        </span>
        <span className="tk-alert-words">
          <span className="tk-alert-title">{title}</span>
          <span className="tk-alert-line">{moreLine(card)}</span>
        </span>
      </span>
      <span className="tk-alert-acts">
        <Link className="tk-alert-soft" to="/money/leaks">
          See the leaks
        </Link>
      </span>
    </article>
  );
}

type Member = { user_id: string; name: string; email: string };

function LeakChatCard({ card, text }: { card: LeakCard; text: string }) {
  const { can, me } = useAuth();
  const myId = me?.user?.id;
  const [now, setNow] = useState(card);
  const [sheet, setSheet] = useState<{ kind: "recovered" | "assign" | "what"; from: DOMRect }>();
  const act = useAction();
  const ref = useRef<HTMLElement>(null);
  // The chat read again: the leak as it stands (closed on Money, perhaps).
  useEffect(() => {
    const c = parseLeak(text);
    if (c) setNow(c);
  }, [text]);
  const may = can("invoice.manage");
  const kind = leakKindWords(now.kind ?? "");
  const id = now.leak_id ?? "";
  const out = leakOutcome(now);
  const title = now.title ?? naira(now.amount_kobo);
  const named = <span className="sr-only">: {title}</span>;
  const from = () => ref.current?.getBoundingClientRect() ?? new DOMRect();

  const close = (status: "recovered" | "written_off" | "not_a_leak", recovered?: number, note?: string, explain?: ExplainBody) =>
    act.run(async () => {
      const l = await post<MoneyLeak>(leakPath(id, "close"), { status, ...(recovered ? { recovered_kobo: recovered } : {}), ...(note ? { note } : {}), ...(explain ? { explain } : {}) });
      setNow((c) => cardFromLeak(c, l));
      setSheet(undefined);
      toast(status === "recovered" ? `${kind} closed: recovered ${naira(recovered ?? 0)}.` : `${kind} closed as ${leakStatus(status).label.toLowerCase()}.`);
    }, false);
  const undo = () =>
    void act.run(async () => {
      const l = await post<MoneyLeak>(leakPath(id, "reopen"));
      setNow((c) => cardFromLeak(c, l));
      toast("Leak reopened");
    }, false);
  const assign = (to: string, name: string) =>
    void act.run(async () => {
      const l = await post<MoneyLeak>(leakPath(id, "assign"), { member: to || null });
      setNow((c) => ({ ...cardFromLeak(c, l), assigned_name: to ? name : undefined }));
      setSheet(undefined);
      toast(to ? `${kind} assigned to ${to === myId ? "you" : name}.` : `${kind} assigned to no one.`);
    }, false);

  const assigned = now.assigned_to ? (now.assigned_to === myId ? "you" : now.assigned_name || "a member") : "";
  return (
    <article ref={ref} className="tk-alert tk-leak" aria-label={`${title}, ${out.open ? "open" : out.label.toLowerCase()}`} data-testid="leak-card" data-status={now.status ?? "open"}>
      <span className="tk-leak-head">
        <span className="tk-kicker">{leakKicker(now)}</span>
        {!out.open && (
          <span className={`tk-pill ${out.tone === "lime" ? "lime" : ""}`} data-testid="leak-outcome">
            {out.label}
          </span>
        )}
      </span>
      <span className="tk-alert-top">
        <span className="tk-alert-tile danger" aria-hidden="true">
          <Icon name="warn" />
        </span>
        <span className="tk-alert-words">
          <span className="tk-alert-title">{title}</span>
          <span className="tk-alert-line">{leakLine(now)}</span>
          {out.open && assigned && <span className="tk-alert-line">Assigned to {assigned}</span>}
        </span>
      </span>
      {!out.open && (
        <span className="tk-leak-closed">
          <span data-testid="leak-closed">{closedWords(now, myId)}</span>
          {may && canUndo(now) && (
            <span>
              <button type="button" className="tk-leak-undo" disabled={act.busy} onClick={undo} data-testid="leak-undo">
                Undo{named}
              </button>{" "}
              for 24 hours
            </span>
          )}
        </span>
      )}
      <ErrorBox error={act.error} />
      {out.open && may && (
        <span className="tk-leak-acts">
          <button type="button" className="tk-alert-go" disabled={act.busy} onClick={() => setSheet({ kind: "recovered", from: from() })}>
            Recovered{named}
          </button>
          <span className="tk-leak-pair">
            <button type="button" className="tk-alert-soft" disabled={act.busy} onClick={() => void close("written_off")}>
              Written off{named}
            </button>
            <button type="button" className="tk-alert-soft" disabled={act.busy} onClick={() => (asksWhat(now) ? setSheet({ kind: "what", from: from() }) : void close("not_a_leak"))}>
              Not a leak{named}
            </button>
          </span>
          <button type="button" className="tk-leak-undo" disabled={act.busy} onClick={() => setSheet({ kind: "assign", from: from() })}>
            Assign to{named}
          </button>
        </span>
      )}
      {sheet?.kind === "recovered" &&
        createPortal(
          <RecoveredSheet card={now} from={sheet.from} busy={act.busy} onClose={() => setSheet(undefined)} onClose2={(kobo, note) => void close("recovered", kobo, note)} />,
          document.body,
        )}
      {sheet?.kind === "what" &&
        createPortal(
          <WhatSheet card={now} from={sheet.from} busy={act.busy} error={act.error} onClose={() => setSheet(undefined)} onDone={(explain) => void close("not_a_leak", undefined, undefined, explain)} />,
          document.body,
        )}
      {sheet?.kind === "assign" &&
        createPortal(<AssignSheet card={now} from={sheet.from} busy={act.busy} onClose={() => setSheet(undefined)} onPick={assign} />, document.body)}
    </article>
  );
}

/** Recovered: how much came back (the leak's amount to start), and a note. */
function RecoveredSheet({
  card,
  from,
  busy,
  onClose,
  onClose2,
}: {
  card: LeakCard;
  from: DOMRect;
  busy: boolean;
  onClose: () => void;
  onClose2: (kobo: number, note: string) => void;
}) {
  const [amount, setAmount] = useState(koboInput(card.amount_kobo));
  const [note, setNote] = useState("");
  const [tried, setTried] = useState(false);
  const kobo = toKobo(amount);
  const problem =
    kobo === undefined
      ? "Say how much came back."
      : !Number.isFinite(kobo) || kobo <= 0
        ? "How much came back is a number of naira, such as 150 or 150.50."
        : note.trim().length > NOTE_LIMIT
          ? `The note is at most ${NOTE_LIMIT} characters.`
          : kobo > card.amount_kobo
            ? `The leak is ${naira(card.amount_kobo)}: no more than that came back.`
            : undefined;
  return (
    <Sheet title="Recovered" from={from} onClose={onClose} testid="leak-recovered-sheet" sub={`${naira(card.amount_kobo)} · ${leakKindWords(card.kind ?? "")}`}>
      <div className="tk-form-body">
        <KitField label="How much came back?" error={tried ? problem : undefined}>
          <input inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} />
        </KitField>
        <KitField label="Note (optional)">
          <VoiceTextarea rows={2} maxLength={NOTE_LIMIT} value={note} onChange={(e) => setNote(e.target.value)} />
        </KitField>
      </div>
      <div className="tk-sheet-foot tk-foot-two">
        <button type="button" className="tk-btn ghost" disabled={busy} onClick={onClose}>
          Cancel
        </button>
        <button
          type="button"
          className="tk-cta"
          disabled={busy}
          onClick={() => {
            setTried(true);
            if (problem || kobo === undefined) return;
            onClose2(kobo, note.trim());
          }}
        >
          Close the leak
        </button>
      </div>
    </Sheet>
  );
}

/** Not a leak, on money that came in: what the money was, as Money's leak
 * screen asks; "I don't know yet" leaves it in To match. */
function WhatSheet({ card, from, busy, error, onClose, onDone }: { card: LeakCard; from: DOMRect; busy: boolean; error?: unknown; onClose: () => void; onDone: (explain?: ExplainBody) => void }) {
  const reasons = useReasons(card.entry_id);
  const [form, setForm] = useState<ExplainForm>(() => newExplainForm(0));
  const [unknown, setUnknown] = useState(false);
  const [tried, setTried] = useState(false);
  const problem = unknown ? "" : explainProblem(form, 0, false).replace("Choose what the money was.", "Say what the money was, or choose I don't know yet.");
  return (
    <Sheet title="Not a leak" from={from} onClose={onClose} testid="leak-what-sheet" sub={`${naira(card.amount_kobo)} · ${leakKindWords(card.kind ?? "")}`}>
      <div className="tk-form-body">
        <ErrorBox error={reasons.error ?? error} />
        <ReasonPicker
          reasons={reasons.data}
          form={form}
          legend="What was the money?"
          onChange={(f) => {
            setUnknown(false);
            setForm(f);
          }}
          unknown={{ checked: unknown, onPick: () => setUnknown(true) }}
        />
        {tried && problem && (
          <p className="field-error" role="alert">
            {problem}
          </p>
        )}
      </div>
      <div className="tk-sheet-foot tk-foot-two">
        <button type="button" className="tk-btn ghost" disabled={busy} onClick={onClose}>
          Cancel
        </button>
        <button
          type="button"
          className="tk-cta"
          disabled={busy}
          onClick={() => {
            setTried(true);
            if (!problem) onDone(unknown ? undefined : explainRequest(form, 0, false));
          }}
        >
          Close the leak
        </button>
      </div>
    </Sheet>
  );
}

/** Assign to: no one, or a member (the members listed to those who may
 * see them, else the person themselves), as Money's leak screen. */
function AssignSheet({ card, from, busy, onClose, onPick }: { card: LeakCard; from: DOMRect; busy: boolean; onClose: () => void; onPick: (to: string, name: string) => void }) {
  const { can, me } = useAuth();
  const [people, setPeople] = useState<Member[]>([]);
  useEffect(() => {
    let live = true;
    if (can("member.manage"))
      get<{ members: Member[] }>("/v1/members").then(
        (r) => live && setPeople(r.members ?? []),
        () => undefined,
      );
    return () => {
      live = false;
    };
  }, [can]);
  const mine = me?.user ? { id: me.user.id, name: me.user.name || me.user.email } : undefined;
  const choices = people.length > 0 ? people.map((m) => ({ id: m.user_id, name: m.name || m.email })) : mine ? [mine] : [];
  const rows = [{ id: "", name: "No one" }, ...choices];
  return (
    <Sheet title="Assign to" from={from} onClose={onClose} testid="leak-assign-sheet">
      <ul className="tk-sheet-list tk-alert-rows">
        {rows.map((c) => (
          <li key={c.id || "none"}>
            <button type="button" className="tk-row" disabled={busy} aria-pressed={(card.assigned_to ?? "") === c.id} onClick={() => onPick(c.id, c.name)}>
              <span className="tk-row-tile" aria-hidden="true">
                <Icon name={c.id ? "members" : "close"} />
              </span>
              <span className="tk-row-words">
                <span className="tk-row-name">{c.id && c.id === mine?.id ? `Me (${c.name})` : c.name}</span>
              </span>
            </button>
          </li>
        ))}
      </ul>
    </Sheet>
  );
}
