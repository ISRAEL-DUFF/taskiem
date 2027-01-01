import { useEffect, useRef, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { Split, useSplit } from "../frame";
import { passkeysSupported, stepUpAssert } from "../passkeys";
import { ApiError, del, get, post, type Approval, type Delegation, type PublishRequest } from "../api";
import { toast } from "../toast";
import { useAuth } from "../auth";
import { EmptyState, ErrorBox, Field, Item, Items, Json, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { requestDetails, requestTitle, type Posting } from "../lib/schoolPayments";
import { subjectWords } from "../lib/approvals";
import { saidBeforePublish, type Readiness } from "../lib/readiness";
import { shortWhen } from "../lib/time";
import { Icon } from "../icons";
import { RejectReason, keepFocus } from "../reviews";
import { VoiceTextarea } from "../voiceType";

export function Approvals() {
  const { can, me } = useAuth();
  const { data, error, reload } = useLoad(() => get<{ approvals: Approval[] }>("/v1/approvals"), [], true);
  const [deciding, setDeciding] = useState<{ a: Approval; decision: "approved" | "rejected" } | null>(null);
  return (
    <>
      <PageHeader
        title="Approvals"
        description="Requests waiting for your yes or no, or for a colleague you are covering for. You cannot answer for a run you started, or for a workflow you changed or published, unless nobody else can. A request that needs two people needs two different people."
      />
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={2} />}
      {data && data.approvals.length === 0 && (
        <EmptyState icon="approvals">{me?.schools && can("school.approve") ? "No run is waiting for you; the school's requests are below. When a run" : "Nothing waiting for you. When a run"} reaches an approval step for one of your roles, it waits here for your decision.</EmptyState>
      )}
      {data && data.approvals.length > 0 && (
        <Waiting
          list={data.approvals}
          onDecide={(a, decision) => setDeciding({ a, decision })}
        />
      )}
      {deciding && <Decide {...deciding} onClose={() => setDeciding(null)} onDone={() => (setDeciding(null), reload())} />}
      {me?.schools && can("school.approve") && <SchoolRequests />}
      {can("workflow.publish") && <PublishReviews />}
      <Delegations />
    </>
  );
}

/** A role in a sentence: "an approver", "an owner", "head of credit". */
const roleSays = (role: string) => (role === "approver" || role === "owner" || role === "admin" ? `an ${role}` : role.replace(/_/g, " "));

const approvalId = (a: Approval) => `${a.run_id}/${a.step_id}`;

/** What waits for this person. On a wide window with more than one, a list
 * with the open one and its facts beside it: the first, until another is
 * chosen, and the next once one is decided. Otherwise each in full. */
function Waiting({ list, onDecide }: { list: Approval[]; onDecide: (a: Approval, d: "approved" | "rejected") => void }) {
  const split = useSplit();
  const [params] = useSearchParams();
  const asked = params.get("approval") ?? "";
  // The one shown stays the one shown while it waits: the list is read again
  // every few seconds, and a new one at its head must not take the place of
  // the one whose Approve is about to be pressed.
  const shown = useRef("");
  const find = (id: string) => list.find((a) => approvalId(a) === id);
  const current = find(asked) ?? find(shown.current) ?? list[0];
  useEffect(() => {
    shown.current = current ? approvalId(current) : "";
  }, [current]);
  if (!split || list.length < 2 || !current)
    return (
      <>
        {list.map((a) => (
          <ApprovalCard key={approvalId(a)} a={a} onDecide={onDecide} />
        ))}
      </>
    );
  const at = approvalId(current);
  return (
    <Split
      at={at}
      label="The open approval"
      list={
        <Items label="Waiting for you">
          {list.map((a) => {
            const w = subjectWords(a.subject);
            const id = approvalId(a);
            return (
              <Item
                key={id}
                to={`/approvals?approval=${encodeURIComponent(id)}`}
                current={id === at}
                icon="approvals"
                tone={a.first_payment ? "warn" : undefined}
                title={a.step_name || a.step_id}
                side={w.amount}
                sub={w.to ? `to ${w.to} · ${a.workflow}` : a.workflow}
                sideSub={shortWhen(new Date(a.requested_at))}
                testid="approval-row"
              />
            );
          })}
        </Items>
      }
      open={<ApprovalCard key={at} a={current} onDecide={onDecide} beside />}
    />
  );
}

/** One approval: what is asked and the answer, with its facts. */
function ApprovalCard({ a, onDecide, beside }: { a: Approval; onDecide: (a: Approval, d: "approved" | "rejected") => void; beside?: boolean }) {
  const { can } = useAuth();
  const w = subjectWords(a.subject);
  const raw = !w.amount && w.rest.length === 0 && a.subject !== undefined && a.subject !== null;
  const facts = raw || w.rest.length > 0;
  return (
    <article className={beside ? "approval-card beside" : facts ? "approval-card two" : "approval-card"} data-testid="approval" aria-labelledby={`ap-${a.run_id}-${a.step_id}`}>
      <div className="approval-asked">
        <div className="approval-meta">
          <span>{a.workflow}</span>
          <span>
            {a.asked_by && `${a.asked_by} asked · `}
            {shortWhen(new Date(a.requested_at))}
          </span>
        </div>
        <h2 className="approval-title" id={`ap-${a.run_id}-${a.step_id}`}>
          {a.step_name || a.step_id}
        </h2>
        {w.amount && (
          <div>
            <div className="approval-amount">{w.amount}</div>
            {(w.to || w.account) && (
              <div className="approval-to">
                {w.to && (
                  <>
                    to <strong>{w.to}</strong>
                  </>
                )}
                {w.to && w.account && " · "}
                {w.account}
              </div>
            )}
          </div>
        )}
        <ul className="chips">
          {a.first_payment && <li className="warn">First payment to this account</li>}
          {a.sole_approver && <li className="warn">You are the only person who can approve this</li>}
          {a.on_behalf_of && <li>Covering for {a.on_behalf_of}</li>}
          {a.step_up && (
            <li>
              <Icon name="lock" />
              {a.step_up === "passkey"
                ? "Needs your passkey"
                : a.step_up === "whatsapp_pin"
                  ? "Needs your passkey or a code from your authenticator app here, or your WhatsApp PIN in WhatsApp"
                  : "Needs your passkey or a code from your authenticator app"}
            </li>
          )}
          {a.levels > 1 && (
            <li>
              Level {a.level} of {a.levels}
            </li>
          )}
          {a.required > 1 && (
            <li>
              {a.approvals} of {a.required} approvals
            </li>
          )}
          {a.timeout_at && (
            <li>
              <Icon name="clock" />
              Waits until {fmtTime(a.timeout_at)}
            </li>
          )}
        </ul>
      </div>
      {raw && <Json value={a.subject} />}
      {w.rest.length > 0 && (
        <dl className="approval-fields">
          {w.rest.map(([k, v]) => (
            <div key={k} style={{ display: "contents" }}>
              <dt>{k}</dt>
              <dd>{v}</dd>
            </div>
          ))}
        </dl>
      )}
      <div className="approval-actions">
        {a.not_yours ? (
          <span className="hint" data-testid="not-yours">
            {a.not_yours}
          </span>
        ) : (
          <>
            <button className="danger" onClick={() => onDecide(a, "rejected")}>
              Reject
            </button>
            <button className="primary" onClick={() => onDecide(a, "approved")}>
              Approve
            </button>
          </>
        )}
        <span className="grow" />
        <span className="hint">
          {[a.role && `Anyone who is ${roleSays(a.role)} can answer`, a.policy && `rules: ${a.policy.replace(/_/g, " ")}`, a.environment !== "prod" && a.environment].filter(Boolean).join(" · ")}
        </span>
        {can("run.read") && <Link to={`/runs/${a.run_id}`}>Open run</Link>}
      </div>
    </article>
  );
}

/** A school's cash postings and discounts waiting for a second person (docs/schools.md#cash-and-transfers): never decided by the person who asked. */
function SchoolRequests() {
  const { data, error, reload } = useLoad(() => get<{ requests: Posting[] }>("/v1/schools/approvals"), [], true);
  const [declining, setDeclining] = useState<Posting | null>(null);
  const [reason, setReason] = useState("");
  const act = useAction();
  const decide = (p: Posting, decision: "approved" | "declined") =>
    act.run(async () => {
      await post(`/v1/schools/approvals/${p.id}`, { decision, ...(decision === "declined" && { reason }) });
      setDeclining(null);
      setReason("");
      reload();
    }, decision === "approved" ? "Approved and applied" : "Declined");
  if (!data) return error ? <ErrorBox error={error} /> : null;
  return (
    <section className="card" aria-labelledby="school-requests">
      <h2 id="school-requests" style={{ marginTop: 0 }}>
        School postings and discounts
      </h2>
      <p className="hint">
        Cash and transfers posted at the desk, and discounts, at or above the school's thresholds. Approving posts the money (with its receipt) or gives the discount; declining records your reason
        and changes nothing. The person who asked cannot decide their own.
      </p>
      <ErrorBox error={error ?? act.error} />
      {data.requests.length === 0 && <p className="hint">Nothing is waiting.</p>}
      <div className="request-pairs">
        {data.requests.map((p) => (
          <div className="card" key={p.id} data-testid="school-request" data-kind={p.kind}>
            <div className="toolbar">
              <strong className="grow">{requestTitle(p)}</strong>
              <span className="hint">asked {fmtTime(p.requested_at)}</span>
            </div>
            <ul>
              {requestDetails(p).map((d) => (
                <li key={d}>{d}</li>
              ))}
            </ul>
            {p.yours ? (
              <p className="hint">You asked for this, so a second person decides it.</p>
            ) : (
              <div className="toolbar">
                <button className="primary" disabled={act.busy} onClick={() => void decide(p, "approved")}>
                  Approve
                </button>
                <button className="danger" disabled={act.busy} onClick={() => setDeclining(p)}>
                  Decline
                </button>
                {p.student_id && (
                  <>
                    <span className="grow" />
                    <Link to={`/schools/students/${encodeURIComponent(p.student_id)}`}>Open the student</Link>
                  </>
                )}
              </div>
            )}
          </div>
        ))}
      </div>
      {declining && (
        <Modal title="Decline" onClose={() => setDeclining(null)}>
          <p>
            Decline <strong>{requestTitle(declining)}</strong>? Nothing reaches the fees; the person who asked is told why.
          </p>
          <Field label="Why (required, audited)">
            <VoiceTextarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} />
          </Field>
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button className="danger" disabled={act.busy || !reason.trim()} onClick={() => void decide(declining, "declined")}>
              Decline it
            </button>
            <button onClick={() => setDeclining(null)}>Cancel</button>
          </div>
        </Modal>
      )}
    </section>
  );
}

