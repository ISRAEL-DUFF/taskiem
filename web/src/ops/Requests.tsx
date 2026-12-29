// What takes two of Taskiem's staff (docs/operator-console.md#two-people):
// what waits for a second person, what was decided, and asking.

import { AnnouncementAsked } from "./AnnouncementAsked";
import { LegalAsked } from "./LegalAsked";
import { shutOut } from "./everyday";
import { PartnerAsked, type PartnerAsk } from "./PartnerAsked";
import { OwnerAsked } from "./ownerAsked";
import { RecoverAsked } from "./recoverAsked";
import { useState } from "react";
import { Link } from "react-router-dom";
import { naira } from "../lib/invoices";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { raiseWords } from "./business";
import { useCan } from "./can";
import { opsGet, withStepUp, type OpsAsked, type OpsRequest, type PayoutHold } from "./client";
import { offWhat } from "./switches";
import { heldWhat } from "./wallet";
import { roleNames } from "./roles";
import { when } from "./work";

const STATES: Record<OpsRequest["state"], { label: string; tone: string }> = {
  waiting: { label: "Waiting", tone: "warn" },
  approved: { label: "Approved", tone: "ok" },
  refused: { label: "Refused", tone: "danger" },
  withdrawn: { label: "Taken back", tone: "" },
  lapsed: { label: "Lapsed", tone: "" },
};

/** Asks for something that takes two people. */
export function ask(kind: string, target: string, reason: string, detail?: Record<string, unknown>): Promise<OpsAsked> {
  return withStepUp<OpsAsked>("ops.request.ask", `${kind}/${target}`, "/requests", { kind, target, reason, ...(detail ? { detail } : {}) });
}

/** What came of asking: done, going through by itself, or waiting. */
export function askedWords(out: OpsAsked, done: string, waits: string): string {
  if (out.state === "approved") return done;
  if (out.goes_at) return `This cannot be undone, so it waits a day. It goes through ${fmtTime(out.goes_at)}, unless you take it back in Requests.`;
  return waits;
}

/** How long a request still waits: "6 days left", "3 hours left". */
export function timeLeft(expires: string, now = Date.now()): string {
  const hours = Math.max(0, (new Date(expires).getTime() - now) / 3_600_000);
  const [n, unit] = hours > 47 ? [Math.round(hours / 24), "day"] : [Math.floor(hours), "hour"];
  return n === 0 ? "less than an hour left" : `${n} ${unit}${n === 1 ? "" : "s"} left`;
}

/** What a request is about: a link where the console has a page for it. */
function Target({ q }: { q: OpsRequest }) {
  const can = useCan();
  const name = q.target_name || q.target;
  if (q.kind === "person.delete" && can("data.requests")) return <Link to={`/ops/data-requests/${String(q.detail.data_request)}`}>{name}</Link>;
  if (q.kind === "person.close" && can("trust")) return <Link to={`/ops/people/persons/${q.target}`}>{name}</Link>;
  if (["person.unlock", "person.recover", "number.release", "chat.unlink"].includes(q.kind) && can("person.view")) return <Link to={`/ops/accounts/${q.target.split("/")[0]}`}>{name}</Link>;
  if (q.kind === "payment.settle" && can("money.alarms")) return <Link to="/ops/money">{name}</Link>;
  if (["money.return", "money.returned"].includes(q.kind) && can("money.alarms")) return <Link to="/ops/money">{name}</Link>;
  if (q.kind === "billing.refund" && can("revenue.view")) return <Link to={`/ops/payments/${q.target}`}>{name}</Link>;
  if (q.kind === "billing.note" && can("revenue.view")) return <Link to={`/ops/invoices/${q.target}`}>{name}</Link>;
  if (["payouts.lift", "account.unfreeze"].includes(q.kind) && can("wallet.view")) return <Link to="/ops/wallets">{name}</Link>;
  if (["connector.off", "switch.on"].includes(q.kind) && can("health.view")) return <Link to="/ops/switches">{name}</Link>;
  if (q.kind === "announcement.post" && can("announce")) return <Link to="/ops/announcements">{name}</Link>;
  if (q.kind === "legal.publish" && can("legal")) return <Link to="/ops/legal">{name}</Link>;
  if (q.kind === "partner.set" && can("partners")) return <Link to={`/ops/partners/${q.target}`}>{name}</Link>;
  if (q.kind === "partner.app.on" && can("partners")) return <Link to={`/ops/partners/${String(q.detail.partner)}`}>{name}</Link>;
  if (q.kind === "app.minimum" && can("app.versions")) return <Link to="/ops/app-versions">{name}</Link>;
  return (q.kind.startsWith("business.") || q.kind === "whatsapp.start") && can("business.view") ? <Link to={`/ops/tenants/${q.target.split("/")[0]}`}>{name}</Link> : <>{name}</>;
}

