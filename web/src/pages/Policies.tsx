import { useState } from "react";
import { get, post, put, type PolicySaved, type PolicyVersion } from "../api";
import { useAuth } from "../auth";
import { RejectReason } from "../reviews";
import { Badge, ErrorBox, Field, Json, JsonInput, PageHeader, fmtTime, useAction, useLoad } from "../ui";
import { toast } from "../toast";

const example = {
  rules: [
    { when: "=subject.amount_kobo < 50000000", levels: [{ role: "credit_officer" }] },
    { when: "=subject.amount_kobo >= 50000000", levels: [{ role: "credit_officer" }, { role: "head_of_credit" }], step_up: "totp" },
  ],
  constraints: { forbid_self_approval: true, distinct_approvers: true, allow_sole_approver: true },
  timeout: "24h",
  on_timeout: "escalate:head_of_operations",
};

/** What a save came to, in words. */
function savedWords(s: PolicySaved): string {
  if (s.unchanged) return `Nothing changed: ${s.name} version ${s.version} already says exactly this.`;
  if (s.state === "pending") return `Version ${s.version} of ${s.name} is saved and waits for a second person. Those who can approve it were told.`;
  return `Version ${s.version} of ${s.name} is saved and active for new runs.`;
}

/** The policy's other versions, older and refused ones too, read when opened. */
function OtherVersions({ p }: { p: PolicyVersion }) {
  const [open, setOpen] = useState(false);
  const { data, error } = useLoad(() => (open ? get<{ versions: PolicyVersion[] }>(`/v1/policies/${p.name}`) : Promise.resolve(undefined)), [open, p.name, p.version]);
  return (
    <details onToggle={(e) => setOpen(e.currentTarget.open)} data-testid="policy-versions">
      <summary>Its other versions</summary>
      <ErrorBox error={error} />
      {data?.versions
        .filter((v) => v.version !== p.version)
        .map((v) => (
          <div key={v.version}>
            <div className="toolbar">
              <strong className="grow">v{v.version}</strong>
              <Badge value={v.state} />
              <span className="hint">{fmtTime(v.created_at)}</span>
            </div>
            <Json value={v.document} />
          </div>
        ))}
    </details>
  );
}

/**
 * Approval policies (spec 9.1): reusable rules an approval step names. The
 * first rule whose condition holds for the approval's subject sets who
 * approves, in which order, and with what step-up.
 */
export function Policies() {
  const { can } = useAuth();
  const { data, error, reload } = useLoad(() => get<{ policies: PolicyVersion[] }>("/v1/policies"), []);
  const [name, setName] = useState("");
  const [doc, setDoc] = useState<unknown>(example);
  const [bad, setBad] = useState(false);
  const [saved, setSaved] = useState<PolicySaved | null>(null);
  const [rejecting, setRejecting] = useState<PolicyVersion | null>(null);
  const act = useAction();
  // Saved, the name and the box are cleared, so a second press saves
  // nothing twice.
  const save = () =>
    act.run(async () => {
      const r = await put<PolicySaved>(`/v1/policies/${name}`, { document: doc });
      setSaved(r);
      setName("");
      setDoc({ ...example });
      reload();
      toast(r.unchanged ? "Nothing changed" : "Policy saved");
    }, false);
  const manage = can("policy.manage");
  return (
    <>
      <PageHeader title="Approval policies" description="Who must approve what, at which levels, and with which second factor." />
      <p className="hint">
        An approval step names a policy in its configuration. Runs keep the version that was active when they started. Conditions are CEL over the
        approval's <code>subject</code>. A rule's <code>step_up</code> is the weakest second factor it takes: <code>whatsapp_pin</code> (the
        approver's WhatsApp PIN, or anything stronger), <code>totp</code> (an authenticator code or a passkey) or <code>passkey</code>.
      </p>
      <ErrorBox error={error ?? act.error} />
      <div className={manage && data?.policies.length ? "run-desk policy-cols" : undefined}>
        <div>
      {data?.policies.map((p) => (
        <section className="card" key={`${p.name}/${p.version}`} data-testid={`policy-${p.name}-${p.version}`}>
          <div className="toolbar">
            <strong className="grow">
              {p.name} v{p.version}
            </strong>
            <Badge value={p.state} />
            <span className="hint">
              by {p.created_by_name || (p.created_by.startsWith("git:") ? "Git" : "somebody no longer here")} {fmtTime(p.created_at)}
            </span>
          </div>
          <Json value={p.document} />
          {p.version > 1 && <OtherVersions p={p} />}
          <div className="toolbar" style={{ marginTop: 8 }}>
            {manage && (
              <button onClick={() => (setName(p.name), setDoc(p.document))} disabled={act.busy}>
                Edit as new version
              </button>
            )}
            {manage && p.state === "pending" && !p.yours && (
              <>
                <button className="primary" disabled={act.busy} onClick={() => void act.run(async () => (await post(`/v1/policies/${p.name}/versions/${p.version}/approve`), reload()), "Approved")}>
                  Approve
                </button>
                <button className="danger" disabled={act.busy} onClick={() => setRejecting(p)}>
                  Reject
                </button>
              </>
            )}
            {p.state === "pending" && <span className="hint">{p.yours ? "Waiting for a second person: you saved it, so somebody else approves it. They were told." : "Waiting for a second person to approve it."}</span>}
          </div>
        </section>
      ))}
        </div>
        <div>
      {manage && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Save a policy version</h2>
          <Field label="Name">
            <input className="mono" value={name} onChange={(e) => setName(e.target.value)} placeholder="high_value_disbursement" />
          </Field>
          <Field label="Policy (JSON)">
            <JsonInput value={doc} onChange={setDoc} onBad={setBad} rows={16} />
          </Field>
          <button className="primary" disabled={act.busy || !name || doc === undefined || bad} onClick={() => void save()}>
            Save
          </button>
          {saved && (
            <div className={saved.warnings ? "warning" : "notice"} role="status" data-testid="policy-saved">
              <strong>{savedWords(saved)}</strong>
              {saved.warnings?.map((w) => <p key={w}>{w}</p>)}
            </div>
          )}
        </section>
      )}
        </div>
      </div>
      {rejecting && (
        <RejectReason
          what={`${rejecting.name} v${rejecting.version}`}
          onClose={() => setRejecting(null)}
          onReject={async (comment) => {
            await post(`/v1/policies/${rejecting.name}/versions/${rejecting.version}/reject`, comment ? { comment } : {});
            setRejecting(null);
            reload();
          }}
        />
      )}
    </>
  );
}
