// Orders to other businesses in the Taskiem chat, as slips (docs/spec/
// business-links.md §16.13, "In the Taskiem chat"; drawn 28 December 2026;
// the app's lib/chat/buy_slip.dart): one just written, by typing or by
// voice, with how it is paid and Send order; several, one for each
// business; one from a business not connected yet, at its shop's prices;
// which of several businesses was meant; and one the seller accepted, to
// pay. The orders are read as they stand, so an answered slip turns, where
// it lies, to what became of it.
import { useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { buyAnswered, buyAsks, buyLine, buyLines, buyStamp, buyStands, sendReply, toPayWords, unaskedPays, type BuyTone } from "../lib/buyslip";
import { naira } from "../lib/invoices";
import { clock } from "../lib/linkchat";
import { PAY_NOW_HINT, payChoice, payLaterHint, type PayLater } from "../lib/orderpay";
import type { Purchase } from "../lib/purchases";
import type { TaskiemMessage, TaskiemPurchase, TaskiemPurchaseOrder } from "../lib/taskiemchat";
import { ChatAvatar } from "./ChatAvatar";
import { HeardNote, HeardQuote } from "./ChatVoiceNote";
import { OrderPaySheet } from "./OrderPay";

/** The two words a slip is answered with, at its foot. */
export function SlipActs({ children }: { children: ReactNode }) {
  return <div className="tk-slip-acts">{children}</div>;
}

/** One of them: go, what is asked for; quiet, leaving it. */
export function SlipAct({ quiet = false, disabled, what, onClick, children, testid, spent }: { quiet?: boolean; disabled?: boolean; what?: string; onClick: () => void; children: ReactNode; testid?: string; /** Used once already, and not again. */ spent?: boolean }) {
  return (
    <button type="button" className={`tk-slip-act${quiet ? " quiet" : ""}`} disabled={disabled || spent} onClick={onClick} data-testid={testid} data-spent={spent ? "" : undefined}>
      {children}
      {what && <span className="sr-only"> {what}</span>}
    </button>
  );
}

function Top({ label, at, title, stamp, said }: { label: string; at: string; title: string; stamp?: { word: string; tone: BuyTone }; said?: boolean }) {
  return (
    <>
      <div className="tk-approval-k">
        <span>{label}</span>
        <time dateTime={at}>{clock(at)}</time>
      </div>
      <h3 className="tk-slip-title">
        <span>{title}</span>
        {stamp && (
          <span className={`tk-slip-stamp ${stamp.tone}`} role={said ? "status" : undefined}>
            {stamp.word}
          </span>
        )}
      </h3>
    </>
  );
}

const figure = (kobo: number) => (kobo > 0 ? naira(kobo) : "No price yet");

const View = ({ o, name = false }: { o: Purchase; name?: boolean }) => (
  <Link className="tk-slip-act quiet" to={`/purchases/${encodeURIComponent(o.id)}`}>
    {name ? `View ${o.reference}` : "View order"}
    {!name && <span className="sr-only"> {o.reference}</span>}
  </Link>
);

/** Pay now or Pay later on a slip. */
function How({ id, o, later, onLater, disabled, seller }: { id: string; o: Purchase & { pay_ways: { later: PayLater } }; later: boolean; onLater: (v: boolean) => void; disabled: boolean; seller?: string }) {
  const row = (v: boolean, name: string, hint: string) => (
    <label className="sf-radio">
      <input type="radio" name={`buy-${id}-${o.id}`} checked={later === v} disabled={disabled} onChange={() => onLater(v)} />
      <span>
        {name}
        <span className="block hint">{hint}</span>
      </span>
    </label>
  );
  return (
    <div role="radiogroup" className="tk-slip-how" aria-label={seller ? `How will you pay ${seller}?` : "How will you pay?"} data-testid="buy-how">
      {row(false, "Pay now", PAY_NOW_HINT)}
      {row(true, "Pay later", payLaterHint(o.pay_ways.later, o.total_kobo, o.supplier, true))}
    </div>
  );
}

const chooses = (o: Purchase): o is Purchase & { pay_ways: { now: boolean; later: PayLater } } => payChoice(o.pay_ways);

/** A business not connected yet: who it is, and what ordering from its shop
 * means. */
function Stranger({ x }: { x: TaskiemPurchaseOrder }) {
  const about = [x.category, x.area].filter(Boolean).join(" · ");
  return (
    <>
      <div className="tk-slip-who">
        <ChatAvatar name={x.order.supplier} />
        <span>
          <b>You are not connected yet</b>
          {about && <span className="hint">{about}</span>}
        </span>
      </div>
      <p className="tk-slip-say">Shop prices, paid once they accept. They see your business’s name and this order, and a chat with them opens.</p>
    </>
  );
}

/** One order just written: its lines, how it is paid and where it goes. */
function One({ m, x, later, onLater, off }: { m: TaskiemMessage; x: TaskiemPurchaseOrder; later: boolean; onLater: (v: boolean) => void; off: boolean }) {
  const o = x.order;
  const stranger = !!x.business_link && !x.connected;
  const where = o.fulfilment === "pickup" && o.pickup_place ? `Pick up from ${o.pickup_place}` : x.deliver_to ? `To ${x.deliver_to}` : "";
  return (
    <>
      <Top label={`Order to ${o.supplier}`} at={m.created_at} title={figure(o.total_kobo)} />
      <div className="tk-approval-from">{o.reference}</div>
      <div className="tk-approval-lines">
        {o.lines.map((l, i) => (
          <div key={i}>
            <span>{buyLine(l)}</span>
            <span>{l.cost_kobo > 0 ? naira(l.quantity * l.cost_kobo) : "No price"}</span>
          </div>
        ))}
        {(o.delivery_kobo ?? 0) > 0 && (
          <div>
            <span>{o.zone ? `Delivery · ${o.zone}` : "Delivery"}</span>
            <span>{naira(o.delivery_kobo ?? 0)}</span>
          </div>
        )}
      </div>
      {o.note && <p className="tk-slip-say">“{o.note}”</p>}
      {stranger && <Stranger x={x} />}
      {chooses(o) && <How id={m.id} o={o} later={later} onLater={onLater} disabled={off} />}
      <div className="tk-approval-facts tk-slip-facts">
        {!stranger && !chooses(o) && unaskedPays(o) && <span>{unaskedPays(o)}</span>}
        {where && <span>{where}</span>}
      </div>
    </>
  );
}

/** Several orders, one for each business: each with how it is paid, and,
 * once sent, where it stands if they differ. */
function Several({ m, orders, asked, later, onLater, off, said }: { m: TaskiemMessage; orders: TaskiemPurchaseOrder[]; asked: boolean; later: ReadonlySet<string>; onLater: (order: string, v: boolean) => void; off: boolean; said: boolean }) {
  const stamps = orders.map((x) => buyStamp(x.state));
  const same = stamps.every((s) => s.word === stamps[0]?.word);
  return (
    <>
      <Top
        label={`${orders.length} orders, one for each business`}
        at={m.created_at}
        title={naira(orders.reduce((n, x) => n + x.order.total_kobo, 0))}
        stamp={!asked && same ? stamps[0] : undefined}
        said={said}
      />
      {orders.map((x) => {
        const o = x.order;
        const says = asked ? (chooses(o) ? "" : unaskedPays(o)) : buyStands(x, same);
        return (
          <div className="tk-slip-from" key={o.id} data-testid="buy-from">
            <div className="tot">
              <span>{o.supplier}</span>
              <span>{naira(o.total_kobo)}</span>
            </div>
            <div className="hint">
              {o.reference} · {buyLines(o)}
            </div>
            {asked && chooses(o) && <How id={m.id} o={o} later={later.has(o.id)} onLater={(v) => onLater(o.id, v)} disabled={off} seller={o.supplier} />}
            {says && <div className="hint">{says}</div>}
            {asked && x.business_link && !x.connected && <div className="hint">Not connected yet: at their shop’s prices, and a chat with them opens</div>}
          </div>
        );
      })}
    </>
  );
}

export function ChatBuySlip({
  m,
  p,
  busy = false,
  later,
  onLater,
  onAnswer,
  onDone,
}: {
  m: TaskiemMessage;
  p: TaskiemPurchase;
  /** Something is being said already: nothing is pressed meanwhile. */
  busy?: boolean;
  /** The orders to pay later, by their ids, as chosen here: the chat's, for
   * a "yes" typed to send the same. */
  later: ReadonlySet<string>;
  onLater: (order: string, v: boolean) => void;
  /** The slip answered: done once the chat has what became of it. */
  onAnswer: (reply: string) => Promise<unknown>;
  /** Paid, or on its way: read again. */
  onDone: () => void;
}) {
  const [sent, setSent] = useState<string>();
  const [paying, setPaying] = useState<"wallet" | "transfer">();
  // Answered here: what became of it is said to a screen reader.
  const [mine, setMine] = useState(false);
  const orders = p.orders ?? [];
  const off = busy || sent !== undefined;
  const answer = async (reply: string) => {
    if (off) return;
    setSent(reply);
    setMine(true);
    try {
      await onAnswer(reply);
    } finally {
      setSent(undefined);
    }
  };
  const heard = m.heard?.words.trim() ? m.heard : undefined;
  const slip = (label: string, body: ReactNode, state: string) => (
    <div role="group" className="tk-approval tk-slip" data-testid="chat-buy" data-state={state} aria-label={label}>
      {heard && <HeardQuote heard={heard} />}
      <div className="tk-slip-turn" key={state}>
        {body}
      </div>
    </div>
  );

  if (p.kind === "which") {
    const title = (m.text.split("\n")[0] ?? "").replaceAll("*", "").trim();
    const name = /^Which (.+)\?$/.exec(title)?.[1];
    return slip(
      title,
      <>
        <Top label={name ? `Order to ${name}` : "Your order"} at={m.created_at} title={title} />
        <ul className="tk-slip-picks" aria-label="Businesses">
          {(p.shops ?? []).map((s, i) => (
            <li key={s.id ?? i}>
              <button type="button" className={sent !== undefined && sent === s.id ? "on" : ""} disabled={off || !s.id} onClick={() => s.id && void answer(s.id)}>
                <span>{s.name}</span>
                {s.area && <span className="hint">{s.area}</span>}
              </button>
            </li>
          ))}
        </ul>
      </>,
      "which",
    );
  }

  const first = orders[0];
  if (!first) return null;
  const many = orders.length > 1;

  if (p.kind === "pay") {
    const o = first.order;
    const w = toPayWords(first);
    const due = first.state === "to_pay" && first.may_pay;
    const what = `${naira(o.total_kobo)}, ${o.reference}`;
    return slip(
      `Order to ${o.supplier}`,
      <>
        <Top label={`Order to ${o.supplier}`} at={m.created_at} title={naira(o.total_kobo)} stamp={first.state === "to_pay" ? undefined : { word: w.word, tone: w.tone }} />
        <div className="tk-approval-from">{w.from}</div>
        <div className="tk-approval-facts tk-slip-facts">
          {first.state === "to_pay" && <span className="warn">{w.word}</span>}
          {w.more && <span>{w.more}</span>}
        </div>
        {due && (
          <SlipActs>
            <SlipAct disabled={off} what={what} onClick={() => setPaying("transfer")} testid="buy-pay-transfer">
              Pay by transfer
            </SlipAct>
            <SlipAct disabled={off} what={what} onClick={() => setPaying("wallet")} testid="buy-pay-wallet">
              Pay from wallet
            </SlipAct>
          </SlipActs>
        )}
        <SlipActs>
          <View o={o} />
        </SlipActs>
        {paying && (
          <OrderPaySheet
            order={{ id: o.id, reference: o.reference, seller: o.supplier, amount_kobo: o.total_kobo, by: o.pay?.by, bill: o.pay?.bill }}
            start={paying}
            onClose={() => {
              setPaying(undefined);
              onDone();
            }}
            onPaid={onDone}
          />
        )}
      </>,
      // The sheet stays open as the order turns to paid behind it.
      "pay",
    );
  }

  const asked = buyAsks(p);
  if (asked) {
    const send = many ? (orders.length === 2 ? "Send both" : `Send all ${orders.length}`) : "Send order";
    return slip(
      many ? `${orders.length} orders` : `Order to ${first.order.supplier}`,
      <>
        {many ? (
          <Several m={m} orders={orders} asked later={later} onLater={onLater} off={off} said={false} />
        ) : (
          <One m={m} x={first} later={later.has(first.order.id)} onLater={(v) => onLater(first.order.id, v)} off={off} />
        )}
        {/* Beta: worth a look while it can still be left. */}
        {heard && <HeardNote heard={heard} />}
        <SlipActs>
          <SlipAct quiet disabled={off} what={many ? "these orders" : first.order.reference} onClick={() => void answer("cancel")} testid="buy-cancel">
            {sent === "cancel" ? "Cancelling…" : "Cancel"}
          </SlipAct>
          <SlipAct disabled={off} what={many ? "orders" : first.order.reference} onClick={() => void answer(sendReply(p, later))} testid="buy-send">
            {sent !== undefined && sent !== "cancel" ? "Sending…" : send}
          </SlipAct>
        </SlipActs>
      </>,
      "asked",
    );
  }
  if (many)
    return slip(
      `${orders.length} orders`,
      <>
        <Several m={m} orders={orders} asked={false} later={later} onLater={onLater} off said={mine} />
        {orders.map((x) => (
          <SlipActs key={x.order.id}>
            <View o={x.order} name />
          </SlipActs>
        ))}
      </>,
      "answered",
    );
  const o = first.order;
  return slip(
    `Order to ${o.supplier}`,
    <>
      <Top label={`Order to ${o.supplier}`} at={m.created_at} title={figure(o.total_kobo)} stamp={buyStamp(first.state)} said={mine} />
      <div className="tk-approval-from">
        {o.reference} · {buyLines(o)}
      </div>
      {buyAnswered(first) && <div className="tk-approval-from">{buyAnswered(first)}</div>}
      <SlipActs>
        <View o={o} />
      </SlipActs>
    </>,
    "answered",
  );
}
