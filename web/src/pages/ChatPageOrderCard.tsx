import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Link } from "react-router-dom";
import { get, post } from "../api";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import type { ChatAlert } from "../lib/alerts";
import { naira } from "../lib/invoices";
import { batchKey, type BatchResult } from "../lib/orderQueue";
import {
  alsoWords,
  NEXT_WORDS,
  noAddressWords,
  pageOrderState,
  pageOrderSteps,
  pageOrderWhat,
  parsePageOrder,
  ratingLine,
  riderFirst,
  riderLine,
  stepOf,
  type PageOrderCard,
} from "../lib/pageorder";
import { toast } from "../toast";
import { ApproveSheet, RiderSheet } from "./ChatAlerts";
import { PickupAddressSheet } from "./PickupAddress";

// The order card of the Taskiem chat (api/chat_page_order.go,
// api/order_finish.go): one card an order, changing in place, asking only
// what comes next. For delivery: Give to a rider, or I'll deliver it
// myself; while a rider was asked or has it, who and how far, with nothing
// to press; Delivered only once it is out. For pickup: It's ready, then
// They've collected it. With no riders, the business delivers it itself, or
// adds one. While new, Decline and Accept decide its "Needs your OK".

type Sheet = { kind: "approve"; decision: "approved" | "rejected"; from: DOMRect } | { kind: "rider" | "address"; from: DOMRect };

/** Its cancel is on the card only when nothing else is asked of it. */
const CANCELS = new Set(["accepted", "awaiting_payment", "paid", "price_changed"]);

/** Steps as a bar and their words, as a document card's (Conversation.tsx CardFrame). */
function Steps({ steps, step, label }: { steps: string[]; step: number; label: string }) {
  const cols = { gridTemplateColumns: `repeat(${steps.length}, minmax(0, 1fr))` };
  return (
    <span className="tk-progress">
      <span className="tk-progress-bar" style={cols} role="img" aria-label={`${label}${steps[step]}: step ${step + 1} of ${steps.length}`}>
        {steps.map((w, i) => (
          <span key={w} className={i <= step ? "done" : ""} />
        ))}
      </span>
      <span className="tk-progress-words" style={cols} aria-hidden="true">
        {steps.map((w, i) => (
          <span key={w} className={i === step ? "now" : ""}>
            {w}
          </span>
        ))}
      </span>
    </span>
  );
}

