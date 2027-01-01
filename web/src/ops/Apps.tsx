// Business apps, Taskiem's side (docs/spec/business-apps.md §9.7, §11.3):
// the apps that wait to be looked at, every other one, and stopping one
// that harms people. Every decision asks for the operator's passkey.

import { useState } from "react";
import { Link } from "react-router-dom";
import { Badge, ErrorBox, Field, fmtTime, Skeleton, useAction, useLoad } from "../ui";
import { AppExamples, AppTop } from "../pages/DiscoverApps";
import type { AppListed } from "../lib/discoverapps";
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
  /** What it showed for a service that needs a licence. */
  licence?: string | null;
  /** The day to look at it again. */
  look_again?: string;
  /** That day is within 30 days, or over. */
  look_due: boolean;
  /** Why the last version before this one was refused. */
  refused_note?: string | null;
  refused_at?: string | null;
}

type Act = "approve" | "look" | "refuse" | "stop" | "resume";

// Looking again is approving again: the same passkey.
const decide = (action: Act, tenant: string, version: number, words: string, more?: { licence: string; look_again: string }) =>
  withStepUp(`ops.app.${action === "look" ? "approve" : action}`, tenant, `/apps/${tenant}/${action}`, { version, words: words.trim(), ...more });

const dayWords = (day: string) => new Date(`${day}T00:00:00`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });

export function OpsApps() {
  const [all, setAll] = useState(false);
  const { data, error, reload } = useLoad(() => opsGet<{ apps: OpsApp[] }>(`/apps${all ? "" : "?waiting=1"}`), [all]);
  return (
    <>
      <h1>Business apps</h1>
      <p className="hint">
        A business’s own /name in people’s Taskiem chat. Before the first version, a new name, word or web address, or something new it asks to see, check that the business is who it says: its registered name, and that the
        word is its own. If its service needs a licence, write down the one it showed you and when to look again.
      </p>
      <label className="inline">
        <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} /> Show every app, not only those waiting
      </label>
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={3} />}
      {data?.apps.length === 0 && <div className="empty">{all ? "No business has published an app yet." : "No app is waiting, and none needs another look."}</div>}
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
  const [licence, setLicence] = useState(a.licence ?? "");
  const [look, setLook] = useState(a.look_again ?? "");
  const act = useAction();
  const waiting = a.state === "waiting";
  const again = !waiting && a.look_due;
  const run = (action: Act, done: string) =>
    act.run(async () => {
      await decide(action, a.tenant, a.version, words, action === "approve" || action === "look" ? { licence: licence.trim(), look_again: look } : undefined);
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
      {a.look_due && a.look_again && (
        <p className="notice" role="note">
          Needs another look by {dayWords(a.look_again)}
          {a.licence && `: ${a.licence}`}.
        </p>
      )}
      {a.refused_at && (
        <p className="hint">
          Refused before, {fmtTime(a.refused_at)}: {a.refused_note}
        </p>
      )}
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
        {(a.licence || a.look_again) && (
          <>
            <dt>Licence</dt>
            <dd>
              {a.licence || "None written down"}
              {a.look_again && `, look again by ${dayWords(a.look_again)}`}
            </dd>
          </>
        )}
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
              {t.got && <div className="hint">What came back: {t.got}</div>}
            </li>
          ))}
        </ul>
      </details>
      <ErrorBox error={act.error} />
      {(waiting || again) && (
        <>
          <Field label="Licence, if its service needs one (say, CBN MFB 1234)">
            <input value={licence} maxLength={200} onChange={(e) => setLicence(e.target.value)} />
          </Field>
          <Field label="Look again by (leave empty when there is no need)">
            <input type="date" value={look} onChange={(e) => setLook(e.target.value)} />
          </Field>
        </>
      )}
      <Field label={waiting ? "To approve: its registered name, as you checked it. To refuse or stop: why (the business is told)" : again ? "Its registered name, as you checked it again. To stop it: why (the business and its people are told)" : a.stopped_at ? "Note" : "Why it is stopped (the business and its people are told)"}>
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
        {again && (
          <button className="primary" disabled={act.busy || !words.trim() || look === a.look_again} onClick={() => void run("look", "Looked at again")}>
            Looked at again, with passkey
          </button>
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

interface OpsAppListing {
  tenant: string;
  business: string;
  checked_as?: string | null;
  handle: string;
  name: string;
  colour: string;
  /** The company wants it there. */
  wanted: boolean;
  sent?: AppListed;
  sent_rev: number;
  sent_at?: string | null;
  sent_by?: string | null;
  live?: AppListed;
  live_at?: string | null;
}

/** Apps in Discover: what a company wants people to see, before they do. */
export function OpsAppListings() {
  const [all, setAll] = useState(false);
  const { data, error, reload } = useLoad(() => opsGet<{ listings: OpsAppListing[]; listed: number; from: number }>(`/app-listings${all ? "" : "?waiting=1"}`), [all]);
  return (
    <>
      <h1>Apps in Discover</h1>
      <p className="hint">
        What a company wants people to read of its app. Check that the line says what it does and promises nothing it cannot, that the words are about it, and that the examples have made-up figures and no real person’s name or number.
      </p>
      {data && (
        <p data-testid="ops-app-listed">
          {data.listed} {data.listed === 1 ? "app is" : "apps are"} in Discover. {data.listed >= data.from ? "People see them." : `People see apps once ${data.from} are there.`}
        </p>
      )}
      <label className="inline">
        <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} /> Show every one, not only those waiting
      </label>
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={3} />}
      {data?.listings.length === 0 && <div className="empty">{all ? "No company has asked to be in Discover yet." : "Nothing is waiting."}</div>}
      {data?.listings.map((l) => (
        <OneListing key={`${l.tenant} ${l.sent_rev}`} l={l} onDone={reload} />
      ))}
    </>
  );
}

