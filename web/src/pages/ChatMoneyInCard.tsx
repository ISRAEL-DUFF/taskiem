import { useRef, useState } from "react";
import { Link } from "react-router-dom";
import { createPortal } from "react-dom";
import { post } from "../api";
import { Icon } from "../icons";
import type { ChatAlert } from "../lib/alerts";
import { clock } from "../lib/linkchat";
import {
  MONEY_MATCH_PATH,
  matchBody,
  matchedUndoPath,
  moneyInAnswerPath,
  moneyInLine,
  moneyInQuestion,
  moneyInTitle,
  suggestionName,
  type MatchedCard,
  type MatchOption,
  type MoneyInCard,
} from "../lib/moneyincard";
import { naira } from "../lib/invoices";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { toast } from "../toast";
import { ErrorBox, fmtTime, useAction } from "../ui";
import { BubbleShell } from "./BubbleShell";
import { MatchSheet } from "./ChatAlerts";

// Money in, in the Taskiem chat (api/chat_money_in_card.go): the money_in
// card when money comes in (drawn as the alert cards are), the matched
// message with Undo after a match made from a card, and the top options
// "May be for" on the unmatched payment's alert card.

/** What a match from a card answers: the matched message, and the cards
 * as they now are. */
export interface MatchAnswer {
  messages?: TaskiemMessage[];
  cards?: TaskiemMessage[];
  code?: string;
}

/** A payment as the match picker takes it. */
const asAlert = (c: MoneyInCard): ChatAlert => ({
  key: `unmatched:${c.entry_id}`,
  kind: "unmatched",
  at: c.at,
  id: c.entry_id,
  amount_kobo: c.amount_kobo,
  title: moneyInTitle(c),
  line: moneyInLine(c),
});

/** Money that came in: with a likely invoice, No and "Yes, INV-0002";
 * with none, Later and "Which is it for?". Answered, the card says what
 * happened and has no buttons. */
export function MoneyInChatCard({
  id,
  card,
  may,
  onSaid,
}: {
  id: string;
  card: MoneyInCard;
  /** The person may match money (invoice.manage). */
  may: boolean;
  /** What the chat said, and the cards as they now are. */
  onSaid: (messages: TaskiemMessage[]) => void;
}) {
  const [now, setNow] = useState(card);
  const [picking, setPicking] = useState<DOMRect>();
  const act = useAction();
  const ref = useRef<HTMLElement>(null);
  // The history read again (an answer on another device): the card as
  // kept. By what it says, not by the object: the chat parses its text
  // again on every draw, and a held answer must not ask again.
  const [kept, setKept] = useState(() => JSON.stringify(card));
  const said = JSON.stringify(card);
  if (said !== kept) {
    setKept(said);
    setNow(card);
  }
  const took = (out: MatchAnswer | undefined) => {
    const cards = out?.cards ?? [];
    const mine = cards.find((m) => m.id === id);
    if (mine) {
      try {
        setNow(JSON.parse(mine.text) as MoneyInCard);
      } catch {
        // kept as it was
      }
    }
    onSaid([...cards, ...(out?.messages ?? [])]);
  };
  const s = now.suggestion;
  const ask = may && now.state === "ask" && s;
  const none = may && now.state === "none";
  return (
    <article ref={ref} className="tk-alert tk-money-in" aria-label={moneyInTitle(now)} data-testid="money-in-card" data-state={now.state}>
      <span className="tk-alert-top">
        <span className="tk-alert-tile lime" aria-hidden="true">
          <Icon name="money" />
        </span>
        <span className="tk-alert-words">
          <span className="tk-alert-title">{moneyInTitle(now)}</span>
          <span className="tk-alert-line">{moneyInLine(now)}</span>
        </span>
      </span>
      {ask && <p className="tk-money-in-ask">{moneyInQuestion(s)}</p>}
      {now.done && (
        <p className="tk-money-in-done" data-testid="money-in-done">
          {now.done}
        </p>
      )}
      <ErrorBox error={act.error} />
      {ask && (
        <span className="tk-alert-acts">
          <button
            type="button"
            className="tk-alert-soft"
            disabled={act.busy}
            onClick={() => void act.run(async () => took(await post<MatchAnswer>(moneyInAnswerPath(id), { answer: "no" })), false)}
          >
            No<span className="sr-only">: not for {suggestionName(s)}</span>
          </button>
          <button
            type="button"
            className="tk-alert-go"
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                const out = await post<MatchAnswer>(MONEY_MATCH_PATH, { entry: now.entry_id, suggestion: s.id });
                if (out?.code === "needs_approval" && !out.cards?.length) {
                  setNow({ ...now, state: "held", done: "Sent for a second person to approve." });
                  return;
                }
                took(out);
              }, false)
            }
          >
            Yes, {s.number}
            <span className="sr-only">: it is for {suggestionName(s)}</span>
          </button>
        </span>
      )}
      {none && (
        <span className="tk-alert-acts">
          <button
            type="button"
            className="tk-alert-soft"
            disabled={act.busy}
            onClick={() => void act.run(async () => took(await post<MatchAnswer>(moneyInAnswerPath(id), { answer: "later" })), false)}
          >
            Later<span className="sr-only">: {moneyInTitle(now)}</span>
          </button>
          <button
            type="button"
            className="tk-alert-go"
            disabled={act.busy}
            onClick={() => setPicking(ref.current?.getBoundingClientRect() ?? new DOMRect())}
          >
            Which is it for?
          </button>
        </span>
      )}
      {now.state === "more" && may && (
        <span className="tk-alert-acts">
          <Link className="tk-alert-go" to="/invoices/match">
            See them in To match
          </Link>
        </span>
      )}
      {picking &&
        createPortal(
          <MatchSheet
            a={asAlert(now)}
            from={picking}
            onClose={() => setPicking(undefined)}
            onDone={(out) => {
              if (out?.code === "needs_approval" && !out.cards?.length) setNow({ ...now, state: "held", done: "Sent for a second person to approve." });
              else took(out);
            }}
          />,
          document.body,
        )}
    </article>
  );
}

