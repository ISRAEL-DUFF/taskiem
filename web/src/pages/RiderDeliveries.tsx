import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useSearchParams } from "react-router-dom";
import { get, post, postForm } from "../api";
import { naira } from "../lib/invoices";
import { lagosTime } from "../lib/bookings";
import {
  COULD_NOT,
  RIDER_HINT,
  cashWords,
  RIDER_STEPS,
  deliveryPlace,
  notHomeWords,
  questionFor,
  riderGroups,
  riderHeld,
  riderQuestion,
  riderRef,
  riderRowSub,
  riderStepAt,
  riderStepWord,
  saidQuote,
  saidSub,
  shortCashWords,
  wrongAsk,
  type SaidLine,
} from "../lib/ridervoice";
import type { TradeOrder } from "../lib/tradeorders";
import {
  VOICE_API,
  setVoicePlace,
  type VoiceCommand,
  type VoiceList,
} from "../lib/voice";
import { toast } from "../toast";
import {
  EmptyState,
  ErrorBox,
  Field,
  Item,
  Items,
  Modal,
  PageHeader,
  Row,
  useAction,
  useLoad,
} from "../ui";
import { useVoice } from "../voice";
import { useConfirm } from "./ConfirmSheet";

// Riders by voice on the web (docs/spec/voice.md §33, V6; drawings v6-1
// and v6-2): a rider business's Deliveries (Held, Offered, Done today)
// with the microphone's hint, one delivery with its steps, the pickup,
// the drop while it is held, the cash to collect and what was said, and
// the questions a voice note left (which one, the cash). A step said goes
// through at once, as the tap does: there is no Undo, Wrong one? tells
// the business. The chat's Orders tool shows the same delivery
// (ChatToolForms DeliveryView).

const orderPath = (id: string) => `/v1/trade-orders/${encodeURIComponent(id)}`;

/** While a page shows one delivery, what is said on it is about it. */
export function useVoicePlace(where: string | null) {
  const { pathname } = useLocation();
  useEffect(() => {
    if (!where) return;
    setVoicePlace({ path: pathname, where });
    return () => setVoicePlace(null);
  }, [pathname, where]);
}

/** Read again when a voice note was heard here: it may have moved a delivery. */
function useHeard(reload: () => void) {
  const heard = useVoice()?.heard ?? 0;
  const was = useRef(heard);
  useEffect(() => {
    if (heard === was.current) return;
    was.current = heard;
    reload();
  }, [heard, reload]);
}

/** A rider's questions from a voice note (drawings 4 and 6): which one,
 * or the cash, with a tap for each answer. Nothing while there are none. */
export function RiderQuestions({
  of,
  onAnswered,
}: {
  /** The delivery shown: its questions, and those about no one delivery. */
  of?: string;
  onAnswered?: () => void;
}) {
  const voice = useVoice();
  const heard = voice?.heard ?? 0;
  const load = useLoad(
    () =>
      get<VoiceList>(`${VOICE_API}?tab=to_sort&limit=20`)
        .then((r) =>
          r.commands.filter((c) => riderQuestion(c) && questionFor(c, of)),
        )
        .catch((): VoiceCommand[] => []),
    [heard, of],
  );
  const act = useAction();
  // Type it (the cash): the figure, sent as the answer's words.
  const [typing, setTyping] = useState("");
  const [typed, setTyped] = useState("");
  const answer = (c: VoiceCommand, body: { value: string } | { words: string }) =>
    void act.run(async () => {
      const res = await post<VoiceCommand>(`${VOICE_API}/${c.id}/answer`, body);
      setTyping("");
      setTyped("");
      toast(res.line || "Done");
      load.reload();
      voice?.refresh();
      onAnswered?.();
    }, false);
  const qs = load.data ?? [];
  if (qs.length === 0) return null;
  return (
    <>
      <ErrorBox error={act.error} />
      {qs.map((c) => (
        <section
          key={c.id}
          className="card rider-ask"
          aria-label={c.question || "A question"}
          data-testid="rider-question"
        >
          <h2>{c.question || "Which one?"}</h2>
          <p className="hint">
            {[c.words && `“${c.words}”`, c.reason].filter(Boolean).join(" · ")}
            {" · "}
            <span className="rider-asked">Asked</span>
          </p>
          <div className="voice-answers" role="group" aria-label="Answers">
            {(c.choices ?? []).map((ch) =>
              ch.value === "type" ? (
                <button
                  key={ch.value}
                  type="button"
                  className="voice-answer"
                  aria-expanded={typing === c.id}
                  disabled={act.busy}
                  onClick={() => setTyping(typing === c.id ? "" : c.id)}
                >
                  {ch.label}
                </button>
              ) : (
                <button
                  key={ch.value}
                  type="button"
                  className="voice-answer"
                  disabled={act.busy}
                  onClick={() => answer(c, { value: ch.value })}
                >
                  {ch.label}
                </button>
              ),
            )}
          </div>
          {typing === c.id && (
            <form
              className="rider-type"
              onSubmit={(e) => {
                e.preventDefault();
                const words = cashWords(typed);
                if (words) answer(c, { words });
              }}
            >
              <Field label="Cash you collected (₦)">
                <input
                  inputMode="decimal"
                  autoFocus
                  value={typed}
                  onChange={(e) => setTyped(e.target.value)}
                />
              </Field>
              <button
                type="submit"
                className="primary"
                disabled={act.busy || !cashWords(typed)}
              >
                Answer
              </button>
            </form>
          )}
        </section>
      ))}
    </>
  );
}