function Listed({ l, of, title }: { l: OpsAppListing; of: AppListed; title: string }) {
  return (
    <section aria-label={title}>
      <h3>{title}</h3>
      <AppTop name={l.name} colour={l.colour} line={of.line} checked={!!l.checked_as} />
      <AppExamples name={l.name} examples={of.examples} />
      <p className="hint">
        Kind: {of.kind}. Found by: {of.words.join(", ") || "its name and line only"}.
      </p>
    </section>
  );
}

function OneListing({ l, onDone }: { l: OpsAppListing; onDone: () => void }) {
  const can = useCan();
  const [words, setWords] = useState("");
  const act = useAction();
  const run = (action: "approve" | "refuse" | "remove", done: string) =>
    void act.run(async () => {
      await withStepUp(`ops.app_listing.${action}`, l.tenant, `/app-listings/${l.tenant}/${action}`, { rev: l.sent_rev, words: words.trim() });
      onDone();
    }, done);
  const state = l.sent ? "waiting" : l.live ? (l.wanted ? "live" : "off") : "draft";
  return (
    <section className="card" data-testid="ops-app-listing" data-handle={l.handle} aria-label={`/${l.handle}`}>
      <h2>
        /{l.handle} · {l.name} <Badge value={state} />
      </h2>
      <dl className="kv">
        <dt>Business</dt>
        <dd>{can("business.view") ? <Link to={`/ops/tenants/${l.tenant}`}>{l.business}</Link> : l.business}</dd>
        <dt>Checked as</dt>
        <dd>{l.checked_as || "Not yet"}</dd>
        {l.sent && (
          <>
            <dt>Sent</dt>
            <dd>
              {fmtTime(l.sent_at)}
              {l.sent_by && ` by ${l.sent_by}`}
            </dd>
          </>
        )}
      </dl>
      {l.sent && <Listed l={l} of={l.sent} title="What was sent" />}
      {l.live && <Listed l={l} of={l.live} title={l.wanted ? "What people see now" : "Looked at before; the company has turned it off"} />}
      <ErrorBox error={act.error} />
      <Field label="To refuse or take out: why (the company is told)">
        <input value={words} maxLength={500} onChange={(e) => setWords(e.target.value)} />
      </Field>
      <div className="row-actions">
        {l.sent && (
          <>
            <button className="primary" disabled={act.busy} onClick={() => run("approve", "In Discover")}>
              Put it in Discover with passkey
            </button>
            <button className="danger" disabled={act.busy || !words.trim()} onClick={() => run("refuse", "Refused")}>
              Refuse with passkey
            </button>
          </>
        )}
        {l.live && (
          <button className="danger" disabled={act.busy || !words.trim()} onClick={() => run("remove", "Taken out")}>
            Take it out with passkey
          </button>
        )}
      </div>
    </section>
  );
}