/** Confirms one decision. Opened from somewhere other than this page
 * (Home's Needs you), `showSubject` shows what is being decided too, since
 * the decision records what the person was shown. */
export function Decide({ a, decision, onClose, onDone, showSubject }: { a: Approval; decision: "approved" | "rejected"; onClose: () => void; onDone: () => void; showSubject?: boolean }) {
  const { me } = useAuth();
  const [comment, setComment] = useState("");
  const [code, setCode] = useState("");
  const [needsCode, setNeedsCode] = useState(Boolean(a.step_up) && decision === "approved");
  const passkeyOnly = a.step_up === "passkey";
  const act = useAction();
  const send = async (extra: object) => {
    try {
      await post(`/v1/approvals/${a.run_id}/${encodeURIComponent(a.step_id)}`, { decision, ...(comment && { comment }), ...extra });
    } catch (e) {
      if (e instanceof ApiError && e.body.step_up) setNeedsCode(true);
      throw e;
    }
    onDone();
  };
  const submit = () => act.run(() => send(code ? { totp: code } : {}), "Decision recorded");
  // The passkey is asked for this decision on this approval only.
  const withPasskey = () => act.run(async () => send({ passkey: await stepUpAssert("approval.decide", `${a.run_id}/${a.step_id}/${decision}`) }), "Decision recorded");
  return (
    <Modal title={decision === "approved" ? "Approve" : "Reject"} onClose={onClose}>
      <p>
        {decision === "approved" ? "Approve" : "Reject"} <strong>{a.step_name || a.step_id}</strong> on {a.workflow}? Your decision and what you were shown are recorded.
      </p>
      {showSubject && <SubjectSummary subject={a.subject} />}
      {a.first_payment && decision === "approved" && (
        <div className="warning" role="note">
          <strong>First payment to this account.</strong> Your business has not paid it before. Check the account number and name with the person you are paying, by phone or in person, before you approve.
        </div>
      )}
      <Field label="Comment (optional)" hint="Kept in the audit log. For a payment, the person who asked sees it.">
        <VoiceTextarea rows={2} maxLength={500} value={comment} onChange={(e) => setComment(e.target.value)} />
      </Field>
      {needsCode && passkeysSupported() && (
        <p onMouseDown={keepFocus}>
          <button className="primary" disabled={act.busy || comment.length > 500} onClick={() => void withPasskey()}>
            Confirm with your passkey
          </button>{" "}
          {!me?.factors?.passkey && (
            <span className="hint">
              No passkey yet? Add one under <Link to="/account">Account</Link>.
            </span>
          )}
        </p>
      )}
      {needsCode && !passkeyOnly && (
        <Field label="Or an authenticator code" hint={me?.totp ? "The six figures your authenticator app shows now." : <>No authenticator yet? Add one under <Link to="/account">Account</Link>.</>}>
          <input inputMode="numeric" autoComplete="one-time-code" maxLength={6} value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))} />
        </Field>
      )}
      <ErrorBox error={act.error} />
      <div className="decide-actions" onMouseDown={keepFocus}>
        <button className={decision === "approved" ? "primary" : "danger"} disabled={act.busy || comment.length > 500 || (needsCode && (passkeyOnly || code.length !== 6))} onClick={() => void submit()}>
          Confirm
        </button>
        <button className="quiet" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** What an approval asks, for its confirm sheet: the amount, payee and fields in words, or the subject as it is when it has no fields. */
