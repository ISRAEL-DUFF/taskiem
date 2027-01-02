// One partner (docs/operator-console.md#partners): what it may do, its apps,
// and the businesses under it. Also where a business is made one.

import { useState, type FormEvent } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { toast } from "../toast";
import { Badge, ErrorBox, Field, useAction, useLoad } from "../ui";
import { many } from "./business";
import { useAlone } from "./can";
import { opsGet, type OpsEmbedApp, type OpsPartnerRow, type OpsPartnerView } from "./client";
import { EXTRAS, limitOf, LIMITS, limitWords, mayWords, usedOf } from "./partners";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

const by = (actor: string | null) => (actor ?? "").replace(/^operator:/, "");

export function Partner() {
  const { id = "" } = useParams();
  const [params] = useSearchParams();
  const offset = Number(params.get("offset")) || 0;
  const { data, error, reload } = useLoad(() => opsGet<OpsPartnerView>(`/partners/${id}?offset=${offset}`), [id, offset]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return <div className="empty">Loading…</div>;
  const { business: b, partner: p } = data;
  const waits = data.asked.includes(b.id);
  const can = !b.parent_id && b.kind !== "personal" && b.kind !== "group" && b.status === "active";
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/partners">Partners</Link>
      </p>
      <h1>{b.name}</h1>
      <p>
        {p?.off_at ? <span className="badge sf-status danger">Switched off</span> : p ? <span className="badge sf-status ok">Partner</span> : <span className="badge sf-status">Not a partner</span>}{" "}
        {b.status !== "active" && <Badge value={b.status} />} <Link to={`/ops/tenants/${b.id}`}>Open the business</Link>
      </p>
      {p?.off_at && (
        <p className="notice">
          Switched off {when(p.off_at)} by {by(p.off_by)}: {(p.off_for ?? "").replace(/\.+$/, "")}. Its partner API and its apps do not work. The businesses under it keep what they have and work on, within the limits below.
        </p>
      )}
      <section className="card" aria-labelledby="ops-may">
        <h2 id="ops-may">What it may do</h2>
        {p && (
          <dl className="kv" style={{ marginBottom: 14 }}>
            {mayWords(p, undefined).map((x) => (
              <div key={x.label}>
                <dt>{x.label}</dt>
                <dd>{x.text}</dd>
              </div>
            ))}
            {!p.off_at && (
              <div>
                <dt>Last changed</dt>
                <dd>
                  {when(p.changed_at)}, by {by(p.changed_by)}
                </dd>
              </div>
            )}
          </dl>
        )}
        {!p && <p>A partner may put Taskiem in an app of its own, and make businesses under it that only its app opens.</p>}
        {waits ? (
          <p>
            A change waits for a second person in <Link to="/ops/requests">Requests</Link>.
          </p>
        ) : can ? (
          <Change id={b.id} p={p} onDone={reload} />
        ) : (
          <p className="hint">{b.parent_id ? "It is under another partner, so it cannot be one." : "Only an active business can be one."}</p>
        )}
      </section>
      {(p || data.apps.length > 0) && (
        <>
          <h2>Its apps</h2>
          {data.apps.length === 0 && <div className="empty">It has made no app yet.</div>}
          {data.apps.map((a) => (
            <App key={a.id} a={a} waits={data.asked.includes(a.id)} partnerOff={!p || !!p.off_at} onDone={reload} />
          ))}
        </>
      )}
      {(p || data.children.length > 0) && <Children d={data} offset={offset} />}
      {p && !p.off_at && (
        <>
          <h2>Switch it off</h2>
          <Ask
            op="ops.partner.off"
            target={b.id}
            path={`/partners/${b.id}/off`}
            needs="partners"
            button="Switch off this partner"
            send="Switch it off with passkey"
            label="Why (the business reads it)"
            hint={`Its partner API and ${p.apps === 1 ? "its app" : `its ${many(p.apps, "app", "apps")}`} stop at once, for everyone using them. The ${many(p.children, "business", "businesses")} under it keep what they have and work on; to stop one, suspend it on its own page. Putting it back takes a second person.`}
            done={`${b.name} is switched off.`}
            onDone={reload}
          />
        </>
      )}
    </>
  );
}

