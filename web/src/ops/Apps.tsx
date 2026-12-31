// Business apps, Taskiem's side (docs/spec/business-apps.md §9.7, §11.3):
// the apps that wait to be looked at, every other one, and stopping one
// that harms people. Every decision asks for the operator's passkey.

import { useState } from "react";
import { Link } from "react-router-dom";
import { Badge, ErrorBox, Field, fmtTime, Skeleton, useAction, useLoad } from "../ui";
import { commandLabel, seesWord, waitsWords, type AppDoc, type AppTried } from "../lib/appmaker";
import { useCan } from "./can";
import { opsGet, withStepUp } from "./client";

interface OpsApp {
  tenant: string;
  business: string;
  status: string;
  checked_as?: string | null;
  checked_at?: string | null;
  stopped_at?: string | null;
  stopped_note?: string | null;
  live_version?: number | null;
  version: number;
  state: string;
  why: string[];
  tried: AppTried[];
  document: AppDoc;
  hosts: string[];
  published_by: string;
  published_at: string;
}

type Act = "approve" | "refuse" | "stop" | "resume";

const decide = (action: Act, tenant: string, version: number, words: string) => withStepUp(`ops.app.${action}`, tenant, `/apps/${tenant}/${action}`, { version, words: words.trim() });

export function OpsApps() {
  const [all, setAll] = useState(false);
  const { data, error, reload } = useLoad(() => opsGet<{ apps: OpsApp[] }>(`/apps${all ? "" : "?waiting=1"}`), [all]);
  return (
    <>
      <h1>Business apps</h1>
      <p className="hint">
        A business’s own /name in people’s Taskiem chat. Before the first version, a new name, word or web address, or something new it asks to see, check that the business is who it says: its registered name, and that the
        word is its own.
      </p>
      <label className="inline">
        <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} /> Show every app, not only those waiting
      </label>
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={3} />}
      {data?.apps.length === 0 && <div className="empty">{all ? "No business has published an app yet." : "No app is waiting."}</div>}
      {data?.apps.map((a) => (
        <OneApp key={a.tenant} a={a} onDone={reload} />
      ))}
    </>
  );
}