export function ChatPageOrderCard({ id, text }: { id: string; text: string }) {
  const { can } = useAuth();
  const [now, setNow] = useState<PageOrderCard | null>(() => parsePageOrder(text));
  const [sheet, setSheet] = useState<Sheet>();
  const [busy, setBusy] = useState(false);
  const [, setTick] = useState(0);
  const ref = useRef<HTMLElement>(null);
  const more = useRef<HTMLDetailsElement>(null);
  // The chat read again (or the stream): the order as it stands.
  useEffect(() => {
    const c = parsePageOrder(text);
    if (c) setNow(c);
  }, [text]);
  // While a rider was asked: the minutes they have left.
  const asked = now?.rider?.status === "offered";
  useEffect(() => {
    if (!asked) return;
    const t = setInterval(() => setTick((n) => n + 1), 30_000);
    return () => clearInterval(t);
  }, [asked]);
  if (!now) return null;
  const c = now;
  const from = () => ref.current?.getBoundingClientRect() ?? new DOMRect();
  const again = () =>
    get<{ message: TaskiemMessage }>(`/v1/taskiem-chat/page-orders/${encodeURIComponent(id)}`).then(
      (r) => {
        const got = parsePageOrder(r.message.text);
        if (got) setNow(got);
      },
      () => undefined,
    );
  const kicker = `Order · ${c.reference}`;
  if (c.gone)
    return (
      <article className="tk-alert tk-page-order" aria-label={kicker} data-testid="page-order-card">
        <span className="tk-kicker">{kicker}</span>
      </article>
    );
  const st = pageOrderState(c);
  const steps = pageOrderSteps(c);
  const may = can("storefront.manage") || can("order.handle");
  const named = <span className="sr-only">: {kicker}</span>;
  const rating = ratingLine(c);
  // The approval and rider sheets take the card as the alert they stand for.
  const asAlert: ChatAlert = {
    key: `page_order:${c.reference}`,
    kind: c.approval ? "approval" : "rider",
    at: c.approval?.requested_at ?? new Date().toISOString(),
    title: `Order ${c.reference} · ${naira(c.total_kobo)}`,
    line: pageOrderWhat(c),
    reference: c.reference,
    approval: c.approval,
  };
  const orderPath = `/v1/storefront/orders/${encodeURIComponent(c.reference)}`;
  const run = async (f: () => Promise<string | undefined>) => {
    if (busy) return;
    setBusy(true);
    try {
      const said = await f();
      if (said) toast(said);
      await again();
    } catch (e) {
      toast(e instanceof Error ? e.message : "It was not changed. Try again.", "error");
    } finally {
      setBusy(false);
    }
  };
  /** One of the card's actions: what it needs next, or the other way. */
  const act = (what: string) => {
    if (what === "give_rider" || what === "give_other") return setSheet({ kind: "rider", from: from() });
    if (what === "pay_fee")
      return void run(async () => {
        await post(`${orderPath}/confirm`, {});
        return `${c.rider ? riderFirst(c.rider) : "The rider"}'s fee is on its way`;
      });
    const step = stepOf(what, c.reference);
    if (!step) return;
    void run(async () => {
      const r = await post<BatchResult>("/v1/orders/batch", { action: step.action, references: [c.reference], key: batchKey() });
      const no = r.not_moved[0];
      if (no) throw new Error(no.why);
      return step.said;
    });
  };
  const mayCancel = may && !c.rider && !c.self && CANCELS.has(c.status ?? "");
  const cancel = () => {
    if (!confirm(`Cancel order ${c.reference}? The customer is told. If they paid, the money is due back to them, refunded from the order.`)) return;
    void run(async () => {
      await post(`${orderPath}/cancel`, {});
      return `Order ${c.reference} cancelled. The customer is told`;
    });
  };
  const next = may ? NEXT_WORDS[c.next ?? ""] : "";
  const also = may ? (c.also ?? []).map((what) => ({ what, words: alsoWords(what, c.rider) })).filter((x) => x.words) : [];
  return (
    <article ref={ref} className="tk-alert tk-page-order" aria-label={`${kicker}, ${st.word}`} data-testid="page-order-card" data-status={c.status}>
      <span className="tk-leak-head">
        <span className="tk-kicker">{kicker}</span>
        <span className="tk-page-order-end">
          <span className={`tk-pill ${st.tone}`} data-testid="page-order-pill">
            {st.word}
          </span>
          <details className="tk-page-order-more" ref={more}>
            <summary aria-label={`More: ${kicker}`}>
              <Icon name="more" />
            </summary>
            <span className="tk-page-order-menu">
              <Link to={`/storefront/orders/${encodeURIComponent(c.reference)}`}>Open the order</Link>
              {may && c.rider && c.also?.includes("delivered_for_rider") && (
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => {
                    more.current?.removeAttribute("open");
                    if (c.rider && confirm(`Mark ${c.reference} delivered for ${riderFirst(c.rider)}? Only when it reached the customer. They are told, and the order is done.`)) act("delivered_for_rider");
                  }}
                >
                  Mark delivered for {riderFirst(c.rider)}
                </button>
              )}
              {mayCancel && (
                <button
                  type="button"
                  className="danger"
                  disabled={busy}
                  onClick={() => {
                    more.current?.removeAttribute("open");
                    cancel();
                  }}
                >
                  Cancel order
                </button>
              )}
            </span>
          </details>
        </span>
      </span>
      <span className="tk-page-order-what">
        <span className="tk-alert-title tk-page-order-total">{naira(c.total_kobo)}</span>
        <span className="tk-alert-line">{pageOrderWhat(c)}</span>
      </span>
      {st.step !== undefined && <Steps steps={steps} step={st.step} label="" />}
      {c.rider && (
        <span className="tk-page-order-rider" data-testid="page-order-rider">
          <span className="tk-page-order-rider-head">
            <span>
              <b>{c.rider.name}</b>
              <span className="tk-alert-line" data-testid="page-order-rider-state">
                {riderLine(c.rider)}
              </span>
            </span>
            {c.rider.phone && !c.rider.phone.includes("•") && c.rider.status !== "delivered" && (
              <a className="tk-page-order-call" href={`tel:${c.rider.phone}`}>
                Call<span className="sr-only"> {c.rider.name}</span>
              </a>
            )}
          </span>
          {rating && (
            <span className="tk-page-order-rated" data-testid="page-order-rating">
              <Icon name="star" />
              {rating}
            </span>
          )}
        </span>
      )}
      {c.address_missing && can("storefront.manage") && (
        <span className="tk-card-line" data-testid="page-order-address">
          <Icon name="store" />
          <span className="tk-card-line-words">
            <b>{noAddressWords(c)}</b>
          </span>
          <button type="button" className="tk-link" disabled={busy} onClick={() => setSheet({ kind: "address", from: from() })}>
            Add address{named}
          </button>
        </span>
      )}
      {may && c.approval && c.status === "received" && (
        <span className="tk-approve-acts">
          <button type="button" className="tk-alert-soft" onClick={() => setSheet({ kind: "approve", decision: "rejected", from: from() })}>
            Decline{named}
          </button>
          <button type="button" className="tk-alert-go" onClick={() => setSheet({ kind: "approve", decision: "approved", from: from() })}>
            Accept{named}
          </button>
        </span>
      )}
      {next && (
        <span className="tk-alert-acts">
          <button type="button" className="tk-alert-go" disabled={busy} onClick={() => act(c.next ?? "")}>
            <span>
              {next}
              {named}
            </span>
          </button>
        </span>
      )}
      {also.map((x) =>
        x.what === "add_rider" ? (
          <Link key={x.what} className="tk-page-order-also" to="/storefront/riders">
            {x.words}
          </Link>
        ) : (
          <button key={x.what} type="button" className="tk-page-order-also" disabled={busy} onClick={() => act(x.what)}>
            <span>
              {x.words}
              {named}
            </span>
          </button>
        ),
      )}
      {/* Waiting for a payment that may never come: never stuck. */}
      {mayCancel && !next && (
        <span className="tk-alert-acts">
          <button type="button" className="tk-alert-soft" disabled={busy} onClick={cancel}>
            <span>Cancel order{named}</span>
          </button>
        </span>
      )}
      {sheet?.kind === "approve" &&
        createPortal(
          <ApproveSheet
            a={asAlert}
            decision={sheet.decision}
            from={sheet.from}
            onClose={() => setSheet(undefined)}
            onDone={() => {
              setSheet(undefined);
              void again();
            }}
          />,
          document.body,
        )}
      {sheet?.kind === "address" &&
        createPortal(<PickupAddressSheet place={c.address_missing} from={sheet.from} onClose={() => setSheet(undefined)} onDone={() => void again()} />, document.body)}
      {sheet?.kind === "rider" &&
        createPortal(
          <RiderSheet
            a={asAlert}
            zone={c.fulfilment === "delivery" ? c.zone : undefined}
            release={c.rider?.status === "accepted" ? riderFirst(c.rider) : undefined}
            from={sheet.from}
            onClose={() => setSheet(undefined)}
            onDone={() => {
              setSheet(undefined);
              void again();
            }}
          />,
          document.body,
        )}
    </article>
  );
}