function Change({ id, p, onDone }: { id: string; p: OpsPartnerRow | null; onDone: () => void }) {
  const alone = useAlone();
  const start = () => Object.fromEntries(LIMITS.map((l) => [l.key, p?.[l.key] ? String(p[l.key]) : ""]));
  const [open, setOpen] = useState(false);
  const [text, setText] = useState<Record<string, string>>(start);
  const [extras, setExtras] = useState<string[]>(p?.capabilities ?? []);
  const [reason, setReason] = useState("");
  const act = useAction();
  const verb = !p ? "Make it a partner" : p.off_at ? "Switch it on again" : "Change it";
  if (!open)
    return (
      <p>
        <button
          type="button"
          onClick={() => {
            setText(start());
            setExtras(p?.capabilities ?? []);
            setOpen(true);
          }}
        >
          {verb}
        </button>
      </p>
    );
  const limits = Object.fromEntries(LIMITS.map((l) => [l.key, limitOf(text[l.key] ?? "")]));
  const wrong = Object.values(limits).includes(null);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("partner.set", id, reason.trim(), { ...limits, capabilities: extras });
      toast(askedWords(out, "Done. The business is told.", "Asked. It changes once a second person approves it in Requests."));
      setOpen(false);
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={verb}>
      {LIMITS.map((l) => (
        <Field key={l.key} label={l.label} hint={limits[l.key] === null ? "Write a whole number, or leave it empty." : `Empty: ${limitWords(0).toLowerCase()}.`}>
          <input value={text[l.key]} inputMode="numeric" maxLength={13} aria-invalid={limits[l.key] === null} onChange={(e) => setText({ ...text, [l.key]: e.target.value })} />
        </Field>
      ))}
      <fieldset style={{ border: 0, margin: "0 0 4px", padding: 0 }}>
        <legend style={{ padding: 0, marginBottom: 6 }}>Extras</legend>
        {EXTRAS.map((x) => (
          <label key={x.id} className="inline" style={{ display: "flex", marginBottom: 10 }}>
            <input type="checkbox" checked={extras.includes(x.id)} onChange={(e) => setExtras(e.target.checked ? [...extras, x.id] : extras.filter((y) => y !== x.id))} />
            <span>
              {x.label}. <span className="hint">{x.hint}</span>
            </span>
          </label>
        ))}
      </fieldset>
      <Field label="Why" hint={alone ? "The business can read it in its audit log." : "The person who approves it reads this, and the business in its audit log."}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || wrong || !reason.trim()}>
          {alone ? `${verb} with passkey` : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

function App({ a, waits, partnerOff, onDone }: { a: OpsEmbedApp; waits: boolean; partnerOff: boolean; onDone: () => void }) {
  const works = a.status === "active" && !partnerOff;
  return (
    <section className="card" aria-label={a.name} data-testid="ops-embed-app">
      <h3>
        {a.name}{" "}
        <span className={`badge sf-status ${a.off_at ? "danger" : works ? "ok" : "warn"}`}>{a.off_at ? "Switched off by Taskiem" : works ? "On" : partnerOff ? "Not working" : "Off, by the partner"}</span>
      </h3>
      <dl className="kv" style={{ marginBottom: 14 }}>
        <div>
          <dt>Shown on</dt>
          <dd>{[...a.domains, ...a.origins].map((o) => o.replace(/^https:\/\//, "")).join(", ") || "No website: its server only"}</dd>
        </div>
        <div>
          <dt>People</dt>
          <dd>
            {a.people.toLocaleString("en-NG")}
            {a.last_used ? `, last signed in ${when(a.last_used)}` : ""}
          </dd>
        </div>
        <div>
          <dt>Taskiem’s name</dt>
          <dd>{a.white_label ? "Left out" : "Shown"}</dd>
        </div>
        <div>
          <dt>Made</dt>
          <dd>{when(a.created_at)}</dd>
        </div>
      </dl>
      {a.off_at && (
        <p>
          Switched off {when(a.off_at)} by {by(a.off_by)}: {a.off_for}
        </p>
      )}
      {!a.off_at && (
        <Ask
          op="ops.embed_app.off"
          target={a.id}
          path={`/embed-apps/${a.id}/off`}
          needs="partners"
          button="Switch it off"
          send="Switch it off with passkey"
          label="Why (the business reads it)"
          hint="It stops at once for everyone using it. The partner cannot switch it on again: that takes two of Taskiem’s staff."
          done={`${a.name} is switched off.`}
          onDone={onDone}
        />
      )}
      {a.off_at &&
        (waits ? (
          <p>
            Switching it on waits for a second person in <Link to="/ops/requests">Requests</Link>.
          </p>
        ) : (
          <SwitchOn a={a} onDone={onDone} />
        ))}
    </section>
  );
}

function SwitchOn({ a, onDone }: { a: OpsEmbedApp; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Switch it on again
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("partner.app.on", a.id, reason.trim());
      toast(askedWords(out, `Taskiem no longer holds ${a.name} off.`, "Asked. It is on once a second person approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Switch it on again">
      {a.was === "disabled" && <p className="hint">The partner has it off as well, so it stays off until the partner switches it on.</p>}
      <Field label="Why">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
          {alone ? "Switch it on with passkey" : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

function Children({ d, offset }: { d: OpsPartnerView; offset: number }) {
  return (
    <>
      <h2>Businesses under it</h2>
      {d.partner && <p className="hint">{usedOf(d.partner.children, d.partner.max_children)}, those that run the most first.</p>}
      {d.children.length === 0 && <div className="empty">{offset ? "No more." : "None yet."}</div>}
      {d.children.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th scope="col">Business</th>
              <th scope="col">Runs today</th>
              <th scope="col">Runs this month</th>
              <th scope="col">Since</th>
            </tr>
          </thead>
          <tbody>
            {d.children.map((c) => (
              <tr key={c.id} data-testid="ops-partner-child">
                <td className="primary">
                  <span>
                    <Link to={`/ops/tenants/${c.id}`}>{c.name}</Link> {c.status !== "active" && <Badge value={c.status} />}
                  </span>
                </td>
                <td data-label="Runs today">{c.runs_today.toLocaleString("en-NG")}</td>
                <td data-label="Runs this month">{c.runs_month.toLocaleString("en-NG")}</td>
                <td data-label="Since">{when(c.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {(offset > 0 || d.has_more) && (
        <p className="row">
          {offset > 0 && <Link to={`?offset=${Math.max(0, offset - 50)}`}>Earlier ones</Link>} {d.has_more && <Link to={`?offset=${offset + 50}`}>More</Link>}
        </p>
      )}
    </>
  );
}