export function Requests() {
  const [state, setState] = useState<"waiting" | "decided">("waiting");
  const [told, setTold] = useState("");
  const { data, error, reload } = useLoad(() => opsGet<{ requests: OpsRequest[] }>(`/requests?state=${state}`), [state]);
  return (
    <>
      <h1>Requests</h1>
      <p className="hint">Some changes take two people: one asks, another approves. Nobody approves their own, and a request lapses after 7 days. An Owner with
        nobody to approve for them waits a day instead, for what cannot be undone.</p>
      <div className="tabs" role="group" aria-label="Which requests">
        {(["waiting", "decided"] as const).map((s) => (
          <button key={s} className={state === s ? "active" : ""} aria-pressed={state === s} onClick={() => setState(s)}>
            {s === "waiting" ? "Waiting" : "Decided"}
          </button>
        ))}
      </div>
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.requests.length === 0 && <div className="empty">{state === "waiting" ? "Nothing is waiting for a second person." : "Nothing decided yet."}</div>}
      {data?.requests.map((q) => <RequestCard key={q.id} q={q} onDone={(n) => (setTold(n), reload())} />)}
    </>
  );
}

/** What happened to an invited person's sign-in link. */
export function linkNote(email: string, link?: string, url?: string): string {
  if (url) return `The link was not emailed, so give it to ${email} yourself, in person or by a call. It works once, for 24 hours, and whoever opens it signs in as them: ${url}`;
  switch (link) {
    case "sent":
      return `${email} has been sent a link to make their passkey. It works once, for 24 hours.`;
    case "failed":
      return `${email} is on the staff, but the email with their link was not sent. Send a new one from Staff.`;
    case "no_mail":
      return `${email} is on the staff. Taskiem cannot send email yet, so they have no link: send one from Staff once it can.`;
    default:
      return "";
  }
}

/** How a stuck payment was settled (api/stuck_payments.go). */
export function settledWords(verdict: string, business?: string): string {
  if (business) {
    if (verdict === "paid") return `Settled: it was paid. The owners of ${business} are told.`;
    if (verdict === "not_paid") return `Settled: it was not paid. The owners of ${business} are told, and may pay again.`;
    return "It goes on: Taskiem waits for the bank’s word again.";
  }
  if (verdict === "paid") return "Settled: it was paid. The person is told.";
  if (verdict === "not_paid") return "Settled: the money is in their wallet. The person is told, and may try again.";
  return "It goes on: Taskiem waits for the bank’s word again, and the person is told when it comes.";
}

