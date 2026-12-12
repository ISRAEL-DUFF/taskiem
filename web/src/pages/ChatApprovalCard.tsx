// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md,
// "The approval card"; drawn 11 December 2026; the app's
// lib/chat/approval_card.dart): an approval request sent on a chat app,
// drawn as what it asks in place of its raw words: "Approve this order?",
// the order's reference and customer, where it came from, its lines and a
// bold total, facts in words ("Not paid yet", "Only you can approve",
// "Expires tomorrow 19:59" in Lagos time), Reject and Approve; once
// decided, "You approved this" in their place. Anything else's approval
// shows what it is about as label and value rows.
import { useState } from "react";
import { ApiError, post } from "../api";
import { Icon } from "../icons";
import { expiresWords, onChannel, orderLineWords } from "../lib/approvalcard";
import { subjectWords } from "../lib/approvals";
import { clock } from "../lib/linkchat";
import { formatPrice } from "../lib/storefront";
import type { TaskiemApproval, TaskiemMessage } from "../lib/taskiemchat";
import { passkeysSupported, stepUpAssert } from "../passkeys";
import { toast } from "../toast";

export function ChatApprovalCard({ m, a }: { m: TaskiemMessage; a: TaskiemApproval }) {
  const o = a.order;
  const [decided, setDecided] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const state = decided ?? a.state;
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
      <h4>{title}</h4>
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
        {o && o.paid && <span>Paid</span>}
        {a.sole_approver && open && <span>Only you can approve</span>}
        {a.expires_at && open && <span>Expires {expiresWords(a.expires_at)}</span>}
      </div>
      {done ? (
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
