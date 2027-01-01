import { useState } from "react";
import { get, post, put } from "../api";
import { APP_SHARES, shareShort, versionChange, versionWhen, type AppSome, type AppVersionLine, type BizApp } from "../lib/appmaker";
import { lagosDay } from "../lib/chatexpense";
import { dateLabel } from "../lib/invoices";
import { useStepUp } from "../stepup";
import { ErrorBox, Field, fmtTime, Modal, Skeleton, useAction, useLoad } from "../ui";
import { useConfirm } from "./ConfirmSheet";

// The versions of your app (docs/spec/business-apps.md §6.9, §9.7): one with
// some people first and how it is doing, the ones before it with the way
// back, and a day it closes.

/** Whom a version that passed its checks goes to. */
export function PublishTo({ to, onTo, busy, error, onClose, onPublish }: { to: string; onTo: (to: string) => void; busy: boolean; error: unknown; onClose: () => void; onPublish: () => void }) {
  const on = APP_SHARES.find((x) => x.to === to) ?? APP_SHARES[0];
  return (
    <Modal title="Publish your app" onClose={onClose} hold={busy}>
      <p>Everything was tried, and it is ready. Who gets it?</p>
      <fieldset className="am-who">
        <legend className="sr-only">Who gets it</legend>
        {APP_SHARES.map((x) => (
          <label key={x.to}>
            <input type="radio" name="am-to" checked={x.to === to} onChange={() => onTo(x.to)} />
            <span>
              <strong>{x.title}</strong>
              <span className="ba-row-sub">{x.line}</span>
            </span>
          </label>
        ))}
      </fieldset>
      <ErrorBox error={error} />
      <div className="row-actions">
        <button type="button" className="primary" disabled={busy} onClick={onPublish}>
          {busy ? "One moment…" : `Publish to ${on.short}`}
        </button>
      </div>
    </Modal>
  );
}

const count = (n: number) => n.toLocaleString("en-NG");

