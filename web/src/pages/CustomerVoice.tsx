import { useEffect, useRef, useState, type ReactNode } from "react";
import { get, post, put } from "../api";
import { Icon } from "../icons";
import {
  answerFoot,
  changeItSteps,
  doorVoiceSub,
  draftChanged,
  makeOrderBody,
  makeOrderPath,
  makeOrderShops,
  orderLine,
  planLine,
  recordPlanPath,
  voiceClock,
  voiceQuote,
  voiceSub,
  type MessageVoice,
  type SuggestedOrder,
  type SuggestedPlan,
} from "../lib/customervoice";
import type { DraftPickupPlace, OrderDraft, OrdersOfChat } from "../lib/customerorders";
import type { AppCard } from "../lib/personchat";
import { toast } from "../toast";
import { ErrorBox, useAction } from "../ui";
import { useConfirm } from "./ConfirmSheet";

// Customers and parents by voice (docs/spec/voice.md §35, V7; drawings
// v7-1 and v7-2): a customer's voice note with Play and its words, kept to
// play back (D24); what was answered at once; and, on the business's side,
// the cards for an order or a promise to pay said in their words: nothing
// is made until staff tap it. Used by the business's customer chat
// (CustomerChat.tsx) and the person's own chats (PersonChats.tsx).

/** A few bars for the note's look, the same for the same note. */
function bars(seed: string, n = 22): number[] {
  let h = 0;
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return Array.from({ length: n }, () => {
    h = (h * 1103515245 + 12345) >>> 0;
    return 30 + (h % 70);
  });
}

/** Play, the note's bars and its length; the recording comes from `src`
 * only once Play is tapped. */
export function VoicePlay({ src, seconds, label, seed }: { src: string; seconds: number; label: string; seed: string }) {
  const audio = useRef<HTMLAudioElement>(null);
  const [playing, setPlaying] = useState(false);
  const [at, setAt] = useState(0);
  const [failed, setFailed] = useState(false);
  useEffect(() => () => audio.current?.pause(), []);
  const toggle = () => {
    const a = audio.current;
    if (!a) return;
    if (!a.paused) {
      a.pause();
      return;
    }
    setFailed(false);
    a.play().catch(() => {
      setPlaying(false);
      setFailed(true);
    });
  };
  const shown = bars(seed);
  const done = seconds > 0 ? Math.min(1, at / seconds) : 0;
  return (
    <span className="cv-play" data-testid="voice-play">
      <button type="button" className="cv-play-button" aria-label={playing ? `Pause ${label}` : `Play ${label}`} aria-pressed={playing} onClick={toggle}>
        <Icon name={playing ? "pause" : "play"} />
      </button>
      <span className="cv-bars" aria-hidden="true">
        {shown.map((b, i) => (
          <span key={i} className={i / shown.length < done ? "on" : undefined} style={{ height: `${b}%` }} />
        ))}
      </span>
      <span className="cv-clock">{voiceClock(playing || at > 0 ? at : seconds)}</span>
      {failed && (
        <span className="cv-failed" role="status">
          It could not be played.
        </span>
      )}
      <audio
        ref={audio}
        preload="none"
        src={src}
        onPlay={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onEnded={() => {
          setPlaying(false);
          setAt(0);
        }}
        onTimeUpdate={(e) => setAt(Math.floor(e.currentTarget.currentTime))}
        onError={() => {
          setPlaying(false);
          setFailed(true);
        }}
      />
    </span>
  );
}

/** A customer's voice note in a bubble: Play (while it is kept), the
 * words, and the line under them. `side` says whose screen it is. */
export function VoiceNoteView({ v, src, id, side, who }: { v: MessageVoice; src: string; id: string; side: "business" | "person"; who: string }) {
  const sub = side === "business" ? voiceSub(v) : doorVoiceSub(v);
  const label = side === "person" ? "your voice note" : `the voice note from ${who}`;
  return (
    <span className="cv-note" data-testid="customer-voice">
      {v.playable ? (
        <VoicePlay src={src} seconds={v.seconds} label={label} seed={id} />
      ) : (
        <span className="cv-play gone">
          <Icon name="mic" />
          <span className="cv-clock">{voiceClock(v.seconds)}</span>
        </span>
      )}
      {v.words.trim() && <span className="cv-words">{voiceQuote(v.words)}</span>}
      {sub && (
        <span className={v.answered ? "cv-sub answered" : "cv-sub"} data-testid="customer-voice-sub">
          {sub}
        </span>
      )}
    </span>
  );
}

/** The once notice, or the person's quiet line: a line of the thread, not
 * a bubble. */
export function ThreadLine({ children, sub, testid }: { children: ReactNode; sub?: string; testid: string }) {
  return (
    <div className="cv-line" role="note" data-testid={testid}>
      <span>{children}</span>
      {sub && <span className="cv-line-sub">{sub}</span>}
    </div>
  );
}

/** An order in their words (drawing 3): Make the order makes it as staff
 * would (Confirm on its order draft); Change it opens that draft in the
 * order form above the box. Nothing is ordered until one is tapped. */
export function OrderInWords({
  o,
  chat,
  msg,
  canSend,
  onMade,
  onForm,
}: {
  o: SuggestedOrder;
  chat: string;
  msg: string;
  canSend: boolean;
  onMade: () => void;
  /** The order form was filled: show it. */
  onForm: () => void;
}) {
  const act = useAction();
  const was = o.made ? o.made.reference || "made" : undefined;
  const [made, setMade] = useState(was);
  useEffect(() => setMade(was), [was]);
  // The draft changed since this card was shown (staff in the form, or the
  // customer said more): the server's words, and the card is read again.
  const [changed, setChanged] = useState("");
  // A pickup with two or more shops and none chosen: which shop is asked
  // first, then the order is made collected there.
  const [shops, setShops] = useState<DraftPickupPlace[]>([]);
  const [shop, setShop] = useState("");
  const sure = useConfirm();
  const make = async (pickupPlace?: string) => {
    // Asked once: with the shop chosen, it was asked before the shops.
    if (!pickupPlace && !(await sure.confirm({ title: "Make this order?", body: `${orderLine(o)}. The customer is told now.`, ok: "Make it" }))) return;
    void act.run(async () => {
      setChanged("");
      if (!pickupPlace) {
        const data = await get<OrdersOfChat>(`/v1/customer-chats/${encodeURIComponent(chat)}/orders`).catch(() => null);
        const ask = makeOrderShops(o, data);
        if (ask.length > 0) {
          setShops(ask);
          setShop("");
          return;
        }
      }
      try {
        const r = await post<{ order?: { reference?: string } }>(makeOrderPath(chat, msg), makeOrderBody(o, pickupPlace));
        const ref = r.order?.reference ?? "";
        setShops([]);
        setMade(ref || "made");
        toast(ref ? `Order ${ref} made` : "Order made");
        onMade();
      } catch (e) {
        const words = draftChanged(e);
        if (!words) throw e;
        setShops([]);
        onMade();
        setChanged(words);
      }
    }, false);
  };
  // Its own order draft when the server keeps one; else a new one, filled.
  const change = () =>
    void act.run(async () => {
      if (!o.draft_id) {
        let d = await post<OrderDraft>(`/v1/customer-chats/${encodeURIComponent(chat)}/orders`);
        for (const step of changeItSteps(o)) d = await put<OrderDraft>(`/v1/order-drafts/${encodeURIComponent(d.id)}`, { version: d.version, ...step });
      }
      onForm();
    }, "In the order form: change it and confirm");
  return (
    <section className="cv-card" aria-label="An order in their words" data-testid="voice-order">
      <h3>An order in their words</h3>
      <p className="cv-card-line">{orderLine(o)}</p>
      {!made && o.ready === false && <p className="cv-card-line">A line waits on a question: change it before it is made.</p>}
      {changed && (
        <p className="cv-card-line cv-card-changed" role="status" data-testid="voice-order-changed">
          {changed}
        </p>
      )}
      <ErrorBox error={act.error} />
      {sure.node}
      {made ? (
        <p className="cv-card-done" role="status">
          {made === "made" ? "Order made" : `Order ${made} made`}
        </p>
      ) : (
        canSend && (
          <span className="cv-card-acts">
            {o.ready !== false && shops.length === 0 && (
              <button type="button" className="link" disabled={act.busy} onClick={() => void make()} data-testid="voice-make-order">
                Make the order
              </button>
            )}
            {shops.length > 0 && (
              <span className="cv-card-shop" data-testid="voice-make-shop">
                <label>
                  <span>Pick up from</span>
                  <select value={shop} required disabled={act.busy} onChange={(e) => setShop(e.target.value)}>
                    <option value="">Choose the shop…</option>
                    {shops.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.address ? `${p.name} · ${p.address}` : p.name}
                      </option>
                    ))}
                  </select>
                </label>
                <button type="button" className="link" disabled={act.busy || !shop} onClick={() => void make(shop)}>
                  Make the order
                </button>
              </span>
            )}
            <button type="button" className="link" disabled={act.busy} onClick={change} data-testid="voice-change-order">
              Change it
            </button>
          </span>
        )
      )}
    </section>
  );
}