function RequestCard({ q, onDone }: { q: OpsRequest; onDone: (note: string) => void }) {
  const [note, setNote] = useState("");
  const act = useAction();
  const decide = (decision: "approve" | "refuse" | "withdraw", done: string) =>
    void act.run(async () => {
      const out = await withStepUp<{ link?: string; link_url?: string; tell?: string; settled?: string; settled_for?: string }>(`ops.request.${decision}`, q.id, `/requests/${q.id}/${decision}`, { note: note.trim() });
      if (out.settled) return onDone(settledWords(out.settled, out.settled_for));
      onDone(decision === "approve" ? out.tell ? `The account is deleted, but Taskiem could not write to them. Tell them yourself: ${out.tell}` : linkNote(q.target, out.link, out.link_url) : "");
    }, done);
  const roles = q.kind.startsWith("staff.") && Array.isArray(q.detail.roles) ? (q.detail.roles as string[]) : null;
  const was = Array.isArray(q.detail.was) ? (q.detail.was as string[]) : [];
  const s = STATES[q.state];
  return (
    <article className="card" style={{ marginTop: 16 }} data-testid="ops-request" aria-label={`${q.title}: ${q.target_name || q.target}`}>
      <h2 style={{ marginTop: 0 }}>
        {q.title}: <Target q={q} /> <span className={`badge sf-status ${s.tone}`}>{s.label}</span>
      </h2>
      {roles && (
        <p>
          {q.kind === "staff.invite" ? `${q.target}, as ` : was.length ? `From ${roleNames(was)} to ` : "To "}
          <strong>{roleNames(roles)}</strong>
        </p>
      )}
      {q.kind === "person.delete" && (
        <p>
          For good, for data request {String(q.detail.data_request)}. How they made sure it is them:
          {q.detail.though_used === true && " (someone else has used the account since its owner was written to)"}
        </p>
      )}
      {q.kind === "person.close" && (
        <p>
          They stop messaging at once, and the account is deleted 30 days later unless an appeal is open or it is lifted. They are told, in these words:
        </p>
      )}
      {q.kind === "person.unlock" && (
        <p>
          It was locked by {String(q.detail.locked_by).replace(/^operator:/, "")}: “{String(q.detail.locked_for)}” Whoever signed in before can sign in again. Unlock it because:
        </p>
      )}
      {q.kind === "person.recover" && <RecoverAsked d={q.detail} />}
      {q.kind === "business.owner" && <OwnerAsked d={q.detail} />}
      {q.kind === "business.close" && <p>It stops at once. For 30 days it can be opened again; then everything in it is removed for good but its money records. Closed because:</p>}
      {q.kind === "business.reopen" && <p>Its people can sign in again, and it is as they left it. Opened because:</p>}
      {q.kind === "number.release" && <p>The number comes off the account, so whoever has it now can use it. Everyone who signed in with only a code to it is signed out. It is not theirs any more because:</p>}
      {q.kind === "chat.unlink" && <p>Taskiem stops writing to it, and nothing written there reaches their account. They lost it:</p>}
      {q.kind === "payment.settle" && (
        <p>
          {q.detail.told ? `Someone at iswallet told them it was ${q.detail.told === "paid" ? "paid" : "not paid"}. ` : ""}
          When it was asked for: {String(q.detail.says)}. {String(q.detail.provider ?? "iswallet")} is asked again before it is settled.
        </p>
      )}
      {q.kind === "billing.refund" && (
        <p>
          What it paid for invoice {String(q.detail.invoice)} and is not Taskiem’s to keep.{" "}
          {q.detail.by_hand ? "It was sent already, by hand: look that it was before you say yes." : "The payment company sends it to where it came from. Money sent cannot be called back."} Because:
        </p>
      )}
      {q.kind === "billing.note" && (
        <p>
          {String(q.detail.what)}. It paid this invoice, and gets a credit note for {naira(Number(q.detail.total_kobo))}, VAT included.{" "}
          {q.detail.by_hand ? "The money was sent already, by hand: look that it was before you say yes." : "The payment company sends the money to where it came from. Money sent cannot be called back."} Because:
        </p>
      )}
      {q.kind === "money.return" && (
        <p>
          {q.detail.closed_account ? "What is left in a closed account’s wallet" : "Money that came in for a wallet nobody holds"}
          {q.detail.account_name ? `, to ${String(q.detail.account_name)}` : ""}. {q.detail.closed_account ? "Moderators closed the account: read why before you approve. " : ""}
          Money sent cannot be called back.
        </p>
      )}
      {q.kind === "money.returned" && (
        <p>
          Someone at iswallet told them that {naira(Number(q.detail.amount_kobo))} sent back {q.detail.told === "paid" ? "arrived. The alarm closes." : "did not arrive. It can be sent again, so be sure it is back in the wallet."} Because:
        </p>
      )}
      {q.kind === "payouts.lift" && (
        <p>
          {heldWhat(q.detail.scope as PayoutHold["scope"]).replace(/^p/, "P")}, stopped {fmtTime(String(q.detail.held_at))} by {String(q.detail.held_by).replace(/^operator:/, "")}: {String(q.detail.held_for)}
        </p>
      )}
      {q.kind === "whatsapp.start" && (
        <p>
          Switched off {fmtTime(String(q.detail.stopped_at))} by {String(q.detail.stopped_by).replace(/^operator:/, "")}: {String(q.detail.stopped_for)}
        </p>
      )}
      {q.kind === "connector.off" && <p>{offWhat("connector")} Off because:</p>}
      {q.kind === "announcement.post" && <AnnouncementAsked d={q.detail} />}
      {q.kind === "legal.publish" && <LegalAsked document={q.target} d={q.detail} waiting={q.state === "waiting"} />}
      {q.kind === "app.minimum" && (
        <p>
          The lowest version served goes from {String(q.detail.was)} to {String(q.detail.version)}. {shutOut(Number(q.detail.older), Number(q.detail.phones))} Because:
        </p>
      )}
      {q.kind === "partner.set" && <PartnerAsked d={q.detail as unknown as PartnerAsk} />}
      {q.kind === "partner.app.on" && (
        <p>
          Switched off {when(String(q.detail.off_at))} by {String(q.detail.off_by).replace(/^operator:/, "")}: {String(q.detail.off_for)}.{" "}
          {q.detail.was === "disabled" ? "Its partner has it off as well, so it stays off." : "It works again for everyone using it."} Because:
        </p>
      )}
      {q.kind === "switch.on" && (
        <p>
          Switched off {when(String(q.detail.off_at))} by {String(q.detail.off_by).replace(/^operator:/, "")}: {String(q.detail.off_for)}
        </p>
      )}
      {q.kind === "account.unfreeze" && (
        <p>
          Frozen {fmtTime(String(q.detail.frozen_at))} by {String(q.detail.frozen_by).replace(/^operator:/, "")}: {String(q.detail.frozen_for)}
        </p>
      )}
      {q.kind === "business.limit" && <p>{raiseWords(q.detail)}</p>}
      <p style={{ whiteSpace: "pre-wrap" }}>{q.reason}</p>
      <p className="hint">
        Asked by {q.mine ? "you" : q.asked_by}, {fmtTime(q.asked_at)}
        {q.state === "waiting" && !q.goes_at && ` · ${timeLeft(q.expires_at)}`}
        {!q.asked_by_active && " · their account is turned off"}
      </p>
      {q.state === "waiting" && q.goes_at && !q.fault && (
        <p>
          Goes through by itself <strong>{fmtTime(q.goes_at)}</strong>, unless {q.mine ? "you take it back" : "it is refused or taken back"}. It cannot be undone after that.
        </p>
      )}
      {q.state === "waiting" && q.fault && (
        <div className="notice" role="status">
          Its day has passed, but it could not be done: {q.fault}. Taskiem tries again every ten minutes until {fmtTime(q.expires_at)}.
        </div>
      )}
      {q.decided_by && (
        <p>
          {q.alone ? "Done alone" : s.label} by {q.decided_by}
          {q.decided_at && `, ${fmtTime(q.decided_at)}`}
          {q.note && `: ${q.note}`}
        </p>
      )}
      <ErrorBox error={act.error} />
      {q.state === "waiting" && q.about_you && <p className="hint">This is about you, so another Owner decides it.</p>}
      {q.state === "waiting" && q.mine && (
        <button disabled={act.busy} onClick={() => decide("withdraw", "Taken back.")}>
          Take it back with passkey
        </button>
      )}
      {q.state === "waiting" && q.decides && (
        <>
          {q.approves_from && <p className="hint">New staff approve nothing in their first 24 hours. You can from {fmtTime(q.approves_from)}; you can refuse it now.</p>}
          <Field label="Note" hint="Needed to refuse: the person who asked reads it.">
            <input value={note} onChange={(e) => setNote(e.target.value)} maxLength={500} />
          </Field>
          <div className="row">
            <button className="primary" disabled={act.busy || !!q.approves_from} onClick={() => decide("approve", "Approved and done.")}>
              Approve with passkey
            </button>
            <button className="danger" disabled={act.busy || !note.trim()} onClick={() => decide("refuse", "Refused.")}>
              Refuse with passkey
            </button>
          </div>
        </>
      )}
    </article>
  );
}

