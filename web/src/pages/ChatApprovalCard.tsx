// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md,
// "The approval card"; drawn 11 December 2026; the app's
// lib/chat/approval_card.dart): an approval request sent on a chat app,
// drawn as what it asks in place of its raw words: "Approve this order?",
// the order's reference and customer, where it came from, its lines and a
// bold total, facts in words ("Not paid yet", "Only you can approve",
// "Expires tomorrow 19:59" in Lagos time), Reject and Approve; once
// decided, "You approved this" in their place. Anything else's approval
// shows what it is about as label and value rows.
import { useEffect, useRef, useState } from "react";
import { ApiError, post } from "../api";
import { Icon } from "../icons";
import { expiresWords, onChannel, orderLineWords } from "../lib/approvalcard";
import { subjectWords } from "../lib/approvals";
import { clock } from "../lib/linkchat";
import { formatPrice } from "../lib/storefront";
import { lowItems, reorderPays, reorderStands } from "../lib/buyslip";
import { naira } from "../lib/invoices";
import type { TaskiemApproval, TaskiemMessage, TaskiemReorder } from "../lib/taskiemchat";
import { SlipAct, SlipActs } from "./ChatBuySlip";
import { passkeysSupported, stepUpAssert } from "../passkeys";
import { toast } from "../toast";

/** Automatic reorders (business-links.md §16.13; drawn 28 December 2026):
 * each supplier's order and how it is paid, before it is approved; then
 * what became of each. */
function Reorder({ m, a, r, state, busy, decided, decide }: { m: TaskiemMessage; a: TaskiemApproval; r: TaskiemReorder; state: string; busy: string | null; decided: boolean; decide: (d: "approved" | "rejected") => void }) {
  const n = r.orders.length;
  const ask = n === 1 ? "Approve this order?" : "Approve these orders?";
  const missing = r.not_listed ? `No supplier for ${r.not_listed}` : "";
  const when = r.when ?? a.workflow;
  if (state === "open")
    return (
      <div role="group" className="tk-approval tk-slip" data-testid="chat-approval" aria-label={ask}>
        <div className="tk-approval-k">
          <span>{ask}</span>
          <span>{when}</span>
        </div>
        <h3>{naira(r.total_kobo)}</h3>
        <div className="tk-approval-from">Reorder from your suppliers · {lowItems(r)}</div>
        {r.orders.map((o, i) => (
          <div className="tk-slip-from" key={i} data-testid="reorder-from">
            <div className="tot">
              <span>{o.business}</span>
              <span>{naira(o.total_kobo)}</span>
            </div>
            {o.lines.map((l, j) => (
              <div className="hint" key={j}>
                {l.quantity} × {l.name}
              </div>
            ))}
            {reorderPays(o) && <div className="hint">{reorderPays(o)}</div>}
          </div>
        ))}
        <div className="tk-approval-facts tk-slip-facts">
          {missing && <span className="warn">{missing}</span>}
          {a.not_yours && <span data-testid="not-yours">{a.not_yours}</span>}
          {a.sole_approver && <span>Only you can approve</span>}
          {a.expires_at && <span>Expires {expiresWords(a.expires_at)}</span>}
        </div>
        {!a.not_yours && (
          <SlipActs>
            <SlipAct quiet disabled={!!busy} onClick={() => decide("rejected")}>
              {busy === "rejected" ? "Rejecting…" : "Reject"}
            </SlipAct>
            <SlipAct disabled={!!busy} onClick={() => decide("approved")}>
              {busy === "approved" ? "Approving…" : "Approve"}
            </SlipAct>
          </SlipActs>
        )}
        <div className="tk-approval-ft">
          <time dateTime={m.created_at}>{clock(m.created_at)}</time>
        </div>
      </div>
    );
  const stamp = state === "approved" ? { word: "Approved", tone: "ok" } : state === "rejected" ? { word: "Rejected", tone: "danger" } : { word: "Closed", tone: "plain" };
  return (
    <div role="group" className="tk-approval tk-slip" data-testid="chat-approval" aria-label={ask}>
      <div className="tk-slip-turn">
        <div className="tk-approval-k">
          <span>{when}</span>
          <time dateTime={m.created_at}>{clock(m.created_at)}</time>
        </div>
        <h3 className="tk-slip-title">
          <span>
            {n} {n === 1 ? "order" : "orders"}, {naira(r.total_kobo)}
          </span>
          <span className={`tk-slip-stamp ${stamp.tone}`} role={decided ? "status" : undefined}>
            {stamp.word}
          </span>
        </h3>
        {r.orders.map((o, i) => (
          <div className="tk-approval-from" key={i}>
            {o.business}: {reorderStands(o, state === "approved")}
          </div>
        ))}
        {missing && <div className="tk-approval-from">{missing}</div>}
        {state === "closed" && <div className="tk-approval-from">No longer waiting for you</div>}
      </div>
    </div>
  );
}

