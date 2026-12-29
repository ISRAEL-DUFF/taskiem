// The phone app's versions (docs/operator-console.md#app-versions): how many
// phones use each, and the lowest one served.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone } from "./can";
import { opsGet, withStepUp, type OpsAppMinimum, type OpsAppVersion } from "./client";
import { compareVersions, phonesOf, raisable, shutOut } from "./everyday";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

type Answer = { versions: OpsAppVersion[]; minimum: string; past: OpsAppMinimum[]; asked: string };

const by = (actor: string) => actor.replace(/^operator:/, "");
const n = (x: number) => x.toLocaleString("en-NG");

export function AppVersions() {
  const { data, error, reload } = useLoad(() => opsGet<Answer>("/app-versions"), []);
  const phones = data?.versions.reduce((sum, v) => sum + phonesOf(v), 0) ?? 0;
  return (
    <>
      <h1>App versions</h1>
      <p className="hint">Phones that used the Taskiem app in the last 30 days, by the version they run.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <h2>In use</h2>
          {phones === 0 ? (
            <div className="empty">No phone used the app in the last 30 days.</div>
          ) : (
            <ul className="sources">
              {data.versions.map((v) => (
                <li key={v.version ?? ""} data-testid="app-version">
                  <div className="source-head">
                    <span>
                      {v.version ?? "Not known"} {v.old && <span className="badge sf-status warn">Has to update</span>}
                    </span>
                    <span className="num">{n(phonesOf(v))}</span>
                  </div>
                  <div className="share" aria-hidden="true">
                    <span style={{ width: `${(100 * phonesOf(v)) / phones}%` }} />
                  </div>
                  <span className="hint">
                    {n(v.android)} Android, {n(v.ios)} iPhone. {v.version ? "" : "From before the app said which it is. "}Last used {when(v.latest)}.
                  </span>
                </li>
              ))}
            </ul>
          )}
          <h2>The lowest version served</h2>
          <div className="card">
            <p>
              <strong data-testid="app-minimum">{data.minimum}</strong>. An older app says “Update Taskiem” and does nothing else until it is updated.
            </p>
            {data.asked ? (
              <p>
                {data.asked} waits for a second person in <Link to="/ops/requests">Requests</Link>.
              </p>
            ) : (
              <Raise data={data} phones={phones} onDone={reload} />
            )}
            <Lower data={data} onDone={reload} />
          </div>
          {data.past.length > 0 && (
            <details>
              <summary>When it changed ({data.past.length})</summary>
              <ul>
                {data.past.map((m) => (
                  <li key={m.at}>
                    <strong>
                      {m.was} to {m.version}
                    </strong>
                    , {when(m.at)}, by {by(m.asked_by)}
                    {m.approved_by !== m.asked_by && `, approved by ${by(m.approved_by)}`}: {m.reason}
                  </li>
                ))}
              </ul>
            </details>
          )}
        </>
      )}
    </>
  );
}

function Raise({ data, phones, onDone }: { data: Answer; phones: number; onDone: () => void }) {
  const alone = useAlone();
  const can = raisable(data.versions, data.minimum);
  const [open, setOpen] = useState(false);
  const [version, setVersion] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  if (can.length === 0) return <p className="hint">It can be raised once a newer version is in use on every kind of phone: that shows it is in the store.</p>;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Raise it
        </button>
      </p>
    );
  const picked = can.find((c) => c.version === version);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("app.minimum", "app", reason.trim(), { version });
      toast(askedWords(out, `Version ${version} is the lowest served.`, "Asked. It changes once a second person approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Raise the lowest version">
      <Field label="The lowest version" hint="Only versions in use on every kind of phone are here.">
        <select value={version} onChange={(e) => setVersion(e.target.value)} required>
          <option value="">Choose one</option>
          {can.map((c) => (
            <option key={c.version} value={c.version}>
              {c.version}
            </option>
          ))}
        </select>
      </Field>
      {picked && <p data-testid="shut-out">{shutOut(picked.older, phones)} Those people cannot sell or take orders in the app until then.</p>}
      <Field label="Why" hint={alone ? "Kept in the record." : "The person who approves it reads this."}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !picked || !reason.trim()}>
          {alone ? "Raise it with passkey" : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

function Lower({ data, onDone }: { data: Answer; onDone: () => void }) {
  const [open, setOpen] = useState(false);
  const was = data.past[0]?.was ?? "";
  const [version, setVersion] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  if (compareVersions(data.minimum, "0.0.0") <= 0) return null;
  if (!open)
    return (
      <p>
        <button
          type="button"
          onClick={() => {
            setVersion(was && compareVersions(was, data.minimum) < 0 ? was : "");
            setOpen(true);
          }}
        >
          Lower it
        </button>
      </p>
    );
  const right = /^\d{1,4}\.\d{1,4}\.\d{1,4}$/.test(version.trim()) && compareVersions(version.trim(), data.minimum) < 0;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      await withStepUp("ops.app.lower", version.trim(), "/app-versions/lower", { version: version.trim(), reason: reason.trim() });
      toast(`Version ${version.trim()} and newer are served.`);
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Lower the lowest version">
      <p className="hint">Older apps work again as soon as they are next opened. One person does this at once.</p>
      <Field label="Serve from version" hint={`Below ${data.minimum}, written as 1.2.0.`}>
        <input value={version} onChange={(e) => setVersion(e.target.value)} maxLength={14} inputMode="decimal" autoComplete="off" />
      </Field>
      <Field label="Why">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !right || !reason.trim()}>
          Lower it with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