/** Suspends or resumes a business, or asks someone who may. */
export function SuspendCard({ tenant, name, status, onDone }: { tenant: string; name: string; status: string; onDone: () => void }) {
  const can = useCan();
  const [reason, setReason] = useState("");
  const act = useAction();
  const direct = can("business.suspend");
  if ((!direct && !can("business.suspend.ask")) || (status !== "active" && status !== "suspended")) return null;
  const action = status === "suspended" ? "resume" : "suspend";
  const word = action === "resume" ? "Resume" : "Suspend";
  const run = () => {
    if (direct && !confirm(`${word} ${name}?`)) return;
    return act.run(
      async () => {
        if (direct) await withStepUp(`ops.tenant.${action}`, tenant, `/tenants/${tenant}/${action}`, { reason: reason.trim() });
        else await ask(`business.${action}`, tenant, reason.trim());
        setReason("");
        onDone();
      },
      direct ? (action === "resume" ? "Resumed." : "Suspended. Everyone in it is signed out.") : "Asked. A Moderator or an Owner decides.",
    );
  };
  return (
    <div className="card" style={{ marginTop: 20 }} data-testid="ops-suspend">
      <h2 style={{ marginTop: 0 }}>{direct ? `${word} this business` : `Ask to ${action} this business`}</h2>
      <p className="hint">
        {action === "suspend"
          ? "Everyone in it is signed out and nothing new starts. What is already running carries on."
          : "People can sign in again and its workflows start again."}
        {!direct && " A Moderator or an Owner decides."}
      </p>
      <Field label={direct ? "Reason (the business can read it in its audit log)" : "Why (the business can read it in its audit log, once approved)"}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button className={action === "suspend" ? "danger" : "primary"} disabled={act.busy || !reason.trim()} onClick={() => void run()}>
        {direct ? `${word} with passkey` : "Ask with passkey"}
      </button>
    </div>
  );
}