export function VersionsTab({ a, onNow }: { a: BizApp; onNow: (a: BizApp) => void }) {
  const v = useLoad(() => get<{ versions: AppVersionLine[]; some?: AppSome }>("/v1/app/versions"), []);
  const act = useAction();
  const sure = useConfirm();
  const day = (s: string) => dateLabel(lagosDay(s));
  if (!v.data) return v.error ? <ErrorBox error={v.error} /> : <Skeleton rows={4} />;
  const { versions, some } = v.data;
  const may = a.can_publish && a.status !== "closed";
  const roll = (to: string, done: string) => void act.run(async () => onNow(await post<BizApp>("/v1/app/rollout", { to, version: some?.version })), done);
  const back = (x: AppVersionLine) =>
    void sure
      .confirm({ title: `Go back to version ${x.version}?`, body: "Everyone has it at once. What you are changing now stays as it is.", ok: "Go back to it" })
      .then((yes) => (yes ? act.run(async () => onNow(await post<BizApp>("/v1/app/back", { version: x.version })), `Version ${x.version} answers again`) : undefined));
  return (
    <>
      {sure.node}
      <ErrorBox error={act.error} />
      {some && (
        <section className="am-some" aria-labelledby="am-some-h" data-testid="app-some">
          <div className="am-some-top">
            <h2 id="am-some-h">Version {some.version} is with {some.to === "team" ? "your own people" : "some people"}</h2>
            <span className="am-chip">{shareShort(some.to)}</span>
          </div>
          <p>
            {count(some.people)} of {count(some.of)} {some.of === 1 ? "person has" : "people have"} it since {fmtTime(some.since).replace(/^(Today|Yesterday)/, (w) => w.toLowerCase())}. The others have version {some.live}.
          </p>
          <table className="am-figures">
            <thead>
              <tr>
                <th scope="col">
                  <span className="sr-only">Since then</span>
                </th>
                <th scope="col">
                  <span className="sr-only">Version </span>
                  {some.version}
                </th>
                <th scope="col">
                  <span className="sr-only">Version </span>
                  {some.live}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <th scope="row">Asked</th>
                <td>{count(some.asked)}</td>
                <td>{count(some.live_asked)}</td>
              </tr>
              <tr>
                <th scope="row">Not answered</th>
                <td className={some.missed * Math.max(some.live_asked, 1) > some.live_missed * Math.max(some.asked, 1) ? "warn" : undefined}>{count(some.missed)}</td>
                <td>{count(some.live_missed)}</td>
              </tr>
            </tbody>
          </table>
          {may && (
            <div className="row-actions">
              <button className="primary" disabled={act.busy} onClick={() => roll("everyone", "Everyone has it")}>
                Give it to everyone
              </button>
              {some.to !== "half" && (
                <button disabled={act.busy} onClick={() => roll("half", "Half of them have it")}>
                  Give it to half
                </button>
              )}
              <button disabled={act.busy} onClick={() => roll("none", `They have version ${some.live} again`)}>
                Take it back
              </button>
            </div>
          )}
        </section>
      )}
      <h2>{versions.length === 0 ? "No version yet" : "Versions"}</h2>
      {versions.length === 0 && <p className="hint">Each time you publish, the version is kept here, and you can go back to one with one press.</p>}
      <ul className="am-versions" aria-label="Versions">
        {versions
          .filter((x) => x.version !== some?.version)
          .map((x) => (
            <li key={x.version} data-testid="app-version">
              <strong className="am-no">
                <span className="sr-only">Version </span>
                {x.version}
              </strong>
              <span className="am-what">
                <span>{versionChange(x)}</span>
                <span className="ba-row-sub">
                  {versionWhen(x, day)}
                  {x.by ? ` · ${x.by}` : ""}
                </span>
              </span>
              {x.state === "live" ? (
                <span className="am-chip">Live</span>
              ) : x.back && may ? (
                <button type="button" className="link" disabled={act.busy} onClick={() => back(x)}>
                  Go back to this<span className="sr-only">, version {x.version}</span>
                </button>
              ) : (
                x.back_why && <span className="am-does">{x.back_why}</span>
              )}
            </li>
          ))}
      </ul>
      {may && (a.status === "live" || a.status === "paused") && <Closing a={a} onNow={onNow} />}
    </>
  );
}

/** The day it closes: people are told now, and again a week before. */
function Closing({ a, onNow }: { a: BizApp; onNow: (a: BizApp) => void }) {
  const [on, setOn] = useState(a.closes_on ?? "");
  const act = useAction();
  const step = useStepUp();
  const set = (to: string, done: string) =>
    void act.run(async () => {
      onNow(await (to ? step.request("close your app on a day", (p) => put<BizApp>("/v1/app/closing", { on: to, ...p })) : put<BizApp>("/v1/app/closing", { on: "" })));
      setOn(to);
    }, done);
  return (
    <section className="am-part" aria-labelledby="am-day-h">
      {step.modal}
      <h2 id="am-day-h">Close it on a day</h2>
      <p>{a.closes_on ? `It closes at the end of ${dateLabel(a.closes_on)}, and people are told.` : "People are told now and again a week before. They can use it until then."}</p>
      <form
        className="am-form"
        onSubmit={(e) => {
          e.preventDefault();
          set(on, "The day is set, and people are told");
        }}
      >
        <Field label="Its last day">
          <input type="date" required value={on} onChange={(e) => setOn(e.target.value)} />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button className="danger" disabled={act.busy || !on || on === a.closes_on}>
            {a.closes_on ? "Tell people the new day" : "Tell people and set the day"}
          </button>
          {a.closes_on && (
            <button type="button" disabled={act.busy} onClick={() => set("", "Your app stays open")}>
              Keep it open
            </button>
          )}
        </div>
      </form>
    </section>
  );
}
