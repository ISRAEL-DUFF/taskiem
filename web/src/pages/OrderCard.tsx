// An order's card in a person's chat with a business, as it is now
// (docs/spec/busy-day.md, phase 6; the founder's drawing): "Order ·
// P-NT5A5Y" with the state's pill, the figure, what is in it and whether
// it is paid, the business's steps as a bar in parts (green as far as it
// went, the step it is at in bold), where it is in words, the items taken
// off with what goes back, how long the place's orders usually take, and
// on the person's side Rate your order (a sheet) or the rating given. The
// card is the only place the customer sees each step in the app; it is
// read again with the chat's messages. The business sees the same card
// without Rate.
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { get, post } from "../api";
import { Icon } from "../icons";
import { KitField, Pill, Sheet } from "../kit";
import { cardFigure, cardKicker, type AppCard } from "../lib/personchat";
import {
  MAX_RATING_WORDS,
  businessRowLine,
  orderKicker,
  orderLine,
  orderPill,
  ratingBody,
  removedWords,
  riderCall,
  shownAsWords,
  starsWords,
  stepBar,
  usualWords,
  type OrderCardLive,
  type PersonRating,
} from "../lib/orderCard";
import { directionsTo } from "../lib/orderPlaces";
import { placeLine } from "../lib/sellercheckout";
import { ErrorBox, fmtTime, Skeleton, useAction, useLoad } from "../ui";
import { VoiceTextarea } from "../voiceType";
import { toast } from "../toast";

/** An order card with its order now. `onRate` (the person's side only)
 * opens the rating sheet. */
export function OrderCardView({ card, order, actions, onRate }: { card: AppCard; order: OrderCardLive; actions?: ReactNode; onRate?: () => void }) {
  const kind = cardKicker(card);
  const kicker = orderKicker(kind, card.reference);
  const pill = orderPill(order);
  const figure = cardFigure(card);
  const line = orderLine(card);
  const bar = stepBar(order);
  const usual = usualWords(order.usual_minutes);
  const call = riderCall(order);
  const at = order.pickup_from;
  const from = at?.address ? { name: at.name, address: at.address, hours: placeLine(at).hours } : undefined;
  const rate = !!onRate && !!order.can_rate;
  const stars = order.rated && order.stars ? order.stars : 0;
  const names = useRef<HTMLOListElement>(null);
  const fits = useNamesFit(names, bar?.parts.map((p) => p.name) ?? []);
  return (
    <article className="tk-ref app-card oc" aria-label={`${kicker}: ${pill.label}`} data-testid="app-card" data-type="order" data-stage={order.stage}>
      <div className="oc-top">
        <span className="tk-kicker oc-kicker">{kicker}</span>
        <span className="oc-pill" data-testid="order-card-pill">
          <Pill tone={pill.tone}>{pill.label}</Pill>
        </span>
      </div>
      <div className="oc-body">
        {figure && <span className="oc-figure">{figure}</span>}
        {line && (
          <span className="oc-line" data-testid="order-card-what">
            {line}
          </span>
        )}
        {bar && (
          <div className="oc-steps" data-testid="order-card-steps">
            <div className="oc-bar" role="img" aria-label={bar.label}>
              {bar.parts.map((p, i) => (
                <span key={i} className={p.done ? "done" : undefined} />
              ))}
            </div>
            <ol
              ref={names}
              className={fits ? "oc-names" : "oc-names inline"}
              aria-label="Steps"
              style={fits ? { gridTemplateColumns: `repeat(${bar.parts.length}, minmax(0, 1fr))` } : undefined}
            >
              {bar.parts.map((p, i) => (
                <li key={i} className={`${p.now ? "now" : ""}${p.done ? " done" : ""}`.trim() || undefined} aria-current={p.now ? "step" : undefined}>
                  {p.name}
                  <span className="sr-only">{p.now ? ", now" : p.done ? ", done" : ", to come"}{p.done && p.at ? `, ${fmtTime(p.at)}` : ""}</span>
                </li>
              ))}
            </ol>
          </div>
        )}
        {((!!order.line && !from) || !!call || !!order.removed?.length || !!usual || !!order.rated) && (
          <ul className="oc-notes">
            {order.line && !from && (
              <li className="oc-where" data-testid="order-card-where">
                {order.line}
              </li>
            )}
            {call && (
              <li className="oc-rider" data-testid="order-card-rider">
                <Icon name="phone" />
                <span>
                  {call.name} ·{" "}
                  <a href={call.href} aria-label={`Call ${call.name} on ${call.phone}`}>
                    {call.phone}
                  </a>
                </span>
              </li>
            )}
            {order.removed?.map((r, i) => (
              <li key={i} className="oc-removed" data-testid="order-card-removed">
                {removedWords(r)}
              </li>
            ))}
            {usual && (
              <li className="oc-usual" data-testid="order-card-usual">
                <Icon name="clock" />
                {usual}
              </li>
            )}
            {order.rated && (
              <li className="oc-rated" data-testid="order-card-rated">
                You rated it
                {stars > 0 && <Stars value={stars} />}
              </li>
            )}
          </ul>
        )}
        {from?.address && (
          <div className="tk-card-line" data-testid="order-card-pickup">
            <Icon name="store" />
            <span className="tk-card-line-words">
              <b>Pick up from {from.name}</b>
              <small>{[from.address, from.hours].filter(Boolean).join(" · ")}</small>
            </span>
            {onRate && (
              <a className="tk-link" href={directionsTo(from.address)} target="_blank" rel="noreferrer">
                Directions<span className="sr-only"> to {from.name}</span>
              </a>
            )}
          </div>
        )}
      </div>
      {(actions || rate) && (
        <span className="tk-ref-foot">
          {actions}
          {rate && (
            <button type="button" className="tk-btn primary" onClick={onRate} data-testid="order-card-rate">
              Rate your {kind === "Booking" ? "booking" : "order"}
              <span className="sr-only"> {card.reference}</span>
            </button>
          )}
        </span>
      )}
    </article>
  );
}