export function ChatApprovalCard({ m, a, onDone }: { m: TaskiemMessage; a: TaskiemApproval; /** Its orders have gone, or not: read again. */ onDone?: () => void }) {
  const o = a.order;
  const [decided, setDecided] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const state = decided ?? a.state;
  const later = useRef<number>(undefined);
  useEffect(() => () => window.clearTimeout(later.current), []);
  const decide = async (decision: "approved" | "rejected") => {
    if (busy) return;
    setBusy(decision);
    try {
      let passkey: unknown;
      if (a.step_up) {
        if (!passkeysSupported()) {
          toast("This needs a code from your authenticator app. Decide it in Approvals.", "error");
          return;
        }
        passkey = await stepUpAssert("approval.decide", `${a.run_id}/${a.step_id}/${decision}`);
      }
      await post(`/v1/approvals/${a.run_id}/${encodeURIComponent(a.step_id)}`, { decision, ...(passkey ? { passkey } : {}) });
      setDecided(decision);
      // Its orders go out in a moment: said once they have.
      if (a.reorder && onDone) later.current = window.setTimeout(onDone, 4000);
    } catch (e) {
      toast(
        e instanceof ApiError && typeof e.body.step_up === "string"
          ? "This needs your passkey or a code. Decide it in Approvals."
          : e instanceof Error
            ? e.message
            : "That did not go through.",
        "error",
      );
    } finally {
      setBusy(null);
    }
  };
  if (a.reorder && a.reorder.orders.length > 0)
    return <Reorder m={m} a={a} r={a.reorder} state={state} busy={busy} decided={!!decided} decide={(d) => void decide(d)} />;
  const w = o ? null : subjectWords(a.subject);
  const rows: [string, string][] = w
    ? [
        ...(w.amount ? [["Amount", w.amount] as [string, string]] : []),
        ...(w.to ? [["To", w.to] as [string, string]] : []),
        ...(w.account ? [["Account", w.account] as [string, string]] : []),
        ...w.rest,
      ]
    : [];
  const title = o ? (o.customer ? `${o.reference} from ${o.customer}` : o.reference) : a.step_name;
  const open = state === "open";
  const done =
    state === "approved"
      ? "You approved this"
      : state === "rejected"
        ? "You rejected this"
        : state === "closed"
          ? "No longer waiting for you"
          : null;
  return (
    <section className="tk-approval" data-testid="chat-approval" aria-label={o ? "Approve this order?" : "Approve this?"}>
      <div className="tk-approval-k">
        <span>{o ? "Approve this order?" : "Approve this?"}</span>
        <span>{o ? "Shop order" : a.workflow}</span>
      </div>
      <h3>{title}</h3>
      <div className="tk-approval-from">
        {o ? "From your shop" : `From ${a.workflow}`}
        {onChannel(m.channel)}
      </div>
      {o ? (
        <div className="tk-approval-lines">
          {o.lines.map((l, i) => (
            <div key={i}>
              <span>{orderLineWords(l)}</span>
              <span>{formatPrice(l.line_kobo)}</span>
            </div>
          ))}
          {o.delivery_kobo ? (
            <div>
              <span>Delivery</span>
              <span>{formatPrice(o.delivery_kobo)}</span>
            </div>
          ) : null}
          <div className="tot">
            <span>Total</span>
            <span>{formatPrice(o.total_kobo)}</span>
          </div>
        </div>
      ) : (
        rows.length > 0 && (
          <dl className="tk-approval-rows">
            {rows.map(([k, v]) => (
              <div key={k}>
                <dt>{k}</dt>
                <dd>{v}</dd>
              </div>
            ))}
          </dl>
        )
      )}
      <div className="tk-approval-facts">
        {o && !o.paid && <span className="warn">Not paid yet</span>}
        {o && o.paid && (o.left_kobo ? <span className="warn">{naira(o.left_kobo)} still to pay</span> : <span>Paid</span>)}
        {a.first_payment && open && <span className="warn">First payment to this account</span>}
        {a.asked_by && open && <span>Asked by {a.asked_by}</span>}
        {a.sole_approver && open && <span>Only you can approve</span>}
        {a.expires_at && open && <span>Expires {expiresWords(a.expires_at)}</span>}
      </div>
      {open && a.not_yours ? (
        <div className="tk-approval-said" data-testid="not-yours">
          <span>{a.not_yours}</span>
        </div>
      ) : done ? (
        <div className={`tk-approval-said${state === "approved" ? " ok" : ""}`} role={decided ? "status" : undefined}>
          {state === "approved" && <Icon name="tick" />}
          <span>{done}</span>
        </div>
      ) : (
        <div className="tk-approval-acts">
          <button type="button" className="n" disabled={!!busy} onClick={() => void decide("rejected")}>
            {busy === "rejected" ? "Rejecting…" : "Reject"}
          </button>
          <button type="button" className="y" disabled={!!busy} onClick={() => void decide("approved")}>
            {busy === "approved" ? "Approving…" : "Approve"}
          </button>
        </div>
      )}
      <div className="tk-approval-ft">
        <time dateTime={m.created_at}>{clock(m.created_at)}</time>
      </div>
    </section>
  );
}