export function SubjectSummary({ subject }: { subject: unknown }) {
  const w = subjectWords(subject);
  const rows: [string, string][] = [
    ...(w.amount ? [["Amount", w.amount] as [string, string]] : []),
    ...(w.to ? [["To", w.to] as [string, string]] : []),
    ...(w.account ? [["Account", w.account] as [string, string]] : []),
    ...w.rest,
  ];
  if (rows.length === 0) return subject === undefined || subject === null ? null : <Json value={subject} />;
  return (
    <dl className="sheet-summary">
      {rows.map(([k, v]) => (
        <div key={k}>
          <dt>{k}</dt>
          <dd>{v}</dd>
        </div>
      ))}
    </dl>
  );
}

/** Versions waiting for a second person to publish them (four-eyes). */
function PublishReviews() {
  const { data, error, reload } = useLoad(() => get<{ requests: PublishRequest[] }>("/v1/publish-requests"), []);
  const act = useAction();
  const [rejecting, setRejecting] = useState<PublishRequest | null>(null);
  // What a version does that its approver should know first, such as paying
  // with nobody asked: said before it goes live, as in the editor.
  const [said, setSaid] = useState<{ key: string; words: string[] }>();
  if (!data || data.requests.length === 0) return error ? <ErrorBox error={error} /> : null;
  const send = async (r: PublishRequest, verdict: "approve" | "reject", comment = "") => {
    await post(`/v1/workflows/${r.workflow_id}/versions/${r.version}/publish/${verdict}`, comment ? { comment } : {});
    setRejecting(null);
    setSaid(undefined);
    reload();
  };
  const approve = async (r: PublishRequest) => {
    const key = `${r.workflow_id}/${r.version}`;
    if (said?.key !== key) {
      const read = await get<Readiness>(`/v1/workflows/${r.workflow_id}/versions/${r.version}/readiness`);
      const words = read.ready ? saidBeforePublish(read.needs).map((n) => n.message) : [];
      if (words.length > 0) {
        setSaid({ key, words });
        return;
      }
    }
    await send(r, "approve");
    toast("Published");
  };
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Publishing to review</h2>
      <p className="hint">Publishing needs a second person. You cannot publish a version you wrote or asked to publish. Those who can were told.</p>
      <ErrorBox error={act.error} />
      <table>
        <tbody>
          {data.requests.map((r) => (
            <tr key={`${r.workflow_id}/${r.version}`}>
              <td>
                <Link to={`/workflows/${r.workflow_id}?v=${r.version}`}>
                  {r.workflow} v{r.version}
                </Link>
                {r.changes && r.changes.length > 0 && (
                  <ul className="plain-list hint" aria-label={`What publishing ${r.workflow} changes`} data-testid="publish-changes">
                    {r.changes.map((c) => (
                      <li key={c}>{c}</li>
                    ))}
                  </ul>
                )}
                {said?.key === `${r.workflow_id}/${r.version}` && (
                  <div className="notice" role="alert" data-testid="publish-said">
                    {said.words.map((w) => (
                      <p key={w}>{w}</p>
                    ))}
                  </div>
                )}
              </td>
              <td className="hint">
                {r.asked ? "you asked" : `${r.requested_by_name ?? "somebody"} asked`} {fmtTime(r.requested_at)}
              </td>
              <td style={{ textAlign: "right" }}>
                {r.asked ? (
                  <>
                    <span className="hint">Waiting for somebody else. </span>
                    <button disabled={act.busy} onClick={() => void act.run(() => send(r, "reject"), "Request taken back")}>
                      Take back
                    </button>
                  </>
                ) : r.wrote ? (
                  <span className="hint">You wrote it, so somebody else decides.</span>
                ) : (
                  <>
                    <button className="primary" disabled={act.busy} onClick={() => void act.run(() => approve(r), false)}>
                      {said?.key === `${r.workflow_id}/${r.version}` ? "Publish anyway" : "Publish"}
                    </button>{" "}
                    <button className="danger" disabled={act.busy} onClick={() => setRejecting(r)}>
                      Reject
                    </button>
                  </>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {rejecting && <RejectReason what={`${rejecting.workflow} v${rejecting.version}`} onClose={() => setRejecting(null)} onReject={(why) => send(rejecting, "reject", why)} />}
    </section>
  );
}

/** Time-boxed handover of approval roles, for leave or cover. */
function Delegations() {
  const { me, can } = useAuth();
  const { data, error, reload } = useLoad(() => get<{ delegations: Delegation[] }>("/v1/delegations"), []);
  const [form, setForm] = useState({ to: "", roles: [] as string[], ends: "", reason: "" });
  const act = useAction();
  const approvalRoles = (me?.roles ?? []).filter((r) => !["owner", "admin", "builder", "operator", "auditor", "viewer", "gate", "sales", "cashier", "shift_manager"].includes(r));
  const handOver = can("approval.decide") && approvalRoles.length > 0;
  const picked = form.roles.filter((r) => approvalRoles.includes(r));
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Delegations</h2>
      <p className="hint">Going away? Hand your approvals to a colleague until a day you choose, at most 90 days ahead. They must be able to answer approvals themselves (the Approver role in Team), and they are told. Every handover, and every answer given under it, is kept in the audit log.</p>
      <ErrorBox error={error ?? act.error} />
      {data && data.delegations.length > 0 && (
        <table style={{ marginBottom: 10 }}>
          <tbody>
            {data.delegations.map((d) => {
              const live = !d.revoked_at && new Date(d.ends_at) > new Date();
              return (
                <tr key={d.id}>
                  <td>
                    {d.from_email} → {d.to_email}
                  </td>
                  <td>{d.roles.map((r) => r.replace(/_/g, " ")).join(", ")}</td>
                  <td className="hint">
                    {fmtTime(d.starts_at)} – {fmtTime(d.ends_at)} · {d.reason}
                    {d.revoked_at && " · revoked"}
                  </td>
                  <td style={{ textAlign: "right" }}>
                    {live && (d.from_user === me?.user?.id || can("member.manage")) && (
                      <button className="danger" disabled={act.busy} onClick={() => void act.run(async () => (await del(`/v1/delegations/${d.id}`), reload()), "Delegation removed")}>
                        Revoke
                      </button>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      {!handOver && approvalRoles.length > 0 && (
        <p className="hint">You answer requests for {approvalRoles.map(roleSays).join(" and ")}, but handing them over needs the Approver role too. An owner can give it to you in Team.</p>
      )}
      {!handOver && approvalRoles.length === 0 && can("approval.decide") && (
        <p className="hint">You have no approval role of your own to hand over. {me?.roles.includes("owner") ? "Owners can answer every request, so give somebody the role a request goes to in Team before you go away." : ""}</p>
      )}
      {handOver && (
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await post("/v1/delegations", {
                to: form.to,
                roles: picked.length > 0 ? picked : approvalRoles,
                ends_at: new Date(form.ends).toISOString(),
                reason: form.reason,
              });
              setForm({ to: "", roles: [], ends: "", reason: "" });
              reload();
            }, "Handed over. They were told");
          }}
        >
          <Field label="Colleague's email">
            <input type="email" value={form.to} onChange={(e) => setForm({ ...form, to: e.target.value })} required />
          </Field>
          {approvalRoles.length > 1 ? (
            <fieldset className="sf-choices">
              <legend>Roles to hand over</legend>
              {approvalRoles.map((r) => (
                <label key={r} className="row">
                  <input type="checkbox" checked={picked.includes(r)} onChange={(e) => setForm({ ...form, roles: e.target.checked ? [...picked, r] : picked.filter((x) => x !== r) })} />
                  <span>{r.replace(/_/g, " ")}</span>
                </label>
              ))}
            </fieldset>
          ) : (
            <span className="hint">Role: {approvalRoles[0]?.replace(/_/g, " ")}</span>
          )}
          <Field label="Ends">
            <input type="datetime-local" value={form.ends} onChange={(e) => setForm({ ...form, ends: e.target.value })} required />
          </Field>
          <Field label="Reason">
            <input placeholder="annual leave" value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} required />
          </Field>
          <button type="submit" style={{ flex: "0 0 auto" }} disabled={act.busy || (approvalRoles.length > 1 && picked.length === 0)}>
            Delegate
          </button>
        </form>
      )}
    </section>
  );
}