/** A promise to pay, in their words (drawing 9): Record the promise makes
 * the payment plan as the bursar would; Reply goes to the box. */
export function PromiseInWords({ p, chat, msg, canSend, onRecorded, onReply }: { p: SuggestedPlan; chat: string; msg: string; canSend: boolean; onRecorded: () => void; onReply: () => void }) {
  const act = useAction();
  const was = !!p.made;
  const [done, setDone] = useState(was);
  useEffect(() => setDone(was), [was]);
  const record = () =>
    void act.run(async () => {
      await post(recordPlanPath(chat, msg), {});
      setDone(true);
      onRecorded();
    }, p.student_name ? `Promise recorded: a payment plan for ${p.student_name}` : "Promise recorded as a payment plan");
  return (
    <section className="cv-card" aria-label="A promise to pay, in their words" data-testid="voice-promise">
      <h3>A promise to pay, in their words</h3>
      <p className="cv-card-line">{planLine(p)}</p>
      <ErrorBox error={act.error} />
      {done ? (
        <p className="cv-card-done" role="status">
          Recorded as a payment plan
        </p>
      ) : (
        <span className="cv-card-acts">
          <button type="button" className="link" disabled={act.busy} onClick={record} data-testid="voice-record-promise">
            Record the promise
          </button>
          {canSend && (
            <button type="button" className="link" onClick={onReply}>
              Reply
            </button>
          )}
        </span>
      )}
    </section>
  );
}

/** An answer given at once from the person's own records (drawings 1, 2):
 * the order and where it is, or what they owe, with Track it or Pay. */
export function AnswerCard({ card }: { card: AppCard }) {
  return (
    <article className="cv-answer" aria-label={card.title} data-testid="answer-card">
      <span className="cv-answer-title">{card.title}</span>
      {(card.lines ?? []).length > 0 && (
        <span className="cv-answer-lines">
          {(card.lines ?? []).map((l, i) => (
            <span key={i}>{l}</span>
          ))}
        </span>
      )}
      {card.url && (
        <a className="cv-answer-go" href={card.url} target="_blank" rel="noopener noreferrer">
          {card.label || "Open"}
          <span className="sr-only">{` ${card.title}`}</span>
        </a>
      )}
      <span className="cv-sub">{answerFoot(card.status)}</span>
    </article>
  );
}