/** Whether each step's name fits under its part of the bar, word by word
 * (the business names its steps, up to 30 letters): where one would be
 * broken, the names go on one line under the bar instead. */
function useNamesFit(ref: RefObject<HTMLOListElement | null>, names: string[]): boolean {
  const [fits, setFits] = useState(true);
  const key = names.join("\n");
  useLayoutEffect(() => {
    const el = ref.current;
    const ctx = el && typeof document !== "undefined" ? document.createElement("canvas").getContext("2d") : null;
    if (!el || !ctx || names.length === 0) return;
    const look = () => {
      const cs = getComputedStyle(el);
      // The step it is at is bold: measured bold, so it fits too.
      ctx.font = `700 ${cs.fontSize} ${cs.fontFamily}`;
      const longest = Math.max(...names.flatMap((n) => n.split(/\s+/).map((w) => ctx.measureText(w).width)));
      const gap = parseFloat(cs.columnGap) || 0;
      const column = (el.clientWidth - gap * (names.length - 1)) / names.length;
      setFits(el.clientWidth === 0 || longest <= column);
    };
    look();
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(look);
    ro.observe(el);
    return () => ro.disconnect();
  }, [ref, key]);
  return fits;
}

/** Stars given, to look at: one label for all five. */
export function Stars({ value }: { value: number }) {
  return (
    <span className="oc-stars" role="img" aria-label={starsWords(value)}>
      {[1, 2, 3, 4, 5].map((n) => (
        <span key={n} className={n <= value ? "on" : undefined}>
          <Icon name="star" />
        </span>
      ))}
    </span>
  );
}

/** Five buttons, "1 star" to "5 stars", the one chosen pressed. */
function StarPick({ value, what, onPick, disabled }: { value: number; what: string; onPick: (n: number) => void; disabled?: boolean }) {
  return (
    <span className="oc-pick" role="group" aria-label={`Stars for ${what}`}>
      {[1, 2, 3, 4, 5].map((n) => (
        <button key={n} type="button" className={n <= value ? "on" : undefined} aria-pressed={value === n} disabled={disabled} onClick={() => onPick(value === n ? 0 : n)}>
          <Icon name="star" />
          <span className="sr-only">{starsWords(n)}</span>
        </button>
      ))}
    </span>
  );
}