/** What the rider said on a delivery (drawing 2), with who was told, and
 * Wrong one? while it can still be sent. */
export function RiderSaid({
  said,
  business,
  reference,
  onWrong,
}: {
  said: SaidLine[] | undefined;
  /** Who Wrong one? tells, and the delivery it names. */
  business: string;
  reference: string;
  onWrong?: () => void;
}) {
  const { confirm, node } = useConfirm();
  const act = useAction();
  const lines = said ?? [];
  if (lines.length === 0) return null;
  const wrong = (l: SaidLine) =>
    void (async () => {
      if (
        !l.command_id ||
        !(await confirm(wrongAsk({ business, ref: reference })))
      )
        return;
      await act.run(async () => {
        const res = await post<VoiceCommand>(
          `${VOICE_API}/${l.command_id}/wrong`,
          {},
        );
        toast(res.line || `${business} was told`);
        onWrong?.();
      }, false);
    })();
  return (
    <section aria-labelledby="rider-said" data-testid="rider-said">
      <h2 id="rider-said">Said</h2>
      <ErrorBox error={act.error} />
      <Items label="What you said">
        {lines.map((l, i) => (
          <Row
            key={`${l.at}-${i}`}
            icon="mic"
            title={saidQuote(l)}
            sub={<span className="sub">{saidSub(l, "rider")}</span>}
            testid="rider-said-line"
          >
            {l.wrong && l.command_id && (
              <button
                type="button"
                className="small"
                disabled={act.busy}
                onClick={() => wrong(l)}
              >
                Wrong one?
                <span className="sr-only">{` ${saidQuote(l)}`}</span>
              </button>
            )}
          </Row>
        ))}
      </Items>
      {node}
    </section>
  );
}

/** Customer not home (drawing 5): what the customer was sent, and that
 * the business was told. */
export function NotHome({ o }: { o: TradeOrder }) {
  const w = notHomeWords(o);
  if (!w) return null;
  return (
    <div className="warning" role="note" data-testid="rider-not-home">
      <strong>{w.title}</strong>
      <div className="hint">
        {(o.said ?? []).some((l) => l.step === "not_home") && "You said it. "}
        {w.body}
      </div>
    </div>
  );
}

/** Delivered when the business asks for a photo (drawing 3): the step
 * waits for it; Take the photo opens the camera and it is done. */
export function PhotoSheet({
  o,
  said,
  cash = false,
  onClose,
  onDone,
}: {
  o: TradeOrder;
  said: boolean;
  /** The customer paid in cash: delivered with the cash. */
  cash?: boolean;
  onClose: () => void;
  onDone: (line: string) => void;
}) {
  const act = useAction();
  const send = (file: File | undefined) => {
    if (!file) return;
    void act.run(async () => {
      const form = new FormData();
      form.append("photo", file);
      await postForm(`${orderPath(o.id)}/${cash ? "cash" : "delivered"}`, form);
      onDone(`Delivered ${riderRef(o.order_reference)}${cash ? ", cash received" : ""}`);
    }, false);
  };
  return (
    <Modal title="Delivered needs a photo" onClose={onClose}>
      <p className="hint" data-testid="rider-photo-ask">
        {o.buyer_name} asks for one on every delivery.{" "}
        {said
          ? "You said “delivered”: take the photo and it is done."
          : "Take the photo and it is done."}
        {cash && (
          <> This records that you took {naira(o.delivery?.cash_kobo ?? 0)} in cash.</>
        )}
      </p>
      <ErrorBox error={act.error} />
      <div className="row-actions rider-photo-acts">
        <label className={`button primary${act.busy ? " disabled" : ""}`}>
          Take the photo
          <input
            className="sr-only"
            type="file"
            accept="image/*"
            capture="environment"
            disabled={act.busy}
            onChange={(e) => send(e.target.files?.[0])}
            data-testid="rider-photo-input"
          />
        </label>
        <button type="button" className="link" onClick={onClose}>
          Not yet
        </button>
      </div>
    </Modal>
  );
}

