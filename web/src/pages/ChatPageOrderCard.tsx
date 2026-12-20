import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { get } from "../api";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import type { ChatAlert } from "../lib/alerts";
import { naira } from "../lib/invoices";
import {
  DELIVERY_STEPS,
  pageOrderPaid,
  pageOrderState,
  pageOrderSteps,
  pageOrderWhat,
  parsePageOrder,
  ratingLine,
  RIDER_WORDS,
  riderStep,
  type PageOrderCard,
} from "../lib/pageorder";
import { ApproveSheet, RiderSheet } from "./ChatAlerts";

// The page order card of the Taskiem chat (api/chat_page_order.go): an
// order from the business's page, followed from New to Delivered as the
// chat reads it (and live, on the chat's stream). While new, Decline and
// Accept decide its "Needs your OK" (the approval sheet of the alert
// cards); once accepted, Assign rider gives it to a rider (the alert's
// rider sheet); then the rider's taps, Offered to Delivered, and the
// customer's rating. Drawn as the alert cards are (ChatAlerts.tsx).

type Sheet = { kind: "approve"; decision: "approved" | "rejected"; from: DOMRect } | { kind: "rider"; from: DOMRect };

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
  const ref = useRef<HTMLElement>(null);
  // The chat read again (or the stream): the order as it stands.
  useEffect(() => {
    const c = parsePageOrder(text);
    if (c) setNow(c);
  }, [text]);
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
    line: [pageOrderWhat(c), pageOrderPaid(c)].filter(Boolean).join(" · "),
    reference: c.reference,
    approval: c.approval,
  };
  return (
    <article ref={ref} className="tk-alert tk-page-order" aria-label={`${kicker}, ${st.word}`} data-testid="page-order-card" data-status={c.status}>
      <span className="tk-leak-head">
        <span className="tk-kicker">{kicker}</span>
        <span className={`tk-pill ${st.tone}`} data-testid="page-order-pill">
          {st.word}
        </span>
      </span>
      <span className="tk-alert-top">
        <span className="tk-alert-tile lime" aria-hidden="true">
          <Icon name="orders" />
        </span>
        <span className="tk-alert-words">
          <span className="tk-alert-title tk-page-order-total">{naira(c.total_kobo)}</span>
          {pageOrderWhat(c) && <span className="tk-alert-line">{pageOrderWhat(c)}</span>}
          <span className="tk-alert-line">{pageOrderPaid(c)}</span>
        </span>
      </span>
      {st.step !== undefined && <Steps steps={steps} step={st.step} label="" />}
      {c.rider && (
        <span className="tk-page-order-rider" data-testid="page-order-rider">
          <span className="tk-page-order-rider-head">
            <span>{c.rider.name}</span>
            <b data-testid="page-order-rider-state">{RIDER_WORDS[c.rider.status]}</b>
          </span>
          <Steps steps={DELIVERY_STEPS} step={riderStep(c.rider)} label={`${c.rider.name}: `} />
          {rating && (
            <span className="tk-page-order-rated" data-testid="page-order-rating">
              <Icon name="star" />
              {rating}
            </span>
          )}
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
      {may && c.assign && !c.rider && (
        <span className="tk-alert-acts">
          <button type="button" className="tk-alert-go" onClick={() => setSheet({ kind: "rider", from: from() })}>
            Assign rider{named}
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
      {sheet?.kind === "rider" &&
        createPortal(
          <RiderSheet
            a={asAlert}
            zone={c.fulfilment === "delivery" ? c.zone : undefined}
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
