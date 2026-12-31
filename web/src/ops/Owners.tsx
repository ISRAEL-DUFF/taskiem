// A business's owners: when each last used Taskiem, and another in the place
// of one who is lost (docs/operator-console.md#replace-a-lost-owner).

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, type OwnerReplacement, type OwnersSeen } from "./client";
import { OWNER_PROOFS } from "./ownerAsked";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";

const by = (actor: string) => actor.replace(/^operator:/, "");

/** How a replacement stands, in words. */
export function replacementWords(r: OwnerReplacement): string {
  if (r.stopped_by === "owner") return "Stopped by itself: an owner used Taskiem again.";
  if (r.stopped_by === "system") return `Stopped by itself. ${r.stopped_why}`;
  if (r.stopped_at) return `Stopped by ${by(r.stopped_by ?? "")}: “${r.stopped_why}”`;
  if (r.done_at) return `Done ${fmtTime(r.done_at)}.`;
  return `They become an owner on ${fmtTime(r.ends_at)}, unless an owner uses Taskiem before then.`;
}

export function OwnersCard({ tenant, active, names }: { tenant: string; active: boolean; names: Record<string, string> }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<OwnersSeen>(`/tenants/${tenant}/owners`), [tenant]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return null;
  const now = data.replacements.find((r) => !r.stopped_at && !r.done_at);
  const last = data.replacements.find((r) => r !== now);
  const person = (id: string, name: string) => (can("person.view") ? <Link to={`/ops/accounts/${id}`}>{name}</Link> : name);
  return (
    <section className="card" aria-labelledby="ops-owners" data-testid="ops-owners" style={{ marginTop: 20 }}>
      <h2 id="ops-owners" style={{ marginTop: 0 }}>
        Who owns it
      </h2>
      {data.owners.length === 0 && <p>Nobody.</p>}
      <ul>
        {data.owners.map((o) => (
          <li key={o.person}>
            {person(o.person, names[o.person] || "(no name)")}: {o.active ? (o.locked ? "their account is locked" : o.seen_at ? `last used Taskiem ${fmtTime(o.seen_at).toLowerCase()}` : "has never used Taskiem") : "their account is closed"}
          </li>
        ))}
      </ul>
      {now ? (
        <>
          <h3>Another owner is on the way</h3>
          <p>
            {person(now.person, "Their account")}. {replacementWords(now)}
          </p>
          <p className="hint">
            Asked by {by(now.asked_by)}, agreed by {by(now.started_by)}, {fmtTime(now.started_at)}: “{now.note}”
          </p>
          {can("account.lock") && (
            <Ask op="ops.tenant.owner_stop" target={tenant} path={`/tenants/${tenant}/owners/stop`} button="Stop it" hint="At once. The business keeps the owners it has." label="Why" done="Stopped. Its owners stay as they are." needs="account.lock" onDone={reload} />
          )}
        </>
      ) : data.asked ? (
        <p>
          Another owner waits for a second person in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : (
        active && can("person.help") && (data.quiet ? <Replace tenant={tenant} onDone={reload} /> : <p className="hint">An owner used Taskiem in the last 14 days, so they add another themselves, in Members.</p>)
      )}
      {last && (
        <p className="hint">
          {now ? "The one before" : "The last new owner"}, {fmtTime(last.started_at)}: {replacementWords(last)}
        </p>
      )}
    </section>
  );
}

function Replace({ tenant, onDone }: { tenant: string; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [who, setWho] = useState("");
  const [proofs, setProofs] = useState<string[]>([]);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Its owner is lost: add another
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("business.owner", tenant, reason.trim(), { who: who.trim(), proofs });
      toast(askedWords(out, "Started. Its owners and admins are told.", "Asked. It starts once an Owner approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Add another owner" style={{ color: "var(--text)" }}>
      <h3>Add another owner</h3>
      <p className="hint">
        For a business whose owner died, left or cannot be found. {alone ? "It starts at once" : "Once an Owner agrees"}: its owners and admins are told, and an owner who signs in within 72 hours stops it by that alone. An owner who only lost their
        phone gets their own account back instead, on their page.
      </p>
      <Field label="The new owner’s phone number or email" hint="They need a Taskiem account of their own first.">
        <input value={who} onChange={(e) => setWho(e.target.value)} autoComplete="off" />
      </Field>
      <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
        <legend>How they proved they may speak for it (two at least)</legend>
        {Object.entries(OWNER_PROOFS).map(([k, words]) => (
          <label key={k} className="check" style={{ display: "block", margin: "6px 0" }}>
            <input type="checkbox" checked={proofs.includes(k)} onChange={(e) => setProofs(e.target.checked ? [...proofs, k] : proofs.filter((p) => p !== k))} /> {words}
          </label>
        ))}
        <p className="hint">Look, and keep no copy.</p>
      </fieldset>
      <Field label="What you saw and heard" hint="The person who approves reads it, and so can the business, in its audit log.">
        <textarea value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} rows={3} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim() || !who.trim() || proofs.length < 2}>
          {alone ? "Start it with passkey" : "Ask an Owner"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
