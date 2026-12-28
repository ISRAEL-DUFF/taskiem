// Operator console pages besides the review queue: publishers, reviewers,
// the status page, tenants (read-only) and the platform audit chain.

import { useState } from "react";
import { actorLabel, impacts, isClosed, statusesFor, toRFC3339, updateTarget } from "../lib/ops";
import { Badge, ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet, withStepUp, type Incident, type OpsMe, type OpsStaff, type Publisher } from "./client";

export function Publishers() {
  const { data, error, reload } = useLoad(() => opsGet<{ publishers: Publisher[] }>("/catalogue/publishers"), []);
  const [notes, setNotes] = useState<Record<string, string>>({});
  const act = useAction();
  const run = (slug: string, action: "verify" | "suspend" | "reinstate") =>
    act.run(async () => {
      await withStepUp(`ops.publisher.${action}`, slug, `/catalogue/publishers/${slug}/${action}`, { note: notes[slug] ?? "" });
      reload();
    }, "Publisher updated");
  return (
    <>
      <h1>Publishers</h1>
      <p className="hint">
        Verify a namespace once you know who the publisher is and the contact answers. Suspending stops every version from loading at once; the
        publisher is told your note.
      </p>
      <ErrorBox error={error ?? act.error} />
      {data && data.publishers.length === 0 && <div className="empty">No publisher has asked for a namespace.</div>}
      {data && data.publishers.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>Namespace</th>
              <th>Name</th>
              <th>Status</th>
              <th>Requested</th>
              <th>Note</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {data.publishers.map((p) => (
              <tr key={p.slug}>
                <td>
                  <code>{p.slug}</code>
                  <div className="hint">tenant {p.tenant_id}</div>
                </td>
                <td>{p.name}</td>
                <td>
                  <Badge value={p.status} />
                  {p.verified_by && <div className="hint">by {actorLabel(p.verified_by)}</div>}
                </td>
                <td>{fmtTime(p.requested_at)}</td>
                <td>
                  <input
                    aria-label={`Note for ${p.slug}`}
                    placeholder={p.status_note ?? "Note (shown to the publisher)"}
                    value={notes[p.slug] ?? ""}
                    onChange={(e) => setNotes({ ...notes, [p.slug]: e.target.value })}
                  />
                </td>
                <td style={{ whiteSpace: "nowrap" }}>
                  {p.status === "pending" && (
                    <button disabled={act.busy} onClick={() => void run(p.slug, "verify")}>
                      Verify
                    </button>
                  )}
                  {p.status === "verified" && (
                    <button className="danger" disabled={act.busy || !(notes[p.slug] ?? "").trim()} onClick={() => void run(p.slug, "suspend")}>
                      Suspend
                    </button>
                  )}
                  {p.status === "suspended" && (
                    <button disabled={act.busy} onClick={() => void run(p.slug, "reinstate")}>
                      Reinstate
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

export function Reviewers({ me }: { me: OpsMe }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ reviewers: { email: string; added_by: string; added_at: string }[] }>("/catalogue/reviewers"), []);
  const owner = can("staff");
  const [off, setOff] = useState("");
  return (
    <>
      <h1>Reviewers</h1>
      <p className="hint">
        The staff who may review connectors sent to the catalogue. {me.reviewer ? "You are on the list." : "You are not on the list."}
        {!owner && " An Owner changes it."}
      </p>
      <ErrorBox error={error} />
      {data?.reviewers.length === 0 && <div className="empty">Nobody reviews connectors yet.</div>}
      {data?.reviewers.map((r) => (
        <article key={r.email} className="card" style={{ marginTop: 16 }} aria-label={r.email} data-testid="ops-reviewer">
          <strong style={{ overflowWrap: "anywhere" }}>{r.email}</strong>
          <p className="hint">
            Added by {actorLabel(r.added_by)}, {fmtTime(r.added_at)}
          </p>
          {owner && off !== r.email && <button onClick={() => setOff(r.email)}>Take off the list</button>}
          {owner && off === r.email && <ReviewerForm email={r.email} onClose={() => setOff("")} onDone={() => (setOff(""), reload())} />}
        </article>
      ))}
      {owner && data && <ReviewerForm key={data.reviewers.length} on={data.reviewers.map((r) => r.email)} onDone={reload} />}
    </>
  );
}

/** Takes email off the list, or with none given, adds one of the staff. */
function ReviewerForm({ email, on = [], onClose, onDone }: { email?: string; on?: string[]; onClose?: () => void; onDone: () => void }) {
  const staff = useLoad(async () => (email ? null : (await opsGet<{ staff: OpsStaff[] }>("/staff")).staff.filter((p) => p.status === "active")), []);
  const [who, setWho] = useState(email ?? "");
  const [reason, setReason] = useState("");
  const act = useAction();
  const left = (staff.data ?? []).filter((p) => !on.includes(p.email));
  if (!email && !staff.error && left.length === 0) return null;
  return (
    <form
      className={email ? undefined : "card"}
      style={{ marginTop: 16 }}
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(
          async () => {
            await withStepUp(email ? "ops.reviewer.remove" : "ops.reviewer.add", who, "/catalogue/reviewers", { email: who, on: !email, reason: reason.trim() });
            onDone();
          },
          email ? `${who} no longer reviews connectors.` : `${who} can review connectors now.`,
        );
      }}
    >
      {!email && (
        <>
          <h2 style={{ marginTop: 0 }}>Add a reviewer</h2>
          <Field label="Who">
            <select value={who} onChange={(e) => setWho(e.target.value)} required>
              <option value="">Choose one of the staff</option>
              {left.map((p) => (
                <option key={p.id} value={p.email}>
                  {p.name ? `${p.name}, ${p.email}` : p.email}
                </option>
              ))}
            </select>
          </Field>
        </>
      )}
      <Field label="Why (kept in the platform audit)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error ?? staff.error} />
      <div className="row">
        <button className={email ? "danger" : "primary"} disabled={act.busy || !who || !reason.trim()}>
          {email ? "Take off with passkey" : "Add with passkey"}
        </button>
        {onClose && (
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}

interface Component {
  ID: string;
  Name: string;
}

export function Status() {
  const { data, error, reload } = useLoad(() => opsGet<{ incidents: Incident[]; components: Component[] }>("/status/incidents"), []);
  const [kind, setKind] = useState("incident");
  const [title, setTitle] = useState("");
  const [message, setMessage] = useState("");
  const [impact, setImpact] = useState("degraded");
  const [components, setComponents] = useState<string[]>([]);
  const [starts, setStarts] = useState("");
  const [ends, setEnds] = useState("");
  const act = useAction();
  const open = () =>
    act.run(async () => {
      await withStepUp("ops.status.open", kind, "/status/incidents", {
        kind,
        title,
        message,
        components,
        ...(kind === "incident" ? { impact } : { starts_at: toRFC3339(starts), ends_at: toRFC3339(ends) }),
      });
      setTitle("");
      setMessage("");
      reload();
    }, "Posted on the status page");
  return (
    <>
      <h1>Status page</h1>
      <p className="hint">
        What customers see at <a href="/status">/status</a>. Operators' names stay here, never on the page.
      </p>
      <ErrorBox error={error} />
      <div className="card">
        <h2>Declare</h2>
        <div className="row">
          <Field label="Kind">
            <select value={kind} onChange={(e) => setKind(e.target.value)}>
              <option value="incident">Incident</option>
              <option value="maintenance">Maintenance</option>
            </select>
          </Field>
          <Field label="Title">
            <input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={200} />
          </Field>
          {kind === "incident" ? (
            <Field label="Impact">
              <select value={impact} onChange={(e) => setImpact(e.target.value)}>
                {impacts.map((i) => (
                  <option key={i} value={i}>
                    {i.replaceAll("_", " ")}
                  </option>
                ))}
              </select>
            </Field>
          ) : (
            <>
              <Field label="Starts">
                <input type="datetime-local" value={starts} onChange={(e) => setStarts(e.target.value)} />
              </Field>
              <Field label="Ends">
                <input type="datetime-local" value={ends} onChange={(e) => setEnds(e.target.value)} />
              </Field>
            </>
          )}
        </div>
        <fieldset style={{ border: "none", padding: 0 }}>
          <legend className="hint">Components</legend>
          {(data?.components ?? []).map((c) => (
            <label key={c.ID} className="inline" style={{ marginRight: 16 }}>
              <input
                type="checkbox"
                checked={components.includes(c.ID)}
                onChange={(e) => setComponents(e.target.checked ? [...components, c.ID] : components.filter((x) => x !== c.ID))}
              />
              {c.Name}
            </label>
          ))}
        </fieldset>
        <Field label="Message">
          <textarea rows={3} value={message} onChange={(e) => setMessage(e.target.value)} />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" disabled={act.busy || !title.trim() || !message.trim() || components.length === 0} onClick={() => void open()}>
          {kind === "incident" ? "Open incident" : "Schedule maintenance"}
        </button>
      </div>
      <h2>Last 90 days</h2>
      {data && data.incidents.length === 0 && <div className="empty">No incidents or maintenance.</div>}
      {data?.incidents.map((i) => <IncidentCard key={i.id} incident={i} onChange={reload} />)}
    </>
  );
}

function IncidentCard({ incident: i, onChange }: { incident: Incident; onChange: () => void }) {
  const [status, setStatus] = useState(i.status);
  const [message, setMessage] = useState("");
  const act = useAction();
  const post = () =>
    act.run(async () => {
      await withStepUp("ops.status.update", updateTarget(i.id, status), `/status/incidents/${i.id}/updates`, { status, message });
      setMessage("");
      onChange();
    }, "Update posted");
  return (
    <div className="card" aria-label={i.title}>
      <h3 style={{ marginTop: 0 }}>
        {i.title} <Badge value={i.status} /> <span className="hint">{i.kind}</span>
      </h3>
      <p className="hint">
        {i.components.join(", ")} · opened {fmtTime(i.created_at)}
        {i.starts_at && ` · window ${fmtTime(i.starts_at)} to ${fmtTime(i.ends_at)}`}
      </p>
      <ul>
        {i.updates.map((u, n) => (
          <li key={n}>
            <strong>{u.status}</strong> ({u.impact.replaceAll("_", " ")}) {fmtTime(u.at)}: {u.message} <span className="hint">{u.actor && actorLabel(u.actor)}</span>
          </li>
        ))}
      </ul>
      {!i.closed && !isClosed(i.kind, i.status) && (
        <div className="row">
          <Field label="New status">
            <select value={status} onChange={(e) => setStatus(e.target.value)}>
              {statusesFor(i.kind).map((s) => (
                <option key={s} value={s}>
                  {s.replaceAll("_", " ")}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Update">
            <input value={message} onChange={(e) => setMessage(e.target.value)} />
          </Field>
          <div>
            <ErrorBox error={act.error} />
            <button disabled={act.busy || !message.trim()} onClick={() => void post()}>
              Post update
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