/** Rate your order: each item's stars, the business's, optional words;
 * Send with one star at least. */
export function RateSheet({ chat, reference, onClose, onRated }: { chat: string; reference: string; onClose: () => void; onRated: () => void }) {
  const path = `/v1/me/chats/${encodeURIComponent(chat)}/ratings/${encodeURIComponent(reference)}`;
  const [items, setItems] = useState<Record<string, number>>({});
  const [business, setBusiness] = useState(0);
  const [words, setWords] = useState("");
  const [shut, setShut] = useState(false);
  const r = useLoad(async () => {
    const got = await get<PersonRating>(path);
    if (got.rated_at) {
      setItems(Object.fromEntries(got.items.map((x) => [x.item_id, x.stars ?? 0])));
      setBusiness(got.business_stars ?? 0);
      setWords(got.words ?? "");
    }
    return got;
  }, [path]);
  const act = useAction();
  // Beside the chat on a wide screen the sheet holds no focus of its own:
  // closed, the focus goes back to what opened it (Rate your order).
  const [opener] = useState(() => (document.activeElement instanceof HTMLElement ? document.activeElement : null));
  useEffect(
    () => () => {
      const at = document.activeElement;
      if (opener?.isConnected && (!at || at === document.body || !at.isConnected)) opener.focus();
    },
    [opener],
  );
  const x = r.data;
  const title = x?.booking ? "Rate your booking" : "Rate your order";
  const body = ratingBody(business, items, words);
  const open = !!x?.can_rate;
  const send = () =>
    void act.run(async () => {
      if (!body) return;
      await post(path, body);
      toast("Thanks. Your rating is sent", "success");
      onRated();
      setShut(true);
    }, false);
  return (
    <Sheet
      title={title}
      sub={reference}
      onClose={onClose}
      shut={shut}
      testid="rate-sheet"
      footer={
        <div className="oc-rate-foot">
          <button type="button" className="tk-btn" onClick={() => setShut(true)} data-testid="rate-cancel">
            {open ? "Cancel" : "Close"}
          </button>
          {open && (
            <button type="button" className="tk-btn primary" disabled={!body || act.busy} onClick={send} data-testid="rate-send">
              {act.busy ? "Sending…" : "Send"}
            </button>
          )}
        </div>
      }
    >
      <div className="tk-sheet-list oc-rate-list">
        {r.error ? (
          <ErrorBox error={r.error} />
        ) : !x ? (
          <Skeleton rows={3} label="Loading your order…" />
        ) : !x.can_rate ? (
          <p role="status" data-testid="rate-closed">
            {x.closed || "This can't be rated now."}
          </p>
        ) : (
          <div className="oc-rate">
            <ul className="oc-rate-rows" aria-label="What to rate">
              {x.items.map((it) => (
                <li key={it.item_id} className="oc-rate-row" data-testid="rate-item">
                  <span className="oc-rate-name">{it.name}</span>
                  <StarPick value={items[it.item_id] ?? 0} what={it.name} disabled={act.busy} onPick={(n) => setItems((cur) => ({ ...cur, [it.item_id]: n }))} />
                </li>
              ))}
              <li className="oc-rate-row" data-testid="rate-business">
                <span className="oc-rate-name">{x.business}</span>
                <span className="oc-rate-sub">{businessRowLine(x.booking)}</span>
                <StarPick value={business} what={x.business} disabled={act.busy} onPick={setBusiness} />
              </li>
            </ul>
            {!body && <p className="oc-rate-hint">Tap a star to rate.</p>}
            <KitField label="Your words (optional)" hint={shownAsWords(x)}>
              <VoiceTextarea rows={3} maxLength={MAX_RATING_WORDS} value={words} onChange={(e) => setWords(e.target.value)} data-testid="rate-words" />
            </KitField>
            <ErrorBox error={act.error} />
          </div>
        )}
      </div>
    </Sheet>
  );
}