function OneApp({ a, onDone }: { a: OpsApp; onDone: () => void }) {
  const d = a.document;
  const can = useCan();
  const [words, setWords] = useState("");
  const act = useAction();
  const waiting = a.state === "waiting";
  const run = (action: Act, done: string) =>
    act.run(async () => {
      await decide(action, a.tenant, a.version, words);
      setWords("");
      onDone();
    }, done);
  const state = a.stopped_at ? "stopped" : waiting ? "waiting" : a.status;
  return (
    <section className="card" data-testid="ops-app" data-handle={d.handle} aria-label={`/${d.handle}`}>
      <h2>
        /{d.handle} · {d.name} <Badge value={state} />
      </h2>
      <p>{d.about}</p>
      {waiting && a.why.length > 0 && <p className="hint">{waitsWords(a.why)}</p>}
      {a.stopped_at && (
        <p className="error">
          Stopped {fmtTime(a.stopped_at)}: {a.stopped_note}
        </p>
      )}
      <dl className="kv">
        <dt>Business</dt>
        <dd>
          {can("business.view") ? <Link to={`/ops/tenants/${a.tenant}`}>{a.business}</Link> : a.business}
        </dd>
        <dt>Checked as</dt>
        <dd>{a.checked_as ? `${a.checked_as}, ${fmtTime(a.checked_at)}` : "Not yet"}</dd>
        <dt>Its system</dt>
        <dd>{d.connection?.url ?? "None: workflows answer"}</dd>
        <dt>Websites it proved</dt>
        <dd>{a.hosts.join(", ") || "None"}</dd>
        <dt>Asks to see</dt>
        <dd>{d.sees?.map(seesWord).join(", ") || "Nothing"}</dd>
        {d.pin && (
          <>
            <dt>Asks for its own PIN</dt>
            <dd>
              {d.pin.why} ({d.pin.digits} digits)
            </dd>
          </>
        )}
        {d.accounts && (
          <>
            <dt>Accounts</dt>
            <dd>People can bring the one they have there</dd>
          </>
        )}
        <dt>Help</dt>
        <dd>{[d.help?.phone, d.help?.email, d.help?.hours].filter(Boolean).join(" · ")}</dd>
        <dt>Version</dt>
        <dd>
          {a.version}, sent {fmtTime(a.published_at)} by {a.published_by}
        </dd>
      </dl>
      <details>
        <summary className="ops-sum">
          {d.commands.length} {d.commands.length === 1 ? "command" : "commands"}
        </summary>
        <ul>
          {d.commands.map((c) => (
            <li key={c.name}>
              <strong>{commandLabel(c)}</strong> (/{d.handle} {c.name}): {c.about}
              {Object.values(c.input?.properties ?? {}).length > 0 && ` Asks: ${Object.values(c.input?.properties ?? {}).map((p) => p.title).join(", ")}.`}
            </li>
          ))}
        </ul>
      </details>
      <details>
        <summary className="ops-sum">What was tried before it was sent</summary>
        <ul>
          {a.tried.map((t, i) => (
            <li key={i}>
              {t.ok ? "Works" : "Does not work"}: {t.what}
              {t.problem && ` ${t.problem}`}
            </li>
          ))}
        </ul>
      </details>
      <ErrorBox error={act.error} />
      <Field label={waiting ? "To approve: its registered name, as you checked it. To refuse or stop: why (the business is told)" : a.stopped_at ? "Note" : "Why it is stopped (the business and its people are told)"}>
        <input value={words} maxLength={500} onChange={(e) => setWords(e.target.value)} />
      </Field>
      <div className="row-actions">
        {waiting && (
          <>
            <button className="primary" disabled={act.busy || !words.trim()} onClick={() => void run("approve", "App approved")}>
              Approve with passkey
            </button>
            <button className="danger" disabled={act.busy || !words.trim()} onClick={() => void run("refuse", "Version refused")}>
              Refuse with passkey
            </button>
          </>
        )}
        {a.stopped_at ? (
          <button disabled={act.busy} onClick={() => void run("resume", "App started again")}>
            Start it again with passkey
          </button>
        ) : (
          a.live_version != null && (
            <button className="danger" disabled={act.busy || !words.trim()} onClick={() => void run("stop", "App stopped")}>
              Stop the app with passkey
            </button>
          )
        )}
      </div>
    </section>
  );
}

/** Stop an app from a report of it, or start it again. */
export function AppAction({ tenant, business }: { tenant: string; business: string }) {
  const [words, setWords] = useState("");
  const [done, setDone] = useState("");
  const act = useAction();
  const run = (action: "stop" | "resume") => {
    if (action === "stop" && !confirm(`Stop ${business}’s app? Nobody can use it until it is started again.`)) return;
    return act.run(
      async () => {
        await decide(action, tenant, 0, words);
        setWords("");
        setDone(action === "stop" ? `${business}’s app is stopped. The business is told, with your reason.` : `${business}’s app answers again.`);
      },
      action === "stop" ? "App stopped" : "App started again",
    );
  };
  return (
    <div className="card" data-testid="ops-app-action">
      <h2>{business}’s app</h2>
      {done && (
        <div className="notice" role="status">
          {done}
        </div>
      )}
      <Field label="Why (the business and its people are told when it is stopped)">
        <input value={words} onChange={(e) => setWords(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button className="danger" disabled={act.busy || !words.trim()} onClick={() => void run("stop")}>
          Stop the app with passkey
        </button>
        <button disabled={act.busy} onClick={() => void run("resume")}>
          Start it again with passkey
        </button>
      </div>
    </div>
  );
}