/** Could not deliver: why, one tap each; the business is told and takes it back. */
export function CouldNotSheet({
  o,
  busy,
  onClose,
  onWhy,
}: {
  o: TradeOrder;
  busy: boolean;
  onClose: () => void;
  onWhy: (reason: string) => void;
}) {
  return (
    <Modal title={`Why could you not deliver ${riderRef(o.order_reference)}?`} onClose={onClose}>
      <p className="hint">
        {o.buyer_name} is told, and says whether it goes out again.
      </p>
      <div className="why-list" role="group" aria-label="Reasons" data-testid="rider-could-not">
        {COULD_NOT.map(([reason, words]) => (
          <button
            key={reason}
            type="button"
            disabled={busy}
            onClick={() => onWhy(reason)}
          >
            {words}
          </button>
        ))}
      </div>
    </Modal>
  );
}

/** A rider business's Deliveries (drawing 1): Held, Offered and Done
 * today as chips, a row each, and what to say. */
export function RiderDeliveriesList({
  orders,
  onAnswered,
}: {
  orders: TradeOrder[];
  onAnswered: () => void;
}) {
  const voice = useVoice();
  useHeard(onAnswered);
  const g = riderGroups(orders);
  const [shown, setShown] = useState<"held" | "offered" | "done" | null>(null);
  const chips: ["held" | "offered" | "done", string, number][] = [
    ["held", "Held", g.held.length],
    ["offered", "Offered", g.offered.length],
    ["done", "Done today", g.done.length],
  ];
  const section = (
    key: "held" | "offered" | "done",
    title: string,
    list: TradeOrder[],
  ) =>
    (shown === null || shown === key) &&
    list.length > 0 && (
      <section aria-labelledby={`rider-${key}`} key={key}>
        <h2 id={`rider-${key}`} className="rider-head">
          {title}
        </h2>
        <Items label={title}>
          {list.map((o) => (
            <Item
              key={o.id}
              to={`/trade-orders/${encodeURIComponent(o.id)}`}
              icon={key === "done" ? "check" : "package"}
              tone={key === "done" ? "ok" : o.status === "arrived" ? "warn" : undefined}
              title={`${riderRef(o.order_reference)} · ${o.buyer_name}`}
              sub={riderRowSub(o)}
              side={
                key === "done" ? (
                  naira(o.total_kobo)
                ) : (
                  <span
                    className={
                      o.status === "arrived" || o.status === "received"
                        ? "rider-step warn"
                        : "rider-step"
                    }
                  >
                    {riderStepWord(o.status)}
                  </span>
                )
              }
              testid="rider-delivery"
            />
          ))}
        </Items>
      </section>
    );
  const nothing = g.held.length + g.offered.length + g.done.length === 0;
  return (
    <>
      <div className="rider-chips" role="group" aria-label="Show">
        {chips.map(([k, w, n]) => (
          <button
            key={k}
            type="button"
            aria-pressed={shown === k}
            onClick={() => setShown(shown === k ? null : k)}
          >
            {n > 0 ? `${w} · ${n}` : w}
          </button>
        ))}
      </div>
      <RiderQuestions onAnswered={onAnswered} />
      {section("held", "Held", g.held)}
      {section("offered", "Offered", g.offered)}
      {section("done", "Done today", g.done)}
      {nothing && (
        <EmptyState icon="package">
          Nothing held or offered now. A business’s delivery arrives here when
          it offers you one.
        </EmptyState>
      )}
      {voice?.on && (
        <p className="hint rider-hint" data-testid="rider-hint">
          {RIDER_HINT}
        </p>
      )}
    </>
  );
}