/** "Matched to INV-0001. It is now paid." with Undo, as Taskiem's own
 * bubble; undone, it says so and the payment is to match again. */
export function MatchedMessage({
  m,
  card,
  first,
  may,
  onSaid,
}: {
  m: TaskiemMessage;
  card: MatchedCard;
  first: boolean;
  may: boolean;
  onSaid: (messages: TaskiemMessage[]) => void;
}) {
  const [now, setNow] = useState(card);
  const act = useAction();
  // As the card above: the kept card again, by what it says.
  const [kept, setKept] = useState(() => JSON.stringify(card));
  const said = JSON.stringify(card);
  if (said !== kept) {
    setKept(said);
    setNow(card);
  }
  const undo = () =>
    void act
      .run(async () => {
        const out = await post<{ card: TaskiemMessage; cards: TaskiemMessage[] }>(matchedUndoPath(m.id));
        try {
          setNow(JSON.parse(out.card.text) as MatchedCard);
        } catch {
          setNow({ ...now, state: "undone", words: `Match undone. The ${naira(now.amount_kobo)} is to match again.` });
        }
        onSaid([out.card, ...out.cards]);
      }, false)
      .then((ok) => ok && toast("Match undone"));
  return (
    <BubbleShell
      id={m.id}
      mine={false}
      first={first}
      testid="matched-message"
      what={now.words.slice(0, 60)}
      after={
        <span className="stamp">
          <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
            {clock(m.created_at)}
          </time>
        </span>
      }
    >
      {first && <span className="who">Taskiem</span>}
      <span className="tk-matched-words" data-state={now.state}>
        {now.words}
      </span>
      {may && now.state === "matched" && (
        <button type="button" className="tk-matched-undo" disabled={act.busy} onClick={undo}>
          Undo<span className="sr-only">: the match to {now.kind === "order" ? `order ${now.number}` : now.number}</span>
        </button>
      )}
      <ErrorBox error={act.error} />
    </BubbleShell>
  );
}

/** The top options for an unmatched payment, inline on its alert card
 * under "May be for", each with its own Match. */
export function MayBeFor({
  a,
  options,
  onMatched,
}: {
  a: ChatAlert;
  options: MatchOption[];
  onMatched: (out: MatchAnswer | undefined) => void;
}) {
  const act = useAction();
  const [busyOn, setBusyOn] = useState<string>();
  if (options.length === 0) return null;
  return (
    <span className="tk-maybe" data-testid="may-be-for">
      <span className="tk-maybe-label">May be for</span>
      <ul className="tk-maybe-rows" role="list">
        {options.map((x, i) => (
          <li key={`${x.kind}-${x.number}`} className="tk-maybe-row">
            <span className="tk-maybe-words">
              <b>
                {x.kind === "order" ? "Order " : ""}
                {x.number}
              </b>
              <span className="tk-alert-line">
                {x.customer} · {naira(x.due_kobo)} to pay
                {(a.amount_kobo ?? 0) > x.due_kobo && x.due_kobo > 0 && `, ${naira((a.amount_kobo ?? 0) - x.due_kobo)} left to match`}
              </span>
            </span>
            {x.due_kobo === a.amount_kobo && <span className="tk-pill lime">Same amount</span>}
            <button
              type="button"
              className={i === 0 ? "tk-alert-go tk-maybe-go" : "tk-alert-soft tk-maybe-go"}
              disabled={act.busy}
              onClick={() => {
                setBusyOn(x.number);
                void act.run(async () => onMatched(await post<MatchAnswer>(MONEY_MATCH_PATH, matchBody(a.id ?? "", x))), false);
              }}
            >
              {act.busy && busyOn === x.number ? "Matching…" : "Match"}
              <span className="sr-only">: {a.title} to {x.kind === "order" ? `order ${x.number}` : x.number}</span>
            </button>
          </li>
        ))}
      </ul>
      <ErrorBox error={act.error} />
    </span>
  );
}