/** One delivery as the rider sees it (drawings 2, 3, 5 and 6). */
export function RiderDeliveryPage({
  o,
  reload,
}: {
  o: TradeOrder;
  reload: () => void;
}) {
  const [params, setParams] = useSearchParams();
  const { confirm, node } = useConfirm();
  const act = useAction();
  const d = o.delivery;
  const c = d?.customer;
  const at = riderStepAt(o.status);
  const held = riderHeld(o);
  const photoAsked = params.get("photo") === "1";
  const [photo, setPhoto] = useState(false);
  const [couldNot, setCouldNot] = useState(false);
  useVoicePlace(deliveryPlace(riderRef(o.order_reference)));
  useHeard(reload);
  // Delivered said by voice waits for the photo, at the door or still
  // on the way (needs_photo): Take the photo is offered either way.
  const waitsPhoto = !!o.needs_photo && held;
  const proof = (!!d?.proof_required && o.status === "arrived") || waitsPhoto;
  const short = held ? shortCashWords(o) : "";
  const showPhoto = proof && !short && (photo || photoAsked);
  const closePhoto = () => {
    setPhoto(false);
    if (photoAsked) {
      params.delete("photo");
      setParams(params, { replace: true });
    }
  };
  const step = (s: string, line: string, body?: { reason: string }) =>
    void act.run(async () => {
      await post(`${orderPath(o.id)}/${s}`, body);
      setCouldNot(false);
      toast(line);
      reload();
    }, false);
  const cash = d?.cash_kobo ?? 0;
  // Not paid yet: the cash is what delivers it. Paid by transfer, the
  // order says so and it is Delivered again.
  const takeCash = cash > 0 && (o.status === "arrived" || waitsPhoto);
  const next = short
    ? undefined
    : waitsPhoto
    ? { s: "delivered", word: "Take the photo", line: `Delivered ${riderRef(o.order_reference)}` }
    : o.status === "received"
      ? { s: "accept", word: "Accept", line: `Taking ${riderRef(o.order_reference)}` }
      : o.status === "accepted"
        ? { s: "picked_up", word: "Picked up", line: `Picked up ${riderRef(o.order_reference)}` }
        : o.status === "dispatched"
          ? { s: "arrived", word: "At the door", line: `At the door with ${riderRef(o.order_reference)}` }
          : takeCash
            ? { s: "cash", word: "Cash received", line: `Delivered ${riderRef(o.order_reference)}, cash received` }
          : o.status === "arrived"
            ? { s: "delivered", word: "Delivered", line: `Delivered ${riderRef(o.order_reference)}` }
            : undefined;
  const cant = async () => {
    if (
      await confirm({
        title: `Pass on ${riderRef(o.order_reference)}?`,
        body: "It goes to another rider.",
        ok: "Can't take it",
        danger: true,
      })
    )
      step("cant", `Passed on ${riderRef(o.order_reference)}`);
  };
  const notHome = async () => {
    const who = c?.name || "The customer";
    if (
      await confirm({
        title: "Customer not home?",
        body: `${who} is sent: “Your rider is at your door and could not reach you”, with your number, and ${o.buyer_name} is told. The delivery stays at the door.`,
        ok: "Tell them",
      })
    )
      step("not_home", `${riderRef(o.order_reference)}: ${who} told you’re at the door · ${o.buyer_name} told`);
  };
  const tookCash = async () => {
    if (
      !(await confirm({
        title: `You took ${naira(cash)} in cash?`,
        body: `It marks ${riderRef(o.order_reference)} delivered and paid. You hand the cash to ${o.buyer_name}.`,
        ok: "Cash received",
      }))
    )
      return;
    if (proof) setPhoto(true);
    else step("cash", `Delivered ${riderRef(o.order_reference)}, cash received`);
  };
  return (
    <>
      <p className="crumbs">
        <Link to="/trade-orders" aria-label="Back to Deliveries">
          Deliveries
        </Link>
      </p>
      <PageHeader title={riderRef(o.order_reference)} />
      <p className="hint rider-sub">
        {o.buyer_name} · fee {naira(o.total_kobo)}
      </p>
      <section className="hero" aria-label="The delivery" data-testid="rider-hero">
        <div className="hero-top">
          <span className="hero-label">
            {cash > 0 && o.status !== "delivered" ? "Cash to collect" : "Your fee"}
          </span>
          <span className="hero-tag">{riderStepWord(o.status)}</span>
        </div>
        <div className="hero-amount">
          {naira(cash > 0 && o.status !== "delivered" ? cash : o.total_kobo)}
        </div>
        <p className="hero-sub">
          {o.buyer_name}
          {d?.drop_area ? ` · to ${d.drop_area}` : ""}
        </p>
      </section>
      {at >= 0 && (
        <ol className="rider-steps" aria-label="Steps" data-testid="rider-steps">
          {RIDER_STEPS.map((w, i) => (
            <li
              key={w}
              className={i < at ? "done" : i === at ? "now" : ""}
              aria-current={i === at ? "step" : undefined}
            >
              {w}
            </li>
          ))}
        </ol>
      )}
      <ErrorBox error={act.error} />
      <RiderQuestions of={riderRef(o.order_reference)} onAnswered={reload} />
      <NotHome o={o} />
      {short && (
        <div className="warning" role="note" data-testid="rider-short">
          <strong>The cash was short</strong>
          <div className="hint">{short}</div>
        </div>
      )}
      {d?.pickup && o.status !== "delivered" && (
        <section aria-labelledby="rider-pickup">
          <h2 id="rider-pickup" className="rider-head">
            Pick up
          </h2>
          <Items label="Pick up">
            <Row
              icon="place"
              title={d.pickup}
              sub={
                <span className="sub">
                  {d.picked_up_at
                    ? `picked up ${lagosTime(d.picked_up_at)}`
                    : o.buyer_name}
                </span>
              }
            >
              {d.pickup_link && (
                <a className="button small" href={d.pickup_link} target="_blank" rel="noreferrer">
                  Map<span className="sr-only"> to the pickup</span>
                </a>
              )}
            </Row>
          </Items>
        </section>
      )}
      <section aria-labelledby="rider-drop">
        <h2 id="rider-drop" className="rider-head">
          Drop
        </h2>
        <Items label="Drop">
          <Row
            icon="members"
            title={held && c?.name ? c.name : d?.drop_area || "The area is on the order"}
            sub={
              <span className="sub">
                {[
                  held ? c?.phone : "",
                  c?.address,
                  c?.landmark,
                  !held && d?.drop_area ? "the customer shows once you take it" : "",
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </span>
            }
            testid="rider-drop"
          >
            {held && c?.phone && (
              <a className="button small" href={`tel:${c.phone}`}>
                Call<span className="sr-only"> {c.name || "the customer"}</span>
              </a>
            )}
            {held && c?.pin && (
              <a className="button small" href={c.pin} target="_blank" rel="noreferrer">
                Open the map
              </a>
            )}
          </Row>
          {cash > 0 && o.status !== "delivered" && (
            <Row
              icon="money"
              title="Cash at the door"
              sub={<span className="sub">{`${naira(cash)} to collect`}</span>}
              testid="rider-cash"
            />
          )}
        </Items>
      </section>
      <RiderSaid
        said={o.said}
        business={o.buyer_name}
        reference={riderRef(o.order_reference)}
        onWrong={reload}
      />
      {(next || short) && (
        <div className="rider-acts">
          {next && (
            <button
              type="button"
              className="primary"
              disabled={act.busy}
              onClick={() =>
                next.s === "cash"
                  ? void tookCash()
                  : next.s === "delivered" && proof
                    ? setPhoto(true)
                    : step(next.s, next.line)
              }
              data-testid="rider-next"
            >
              {next.word}
            </button>
          )}
          {takeCash && !waitsPhoto && (
            <p className="hint" data-testid="rider-cash-hint">
              Paid by transfer? This becomes Delivered once the money arrives.
            </p>
          )}
          <div className="toolbar">
            {(o.status === "dispatched" || o.status === "arrived") && (
              <button
                type="button"
                className="link"
                disabled={act.busy}
                onClick={() => setCouldNot(true)}
              >
                Could not deliver
              </button>
            )}
            {o.status === "arrived" && (
              <button
                type="button"
                className="link"
                disabled={act.busy}
                onClick={() => void notHome()}
                data-testid="rider-not-home-button"
              >
                Customer not home
              </button>
            )}
            {o.status === "received" && (
              <button
                type="button"
                className="link"
                disabled={act.busy}
                onClick={() => void cant()}
              >
                Can&apos;t deliver
              </button>
            )}
          </div>
        </div>
      )}
      {showPhoto && (
        <PhotoSheet
          o={o}
          said={photoAsked || waitsPhoto}
          cash={takeCash}
          onClose={closePhoto}
          onDone={(line) => {
            closePhoto();
            toast(line);
            reload();
          }}
        />
      )}
      {couldNot && (
        <CouldNotSheet
          o={o}
          busy={act.busy}
          onClose={() => setCouldNot(false)}
          onWhy={(reason) =>
            step("could_not", `${o.buyer_name} is told you could not deliver ${riderRef(o.order_reference)}`, { reason })
          }
        />
      )}
      {node}
    </>
  );
}
